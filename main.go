// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command dayplan is the desktop app: a Wails window whose UI talks to the core through the
// Connect API, served in-process by the Wails asset server (no TCP port is opened).
// main is the composition root: the only place where concrete implementations are wired.
package main

import (
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"

	"github.com/nacx/dayplan/internal/adapter/apphttp"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/adapter/dockbadge"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

//go:embed all:ui/dist
var assets embed.FS

// showFallback is how long the window may stay hidden waiting for the UI's first view.
const showFallback = 1500 * time.Millisecond

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	dbPath, err := databasePath()
	if err != nil {
		return err
	}
	// The log sits next to the database; the UI shows its path when something goes wrong, so
	// the user can attach it to a report. DAYPLAN_LOG overrides it.
	logPath := os.Getenv("DAYPLAN_LOG")
	if logPath == "" {
		logPath = filepath.Join(filepath.Dir(dbPath), "dayplan.log")
	}
	logger, closeLog := openLog(logPath)
	defer closeLog()
	slog.SetDefault(logger)
	store, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		logger.Error("open database", "path", dbPath, "error", err)
		return err
	}
	defer func() { _ = store.Close() }()

	planner, err := core.New(ctx, store, core.SystemClock{})
	if err != nil {
		return err
	}
	apiPath, apiHandler := connectapi.NewHandler(planner)

	ui, err := fs.Sub(assets, "ui/dist")
	if err != nil {
		return err
	}

	// The badge follows the pending count for as long as the app runs, window shown or not.
	// quitting tells the close hook that the window is closing because the app quits.
	badgeCtx, stopBadge := context.WithCancel(ctx)
	defer stopBadge()
	var quitting atomic.Bool

	app := application.New(application.Options{
		Name:        "Dayplan",
		Description: "A minimalist day planner",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(ui),
			Middleware: application.Middleware(apphttp.Route(apiPath, apiHandler, apphttp.Options{
				Logger:  logger,
				Debug:   os.Getenv("DAYPLAN_DEBUG") == "1",
				LogPath: logPath,
			})),
		},
		Mac: application.MacOptions{
			// Closing the window hides it; only Quit exits (ADR 0016).
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		// Runs before Wails closes the windows on quit.
		OnShutdown: func() {
			quitting.Store(true)
			stopBadge()
		},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Dayplan",
		Width:     780,
		Height:    680,
		MinWidth:  420,
		MinHeight: 320,
		// Shown by the UI once its first paint is ready, so the user never sees an empty
		// window (docs/tenets.md: never make the user wait).
		Hidden: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})
	// Closing the window (red button, Cmd+W) hides it, keeping the UI state for the next Dock
	// click; only on quit does it really close.
	var closed atomic.Bool
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		closed.Store(true)
		window.Hide()
		e.Cancel()
	})
	// Wails shows hidden windows on a Dock click; make the window the active one too.
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		window.Show()
		window.Focus()
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		// Off the main thread: setting the badge dispatches to it synchronously.
		go dockbadge.Run(badgeCtx, planner.WatchPendingCount(badgeCtx), wailsBadge{dock.New()}, logger)
	})
	// A backstop: if the UI never shows the window (it failed early), show it anyway, so the
	// user sees the error panel instead of nothing. Showing a visible window does nothing, and a
	// window the user already closed stays hidden.
	time.AfterFunc(showFallback, func() {
		if !closed.Load() {
			window.Show()
		}
	})

	return app.Run()
}

// wailsBadge is the Dock badge, through Wails' dock service. It is used from Go only, so the
// service is not registered with the app and exposes no frontend bindings.
type wailsBadge struct{ dock *dock.DockService }

func (b wailsBadge) Set(label string) error { return b.dock.SetBadge(label) }
func (b wailsBadge) Remove() error          { return b.dock.RemoveBadge() }

// openLog returns a logger writing to the file at path and to stderr. If the file can't be
// opened, it logs to stderr only.
func openLog(path string) (*slog.Logger, func()) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // path is ours
	if err != nil {
		l := slog.New(slog.NewTextHandler(os.Stderr, nil))
		l.Error("open log", "path", path, "error", err)
		return l, func() {}
	}
	return slog.New(slog.NewTextHandler(io.MultiWriter(f, os.Stderr), nil)), func() { _ = f.Close() }
}

// databasePath returns where the task database lives, creating its directory if needed.
// DAYPLAN_DB overrides the default <user config dir>/dayplan/dayplan.db.
func databasePath() (string, error) {
	if p := os.Getenv("DAYPLAN_DB"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config dir: %w", err)
	}
	dir = filepath.Join(dir, "dayplan")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}
	return filepath.Join(dir, "dayplan.db"), nil
}

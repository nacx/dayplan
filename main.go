// Copyright 2026 The dayplan Authors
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
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

//go:embed all:ui/dist
var assets embed.FS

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
	store, err := sqlite.Open(ctx, dbPath)
	if err != nil {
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

	app := application.New(application.Options{
		Name:        "dayplan",
		Description: "A minimalist day planner",
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(ui),
			Middleware: routeAPI(apiPath, apiHandler),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "dayplan",
		Width:     1000,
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

	return app.Run()
}

// routeAPI sends API requests to the Connect handler and everything else to the UI assets.
// With DAYPLAN_DEBUG=1 it logs each API call and its duration.
func routeAPI(prefix string, api http.Handler) application.Middleware {
	debug := os.Getenv("DAYPLAN_DEBUG") == "1"
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, prefix) {
				start := time.Now()
				if debug {
					slog.Info("api start", "path", r.URL.Path)
				}
				api.ServeHTTP(w, r)
				if debug {
					slog.Info("api done", "path", r.URL.Path, "took", time.Since(start))
				}
				return
			}
			next.ServeHTTP(w, r)
		})
	}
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

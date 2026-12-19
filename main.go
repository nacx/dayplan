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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/nacx/dayplan/internal/adapter/apphttp"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/adapter/dockbadge"
	"github.com/nacx/dayplan/internal/adapter/mdns"
	"github.com/nacx/dayplan/internal/adapter/notify"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/store/sqlite"
	"github.com/nacx/dayplan/internal/synchub"
)

//go:embed all:ui/dist
var assets embed.FS

// apiPrefix is the path prefix of every Connect service the UI calls (dayplan.v1).
const apiPrefix = "/dayplan.v1."

// showFallback is how long the window may stay hidden waiting for the UI's first view.
const showFallback = 1500 * time.Millisecond

func main() {
	if len(os.Args) > 1 && os.Args[1] == "sync" {
		os.Exit(runSync(context.Background(), os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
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
	clock := core.SystemClock{}
	store, err := sqlite.Open(ctx, dbPath, sqlite.WithClock(clock))
	if err != nil {
		logger.Error("open database", "path", dbPath, "error", err)
		return err
	}
	defer func() { _ = store.Close() }()

	planner, err := core.New(ctx, store, clock, core.WithLogger(logger))
	if err != nil {
		return err
	}
	apiPath, apiHandler := connectapi.NewHandler(planner)

	ui, err := fs.Sub(assets, "ui/dist")
	if err != nil {
		return err
	}

	// The badge follows the pending count, and reminders are delivered, for as long as the app
	// runs, window shown or not. quitting tells the close hook that the window is closing
	// because the app quits.
	badgeCtx, stopBadge := context.WithCancel(ctx)
	defer stopBadge()
	notifyCtx, stopNotify := context.WithCancel(ctx)
	defer stopNotify()
	// The sync client follows the pairing `dayplan sync pair` stores, for as long as the app
	// runs (docs/adr/0035-sync-client.md); it does nothing while unpaired.
	responder := mdns.New(logger)
	syncer := syncclient.New(planner, store, syncclient.WithLogger(logger), syncclient.WithClock(clock),
		syncclient.WithDiscovery(responder))
	defer syncer.Stop()
	// Late reminders wait for one sync attempt (docs/adr/0037-late-reminder-hold.md).
	planner.UseSyncer(syncer)
	// The sync control (docs/adr/0036-hub-mode-and-sync-control.md): the sync panel's commands,
	// and the hub this Mac runs when it is one, on a data directory beside the database.
	hubDir := filepath.Join(filepath.Dir(dbPath), "hub")
	control := syncctl.New(store, syncctl.NewClientPort(syncer, store, syncclient.WithLogger(logger)),
		func(ctx context.Context) (syncctl.Hub, error) {
			return synchub.Open(ctx, hubDir, synchub.WithLogger(logger), synchub.WithAdvertiser(advertiser{responder}),
				synchub.WithInstanceName(responder.ComputerName()))
		},
		func() error { return synchub.Remove(hubDir) },
		browser{responder}, network{responder},
		syncctl.WithLogger(logger), syncctl.WithClock(clock))
	defer func() { _ = control.Close() }()
	// Both Connect services the UI calls, under their shared package prefix; the sync control is
	// served only here, never on the hub's listener.
	api := http.NewServeMux()
	api.Handle(apiPath, apiHandler)
	api.Handle(syncctl.NewHandler(control))
	var quitting atomic.Bool

	// Notifications are optional: without a bundle id (the raw binary) or on an OS that refuses
	// them, the app still launches, with reminders kept but never shown.
	notes := &optionalNotifications{ns: notifications.New(), log: logger}

	app := application.New(application.Options{
		Name:        "Dayplan",
		Description: "A minimalist day planner",
		Services:    []application.Service{application.NewService(notes)},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(ui),
			Middleware: application.Middleware(apphttp.Route(apiPrefix, api, apphttp.Options{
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
			stopNotify()
			syncer.Stop()
			if err := control.Close(); err != nil {
				logger.Warn("close the sync hub", "error", err)
			}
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
	// The UI's ShellBridge: a notification click reveals its task, and the reminder picker
	// asks for the notification permission and for its System Settings pane.
	bridge := &uiShell{app: app, window: window, notes: notes}
	app.Event.On(eventShellReady, func(*application.CustomEvent) { bridge.ready() })
	app.Event.On(eventNotificationsCheck, func(*application.CustomEvent) { go bridge.pushStatus() })
	app.Event.On(eventNotificationsSettings, func(*application.CustomEvent) { go openNotificationSettings(logger) })
	// The theme (ADR 0027): the UI's choice sets the window's appearance, and the shell tells the
	// UI the macOS appearance, which a forced window hides from the webview.
	app.Event.On(eventThemeSet, func(e *application.CustomEvent) {
		if a, ok := appearanceOf(e.Data); ok {
			setAppearance(window, a)
		} else {
			logger.Warn("unknown theme", "data", e.Data)
		}
	})
	app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(*application.ApplicationEvent) { bridge.systemTheme() })
	// Set before Run: a click on a notification can be what launches the app.
	notes.ns.OnNotificationResponse(func(r notifications.NotificationResult) {
		if r.Error != nil {
			logger.Warn("notification response", "error", r.Error)
			return
		}
		resp := r.Response
		logger.Debug("notification response", "id", resp.ID, "action", resp.ActionIdentifier)
		if s, ok := snoozes[resp.ActionIdentifier]; ok {
			notify.Respond(notifyCtx, planner, clock, notify.Response{TaskID: resp.ID, Snooze: s}, logger)
			return
		}
		if resp.ActionIdentifier == notifications.DefaultActionIdentifier {
			day, _ := resp.UserInfo["day"].(string)
			bridge.reveal(revealEvent{ID: resp.ID, Day: day})
		}
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		// Off the main thread: setting the badge dispatches to it synchronously. The badge asks
		// for the notification permission at launch: macOS draws it only for an allowed app.
		notifier := wailsNotifier{n: notes, status: bridge.status}
		go dockbadge.Run(badgeCtx, planner.WatchPendingCount(badgeCtx), wailsBadge{dock.New()}, notifier, logger)
		go notify.Run(notifyCtx, planner, notifier, clock, logger)
		syncer.Start()
		if err := control.Start(ctx); err != nil {
			logger.Error("start the sync hub", "error", err)
		}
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

// reminderCategory is the notification category of every reminder: its actions are the snooze
// choices, shown under the alert's Options menu.
const reminderCategory = "reminder"

// Action IDs of the reminder category's snooze choices.
const (
	actionSnooze10m      = "snooze-10m"
	actionSnooze1h       = "snooze-1h"
	actionSnoozeTomorrow = "snooze-tomorrow"
)

// snoozes maps the reminder category's actions to their snooze choices.
var snoozes = map[string]domain.Snooze{
	actionSnooze10m:      domain.SnoozeTenMinutes,
	actionSnooze1h:       domain.SnoozeOneHour,
	actionSnoozeTomorrow: domain.SnoozeTomorrow,
}

// optionalNotifications is Wails' notifications service as an optional integration. Wails aborts
// the launch when a service fails to start, so a failure here (no bundle id, notifications
// unavailable) is logged and leaves notifications off instead. Its exported methods are only
// the service lifecycle, so it exposes no frontend bindings.
type optionalNotifications struct {
	ns  *notifications.NotificationService
	log *slog.Logger
	on  atomic.Bool
}

// ServiceName returns the name of the wrapped service.
func (o *optionalNotifications) ServiceName() string { return o.ns.ServiceName() }

// ServiceStartup starts the notifications service and registers the reminder category. It
// never fails.
func (o *optionalNotifications) ServiceStartup(ctx context.Context, opts application.ServiceOptions) error {
	if err := o.ns.ServiceStartup(ctx, opts); err != nil {
		o.log.Warn("notifications off", "error", err)
		return nil
	}
	err := o.ns.RegisterNotificationCategory(notifications.NotificationCategory{
		ID: reminderCategory,
		Actions: []notifications.NotificationAction{
			{ID: actionSnooze10m, Title: "10 minutes"},
			{ID: actionSnooze1h, Title: "1 hour"},
			{ID: actionSnoozeTomorrow, Title: "Until tomorrow"},
		},
	})
	if err != nil {
		// Reminders still show, without the snooze choices.
		o.log.Warn("register notification category", "error", err)
	}
	o.on.Store(true)
	o.log.Debug("notifications on", "category", reminderCategory)
	return nil
}

// allowed reports whether dayplan may show notifications. Off means not allowed.
func (o *optionalNotifications) allowed() bool {
	if !o.on.Load() {
		return false
	}
	ok, err := o.ns.CheckNotificationAuthorization()
	if err != nil {
		o.log.Warn("check notification authorization", "error", err)
		return false
	}
	return ok
}

// ServiceShutdown stops the notifications service if it started.
func (o *optionalNotifications) ServiceShutdown() error {
	if !o.on.Load() {
		return nil
	}
	return o.ns.ServiceShutdown()
}

// wailsNotifier shows reminders as macOS notifications. With notifications off it asks
// nothing and shows nothing: macOS can't be called without a bundle id. status receives the
// permission once the user has answered the prompt.
type wailsNotifier struct {
	n      *optionalNotifications
	status func(allowed bool)
}

func (w wailsNotifier) Authorize() (bool, error) {
	if !w.n.on.Load() {
		return false, nil
	}
	allowed, err := w.n.ns.RequestNotificationAuthorization()
	if err == nil {
		w.status(allowed)
	}
	return allowed, err
}

func (w wailsNotifier) Send(n notify.Notification) error {
	if !w.n.on.Load() {
		return nil
	}
	return w.n.ns.SendNotificationWithActions(notifications.NotificationOptions{
		ID:         n.ID,
		Title:      n.Title,
		Body:       n.Body,
		CategoryID: reminderCategory,
		Data:       map[string]any{"day": n.Day},
	})
}

func (w wailsNotifier) Withdraw(id string) {
	if !w.n.on.Load() {
		return
	}
	_ = w.n.ns.RemoveDeliveredNotification(id) // never fails on macOS
}

// Wails events between the shell and the UI's ShellBridge (ui/src/lib/shell.ts). They carry
// shell facts only (a task to reveal, the notification permission), never planner data.
const (
	eventShellReady            = "shell:ready"            // UI → Go: the UI is listening
	eventReveal                = "reveal"                 // Go → UI: revealEvent
	eventNotificationsCheck    = "notifications:check"    // UI → Go: send the status
	eventNotificationsStatus   = "notifications:status"   // Go → UI: statusEvent
	eventNotificationsSettings = "notifications:settings" // UI → Go: open System Settings
	eventThemeSet              = "theme:set"              // UI → Go: "system" | "light" | "dark"
	eventThemeSystem           = "theme:system"           // Go → UI: systemThemeEvent
)

// revealEvent asks the UI to show a task: the one of a clicked notification.
type revealEvent struct {
	ID  string `json:"id"`
	Day string `json:"day"` // the task's day, "2026-12-01"
}

// statusEvent tells the UI whether notifications are allowed.
type statusEvent struct {
	Allowed bool `json:"allowed"`
}

// systemThemeEvent tells the UI the macOS appearance (not the window's, which a theme may force).
type systemThemeEvent struct {
	Dark bool `json:"dark"`
}

// uiShell is the shell's side of the UI's ShellBridge. A reveal that arrives before the UI
// listens (a click that launched the app) is kept until the UI says it is ready.
type uiShell struct {
	app    *application.App
	window *application.WebviewWindow
	notes  *optionalNotifications

	mu      sync.Mutex
	isReady bool
	pending *revealEvent
}

// reveal brings the window forward and asks the UI to show a task.
func (u *uiShell) reveal(r revealEvent) {
	u.window.Show()
	u.window.Focus()
	u.mu.Lock()
	if !u.isReady {
		u.pending = &r
		u.mu.Unlock()
		return
	}
	u.mu.Unlock()
	u.app.Event.Emit(eventReveal, r)
}

// ready records that the UI listens, and sends it the reveal kept until then.
func (u *uiShell) ready() {
	u.mu.Lock()
	u.isReady = true
	r := u.pending
	u.pending = nil
	u.mu.Unlock()
	if r != nil {
		u.app.Event.Emit(eventReveal, *r)
	}
	u.systemTheme()
}

// systemTheme sends the UI the macOS appearance, once it listens. It reads the system setting,
// not the window's appearance, which a theme may force (and the webview then reports).
func (u *uiShell) systemTheme() {
	u.mu.Lock()
	ready := u.isReady
	u.mu.Unlock()
	if ready {
		u.app.Event.Emit(eventThemeSystem, systemThemeEvent{Dark: u.app.Env.IsDarkMode()})
	}
}

// pushStatus sends the UI the current notification permission.
func (u *uiShell) pushStatus() { u.status(u.notes.allowed()) }

// status sends the UI a notification permission.
func (u *uiShell) status(allowed bool) {
	u.app.Event.Emit(eventNotificationsStatus, statusEvent{Allowed: allowed})
}

// notificationSettingsURL opens System Settings → Notifications on an app's pane, given its
// bundle id.
const notificationSettingsURL = "x-apple.systempreferences:com.apple.Notifications-Settings.extension?id="

// openNotificationSettings opens dayplan's pane of System Settings → Notifications.
func openNotificationSettings(log *slog.Logger) {
	url := notificationSettingsURL + bundleID()
	if err := exec.Command("/usr/bin/open", url).Run(); err != nil { //nolint:gosec // a fixed URL and our own bundle id
		log.Warn("open notification settings", "error", err)
	}
}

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

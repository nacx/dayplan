# 1. Wails v3 as the desktop shell

**Status:** accepted (2026-12-01); amended by [0023](0023-markdown-notes-and-external-links.md):
the shell also opens URLs (Browser.OpenURL); runtime values are imported only by App.svelte;
amended by [0024](0024-reminders-and-notifications.md): the shell also delivers notifications and
exchanges shell facts with the UI as Wails events

**Context.** dayplan is a macOS app first, with Linux as a possible later target. The author is a
Go developer. The UI needs rich in-place editing and drag and drop, which is easiest with web
technology, but it must feel native and start fast.

**Decision.** Use Wails v3 (GA since 3.0.0, 2026-10-26): a Go process with the system webview
(WKWebView on macOS, WebKitGTK on Linux). Wails is only the window shell (window, menus, asset
server); the application API does not go through Wails bindings (see ADR 4). Build with `make`,
not the Wails Taskfiles. macOS only for now; nothing in the core or UI is macOS-specific.

**Consequences.** Small native bundle (~23 MB), Go for all logic, HTML/CSS for the UI. Only
`main.go` imports Wails, so replacing the shell touches one file. Linux needs GTK4 and
WebKitGTK 6 when it is added.

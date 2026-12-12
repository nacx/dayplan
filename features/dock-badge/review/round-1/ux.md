## Reviewer: UX
## Scope checked
I read the spec and settled.md. I read the diff for main.go, dockbadge.go, planner.proto and connectapi/server.go. I checked the Wails v3.1.0 source (`application.go` cleanup, `WebviewWindow.Close`) to confirm that the quit path runs `OnShutdown` before the windows close. I did not launch the app, so AC-6..AC-9 are not verified at runtime.
## Findings
### UX-1 [minor] Window hide and Dock reopen not verified for minimized or full-screen windows
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/main.go (WindowClosing hook and ApplicationShouldHandleReopen handler)
- Rule: spec AC-7/AC-8 (window comes back as it was left, active)
- Evidence: Close always calls `window.Hide()`, and reopen always calls `Show()` then `Focus()`. If the user closes the window while it is in macOS full screen, or reopens from the Dock while it is minimized, `Show()` may not restore the window. That would leave a Dock click with no visible effect. I did not confirm this. The code reads correctly for the normal flow.
- Fix: When you launch the installed app, check three cases. Close while full screen, then click the Dock icon. Minimize, then click the Dock icon. Cmd+W, then Dock click. If either of the first two fails, call `UnMinimise()` or `Restore()` in the reopen handler.
## Learnings candidates
- none

## Reviewer: spec-compliance
## Scope checked
Every AC and edge case in spec.md against the diff bfa446f..HEAD. I read main.go, internal/core/pending.go, internal/domain/task.go, the proto, and ui/src/App.svelte, and checked the Wails v3.1.0 sources for the quit path. I did not run tests or the app.

| AC | verdict | evidence |
|---|---|---|
| AC-1 count | met | internal/domain/task.go Task.Pending (top-level, not Done, !Day.After(today)). internal/core/pending.go:30-37 countPending. Exposed via GetPendingCount (/v1/pendingCount). Subtask cases are covered by the domain and core tests, as settled. |
| AC-2 zero | met | Same path. dockbadge.Label maps 0 to no badge. |
| AC-3 notified on change | met | pending.go:70-85 notifyPending runs at the end of publish, so commands, undo and redo all reach it. The watch is primed with the current value on registration (pending.go:48). |
| AC-4 midnight | met | pending.go:90-106 watchDay waits for the earlier of the next local midnight and dayCheck, which also covers the sleep-over-midnight edge case. |
| AC-5 | withdrawn | Snooze logic is removed from Task.Pending. The snoozed_until field is untouched, per spec and settled. |
| AC-6 badge | met, pending human check | main.go:149-152 runs dockbadge.Run on the core's count channel, so it does not depend on the UI. implementation-notes.md records lsappinfo showing the expected label. Live updates were not human-verified. |
| AC-7 close hides | partially met | main.go:124-132 hides the window on WindowClosing and cancels the close. ApplicationShouldTerminateAfterLastWindowClosed is false. See SPEC-1 for the startup race. Close and Cmd+W were not human-verified, per implementation-notes.md. |
| AC-8 Dock click | met, pending human check | main.go:134-138 calls Show and Focus on ApplicationShouldHandleReopen. The window is only hidden, never destroyed, so state is kept. |
| AC-9 quit | met, pending human check | OnShutdown sets quitting, so the close hook lets the close through. implementation-notes.md records quit via AppleScript leaving no process. Cmd+Q and quit-while-hidden were not run by a human. |

Non-goals: none were implemented (no cap on the count, no Dock menu or status item, no config option, no snooze logic).

## Findings
### SPEC-1 [blocking] A close in the first moments after launch can still be undone by the UI's own Show
- Where: ui/src/App.svelte:86-90 and main.go:154-160
- Rule: spec.md edge case "Close within the first moments after launch (before the window first shows) -> the window must stay hidden; the startup show fallback must not reopen a window the user closed -> AC-7".
- Evidence: Only the Go fallback checks `closed`. The UI calls Window.Show() unconditionally in .finally(...) once the store has loaded. If the user closes via Cmd+W or the app menu before that point, `closed` is set and the window is hidden. The UI's pending Window.Show() then reopens it. The guard covers only one of the two show paths.
- Fix: Make the UI's first show go through a path that honours `closed`. For example, have the UI call a bound Go method that shows the window only if the user hasn't closed it. Alternatively, ignore a UI-initiated Show once `closed` is true. Add a check for this ordering.

### SPEC-2 [minor] Several AC-7/8/9 behaviors rest on human verification not yet done
- Where: implementation-notes.md, Slice 3 manual verification
- Rule: spec AC-6 to AC-9 ("verified by launching the installed app").
- Evidence: The notes say close and Cmd+W, the 1.5 s fallback guard, Dock-click state restore, live badge updates and quit-while-hidden "still need a human". The code paths trace correctly, but these ACs are not verified end to end.
- Fix: Do the manual launch checks before sign-off.

## Learnings candidates
- A "don't reopen a window the user closed" requirement must cover every code path that can show the window (UI-initiated and Go-initiated), not just the Go fallback. Worth a checklist line for window-lifetime features.

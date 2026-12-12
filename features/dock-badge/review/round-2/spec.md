## Reviewer: spec compliance (SPEC)
## Scope checked
Read spec, settled and implementation-notes. Traced main.go, internal/core/pending.go and the call to notifyPending in planner.go:430 (publish). Checked the acceptance test list for AC-1 to AC-4. I did not run the build or tests; checks.md reports them clean at c931e07.

| AC | verdict | evidence |
|---|---|---|
| AC-1 count | met | `Task.Pending` (top-level, not Done, day <= today) in internal/domain/task.go. `Service.countPending` in internal/core/pending.go:34. Acceptance `TestAC1` plus domain and core table tests for the subtask cases. |
| AC-2 zero | met | Same path. `TestAC2`. |
| AC-3 notified on change | met | `publish` calls `notifyPending` (planner.go:430), so add, complete, uncomplete, delete, undo and redo all notify. `TestAC3` covers every step including undo and redo. |
| AC-4 midnight | met | `watchDay` (pending.go:104) waits min(time to next local midnight, 30 s `DefaultDayCheck`, floor 1 ms) and then calls `notifyPending`. This also covers the sleep-over-midnight edge case. `TestAC4`. |
| AC-5 | withdrawn | Not counted. `Task.Pending` has no snooze logic. |
| AC-6 badge | met in code, human check pending | `WatchPendingCount` is primed with the current count, so the badge is set at launch. `dockbadge.Run` is started on `ApplicationStarted` (main.go:140) with Set/Remove (empty label removes the badge). It uses the core's channel, so it does not depend on the UI. The label is the exact number. A failed set is logged and reapplied on the next count change. Unit-tested. The installed app showed the expected badge in the agent's non-interactive check. |
| AC-7 close hides | met in code, human check pending | The WindowClosing hook (main.go:117) hides the window and cancels the close. `ApplicationShouldTerminateAfterLastWindowClosed` is false. The badge context is independent of the window. |
| AC-8 Dock click | met in code, human check pending | `ApplicationShouldHandleReopen` calls Show and Focus (main.go:128). The window is hidden, not destroyed, so state is kept. The existing UI rollover handles midnight. |
| AC-9 only Cmd+Q quits | met in code, human check pending | `OnShutdown` sets `quitting` first, so the closing hook lets the window close. The agent's AppleScript quit left no process, with the window visible. Quit while hidden is on the manual checklist. |

Edge cases: the startup show fallback skips the show once the user has closed the window (`closed` flag, main.go:144). The one race left is the UI's own first Show arriving after a close. That is in the settled "deferred, revisit if seen in manual checks" list (SPEC-1), so I am not re-raising it. A failed badge update is logged and does not affect the app.

Scope creep: none found. The additions are the `WithDayCheck` option and the depguard rule, which are internal, and the proto additions the spec asked for as additive API. Non-goals: nothing implemented for configurable meaning, snooze, a "99+" cap, a Dock menu or status item, launch at login, notifications, or other platforms.

Deviations in implementation-notes: none change user-visible behavior without a settled decision. The `NewSettableClock` constructor and the `dayDone` field are internal.

## Findings
No findings.

## Learnings candidates
- none

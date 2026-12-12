## Summary

Tasks belong to days, but some must not be forgotten at a given moment. This adds per-task reminders: an exact date and time on top of the task (the task stays day-granular), set in place with `r` or the row's bell, and delivered as a macOS notification that opens the app on the task and offers Snooze (10 minutes, 1 hour, until tomorrow).

**How:**
- A reminder is its own entity next to the task (like links): stored in a new table (migration 0004), undoable through `SetReminder`/`ClearReminder`, cancelled when its task is completed or deleted and restored by undo. Reminders that came due while the app was quit or the Mac slept fire on the next launch or wake, marked "Was due …".
- The core schedules and consumes reminders at most once, only while `WatchReminders` is watched (same lifetime as the pending-count watcher). A new `notify` adapter delivers them in the shell through Wails notifications. A failed notifications startup degrades to "notifications off" instead of blocking launch.
- UI: a time chip at the row's right edge (a bell on hover at the same spot), a picker on the shared popover (quick choices with keys 1–4, a mini calendar and time field, a hint when notifications are off), and clicking a notification reveals the task. Shell ↔ UI messages go through one `ShellBridge` seam (ADR 0024).
- Extracted: shared test clocks (`internal/testutil`), a capped wait (`waitFor`) and a UI `Ticker` behind `Today`/`Minute`. The never-used day-level `snoozed_until` field is deprecated (no breaking change).

Closes #34

## Review

2 review rounds; 21 findings raised, 8 fixed, 12 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1, 2 | Layering of the core scheduler, notify adapter and shell bridge, ADR 0016/0024 lifetime and boundary rules, missed extractions | 2 / 1 / 1 |
| Consistency | Sonnet 5.5 | 1, 2 | Duplicated helpers and near-copies across Go, UI and test code | 2 / 2 / 0 |
| Practices | Opus 5.5 | 1, 2 | Scheduler correctness under bursts and restarts, races in the kick and drain logic, picker edge cases | 3 / 1 / 0 |
| Security | Opus 5.5 | 1 | Untrusted notification responses, API validation, notification content and logs, the System Settings `open` call | 0 / 0 / 0 |
| Test | Sonnet 5.5 | 1, 2 | AC coverage at every level, acceptance-test integrity, flakiness of time-based tests | 0 / 2 / 0 |
| Spec | Sonnet 5.5 | 1, 2 | Each acceptance criterion traced through the code, scope creep | 0 / 2 / 0 |
| API | Opus 5.5 | 1 | New RPCs and fields: REST mapping, protovalidate rules, error codes, `buf breaking` | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | Picker flow, keyboard behaviour, disabled and empty states | 1 / 2 / 0 |
| UI | Sonnet 5.5 | 1 | Component and token reuse, popover and calendar styling | 0 / 2 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All checks pass (lint, test, build, breaking; e2e 250/251, the only failure an unrelated reorder perf timing flake that passes alone). Reviewers confirm all round-1 fixes, including the burst fix; no blocking or major finding remains. The remaining finding is a minor edge case where the only production watcher loses nothing.

After rebasing on the latest main (squashed to one commit): lint, tests, build and e2e 265/265 pass.

<details><summary>Deferred items (12)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | A watcher already full when a pass starts is dropped without the drain grace the ADR describes | The only watcher (the shell) loses nothing; only a second simultaneous client could miss a reminder. Fix later by rewording the ADR or dropping only after a drain. |
| minor | With several watchers, delivery is narrower than "once to every client" | At-most-once holds and the sole-watcher case never misses; documented on the RPC and in the ADR. |
| minor | Real-app checks (permission prompt, Alerts style, live alert, Snooze, click-through, missed-while-quit) | Only macOS can exercise these; they are a manual checklist, not automated. |
| minor | Keys 1–4 shift meaning after 17:00, when "Later today" is hidden | Keys follow the approved design (numbers on the visible chips). |
| minor | The Set button is disabled without saying why | Polish; a past time still can't be confirmed. |
| minor | `notify.Response.Open` is never set in production | Harmless; remove when the adapter is next touched. |
| minor | The bell SVG is inlined in two components | Matches how the project inlines its glyphs. |
| minor | Literal sub-13px font sizes and radii | The project has no token for them yet; a project-wide decision. |
| minor | Error-path helpers wrap the same RPC as the harness helpers | They need the raw error and an unset timestamp. |
| minor | The dependencies tests keep their own `all()` helper | That package uses its own snapshot type. |
| minor | `Ticker` has no test file of its own | Fully covered through the unchanged `Today` and `Minute` tests. |
| minor | The burst test paces reads with a 1 ms real sleep | Stable over repeated `-race` runs; make the drain injectable if it ever flakes. |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L34) | A reminder set on an unfinished task reads back and other clients see it live |
| [AC-2](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L62) | Setting another time replaces the reminder |
| [AC-3](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L80) | Clearing removes it and nothing is delivered at the old time |
| [AC-4](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L115) | A time at or before the current minute is rejected as invalid |
| [AC-5](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L149) | Completed tasks are rejected; subtasks accept reminders |
| [AC-6](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/undo_test.go#L28) | Undo and redo of setting, changing and clearing a reminder |
| [AC-7](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L204) | Moving, reordering or carrying over the task keeps its reminder |
| [AC-8](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/undo_test.go#L60) | Completing cancels; un-completing restores, firing at once (late) if its time passed |
| [AC-9](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/undo_test.go#L120) | Deleting cancels; undoing the delete restores |
| [AC-10](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/delivery_test.go#L31) | At its time the reminder is delivered once with the title only, and consumed |
| [AC-11](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-notify.spec.ts#L79) | Completing or deleting the task withdraws its notification |
| [AC-12](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/delivery_test.go#L70) | A reminder missed while the app was quit fires once on launch, marked late |
| [AC-13](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/delivery_test.go#L101) | A reminder missed while asleep fires once on wake, marked late |
| [AC-14](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-reveal.spec.ts#L63) | Clicking the notification opens the list on the task's day with the task selected |
| [AC-15](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-notify.spec.ts#L99) | Snooze 10 minutes / 1 hour / until tomorrow sets the reminder again |
| [AC-16](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-reveal.spec.ts#L169) | Actions on a notification whose task is gone or done do nothing harmful |
| [AC-17](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-picker.spec.ts#L55) | `r` opens the picker with the quick choices and their times |
| [AC-18](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-picker.spec.ts#L97) | Keyboard and mouse in the picker, in list, week and month views |
| [AC-19](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-picker.spec.ts#L199) | A custom date and time can be set; a past one can't |
| [AC-20](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-row.spec.ts#L35) | Rows show the reminder time in every view and drop it when consumed, cleared or cancelled |
| [AC-21](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/internal/adapter/notify/notify_test.go#L264) | Permission is requested on first use, never at launch |
| [AC-22](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/e2e/reminders-picker.spec.ts#L228) | With notifications off the picker shows a hint linking to System Settings |
| [AC-23](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/Makefile#L143) | The app requests the persistent Alerts style by default (checked in `make lint`) |
| [AC-24](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/delivery_test.go#L126) | Reminders survive restarts and fire at their time |
| [AC-25](https://github.com/nacx/dayplan/blob/f9d1379a9ec1f09a3d274063c5e0f76bdb7fb02a/test/acceptance/reminders/reminders_test.go#L256) | The old `snoozed_until` field is deprecated, never set and ignored |

Permission prompt, Alerts style, a live alert, Snooze from the alert and click-through also need a manual check on the real app; they can't be automated.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)

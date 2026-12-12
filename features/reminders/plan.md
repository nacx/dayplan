# Plan: Task reminders with macOS notifications
Branch: reminders · Worktree: /Users/nacx/src/git-worktrees/dayplan-reminders

Read first: `design.md` (Diagrams, Interfaces & contracts, API design), `spec.md`, `settled.md`.
Green = `make check` (after commit), `make lint`, `make test`; slices touching UI also `E2E_PORT=<per-worktree> make test-e2e`; slices touching the shell also `make build`. A fresh worktree needs `make ui-build` (and `npm ci` in `ui/`) once before lint/build.
Numbers: re-check the next migration and ADR numbers right before writing them (`git ls-tree` on main and every local/remote sibling branch and worktree): subtasks holds migration 0003 and ADR 0019, markdown-notes ADR 0022/0023, swipe-navigation ADR 0021, scheduling plans a migration.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, port and RPC from the design compiles; no behavior.
- Files:
  - `api/dayplan/v1/planner.proto`: `SetReminder`, `ClearReminder`, `WatchReminders` RPCs; `SetReminderRequest/Response`, `ClearReminderRequest/Response`, `WatchRemindersRequest/Response`, `DueReminder` exactly as design.md → API design (incl. `string.uuid = true`, `timestamp.lte = {seconds: 253402300740}`, every comment); `Task.remind_at = 16`; `snoozed_until = 9 [deprecated = true]` with its new comment; service header bullet. `make gen`, commit generated code.
  - `internal/domain/reminder.go`: `Reminder`, `ReminderAt`, `Snooze` + constants, `SnoozeAt`, `TomorrowMorning` (stub bodies returning zero values).
  - `internal/core/core.go`: Planner methods, `SetReminder`, `ClearReminder`, `DueReminder`, `LateAfter`, `ReminderClient`, `DefaultReminderCheck`, `WithReminderCheck` (stores the value), `Relations.Reminder` (+ doc wording "derived per-task state (links, blocked, active reminder)" on Relations and the Snapshot/Result/ChangeEvent fields), `Store.LoadReminders`, `Mutation.ReminderUpsert/ReminderRemove`.
  - `internal/core/reminders.go`: `Service` stubs (`SetReminder`/`ClearReminder` return `fmt.Errorf("not implemented")`, `WatchReminders` returns a channel closed when ctx ends). Unused params named `_`.
  - Store fakes and sqlite: `LoadReminders` returning `nil, nil` in `sqlite.Store`, `memStore` (core tests), `nopStore` (connectapi bench), `faultStore` (e2e server).
  - `internal/adapter/connectapi/server.go`: three handlers returning `connect.CodeUnimplemented`.
  - `internal/adapter/notify/notify.go` (+ `doc.go` linking the future ADR by name, not number): `Reminders`, `Notification`, `Notifier`, `Response`, `ShellClient`, stub `Run`/`Respond`/`Body` (`//nolint:unused // contract stub` only where needed).
  - `.golangci.yml`: depguard rule for `internal/adapter/notify` (deny Wails, `internal/store`, `api`, the SQLite driver, other adapters; allow core, domain, stdlib).
  - `ui/src/lib/shell.ts`: `ShellBridge` interface, `fakeShell()`, `wailsShell()` stub (no-ops). `ui/src/lib/time.ts`: signatures + `TOMORROW_MORNING`, stub bodies.
- Done when: `make gen`, `make lint`, `make test` pass (no behavior changed), `make breaking` clean, then `make check` after commit.
- Depends on: —

## Slice E1 — Extract test clocks into internal/testutil
- ACs: none (refactor)
- Goal: one fixed and one settable clock (`testutil.Fixed`, `testutil.Settable` with `Set`) in a leaf package `internal/testutil` (imports nothing from dayplan; depguard allows it only from tests and `test/`).
- Existing call sites migrated: `internal/core/planner_test.go` `fixedClock`, `internal/core/pending_test.go` `settableClock`, `internal/adapter/connectapi/bench_test.go` `fixedClock`, `test/acceptance/harness/harness.go` `fixedClock` + `SettableClock`/`NewSettableClock` (keep the exported harness names as thin aliases/wrappers so feature folders don't change), `test/e2e/server/server.go` `testClock`.
- Done when: `make lint`, `make test`, `E2E_PORT=<n> make test-e2e` green; no behavior change; no clock double left outside `internal/testutil` (`grep -rn "func (c \*\?[a-zA-Z]*[cC]lock) Now" --include=*.go`).
- Depends on: 0

## Slice E2 — Extract the capped wait (`waitFor`)
- ACs: none (refactor)
- Goal: `internal/core/wait.go` `waitFor(ctx, d time.Duration, kick <-chan struct{}) bool` (sleep `max(d, minWait)`, return false on ctx end, true on timer or kick); `watchDay` (`pending.go:112-128`) migrates to it (kick nil). Table/unit tests for the helper.
- Done when: `make lint`, `make test` green (pending/day-watcher tests unchanged).
- Depends on: 0

## Slice 1 — Shell spike: notifications in the real bundle
- ACs: AC-23 (plist part)
- Goal: retire the riskiest unknowns before building on them.
- Files: `build/darwin/Info.plist`, `build/darwin/Info.dev.plist` (`NSUserNotificationAlertStyle` = `alert`); `Makefile` `plist-check` target run by `make lint` (`plutil -extract NSUserNotificationAlertStyle raw` on both must print `alert`); `main.go`: `optionalNotifications` service wrapper (startup failure → Warn, returns nil), `wailsNotifier` (`Authorize`, `Send` with the `reminder` category and its three snooze actions registered at startup, `Withdraw`), `OnNotificationResponse` registered before `app.Run()` (logs the response at Debug for now).
- Verification (human-assisted, real app, the worktree's own bundle per learnings): with an **uncommitted** probe (e.g. a temporary env-gated `Send` at `ApplicationStarted`), on `bin/Dayplan.dev.app`: (1) the permission prompt appears on first request; (2) a notification shows with the Options/Snooze menu; (3) the default style for a fresh bundle id is Alerts (stays on screen); (4) a click is delivered to `OnNotificationResponse` while the window is hidden, and when the app was quit (launch by click); (5) running the raw binary outside the bundle (no bundle id) still launches the app with notifications off. Record the results in the slice report and `learnings-inbox.md`. **Revert the probe before committing.** If ad-hoc signing blocks notifications or the Alerts default doesn't apply: stop and report a deviation (design Risks).
- Done when: `make lint` (incl. plist-check), `make test`, `make build` pass; verification results recorded.
- Depends on: 0

## Slice 2 — Reminders in the store and the core
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-25 (core/unit level; acceptance goes green in slice 3)
- Files: `internal/domain/reminder.go` (+ `reminder_test.go`: `ReminderAt` truncation and the current-minute boundary, `SnoozeAt` incl. DST day and month end in Europe/Madrid); `internal/domain/task.go` (remove `SnoozedUntil`); `internal/store/sqlite/migrations/NNNN_reminders.sql` (STRICT table per design); `store.go` (`LoadReminders`, `ReminderRemove` then `ReminderUpsert` in `Apply`'s transaction; stop reading/writing `snoozed_until_day`); `store_test.go` round trips (upsert, replace, remove, a deleted task's reminder loads; drop SnoozedUntil); `internal/core/reminders.go` (commands per design rules: validClient, canonical UUID, `get`, done → ErrPrecondition, `ReminderAt` → ErrInvalid, same instant no-op; ClearReminder deletes the stored reminder whatever the phase, no stored one → no-op), `undo.go` (`remindersBefore/After`, `reminderChange` kind `stepOther`, `inverse`, `mutation`, `overlay` merge, `touched`), `planner.go` (`New` loads reminders; `apply` updates `s.reminders`; `kickReminders()` placeholder no-op until slice 4), `links.go` (`relations()` sets `Reminder` before the early return, active = task live and unfinished; `equalRelations` compares it).
- Reuse: links pattern (`LoadLinks`, `Mutation.Link*`, step maps, generic `overlay`), `Service.apply`, `get`/`validClient`/`canonicalUUID`, `testutil.Fixed`.
- Unit tests to add (`internal/core/reminders_test.go`, table-driven, memStore + testutil clock): set/replace/clear/no-ops; errors (unknown, deleted, done, past/current minute, bad client); undo/redo of set/change/clear; complete → `Relations.Reminder` zero, uncomplete → back; delete → gone, undo → back; move and reorder keep it; undoing an older title edit after a reminder change never touches the reminder; ClearReminder on a completed task removes the hidden one (undo restores); store failure leaves memory and history unchanged.
- Acceptance tests to turn green: none yet (API stubs).
- Done when: `make lint`, `make test` green.
- Depends on: 0, E1

## Slice 3 — Reminder RPCs (SetReminder, ClearReminder, read model)
- ACs: AC-1, AC-2, AC-3 (clear part), AC-4, AC-5, AC-6, AC-7, AC-8 (cancel/restore part), AC-9 (cancel/restore part), AC-25
- Files: `internal/adapter/connectapi/server.go` (handlers; errors via `toConnectError`), `convert.go` (`taskToProto` sets `remind_at` from `rel.Reminder`, `snoozed_until` never set; request mapping), `test/acceptance/harness/helpers.go` (append: `SetReminder`, `ClearReminder`, `RemindAt(task)`), `test/acceptance/reminders/` tests already written by the test writer.
- Reuse: harness `Add`, `Complete`, `Uncomplete`, `Remove`, `Undo`, `Redo`, `Move`, `Watch`/`Upserted`, `SnapshotRange`; dependencies' handler shapes.
- Acceptance tests to turn green: AC-1, AC-2, AC-3 (set/clear without delivery check), AC-4, AC-5, AC-6, AC-7, AC-8/AC-9 (cancel + restore without delivery), AC-25.
- Done when: `make lint`, `make test`, `make breaking` green.
- Depends on: 2

## Slice 4 — The scheduler and WatchReminders
- ACs: AC-3 (nothing delivered), AC-8, AC-9 (late delivery after restore), AC-10 (core/API part), AC-12, AC-13, AC-24
- Files: `internal/core/reminders.go` (`WatchReminders` registration like `WatchPendingCount`; `watchReminders` goroutine on a background ctx, started by the first watcher, stopped by the last; `fireDue`: due = active with At ≤ Now sorted (At, id), one unrecorded `apply` with `ReminderClient`, on success send `DueReminder` (Late when Now − At ≥ `LateAfter`) to every watcher, a full watcher channel (64) is dropped and closed; store failure retries next wake; `kickReminders` buffer-1 kick from `apply` whenever a step touches reminders or a task's done/live state; wait via `waitFor(min(next−Now, reminderCheck))`); `connectapi` `WatchReminders` handler (register, send the empty opening message, forward; closed channel before ctx end → ABORTED); `test/acceptance/harness/helpers.go` (append `WatchReminders` → `ReminderWatcher` with `Next` that first reads the opening message); `test/e2e/server/server.go` passes `core.WithReminderCheck(50*time.Millisecond)`.
- Reuse: `pending.go` registration/stop pattern, `waitFor`, `apply(record=false)`, `testutil.Settable`, harness `NewClientWith`, `NewStack`/`Restart`.
- Unit tests to add: due ordering and single consumption with two watchers; Late flag; clock jump past several reminders (asleep) → all delivered once, late; kick on a new earlier reminder re-arms; inactive (done/deleted) never fires, restore after the time fires at once; overflow drops the watcher; store failure keeps reminders; last watcher stops the goroutine (no leak, like the day watcher tests).
- Acceptance tests to turn green: AC-3 (no delivery after clear), AC-8, AC-9 (late after restore), AC-10 (WatchReminders + consumed in the snapshot), AC-12 (`Stack.Restart` with an overdue reminder → delivered late once, not again after another restart), AC-13 (settable clock jump), AC-24.
- Done when: `make lint`, `make test` (`-race`) green.
- Depends on: 3, E2

## Slice 5 — notify adapter and shell wiring
- ACs: AC-10 (delivery), AC-11, AC-15, AC-16 (snooze part), AC-21
- Files: `internal/adapter/notify/notify.go` + `notify_test.go` (`Run`: Send per due reminder with `Body` ("Was due 09:00" / "Was due Mon 09:00", "Untitled task" title), Withdraw on complete/remove via `Subscribe` for delivered IDs, Authorize once in its own goroutine (first active reminder seen in a change event, or first due), resubscribe with bounded backoff when either channel closes; `Respond`: snooze → `SetReminder` with `ShellClient` at `domain.SnoozeAt`, errors at Debug); `domain.SnoozeAt` implemented in slice 2 already; `main.go` (`notify.Run` at `ApplicationStarted` on a ctx cancelled in `OnShutdown`; responses: action IDs → `domain.Snooze` → `notify.Respond`; `DEFAULT_ACTION` → `Show`/`Focus` + `reveal` event `{id, day}` from `UserInfo`, kept until `shell:ready` if the UI isn't ready; `notifications:check` → `CheckNotificationAuthorization` → `notifications:status`; after Authorize push the status; `notifications:settings` → `/usr/bin/open` with the fixed `x-apple.systempreferences:com.apple.Notifications-Settings.extension?id=<bundle id>` URL); `test/e2e/server` (per-reset ctx running `notify.Run` with a recording notifier; `GET /__e2e/notifications` (sent + withdrawn), `POST /__e2e/respond` {taskId, snooze} → `notify.Respond`; cleared on reset); `test/e2e/fixtures.ts` helpers `notifications(page)`, `respond(page, id, snooze)`.
- Reuse: `dockbadge` port/fake/Warn idiom and tests; e2e `/__e2e/reports` pattern.
- Unit tests to add: as listed in design (slow Authorize with a blocking fake, closed channels resubscribe, Send error logged with task id only, blank title, Withdraw on complete and on remove only for delivered IDs, Respond success/precondition/not-found, Body today/other day/not late).
- Acceptance tests to turn green: none new (core already); e2e for AC-10 (a reminder set through the API is recorded by the e2e notifier at its time via `setNow`) and AC-11, AC-15, AC-16 (snooze on a completed task sets nothing).
- Real-app check (human): a real alert at its time with the app's window closed; Snooze from the Options menu; permission prompt only on first set (AC-21); completing the task withdraws the alert.
- Done when: `make lint`, `make test`, `make build`, `E2E_PORT=<n> make test-e2e` green.
- Depends on: 1, 4

## Slice 6 — Reminder chip on rows (store + display)
- ACs: AC-20
- Files: `ui/src/lib/time.ts` (+ tests: `shortTime`, `reminderLabel` today/other day/>6 days, `isSoon`, `combine`), `ui/src/lib/minute.svelte.ts` (minute ticker: timer to the next minute + 30 s check; + test), `ui/src/lib/stores/tasks.svelte.ts` (`setReminder`/`clearReminder` ops through `#intent`, `#call`, `#predict`; `reminderOf`; UndoMirror rule: non-reminder steps keep the current `remindAt`; tests incl. rollback), `ui/src/lib/components/TaskRow.svelte` (right-edge reminder slot per option B v2: chip `button.glyph`-idiom with full-size 14 px bell + time, accent when `isSoon`; when unset, a quiet 14 px bell button in the same spot, visible on row hover/selection; on compact rows the unset bell renders only while hovered (pointerenter/leave state), the set chip always; expanded row line "Reminder · <date at time> · Change · Remove" / "Add reminder"; props `onreminder`, `now`), `TaskList.svelte`/`DayCell.svelte`/`CalendarGrid.svelte` pass the props (clicking opens nothing yet: `onreminder` wired to a no-op until slice 7).
- Reuse: row glyph button idiom, `Today`, `timestampDate`, existing compact-row styles, `Reveal` (no extra rows rendered).
- E2E (`test/e2e/reminders-row.spec.ts`): AC-20 (seeded reminders via `rpc` show in list, week and month; consumed via `setNow` → chip disappears without reload). UI undo/redo (AC-6) is covered in slice 7, where the UI sets reminders.
- Check ARIA names against existing locators (e.g. "Reminder" vs nothing similar; list in the slice report).
- Done when: `make lint`, `make test`, `E2E_PORT=<n> make test-e2e` green; tenet 9 perf specs unchanged.
- Depends on: 3, 4

## Slice 7 — The reminder picker
- ACs: AC-17, AC-18, AC-19, AC-22, AC-6 (UI)
- Files: `ui/src/lib/components/ReminderPopover.svelte` (on `Popover`; 2×2 quick-choice chips as a `role=listbox` grid owning focus with `aria-activedescendant`; ←/→/↑/↓, Enter, `1`–`4`; Remove reminder + Backspace; head line; `MiniCalendar`; time `<input type=time>` with −15/+15; Set disabled unless future; "notifications are off" hint from `shell.notificationsAllowed` with a link calling `shell.openNotificationSettings()`; calls `shell.checkNotifications()` on open), `ui/src/lib/components/MiniCalendar.svelte` (on `monthGrid`, past days disabled, month step), `ui/src/lib/time.ts` `quickChoices` (+ vitest table: 14:20 Tue, 16:59/17:00 boundary, Monday, Sunday, month end), `TaskList.svelte` and `CalendarGrid.svelte` (`r` key, state `reminding = {id, anchor}` like `linking`, rendered after the region, closes on selection change/day change; row chip/bell click opens it; hints gain `r`), `App.svelte` (creates `wailsShell()` and passes it down; `fakeShell` in tests), `ui/src/lib/shell.ts` `wailsShell()` status/check/settings via `Events` (rejections caught).
- Reuse: `Popover`, `placePopover`, `LinkPopover` listbox/`keepFocus`/`move()` patterns and CSS, `monthGrid`, `Hints`, `#task-{id}` anchor lookup (echo rows `-{slot}`).
- Unit tests: vitest for `quickChoices`, `MiniCalendar`, `ReminderPopover` key handling with `fakeShell`.
- E2E (`test/e2e/reminders-picker.spec.ts`, `test/e2e/fixtures.ts` helper `shellEvent(page, name, data)` → `window._wails.dispatchWailsEvent`): AC-17 (fixed NOW Tue 09:00: In 1 hour 10:00, Later today 18:00, Tomorrow 09:00, Next week Mon Dec 7 09:00; `setNow` 17:00 → Later today hidden; a Monday case), AC-18 (keys, `1`–`4`, click, Backspace, Esc, chip/bell click, expanded-row control; list, week and month), AC-19 (calendar + time; past disabled), AC-22 (`shellEvent("notifications:status", {allowed:false})` → hint shown), AC-6 (⌘Z / ⌘⇧Z after a pick).
- Done when: `make lint`, `make test`, `E2E_PORT=<n> make test-e2e` green.
- Depends on: 6

## Slice 8 — Reveal from a notification click
- ACs: AC-14, AC-16 (click part)
- Files: `ui/src/lib/view.svelte.ts` (`reveal(id, day)`, `pendingReveal`), `TaskList.svelte` (honours `pendingReveal` in its offset effect: once `store.tasks.has(id)` select + scroll into view; a missing or done task → today, nothing selected; clears the `/` filter if it hides the task), `App.svelte` (`shell.onReveal` → `view.reveal`; `shell.ready()` after mount), `shell.ts` (`onReveal`, `ready` via Events), pending duty: `TaskList`/`CalendarGrid` `select`/`expand`/`edit` ignore IDs not in `store.tasks`, and TaskRow's blank-title guard before the notes toggle is dropped (conventions' Do-NOT-imitate row).
- Reuse: `ViewState.focusDay/switchTo`, `store.cover`, carried-over rule (`dayOrder`/`InRange` mirror), App's selection scroll.
- E2E (`test/e2e/reminders-reveal.spec.ts`): AC-14 (from week view and from another day: `shellEvent("reveal", {id, day})` → list view, the right day, row selected and visible; a carried-over task → today), AC-16 (deleted/done task → today, nothing selected); the existing notes-glyph tests stay green after the guard move.
- Real-app check (human): click a real alert with the window hidden and with the app quit (launch by click).
- Done when: `make lint`, `make test`, `E2E_PORT=<n> make test-e2e`, `make build` green.
- Depends on: 5, 7

## Slice 9 — Docs, ADR and final real-app verification
- ACs: all (README completeness), AC-23 (human part)
- Files: `docs/adr/NNNN-reminders-and-notifications.md` (number re-checked; HTML-comment license header copied from a recent ADR; the 4 decisions in design.md → Proposed ADRs, incl. the widened UI ↔ shell rule), `docs/architecture.md` (reminders entity, scheduler, notify adapter row and depguard rule, the UI ↔ shell events boundary, snooze line replaced), `docs/design.md` (`r` in the key tables incl. the list's; compact rows also show the reminder chip; the reminder chip/bell and picker), `TaskList.svelte` header key comment, `test/acceptance/reminders/README.md` (every AC: ID, name, Given/When/Then, where tested: acceptance / unit / e2e / human).
- Human verification on the worktree's own bundle (learnings recipe; quit by path/PID): permission prompt on first set only; Alerts style default on a fresh bundle id; alert at its time with the window closed; title only; Snooze 10 min / 1 h / Until tomorrow from Options; click with window hidden and with the app quit lands on the selected task; complete withdraws; missed-while-quit delivered late on launch; notifications-off hint and its settings link.
- Done when: `make check` clean after commit, `make lint`, `make test`, `E2E_PORT=<n> make test-e2e`, `make build`; human checklist answered.
- Depends on: 8

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 set + watcher sees it | 3 |
| AC-2 replace | 3 |
| AC-3 clear | 3 (clear), 4 (nothing delivered) |
| AC-4 past rejected | 3 (protovalidate cases may pass from 0) |
| AC-5 only unfinished; subtasks | 3 (subtask case: core unit test in 2 unless subtasks is merged at build time) |
| AC-6 undo/redo | 3 (API), 7 (UI e2e) |
| AC-7 move keeps | 3 |
| AC-8 complete cancels/restores | 3 (cancel/restore), 4 (late delivery) |
| AC-9 delete cancels/undo restores | 3 (cancel/restore), 4 (late delivery) |
| AC-10 delivery | 4 (API), 5 (notifier + e2e + human) |
| AC-11 withdraw | 5 |
| AC-12 missed while quit | 4 |
| AC-13 missed while asleep | 4 |
| AC-14 click → task | 8 (e2e) + 9 (human) |
| AC-15 snooze | 5 (unit + e2e) + 9 (human) |
| AC-16 stale actions | 5 (snooze), 8 (click) |
| AC-17 quick choices | 7 |
| AC-18 picker keys/mouse | 7 |
| AC-19 custom date & time | 7 |
| AC-20 row glyph | 6 |
| AC-21 permission at first use | 5 (unit) + 9 (human) |
| AC-22 notifications-off hint | 7 |
| AC-23 Alerts default | 1 (plist-check) + 9 (human) |
| AC-24 persist across restarts | 4 |
| AC-25 old snooze retired | 3 |

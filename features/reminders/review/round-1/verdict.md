# Round 1 verdict: FIX
All checks pass (lint, test, build, breaking). I checked every major finding against the code, and each one holds up. There is one real correctness bug: a burst of more than 64 due reminders loses notifications. The other three majors are duplication that the project conventions say must not ship: the TS ticker, an acceptance helper and the e2e helpers. All of them are cheap to fix and none needs a design or spec change.

## Fix brief

### FX-1 (from PRAC-1): stop losing due reminders when a burst is bigger than a watcher's buffer
- **Where:** `internal/core/reminders.go`, `fireDue` (about lines 186-206), with `reminderBuffer = 64`.
- **Problem:** `fireDue` deletes every due reminder from the store in one `apply`, then sends them to the watchers without blocking. A watcher whose buffer is full is dropped. With 65 or more reminders due at once, `notify.Run` is dropped partway through the burst. That happens after a long quit, or after undoing a bulk complete or delete past the reminders' times. The scheduler stops, `notify` watches again, and the rest of the burst is already gone from the store, so those reminders are never notified. I confirmed this in the code.
- **Expected outcome:** every due reminder is delivered at most once, and no reminder is consumed unless it is also handed to the watchers. One way: limit each pass to the free buffer space of the fullest watcher (`min(cap-len)` across watchers), consume in (At, id) order, and re-arm at once (`minWait`/kick) while any due reminders remain. Add a core unit test with more than `reminderBuffer` due reminders and a slowly draining watcher, asserting that every reminder is eventually received exactly once.

### FX-2 (from ARCH-1, CONS-2): one reactive boundary ticker for `Today` and `Minute`
- **Where:** `ui/src/lib/minute.svelte.ts` and `ui/src/lib/today.svelte.ts`.
- **Problem:** `Minute` is a line-for-line copy of `Today`: the same `$state` date, 30 s check interval, `start`/`stop`, and tick-and-re-arm logic. Only the "same period" check and the delay to the next boundary differ. The design extracted the Go twin (`waitFor`) but not this one.
- **Expected outcome:** a single ticker implementation (for example `ui/src/lib/ticker.svelte.ts`) that takes the same-period predicate and the ms-until-next-boundary function. `Today` and `Minute` become thin instances or wrappers, and their public API (`date`, `start`, `stop`) and the existing tests for both keep passing unchanged.

### FX-3 (from ARCH-2, CONS-3 context): move the generic acceptance snapshot helpers into the harness
- **Where:** `test/acceptance/reminders/helpers_test.go:75-90` (`all`, `read`) and `test/acceptance/subtasks/helpers_test.go:44-55` (`all`, `get`).
- **Problem:** `all` is byte-identical in both feature folders. reminders' `read(t, c, id)` and subtasks' `get` are the same "find a task by id or fail" helper. `conventions.md:91` says generic helpers belong in `harness/helpers.go`.
- **Expected outcome:**
  - Add `harness.All(t, c)` and a find-by-id-or-fail helper (for example `harness.Task`) to `test/acceptance/harness/helpers.go`.
  - Migrate the reminders and subtasks folders to them and delete the local copies.
  - Leave `dependencies/helpers_test.go` as it is: it is pre-existing and uses its own snapshot type. Migrating it is optional.
  - No assertions in the acceptance tests change.

### FX-4 (from CONS-1): move the shared reminder e2e helpers out of the specs
- **Where:** `test/e2e/reminders-picker.spec.ts:38-62`, `test/e2e/reminders-row.spec.ts:24-39`, `test/e2e/reminders-notify.spec.ts:34-48`.
- **Problem:**
  - `chip(row)` and `listRow(page, title)` are byte-identical in the picker and row specs.
  - `seedReminder` is defined twice with different signatures.
  - `remindAt` (picker) and `reminderOf` (notify) are two copies of the same `GetSnapshot` read of a task's `remindAt`.
  - The convention says a helper used by two or more specs lives in `fixtures.ts` (or `calendar.ts` for locators).
- **Expected outcome:**
  - Each helper is defined once: `chip` and `listRow` in `calendar.ts`, and one `seedReminder(page, id, at)` plus one `remindAt(page, id, day)` in `fixtures.ts`. The row spec's add-a-task-then-remind case can be `seedTask` followed by `seedReminder`, or a clearly named variant.
  - Delete the inline copies. Every reminders e2e spec still passes.

### FX-5 (from PRAC-3): keep the picker's highlighted choice valid when the choices shrink
- **Where:** `ui/src/lib/components/ReminderPopover.svelte` (`active` at about :81, `move` at :124).
- **Problem:** if the picker is open across 17:00 with the 4th chip highlighted, "Later today" drops out and `choices[active]` becomes undefined. Enter then does nothing and `aria-activedescendant` is unset until an arrow key is pressed. I confirmed this from the code.
- **Expected outcome:** the highlighted choice always points at an existing choice after the list changes, either by clamping the index or by tracking the highlight by `key`. Add a unit test that crosses 17:00 with the last chip highlighted.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-2 | minor | A stopping scheduler can take a kick meant for its replacement | The window is tiny (notify waits at least 100 ms before watching again) and the worst case is a delay of 30 s or less. The fix (a kick channel per run) is simple, so do it if FX-1 restructures the scheduler anyway. Otherwise it goes in the final report. |
| ARCH-3 | minor | `notify.Response.Open` is never set in production | It is dead but harmless. Remove it when notify is next touched. |
| UX-1 | minor | Digit keys 1-4 change meaning after 17:00 | The design gate approved "keys 1-4" on the filtered chips. Fixed key slots would be a design change. Noted for the human. |
| UX-2 | minor | The Set button is disabled with no explanation | A polish item. The behaviour required by AC-19 (a past time cannot be confirmed) is met. |
| UX-3 | minor | A task with an empty title gives the popover an empty accessible name | A one-line polish fix. Fold it in with FX-5 if convenient. |
| UI-1 | minor | The bell SVG is copied into two components | This matches how the project already inlines its glyphs. |
| UI-2 | minor | Literal font sizes and radii instead of tokens | The same values are already used elsewhere and there is no sub-13px token. That is a project-wide token decision. |
| CONS-3 | minor | `setReminderErr` and `clearReminderErr` wrap the same RPC as the harness helpers | The reviewer says they are justified: the error tests need the raw error and an unset timestamp. |
| SPEC-1 | minor | The human real-app checklist has no recorded results | This is a human step by design, not a code fix. It must be completed and recorded before merge. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Re-review scope for next round
- **practices:** PRAC-1 and PRAC-3, checking the burst fix for at-most-once delivery and new races.
- **architecture:** ARCH-1 and ARCH-2.
- **consistency:** CONS-1 and CONS-2. It is also always in scope.
- **test:** the new core burst test and the ticker tests.
- **practices** is always in scope as well (already listed above).

The full e2e run for this round was still running in the background when I wrote this. If it reports a failure other than the known `@perf` swipe flake, treat that failure as a fix item too.

## Learnings candidates
- **Bounded streams that consume before sending:** a scheduler that consumes items and then sends them to bounded watchers that are dropped when full loses whatever doesn't fit. Each consumed batch must fit the free space of the slowest watcher. This belongs in the Go stack review checklist next to the Subscribe drop rule. (PRAC)
- **Reuse analysis across languages:** when a design extracts a helper in one language to avoid a second copy (Go `waitFor`), its reuse analysis must also check the same mechanism in the other language (TS `Today` → `Minute`). (ARCH)
- **E2E helpers within one feature:** a feature with several specs defines its shared locators and seeds in `fixtures.ts` or `calendar.ts` from the first spec that needs them. The "two or more specs" rule was missed inside a single feature. (CONS)
- **Acceptance helpers on parallel branches:** branches built in parallel each add the same generic acceptance helper. After merging main, grep the feature helpers against every other feature folder. (ARCH-2, the fourth occurrence)
- **Stale brain:**
  - `architecture.md` is missing notify in the layer table, dependency rules and wiring line, `testutil` as a leaf denied to production code, and ADR 0024's `ShellBridge` shell-facts rule.
  - `abstractions.md` is missing `waitFor`, `testutil.Fixed`/`Settable`, the notify adapter, `ShellBridge`/`wailsShell`/`fakeShell`, `Minute` (or the ticker), `time.ts`, `ReminderPopover`, `MiniCalendar`, `fromDayKey`, and the reminder harness and e2e helpers. (ARCH, CONS, UI)
- **Error code for clock checks:** in `conventions.md` → Errors, a check against the server clock (for example "`remind_at` not after the current minute") is stateless and returns INVALID_ARGUMENT. `SetReminder` is the example. (API)
- **Missing small font token:** the sub-13px font sizes (11.5px and 12px, used in four components) have no token. (UI)

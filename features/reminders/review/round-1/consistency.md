## Reviewer: consistency & duplication
## Scope checked
I listed every unit the diff adds in Go (core, notify, store, harness, testutil, `main.go`), TypeScript (`minute`, `time`, `shell`, `MiniCalendar`, `ReminderPopover`, the row and list wiring) and e2e (specs and fixtures). I searched the codebase for near-copies with grep and by reading the exemplars, and checked each convention against `conventions.md`. Nothing was run: this was a read-only review and I did not rerun `checks.md`.

Items I checked and found fine:
- `waitFor` was extracted from the day watcher and `pending.go` uses it too.
- `internal/testutil` replaced every `fixedClock` and settable clock copy, as the "Do NOT imitate" table required.
- `openNotificationSettings` can't reuse `linkTarget`/`openExternal`, because that policy denies the `x-apple.systempreferences:` scheme.
- `MiniCalendar` reuses `monthGrid`, `addMonths` and `monthLabel`.
- The `r` handling in `TaskList` and `CalendarGrid` follows the existing `l` link-popover pattern.

## Findings
### CONS-1 [major] Reminders e2e specs copy their own helpers instead of sharing them in `fixtures.ts`
- Where: `test/e2e/reminders-picker.spec.ts:38,43,56`, `test/e2e/reminders-row.spec.ts:24,31,36`, `test/e2e/reminders-notify.spec.ts:34,39`
- Rule: `conventions.md`, Testing, "E2E practice": "A helper used by two or more specs lives in `fixtures.ts` … grep the specs for a helper's name before defining one." The "E2E across worktrees and specs" bullet repeats it.
- Evidence:
  - `chip(row)` is byte-identical in `reminders-picker` and `reminders-row`.
  - `listRow(page, title)` is byte-identical in the same two files.
  - `seedReminder` is defined twice with different signatures: `(page, id, at)` in `reminders-notify` and `(page, title, at, day?)` in `reminders-row`. Both wrap `rpc(page, "SetReminder", { clientId: SEED, … })`.
  - `reminderOf` (notify) and `remindAt` (picker) are two copies of a `GetSnapshot` call that reads a task's `remindAt`. One hardcodes the day and the other takes it as a parameter.
- Fix: move `chip`, `listRow`, a single `seedReminder(page, id, at)` plus a `seedTask`-then-remind variant, and one `remindAt(page, id, day)` into `test/e2e/fixtures.ts` (or `calendar.ts` for the locators, which are calendar-scoped). Delete the inline copies. List the new helpers in `abstractions.md` in the learn phase.

### CONS-2 [major] `Minute` is a near-copy of `Today`
- Where: `ui/src/lib/minute.svelte.ts:25-55` and `ui/src/lib/today.svelte.ts` (`Today`)
- Rule: review method, "≥2 near-copies now exist (including the new one) and the design didn't extract → major". The design's reuse table lists `Minute` as plain "new" (`design.md:248`) and doesn't discuss `Today`.
- Evidence: both classes have the same structure:
  - a `#date = $state(new Date())` field;
  - `CHECK_MS = 30_000`;
  - `start()` that calls `stop()`, ticks once and sets a `setInterval` check;
  - `stop()` that clears the timeout and the interval;
  - a private tick that compares the current period with the stored one, replaces `#date` if it changed, and re-arms a `setTimeout` for the next boundary.
  
  Only the boundary differs: midnight with `isSameDay` and `msUntilNextDay` for `Today`, and the minute floor for `Minute`.
- Fix: extract one reactive ticker, for example `Ticker(sameKey: (a, b) => boolean, msUntilNext: (now) => number)` in a shared module. `Today` and `Minute` become two thin instances, and `minute.test.ts` and the `Today` tests keep passing. The alternative is for the author to settle that the duplication is deliberate, with a reason in `settled.md`.

### CONS-3 [minor] Harness `SetReminder`/`ClearReminder` and the feature-local `*Err` variants wrap the same RPC
- Where: `test/acceptance/reminders/helpers_test.go:55-72` and `test/acceptance/harness/helpers.go` (`SetReminder`, `ClearReminder`)
- Rule: `conventions.md`, "Shared acceptance helpers": generic helpers go in the harness, feature folders keep only feature-specific ones.
- Evidence: `setReminderErr` and `clearReminderErr` build the same requests as the harness helpers and only return the error instead of calling `t.Fatalf`. Other features' error-path tests, such as dependencies' `link`, call the client directly. The wrappers can be justified here, because the error tests need the raw `connect` error with a `nil` timestamp, which the harness `SetReminder` can't send.
- Fix: acceptable as is. If you want less duplication, fold the error variants into the tests. Not required.

## Learnings candidates
- The e2e-helper rule ("two or more specs → `fixtures.ts`") was missed within a single feature that has several specs. Consider adding "a feature with several specs defines its shared locators and seeds in `fixtures.ts` or `calendar.ts` from the first spec that needs them".
- `abstractions.md` needs entries for `Minute`, `ShellBridge`/`wailsShell`/`fakeShell`, `MiniCalendar`, `time.ts` (`quickChoices`, `reminderLabel`, `combine`, `hhmm`), `fromDayKey`, `waitFor`, `internal/testutil` (`Fixed`/`Settable`), the `notify` adapter and the reminder acceptance and e2e helpers. The learn phase should add them.

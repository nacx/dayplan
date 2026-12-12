## Reviewer: test quality (TEST)
## Scope checked
I read spec.md, design.md and checks.md. I read the acceptance, core, domain and dockbadge tests and the acceptance helpers. I ran `git log` and `git diff 37826fc 91b0077` on `test/acceptance/dock-badge`. I ran `go test -race -count=1` on core, adapter/..., domain and the dock-badge acceptance package: all pass.

## Findings
### TEST-1 [minor] AC-7, AC-8 and AC-9 are not yet manually verified
- Where: /Users/nacx/src/dayplan/.factory/features/dock-badge/review/round-1/checks.md (Manual line); /Users/nacx/src/git-worktrees/dayplan-dock-badge/test/acceptance/dock-badge/README.md
- Rule: design.md "AC → component map" sets the test level for AC-7 to AC-9 as "manual, installed app", to be run before done.
- Evidence: checks.md reports only the badge label and an Apple Event quit as verified. Close and Cmd+W, Dock-click restore and keyboard Cmd+Q are marked "not yet verified". This is by design, since the main.go native paths can't run under `go test`. It is not a missing automated test.
- Fix: before done, run the README checklist on the installed app and record the results. The checklist should include the "close within the first moments after launch, before the window first shows" edge case that the `closed` guard on the startup fallback covers.

Everything else I checked is fine:
- **AC coverage:** AC-1 to AC-4 each have an acceptance test at the design's level. AC-3 covers add, complete, uncomplete, delete, undo and redo. Each watched value is compared to a fresh `GetPendingCount`. The domain table test `TestTaskPending` covers the subtask rule. AC-6 has `Label` and `Run` unit tests (0 → Remove, n → Set, error logged and retried, ctx cancel). Core unit tests cover the watch, unwatch, change, watch-again stale-baseline case, latest-value delivery to a slow reader, changes-only sending, day rollover and day-watcher lifecycle.
- **Acceptance integrity:** `test/acceptance/dock-badge` was added in 37826fc. The only later change is a README edit in 91b0077 that drops the snooze AC. That matches the withdrawal of AC-5, so nothing was weakened.
- **Strength:** the assertions check exact counts and exact call sequences. The tests use a fake `Badge` and a settable clock rather than mocks of the unit under test.
- **Flakiness:** the waits are bounded and condition-based (5 s and 10 s deadlines). The 1 ms sleep in `waitPendingDay` is a poll loop, not a fixed wait. The AC-4 and rollover tests use a 1 ms day check with a settable clock. There are no network, random or wall-clock dependencies. `TestUntilNextLocalMidnight` skips when tz data is missing, which is justified.

## Learnings candidates
- none

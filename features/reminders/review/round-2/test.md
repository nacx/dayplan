## Reviewer: test quality (TEST)
## Scope checked
I reviewed the round-2 diff 4a3dd7a..HEAD. That covered the acceptance tests (reminders and subtasks), `internal/core/reminders_test.go`, `ReminderPopover.test.ts`, the e2e reminders specs, the harness helpers and the new `ticker.svelte.ts`. I ran `go test -race -count=3 ./internal/core/` and `go test -race` on the reminders and subtasks acceptance packages. All passed. I did not rerun the UI or e2e tests. `checks.md` records the last e2e run: one `@perf` timing failure in `reorder-perf.spec.ts`, which passed when run alone. That test is unrelated to reminders.

## Findings
### TEST-1 [minor] The new ticker has no test of its own
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/ticker.svelte.ts
- Rule: Testing conventions (new shared helper code should be covered)
- Evidence: `minute.svelte.ts` and `today.svelte.ts` were refactored onto the new ticker. Only their existing `minute.test.ts` and `today.test.ts` cover it, and neither was changed. They pass, so the behaviour is covered indirectly, but there is no `ticker` test file.
- Fix: Optionally add a small `ticker.test.ts` covering the shared start and stop and the boundary tick. If the two existing tests already exercise those paths, no action is needed.

### TEST-2 [minor] The burst test paces reads with a real sleep
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders_test.go (`TestSchedulerBurstWaitsForSlowWatcher`, `time.Sleep(time.Millisecond)` in the read loop)
- Rule: Testing conventions on flakiness (sleeps, wall-clock time)
- Evidence: The test relies on the real `reminderDrain` of 100 ms, so a very slow CI machine could in theory drop the watcher. Three `-race` runs were stable.
- Fix: Optionally make the drain duration injectable, or leave it as is.

## Checks with no findings
- **AC coverage:** the edge cases are covered. The new tests add an exactly-once check, in-order delivery under a burst, the kept-for-next-watcher behaviour, kick channel lifecycle, the 17:00 drop-out of "Later today" while the picker is open, and the "Untitled task" name.
- **Acceptance-test integrity:** the acceptance changes are a pure refactor. The local `all` and `read` helpers moved to `harness.All(...).Task(...)`, and `Task` calls `t.Fatalf` when the task is missing. No assertion was removed or loosened, and no case was skipped. The e2e `remindAt` and `seedReminder` helpers moved into the fixtures. The UTC strings in the snooze assertions equal the earlier `+01:00` instants.

## Learnings candidates
- none

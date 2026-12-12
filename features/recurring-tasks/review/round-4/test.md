## Reviewer: test quality
## Scope checked
I read the spec, design, settled and round-4 checks, then looked at the integration diff `f0728f6..HEAD`. That covered the `recurring-tasks` acceptance tests, the reminders AC-25 rewrite, core `series_test.go` (SetPhase), the UI store tests, and the e2e spec. I used `git diff e17fe62..HEAD` on the acceptance files to look for weakening. I ran `go test -race -count=1` on `internal/core`, `internal/domain`, `test/acceptance/recurring-tasks` and `test/acceptance/reminders`; all passed. There are no sleeps or `waitForTimeout` in the new tests.

- **AC coverage:** every AC and edge case has a test at the level the design chose, including the new SetPhase(Done) generation and the series on SetReminder/ClearReminder responses.
- **Acceptance-test integrity:** the changes since `e17fe62` are the helper dedup (`wantDay` to `harness.WantDay`, `get` to `Snapshot.Task`, and so on) plus two additions, `TestAC2_SetPhaseDoneGeneratesTheNextOne` and `TestAC1_ReminderResponsesCarryTheSeries`. No assertions were removed, loosened or skipped.
- **Reminders AC-25 rewrite:** it is stricter, not weaker, and is authorised by the settled `[integration]` entry. It now checks that field 9 and the name are reserved, that the number is not reused, and that an old client sending field 9 has it dropped as an unknown field, with no unknown fields on any read.

## Findings
### TEST-1 [minor] No UI test or e2e for the status picker's Done on a recurring task's open occurrence
- Where: `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/stores/tasks.test.ts:2811` (the adopt tests cover only `complete` and `delete`). `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/test/e2e/recurring-tasks.spec.ts` has no SetPhase case.
- Rule: settled `[integration]` ("SetPhase(Done) from #43's status picker generates the next occurrence like CompleteTask") and AC-21's undo and adoption behaviour.
- Evidence: the core test `TestSetPhaseGeneratesOnlyOnDone` and the acceptance test cover the server side. In the UI, `setPhase` goes through the generic `#intent`/`#record` path (`tasks.svelte.ts:757-777`), so adoption of the generated occurrence is probably generic. Nothing pins it. The real-app check only exercised `x` and a waiting status. If `setPhase` Done failed to adopt the occurrence, Cmd+Z after picking Done would leave the next occurrence behind, and no test would catch it.
- Fix: add a vitest case in the "TaskStore series" describe, using the `seriesCore` fake with a `setPhase` handler. It should call `store.setPhase(open, Phase.DONE)`, check that the occurrence appears, and check that undo removes it and redo restores it. Optionally add one e2e that opens the status picker, picks Done, and checks the next occurrence appears.

### TEST-2 [minor] SetPhase(Done) generation is not undone or redone in core or acceptance tests
- Where: `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series_test.go:571` and `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/test/acceptance/recurring-tasks/generate_test.go:86`
- Rule: AC-14 says undo removes a generated occurrence and redo restores it with the same id.
- Evidence: neither SetPhase test calls Undo or Redo. AC-14 covers undo of `CompleteTask` and `DeleteTask` only. If SetPhase shares the `step` machinery, it should work. Nothing asserts it, though.
- Fix: in `TestSetPhaseGeneratesOnlyOnDone`, undo after the Done step and assert `assertTasks`/`assertSeries` match the earlier state. Then redo and call `wantGenerated`, as `TestDeleteGeneratesNextOccurrence` does.

## Learnings candidates
- When a new intent can complete a task (like `SetPhase(Done)`), the test list for "completion generates" should include every completion path at each level (core, acceptance, UI mirror, e2e), and undo and redo for each. Here the integration covered only the server's generate path.

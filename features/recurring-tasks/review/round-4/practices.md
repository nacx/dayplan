## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Round 4, integration focus (f0728f6..0add19b, mainly 6a18ca2, 0add19b, 8d1ef85, and the rebased parts the brief lists). I checked the SetPhase(Done) delegation against CompleteTask/WithPhase/generate, the server's series fill on SetPhase/SetReminder/ClearReminder, `Task.Occurrence`, which fields the next occurrence copies (no RemindAt, phase resets to Todo), and migration 0005 (the dropped column has no index, view or trigger). I also checked the reminders AC-25 rewrite, the acceptance-helper dedup (harness `SetPriority`/`DayKey`/`Snapshot.Task` match the removed copies), the Shift+R / r / Shift+S key handlers and how the popovers close each other in TaskList.svelte and CalendarGrid.svelte, and the UI store `#call`/`changed` path for setPhase. I ran `go vet ./internal/... ./test/...` (exit 0) in the worktree. I didn't rerun `make lint`: round-4 checks.md records it at exit 0 on 0add19b.
## Findings
### PRAC-1 [minor] No UI or e2e test that the status picker's Done adopts the generated occurrence
- Where: ui/src/lib/stores/tasks.test.ts:1269 (describe "TaskStore.setPhase"); test/e2e/recurring-tasks.spec.ts
- Rule: Settled [integration] "SetPhase(Done) from #43's status picker generates the next occurrence like CompleteTask"; settled [design] "the UI undo mirror adds core-returned tasks it didn't predict to the step"
- Evidence: Core (`TestSetPhaseGeneratesOnlyOnDone`, internal/core/series_test.go:569) and acceptance (`TestAC2_SetPhaseDoneGeneratesTheNextOne`) cover the rule. On the UI side, the `setPhase` case in `#call` (tasks.svelte.ts:879) goes through the shared `changed(res)` that also reads `upserted`/`series`, so it should work. But no vitest checks that `store.setPhase(id, Phase.DONE)` on an open occurrence lands the generated task and its series in the view and puts them in the same undo step. The generation tests at tasks.test.ts:2520 and 2816 only use complete and delete. The real-app check in checks.md used `x`, not the Shift+S picker's Done. Today this is safe only because setPhase uses the same generic path. A later change to the setPhase case (for example, building the change from `res.task` only) would break it with no test failing.
- Fix: Add one store test next to the existing "complete generates" test. Call `setPhase("a", Phase.DONE)` on an open occurrence, check that the generated occurrence and the updated series are in the view, and check that a single undo removes the occurrence and reopens "a".

No other findings. What I checked and found correct:
- **SetPhase(PhaseDone) delegation** (planner.go:404): it matches main's behaviour for non-series tasks. `WithPhase(Done)` is `Complete`, and an already-done task is still a no-op. Client validation runs twice, which does no harm.
- **Waiting statuses**: they never generate, and reopening from Done generates nothing.
- **SetReminder/ClearReminder/SetPhase responses**: all fill `Series` from `Result.Series`.
- **Migration 0005**: it can't fail on DROP COLUMN, because the `snoozed_until_day` column is in no index, view or trigger. 0001's only index is on (day, parent_id, rank).
- **AC-25 rewrite**: it checks the reserved number and name, and checks that the raw unknown field 9 is ignored and never echoed back.
- **Shift+R handlers**: they require `e.shiftKey`, like the existing `P` and `S`, and each popover closes the others. The one exception is that `openReminder` and `openStatus` don't close `linking`, but that was already the case on main before this branch.
## Learnings candidates
- none

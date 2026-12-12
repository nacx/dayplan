## Reviewer: spec compliance
## Scope checked
I checked the spec, settled.md, implementation-notes.md and checks.md against the full diff range (a297123..HEAD, 81 files). I looked at the acceptance test inventory (`test/acceptance/today-list`) and the e2e spec inventory (`test/e2e/*.spec.ts`), and confirmed the notes and title limits match between Go and the UI. I did not re-run the checks. I relied on checks.md for the round-2 results (lint, test, e2e 33/33, breaking, build and check all exit 0). I did not trace every UI path line by line; the e2e specs, which pass, cover the UI-level ACs.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | `tasks_test.go` `TestAC1_AddGoesToToday` |
| AC-2 | met | `tasks_test.go` `TestAC2_UpdateTitle` |
| AC-3 | met | `tasks_test.go` `TestAC3_UpdateNotes` |
| AC-4 | met | `tasks_test.go` `TestAC4_CompleteKeepsDayAndCreation` |
| AC-5 | met | `tasks_test.go` `TestAC5_Uncomplete` |
| AC-6 | met | `tasks_test.go` `TestAC6_Delete` |
| AC-7 | met | `undo_test.go` `TestAC7_UndoEachIntent` |
| AC-8 | met | `undo_test.go` `TestAC8_Redo` |
| AC-9 | met | `undo_test.go` `TestAC9_UndoPerClientOrdered` |
| AC-10 | met | `undo_test.go` `TestAC10_EmptyHistory` |
| AC-11 | met | `errors_test.go` `TestAC11_ErrorsChangeNothing`, plus `TestAC11_LimitsCountCharacters` added in round 1. Limits are in characters, as the spec says. |
| AC-12 | met | `snapshot_test.go` `TestAC12_PaginatedSnapshot` |
| AC-13 | met | `test/e2e/add.spec.ts` |
| AC-14 | met | `test/e2e/edit.spec.ts`. The carried-over case is covered by AC-25 and unit tests. |
| AC-15 | met | `test/e2e/edit.spec.ts` (Cmd+Z restore test enabled in slice 9) |
| AC-16 | met | `test/e2e/notes.spec.ts` |
| AC-17 | met | `test/e2e/complete.spec.ts` |
| AC-18 | met | `test/e2e/show-completed.spec.ts` |
| AC-19 | met | `test/e2e/delete.spec.ts` |
| AC-20 | met | `test/e2e/undo.spec.ts` |
| AC-21 | met | `test/e2e/keyboard.spec.ts`. It now covers Space, `x`, `h`, Cmd+Z and Cmd+Shift+Z. |
| AC-22 | met | `test/e2e/never-wait.spec.ts` |
| AC-23 | met | `test/e2e/failure.spec.ts`. The notice has a live region and a self-dismiss timer. |
| AC-24 | met | `test/e2e/rollover.spec.ts`. A 30 s check plus a midnight timer, with `cover()` extending the loaded range. |
| AC-25 | met | `tasks_test.go` `TestAC25_AddAfterTask` |

Edge cases: all are covered. Failed undo and redo keep the step in history, as settled.md allows. The show-completed preference is a local UI preference only, as the spec requires. Non-goals: none were implemented (no reordering, search, sync or persisted undo).

## Findings
### SPEC-1 [minor] Stream resync with backoff goes beyond the spec text
- Where: `ui/src/lib/stores/tasks.svelte.ts`, the `#resync` code added in round 1 (FX-2).
- Rule: spec "Scope creep".
- Evidence: the spec does not describe automatic reconnection after a WatchChanges stream ends. It does require concurrent changes from other clients to arrive through WatchChanges and update the list. It is invisible to the user and internal, so the spec's concern about user-visible behavior or new options does not apply.
- Fix: none needed. Mention it in the final report as accepted resilience work.

## Learnings candidates
- none

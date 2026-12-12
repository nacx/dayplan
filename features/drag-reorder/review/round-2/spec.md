## Reviewer: spec-compliance
## Scope checked
Read spec.md, settled.md and implementation-notes.md. Traced `order.ts` (planMove, keyboardDrop), the TaskList and TaskRow wiring, the footer hint, and the acceptance and e2e spec inventory for round 2 (HEAD 57eb783, including the merge). I did not re-run the checks. checks.md reports lint, test, e2e (62 specs), build and check all at exit 0.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `test/acceptance/drag-reorder/move_test.go`; core move tests in `internal/core/planner_test.go` |
| AC-2 | met | `move_test.go`; `planMove` handles first/last via `at` in `ui/src/lib/order.ts:77-107` |
| AC-3 | met | `move_test.go`; core rewrites only the moved task (`Task.MoveTo`, `internal/domain/task.go`) |
| AC-4 | met | `move_test.go`; `order.ts:76-80` sets the day to the viewed day and keeps creation time |
| AC-5 | met | Traced: B dropped above X gives day=own, at="first", so the order is X, B, A (`order.ts:81-84`) |
| AC-6 | met | `order.ts:85-88`; `move_test.go` |
| AC-7 | met | `move_test.go`; completed tasks are included in `store.dayTasks` |
| AC-8 | met | `test/acceptance/drag-reorder/undo_test.go`; `internal/core/undo.go` |
| AC-9 | met | No-op returns null (`order.ts:109-113`); core no-op check; `TestMoveTaskNoOp` |
| AC-10 | met | `errors_test.go`; core `TestMoveTaskFails`. Subtask and tie cases are covered by unit tests (settled [build]) |
| AC-11 | met | acceptance watcher test in `move_test.go` |
| AC-12 | met | `test/e2e/reorder.spec.ts:48` |
| AC-13 | met | `reorder.spec.ts:78` (release outside, own place) and `:102` (Esc) |
| AC-14 | met | `reorder-keyboard.spec.ts:39`; the text-field guard is in TaskList, and `ui/src/lib/components/TaskList.svelte:598` lists the binding in the footer |
| AC-15 | met | `reorder-keyboard.spec.ts:75`; `keyboardDrop` boundary step (`order.ts:125-148`) traced for both cases |
| AC-16 | met | `reorder-keyboard.spec.ts:148` and `:164`; session and kind coalescing key in `undo.go` and `UndoMirror` |
| AC-17 | met | `reorder.spec.ts:196` (rollback notice); store tests in `ui/src/lib/stores/tasks.test.ts` |
| AC-18 | met | `reorder.spec.ts:165,181`; `reorder-keyboard.spec.ts:188,205`; full-day neighbours via `dayTasks` (`order.ts:93-107`) |
| AC-19 | met | `reorder-motion.spec.ts:83,110,126,146`; `ui/src/lib/flip.ts` uses transform only, with `--motion` at 0 under reduced motion |
| AC-20 | met differently (see SPEC-1) | `reorder-perf.spec.ts:103` |

Edge cases: all are covered. Tie neighbours show the quiet notice. A drag from a focused text field is refused (`canDrag` in TaskRow). Moves while filtered or with completed tasks hidden are covered. A drop onto an earlier day's full order is covered by the FX-1 fix and its tests. Non-goals: none were implemented. There is no nesting, no cell drop, no multi-select and no rebalancing.

## Findings
### SPEC-1 [minor] AC-20 budget tolerates one dropped frame
- Where: `test/e2e/reorder-perf.spec.ts` (budget about 32.3 ms worst gap, drop ≤ 32.3 ms)
- Rule: AC-20 says "no frame over 16 ms caused by our handlers".
- Evidence: The test allows one frame of slack (2 frames − 1 ms). implementation-notes slice 7 attributes this to the design's Risks. The design's Risks section is outside my inputs, so I could not confirm that. Measured gaps of 24–29 ms are in the tolerated range, so they pass the test but are not under 16 ms. The gaps are in-page rAF gaps, so they include browser and CI noise as well as our handlers.
- Fix: Confirm that the design's Risks section explicitly approved the relaxation. If it did, record it in settled.md. If it did not, note it in the final report, because the measured worst gaps exceed 16 ms.

### SPEC-2 [minor] Carried-over glyph is user-visible behavior the spec does not mention
- Where: `ui/src/lib/components/TaskRow.svelte` (`.glyph`, `aria-label="Carried over"`)
- Rule: scope creep check.
- Evidence: The spec never asks for it. settled.md [design] approves "carried-over glyph", so it is covered. Because the approval is from design, it is not blocking.
- Fix: None needed. Optionally add it to the spec's Behavior section so spec and shipped behavior match.

## Learnings candidates
- none

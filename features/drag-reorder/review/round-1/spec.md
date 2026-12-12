## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md and implementation-notes.md, and the diff bfa446f..HEAD. I traced the code paths in `internal/core/planner.go`, `internal/adapter/connectapi/server.go` and `convert.go`, `ui/src/lib/order.ts`, `ui/src/lib/stores/tasks.svelte.ts`, and `TaskList.svelte` and `TaskRow.svelte`. I also checked that the e2e and acceptance spec files for each AC exist. I did not re-run the test suites. I relied on checks.md (all green, including the perf spec at 24–29 ms against a 32.3 ms budget) and spot-traced the landing rule by hand.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `planner.go` MoveTask places the task between the neighbours using `RankBetween`. Covered by `test/acceptance/drag-reorder/move_test.go`. |
| AC-2 | met | An empty After/Before puts the task first or last (`planner.go`: `after=-1`, `before=len(sib)`). |
| AC-3 | met | Only `old.MoveTo(...)` is applied. The revision comes from `apply`. |
| AC-4 | met | The adoption branch in `order.ts` `planMove` (`day = own`) sends the viewed day. `MoveTo` keeps the creation time. |
| AC-5 | met | The `home === own` branch with `at = "first"` lands the task first among the day's own tasks. |
| AC-6 | met | The `groupOf(above/below) === home` branch keeps the task's own day. |
| AC-7 | met | `dayOrder` includes done tasks, so they count as neighbours. |
| AC-8 | met | The undo step stores the whole task, so an adopted day is restored. Covered by `undo_test.go`. |
| AC-9 | met | `planner.go` returns `Result{Task: old, Revision: s.revision}` with no step recorded. `planMove` also returns null on a no-op. |
| AC-10 | met | `ErrInvalid` for a missing client, a non-UUID neighbour, a self-neighbour, and a subtask as the moved task. `ErrNotFound` for an unknown task. `ErrPrecondition` for unknown, deleted, subtask or non-adjacent neighbours. `settled.md` [design] approves this mapping. |
| AC-11 | met | `apply` publishes a change event for the moved task only. Covered by acceptance tests. |
| AC-12 | met | `dnd.ts` and `TaskList.dropTask` call `store.move`. e2e is in `reorder.spec.ts`. |
| AC-13 | met | `onDrop` receives a null target on Esc or release outside the list, so `dropTask` returns without moving. `reorder.spec.ts` tests both cases. |
| AC-14 | met | `TaskList.keydown` handles Alt+Up/Down after the `isTextField` guard. `keyboardDrop` returns null at the list ends. |
| AC-15 | met | `keyboardDrop` and `planMove` handle the boundary. The row-crossed-into deviation in implementation-notes slice 3 gives the same AC-15 results and is recorded in `settled.md` [build]. |
| AC-16 | met | The run session combines with the step kind in the core (`undo.go`) and in `UndoMirror`. The run is cleared by other keys, pointer presses, drops and selection changes. A drag carries no session, so it stays a separate step. |
| AC-17 | met | `store.move` calls `#intent`, which predicts the move synchronously. A rollback shows the existing notice. A rank tie sets the notice without sending anything. |
| AC-18 | met | I traced `planMove` for both scenarios. The filter case gives D, A, B, C. The hidden-H case gives B, A, H. Neighbours are taken from the full-order group, so hidden rows keep their relative order. |
| AC-19 | met | `flip.ts` uses WAAPI on `transform` only, with `cssMs("--motion", 160)`. A `--motion` value of 0 skips the animation. One path covers local, undo and remote reorders. e2e is in `reorder-motion.spec.ts`. |
| AC-20 | met | `reorder-perf.spec.ts` seeds 200 tasks and checks the worst frame gap and the drop frame. `onHover` fires only when the target or edge changes. |

## Findings
No findings.

Non-goals: no nesting, no drop onto calendar day cells, no multi-select, no rebalancing, and no external drop. The `.dragging`, `.drop-*` and `ondrag` additions are the drag's visual feedback and are not new options. The carried-over glyph is not in spec.md. `settled.md` [design] approves it, so it is not scope creep. The deviations in implementation-notes (`keyboardDrop` boundary, `ondrag`, `play(still)`) change no user-visible behaviour beyond what is settled.

The real built-app drag is still unchecked by interaction (implementation-notes slice 4, checks.md). That is a manual verification gap, not a spec deviation.

## Learnings candidates
- none

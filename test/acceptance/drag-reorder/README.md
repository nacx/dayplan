<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Drag reorder: acceptance criteria

Every acceptance criterion of the drag-reorder feature and where it is tested. AC-1..AC-11 and the
API part of AC-16 are API-level tests in this folder (package `dragreorder_test`, one test per AC,
each marked with a `// AC-n: ...` comment). The UI parts (AC-12..AC-20, and the UI side of AC-5,
AC-6, AC-7 and AC-16) drive the real UI in `test/e2e` or the UI store and landing rule in vitest
(`ui/src/lib/order.test.ts`, `ui/src/lib/stores/tasks.test.ts`), each with a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Move between neighbours | Given a day with tasks A, B, C in that order, When the client moves C between A and B, Then the day reads A, C, B, and a fresh snapshot returns the same order. | acceptance: `test/acceptance/drag-reorder/move_test.go` (`TestAC1_MoveBetweenNeighbours`); unit (landing rule): `ui/src/lib/order.test.ts` |
| AC-2 | Move to first / to last | Given A, B, C, When the client moves C to the start, Then the order is C, A, B; When it then moves C to the end, Then the order is A, B, C. | acceptance: `move_test.go` (`TestAC2_MoveToFirstAndLast`); unit (landing rule): `ui/src/lib/order.test.ts` |
| AC-3 | Only the moved task changes | Given A, B, C, When B is moved after C, Then A's and C's stored rank and per-task data are unchanged, only B's position changes, and the response carries a revision greater than before. | acceptance: `move_test.go` (`TestAC3_OnlyTheMovedTaskChanges`) |
| AC-4 | Carried-over task adopts today | Given an unfinished task X from an earlier day and today's tasks A, B, When X is moved between A and B in today's list, Then X's day is today, the order is A, X, B, and X's creation time is unchanged. | acceptance: `move_test.go` (`TestAC4_CarriedOverTaskAdoptsToday`, also a task from an earlier day completed today); unit (landing rule): `ui/src/lib/order.test.ts` |
| AC-5 | Today task dropped into the carried-over block | Given carried-over task X and today's A, B, When B is dropped above X, Then B stays on today and the order is X, B, A. | acceptance (API with the resulting neighbours): `move_test.go` (`TestAC5_TodayTaskIntoCarriedOverBlock`); unit (landing rule): `ui/src/lib/order.test.ts` |
| AC-6 | Reorder within the carried-over block keeps days | Given carried-over X1, X2 from the same earlier day, When X2 is moved before X1, Then both keep their day and the order is X2, X1. | acceptance: `move_test.go` (`TestAC6_ReorderWithinCarriedOverKeepsDays`); unit (landing rule, with a task completed on the earlier day between them): `ui/src/lib/order.test.ts`, `ui/src/lib/stores/tasks.test.ts`; e2e: `test/e2e/reorder-keyboard.spec.ts` |
| AC-7 | Completed tasks are movable and are neighbours | Given A, done task D, B with show completed on, When D is moved after B, Then the order is A, B, D and D stays done; When A is moved between B and D, Then the order is B, A, D. | acceptance: `move_test.go` (`TestAC7_CompletedTasksMoveAndAreNeighbours`); unit (landing rule): `ui/src/lib/order.test.ts`; e2e (drag): `test/e2e/reorder.spec.ts` |
| AC-8 | Undo and redo a move | Given a move of C between A and B, When the client undoes, Then the order is A, B, C again (and an adopted task returns to its original day); When it redoes, Then the order is A, C, B. | acceptance: `undo_test.go` (`TestAC8_UndoAndRedoAMove`); core unit: `internal/core/planner_test.go` (`move` row of `TestUndoRedoEachIntent`) |
| AC-9 | No-op move records nothing | Given A, B, C, When B is moved between A and C, Then nothing changes, the revision stays the same, and no undo step is recorded. | acceptance: `move_test.go` (`TestAC9_NoOpMoveRecordsNothing`); core unit: `internal/core/planner_test.go` (`TestMoveTaskNoOp`); unit (landing rule returns no move): `ui/src/lib/order.test.ts`; e2e (drop on its own place): `test/e2e/reorder.spec.ts` |
| AC-10 | Errors | When the moved task is unknown or deleted, Then the call fails with not found and nothing changes. When a neighbour is unknown, deleted, a subtask, the task itself, or neighbours aren't adjacent or on the target day, Then the call fails with invalid argument / failed precondition and nothing changes. A missing `client_id` fails validation. | acceptance: `errors_test.go` (`TestAC10_MoveErrorsChangeNothing`, `TestAC10_StaleNeighboursFailPrecondition`); the subtask-neighbour cases in core unit tests (`internal/core/planner_test.go`, `TestMoveTaskFails`). Since subtasks (ADR 0019), moving a subtask is no longer invalid argument: it reorders among its siblings, and a top-level neighbour of a subtask is failed precondition (`test/acceptance/subtasks`, `TestAC13_MovingAParentIntoASubtaskPositionIsRejected`) |
| AC-11 | Other clients see moves | Given a client watching changes, When another client moves a task, Then the watcher receives the change for the moved task only. | acceptance: `move_test.go` (`TestAC11_OtherClientsSeeMoves`) |
| AC-12 | Drag and drop reorders | Given A, B, C in today's list, When the user drags C and drops it between A and B, Then the list shows A, C, B immediately and after a reload. | e2e: `test/e2e/reorder.spec.ts` |
| AC-13 | Cancelled drag changes nothing | Given a drag in progress, When the user presses Esc or releases outside the list, Then the order is unchanged and no undo step is recorded. | e2e: `test/e2e/reorder.spec.ts` |
| AC-14 | Keyboard move | Given B selected in A, B, C, When the user presses Alt+Up, Then the list shows B, A, C with B still selected; When Alt+Down is pressed twice, Then it shows A, C, B. Alt+Up on the first row and Alt+Down on the last row do nothing. Nothing happens while a text field is focused. | e2e: `test/e2e/reorder-keyboard.spec.ts`; unit: `ui/src/lib/order.test.ts` (`keyboardDrop`) |
| AC-15 | Keyboard moves across the carry-over boundary | Given carried-over X above today's A, When X is selected and Alt+Down is pressed, Then X is first among today's tasks (no longer marked carried over) and stays selected. Given A first among today's tasks below carried-over rows, When Alt+Up is pressed on A, Then nothing changes. | e2e: `test/e2e/reorder-keyboard.spec.ts`; unit: `ui/src/lib/order.test.ts` (`keyboardDrop`) |
| AC-16 | Consecutive keyboard moves undo together | Given A, B, C, D with A selected, When the user presses Alt+Down three times and then Cmd+Z, Then the order is A, B, C, D again. Given a drag and then a keyboard move, Then Cmd+Z undoes only the keyboard move. | acceptance (API: moves in one `move_session`, then Undo): `undo_test.go` (`TestAC16_MoveSessionIsOneUndoStep`); core unit: `internal/core/planner_test.go` (`TestUndoMoveSessionIsOneStep`, `TestUndoEditAndMoveSameSessionAreTwoSteps`); store test: `ui/src/lib/stores/tasks.test.ts`; e2e: `test/e2e/reorder-keyboard.spec.ts` |
| AC-17 | Optimistic with rollback | When a move is made, Then the list shows the new order in the same frame, without waiting on the server; When the server rejects the move, Then the task returns to its previous place and the quiet inline rollback notice appears. | store test: `ui/src/lib/stores/tasks.test.ts`; e2e (`failNextWrites`): `test/e2e/reorder.spec.ts` |
| AC-18 | Moving with a filter or hidden completed tasks | Given A, B, C, D where the filter shows only A and D, When D is moved above A (by Alt+Up or drag), Then after clearing the filter the order is D, A, B, C. Given hidden completed task H between A and B, When B is moved by Alt+Up, Then it lands before A, and after showing completed the order is B, A, H. | unit: `ui/src/lib/order.test.ts`; store test: `ui/src/lib/stores/tasks.test.ts`; e2e: `test/e2e/reorder.spec.ts` (drag), `test/e2e/reorder-keyboard.spec.ts` (keyboard) |
| AC-19 | Motion | When a reorder happens (drop, keyboard move, undo, or a remote move), Then the rows that change place animate with FLIP over 160 ms using only transform/opacity; with `prefers-reduced-motion`, Then they jump without animation. | unit: `ui/src/lib/flip.test.ts`; e2e: `test/e2e/reorder-motion.spec.ts` |
| AC-20 | Drag performance budget | Dragging over a list of 200 tasks keeps 60 fps (no frame over 16 ms caused by our handlers), and the drop is applied within one frame. | e2e (`@perf`; in-page frame gaps over a 60-move drag across 200 rows, at most one dropped frame, and the drop on screen by the next frame): `test/e2e/reorder-perf.spec.ts`; unit (`planMove` budget over 1000 rows): `ui/src/lib/order.test.ts`; Go benchmark (the core's answer, off the frame path): `BenchmarkMoveTaskRPC` (`internal/adapter/connectapi/bench_test.go`, `make bench`) |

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

# Subtasks: acceptance criteria

Every acceptance criterion of the subtasks feature and where it is tested. AC-1..AC-21 are
API-level tests in this folder (package `subtasks_test`, one or more tests per AC, each marked with
a `// AC-n: ...` comment), driving the real stack through the generated client only. Fixtures are
made by a separate `seed` client, so the client under test starts with an empty undo history.
AC-22..AC-32 are UI behaviour, tested end to end in `test/e2e/subtasks*.spec.ts` (each with a
`// AC-n:` comment) by the UI slice named below.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Nest under the previous task | Given top-level tasks A, B in today's order, When B is nested under A, Then B is a subtask of A, the last of A's subtasks, with A's day, and the top-level order is just A. | acceptance: `nest_test.go` (`TestAC1_NestUnderThePreviousTask`, also after existing subtasks and expanding a collapsed parent) |
| AC-2 | Un-nest lands after the parent | Given A with subtasks S1, S2, S3 and a top-level task B after A, When S2 is un-nested, Then S2 is top-level directly after A and before B, and A keeps S1, S3 in that order. | acceptance: `nest_test.go` (`TestAC2_UnnestLandsAfterTheParent`) |
| AC-3 | One level only | Given A with subtask S1, and a top-level task B with subtask T1, When nesting B under A, or nesting any task under S1, Then the command is rejected (failed precondition) and nothing changes. | acceptance: `errors_test.go` (`TestAC3_OneLevelOnly`: NestTask, AddTask and MoveTask forms; `TestAC3_StaleUndoAndRedoKeepOneLevel`: an undo/redo made invalid by another client is rejected and kept) |
| AC-4 | Invalid nest targets | Given a task A, When nesting A under itself (invalid argument), or under an unknown id (failed precondition), or nesting an unknown id (not found), Then the command is rejected with that code and nothing changes. | acceptance: `errors_test.go` (`TestAC4_InvalidNestTargets`: NestTask, UnnestTask and AddTask-with-parent error codes, incl. the equal-ID invalid-argument rules) |
| AC-5 | No nesting under a done parent | Given a done task A and an open task B, When nesting B under A, Then it is rejected (failed precondition) and nothing changes. | acceptance: `errors_test.go` (`TestAC5_NoNestingUnderADoneParent`, `TestAC5_StaleUndoAndRedoUnderADoneParent`) |
| AC-6 | Create a sibling subtask | Given A with subtasks S1, S2, When a task is created after S1 as a subtask of A, Then A's subtasks are S1, new, S2, and the new task has A's day. | acceptance: `nest_test.go` (`TestAC6_CreateASiblingSubtask`) |
| AC-7 | Create a first subtask | Given a task A without subtasks, When a task is created as a subtask of A, Then it is A's only subtask with A's day. | acceptance: `nest_test.go` (`TestAC7_CreateAFirstSubtask`) |
| AC-8 | Nest, un-nest and re-parent are undoable | Given any successful nest, un-nest or re-parenting move, When undo, Then the task's parent, position and day are as before; When redo, Then they are as after. | acceptance: `undo_test.go` (`TestAC8_NestUnnestAndReparentAreUndoable`) |
| AC-9 | Subtasks keep their parent's day on moves | Given a carried-over parent P (earlier day) with subtasks S1, S2, When P is moved into today, Then P, S1, S2 all have today's day, S1 before S2, and one undo returns all three to the earlier day. | acceptance: `move_test.go` (`TestAC9_SubtasksKeepTheirParentsDayOnMoves`) |
| AC-10 | Nesting adopts the parent's day | Given a carried-over parent P from an earlier day and a task B of today, When B is nested under P, Then B has P's day; When B is then un-nested, Then B keeps P's day. | acceptance: `nest_test.go` (`TestAC10_NestingAdoptsTheParentsDay`) |
| AC-11 | Reorder among siblings | Given A with subtasks S1, S2, S3, When S3 is moved to between S1 and S2 with explicit neighbours, Then A's subtasks are S1, S3, S2 and the top-level order is unchanged. | acceptance: `move_test.go` (`TestAC11_ReorderAmongSiblings`, with `parent_task_id` unset and set) |
| AC-12 | Re-parent by move | Given A with subtask S1 and a top-level task B, When S1 is moved under B (or to top level between A and B), Then S1 is B's subtask (or top-level in that position) with the right day, in one undo step. | acceptance: `move_test.go` (`TestAC12_ReparentByMove`) |
| AC-13 | Moving a parent with subtasks into a subtask position is rejected | Given A with subtask S1 and a top-level B, When A is moved under B, Then it is rejected (failed precondition) and nothing changes. | acceptance: `errors_test.go` (`TestAC13_MovingAParentIntoASubtaskPositionIsRejected`, with the other MoveTask parent error codes) |
| AC-14 | Completing a parent cascades | Given P with subtasks S1 (done) and S2, S3 (open), When P is completed, Then P, S2, S3 are done and S1 is still done; one undo reopens P, S2, S3 and leaves S1 done. | acceptance: `complete_test.go` (`TestAC14_CompletingAParentCascades`) |
| AC-15 | Reopening a parent reopens what the cascade completed | Given AC-14's state after completing P, When P is reopened (not undo), Then P, S2, S3 are open and S1 stays done, in one undo step. | acceptance: `complete_test.go` (`TestAC15_ReopeningAParentReopensWhatTheCascadeCompleted`) |
| AC-16 | Completing the last subtask leaves the parent open | Given P with subtasks S1 (done) and S2 (open), When S2 is completed, Then S2 is done and P is open. | acceptance: `complete_test.go` (`TestAC16_CompletingTheLastSubtaskLeavesTheParentOpen`) |
| AC-17 | Reopening a subtask reopens a done parent | Given a done P with done subtasks S1, S2, When S1 is reopened, Then S1 and P are open and S2 stays done; one undo makes S1 and P done again. | acceptance: `complete_test.go` (`TestAC17_ReopeningASubtaskReopensADoneParent`) |
| AC-18 | Deleting a parent deletes its subtasks | Given P with subtasks S1, S2, When P is deleted, Then P, S1, S2 are gone from reads; one undo restores all three with their parent, order and day. | acceptance: `delete_test.go` (`TestAC18_DeletingAParentDeletesItsSubtasks`) |
| AC-19 | Deleting a subtask deletes only it | Given P with subtasks S1, S2, When S1 is deleted, Then P and S2 remain and S2 is P's only subtask. | acceptance: `delete_test.go` (`TestAC19_DeletingASubtaskDeletesOnlyIt`) |
| AC-20 | Collapsed flag persists and is not undoable | Given P with a subtask, When P is collapsed, Then reads report P collapsed (also after the app's data is reopened), and an undo right after does not expand P (it undoes the previous command instead). | acceptance: `collapsed_test.go` (`TestAC20_CollapsedFlagPersistsAndIsNotUndoable`, `TestAC20_CollapsedParent`, `TestAC20_SetCollapsedErrorsChangeNothing`) |
| AC-21 | Dock badge counts top-level only | Given today has an open top-level task P with two open subtasks, Then the pending count is 1. | acceptance: `pending_test.go` (`TestAC21_DockBadgeCountsTopLevelOnly`) |
| AC-22 | Subtasks render in place with a count (UI) | Given P with subtasks S1 (done) and S2 (open) and "show completed" off, Then S2 shows indented directly below P, S1 is hidden, and P shows `1/2` and a chevron; with "show completed" on, S1 shows dimmed in place. | e2e `subtasks.spec.ts` |
| AC-23 | Collapse and expand (UI) | Given an expanded parent P with its subtasks visible, When `c` (or the chevron) is used, Then its subtasks hide, the selection moves to P if it was on a subtask, and the state survives an app restart; `c` again shows them. | e2e `subtasks.spec.ts` |
| AC-24 | Notes above subtasks (UI) | Given P with notes and subtasks, When P's notes are expanded, Then the notes show directly below P and above its subtasks. | e2e `subtasks.spec.ts` |
| AC-25 | Tab / Shift+Tab on a selected row (UI) | Given top-level A (collapsed, with subtasks) then B selected, When Tab, Then B shows as A's last subtask, A is expanded, B stays selected; When Shift+Tab, Then B is top-level directly after A; Cmd+Z twice returns to the start. | e2e `subtasks.spec.ts` (also the sideways slide of the row's content) |
| AC-26 | Tab no-ops nudge (UI) | Given the first task of the day selected, or a task that has subtasks, or a subtask, or a task whose previous visible task is done, When Tab, Then nothing changes and no undo step is recorded (Cmd+Z undoes the previous command). | e2e `subtasks.spec.ts` (also Shift+Tab on a top-level task, and the still ring at reduced motion); the targets in `ui/src/lib/tree.test.ts` (`nestTarget`) |
| AC-27 | Typing flow builds subtasks (UI) | Given task A, When the user presses Enter on A's title, types "x", presses Tab, Enter, types "y", Enter, Then x and y are subtasks of A in that order, and the text field stayed focused throughout. Pressing Shift+Tab in the line for y before committing creates y as a top-level task after A. | e2e `subtasks.spec.ts` (A last, through the bar; A in the middle, with Shift+Tab; Tab/Shift+Tab in the title editor and Enter on a subtask); the line's targets in `ui/src/lib/tree.test.ts` (`lineNestTarget`, `blockEnd`) |
| AC-28 | Completing via keys and grace (UI) | Given P with open subtasks S1, S2 and "show completed" off, When `x` on S1, Then S1 hides after the grace period and P shows `1/2`; When `x` on P, Then P and S2 complete and P's block hides after the grace period. | e2e (slice 12) |
| AC-29 | Alt+arrows on subtasks stay in the parent (UI) | Given P with subtasks S1, S2 and S1 selected, When Alt+↑, Then nothing moves; When Alt+↓, Then the order is S2, S1; Alt+↓ on a parent moves it with its subtasks below the next top-level task. | e2e `subtasks.spec.ts` (also the nudge at the first/last sibling, a parent run past two tasks, and one Cmd+Z per run); the drop points and landings for every group shape in `ui/src/lib/order.test.ts` (`keyboardDrop over a tree`, `planMove under a parent`) |
| AC-30 | Drag to nest and un-nest (UI) | Given top-level A and B, When B is dropped on A's make-child zone, Then B is A's last subtask; When it is dragged into a top-level gap, Then it is top-level there; each is undone by one Cmd+Z. A task that has subtasks gets no make-child zone or subtask gap while dragged. | e2e `subtasks.spec.ts` (nest on the make-child zone and un-nest into a gap with one Cmd+Z each; drops between subtasks, a parent's bottom edge, a collapsed parent that opens; a dragged parent faded with its subtasks, with no make-child zone or subtask gap); every target shape in `ui/src/lib/order.test.ts` (`dragDrop over a tree`); a parent block drag at 60 fps in `reorder-perf.spec.ts` (`@perf`). **Human step:** drag to nest and un-nest in the real app (agents can't drag in Wails) |
| AC-31 | Filter shows matches with their parent (UI) | Given P "Release" with subtasks "Tag" and "Notes", When filtering `/tag`, Then P shows dimmed with only "Tag" under it; filtering `/release` shows P with both subtasks. | e2e (slice 12) |
| AC-32 | Enter on a parent adds a top-level task after its block (UI) | Given P with subtasks S1, S2 and top-level B after P, When Enter on P's title then typing "z" and Enter, Then z is top-level between P (with S1, S2) and B. | e2e `subtasks.spec.ts` (also Tab in that line below a collapsed P) |

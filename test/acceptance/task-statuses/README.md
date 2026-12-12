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

# Task statuses: acceptance criteria

Every acceptance criterion of the task-statuses feature (more status values for tasks, #35) and
where it is tested. AC-1..AC-11 are API-level tests in this folder (package `taskstatuses_test`,
one test per AC, each marked with a `// AC-n: ...` comment), driving the real stack through the
generated client only. Fixtures are made by a separate `seed` client, so the client under test
starts with an empty undo history. AC-12..AC-21 are UI behaviour, tested end to end in
`test/e2e/task-statuses.spec.ts` (each with a `// AC-n:` comment) by the UI slice named below.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Set a waiting status via API | Given a To do task, When a client sets its status to Waiting for review, Then the response and a later GetSnapshot show that status, and its priority, day, order, title, notes and links are unchanged. | acceptance: `statuses_test.go` (`TestAC1_SetAWaitingStatusViaAPI`) |
| AC-2 | Every status can be set via API | Given a task, When a client sets each of the six statuses in turn, Then each response shows the status it set. Setting Done sets the completion time, and leaving Done clears it. | acceptance: `statuses_test.go` (`TestAC2_EveryStatusCanBeSetViaAPI`, also Done straight to a waiting status) |
| AC-3 | Setting the current status is a no-op | Given a task in Waiting for feedback, When a client sets Waiting for feedback, Then the task is unchanged, no change event is published, and Undo does not revert an earlier action because of it. | acceptance: `undo_test.go` (`TestAC3_SettingTheCurrentStatusIsANoOp`) |
| AC-4 | Invalid requests | Given a task, When a client sets UNSPECIFIED or a value outside the enum, Then the call fails with INVALID_ARGUMENT. When the task id doesn't exist, Then it fails with NOT_FOUND. | acceptance: `errors_test.go` (`TestAC4_InvalidRequests`, also empty/invalid client and task ids and a deleted task) |
| AC-5 | Undo and redo | Given a To do task set to Needs follow-up, When the client undoes, Then it is To do again. When it redoes, Then it is Needs follow-up again. | acceptance: `undo_test.go` (`TestAC5_UndoAndRedo`) |
| AC-6 | Watchers see the change | Given a client watching changes, When another client sets a task to Waiting for review, Then the watcher receives the updated task with that status. | acceptance: `statuses_test.go` (`TestAC6_WatchersSeeTheChange`) |
| AC-7 | Existing phase RPCs on a waiting task | Given a task in Waiting for feedback: When StartTask is called, Then it is In progress. When StopTask is called, Then it is unchanged. When CompleteTask is called, Then it is Done. When UncompleteTask is called on it once done, Then it is To do. | acceptance: `statuses_test.go` (`TestAC7_ExistingPhaseRPCsOnAWaitingTask`) |
| AC-8 | Waiting tasks are open | Given a task in Waiting for review dated yesterday (relative to the fixed NOW), When today's snapshot is read, Then the task carries over into today. It counts in the pending (Dock badge) count, and a task it `blocks` is blocked. | acceptance: `statuses_test.go` (`TestAC8_WaitingTasksAreOpen`) |
| AC-9 | Waiting is not blocked | Given a task with no unfinished `blocks` prerequisites, When it is set to any waiting status, Then its `blocked` is false. | acceptance: `statuses_test.go` (`TestAC9_WaitingIsNotBlocked`, with no prerequisites and with a finished one) |
| AC-10 | Subtask cascade through any status change | Given a parent with one To do and one Waiting for feedback subtask: When the parent is set to Done via the status RPC, Then both subtasks are Done. When the parent is then set to Waiting for review, Then both subtasks are To do. | acceptance: `statuses_test.go` (`TestAC10_SubtaskCascadeThroughAnyStatusChange`) |
| AC-11 | Status survives a restart | Given a task set to Needs follow-up, When the app's store is reopened, Then the task is still Needs follow-up. | acceptance: `statuses_test.go` (`TestAC11_StatusSurvivesARestart`, every waiting status) |
| AC-12 | Open the picker with Shift+S and choose by number | Given a selected task in the day list, When the user presses Shift+S, Then a status picker anchored to the task's check lists the six statuses in order with the current one marked. When the user presses 4, Then the row shows Waiting for review (glyph and tag) at once. The picker closes, and the task stays selected with focus in the list. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5) |
| AC-13 | Choose with arrows and Enter, close with Esc | Given the picker is open on a To do task, When the user presses ↓ twice and Enter, Then the task is Waiting for feedback. Given the picker is open again, When the user presses Esc, Then it closes and the status is unchanged. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5) |
| AC-14 | Open the picker with the mouse | Given a task in the day list, When the user right-clicks its check, Then the picker opens for that task and the task is selected. Given a task in a waiting status, When the user clicks its tag, Then the picker opens. When the user clicks an item, Then that status applies. A plain left-click on the check still cycles the status. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5); real-app Ctrl+click is a manual check |
| AC-15 | Space, `s` and `x` on a waiting task | Given a task in Needs follow-up: When the user presses Space, Then it is In progress. Given it is back in Needs follow-up, When the user presses `s`, Then it is In progress. Given it is back in Needs follow-up, When the user presses `x`, Then it is Done. When the user presses `x` again, Then it is To do. | e2e: `test/e2e/task-statuses.spec.ts` (slice 3); `ui/src/lib/actions.test.ts` |
| AC-16 | Undo from the UI | Given a task the user set to Waiting for review through the picker, When the user presses Cmd+Z, Then the row shows its previous status. When the user presses Cmd+Shift+Z, Then it shows Waiting for review again. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5) |
| AC-17 | Distinct accessible descriptions and tooltips | Given tasks in each of the six statuses, When their checks are inspected, Then each check's accessible description and tooltip name its full status (e.g. "Waiting for feedback"). The three waiting rows show different tags, and none of them shows the blocked glyph. | e2e: `test/e2e/task-statuses.spec.ts` (slice 3); TaskRow and `status.ts` unit tests |
| AC-18 | Week and month views | Given the week view with a task selected, When the user presses Shift+S and 5, Then the cell shows the task as Needs follow-up (glyph). The same works in the month view, and right-clicking a cell task's check opens the picker there. | e2e: `test/e2e/task-statuses.spec.ts` (slice 6) |
| AC-19 | Optimistic with rollback | Given the server will reject the change, When the user picks a waiting status, Then the row shows it within one frame, then reverts, and the quiet rollback notice shows. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5); `ui/src/lib/stores/tasks.test.ts` |
| AC-20 | Hints list the picker key | Given the day list, the week view or the month view, When the keyboard shortcuts show (the shortcuts panel since shortcut-help), Then they include `⇧S` (pick status). | e2e: `test/e2e/task-statuses.spec.ts` (day list: slice 5; week and month: slice 6) |
| AC-21 | Shift+S with nothing selected, or while typing | Given no task is selected, or a text field (the bar, a title editor, notes) has focus, When the user presses Shift+S, Then no picker opens. While typing, an "S" is inserted as usual. | e2e: `test/e2e/task-statuses.spec.ts` (slice 5) |

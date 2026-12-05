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

# Today list: acceptance criteria

Every acceptance criterion of the today-list feature and where it is tested. AC-1..AC-12 and
AC-25 are API-level tests in this folder (package `todaylist_test`, one test per AC, each marked
with a `// AC-n: ...` comment). AC-13..AC-24 drive the real UI against the real core and live in
`test/e2e`.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Add goes to today | Given an empty planner, When a client adds "Buy milk" without a day, Then the task exists with today's day, a creation time, no completion time, and it is last in today's order. | `test/acceptance/today-list/tasks_test.go` (`TestAC1_AddGoesToToday`) |
| AC-2 | Update title | Given a task, When the client updates its title (mask = title), Then the snapshot and a change event show the new title, and the notes are unchanged. | `test/acceptance/today-list/tasks_test.go` (`TestAC2_UpdateTitle`) |
| AC-3 | Update notes | Given a task, When the client updates its notes (mask = notes), Then the notes change and the title is unchanged. | `test/acceptance/today-list/tasks_test.go` (`TestAC3_UpdateNotes`) |
| AC-4 | Complete keeps day and creation date | Given an unfinished task scheduled two days ago (carried over), When it is completed today, Then it is done, its completion time is today, and its day and creation time are unchanged. | `test/acceptance/today-list/tasks_test.go` (`TestAC4_CompleteKeepsDayAndCreation`) |
| AC-5 | Uncomplete | Given a completed task, When it is uncompleted, Then it is not done and has no completion time. | `test/acceptance/today-list/tasks_test.go` (`TestAC5_Uncomplete`) |
| AC-6 | Delete | Given a task, When it is deleted, Then it is absent from the snapshot and a change event reports it removed. | `test/acceptance/today-list/tasks_test.go` (`TestAC6_Delete`) |
| AC-7 | Undo each intent | Given a client that performed one of add / title update / notes update / complete / uncomplete / delete, When it calls undo, Then the task returns exactly to its prior state (for delete: present again with the same id, day, order and data; for add: absent), and a change event is published. | `test/acceptance/today-list/undo_test.go` (`TestAC7_UndoEachIntent`) |
| AC-8 | Redo | Given a client that undid a step, When it calls redo, Then the step is re-applied; and Given a new intent after an undo, Then redo has nothing to redo. | `test/acceptance/today-list/undo_test.go` (`TestAC8_Redo`) |
| AC-9 | Undo is per client and ordered | Given client A then client B each make a change, When A undoes, Then only A's change is reverted; repeated undos by A revert A's changes newest first. | `test/acceptance/today-list/undo_test.go` (`TestAC9_UndoPerClientOrdered`) |
| AC-10 | Empty history | Given a client with no history, When it calls undo or redo, Then the call succeeds and nothing changes, and no change event is published. | `test/acceptance/today-list/undo_test.go` (`TestAC10_EmptyHistory`) |
| AC-11 | Errors change nothing | Given a planner, When a client updates, completes, deletes etc. an unknown id, Then it gets not-found; When it sends an empty add title, an over-long title, or no `client_id`, Then it gets invalid-argument; and in every case the snapshot is unchanged. | `test/acceptance/today-list/errors_test.go` (`TestAC11_ErrorsChangeNothing`, `TestAC11_LimitsCountCharacters`) |
| AC-12 | Paginated snapshot | Given more tasks in range than one page, When a client pages through `GetSnapshot` with a small page size, Then it receives every task exactly once, the last page has no next token, and a page size above the maximum is clamped (not rejected). | `test/acceptance/today-list/snapshot_test.go` (`TestAC12_PaginatedSnapshot`) |
| AC-13 | Add in place | Given today's list, When the user clicks the empty line (or presses `n`), types a title and presses Enter, Then the task appears at the end at once and the new-task line is still focused; a blank Enter adds nothing. | `test/e2e/add.spec.ts` |
| AC-14 | Edit title in place | Given a task, When the user clicks its title (or selects it and presses Enter), changes it and presses Enter, Then the row shows the new title, a new-task line opens directly below, a task typed there is added right below the edited row (and stays there after a reload), and after a reload the title is kept; Esc instead restores the old title. | `test/e2e/edit.spec.ts` |
| AC-15 | Empty title deletes | Given a task, When the user clears its title and commits, Then the task disappears, and Cmd+Z brings it back. | `test/e2e/edit.spec.ts` |
| AC-16 | Notes in place | Given a task, When the user presses Shift+Enter (or clicks the disclosure or the notes glyph), types notes, and collapses, Then the notes persist across reload, the row shows the notes glyph, and the rest of the list stays visible throughout. | `test/e2e/notes.spec.ts` |
| AC-17 | Complete with grace period | Given show-completed off, When the user presses `x` on a task (or clicks its check glyph), Then it is shown dimmed and then hidden after about 600 ms; pressing `x` again before it hides keeps it visible and unfinished. | `test/e2e/complete.spec.ts` |
| AC-18 | Show completed | Given tasks completed today (one carried over from an earlier day), When the user presses `h` (or clicks the header control), Then they appear dimmed in place; and after a restart (reload) the setting is kept. | `test/e2e/show-completed.spec.ts` |
| AC-19 | Delete without confirmation | Given a selected task, When the user presses Cmd+Backspace, Then it disappears at once with no prompt. | `test/e2e/delete.spec.ts` |
| AC-20 | Undo/redo from the keyboard | Given the user added, edited, completed and deleted tasks, When they press Cmd+Z repeatedly, Then each step reverts newest first, and Cmd+Shift+Z re-applies them; with nothing to undo nothing happens. | `test/e2e/undo.spec.ts` |
| AC-21 | Keyboard navigation | Given several tasks, When the user uses ↑/↓ (and j/k), Then the selection moves row by row, and ↓ past the last row focuses the new-task line; every action in the key table is reachable without the mouse. | `test/e2e/keyboard.spec.ts` |
| AC-22 | Never wait | Given the core is slowed down artificially (each call delayed), When the user adds, edits, completes or deletes, Then the list reflects the change within one frame, and no spinner or loading state is ever shown. | `test/e2e/never-wait.spec.ts` |
| AC-23 | Failure rolls back quietly | Given the core rejects a mutation, When the user performs it, Then the change is reverted in place and a quiet inline notice appears and dismisses itself; no dialog appears. | `test/e2e/failure.spec.ts` |
| AC-24 | Day rollover | Given the app open at 23:59 with an unfinished task today, When the clock passes midnight, Then within a minute the heading shows the new date and the task is listed as carried over. | `test/e2e/rollover.spec.ts` |
| AC-25 | Add right after a task | Given today's tasks A, B, C, When a client adds "N" positioned after A, Then today's order is A, N, B, C; and Given a task X carried over from an earlier day, When a client adds "M" after X, Then M is today's first own task (after the carried-over rows); and When the given task doesn't exist, Then the call fails with not-found and nothing changes. | `test/acceptance/today-list/tasks_test.go` (`TestAC25_AddAfterTask`) |

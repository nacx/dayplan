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

# Blocked status and status notes: acceptance criteria

Every acceptance criterion of the blocker-reason feature (Blocked becomes a status and any status
can carry one short note, #28) and where it is tested. The ACs with an API-observable part are
tested in this folder (package `blockerreason_test`, one test per AC, each marked with a
`// AC-n: ...` comment), driving the real stack through the generated client only. Fixtures are
made by a separate `seed` client, so the client under test starts with an empty undo history.
The UI behaviour is tested end to end in `test/e2e/blocker-reason.spec.ts` (each with a
`// AC-n:` comment) by the UI slice named below; some ACs are tested at both levels.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Block with a note from the picker | Given an open task in progress, When the user opens the status picker, presses 6 (Blocked), types "Legal sign-off" and presses Enter, Then the task's status is Blocked, its note is "Legal sign-off", the row shows both, and both survive an app restart. | acceptance: `note_test.go` (`TestAC1_BlockWithANote`: SetPhase with a note, a restart read, and carry-over into today); e2e: picker, row and reload (slice 4) |
| AC-2 | Block without a note | Given an open task, When the user picks Blocked in the picker and presses Esc on the note line, Then the task is Blocked with no note. | e2e (slice 4); StatusMenu unit |
| AC-3 | Other statuses don't ask for a note | Given an open task, When the user picks any status other than Blocked (by number, arrows+Enter or a click), Then that status applies and the picker closes at once, with no note focus. | e2e (slice 4); StatusMenu unit |
| AC-4 | Note on any status via Tab | Given a task in any status (To do, In progress, a waiting status, Blocked or Done), When the user opens the picker, presses Tab, types a note and presses Enter, Then the status is unchanged and the note is saved and shown in the row. | acceptance: `note_test.go` (`TestAC4_NoteOnAnyStatus`: SetStatusNote on each of the 7 statuses); e2e: Tab path (slice 4) |
| AC-5 | Edit in place | Given a task with a note, When the user expands the row and edits the note, Then Enter or leaving the field saves the new note, and Esc restores the previous text without a change. | e2e (slice 5); TaskRow unit |
| AC-6 | Clear the note | Given a task with a note, When the user saves it empty or whitespace-only (in the picker, in place, or through the API), Then the task has no note. | acceptance: `note_test.go` (`TestAC6_ClearTheNote`: SetStatusNote and SetPhase with empty and whitespace-only notes); e2e (slice 5) |
| AC-7 | Length and trimming | Given any task, When a note of 201 code points is sent through the API, Then the call fails with INVALID_ARGUMENT and nothing changes. A note containing a line break (\r, \n, \v, \f, U+0085, U+2028 or U+2029) also fails with INVALID_ARGUMENT. A note with leading or trailing spaces is stored trimmed. The UI's note fields accept at most 200 code points. | acceptance: `note_test.go` (`TestAC7_LengthAndTrimming`: both intents; 201 ASCII, astral and combining code points, 201 as sent before trimming, each line break; 200 accepted; trimming); UI cap: StatusMenu and TaskRow unit tests (slice 5) |
| AC-8 | A status change clears the note | Given a task in Waiting for review with the note "Ana's review", When its status changes through Space, `s`, a click on the check, the picker or the API, Then the note is gone. A single undo restores both the earlier status and the note. | acceptance: `lifetime_test.go` (`TestAC8_AStatusChangeClearsTheNote`: SetPhase to each other open status, StartTask, StopTask, each with one Undo); e2e: Space (slice 5) |
| AC-9 | Completing keeps the note | Given a Blocked task with the note "Legal sign-off", When it is completed (`x`, a click on the check, or the picker's Done), Then it is Done, the note is still "Legal sign-off", and the done row shows it. | acceptance: `lifetime_test.go` (`TestAC9_CompletingKeepsTheNote`: CompleteTask and SetPhase Done); e2e (slice 5) |
| AC-10 | Reopening restores the status and the note | Given a task completed from Blocked with the note "Legal sign-off", When it is reopened with `x`, Space or a click on the check, Then it is Blocked again with that note. Given a task completed from In progress, reopening returns it to In progress. | acceptance: `lifetime_test.go` (`TestAC10_ReopeningRestoresTheStatusAndTheNote`: from Blocked, with its note, across a restart, and from each open status via CompleteTask and SetPhase Done); e2e: `x`, `x` (slice 3) |
| AC-11 | Reopen with no earlier status | Given a done task with no recorded earlier status (completed before this change, or created done), When it is reopened, Then it is To do with no note. | acceptance: `lifetime_test.go` (`TestAC11_ReopenWithNoEarlierStatus`: a task completed from To do); a row from before the migration: store migration unit test |
| AC-12 | An explicit status on a done task clears the note | Given a done task with a note, When the user picks a status in the picker, or presses `s`, Then the task takes exactly that status and has no note. | acceptance: `lifetime_test.go` (`TestAC12_AnExplicitStatusOnADoneTaskClearsTheNote`: SetPhase to each open status, Blocked included, and StartTask); e2e: picker on a done task (slice 4) |
| AC-13 | Subtasks reopened by their parent restore too | Given a parent whose completion also completed a Blocked subtask with a note, When the parent is reopened, Then that subtask is Blocked again with its note. | acceptance: `lifetime_test.go` (`TestAC13_SubtasksReopenedByTheirParentRestoreToo`: parent reopen restores its subtasks; a subtask reopen restores its done parent's status and note; a Blocked subtask doesn't make its parent Blocked) |
| AC-14 | Keys from Blocked | Given a Blocked task with a note, When the user presses Space or `s`, Then it is In progress with no note. When the user presses `x` instead, it is Done with the note kept. | acceptance: `lifetime_test.go` (`TestAC14_KeysFromBlocked`: StartTask and CompleteTask); e2e (slice 3); actions unit |
| AC-15 | Derived blocked state | Given a task with no unfinished blocker links, When its status is set to Blocked, Then the API reports `blocked: true`, and when it moves to any other status, `blocked: false`. Given a task with an unfinished blocker link, it stays `blocked: true` whatever its status. | acceptance: `blocked_test.go` (`TestAC15_DerivedBlockedState`: no links, a finished link, an unfinished link across all 7 statuses, unlinking a Blocked task, and dependents blocked only through links) |
| AC-16 | The picker lists 7 statuses | Given any task, When the picker opens, Then it lists To do, In progress, Waiting for feedback, Waiting for review, Needs follow-up, Blocked and Done with keys 1–7, marks the current status, and Blocked shows its own glyph. | e2e (slice 3); StatusMenu unit |
| AC-17 | The full note on hover and focus | Given a task with a long note that the row truncates, When the user hovers or focuses its status tag, Then the full note is shown, and the tag's accessible description includes the note. | e2e (slice 5); TaskRow unit |
| AC-18 | Not locked | Given a Blocked task, When the user edits its title, moves it, nests it, links it or completes it, Then each action works as for any other task. | e2e (slice 3) |
| AC-19 | Week and month cells | Given the week or month view, When the user opens the picker on a task there, Then they can set Blocked with a note and edit the note as in the day list. Compact rows show the status tag and note only when selected, as today. | e2e: week and month (picker: slice 4; rows: slice 5) |
| AC-20 | Undo and redo | Given any note or status-with-note change, When the user undoes it, Then the earlier status and note come back exactly. Redo reapplies it. Each change is one undo step. | acceptance: `undo_test.go` (`TestAC20_UndoAndRedo`: SetStatusNote set and clear, SetPhase with a note, Done with a new note, one step each, undoing a delete); store UndoMirror unit (slice 3) |
| AC-21 | Other clients see it | Given two clients, When one sets a status with a note or edits a note, Then the other receives the change through its change stream, including the derived `blocked` state. | acceptance: `undo_test.go` (`TestAC21_OtherClientsSeeIt`) |
| AC-22 | API errors | Given the note and status-with-note intents, When the task is unknown or deleted, Then they fail with NOT_FOUND. When the phase is invalid, the note is too long, the note-only intent omits the note, or the request is malformed, Then they fail with INVALID_ARGUMENT. Setting the status and note a task already has is a no-op that records no undo step. | acceptance: `errors_test.go` (`TestAC22_APIErrors`, `TestAC22_SettingTheSameStatusAndNoteIsANoOp`: same note, untrimmed same note, SetPhase without a note keeps it, Done on a done task) |
| AC-23 | Filter ignores notes | Given a task whose note contains "legal" but whose title and notes don't, When the user filters with `/legal`, Then the task doesn't match. | e2e (slice 5) |
| AC-24 | Optimistic with rollback | Given a status or note change in the UI, Then the row updates right away. If the server rejects the change, the row returns to its earlier state and the existing error notice shows. | e2e (slice 3, `failNextWrites`) |

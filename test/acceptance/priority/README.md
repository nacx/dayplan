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

# Priority: acceptance criteria

Every acceptance criterion of the priority feature and where it is tested. AC-1..AC-9 are
API-level tests in this folder (package `priority_test`, one test per AC, each marked with a
`// AC-n: ...` comment). AC-10..AC-13 and AC-15 drive the real UI against the real core and live
in `test/e2e`. AC-14 is a UI unit test (vitest), with an extra e2e check.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Set priority via API | Given a task with no priority, When a client calls SetPriority with HIGH, Then the response and a subsequent GetSnapshot show the task with priority HIGH, and its phase, day, order, title, notes and completion are unchanged. | `test/acceptance/priority/priority_test.go` (`TestAC1_SetPriorityViaAPI`) |
| AC-2 | Every level is settable | Given a task, When SetPriority is called in turn with LOW, MEDIUM, HIGH and UNSPECIFIED (none), Then after each call the task's priority equals the requested level. | `test/acceptance/priority/priority_test.go` (`TestAC2_EveryLevelIsSettable`) |
| AC-3 | Priority survives restart | Given a task set to MEDIUM, When the app/core restarts on the same database, Then the task still has priority MEDIUM. | `test/acceptance/priority/priority_test.go` (`TestAC3_PrioritySurvivesRestart`) |
| AC-4 | Undo and redo a priority change | Given a task at LOW set to HIGH by client A, When client A calls Undo, Then the task is LOW; When client A calls Redo, Then it is HIGH again. | `test/acceptance/priority/undo_test.go` (`TestAC4_UndoAndRedoPriorityChange`) |
| AC-5 | Consecutive changes undo together | Given a task at none, When client A sets it to LOW, then MEDIUM, then HIGH with nothing in between, and then calls Undo once, Then the task is back at none. Given a priority change on task T1, then one on T2, then one on T1 again, When Undo is called once, Then only the last T1 change is undone. | `test/acceptance/priority/undo_test.go` (`TestAC5_ConsecutiveChangesUndoTogether`) |
| AC-6 | Same priority is a no-op | Given a task at MEDIUM, When SetPriority is called with MEDIUM, Then the task is unchanged, no change event is published, and Undo undoes the previous action instead. | `test/acceptance/priority/undo_test.go` (`TestAC6_SamePriorityIsNoOp`) |
| AC-7 | Invalid requests are rejected | When SetPriority names a task that doesn't exist (or was deleted), Then it fails with NotFound and nothing changes. When it carries a priority value outside the enum, omits the priority, or has no client_id or a malformed task id, Then it fails with InvalidArgument and nothing changes. | `test/acceptance/priority/errors_test.go` (`TestAC7_InvalidRequestsAreRejected`) |
| AC-8 | Other clients see the change | Given client B watches changes, When client A sets a task's priority, Then B receives the updated task with the new priority. | `test/acceptance/priority/priority_test.go` (`TestAC8_OtherClientsSeeTheChange`) |
| AC-9 | Completed tasks keep their priority | Given a task at HIGH, When it is completed and then reopened, Then its priority is HIGH throughout. | `test/acceptance/priority/priority_test.go` (`TestAC9_CompletedTasksKeepPriority`) |
| AC-10 | `p` and Shift+P cycle priority | Given a selected task with no priority, When the user presses `p` four times, Then the dot shows low, med, high and then disappears; When the user presses Shift+P, Then the dot shows high, and again, med. The task stays selected. With no task selected, or in a text field, `p` changes nothing (in a text field it types "p"). | `test/e2e/priority.spec.ts`; cycle math in `ui/src/lib/priority.test.ts` |
| AC-11 | Click on the glyph cycles priority | Given a task with no priority, When the user hovers the row (or selects it), Then a faint empty ring is visible; When the ring is clicked, Then the dot shows low, and clicking again shows med. The title does not enter edit mode. A task with no priority that is neither hovered nor selected shows no glyph. | `test/e2e/priority.spec.ts` |
| AC-12 | Glyph is accessible and distinct | Given tasks at low, med and high, Then the dots have the accessible names "Priority: low", "Priority: medium" and "Priority: high", and three different colors. | `test/e2e/priority.spec.ts` |
| AC-13 | Undo from the UI | Given a selected task with no priority, When the user presses `p` three times and then Cmd+Z, Then no dot shows; When Cmd+Shift+Z is pressed, Then the high dot shows. | `test/e2e/priority.spec.ts`; undo mirror in `ui/src/lib/stores/tasks.test.ts` |
| AC-14 | Optimistic with rollback | Given a SetPriority call that fails, When the user presses `p`, Then the dot changes at once, and reverts with the quiet rollback notice once the failure arrives. | unit (vitest): `ui/src/lib/stores/tasks.test.ts`; also `test/e2e/priority.spec.ts` |
| AC-15 | Shortcut listed | The keyboard shortcuts (the key-hints footer, the shortcuts panel since shortcut-help) list `p` for priority. | `test/e2e/priority.spec.ts` |

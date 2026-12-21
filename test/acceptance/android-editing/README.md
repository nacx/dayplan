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

# Android editing (add, status, priority, delete): acceptance criteria

Every acceptance criterion of the android-editing feature (spec: `.factory/features/android-editing/spec.md`)
and where it is tested:

- **Go acceptance**: this folder (package `androidediting_test`), the core's guarded undo
  (`UndoRequest.step_revision`, `Planner.UndoAt`) that lets the phone's snackbar undo exactly its delete,
  through the generated client on the real stack (`harness.Replica`; synced changes enter through
  `Stack.Planner().ApplyRemote` as hand-built winning writes). The phone is client `android-today`;
  fixtures come from a `seed` client. "Changes nothing" means FAILED_PRECONDITION, the same tasks, the
  same revision and no `WatchChanges` event before a marker edit's. Each test carries a `// AC-n: ...`
  comment.
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt`, the view model's
  intents called on the main dispatcher over the real generated client and `FakeTransport`; the fake core
  answers each edit at a fresh revision (or holds the answers behind a latch, or fails them) and sends
  the day views each test chooses. What reaches the core is read from the requests it received
  (`make android-test`).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/` (`EditingTest`,
  `EditingA11yTest`, `@Perf EditingPerfTest`; helpers in `EditingSupport.kt` beside `TodaySupport.kt`)
  and `.../sync/EditSyncTest.kt` (with `make android-peer`, whose `GET /states` reads the hub's titles,
  statuses and priorities), against the app's real core. Controls are found by the `TodayTags` test
  tags; rows by their visible title; what the core stores through the API (`make android-test-device`,
  `make android-perf`).
- **Human**: checked on the AVD (TalkBack on) at the review gate.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Add from the entry bar | Given the Today screen with tasks planned for today, When the user types "  Buy milk " in the entry bar and presses Enter, Then a top-level task "Buy milk" appears at once at the end of today's tasks planned for today, the core stores it planned for today with no priority and no parent, and the field is empty and still focused. | JVM `ac1_addAppendsATrimmedTopLevelTaskForTodayAtTheEnd` (shown before the answer, after a carried-over and today's tasks; AddTask's title, day, no parent/position/priority, the row's ID); instrumented `EditingTest.ac1_addFromTheEntryBar` (drawn after the last row and above the bar, stored order, empty focused field) |
| AC-2 | Blank title adds nothing | Given an empty or whitespace-only entry bar, When the user presses Enter, Then no task is added, and the field keeps its contents and focus. | JVM `ac2_aBlankTitleAddsNothing`; instrumented `EditingTest.ac2_aBlankTitleAddsNothing` |
| AC-3 | Title length limit | Given the entry bar, When the user enters or pastes 1,200 characters, Then the field holds the first 1,000, and Enter adds a task with that 1,000-character title. | Instrumented `EditingTest.ac3_theTitleIsCappedAt1000Characters` |
| AC-4 | Repeated adds keep order | Given an empty today, When the user adds "a", "b" and "c" in quick succession without leaving the field, Then today shows a, b, c in that order, and the core stores them in that order. | JVM `ac4_repeatedAddsKeepTheirOrder` (held answers: one AddTask in flight at a time, in order); instrumented `EditingTest.ac4_repeatedAddsKeepTheirOrder` |
| AC-5 | Check cycles the status | Given tasks in To do, In progress, Done (completed from Review), Feedback and Blocked, with completed tasks shown, When the user taps each one's check, Then they become In progress, Done, Review, In progress and In progress respectively, on screen at once and in the core. | JVM `ac5_theCheckCyclesTheStatus` (StartTask, CompleteTask, UncompleteTask, StartTask, StartTask); instrumented `EditingTest.ac5_theCheckCyclesTheStatus` |
| AC-6 | Completing a parent | Given a parent with two open subtasks and completed tasks shown, When the user taps the parent's check twice (To do → In progress → Done), Then the parent and both subtasks show done, as the core stores them. | Instrumented `EditingTest.ac6_completingAParentCompletesItsSubtasks` (the cascade is the core's) |
| AC-7 | Grace period while completed tasks are hidden | Given completed tasks hidden and an In progress task T, When the user taps T's check, Then T stays in place, shown done, and leaves the list about 2 s later. And when the user taps T's check again within those 2 s, T reopens to In progress and stays in the list. | JVM `ac7_aCompletedTaskStaysForTheGracePeriodThenLeaves`, `ac7_aTapWithinTheGracePeriodReopensAndKeepsTheTask` (real time: the view model takes no test clock for timers); instrumented `EditingTest.ac7_*` (same two) |
| AC-8 | Action sheet opens from the row | Given a task row (top-level or subtask), When the user taps the row outside the check and the chevron (or long-presses it), Then a sheet for that task opens showing its title, the seven statuses with the current one marked, None/Low/Medium/High with the current priority marked, and Delete. And back, a tap outside or a swipe down closes it with nothing written. | Instrumented `EditingTest.ac8_theSheetOpensFromTheRowAndClosesWithNothingWritten` (top-level: everything, three closers, long-press), `ac8_theSheetOpensOnASubtask` (title, statuses, Delete; the priority group on subtasks isn't asserted: the design shows it for top-level tasks only, see below) |
| AC-9 | Set a status from the sheet | Given a To do task, When the user picks In progress in its sheet, Then the sheet closes and the task shows and is stored In progress. Picking Done or To do works the same way. | JVM `ac9_aStatusFromTheSheet` (SetPhase without a note, CompleteTask, SetPhase); instrumented `EditingTest.ac9_aStatusFromTheSheet` |
| AC-10 | Waiting statuses and Blocked take an optional note | Given a task with no status note, When the user picks Blocked in its sheet, types "waiting on Ana" and confirms, Then the task is stored Blocked with that note and the row shows the Blocked tag and note. And When the user picks Review, leaves the note empty and confirms, Then it is stored Review with no note. And When the user picks Feedback and then dismisses the sheet, Then nothing changes. A task that already has a note shows it pre-filled. | JVM `ac10_waitingStatusesAndBlockedTakeAnOptionalNote`; instrumented `EditingTest.ac10_waitingStatusesAndBlockedTakeAnOptionalNote` (also the "What is it blocked on?" prompt, the dismissed Feedback, the pre-filled note) |
| AC-11 | Set the priority | Given a task with no priority, When the user picks High in its sheet, Then the sheet closes and the row shows the high priority dot, as the core stores it. And picking None clears it. | JVM `ac11_setThePriority`; instrumented `EditingTest.ac11_setThePriority` |
| AC-12 | Delete, and Undo restores exactly that task | Given a parent P with two subtasks, and the phone has previously completed another task Q, When the user picks Delete in P's sheet, Then P and its subtasks leave the list at once and are deleted in the core, and a snackbar shows "Deleted "P" and 2 subtasks" with Undo. When the user taps Undo, Then P and both subtasks come back in their place with their previous state, and Q stays completed. | Go `undo_test.go` (`TestAC12_UndoAtRestoresExactlyTheDeletedTask`, `TestAC12_UndoAtOfAnotherStepChangesNothing`: no step, a later command, a revision the delete never had; a failed guarded undo keeps the steps); JVM `ac12_deleteAndUndoRestoresExactlyThatTask` (Undo names the delete's revision, for the delete's client); instrumented `EditingTest.ac12_deleteAndUndoRestoresExactlyThatTask` |
| AC-13 | Undo after a remote change does nothing | Given the user deleted task T on the phone and the snackbar shows Undo, When a synced change from another device to T is applied before the user taps Undo, Then tapping Undo restores nothing and changes nothing else, and the snackbar says "Can't undo: changed on another device". | Go `undo_test.go` (`TestAC13_UndoAtAfterARemoteChangeChangesNothing`: a winning remote write to T → FAILED_PRECONDITION and nothing changed, an earlier phone step kept; a remote change to another task doesn't stop the undo); JVM `ac13_undoAfterARemoteChangeRestoresNothing` (FAILED_PRECONDITION → `Notice.CantUndo`). The notice's wording on screen: human (a synced change can't be timed between the delete and the tap on the device) |
| AC-14 | The delete snackbar ends | Given the delete snackbar is showing, Then it disappears after 8 s; or at once when the user makes another edit on the phone; or when the app leaves the foreground; and a second delete replaces it with one for the newer task, whose Undo restores only the newer task. | JVM `ac14_theDeleteNoticeEnds` (dismissed, a check, a priority, the background), `ac14_aSecondDeleteReplacesTheNotice`; instrumented `EditingTest.ac14_theDeleteSnackbarEndsAfter8Seconds`, `ac14_theDeleteSnackbarEndsOnAnotherEditOrTheBackground`, `ac14_aSecondDeleteReplacesTheSnackbar` |
| AC-15 | No snackbar for other edits | Given the Today screen, When the user adds a task, taps a check, or sets a status or priority from the sheet, Then no snackbar appears, and nothing on the phone offers to undo it. | JVM `ac15_noNoticeForOtherEdits`; instrumented `EditingTest.ac15_noSnackbarForOtherEdits` |
| AC-16 | Sheet follows the live view | Given task T's sheet is open, When another client changes T's priority, Then the sheet's priority mark updates. When another client deletes T, Then the sheet closes and nothing is written. | Instrumented `EditingTest.ac16_theSheetFollowsTheLiveView` |
| AC-17 | Optimistic, never flickers | Given a core that answers slowly (a test transport that holds the answer), When the user taps a check or sets a priority, Then the change is on screen in the next frame and stays there, unchanged, until the view confirms it. | JVM `ac17_aPendingStatusNeverFlickers`, `ac17_aPendingPriorityNeverFlickers` (held answer, stale views before and after it); "the next frame": AC-22 |
| AC-18 | Quick repeated taps apply in order | Given a To do task, When the user taps its check twice quickly, before the first write is confirmed, Then the task ends Done (To do → In progress → Done), on screen and in the core. | JVM `ac18_quickRepeatedTapsApplyInOrder` (CompleteTask only after StartTask answered) |
| AC-19 | A failed edit reverts with a notice | Given task T is deleted by another client while the phone still shows it, When the user taps T's check (or sets its priority), Then the row goes back to the live view (T leaves the list) and a snackbar says "Couldn't save:" with a short reason. And a failed add removes the pending row and puts its title back in the empty entry bar. | JVM `ac19_aFailedEditRevertsWithANotice` (NOT_FOUND for a check and a priority), `ac19_aFailedAddGivesItsTitleBack` (`restoreTitle`); instrumented `EditingTest.ac19_anEditOnATaskDeletedElsewhereEndsOnTheCoreState` (the race can't be forced on the device: the notice is asserted only when it shows). The title back in the bar "unless the user typed something new": human |
| AC-20 | Edits sync to the Mac | Given a phone paired with a hub and in the foreground, When the user adds, completes, sets a priority on and deletes tasks, Then the hub has every change within a few seconds, with no user action. | Instrumented `sync/EditSyncTest.ac20_editsSyncToTheMac` (5 s per change, `make android-peer`) |
| AC-21 | TalkBack | Given TalkBack, Then: the check announces its status and its tap action ("Start", "Complete", "Reopen"); the row offers an "Edit task" action that opens the sheet; the sheet's items announce their names and selected state; focus moves into the sheet when it opens and back to the row when it closes; the entry bar is labelled "New task", and an add is announced; and the delete snackbar is announced, its Undo is reachable, and it stays until dismissed. | Instrumented `EditingA11yTest` (`ac21_theCheckSaysItsStatusAndWhatATapDoes`, `ac21_theRowOffersEditTask`, `ac21_theSheetItemsAnnounceTheirNameAndSelection` (incl. the sheet being a dialog/pane and the note field's labels), `ac21_theEntryBarIsLabelledAndAnAddIsAnnounced`, `ac21_theDeleteSnackbarIsAnnouncedAndItsUndoReachable`, `ac21_withAnAccessibilityTimeoutTheSnackbarStays` (the system accessibility timeout set: TalkBack itself can't be turned on from a test)); human: focus into the sheet and back to the row with TalkBack on the AVD |
| AC-22 | Performance | Given the perf data on the AVD (10k tasks, ~500 rows today), When the user taps a check or sets a priority, Then the change is drawn within one frame (≤ 16 ms). And android-today's perf ACs (first screen, scroll, remote change) still pass. | Instrumented `@Perf EditingPerfTest` (`ac22_aCheckTapIsDrawnWithinOneFrame`, `ac22_aPriorityIsDrawnWithinOneFrame`: from the action to the first semantics poll that shows it, medians of 5); android-today's `@Perf TodayPerfTest` re-run (`make android-perf`) |
| AC-23 | No main-thread core calls | Given StrictMode (or an equivalent check) on the main thread in tests, When the user performs every edit in this spec, Then no core call runs on the main thread. | JVM `ac23_noCoreCallOnTheMainThread` (a recording `PlannerServiceClientInterface` decorator: no edit call on the main dispatcher's thread); instrumented `EditingTest.ac23_noCoreCallOnTheMainThread` (debug StrictMode penalty death) |

## Notes for the build

- **AC-8 on subtasks.** The spec's AC-8 lists None/Low/Medium/High in the sheet of "a task row (top-level or
  subtask)"; the design shows the priority group for top-level tasks only (rows show priority only there).
  `ac8_theSheetOpensOnASubtask` asserts what both agree on; the priority group on subtasks is left to the
  design's call and should be settled (spec amendment or design change) before AC-8 is signed off.
- **AC-23's JVM seam.** `CoreHolder` builds the generated client itself, so the JVM test swaps its Ready
  state by reflection (`wrapPlanner`, private field `mutableState`) to put the recording decorator in.
  A constructor seam (e.g. a client wrapper parameter) would let the test drop the reflection.

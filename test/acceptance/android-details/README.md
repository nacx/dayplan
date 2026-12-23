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

# Android task detail: acceptance criteria

Every acceptance criterion of the android-details feature (spec: `.factory/features/android-details/spec.md`)
and where it is tested:

- **Go acceptance**: this folder (package `androiddetails_test`): the task view a detail reads (`WatchTask`:
  shape, liveness, in-band `deleted`), the writes the detail makes through the generated client on the real
  stack, the bridge's `ReminderPresets` and `ToggleTaskLine` (Go's rules the phone calls, as android-alarms'
  `SnoozeAt`), and a phone → Mac sync of every detail edit (two replicas, `harness.Exchange`). Each test
  carries a `// AC-n: ...` comment. Rejection tests carry a control that must succeed. The fixed time is
  Tuesday 1 December 2026 09:00 local (`harness.Now`).
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/DetailsAcceptanceTest.kt`: `DetailModel`'s public
  API (the stack, every intent, `presets`, `search`) over the real generated client and a fake core
  (`TaskCore`) that answers `WatchTask` per requested task, with a recording `EditSink` on the one `Pending`;
  the next-frame predictions (`predictDetail`, and `predict` + `rows` for the list's rows); per-view settling
  (`Pending.live`/`received`/`pendingFor`); `renderNotes`/`allowedLink` (with `test/fixtures/notes.json`),
  `takeCodePoints` and `reminderWhen` (`make android-test`).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/` `today/DetailsTest`,
  `today/DetailsReminderTest`, `today/DetailsA11yTest`, `@Perf` `today/DetailsPerfTest` (helpers in
  `today/DetailsSupport.kt`), `remind/AccessDetailsTest` (permission prompt; must run before `AccessTest`
  grants notifications) and `sync/DetailsSyncTest` (paired with `make android-peer`), against the app's real
  core (`make android-test-device`; `@Perf` with `make android-perf`). The page and its controls are found by
  `DetailTags`; the status, priority and note controls keep the sheet's `TodayTags` (moved, unchanged, into
  `TaskControls`).
- **Human**: the look against option B, and the open budget on the Nord 4.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Tap opens the detail | Given Day on today with T, When T's row is tapped, Then the detail shows title, status, priority, notes, subtasks, links, repeat, reminder, Move to day… and Delete; Back shows the list at the same scroll position. Same in Week and for a long-press released without moving. The check still cycles and the chevron still collapses without opening it. | Go `TestAC1_TheTaskViewHoldsWhatTheDetailShows`, `TestAC1_TaskViewContract` (API contract); JVM `ac1_openShowsTheTasksView`, `ac1_editsSettleOnTheListAndTheDetailInEitherOrder` (two views); instrumented `DetailsTest.ac1_tapOpensTheDetail`, `ac1_weekRowAndLongPressOpenIt`, `ac1_checkAndChevronDontOpenIt` |
| AC-2 | The detail does what the sheet did | Status Blocked with note, a priority, Move to day… (the 24th) and Delete through the detail have the sheet's results; Delete closes it and Undo restores. | JVM `ac2_theSheetsActionsOnATaskOfAnotherDay`, `ac2_deleteClosesEveryDetail`; instrumented `DetailsTest.ac2_theDetailDoesWhatTheSheetDid` (plus android-editing's and android-calendar's sheet tests, re-targeted in slice 4) |
| AC-3 | Rename | "Buy pant" → "Buy paint" with Done reads at once, after a restart and elsewhere; cleared → reverts, nothing saved; ≤ 1,000 characters, no newline. | Go `TestAC3_Rename`; JVM `ac3_renameShowsAtOnceAndSendsUpdateTask`, `ac3_aBlankTitleSendsNothing`, `ac3_titlesCountCodePoints`; instrumented `DetailsTest.ac3_rename` |
| AC-4 | Notes are rendered | AC-4's Markdown shows a heading, two checkboxes (one checked), bold text and a link, not raw Markdown; no notes shows "Add notes". | Go `TestAC4_NotesReachTheDetailWhole`; JVM `ac4_notesRenderWithoutTheirMarkup`, `ac4_checkboxesMapToTheirSourceLines` (notes.json); instrumented `DetailsTest.ac4_notesAreRendered` |
| AC-5 | Notes autosave | Typing "Line one" saves with no action (another client reads it while open, and after a restart); leaving shows the rendered notes; clearing drops the row's notes glyph. | Go `TestAC5_NotesAutosave`, `TestAC5_NotesAtTheLimit`; JVM `ac5_notesSaveAsTypedInOneSession`, `ac5_oneSessionKeepsOnePendingEdit`, `ac5_leavingFlushesTheNotes`, `ac5_clearedNotesDropTheRowsGlyph`; instrumented `DetailsTest.ac5_notesAutosave` |
| AC-6 | Checkbox toggle and links in notes | A checkbox tap stores "- [x] call" and stays rendered; "site" sends a view intent for https://example.com; `javascript:` and `file:` links aren't tappable. | Go `TestAC6_ChecklistToggle` (bridge + stored); JVM `ac6_aCheckboxTapSavesGosToggle`, `ac6_onlyWebLinksOpen`; instrumented `DetailsTest.ac6_checkboxToggleAndLinks` |
| AC-7 | Subtasks: add and rename | "Add subtask" A, B adds them in order, line stays open, P reads 0/2; A renamed A1; a completed P offers no "Add subtask". | Go `TestAC7_SubtasksAddAndRename`; JVM `ac7_addSubtasksShowAtOnceInTheDetailAndTheRow`, `ac7_renameASubtask`; instrumented `DetailsTest.ac7_subtasksAddAndRename` |
| AC-8 | Subtasks: complete, reorder, delete | (Completed tasks shown: the detail's subtasks follow the list's "show completed", amended at build.) A's check twice → Done, P 1/3; C dragged above B → A, C, B in the detail and the list; B swiped left → deleted, Undo restores in place; a drag can't leave P. | Go `TestAC8_SubtasksCompleteReorderDelete`, `TestAC8_ReorderToTheEnds`; JVM `ac8_cycleAndReorderASubtask`, `ac8_deleteASubtaskFromTheTaskView`; instrumented `DetailsTest.ac8_subtasksCompleteReorderDelete` |
| AC-9 | Subtask detail | A subtask's detail (from the list or from P) has no Subtasks and no Repeat section. | Go `TestAC9_ASubtasksViewHasNoSubtasks`; JVM `ac9_aSubtasksDetail`; instrumented `DetailsTest.ac9_subtaskDetail` |
| AC-10 | Links in their groups | Blocked by U (emphasised, Thursday), Blocks V, Depends on W (dimmed), Needed by X; no links → no groups, "Add link". | Go `TestAC10_LinksAreListedInTheirGroups`, `TestAC10_RelatedTasksAndTheirSeries`; JVM `ac10_linksAreGrouped`; instrumented `DetailsTest.ac10_linksAreListedInTheirGroups` |
| AC-11 | Add and remove links | Empty query lists today's tasks (not T); Y found and picked Blocked by → T blocked, picker open, row glyph; U Depends on; Y again → unlinked; unlink control → gone, after a restart too. | Go `TestAC11_AddAndRemoveLinks`, `TestAC11_PickingTheOtherKindReplacesTheLink`; JVM `ac11_linkAndUnlinkShowAtOnce`, `ac11_searchListsCandidates`; instrumented `DetailsTest.ac11_addAndRemoveLinks` |
| AC-12 | Cycles refused in the picker | Given A blocked by B and B blocked by C, C's picker searching "A" (Blocked by) lists A disabled "would create a loop"; picking it does nothing. A task already linked the other way is picked as a replacement (one link per pair). | Go `TestAC12_CyclesAreRefused`; JVM `ac12_aCycleCandidateIsDisabledForBlockedByOnly`; instrumented `DetailsTest.ac12_cyclesAreRefusedInThePicker` |
| AC-13 | Following links | T → U → V by taps; Back shows U, Back T, Back closes. | JVM `ac13_followingLinksStacksAndBackUnwinds`; instrumented `DetailsTest.ac13_followingLinks` |
| AC-14 | Repeat: set, change, stop | Daily reads in the detail and row; every 3 days; Weekly Mon Thu; Stop → "Doesn't repeat"; out-of-range values can't be set; no Repeat on a subtask; a completed repeating task reads its cadence, read-only. | Go `TestAC14_RepeatSetChangeStop`, `TestAC14_OutOfRangeAndSubtasksAreRefused`, `TestAC14_ACompletedRepeatingTaskShowsItsCadence`; JVM `ac14_repeatShowsAtOnceInTheDetailAndTheRow`; instrumented `DetailsTest.ac14_repeatSetChangeStop` |
| AC-15 | Reminder presets | At Tue 22 Dec 10:20: In 1 hour 11:20, Later today 18:00, Tomorrow Wed 23 09:00, Next week Mon 28 09:00; Tomorrow picked → reminder, row chip, editor closes; at 17:30 no Later today. | Go `TestAC15_ReminderPresets`, `TestAC15_PresetsReadThePhonesZone`, `TestAC15_APickedPresetIsTheReminder`; JVM `ac15_presetsAreGosAtTheModelsClock`, `ac15_setReminderShowsAtOnce`; instrumented `DetailsReminderTest.ac15_reminderPresets` (the device's clock: times from the bridge, Tomorrow 09:00 checked) |
| AC-16 | Custom reminder, change, remove | The custom time starts at the reminder's (09:00); +15 steps; a past time disables Set with a hint; Remove → no reminder, no chip; completed → read-only. | Go `TestAC16_CustomReminderChangeAndRemove`; JVM `ac16_clearReminderShowsAtOnce`, `ac16_reminderWhenReadsTheFullDate`; instrumented `DetailsReminderTest.ac16_customReminderChangeAndRemove` |
| AC-17 | Setting a reminder asks for permission | Never asked → the prompt shows once; denied → saved, quiet note with Settings; granted → no prompt. | Instrumented `remind/AccessDetailsTest.ac17_settingAReminderAsksOnce` (denied), `DetailsReminderTest.ac17_noPromptWhenGranted` |
| AC-18 | A reminder set on the phone notifies | 2 minutes ahead → wake-up armed, the notification shows then; removed before → none. | Instrumented `DetailsReminderTest.ac18_aReminderSetInTheDetailNotifies`, `ac18_aRemovedReminderDoesntNotify` |
| AC-19 | Live updates while open | Another client's rename, subtask and reminder show; a notes field with the caret keeps the user's text, and the next keystroke saves it. | Go `TestAC19_LiveUpdatesWhileOpen`, `TestAC19_RelatedTasksFollowLive`, `TestAC19_AnUnrelatedChangeSendsNothing`, `TestAC19_ASyncMergeShowsInTheOpenDetail`; JVM `ac19_liveUpdatesWhileOpen`; instrumented `DetailsTest.ac19_liveUpdatesWhileOpen`, `ac19_theFocusedNotesFieldKeepsTheUsersText` |
| AC-20 | Deleted or completed elsewhere | Deleted → the detail closes, "This task was deleted"; completed → stays open, Repeat and Reminder read-only. | Go `TestAC20_DeletedOrCompletedElsewhere`, `TestAC20_FollowingALinkToADeletedTask`; JVM `ac20_deletedElsewhereClosesWithANotice`, `ac20_completedElsewhereStaysOpen`; instrumented `DetailsTest.ac20_taskDeletedOrCompletedElsewhere` |
| AC-21 | Refused edit | A cycle made meanwhile, or a passed minute: the detail shows the core's state and "Couldn't save: <reason>". | Go `TestAC21_RefusedEditsLeaveTheCoresState`; JVM `ac21_aRefusedEditShowsTheCoresState`; instrumented `DetailsTest.ac21_aRefusedLinkShowsTheCoresStateAndANotice` |
| AC-22 | Foreground and notification tap | Background and back → the detail is still open; a notification tap for S closes it and reveals S. | Instrumented `DetailsTest.ac22_theDetailSurvivesTheBackground`, `DetailsReminderTest.ac22_aNotificationTapClosesTheDetail` |
| AC-23 | TalkBack | Rows' click reads "Open details"; section headings; link reading, "Unlink <title>", "Open <title>"; subtask Rename/Delete/Move up/Move down; notes checkbox text, state, toggle; preset label and time; disabled cycle candidate with reason. | Instrumented `DetailsA11yTest.ac23_*`. TalkBack itself (speech, focus order) is a human check |
| AC-24 | Reduced motion | "Remove animations" on: open, close and follow show with no animation. | Instrumented `DetailsA11yTest.ac24_withAnimationsOffTheDetailIsInstant` |
| AC-25 | Speed | Open with notes ≤ 100 ms at 10,000 characters, ≤ 300 ms at 100,000; each edit composes ≤ 16.7 ms; link search ≤ 100 ms at 10,000 tasks; typing at 100,000 drops nothing. The budgets are timed in-app (EditTiming); the end-to-end guards through the test API are 200 ms (open, search) and 600 ms (100,000-character open, which waits for the notes to finish composing) (settled at build). | `@Perf` `DetailsPerfTest`; Nord 4: human |
| AC-26 | Edits sync to the Mac | Rename, notes, subtask, link, cadence and reminder made on the phone are on the Mac after a sync, same values. | Go `TestAC26_DetailEditsSyncToTheMac`; instrumented `sync/DetailsSyncTest.ac26_detailEditsSyncToTheMac` (what the peer exposes: title, subtask, reminder) |

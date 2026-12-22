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

# Android gestures: acceptance criteria

Every acceptance criterion of the android-gestures feature (spec: `.factory/features/android-gestures/spec.md`)
and where it is tested:

- **Go acceptance**: this folder (package `androidgestures_test`): the view of any day (`WatchDay` with a
  `day`) and the drop of a task in a day view (`DropTask`, the drop the phone sends for the gesture),
  through the generated client on the real stack. Each test function carries a `// AC-n: ...` comment.
  Rejection tests carry a control drop that must land, so they can't pass on a refusal for another reason.
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/GesturesAcceptanceTest.kt`: the view model's
  public API (`go`, `goToday`, `onForeground`, `add`, `drop`, `nest`, `unnest`, `toggleDone`) over the
  real generated client and a fake core that answers `WatchDay` per requested day; and the row reading of a
  drag and of the TalkBack moves (`snapTargetAt` since android-polish, `dragDrop`, `mayNest`, `rowMoves`, `keyboardDrop`)
  (`make android-test`).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/` `GesturesTest`,
  `GesturesA11yTest` and `@Perf` `GesturesPerfTest` (helpers in `GesturesSupport.kt`), against the app's
  real core (`make android-test-device`; `@Perf` with `make android-perf`). Header controls are found by
  the `TodayTags` (`DAY_ROW`, `PREV_DAY`, `NEXT_DAY`, `TODAY_PILL`), rows by their visible title; drags and
  swipes are touch input on the Compose test clock, TalkBack actions run through the semantics.
- **Human**: checked on the AVD and the Nord 4 at the review gate.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Header names the day | Given today is shown, When the screen opens, Then the header reads "Today" with Previous day and Next day controls and no Today control. | JVM `ac1_theScreenOpensOnToday` (today's view asked with no day), `ac2_theHeaderLabelNamesTheDay` (labels); instrumented `GesturesTest.ac1_theHeaderNamesToday` |
| AC-2 | Next/previous day by control | Given today is shown, When Next day is tapped, Then the header reads "Tomorrow" and the list shows only tomorrow's planned tasks; When Previous day is tapped twice, Then it reads "Yesterday" and shows yesterday's planned tasks plus tasks completed yesterday, and a Today control is shown. | Go `day_test.go` (`TestAC2_ViewsOfTomorrowAndYesterday`, `TestAC2_AFixedDayStaysAcrossMidnight` (edge: midnight), `TestAC2_WatchDayDates`); JVM `ac2_nextAndPreviousDayShowThoseDays`, `ac2_theHeaderLabelNamesTheDay`; instrumented `GesturesTest.ac2_nextAndPreviousDayByControl` (tasks completed yesterday can't be seeded on the device: Go) |
| AC-3 | Today control returns | Given a day 3 days ahead is shown, When Today is tapped, Then today's list (with carried-over tasks) shows and the Today control disappears. | JVM `ac3_todayReturnsFromAnotherDay`; instrumented `GesturesTest.ac3_theTodayControlReturns` |
| ~~AC-4~~ | ~~Header swipe pages one day~~ (retired by android-calendar AC-19, ADR 0044: the header has no day swipe) | Given today is shown, When a long fast left swipe is made on the header, Then exactly the next day shows; When a right swipe follows, Then today shows again. | instrumented `GesturesTest.ac4_aHeaderSwipeNoLongerPages` (inverted) |
| AC-5 | List swipes don't page | Given today is shown, When a horizontal swipe is made on an empty part of the list, Then the day shown does not change; and a vertical swipe on the list scrolls it. | Instrumented `GesturesTest.ac5_listSwipesDontPage`, `ac5_aVerticalSwipeScrollsTheList` |
| AC-6 | Nothing carries into other days | Given an unfinished task planned yesterday, When tomorrow is shown, Then it is not listed; When today is shown, Then it is listed as carried over; When yesterday is shown, Then it is listed (its own day). | Go `day_test.go` (`TestAC6_NothingCarriesIntoOtherDays`); JVM `ac2_nextAndPreviousDayShowThoseDays` (yesterday's row not carried) |
| AC-7 | Other days are live | Given tomorrow is shown, When a task for tomorrow is added by another client and synced, Then it appears without any user action. | Go `day_test.go` (`TestAC7_OtherDaysAreLive`); JVM `ac7_anotherDayIsLive`; instrumented `GesturesTest.ac7_anotherDayIsLive` |
| AC-8 | Other days are editable | Given tomorrow is shown, When a title is entered in the New task bar, Then the task is added at the end of tomorrow; and changing a tomorrow task's status from the check or sheet is saved. | Go `day_test.go` (`TestAC8_OtherDaysAreEditable`); JVM `ac8_anotherDayIsEditable`, `ac8_aPendingAddStaysOnItsDay`; instrumented `GesturesTest.ac8_anotherDayIsEditable` |
| AC-9 | Foreground returns to today | Given yesterday is shown, When the app goes to the background and returns, Then today shows; and given tomorrow is shown, When a reminder notification is tapped, Then today shows (scrolled to the task as in android-alarms). | JVM `ac9_theForegroundShowsToday`; instrumented `GesturesTest.ac9_theForegroundShowsToday`, `ac9_aReminderTapShowsToday` |
| AC-10 | Long-press without moving opens the sheet | Given a row, When it is long-pressed and released without moving, Then the action sheet opens and the order is unchanged. | Instrumented `GesturesTest.ac10_aLongPressWithoutMovingOpensTheSheet` |
| AC-11 | Drag reorders | Given today's tasks A, B, C, When C is long-pressed and dropped between A and B, Then the list reads A, C, B at once, and after a restart of the app it still reads A, C, B. | Go `drop_test.go` (`TestAC11_DragReorders` (restart), `TestAC11_DragReordersOnAnotherDay`); JVM `ac11_aDropShowsAtOnceAndReachesTheCore`, `ac11_aFingerBetweenTwoRowsReadsTheirGap`; instrumented `GesturesTest.ac11_aDragReorders` |
| AC-12 | Drag makes a subtask | Given top-level tasks A and B with no subtasks, When B is dropped on the right part of A, Then B shows as A's last subtask. | Go `TestAC12_DragMakesASubtask`; JVM `ac12_theRightPartOfARowReadsANest`; instrumented `GesturesTest.ac12_aDragMakesASubtask` |
| AC-13 | Nest is refused where the Mac refuses it | Given a task with subtasks, a repeating task, and a Done top-level task, When each is dragged over another row's right part (or a Done row's right part is used as target), Then no nesting happens; the drop acts as a gap reorder (or no change). | Go `TestAC13_NestIsRefusedWhereTheMacRefusesIt`; JVM `ac13_aRefusedNestReadsAsAGapOrNothing` |
| AC-14 | Drag un-nests | Given A with subtask A1, When A1 is dropped in a top-level gap after A, Then A1 is top-level right after A. | Go `TestAC14_DragUnnests`; JVM `ac14_aSubtaskOverTheNextTopLevelRowReadsATopLevelGap`; instrumented `GesturesTest.ac14_aDragUnnests` |
| AC-15 | Subtask reorder | Given A with subtasks A1, A2, A3, When A3 is dropped between A1 and A2, Then A's subtasks read A1, A3, A2. | Go `TestAC15_SubtaskReorder`; JVM `ac15_aSubtaskOverASiblingReadsTheSiblingGap` |
| AC-16 | Parent drags as a block | Given A with subtasks A1, A2 and a task B after it, When A is dropped after B, Then the list reads B, A, A1, A2. | Go `TestAC16_ParentDragsAsABlock`; JVM `ac16_aParentDropShowsAsABlockAtOnce`, `ac16_aLiftedBlockOverTheLastRowReadsTheEnd` |
| AC-17 | Carried-over landing rule | Given carried-over task X (from yesterday) and today's tasks A, B, When X is dropped between A and B, Then X is no longer carried over and today reads A, X, B; and When today's task A is dropped into the carried-over block, Then A is first among today's own tasks and keeps today. | Go `TestAC17_ACarriedTaskDroppedAmongTodaysTakesToday`, `TestAC17_TodaysTaskDroppedAmongCarriedLandsFirstOfToday`, `TestAC17_ReorderingInsideTheCarriedBlockKeepsTheDay`; JVM `ac17_aCarriedTaskDroppedAmongTodaysShowsAdoptedAtOnce`, `ac17_dropsAcrossTheCarriedBoundaryNameTheirRows` |
| AC-18 | Completed tasks keep their day | Given a task completed today that was planned yesterday is shown with completed visible, When it is dragged among today's own tasks, Then it keeps its day (no reschedule). | Go `TestAC18_CompletedTasksKeepTheirDay` |
| AC-19 | Hidden completed tasks keep their order | Given today's tasks A, D (Done, hidden), B in that order, When B is dropped above A, Then with completed shown the order reads B, A, D. | Go `TestAC19_HiddenCompletedTasksKeepTheirOrder`; JVM `ac19_hiddenTasksAreNotRowsOfTheDrop` |
| AC-20 | Invalid drop changes nothing | Given a lifted row, When it is released outside the list or on its starting place, Then no change is saved and the order is as before. | Go `TestAC20_ADropOnItsOwnPlaceChangesNothing` (same revision); JVM `ac20_outsideTheListReadsNothing`; instrumented `GesturesTest.ac20_anInvalidDropChangesNothing` |
| AC-21 | Refused move shows the core's order | Given a drag whose neighbours changed by a sync before the drop, When the core refuses the move, Then the list shows the core's order and the notice "Couldn't move the task — the list changed". | Go `TestAC21_AStaleDropIsRefused`, `TestAC21_ADropOfADeletedTaskIsNotFound` (edge: the task deleted), `errors_test.go` (`TestAC21_MalformedDropsAreInvalid`, `TestAC21_DropsOutsideTheViewArePreconditionFailures`: the API contract); since android-calendar (ADR 0044) a drop naming no row and no parent lands at the end of the day and an open task dragged from another day's view lands there (tested in `test/acceptance/android-calendar`), so those two cases left `errors_test.go`, replaced by a completed task outside the view; JVM `ac21_aRefusedDropShowsTheCoresOrderAndANotice`, `ac21_aDropOfATaskDeletedBySyncEndsSilently`. The notice's text is the `move_refused` string (slice 0); tied ranks can't be made through the API (core unit test) |
| AC-22 | Swipe right toggles Done | Given an open task, When its row is swiped right past the threshold, Then it shows Done, stays visible 2 s, then hides (completed hidden); Given a Done task (completed shown), When swiped right, Then it is To do. | JVM `ac22_swipeRightCompletesWithTheGraceThenHides`, `ac22_swipeRightOnADoneTaskMakesItToDo`; instrumented `GesturesTest.ac22_aSwipeRightTogglesDone` |
| AC-23 | Swipe right on a parent cascades | Given A with open subtasks, When A is swiped right, Then A and its subtasks are Done (same as tapping A's check). | JVM `ac23_swipeRightOnAParentIsTheCheckTap` (the same calls and rows as a check tap on the in-progress parent; the core's cascade is android-editing's AC-6) |
| AC-24 | Swipe left deletes with Undo | Given a task, When its row is swiped left past the threshold, Then it disappears and the snackbar offers Undo for 8 s; When Undo is tapped, Then it (and its subtasks) is back in place. | Instrumented `GesturesTest.ac24_aSwipeLeftDeletesWithUndo` (the 8 s and the offer ending on another edit are the existing snackbar's: `EditingTest.ac14_*`) |
| AC-25 | Short swipe snaps back | Given a row, When it is swiped either way less than the threshold and released, Then nothing changes. | Instrumented `GesturesTest.ac25_aShortSwipeSnapsBack` |
| AC-26 | Vertical gestures scroll | Given a long list, When a mostly vertical gesture starts on a row, Then the list scrolls and the row doesn't swipe. | Instrumented `GesturesTest.ac26_verticalGesturesScroll` |
| AC-27 | TalkBack row actions | Given TalkBack semantics, When a top-level row's custom actions are read, Then Move up (unless first), Move down (unless last), Make subtask of the task above (when nesting is allowed), Mark done, Delete are offered; a subtask row offers Move out of parent; and each action does the same as its gesture or sheet equivalent. | JVM `ac27_rowMovesOfferWhatApplies`, `ac27_talkBackNestAndUnnestReachTheCore`; instrumented `GesturesA11yTest.ac27_rowsOfferTheActionsThatApply`, `ac27_eachActionDoesWhatItsGestureDoes` |
| AC-28 | TalkBack header | Given TalkBack semantics, When the header is read, Then the controls are named "Previous day", "Next day" (and "Today" away from today), and a day change is announced politely with the day's name. | Instrumented `GesturesA11yTest.ac28_theHeaderIsNamedAndAnnouncesTheDay`; human: TalkBack on the AVD |
| AC-29 | Remove animations | Given Android animations are off, When a day changes, a row is dropped or a swipe commits, Then the result shows without slide or make-room motion. | Instrumented `GesturesA11yTest.ac29_withAnimationsOffChangesAreInstant` (the three animator scales at 0, the test clock paused: the first frame showing the result already has the settled places); human: Remove animations on the phone |
| AC-30 | Speed | Measured in-app on the benchmark build (AVD dayplan-spike, 10k tasks / ~500 rows today): Next/Previous day ≤ 100 ms; a drop and a committed swipe in the next frame (≤ 16.7 ms, one 60 Hz frame; amended at build); a drag through ~500 rows with autoscroll ≤ 3% janky frames. The same drag ≤ 1% on the Nord 4 is a human check. | Instrumented `@Perf` `GesturesPerfTest` (`ac30_aReleaseIsComposedWithinOneFrameInApp` (the next-frame budget, timed in-app by `EditTiming`), `ac30_aDayChangeShowsItsRowsWithin100ms`, `ac30_aDropShowsItsResultQuickly` (≤ 150 ms end to end, a regression guard: the test API waits for the core's write and new view), `ac30_aCommittedSwipeShowsItsResultQuickly` (≤ 100 ms end to end: a regression guard, see below), `ac30_aDragThrough500RowsDropsAtMost3Percent`), `make android-perf`; human: the Nord 4 drag |

Notes:

- The next-frame (≤ 16 ms) budget of a drop and a committed swipe can't be measured through the Compose
  test API (its idle waits floor end-to-end timings at ~50 ms on the AVD, android-editing AC-22): the
  @Perf tests guard ≤ 100 ms end to end, and the in-app timing is the build's to provide and report.
- The system back gesture at the screen edge (spec edge case) isn't testable in instrumented tests: human
  check on the phone.

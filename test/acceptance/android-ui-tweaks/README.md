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

# Android UI tweaks: acceptance criteria

Every acceptance criterion of the android-ui-tweaks feature (spec: `.factory/features/android-ui-tweaks/spec.md`)
and where it is tested. The feature changes only the phone's presentation (no API, core or sync change), so
there is no Go acceptance test here:

- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/UiTweaksAcceptanceTest.kt`, for the pure
  contracts: `labelsFit`, `priorityShort`, `gapShift` and `GapSlide` (`make android-check`). On the JVM,
  animators report themselves off, so `GapSlide.run()` snaps to its end.
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt`, against the app's
  real core (`make android-test-device`). It reuses `TodaySupport.kt`, `GesturesSupport.kt` (`FrameDrag`,
  `fingerFor`, `indicatorsClear`, `cardBounds`, `hintBounds`), `CalendarSupport.kt` (`withScreen`,
  `headerHeightDp`, `meanColor`, headings and add rows) and `DetailsSupport.kt`. The priority scale is read by
  `TodayTags.sheetPriority(p)`: each label's text layout (one line, not ellipsized, laid out in full, inside its
  cell), and the cell's spoken name and selection. The switch is read by `VIEW_DAY` / `VIEW_WEEK`, and the Week
  heading's pill by `WEEK_TODAY_BADGE`, with its rounded ends checked in a capture of the screen. Drags run one
  frame at a time on the paused test clock. Every frame checks that the landing gap (`DROP_LINE`) and its
  "Subtask of" label are clear of the lifted chip (`DRAG_FLOAT`) and of the thumb zone (a 48 dp circle around
  the finger). Rows slid by the gap are read from their bounds, which include the slide (a placement offset on the list's rows, a graphics layer on the subtasks).

| AC | Name | Given / When / Then | Where |
|----|------|---------------------|-------|
| AC-1 | Priority labels fit at the Nord4's width | Given the task detail at 393 dp and font scale 1.0, 1.15 or 1.3 / When the priority selector shows / Then None, Low, Medium and High each show their full word on one text line, not ellipsized, all four in one row | device `UiTweaksTest.ac1_priorityLabelsFitAtTheNord4sWidth`; JVM `UiTweaksAcceptanceTest.ac1_fullWordsWhenEveryLabelFits` |
| AC-2 | Priority labels never wrap at large font | Given 393 dp at font 1.5 or 2.0 (and 360 dp at every scale: the larger display size edge case) / When the selector shows / Then every label is one line, not cut (a short form allowed), in one row, and each cell is named with the full priority and its selection | device `UiTweaksTest.ac2_priorityLabelsNeverWrapAtLargeFont`; JVM `UiTweaksAcceptanceTest.ac2_shortFormsWhenOneLabelDoesntFit`, `ac2_onlyMediumHasAShortForm` |
| AC-3 | Choosing a priority still works | Given the detail of a task with priority None / When the user taps Medium by its full name / Then Medium is selected, stored, and shown on the list row | device `UiTweaksTest.ac3_choosingAPriorityStillWorks` |
| AC-4 | The Day/Week switch is one tap and named | Given Day (8 days ahead) / When Week is tapped, then Day / Then Week shows that day's week and Day returns to the same date; the segments are "Day view" / "Week view" with their selection, each with a 48 × 48 dp target | device `UiTweaksTest.ac4_theSwitchIsOneTapAndNamed`; also `PolishTest.ac13_aVisibleOneTapSwitch`, `PolishA11yTest.ac15_theSwitchAndTodayAreNamed` |
| AC-5 | The switch keeps the header's height | Given 360 dp at font 1.5 with the sync entry / When the header shows Day or Week, for today or another day/week / Then it is no taller than Day for today | device `UiTweaksTest.ac5_theSwitchKeepsTheHeadersHeight`; the full walk is `PolishTest.ac1_theHeaderNeverGrows` and `ac2_theDateLabelIsWholeAndUncovered` (android-polish AC-1/2) |
| AC-6 | The switch has the chosen look | Given the option chosen at the design gate (W-E: a sliding pill with the letters D / W) / When the switch shows in light and dark / Then it matches the approved prototype | **human check** on the Nord4 against the prototype, in light and dark (plan slice 6) |
| AC-7 | The Today pill is smaller and fully rounded | Given Week on the current week, in light and dark / When today's heading shows / Then one "Today" pill, text under 12 sp, lower than the old chip (12 sp in a 24 sp line + 2 × 2 dp), with fully rounded ends; no other heading (nor next week) shows it; today's heading is no taller than another day's | device `UiTweaksTest.ac7_theTodayPillIsSmallerAndFullyRounded` |
| AC-8 | The list drag has the chosen look, and the landing stays visible | Given a drag in Day or Week (reorder, nest, another day's section, a month cell) / When the finger moves, holds still or auto-scrolls / Then the chip and the gap follow D-C (the gap opens where it lands, the rows after it slide down, it holds still), and the android-polish landing ACs still pass | device `UiTweaksTest.ac8_dayGapOpensWhereItLands`, `ac8_weekGapOpensOnAnotherDay`, `ac8_theNestGapIsIndentedAndLabelled` (Day and Week), `ac8_noGapMeansNoChangeAndNoSlide`, `ac8_theChipOfACollapsedParentCountsItsSubtasks` (edge case), `ac8_ac9_reducedMotionStillShowsTheChipAndTheGap` (edge case); the month cell, end of day, auto-scroll and tall blocks are `PolishTest.ac5`–`ac11` (aim and look assertions updated by the build); JVM `UiTweaksAcceptanceTest.ac8_*` (`gapShift`, `GapSlide`) and the build's `GapTest` (the drawn-gap guard) |
| AC-9 | The subtask drag matches the list's drag | Given a task with three subtasks in its detail / When one is long-pressed and dragged between the other two / Then the chip and gap match the list's (same heights, the same gap and slide), clear of the chip and thumb zone every frame, and the drop lands where shown; with no gap shown, the order stays | device `UiTweaksTest.ac9_theSubtaskDragMatchesTheListsDrag`, `ac9_releasedWithNoGapTheOrderStays`, `ac9_aSingleSubtaskHasNowhereToGo` (edge case), `ac8_ac9_reducedMotionStillShowsTheChipAndTheGap` (edge case); `DetailsTest.ac8_subtasksCompleteReorderDelete`; the build's `GapTest` (the subtask reading) |
| AC-10 | Drops behave as before | Given the drag, drop, nesting and other-day behaviours of android-gestures, android-calendar, android-polish and android-details / When their acceptance and instrumented tests run / Then they pass unchanged, except for assertions on the drag's look that this feature replaces | the existing suites: JVM `GesturesAcceptanceTest`, `CalendarAcceptanceTest`, `PolishAcceptanceTest`, `DetailsAcceptanceTest`, `DropsTest`, `WeekDropTest`, `SnapTargetTest`, `DropInPlaceTest`, `LandingTest`, `MonthTargetsTest`; device `GesturesTest`, `GesturesA11yTest`, `CalendarViewsTest`, `CalendarA11yTest`, `PolishTest`, `PolishA11yTest`, `DetailsTest`, `DetailsA11yTest`; `@Perf` `GesturesPerfTest`, `CalendarPerfTest`, `PolishPerfTest`, `DetailsPerfTest` (`make android-perf`) |

## Look assertions this feature replaced (AC-10)

The drop behaviour is unchanged; these android-polish checks were about the old drag's look and now read the
landing gap instead:

- `GesturesSupport.landingIndicators`: the landing gap (`DROP_LINE` tags the whole gap) and the nest label
  inside it; the nest target row is no longer tinted.
- `PolishTest.assertLineAt`: the gap's bottom sits on the slid row below it (its top for the last gap).
- `PolishTest.ac6`: the nest label sits inside an indented gap under the parent, instead of the parent's tint.
- `PolishTest.ac7`: the end of Friday is read at Foxtrot's laid-out place (an open gap above has slid it down
  on screen), and its gap, when shown, opens under Foxtrot.

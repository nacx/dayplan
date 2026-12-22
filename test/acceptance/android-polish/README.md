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

# Android polish: acceptance criteria

Every acceptance criterion of the android-polish feature (spec: `.factory/features/android-polish/spec.md`)
and where it is tested. The feature changes only the phone's presentation (no API, core or sync change), so
there is no Go acceptance test here:

- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/` (the pure reading and label functions:
  `snapTargetAt`, `dropInPlace`, `dateForms`, `landingTarget`, `MonthTargets.cellAbove`) (`make android-check`, which CI runs; `make android-test` adds the bridge's Go tests).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/` against the app's real core
  (`make android-test-device`; `@Perf` with `make android-perf`): `PolishTest`, `PolishA11yTest` and `@Perf`
  `PolishPerfTest`, with helpers appended to `GesturesSupport.kt` (`FrameDrag`, `fingerFor`,
  `indicatorsClear`, `landingIndicators`) and `CalendarSupport.kt` (`withScreen`, `headerHeightDp`,
  `dateSays`, `meanColor`). Drags run one frame at a time on the paused test clock and check every frame,
  from the lift to the release, that each landing indicator on screen is clear of the lifted card
  (`DRAG_FLOAT`) and of the thumb zone (a 48 dp circle around the finger). A drag aims where the target is
  read: the finger goes `READ_GAP` below the reading point. Highlights with no semantics (the month cell,
  the nesting tint) are read as a colour change in a capture of the screen. Dates are the device's.

| AC | Name | Given / When / Then (short) | Where |
|----|------|-----------------------------|-------|
| AC-1 | The header never grows | 360 dp, font 1.5: every header state ≤ Day-on-today's height; also 411 dp / 1.0 | device `PolishTest.ac1_theHeaderNeverGrows` (360 dp / 1.5 and 411 dp / 1.0, every state); JVM `PolishAcceptanceTest` `ac1_*` (`dateForms`, `shortDayDate`, `numericWeek`) |
| AC-2 | The date label is whole and uncovered | never ellipsized, cut or overlapped; every header control ≥ 48 × 48 dp | device `PolishTest.ac2_theDateLabelIsWholeAndUncovered`; JVM `PolishAcceptanceTest` `ac2_noFormIsEllipsizedOrCut` |
| AC-3 | The Today control works and is named | returns to today / this week / today's month; "Go to today" | device `PolishTest.ac3_theTodayControlWorksAndIsNamed` |
| AC-4 | The date's spoken label is complete | full weekday, day, month (+ year); "Show month" / "Hide month" | device `PolishA11yTest.ac4_theDatesSpokenLabelIsComplete` (360 dp / 1.5) |
| AC-5 | Reordering: the line is visible and is where it lands | line clear of the card and the 48 dp thumb zone every frame; drop lands there | device `PolishTest.ac5_theInsertionLineIsVisibleAndIsWhereItLands`; JVM `PolishAcceptanceTest` `ac5_*` (snap table, expanded-parent halves, pinned over S1, indicator above the probe, words) |
| AC-6 | Nesting: the hint and the target are visible | hint and tint clear every frame, in Day and Week; B becomes A's subtask | device `PolishTest.ac6_theNestHintAndTheTargetAreVisible` (Day and Week; supersedes android-calendar AC-21); JVM `PolishAcceptanceTest` `ac6_*` |
| AC-7 | Another day in Week: the landing spot is visible | gap line and Friday's end indicator clear; drops land there | device `PolishTest.ac7_anotherDaysLandingIsVisible`; JVM `PolishAcceptanceTest` `ac7_*` (headings, add rows, words) |
| AC-8 | Month cell: the highlighted cell is visible | the 30th's cell clear every frame; A moves to the 30th | device `PolishTest.ac8_theHighlightedCellIsVisible` (the 30th and a top-row cell); JVM `PolishAcceptanceTest` `ac8_*` (`cellAbove`, words) |
| AC-9 | Edges and auto-scroll keep the landing visible | 40 tasks: autoscroll, last gap and first gap, clear every frame | device `PolishTest.ac9_edgesAndAutoscrollKeepTheLandingVisible` (40 tasks); JVM `PolishAcceptanceTest` `ac9_theFirstAndTheLastGap` |
| AC-10 | No indicator means no change | outside the list, own position, done task over another day: nothing changes | device `PolishTest.ac10_noIndicatorMeansNoChange`; JVM `PolishAcceptanceTest` `ac10_*` (`dropInPlace`, outside the list, completed task, no landing) |
| AC-11 | The lifted card says what moves | the title's start; "2 subtasks"; subtasks move along | device `PolishTest.ac11_theLiftedCardSaysWhatMoves` (2 subtasks; 8-subtask tall block) |
| AC-12 | Vibration is unchanged | one lift vibration, none on target changes, the swipe tick | device `PolishTest.ac12_vibrationIsUnchanged` (`HapticTrace.events`) |
| AC-13 | A visible one-tap switch | Day ↔ Week in one tap, keeping the date; current view shown | device `PolishTest.ac13_aVisibleOneTapSwitch`; selection in every header state in `PolishTest.ac1_theHeaderNeverGrows` |
| AC-14 | No gesture switches the view | pinch or header swipe: view and day unchanged | device `PolishTest.ac14_noGestureSwitchesTheView` |
| AC-15 | TalkBack | "Day view" / "Week view" with selection; "Go to today"; moves unchanged | device `PolishA11yTest.ac15_theSwitchAndTodayAreNamed`, `ac15_moveActionsAreUnchangedDuringADrag`, `ac15_theLandingIsNamedPolitely` (design: pinned label, polite live region) |
| AC-16 | Reduced motion | lift, target change, switch, Today appearance: no animation | device `PolishA11yTest.ac16_withAnimationsOffChangesAreInstant` |
| AC-17 | Speed is unchanged | ≤ 3 % janky dragging ~500 rows (AVD); drop composes next frame; switch ≤ 100 ms | `@Perf` `PolishPerfTest.ac17_*` (`make android-perf`); the Nord 4 at ≤ 1 % janky is a human check |

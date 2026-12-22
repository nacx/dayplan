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
  `snapTargetAt`, `dropInPlace`, `dateForms`, `landingTarget`, `MonthTargets.cellAbove`) (`make android-test`).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/` against the app's real core
  (`make android-test-device`; `@Perf` with `make android-perf`).

| AC | Name | Given / When / Then (short) | Where |
|----|------|-----------------------------|-------|
| AC-1 | The header never grows | 360 dp, font 1.5: every header state ≤ Day-on-today's height; also 411 dp / 1.0 | (test writer) |
| AC-2 | The date label is whole and uncovered | never ellipsized, cut or overlapped; every header control ≥ 48 × 48 dp | (test writer) |
| AC-3 | The Today control works and is named | returns to today / this week / today's month; "Go to today" | (test writer) |
| AC-4 | The date's spoken label is complete | full weekday, day, month (+ year); "Show month" / "Hide month" | (test writer) |
| AC-5 | Reordering: the line is visible and is where it lands | line clear of the card and the 48 dp thumb zone every frame; drop lands there | (test writer) |
| AC-6 | Nesting: the hint and the target are visible | hint and tint clear every frame, in Day and Week; B becomes A's subtask | (test writer) |
| AC-7 | Another day in Week: the landing spot is visible | gap line and Friday's end indicator clear; drops land there | (test writer) |
| AC-8 | Month cell: the highlighted cell is visible | the 30th's cell clear every frame; A moves to the 30th | (test writer) |
| AC-9 | Edges and auto-scroll keep the landing visible | 40 tasks: autoscroll, last gap and first gap, clear every frame | (test writer) |
| AC-10 | No indicator means no change | outside the list, own position, done task over another day: nothing changes | (test writer) |
| AC-11 | The lifted card says what moves | the title's start; "2 subtasks"; subtasks move along | (test writer) |
| AC-12 | Vibration is unchanged | one lift vibration, none on target changes, the swipe tick | (test writer) |
| AC-13 | A visible one-tap switch | Day ↔ Week in one tap, keeping the date; current view shown | (test writer) |
| AC-14 | No gesture switches the view | pinch or header swipe: view and day unchanged | (test writer) |
| AC-15 | TalkBack | "Day view" / "Week view" with selection; "Go to today"; moves unchanged | (test writer) |
| AC-16 | Reduced motion | lift, target change, switch, Today appearance: no animation | (test writer) |
| AC-17 | Speed is unchanged | ≤ 3 % janky dragging ~500 rows (AVD); drop composes next frame; switch ≤ 100 ms | (test writer) |

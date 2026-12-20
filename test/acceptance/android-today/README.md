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

# Android Today view: acceptance criteria

Every acceptance criterion of the android-today feature (spec: `.factory/features/android-today/spec.md`)
and where it is tested:

- **Go acceptance**: this folder (package `androidtoday_test`), the core's day view (`WatchDay`) through
  the generated client on the real stack. Each test function carries a `// AC-n: ...` comment.
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/` (JUnit4, Compose rules,
  `make android-test-device`; `@Perf` ones with `make android-perf`), against the app's real core. Helpers
  in `TodaySupport.kt` (and the shared `TestSupport.kt`). Rows are found by their visible title; what a
  row shows is read from its semantics (text, content and state descriptions), as TalkBack reads it.
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt`, the view model's
  public API over the real generated client and `FakeTransport` (`make android-test`). The implementer's
  unit tests (`TodayRowsTest`, `LabelsTest`, `TodayViewModelTest`) sit beside it.
- **Human**: checked on the AVD at the review gate.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Header counts | Given today has top-level tasks 2 To do (one carried from yesterday), 1 In progress, 1 Feedback, 1 Blocked, 2 Done, and subtasks of various statuses, When Today is shown, Then the heading is today's date and the counts read "4 open · 1 in progress · 2 done" (subtasks not counted). | Go `day_test.go` (`TestAC1_HeaderCounts`); instrumented `TodayTest.ac1_headerShowsTheDateAndTheCounts` |
| AC-2 | Contents and order | Given tasks planned 3 days ago (unfinished), yesterday (unfinished and done), today (several ranks), tomorrow (unfinished, and one completed today), When Today is shown with completed shown, Then the rows are the 3-days-ago task, the yesterday task, today's by rank, then tomorrow's completed-today task; yesterday's done and tomorrow's unfinished are absent. | Go `day_test.go` (`TestAC2_ContentsAndOrder`); rank ties by ID can't be made through the API: core unit test (`internal/core/dayview_test.go`) |
| AC-3 | Completed hidden by default, toggled by the done count | Given a fresh install and an open task, a done task and an open parent with one done subtask, When Today is shown, Then the done task and subtask aren't listed (the parent reads "1/1"); tapping "done" shows them marked done; tapping again hides them. | Instrumented `TodayTest.ac3_completedHiddenByDefaultAndToggledByTheDoneCount`; JVM `TodayRowsTest` (implementer) |
| AC-4 | Show-completed persists | Given show-completed turned on, When the app is stopped and started again, Then completed tasks are shown. | Instrumented `TodayTest.ac4_showCompletedPersists` (a second activity and view model in the same process) |
| AC-5 | Subtasks and progress | Given an expanded parent with 3 subtasks (one done, ranks out of ID order) and show-completed off, When Today is shown, Then the 2 open subtasks follow the parent in rank order, indented, and the parent shows "1/3". | Go `day_test.go` (`TestAC5_SubtasksAndProgress`, incl. a carried parent whose subtask was done on an earlier day); instrumented `TodayTest.ac5_subtasksFollowTheirParentInRankOrder` |
| AC-6 | Stored collapse is honored | Given a parent stored as collapsed, When Today is shown, Then its subtasks aren't listed and its chevron shows collapsed. | Go `day_test.go` (`TestAC6_StoredCollapseInTheView`); instrumented `TodayTest.ac6_storedCollapseIsHonored` |
| AC-7 | Collapse toggle writes through the core | Given an expanded parent with subtasks, When its chevron is tapped, Then its subtasks disappear immediately and the core stores it collapsed; tapping again shows them and stores expanded. | Instrumented `TodayTest.ac7_theChevronTogglesAndStoresTheCollapse` (the stored flag read with `GetSnapshot`: the API has no `GetTask`) |
| AC-8 | Collapse failure reverts | Given the parent was deleted by another client just before the tap is processed, When the chevron is tapped, Then the screen ends on the core's state (the parent gone), no dialog, and a log line records the failure. | JVM `TodayAcceptanceTest.ac8_aFailedCollapseRevertsToTheCoreState` (NOT_FOUND from `FakeTransport`) and `ac8_aStaleViewAfterTheAnswerKeepsTheCollapse`; instrumented `TodayTest.ac8_aCollapseOnADeletedParentEndsOnTheCoreState`. The log line isn't asserted (JVM `Log` is stubbed; on the device the race can't be forced): review |
| AC-9 | Status, tag and note | Given one top-level task per status, one with a status note, When Today is shown (completed shown), Then each status's check is distinguishable, the tags read "In progress", "Feedback", "Review", "Follow-up", "Blocked" (none on To do and Done), and the note shows on one line. | Instrumented `TodayTest.ac9_statusCheckTagAndNote`; JVM `LabelsTest`/`TodayRowsTest` (implementer) |
| AC-10 | Priority | Given tasks with no, low, medium and high priority, When Today is shown, Then each row's priority dot exposes its level (no priority is the empty ring). | Instrumented `TodayTest.ac10_priorityDots` |
| AC-11 | Carried over | Given an unfinished task planned yesterday and one today, When Today is shown, Then only the first shows the carried-over glyph. | Go `day_test.go` (`TestAC11_CarriedOver`, incl. 400 days ago and a subtask); instrumented `TodayTest.ac11_carriedOver` |
| AC-12 | Notes and series | Given a task with notes, an occurrence of a daily series and a plain task, When Today is shown, Then the first shows the notes glyph, the second the daily cadence, the third neither. | Go `day_test.go` (`TestAC12_NotesAndSeries`); instrumented `TodayTest.ac12_notesAndSeries`; JVM `LabelsTest` (cadence, implementer) |
| AC-13 | Links and blocked | Given A blocked by B (open), C blocked by D (done), E linked to F (non-blocking), G without links, When Today is shown, Then A shows the blocked glyph, C and E the linked glyph, G none; when B is completed by another client, A changes to linked without user action. | Go `live_test.go` (`TestAC13_LinksAndBlockedLive`, B planned tomorrow: outside the view); instrumented `TodayTest.ac13_linksAndBlockedLive` |
| AC-14 | Reminder chip | Given R1 with a reminder in 30 minutes, R2 in 3 hours, R3 tomorrow, When Today is shown, Then R1's chip shows its time accented, R2's not accented, R3's its day and time; once R2 is within the hour its chip turns accented within a minute without user action. | Instrumented `TodayTest.ac14_reminderChips` (labels; accent by the chip's pixels in `--accent`); JVM `TodayAcceptanceTest.ac14_theReminderAccentFollowsTheClock` (the accent over time, controllable clock, and a past reminder not accented) |
| AC-15 | Live changes | Given Today is shown, When another API client adds a task, renames one, changes a status, completes one (hidden), moves one to tomorrow, deletes one and adds a subtask, Then each change appears without user action and the counts follow. | Go `live_test.go` (`TestAC15_LiveChanges`); instrumented `TodayTest.ac15_liveChanges` |
| AC-16 | Stream recovery | Given Today is shown, When the Today stream ends or fails and changes are made while it is down, Then the screen keeps its last rows, then shows the core's current state without user action or error; a dropped-then-recovered log pair is written. | JVM `TodayAcceptanceTest.ac16_theStreamRecoversWithoutAnError` (500 ms then 1 s backoff, reset after a message). The log pair isn't asserted (JVM `Log` is stubbed): review |
| AC-17 | Empty state | Given no tasks today (or only completed ones while hidden), When Today is shown, Then the list reads "Nothing planned for today." and the counts still show. | Instrumented `TodayTest.ac17_emptyState` |
| AC-18 | Never wait | Given the app launched with tasks for today, When the screen starts, Then no progress indicator shows, the main thread never calls the core (debug StrictMode doesn't kill the app), and the header date shows before the list. | Instrumented `TodayTest.ac18_neverWait` (the activity is launched in a process whose core is already open: a cold process start isn't possible from instrumentation) |
| AC-19 | Day change | Given Today is shown with an unfinished task planned today, When the date passes midnight while visible (or the app returns to the foreground on the next day), Then the heading shows the new date and the task is carried over. | Go `live_test.go` (`TestAC19_DayChange`: settable clock, only a day-view watcher, one view per rollover, a stream opened after midnight); JVM `TodayAcceptanceTest.ac19_aNewDayReRenders` (a new day re-renders; collecting again after the subscription grace opens a new stream) |
| AC-20 | TalkBack | Given a row "Write report", In progress, high priority, carried over, 1/3 subtasks, reminder at 14:30, When its node is read, Then its description holds each fact, the chevron is a separate node with an expand/collapse action and state, the counts line is a polite live region, and the done count is a toggle with its state. | Instrumented `TodayA11yTest.ac20_talkBackReadsEachRowAndTheHeaderControls`; human: TalkBack on the AVD |
| AC-21 | Debug seed | Given a debug build with an empty database, When the documented adb seed command runs, Then Today shows the sample day covering every row signal; running it again adds nothing and logs a skip; a release build has no seed entry point. | Instrumented `SeedTest.ac21_theSeedFillsASampleDayOnceAndSkipsAfter` (debug); `android/scripts/check-apk.sh` (release); human: the adb command from `android/README.md` |
| AC-22 | Performance | Given 10,000 tasks with ~500 top-level rows today, When the app opens, Then the first rows show ≤ 100 ms after the core is ready, a full scroll drops ≤ 1% of frames at 60 Hz (settled at build: ≤ 3% on the AVD, measured on the benchmark build with real-time swipes; ≤ 1% on a phone is a human check), and a change by another client shows ≤ 100 ms after commit (medians of 5, AVD `dayplan-spike`). | Instrumented `@Perf` `TodayPerfTest` (`ac22_firstRowsWithin100ms`, `ac22_fullScrollDropsAtMost3PercentOnTheAvd`, `ac22_remoteChangeWithin100ms`), run by `make android-perf` on the benchmark build; Go `BenchmarkDayView` |
| AC-23 | Light and dark | Given system light, then dark mode, When Today with the seed is shown, Then every indicator uses the colors chosen in design (from tokens.css), all legible, no dynamic color. | Instrumented `TodayThemeTest.ac23_indicatorsUseTheTokenColorsInLightAndDark` (priority high/medium, done check, blocked glyph); human: the seed in light and dark |
| AC-24 | Size cap | Given a day whose tasks (top-level and subtasks together) exceed the cap of 2000, When Today is shown, Then the first top-level tasks are shown whole, the list ends with "N more tasks not shown", and the counts cover every top-level task. | Go `day_test.go` (`TestAC24_SizeCap`); the end line: JVM/UI (implementer) |

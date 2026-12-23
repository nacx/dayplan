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
# Phone task search: acceptance criteria

Every acceptance criterion of the mobile-search feature and where it is tested:

- **Go acceptance**: this folder (package `mobilesearch_test`): `SearchTasks` through the generated client on
  the real stack. Each test carries a `// AC-n: ...` comment.
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt`: `SearchModel`, the
  result rows and the reveal over the real generated client and a fake core.
- **Device**: `android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt`: the overlay, the entry
  bar's magnifier and the reveal on the emulator, over the real core.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Open from the day and week views | Given the day view (and the week view), when the user activates the search control, then search shows with an empty focused field and the hint. | device |
| AC-2 | Close returns unchanged | Given the day view on another day, scrolled, and search opened, when search is closed (close control, Back) without choosing, then the same view, day and scroll position show. | device |
| AC-3 | Title or notes, any case, every day and phase | Given matching tasks by title, by notes, a subtask, on past/future days and done, when the user types "dentist", then exactly those appear. | Go acceptance |
| AC-4 | Status note and deleted tasks don't match | Given a task matching only by status note and a deleted matching task, when searching, then neither appears. | Go acceptance |
| AC-5 | Trimmed query; blank shows the hint | Given tasks, "  call  " gives the "call" results; a blank query shows no results and the hint. | Go acceptance, JVM |
| AC-6 | Live results, the latest query wins | Given tasks matching "re" and fewer "rent", typing quickly shows exactly the "rent" results once typing stops. | JVM |
| AC-7 | Order | Open by distance to today (the future first on ties, then day order), then done by completion, newest first. | Go acceptance |
| AC-8 | Paging and count | Given 120 matches, "120 results" and 50 rows with "Show more"; two more taps show all 120 in order, no duplicates. | Go acceptance, JVM, device |
| AC-9 | No matches | "No tasks match “q”" and no rows. | Go acceptance, JVM, device |
| AC-10 | Result row content | Title highlighted, day ("Tomorrow", with the year when not this year), priority, phase, parent, notes excerpt for a notes-only match, done dimmed. | Go acceptance (data), JVM (rows), device |
| AC-11 | Choose a result from the day view | The day view moves to the task's day; the row is visible and flashes. | device |
| AC-12 | Choose a result from the week view | The week view moves to the week of the task's day; the row is visible and flashes. | device |
| AC-13 | Reveal a hidden row | A done task with "show completed" off, and a subtask under a collapsed parent, are shown and flashed; preferences and other rows unchanged. | JVM, device |
| AC-14 | Reopen keeps the query, refreshed | After a choice and data changes, reopening shows the query with current results. | JVM, device |
| AC-15 | Clear and restart start empty | Clearing shows the hint; after a restart the field is empty. | JVM, device |
| AC-16 | A revealed row opens its details | Tapping the flashed row opens its detail. | device |
| AC-17 | Result gone or moved | A deleted task's result shows "Task no longer exists" and stays in search; a moved task shows on its current day. | Go acceptance, JVM, device |

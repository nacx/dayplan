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

# List inline add: acceptance criteria

Every acceptance criterion of the list-inline-add feature (a click below the last task of the list
opens the in-place new-task line at the end of the day, and a "+ Add a task" hover hint shows where
it opens, in the list, week and month views) and where it is tested. The feature changes no API: a
task added this way goes through the same AddTask as the command bar (covered by today-list's
`TestAC1_AddGoesToToday`), so every criterion is observed in the UI, driving the real UI against the
real core in `test/e2e/list-inline-add.spec.ts`. Each test carries a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Click below the last task opens the line at the end | Given the list shows a day with tasks A, B, C and no filter, When the user clicks the empty space below C, Then a focused, empty "New task" line appears after C (below every row), and no task is selected. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-2 | The whole empty area is the target | Given the list shows a day with only one task and a tall window, When the user clicks near the bottom of the list area, far below the task, Then the in-place line opens after that task. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-3 | Enter adds at the end of the shown day and chains | Given the line was opened by a click below tasks A, B, C, When the user types "D", Enter, "E", Enter, Then the list shows A, B, C, D, E in that order, the line is still open, empty and focused below E, and after a reload D and E are still on that day after C. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-4 | Works on a day other than today | Given the list shows a future day with task X, When the user clicks below X and adds "Y", Then "Y" is on that future day, after X, and not on today. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-5 | Blank Enter adds nothing; Esc and empty blur close | Given the line was opened by a click below the rows, When the user presses Enter with no text, Then no task is added and the line stays; When the user then presses Esc, Then the line closes. Given the line was opened again and is empty, When the user clicks a task row, Then the line closes. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-6 | After the last block when the last row is a subtask | Given the last top-level task P has a subtask S as the last visible row, When the user clicks below S and adds "N", Then "N" is a top-level task shown after S (not a subtask of P). | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-7 | After a completed last task | Given completed tasks are shown and the last row is a completed task Z, When the user clicks below Z and adds "N", Then "N" is shown after Z, unfinished. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-8 | Empty day opens the line | Given the list shows a day with no tasks and its empty-state message, When the user clicks the empty list area (on or below the message), Then the line opens as the only row, focused, and the message is hidden; When the user presses Esc without typing, Then the line closes and the message is shown again. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-9 | Text filter blocks the click | Given the `/` text filter is active, When the user clicks below the matching rows (or on "No matches."), Then no new-task line opens and the filter stays as it was. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-10 | Priority filter: the task takes the filter's level | Given the priority filter is active at a level, When the user clicks below the rows and adds "N", Then "N" has that priority and stays visible in the filtered list. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-11 | Repeated click keeps one line and its draft | Given the line was opened by a click and the user typed "dra", When the user clicks below the rows again, Then exactly one new-task line is open in the list, focused, still containing "dra". | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-12 | Existing add paths unchanged | Given the list view, When the user adds through the bar, presses `n`, or presses Enter on the last row's title edit, Then each behaves as before (the bar adds at the end; `n` and Enter on the last row focus the bar). | e2e: `test/e2e/list-inline-add.spec.ts`; also `test/e2e/add.spec.ts`, `test/e2e/edit.spec.ts` |
| AC-13 | Hover hint in the list | Given the list shows a day with tasks and no filter, When the pointer moves over the empty space below the last task, Then a "+ Add a task" hint shows directly below the last row, and it is gone when the pointer leaves; When the user clicks there, Then the new-task line opens where the hint was (same left edge and top). Given the `/` text filter is active, or the line is open, Then no hint shows on hover. | e2e: `test/e2e/list-inline-add.spec.ts` |
| AC-14 | Hover hint in the week and month views | Given the week view, When the pointer moves over a day column's empty area, Then the same "+ Add a task" hint shows below that day's last row, and a click opens that day's line in its place; the same holds for a month card whose empty area is tall enough; while that day's line is open, no hint shows in its cell. | e2e: `test/e2e/list-inline-add.spec.ts` |

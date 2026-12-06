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

# Align the priority marker in every view: acceptance criteria

Every acceptance criterion of the priority-marker feature (the priority dot sits right after the
checkbox on every row, rows without a priority show a faint empty ring, and a per-priority counter
in the header) and where it is tested. The feature changes the UI only, so every criterion is
observed in the UI: the tests drive the real UI against the real core in
`test/e2e/priority-marker.spec.ts`. The row's markup, the counting helper and the counter
component are also covered by UI unit tests in `ui/src/lib/components/TaskRow.test.ts`,
`ui/src/lib/priority.test.ts` and `ui/src/lib/components/PriorityCounter.test.ts`. Each test
carries a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Dots align in the day list | Given a day with tasks of every priority (none, low, medium, high), with short, long and truncated titles, and with rows showing the in-progress tag, the carried-over, blocked, linked and notes glyphs, When the day list is shown, Then every row's priority dot has the same horizontal centre (±1 px), including the empty ring of rows with no priority. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-1: dots align in the day list" |
| AC-2 | Dots align in the week view | Given the same tasks spread over several days of a week, When the week view is shown, Then within the focused (wide) column, every row's dot has the same horizontal centre (±1 px), and within each compact column, every row's dot (or empty slot) has the same horizontal centre (±1 px), whether or not the row is selected. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-2: dots align in the week view" |
| AC-3 | Dots align in the month view | Given tasks of every priority with titles of different lengths in month cells, When the month view is shown, Then within each cell, every row's dot (or empty slot) has the same horizontal centre (±1 px). | e2e: `test/e2e/priority-marker.spec.ts` › "AC-3: dots align in the month view" |
| AC-4 | Titles line up regardless of priority | Given rows with and without a priority in the same list, week column or month cell, When the view is shown, Then every row's title starts at the same horizontal position (±1 px). | e2e: `test/e2e/priority-marker.spec.ts` › "AC-4: titles line up regardless of priority" |
| AC-5 | Empty ring is always shown | Given a task with no priority, When its row is shown, hovered or not, selected or not, in a full or compact row, Then its empty ring is visible (not opacity 0) in the dot's slot, drawn as a faint outline distinct from the filled low, medium and high dots. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-5: the empty ring is always shown"; unit (a compact row with no priority renders the empty ring): `ui/src/lib/components/TaskRow.test.ts` |
| AC-6 | Dot behaviour is unchanged | Given a task in any view, When the user clicks its dot, or presses `p` / Shift+P with the row selected, Then the priority cycles as before, no edit starts, the selection doesn't move, and the dot keeps its accessible name `Priority: <level>`. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-6: dot behaviour is unchanged in every view", `test/e2e/priority.spec.ts` |
| AC-7 | No jump while editing | Given a row with a priority, When the user starts editing its title, Then the dot isn't shown and the title's left edge doesn't move (±1 px). | e2e: `test/e2e/priority-marker.spec.ts` › "AC-7: no jump while editing"; unit (the spacer holds the slot): `ui/src/lib/components/TaskRow.test.ts` |
| AC-8 | Counter counts open tasks of the day list | Given a day with 2 high, 1 medium and 3 low open tasks, 1 open task without priority, 1 done high task, and show completed on, When the day list is shown, Then the counter shows high 2, medium 1, low 3. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-8: the counter counts the open tasks of the day list"; unit (the counting table): `ui/src/lib/priority.test.ts` |
| AC-9 | Counter counts the period once per task | Given a week whose cells show 1 high task twice (an echo) and 2 medium tasks, and a month with more than 4 tasks in one cell so that some sit behind "+N more", When the week view, then the month view, is shown, Then the week counter shows high 1, medium 2, low 0; and the month counter includes the collapsed tasks. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-9: the counter counts the period once per task" |
| AC-10 | Counter follows the filter | Given a day list with high tasks titled "deploy" and "lunch", When the user types `/` and "deploy", Then the counter shows high 1; and clearing the filter brings it back to 2. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-10: the counter follows the filter" |
| AC-11 | Counter updates in place | Given a day list showing the counter, When the user changes a task's priority with `p`, completes a task, adds a high task, deletes a task, or undoes any of these, Then the counter reflects the change immediately, without a reload or loading state. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-11: the counter updates in place" |
| AC-12 | Counter hides when empty and keeps its positions | Given a view whose open tasks have no priority (or no open tasks), When the view is shown, Then no counter is shown; and given a view with only high tasks, the counter shows all three levels with low 0 and medium 0. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-12: the counter hides when empty and keeps its positions"; unit: `ui/src/lib/components/PriorityCounter.test.ts` |
| AC-13 | Counter is quiet and accessible | Given a view showing the counter, When the user clicks it or tabs through the window, Then nothing happens and it never takes focus; each level exposes an accessible name such as `2 high priority open tasks`; and its colours match the dots in light and dark mode. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-13: the counter is quiet and accessible"; unit (names, not focusable): `ui/src/lib/components/PriorityCounter.test.ts` |
| AC-14 | Counter counts top-level tasks only | Given a day list with a high top-level task whose expanded subtasks include 1 high and 1 medium open subtask, When the day list is shown, and again with a `/` filter that matches only a subtask (its parent shown dimmed as context), Then the counter counts only top-level tasks: high 1 in the first case; and in the filtered case neither the matching subtask nor the dimmed parent is counted, so the counter is hidden. | e2e: `test/e2e/priority-marker.spec.ts` › "AC-14: the counter counts top-level tasks only" |

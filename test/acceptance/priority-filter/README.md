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

# Filter tasks by priority: acceptance criteria

Every acceptance criterion of the priority-filter feature (the per-priority header counter becomes
a one-level filter, by click or the `3 2 1 0` keys, in the list, week and month views) and where it
is tested. AC-16 is the only API change (an optional `priority` on AddTask): it is tested at the API
level in this folder (package `priorityfilter_test`, `add_test.go`, each test marked with a
`// AC-16:` comment), driving the real stack through the generated client only. Every other
criterion is UI behaviour, tested end to end in `test/e2e/priority-filter.spec.ts` (each test with
a `// AC-n:` comment) by the UI slice that builds it. The e2e clock is fixed at Tuesday 2026-12-01,
so Monday's unfinished tasks carry over into Tuesday's list.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Click a counter to filter the day list | Given today's list with high, medium, low and no-priority tasks, When the user clicks the high counter, Then only the high-priority rows are shown, the high counter is pressed (`aria-pressed=true`) and the other levels are not. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-2 | Digit keys mirror the counters | Given the same list with focus on the rows, When the user presses `2`, `1`, `0`, `3`, Then after each press only the medium, low, no-priority and high rows respectively are shown, and that level's counter is the pressed one. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-3 | Toggling off | Given the high filter is active, When the user clicks the high counter again (or presses `3` again), Then every row is shown again and no level is pressed. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-4 | "None" level | Given a day with open tasks without priority, When the view is shown, Then the counter shows a fourth "none" level after low with their count, and activating it shows only the tasks without priority. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-5 | Works in week and month views | Given tasks of several priorities across a week and a month cell over its visible capacity, When the user activates the medium filter in the week view and switches to the month view, Then every cell shows only medium rows, "+N more" counts only medium rows, and the filter is still active. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-6 | Persists across navigation | Given the low filter is active in the day list, When the user steps to the next day with → and back with ←, Then the filter is still active and both days show only low rows. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-7 | Combines with `/` | Given high "deploy api" and "lunch" and medium "deploy ui", When the user types `/deploy` and activates high, Then only "deploy api" shows; clearing the priority filter shows "deploy api" and "deploy ui"; with high active again, clearing the text shows "deploy api" and "lunch". | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-8 | Counts ignore the priority filter | Given 2 high and 3 medium open tasks, When the high filter is active, Then the high counter shows 2 and the medium counter shows 3. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-9 | Counter stays visible while filtering | Given the high filter is active on a day with one open high task, When the user completes it and its grace ends, Then the counter is still shown with high 0 pressed and the list shows "No matches."; clearing the filter then hides the counter if every count is 0. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-10 | Done tasks with show completed | Given one done and one open high task and "show completed" on, When the high filter is active, Then both rows show, the done one dimmed; with "show completed" off only the open one shows. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-11 | Re-prioritising a filtered row | Given the high filter is active and a high row is selected, When the user presses `p` (it becomes none), Then the row stays visible with the new dot for the grace period, then hides; repeated `p` within the grace keeps it visible; Cmd+Z after it hid restores it as high and shows it again. | e2e: `test/e2e/priority-filter.spec.ts` (list, and once in the week view) |
| AC-12 | Adding while filtered | Given the medium filter is active, When the user adds a task with `n` and types a title, Then the new task has medium priority and stays visible; with the "none" filter a new task has no priority; a single Cmd+Z removes the new task. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-13 | Esc clears | Given the low filter and a `/` text filter are active and no row is selected, When the user presses Esc on the rows, Then both filters are cleared and every row is shown. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-14 | Digits don't fire while typing | Given a level is active (or none is), When the user types "3" or "0" in a task title or in the `/` bar, Then the digit is inserted as text and the priority filter does not change. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-15 | Accessible buttons | Given the counter is shown, When the user tabs to a level and presses Space or Enter, Then it toggles that level's filter like a click; each level has `aria-pressed` and an accessible name like `Filter by high priority: 2 open tasks`. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-16 | AddTask takes an optional priority | Given the API, When a client calls AddTask with `priority` HIGH (or MEDIUM, LOW), Then the task has that priority in the response, in later reads and in the change stream; omitting it (or PRIORITY_UNSPECIFIED) creates a task with no priority; an undefined enum value is INVALID_ARGUMENT and creates nothing; one Undo removes the task in a single step. | acceptance: `add_test.go` (`TestAC16_AddTaskWithPriority`, `TestAC16_AddSubtaskWithPriority`, `TestAC16_OmittedOrUnspecifiedPriorityIsNone`, `TestAC16_UndefinedPriorityIsRejected`, `TestAC16_OneUndoRemovesTheTask`) |
| AC-17 | Subtasks follow the `/` rule | Given a low parent "Release" with a high subtask "Tag build" and a low subtask "Notes", and a high parent "Budget" with a low subtask "Receipts", When the user activates the high filter, Then "Release" shows as a dimmed context row with only "Tag build" below it, "Budget" shows with "Receipts", and the high counter counts "Budget" only. | e2e: `test/e2e/priority-filter.spec.ts` |
| AC-18 | Reminder reveal clears a hiding priority filter | Given the high filter is active and a low task's reminder fires, When the user opens the task from the reminder, Then the priority filter is cleared and the task is shown and selected; with a matching task, the filter stays. | e2e: `test/e2e/priority-filter.spec.ts` |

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

# Calendar views: acceptance criteria

Every acceptance criterion of the calendar-views feature (week and month views with drag and drop
between days) and where it is tested. Almost every criterion is observed in the UI, so the tests
drive the real UI against the real core in `test/e2e`: `calendar-views.spec.ts` (switching,
content, periods, keys, adding, show completed, the filter), `calendar-drag.spec.ts` (drag and
drop) and `calendar-perf.spec.ts` (`@perf`, the switch budget). The API side of AC-17 and AC-18
(a move to another day, onto an empty day and after a day's last task) is an API-level test in
this folder (package `calendarviews_test`). AC-24 is a core unit test, since the API can't create
subtasks yet. AC-28 (the window fits the view) is a UI unit test plus a manual check in the real
app, since the e2e browser has no window to resize. Each test carries a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Switch by key | Given the list view on today, When the user presses `w`, then `m`, then `Shift+L`, Then the week containing today shows (seven columns, Monday first), then the month containing today (weeks starting Monday, today marked), then the list of today. Each view shows the same tasks for each day. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/day.test.ts`, `ui/src/lib/view.test.ts` |
| AC-2 | Switch by tab | When the user clicks the Week, Month and List tabs, Then the matching view shows, and the tab marks the current view. | e2e: `test/e2e/calendar-views.spec.ts` |
| AC-3 | Switching keeps the focused day | Given the list on day D (not in the current week or month), When the user switches to week, then month, then back to list, Then week shows D's week with D's cell selected, month shows D's month with D's cell selected, and the list shows D. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/view.test.ts` |
| AC-4 | View keys ignored while typing | Given the user is editing a title or typing in the filter, When they type `L`, `w` or `m`, Then the letter goes into the text, and the view doesn't change. | e2e: `test/e2e/calendar-views.spec.ts` |
| AC-5 | View remembered | Given the user switched to month view, When the app is restarted, Then it opens in month view, on today's month. | e2e (reload): `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/prefs.test.ts`, `ui/src/lib/view.test.ts` |
| AC-6 | Switch budget | Given a dataset of at least 1,000 tasks spread over the loaded range, When the user switches between list, week and month, Then each switch renders the new view within 50 ms. | e2e (`@perf`): `test/e2e/calendar-perf.spec.ts` |
| AC-7 | Cells show each day's tasks in order | Given tasks on several days of the current week, in a set order, When the week and month views show, Then each day's cell lists exactly that day's tasks, in the same order as the list for that day. | e2e: `test/e2e/calendar-views.spec.ts`; unit (per-day index): `ui/src/lib/stores/tasks.test.ts` |
| AC-8 | Carried-over tasks show twice | Given an unfinished task whose day is earlier in the current week than today, When the week view shows, Then it shows in its own day's cell and in today's cell with the carried glyph. A task completed on day C shows in C's cell. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/stores/tasks.test.ts` |
| AC-9 | Neighbouring-month days | Given a month whose first day isn't a Monday, When the month view shows, Then the first row starts with the last days of the previous month, shown quieter, and their tasks are shown and usable. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/day.test.ts` (`monthGrid`) |
| AC-10 | Month overflow expands in place | Given a day in the shown month with more tasks than a month cell shows, When the month view shows, Then the cell shows its capped rows and "+N more" with the correct N; clicking it (or Enter on it) shows all of that week's tasks in place, and clicking again (or Esc) collapses it. | e2e: `test/e2e/calendar-views.spec.ts` |
| AC-11 | Step periods | Given the week view on the current week, When the user presses `→` twice and `←` once, Then the next week shows, and its tasks are visible immediately, with no empty or loading grid in between. The same holds for month view (one month per step), and `t` returns to the period containing today. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/view.test.ts` |
| AC-12 | Ranges loaded ahead | Given tasks on days two months before and after today (outside the initial load), When the user steps the month view back or forward to reach them, Then each month's tasks are already present when it shows. | e2e: `test/e2e/calendar-views.spec.ts`; unit (`coverRange`): `ui/src/lib/stores/tasks.test.ts` |
| AC-13 | Month step clamps the day | Given the month view focused on January 31, When the user presses `→`, Then February shows with its last day selected. | e2e: `test/e2e/calendar-views.spec.ts`; unit (`addMonths`): `ui/src/lib/day.test.ts` |
| AC-14 | Grid keyboard navigation | Given the week view with tasks on Monday and Tuesday, When the user presses `j`/`k`, then `Shift+→`, then (in month view) `Shift+↓`, Then the selection moves through Monday's rows and stops at the ends, then moves to Tuesday's first row, then to the day one week later. | e2e: `test/e2e/calendar-views.spec.ts` |
| AC-15 | Row actions work in a cell | Given a task selected in a week cell, When the user completes it with `x`, edits its title with Enter, and changes its priority with `p`, Then each change shows in the cell immediately and is reflected in the list view for that day. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/actions.test.ts` |
| AC-16 | Add in a cell | Given the week view, When the user clicks an empty area of Thursday's cell and types a title, then Enter, Then the task is added at the end of Thursday, and a new line is open below it; the same works with `n` on a selected day. | e2e: `test/e2e/calendar-views.spec.ts` |
| AC-17 | Drag to another day at a position | Given tasks A, B on Wednesday and C on Monday in the week view, When the user drags C between A and B in Wednesday's cell, Then Wednesday's order is A, C, B at once, and Monday no longer shows C. | e2e: `test/e2e/calendar-drag.spec.ts`; acceptance (API): `test/acceptance/calendar-views/move_test.go`; unit (landing rule): `ui/src/lib/order.test.ts` (`planCellDrop`) |
| AC-18 | Drop on a cell's empty area appends | Given tasks A, B on Friday, When the user drops a task from another day on Friday's empty area (and on an empty Saturday), Then it lands after B (and alone on Saturday). | e2e: `test/e2e/calendar-drag.spec.ts`; acceptance (API): `test/acceptance/calendar-views/move_test.go`; unit: `ui/src/lib/order.test.ts` (`planAppend`) |
| AC-19 | Reorder inside a cell | Given tasks A, B, C on one day in a week cell, When the user drags C above A in the same cell, Then the order is C, A, B, as in the list. | e2e: `test/e2e/calendar-drag.spec.ts`; unit: `ui/src/lib/order.test.ts`, `ui/src/lib/flip.test.ts` |
| AC-20 | Month view drag | Given the month view, When the user drags a task to a day in another week row of the grid, Then it lands on that day at the drop position. | e2e: `test/e2e/calendar-drag.spec.ts` |
| AC-21 | Undo and redo a drop | Given a task dropped from Monday onto Wednesday, When the user presses Cmd+Z, then Cmd+Shift+Z, Then the task is back on Monday at its old position, then on Wednesday again; the same holds after switching views between the drop and the undo. | e2e (no reload between steps): `test/e2e/calendar-drag.spec.ts` |
| AC-22 | Completed tasks stay on their day | Given "show completed" on and a completed task in a cell, When the user drags it to another day's cell, Then no drop indicator shows, and it stays on its day; dragging it within its own cell reorders it. | e2e: `test/e2e/calendar-drag.spec.ts`; unit: `ui/src/lib/dnd.test.ts` |
| AC-23 | Carried-over task moves from today's cell | Given a task carried over from an earlier day, shown in today's cell, When the user drags it onto a later day in the grid, Then it shows only on that day (no longer in today's cell or its old cell). | e2e: `test/e2e/calendar-drag.spec.ts` |
| AC-24 | Subtasks move with the parent (API) | Given a task with a subtask on day D, When the client moves the task to day E, Then both the task and its subtask have day E. | core unit (the API can't create subtasks yet): `internal/core/planner_test.go` (`TestMoveTaskCarriesSubtasks`, `TestUndoMoveSessionCascadeMerge`); store prediction: `ui/src/lib/stores/tasks.test.ts` |
| AC-25 | Failed move rolls back | Given a drop that the server rejects, Then the task returns to its original day and position and the quiet inline notice shows. | e2e (`failNextWrites`): `test/e2e/calendar-drag.spec.ts` |
| AC-26 | Show completed in every view | Given completed and unfinished tasks in the current week, When the user toggles `h` in week view, then switches to month and list, Then completed tasks show dimmed in place in each view, and hiding them hides them in each view. A task completed in a cell with the setting off stays visible for the grace period, then hides. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/grace.test.ts` |
| AC-27 | Filter in every view | Given tasks "buy milk" on Monday and "write report" on Wednesday, When the user types `/milk` in week view and then switches to month and list (on Monday), Then only "buy milk" shows in each view, Wednesday's cell is empty, and clearing the filter brings every task back. "+N more" counts only matching tasks. | e2e: `test/e2e/calendar-views.spec.ts`; unit: `ui/src/lib/filter.test.ts` |
| AC-28 | The window fits the view | Given the window at any size, When the user switches to the list, week or month view (by key or tab), or the app launches in one, Then the window resizes to that view's fitted size: the list about as wide as its 720 px column plus gutters, the week wide enough for readable compact rows, the month wide and tall enough for every week of its grid (5 or 6) with its capped rows. The resize keeps the window's centre, stays inside the screen's visible area and is capped to it. A manual resize lasts only until the next switch, and the resize never delays the switch. | unit (sizing, placement, no refit of the view already fitted, no-op without the runtime): `ui/src/lib/windowfit.test.ts`; e2e (a switch starts at the top, not at the last view's scroll): `test/e2e/calendar-views.spec.ts`. The e2e browser has no Wails runtime, so App's wiring (the fit on launch before `Window.Show`, on a change of view and on a change in the month's week count) is verified by hand in the real app. |

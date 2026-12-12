# Week and month views with drag and drop between days
Source: https://github.com/nacx/dayplan/issues/11 · Size: large · Format: full

## Problem
dayplan shows one day at a time. The user can't see the week or month ahead at a glance, and
can't move a task to another day by dragging it there. Tenet 2 promises list, week and month
views of the same tasks on one screen, and tenet 4 promises drag between days.

## Goals
- Week and month views next to the existing list view, switched in place with one key or a
  header tab, in under 50 ms. Every view shows the same tasks with the same row (`TaskRow`), and
  every row action works in place in every view.
- Drag a task onto another day's cell, at a chosen position, optimistically and undoably.
- "Show completed" and the `/` filter apply in every view.
- Step through weeks and months without ever seeing an empty or loading grid: neighbouring
  periods are loaded ahead of time.

## Non-goals
- A dedicated keyboard shortcut to move a task to another day (settled with the user). The
  keyboard path to another day is scheduling's (#9) `d` popover and `p`, which, once merged,
  work in every view because cells reuse the row and its keys. This feature does not depend on #9.
- Postpone counting. Whether a move to a later day increases `postpone_count` is scheduling's
  (#9) rule. That rule applies to drag moves too once #9 lands, and this feature doesn't add it.
- Continuous (infinite) scrolling through weeks, and auto-advancing to the next period while
  dragging near the grid's edge. Drags target the cells on screen.
- Times of day, multi-day tasks, a year view, a jump-to action (tenet 10's jump-to is separate work).
- Showing recurring occurrences that don't exist yet. Only real tasks render (#9 generates one
  occurrence at a time).
- Building subtasks (#8). Cells render whatever `TaskRow` renders for a parent (collapsed, with
  its count, once #8 lands).

## Behavior

### Views and switching
- Three views: **list** (today's single-day list, unchanged), **week**, and **month**.
- `w` and `m` switch to week and month; `Shift+L` (`L`) switches to the list (plain `l` is the
  dependencies feature's link key on a selected row). A quiet List · Week · Month tab group in the
  header does the same with one click and marks the current view. The keys are ignored while
  typing in a text field, like the other global keys.
- **Focused day.** All views share one focused day. The list shows it. Week shows the
  Monday–Sunday week that contains it. Month shows the month that contains it. In both grids
  the focused day's cell is the selected cell. A switch keeps the focused day, so the switch
  moves between periods without losing the user's place.
- A view switch renders the new view within 50 ms (tenet 9), with no loading state. The
  selected task, if it is still visible in the new view, stays selected.
- The last view used is remembered across launches, like "show completed". At launch, the
  focused day is today.

### Grids
- Weeks start on Monday in both grids.
- **Week:** seven day columns, Monday to Sunday. Each column header shows the weekday and the
  date. Each column lists that day's tasks as rows.
- **Month:** a grid of the Monday–Sunday weeks that cover the month (4–6 rows). Each cell shows
  its day number and that day's tasks. Days from the neighbouring months fill the first and last
  weeks, shown quieter but fully usable.
- Today's cell is marked. The header names the period ("Dec 1 – 7, 2026" for a week,
  "December 2026" for a month).
- **What a cell shows** is exactly what the list would show for that day: the day's own tasks in
  their order, plus tasks completed that day (ADR 0015). Unfinished tasks from past days
  (carried over) show in their own past day's cell **and** in today's cell with the carried
  glyph, as in the list.
- **Month overflow:** a month cell shows at most a fixed number of rows. When a day has more,
  the cell ends with a "+N more" line, where N counts the hidden rows after show-completed and
  the filter apply. A click on that line, or Enter on it, expands that week's row of the grid in
  place to show every task of its seven days. Collapsing it again (click, Enter or Esc) restores
  the cap. Week columns are never capped (the week view scrolls vertically if a day is long).

### Moving through time
- `←`/`→` and the header ‹ › buttons step one period: a day in the list, a week in week view, a
  month in month view. The focused day moves by the same amount. In month view the day of the
  month is kept, clamped to the last day of a shorter month.
- `t` (and the header's "Today" control, shown when the focused day is not today) brings the
  focused day back to today in the current view.
- The current period and at least one period on each side are loaded ahead of time. Stepping
  never shows an empty grid, a spinner, or a placeholder for tasks that exist. There are no page
  buttons (ADR 0011).

### Selection and keys in the grids
- `↓`/`j` and `↑`/`k` move the selection through the rows of the selected day. Past the last
  row (or before the first), they stop. They don't wrap into another day.
- `Shift+←`/`Shift+→` select the previous or next day. `Shift+↑`/`Shift+↓` select the same
  weekday a week earlier or later (month view only; they do nothing in week view). Selecting a
  day outside the shown period moves the period with it.
- When a day is selected, its first row is selected, or no row if the day is empty.
- Every row key and click works in a cell as it does in the list: edit (Enter, click), notes
  (Shift+Enter), complete (`x`), start/stop (`s`), status (Space), priority (`p`/Shift+P and
  the dot), delete (Cmd+Backspace), reorder within the day (Alt+↑/↓), plus any row keys other
  features add. The row's in-place expansions (editing, notes) open inside the cell.

### Adding in a cell
- A click on a cell's empty area, or `n` while the grid is focused, opens a new-task line at the
  end of the selected day's cell (the clicked cell, or the selected day). Typing a title and
  pressing Enter adds the task to that day, at the end of its order, and opens another line
  below it. Esc, or an empty line losing focus, closes it without adding anything.
- In the list, `n` keeps its current behaviour.

### Drag and drop between days
- A row can be dragged in any view. In week and month views it can be dropped:
  - **between two rows of any cell**: a drop indicator shows where it will land, and it lands
    there, on that cell's day;
  - **on a cell's empty area** (below its rows, or on an empty day): it lands at the end of that
    day.
- Dropping inside the task's own cell reorders it, exactly like the list.
- Dropping onto another day sets the task's day to that day. Its subtasks move with it.
- A completed task can still be reordered within its day, but it can't be dropped on another
  day: no drop indicator shows on other cells, and releasing there changes nothing.
- A carried-over task dragged from today's cell or from its own past cell follows the same
  rules: the day it lands on becomes its day.
- Drops onto a collapsed month cell land at the pointer among the rows it shows. If the cell is
  capped, a drop below the last shown row (or on "+N more") lands at the end of the day.
- The move shows immediately (optimistic). The row animates from its old cell to its new one
  with the standard move motion (FLIP, 120–160 ms; none with reduced motion). If the server
  rejects it, the row returns to where it was, with the existing quiet inline notice.
- Each drop is one undo step. Cmd+Z puts the task back on its previous day and position in
  every view, and Cmd+Shift+Z redoes it. Moves made in one view, by this client or another,
  show at once in every view.
- Dragging keeps 60 fps (tenet 9).

### Show completed and the filter
- "Show completed" (the `h` key and the header switch) is one setting for all views. With it
  off, a task completed in any view stays visible for the usual grace period (~600 ms), then
  hides. With it on, completed tasks show dimmed in place in every cell.
- `/` opens the filter, as in the list. While it is active, every view shows only the rows whose
  title or notes match, and days with no match show as empty cells (the grid keeps its shape).
  The filter text persists across view switches, so switching while filtering keeps the same
  filter applied.

## Acceptance criteria

All criteria are observed in the UI (e2e) unless marked **(API)**.

### Switching
- **AC-1** Switch by key
  Given the list view on today
  When the user presses `w`, then `m`, then `Shift+L`
  Then the week containing today shows (seven columns, Monday first), then the month containing
  today (weeks starting Monday, today marked), then the list of today. Each view shows the same
  tasks for each day.
- **AC-2** Switch by tab
  When the user clicks the Week, Month and List tabs
  Then the matching view shows, and the tab marks the current view.
- **AC-3** Switching keeps the focused day
  Given the list on day D (not in the current week or month)
  When the user switches to week, then month, then back to list
  Then week shows D's week with D's cell selected, month shows D's month with D's cell selected,
  and the list shows D.
- **AC-4** View keys ignored while typing
  Given the user is editing a title or typing in the filter
  When they type `L`, `w` or `m`
  Then the letter goes into the text, and the view doesn't change.
- **AC-5** View remembered
  Given the user switched to month view
  When the app is restarted
  Then it opens in month view, on today's month.
- **AC-6** Switch budget
  Given a dataset of at least 1,000 tasks spread over the loaded range
  When the user switches between list, week and month
  Then each switch renders the new view within 50 ms.

- **AC-28** The window fits the view
  Given the window at any size
  When the user switches to the list, week or month view (by key or tab), or the app launches in one
  Then the window resizes to that view's fitted size: the list is about as wide as its 720 px
  column plus gutters (no wide empty margins); the week is wide enough that compact rows in the
  narrow columns show readable titles; the month is wide and tall enough to show every week of
  the grid (5 or 6) with its capped rows, without scrolling. The resize keeps the window's
  center, stays inside the screen's visible area (never under the menu bar or Dock) and is capped
  to it. A manual resize lasts only until the next switch. The switch itself still renders within
  50 ms (AC-6); the resize never delays it.

- **AC-29** Only the content scrolls
  Given any view with more content than fits
  When the user scrolls (wheel, trackpad, keyboard selection, drag near an edge)
  Then only the content region moves: the list's rows, the week's day columns, the month's week
  rows. The command bar, the period header with the day/period selector and view tabs, and the
  week/month weekday row stay fixed and never slide under the window's traffic-light buttons.
  The footer key hints are always visible: right below the last row when the content is short,
  pinned to the bottom of the window when it scrolls. A view switch starts the content at the top
  with the selected row in view (AC-28's scroll reset now applies to the content region).

### Grid content
- **AC-7** Cells show each day's tasks in order
  Given tasks on several days of the current week, in a set order
  When the week and month views show
  Then each day's cell lists exactly that day's tasks, in the same order as the list for that day.
- **AC-8** Carried-over tasks show twice
  Given an unfinished task whose day is earlier in the current week than today
  When the week view shows
  Then it shows in its own day's cell and in today's cell with the carried glyph. A task
  completed on day C shows in C's cell when show completed is on.
- **AC-9** Neighbouring-month days
  Given a month whose first day isn't a Monday
  When the month view shows
  Then the first row starts with the last days of the previous month, shown quieter, and
  their tasks are shown and usable.
- **AC-10** Month overflow expands in place
  Given a day in the shown month with more tasks than a month cell shows
  When the month view shows
  Then the cell shows its capped rows and "+N more" with the correct N; clicking it (or Enter
  on it) shows all of that week's tasks in place, and clicking again (or Esc) collapses it.

### Moving through time
- **AC-11** Step periods
  Given the week view on the current week
  When the user presses `→` twice and `←` once
  Then the next week shows, and its tasks are visible immediately, with no empty or loading
  grid in between. The same holds for month view (one month per step), and `t` returns to the
  period containing today.
- **AC-12** Ranges loaded ahead
  Given tasks on days two months before and after today (outside the initial load)
  When the user steps the month view back or forward to reach them
  Then each month's tasks are already present when it shows.
- **AC-13** Month step clamps the day
  Given the month view focused on January 31
  When the user presses `→`
  Then February shows with its last day selected.

### Selection and in-place actions
- **AC-14** Grid keyboard navigation
  Given the week view of a week with no carried-over tasks, with tasks on Monday and Tuesday
  When the user presses `j`/`k`, then `Shift+→`, then (in month view) `Shift+↓`
  Then the selection moves through Monday's rows and stops at the ends, then moves to
  Tuesday's first row, then to the day one week later.
- **AC-15** Row actions work in a cell
  Given a task selected in a week cell
  When the user changes its priority with `p`, edits its title with Enter, and completes it with `x`
  (with show completed on, so the completed row stays visible)
  Then each change shows in the cell immediately and is reflected in the list view for that day.
- **AC-16** Add in a cell
  Given the week view
  When the user clicks an empty area of Thursday's cell and types a title, then Enter
  Then the task is added at the end of Thursday, and a new line is open below it; the same works
  with `n` on a selected day.

### Drag and drop
- **AC-17** Drag to another day at a position
  Given tasks A, B on Wednesday and C on Monday in the week view
  When the user drags C between A and B in Wednesday's cell
  Then Wednesday's order is A, C, B at once, and Monday no longer shows C.
- **AC-18** Drop on a cell's empty area appends
  Given tasks A, B on Friday
  When the user drops a task from another day on Friday's empty area (and on an empty Saturday)
  Then it lands after B (and alone on Saturday).
- **AC-19** Reorder inside a cell
  Given tasks A, B, C on one day in a week cell
  When the user drags C above A in the same cell
  Then the order is C, A, B, as in the list.
- **AC-20** Month view drag
  Given the month view
  When the user drags a task to a day in another week row of the grid
  Then it lands on that day at the drop position.
- **AC-21** Undo and redo a drop
  Given a task dropped from Monday onto Wednesday
  When the user presses Cmd+Z, then Cmd+Shift+Z
  Then the task is back on Monday at its old position, then on Wednesday again; the same holds
  after switching views between the drop and the undo.
- **AC-22** Completed tasks stay on their day
  Given "show completed" on and a completed task in a cell
  When the user drags it to another day's cell
  Then no drop indicator shows, and it stays on its day; dragging it within its own cell
  reorders it.
- **AC-23** Carried-over task moves from today's cell
  Given a task carried over from an earlier day, shown in today's cell
  When the user drags it onto a later day in the grid
  Then it shows only on that day (no longer in today's cell or its old cell).
- **AC-24** Subtasks move with the parent (API)
  Given a task with a subtask on day D
  When the client moves the task to day E
  Then both the task and its subtask have day E. (The move used by drag; once #8 lands, the UI
  shows them together on E.)
- **AC-25** Failed move rolls back
  Given a drop that the server rejects
  Then the task returns to its original day and position and the quiet inline notice shows.

### Show completed and filter
- **AC-26** Show completed in every view
  Given completed and unfinished tasks in the current week
  When the user toggles `h` in week view, then switches to month and list
  Then completed tasks show dimmed in place in each view, and hiding them hides them in each view.
  A task completed in a cell with the setting off stays visible for the grace period, then hides.
- **AC-27** Filter in every view
  Given tasks "buy milk" on Monday and "write report" on Wednesday
  When the user types `/milk` in week view and then switches to month and list (on Monday)
  Then only "buy milk" shows in each view, Wednesday's cell is empty, and clearing the filter
  brings every task back. "+N more" counts only matching tasks.

## Edge cases & errors
- A view switch while editing a row or the new-task line: the edit is committed as on blur, then
  the view switches (AC-4 covers typing; blur-commit is the existing row behaviour).
- An empty week or month: the grid shows empty cells, with no empty-state message per cell (AC-11).
- Dropping a task back on its own position: no change and no undo step (existing move no-op rule).
- Dropping a completed task on another day: refused (AC-22).
- A carried-over task dragged within its own past cell reorders it there, and dragged within
  today's cell, it lands on today (AC-23 and the list's existing rule).
- A drop where another client changed the day meanwhile: the server rejects stale neighbours,
  and the task rolls back (AC-25).
- Month step from day 29–31: clamped (AC-13).
- Period steps past the loaded range: prefetch (AC-11, AC-12). A very fast run of steps may
  briefly reach a period whose fetch is still in flight. Its tasks appear as soon as they
  arrive, with no spinner. This is accepted, and a single step never shows it.
- A remote change (another client) to a task on a shown day: it shows in every view at once
  (existing change watching).
- Reduced motion: moves don't animate (design.md).
- A screen smaller than a view's fitted size: the window takes the screen's visible area
  instead, and the view keeps working at that size (AC-28).
- Switching back to the view already shown: no resize (AC-28).
- Running outside the app (browser/e2e without the Wails runtime): resizing is a quiet no-op.

## Open questions
None.

## Users & scenarios
- A single user on macOS planning the week on Monday morning: opens week view with `w`, drags
  tasks from today to Wednesday and Thursday, adds a task to Friday by clicking its cell, and
  goes back to today's list with `Shift+L`.
- At the start of a month: opens month view with `m`, sees a busy day's "+3 more", expands that
  week, and moves two tasks to quieter days. Cmd+Z undoes a mis-drop.
- Looking for a task: types `/report` in month view to see which days have one.

## Rollout & migration
- UI-only for the views. No database migration. If a range read must change to load periods
  ahead (for example, bounding the span server-side, as ADR 0011 requires), it stays additive and
  `make breaking` passes against main.
- ADR 0008 moves from "to be implemented" to implemented, and its consequences are updated with
  anything the design settles (for example, the shared prefetch helper of ADR 0011).
- docs/design.md gains the week/month layout and the view keys. The key hints in the footer
  list `w`/`m`/`L`.
- No feature flag (single-user local app).

## Observability & success metrics
- No telemetry (local only). The 50 ms view-switch budget (AC-6) and 60 fps drag are tenet 9
  budgets: AC-6 is measured by an automated test, and drag smoothness is checked by hand in the
  real app (a human step, per project learnings).
- Any range-read change stays within the existing snapshot benchmark budget (`make bench`).

## Security & privacy considerations
- Local only, with no new trust boundary. Any range-read change keeps server-side bounds on page
  size and span (ADR 0011), so a client can't request an unbounded read.

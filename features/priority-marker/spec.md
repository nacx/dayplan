# Align the priority marker in every view
Source: https://github.com/nacx/dayplan/issues/32 · Size: small · Format: lean

## Problem
A task's priority dot is drawn right after its title, so it moves with the title's length. In a
list, the dots form a ragged line, and it is hard to scan which tasks are high priority. The same
row is used in the day list and in the week and month cells, so the problem shows up in every
view. Nothing shows how many tasks of each priority a view holds.

## Goals
- The priority dot sits at the same horizontal position on every row of a view (day list, week
  column, month cell), whatever the title's length and whichever other glyphs the row shows.
- Rows without a priority keep that slot, so titles and dots line up.
- A small, quiet per-priority counter shows how many open tasks of each priority the current view
  holds.

## Non-goals
- Changing the priority levels, their colours, or how priority is set (`p`, Shift+P, click on the
  dot all stay as they are).
- Filtering or sorting by priority. The counter is display only.
- Any API, core or data change. Priority is already on every task the UI loads.
- Rendering subtasks, or the repeat glyph (scheduling owns it). The layout must leave room for the
  row's other glyphs, but adds none.

## Behavior
- **Fixed position.** The exact spot (e.g. leading next to the checkbox, or trailing at the right
  edge) is chosen by the user from the visual design options at the design gate. Whatever is chosen,
  in a given view and row density, the dot's horizontal centre is the same on every row, within 1 px.
  This holds for long and short titles, titles that are truncated with an ellipsis, rows with or
  without the in-progress tag, carried-over, blocked/linked and notes glyphs, and selected and
  unselected rows.
- **Empty slot.** A row whose task has no priority keeps the dot's slot in every view, compact week
  and month rows included, and always shows a faint empty ring there (revised at the design gate: it
  is no longer hidden until hover). Clicking it (or pressing `p`) sets low priority.
- **Unchanged dot behaviour.** Click cycles none → low → medium → high → none without starting an
  edit or moving the selection. `p` and Shift+P cycle forward and back. The dot's accessible name
  stays `Priority: none|low|medium|high`. A done task's dot stays dimmed. While the title is being
  edited, the dot isn't shown, but its slot stays, so the row doesn't jump.
- **Counter.** Each view shows one counter for low, medium and high. Its placement is chosen with the
  design options. It counts the **open** tasks (not done; in progress counts as open) that the
  current view shows:
  - Day list: the tasks of the visible day's list, carried-over tasks on today included.
  - Week / month: every task in the period's cells, counted once when it appears in two cells, and
    including tasks collapsed behind a month cell's "+N more".
  - It follows the `/` filter: only tasks that match are counted.
  - Tasks without a priority aren't counted. Done tasks never count, even when "show completed"
    is on.
  - It shows all three levels, a level with no tasks as 0, so the positions don't shift. When all
    three counts are 0, the counter isn't shown.
  - It updates in place as soon as a task's priority, status, day or title changes, a task is added
    or deleted, the filter changes, or the user moves to another day or period. It never shows a
    loading state.
  - It is not interactive: clicking it does nothing, and it isn't in the tab order. Each level has
    an accessible name such as `3 high priority open tasks`. Its colours are the dots' colours, in
    light and dark.

## Acceptance criteria
- **AC-1** Dots align in the day list
  Given a day with tasks of every priority (none, low, medium, high), with short titles and long
  titles that wrap onto several lines (the list wraps; compact rows truncate, see AC-2/AC-3), and with rows showing the in-progress tag, the carried-over, blocked, linked and notes
  glyphs
  When the day list is shown
  Then every row's priority dot has the same horizontal centre (±1 px), including the empty ring of
  rows with no priority.
- **AC-2** Dots align in the week view
  Given the same tasks spread over several days of a week
  When the week view is shown
  Then within the focused (wide) column, every row's dot has the same horizontal centre (±1 px),
  and within each compact column, every row's dot (or empty slot) has the same horizontal centre
  (±1 px), whether or not the row is selected.
- **AC-3** Dots align in the month view
  Given tasks of every priority with titles of different lengths in month cells
  When the month view is shown
  Then within each cell, every row's dot (or empty slot) has the same horizontal centre (±1 px).
- **AC-4** Titles line up regardless of priority
  Given rows with and without a priority in the same list, week column or month cell
  When the view is shown
  Then every row's title starts at the same horizontal position (±1 px).
- **AC-5** Empty ring is always shown (revised at the design gate)
  Given a task with no priority
  When its row is shown, hovered or not, selected or not, in a full or compact row
  Then its empty ring is visible (not opacity 0) in the dot's slot, drawn as a faint outline distinct
  from the filled low, medium and high dots.
- **AC-6** Dot behaviour is unchanged
  Given a task in any view
  When the user clicks its dot, or presses `p` / Shift+P with the row selected
  Then the priority cycles as before, no edit starts, the selection doesn't move, and the dot keeps
  its accessible name `Priority: <level>`.
- **AC-7** No jump while editing
  Given a row with a priority
  When the user starts editing its title
  Then the dot isn't shown and the title's left edge doesn't move (±1 px).
- **AC-8** Counter counts open tasks of the day list
  Given a day with 2 high, 1 medium and 3 low open tasks, 1 open task without priority, 1 done high
  task, and show completed on
  When the day list is shown
  Then the counter shows high 2, medium 1, low 3.
- **AC-9** Counter counts the period once per task
  Given a week whose cells show 1 high task twice (an echo) and 2 medium tasks, and a month with
  more than 4 tasks in one cell so that some sit behind "+N more"
  When the week view, then the month view, is shown
  Then the week counter shows high 1, medium 2, low 0; and the month counter includes the collapsed
  tasks.
- **AC-10** Counter follows the filter
  Given a day list with high tasks titled "deploy" and "lunch"
  When the user types `/` and "deploy"
  Then the counter shows high 1; and clearing the filter brings it back to 2.
- **AC-11** Counter updates in place
  Given a day list showing the counter
  When the user changes a task's priority with `p`, completes a task, adds a high task, deletes a
  task, or undoes any of these
  Then the counter reflects the change immediately, without a reload or loading state.
- **AC-12** Counter hides when empty and keeps its positions
  Given a view whose open tasks have no priority (or no open tasks)
  When the view is shown
  Then no counter is shown; and given a view with only high tasks, the counter shows all three
  levels with low 0 and medium 0.
- **AC-13** Counter is quiet and accessible
  Given a view showing the counter
  When the user clicks it or tabs through the window
  Then nothing happens and it never takes focus; each level exposes an accessible name such as
  `2 high priority open tasks`; and its colours match the dots in light and dark mode.

- **AC-14** Counter counts top-level tasks only (added after rebasing onto subtasks)
  Given a day list with a high top-level task whose expanded subtasks include 1 high and 1 medium open
  subtask
  When the day list is shown, and again with a `/` filter that matches only a subtask (its parent
  shown dimmed as context)
  Then the counter counts only top-level tasks: high 1 in the first case; and in the filtered case
  neither the matching subtask nor the dimmed parent is counted, so the counter is hidden.

## Edge cases & errors
- Very long or truncated titles, compact rows, selected vs unselected compact rows → AC-1–AC-3.
- Rows with every other glyph at once (tag, carried, blocked/linked, notes) → AC-1.
- Unprioritised rows in compact cells, where today nothing is rendered → AC-2, AC-3, AC-5.
- Editing the title → AC-7.
- Done tasks (dimmed dot stays; not counted) → AC-6, AC-8.
- Echoes in the week and month views, and "+N more" → AC-9.
- `/` filter → AC-10. Undo → AC-11.
- No prioritised open tasks → AC-12.
- Carried-over tasks on today count in today's list and today's cell → covered by AC-8's
  "tasks of the visible day's list" (e2e NOW is Tuesday 2026-12-01, so Monday's unfinished tasks
  carry into Tuesday).
- Errors: none new. Priority changes keep their existing error handling.

## Open questions
- Exact dot position and counter placement: decided by the user from the 3 visual design options
  in the design phase (owner: user, design gate).

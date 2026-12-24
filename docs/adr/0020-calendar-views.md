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

# 20. Calendar views: one mounted view, moves between days

**Status:** accepted (2026-12-02), implements [0008](0008-custom-calendar-views.md); amends
[0007](0007-pragmatic-dnd.md), [0013](0013-undo-steps.md) and
[0017](0017-explicit-neighbour-moves.md)

**Context.** The week and month views show the same tasks as the day list, in place, and switch
in under 50 ms (tenets 1 and 9). The list held its view state itself: the grace period of a
completion, the `/` filter, the selection, the new-task line and the row actions. The grids need
all of it, and a grace period or a filter must survive a view switch. Dragging a task to another
day is a move (ADR 0017) onto a calendar cell, the target ADR 0007 reserved. A task's subtasks
always carry their parent's day, so a move to another day must move them too, and a run of moves
in one session must still undo as one step. Tenet 4 asks for a keyboard equivalent of every drag;
the keyboard path to another day is scheduling's date popover (#9), which isn't built yet.

**Decision.**
- **One mounted view.** `App` owns a `ViewState` (the view mode, remembered in prefs; the focused
  day as an offset from today; the selected task, shared by every view; period stepping), one
  `Grace` and one `Filter`, and mounts exactly one view, list or grid, over them. Only the mounted
  view registers row keys and a drag monitor. Row intents (`rowActions`), the command bar and the
  new-task line are shared by the list and the grid cells.
  - *Amended by the priority filter (#30), then by [0047](0047-unified-task-filters.md):* `App`
    also owns the priority and status filters' `TaskFilters`, with its own filter `Grace`, for the
    same reason: view-wide state survives view switches. See [architecture.md](../architecture.md).
- **Grids.** Weeks start on Monday. The week view shows seven columns; the focused day's column
  is wide and renders full rows, the others render `compact` rows. The month view shows day cards
  in full weeks with an ISO week-number column and narrower weekends; a card shows at most 4 rows,
  then "+N more", which expands that week's row in place. The selector is three glyph toggles
  (list, week, month) in a "View" tab list. Keys: `w` week, `m` month, `L` list; ←/→ step one
  period (a day, a week, or a month clamped to its last day) and `t` returns to today.
- **Rows (implements 0008).** Cells render `TaskRow`, which gains `compact` (single line, hidden
  affordances while not selected). A task rendered in two cells (carried over to today, or
  completed on a later day than its own, ADR 0015) has one canonical rendering, in its own day's
  cell when that cell is shown; the others are echoes with day-suffixed DOM IDs and `data-echo`,
  still draggable.
- **Drag to another day (amends 0007).** `dnd.ts` gains the day target: drag data carries the
  task's day, the cell it started in and whether it's done; a drop on a row lands on the cell's
  day at the drop point, a drop on a cell's empty area appends to the day. A completed task only
  reorders within its own day, in every view: in the list too, a task of an earlier day completed
  today no longer adopts today, by drag or by Alt+↑/↓ (drag-reorder let it).
- **Moves carry subtasks (amends 0017).** A move to another day rewrites the task and every
  descendant (each keeps its rank) in one step and one event, not one row.
- **Session merges (amends 0013).** Same-session move steps merge their after states by union,
  newer wins (the before states keep the oldest), so a run whose first step crossed days still
  redoes the subtasks.
- **Tenet 4 exception.** There is no dedicated key to move a task to another day. The keyboard
  path is scheduling's `d` popover (#9). Until it lands, moving a task to another day by keyboard
  isn't possible: a deliberate, temporary exception.

**Consequences.** A view switch rebuilds one view from the store's per-day index, so the store's
projections must stay cheap for 42 cells. Grids use the full window width, an exception to the
720 px content width. `TaskList` no longer owns the grace period, the filter or the selection.
Every new drop surface gets its own landing rule in `order.ts`, table-tested over every group
shape. The UI's move prediction and undo mirror carry descendants and merge by union, as the
core does.

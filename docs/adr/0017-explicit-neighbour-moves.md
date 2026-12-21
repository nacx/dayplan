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

# 17. Explicit-neighbour moves; the UI interprets drops

**Status:** accepted (2026-12-02), builds on [0006](0006-fractional-ranking.md) and
[0007](0007-pragmatic-dnd.md), refined by [0019](0019-subtasks.md) (subtask parents, a parent's
move carries its subtasks); amended by [0020](0020-calendar-views.md): a move to another day
rewrites the task and its descendants; amended by [0043](0043-android-gestures-drops-and-day-views.md):
view-stream clients (the phone) send the Mac's drop point and the core lands it (`DropTask`)

**Context.** Reordering a day's list by drag and drop or by keyboard needs a rule for where a task
lands. The reading of a drop depends on the view: which rows are visible (a filter, show
completed), how carried-over and completed tasks are grouped, and which day is being viewed. The
core serves more than one possible UI, and the UI predicts every change before the core answers
(ADR 0014), so the rank it predicts must equal the one the core computes. Nesting (subtasks) and
moving tasks between days in the calendar views will need the same placement.

**Decision.**
- `MoveTask` takes the task, an optional target day and its explicit neighbours: the task that
  will come right before it (`after_task_id`) and the one right after it (`before_task_id`), empty
  for a list end. The neighbours must be live top-level tasks on the target day and adjacent in that
  day's order, ignoring the moved task.
- The **core owns the placement invariants**: it checks the neighbours, computes the rank between
  them with `domain.RankBetween`, rewrites one row, and records one undo step. A move to where the
  task already is records nothing. Malformed requests are `INVALID_ARGUMENT`; neighbours that no
  longer fit the stored order (unknown, deleted, a subtask, on another day, not adjacent) are
  `FAILED_PRECONDITION`, so a stale view is detected rather than silently misplacing the task.
- The **UI owns the reading of a drop**: visible rows, filters, the carried-over and completed
  groups, and which day a task adopts. It turns a drop into explicit neighbours
  (`ui/src/lib/order.ts`) and predicts the same rank. This rule is UI policy and has no Go mirror.
- Nesting and calendar moves follow this pattern. `AddTask`'s `after_task_id` anchor, resolved in
  the core, is the earlier pattern and stays as is until a feature reworks it.
- **Rank ties** (two neighbours with equal ranks, possible after cross-client undo) can't place a
  task between them: the core answers `FAILED_PRECONDITION` and the UI shows its quiet notice
  instead of predicting a wrong place. This is a known limit until ranks are rebalanced (ADR 0006).

**Consequences.** The core stays generic and strict, and any consumer can place tasks precisely.
Each UI carries its own landing rule, tested as a pure module. Concurrent changes surface as
`FAILED_PRECONDITION`, which a client handles by refreshing its view. Ties stay possible until
rebalancing exists.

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


# 43. Android gestures: the core lands drops; day views take a day

**Status:** accepted (2026-12-21); amended by [0044](0044-android-calendar-period-views.md): `DropTask` lands drops from another day's view (`planCellDrop`) and at the end of a day (`planAppend`); amends [0017](0017-explicit-neighbour-moves.md) (view clients let
the core land a drop), [0039](0039-android-day-views-and-zone.md) (`WatchDay` takes a day; carry-over
only into today) and [0041](0041-android-editing-and-targeted-undo.md) (the overlay predicts the order of
a pending drop, and pending edits apply only to their own day's view)

**Context.** The phone gets drag to reorder, nest and un-nest, TalkBack moves, and navigation to other
days. Three things don't fit the existing rules:
- **The landing rule.** ADR 0017 makes each UI read a drop into explicit neighbours, and the Mac's rule
  lives in `ui/src/lib/order.ts`. A Kotlin copy would put a product rule in Kotlin, which ADR 0028
  forbids. It also couldn't be right: the day view holds only part of the earlier days (their
  unfinished tasks and those completed on the viewed day), so the phone can't name adjacent neighbours
  inside the carried-over block.
- **Other days.** `WatchDay` serves only the local today, and `Task.InRange` carries unfinished tasks
  into any day. The Mac carries them only into today.
- **Prediction.** ADR 0041's overlay predicts the edited task only; order comes from the view. A drop
  must show its result on the next frame.

**Decision.**
- **`DropTask` lands drops for view clients.** The request is the Mac's `Drop`: the visible rows above
  and below the drop point (`above_task_id`, `below_task_id`, either empty at a list end) and the subtask
  list it lands in (`parent_task_id`, empty for the top level), plus the view's `day`.
  - `internal/core/drop.go` `resolveDrop` is a literal port of `order.ts` `planMove`, `land` and
    `underParent`. It runs over the core's orders: the view's top-level order (`ShownOn`), each day's
    full order and each parent's subtasks. It then runs `MoveTask`'s path (`moveLocked`), so a drop is
    one undo step of kind move.
  - A drop the port would return null for is either already there (OK, no step, same revision) or
    caught first as `ErrPrecondition`: the task, a named row or the parent isn't in the view or in the
    drop's list. A stale drop is never a silent success.
  - The Mac keeps `order.ts`. One fixture list, `test/fixtures/drops.json`, drives `order.test.ts` and
    `drop_test.go` (and the phone's row-reading tests), so the copies change together.
- **Kotlin reads rows, not landings.** The phone ports `order.ts`'s row reading (`dragDrop`,
  `keyboardDrop`, `siblingDrop`) and `tree.ts` `mayNest`, which ADR 0017 calls UI policy, in
  `today/Drops.kt`. Its other mirrors are named so they change with the Go rules:
  - `predictDrop`: a prediction of order and day adoption, for the next frame only;
  - `mayNest`: the presentation of the nest zone (the core's `checkParent`/`checkSeries` decide);
  - the hidden no-op Move up of TalkBack (a heuristic over the visible rows).

  TalkBack's Make subtask and Move out of parent use `NestTask`/`UnnestTask`, as the Mac's Tab and
  Shift+Tab do.
- **Day views take a day.** `WatchDayRequest.day` is optional: unset follows the local today, a set day
  stays fixed, and both are rebuilt at the rollover. `domain.Task.ShownOn(day, today)` is
  `InRange(day, day)` on today; on any other day it is the day's own tasks plus those completed on it.
  `carried_over` is set only in today's view.
- **The overlay.** `Edit.Move` predicts the drop's order. `Add`, `Restore` and `Move` carry their view
  day and apply only to that day's view, so a day change never shows another day's pending rows.

**Consequences.**
- Two copies of the landing rule (TS, Go) and one of the row reading (Kotlin) exist on purpose. The
  shared fixtures are the guard, and a new case goes into the fixture file, not into one suite.
- A later feature can move the Mac's list view onto `DropTask` and drop the TS landing copy.
- Drops are resolved against the core's current state, not a predicted view, so concurrent edits
  refuse fewer of them.

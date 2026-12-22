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


# 44. Android calendar: period views, and drops onto other days

**Status:** accepted (2026-12-22); amends [0039](0039-android-day-views-and-zone.md) (screens may read
period views) and [0043](0043-android-gestures-drops-and-day-views.md) (`DropTask` lands drops from
another day's view and at the end of a day)

**Context.** The phone gets a week agenda (the seven days of a week in one list, where a task can be
dragged into another day), a month grid (each day's unfinished tasks) and "Move to day…". Three things
don't fit the existing rules:
- **Views.** `WatchDay` serves one day per stream. Seven streams would show a move between two days
  half applied (the task in two days, or none) and cost seven goroutines and scans per commit. A
  period's totals can't be summed from them either: a task carried into today shows under its own day
  and under today. `GetSnapshot` ranges use `InRange`, which carries unfinished tasks into every day.
- **Drops onto another day.** `DropTask` refuses a task its view doesn't show, and a drop that names no
  row. The Mac already has rules for both in its calendar cells: `order.ts` `planCellDrop` (a task of
  another day dropped among a cell's rows) and `planAppend` (a drop on a cell's empty area).
- **The header swipe.** The phone's header is too small for a day swipe, now that ‹ › and the month
  grid are there.

**Decision.**
- **Period views.**
  - `WatchDays(from, count ≤ 7)` streams the views of consecutive days in one message. `days[i]` is
    exactly `WatchDay`'s view of `from+i` (`ShownOn`, carry-over only into today). Its `counts` count
    each top-level task shown on any of the days once.
  - `WatchDayCounts(from, count ≤ 42)` streams each day's counts, for a month grid.
  - Both are built in one pass. A top-level task can only be shown on its own day, its completion
    day and today, so bucketing costs O(1) per task.
  - Both share the latest-value watcher with `WatchDay` (`internal/core/watch.go` `watchView`).
  - The week's response nests `WatchDayResponse` on purpose, so a client reads each day as it reads
    a day. A field added later to the day view appears in the week too.
- **`DropTask` dispatches, in order:**
  1. A parent → `underParent`. A completed task the view doesn't show is refused.
  2. No row and no parent → `appendDrop`, a port of `planAppend`: the end of the day, at the top level.
     It also ports the guard the Mac keeps in its drag layer (`dnd.ts`): a completed task never goes
     to a day other than its own.
  3. A task the view shows → `planMove`, as in ADR 0043.
  4. Any other task → `cellDrop`, a literal port of `planCellDrop`: an open task takes the day. A
     completed one is refused.

  Step 3 keeps the phone's Day rule for every task its view shows, in Week too. A carried task dropped
  among today's carried rows keeps its own day, where the Mac's cells (which route by the task's own
  day) would make it take today. The phone shows the same today section in Day and Week, so one rule
  per view wins.
- **Shared fixtures.** `test/fixtures/drops.json` gains a viewed day per case and the `planCellDrop`
  and `planAppend` sections. `order.test.ts` and `drop_test.go` both read them. Cases the Mac never
  sends (the done guard, cross-day nesting) are `coreOnly`. Phone-only row reading over the agenda's
  sections lives in a `sectionDrop` section, which only `DropsTest.kt` reads.
- **No header day swipe on the phone.** Days, weeks and months change with ‹ ›, the Today control and
  the month grid.

**Consequences.**
- Three earlier acceptance cases now land instead of failing: a drop naming no row, and an open task
  dropped in another day's view (android-gestures `errors_test.go`).
- The Mac could move its calendar cells onto `DropTask` and drop its TS copies of `planCellDrop` and
  `planAppend`. The fixtures already pin both.
- Clients count a day's unfinished tasks as `open + in_progress` from the counts. The core sends both
  numbers, so no rule moves to the client.

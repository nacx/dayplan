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

# 47. Unified task filters: multi-select priority and status, kept in each client

**Status:** accepted (2026-12-23); refines [0039](0039-android-day-views-and-zone.md), and through it
[0028](0028-android-shell.md) (Kotlin computes in-memory presentation filters and their counts).

**Context.** The desktop filtered by one priority level ([priority-filter](../design.md)), the phone
only by show completed, and neither by status ("what am I blocked on?", "what needs follow-up?"). The
two apps filtered in different ways, so a habit built on one didn't carry over. ADR 0039 says Kotlin
"filters by display preferences and formats": every product rule comes from the core.

**Decision.**

- **One filter model on both apps.** Two dimensions, **priority** (high, medium, low, none) and
  **status** (To do, In progress, Waiting for feedback, Waiting for review, Needs follow-up, Blocked,
  Done), plus show completed (unchanged, still persisted). Both are **multi-select**: OR within a
  dimension, AND across. Blocked matches the Blocked status and any open task an unfinished
  prerequisite blocks. **Done** is a status value: selecting it shows completed tasks whatever show
  completed is. A task added while filtered takes none of the filters' values and stays shown until
  the day, period or mode changes.
- **Counts.** Every option shows how many top-level tasks of the view it matches; each dimension
  applies only the other dimension's selection.
- **Client-side, in memory.** The filters are a projection of the tasks each app has loaded, like the
  desktop's `/`: no API, core or store change, and nothing filtered is ever written. They reset on
  restart. On Android this **refines 0039**: the view model computes the filters and their per-option
  counts in Kotlin, from the view's fields (phase, priority, `blocked_by_prerequisite`), as
  presentation.
- **One rule, two implementations, one fixture.** `ui/src/lib/filter-rules.ts` and
  `android/.../today/Filters.kt` implement the rule; both suites read `test/fixtures/filters.json`
  (rows, context rows and counts), as `drops.json` keeps the drop ports in step (0043).
- **Rows leaving a filter: a match diff.** Each view keeps the ids that matched at its last state of
  the same scope (view, day or period, selection). An id that matched and still shows but no longer
  matches, by any route (an edit, a cascade, an unblocking prerequisite, a sync), stays for the
  platform's completion grace (600 ms desktop, 2 s phone), then hides; a match again ends it. The
  first render after the change already keeps the row (a pending baseline), so it is never torn down
  and rebuilt. On the desktop the diff runs in the view's `$effect.pre`, whose hide moves the
  selection only if the row still doesn't show; on the phone it is an `onEach` before `stateIn`, so
  it stops with the stream (0028's battery rule).

**Consequences.**

- The desktop's priority filter becomes multi-select, and new tasks no longer take the active level
  (the priority-filter rule that did is gone).
- A change to the filter rule changes two files and the fixture together; a case in the fixture is the
  contract both must meet.
- Filtering a large week stays an O(n) pass over loaded tasks on each change, within the list budgets.

**Alternatives.**

- *Filtering in the core* (a filter on WatchDay/WatchDays): one implementation, but an API change and
  a round trip on a toggle that must be instant. Rejected.
- *Starting the grace per action* (as the old re-prioritise grace did): misses rows that leave by
  cascade, link changes or sync, and kept two diverging hide paths. Rejected.

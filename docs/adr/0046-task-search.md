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

# 46. Task search: SearchTasks in the core, an overlay over Today, a reveal on any day

**Status:** accepted (2026-12-23); amends [0011](0011-api-pagination-and-intent-rpcs.md) (a "Show more"
row and `total_count` for phone search results); refines [0039](0039-android-day-views-and-zone.md)
(search results are a query, not a view stream).

**Context.** The phone shows one day or one week at a time and had no way to find a task by its text;
the desktop's `/` filter only narrows the rows already loaded. The only text search in the core,
`SearchLinkCandidates`, is a bounded type-ahead ([0018](0018-task-links.md)): titles only, open
top-level tasks, at most 20, no paging. ADR 0039 says a phone screen reads the core, never a Kotlin
copy of its rules.

**Decision.**

- **The core searches.** `PlannerService.SearchTasks` (`GET /v1/tasks:search`) matches the trimmed query
  as a case-insensitive substring of a live task's title or notes (`strings.ToLower`, the rule the link
  search shares through one helper), on every day and in every phase, subtasks included; a blank query
  matches nothing. It is a scan of the in-memory graph under the core's lock, like the link search: no
  store query, no index.
- **Order.** Open tasks first, by distance in days from the core's today to the task's own day, the
  later day on a tie, then in the day view's order (the top-level position, a subtask after its
  parent); then done tasks, most recently completed first. "The task's day" is its planned day, also for
  an overdue task the day view carries to today.
- **Paging.** `page_size` (0 = 50, clamped to 200) and an opaque `page_token` as in 0011, but the token
  is an **offset bound to the query** (`s1|offset|fnv-64a of the lower-cased query`, base64url), not a
  keyset: each page is computed afresh over a two-section order. A change between pages, or a new day,
  can skip or repeat a match; clients de-duplicate by id. A token for another query, or a malformed
  one, is INVALID_ARGUMENT.
- **`total_count`**, new to the API, counts every match when the page is computed; the scan is complete
  anyway.
- **Excerpts, not notes.** A match carries its task with notes cleared, its parent's title, and, when
  only the notes match, a one-line excerpt around the first match (at most 120 characters, or the match
  plus 60): a page never carries full notes.
- **Amends 0011.** 0011 says the UI loads pages eagerly and shows no page controls. Phone search results
  show the first 50 and an explicit "Show more" row: a search can match hundreds of tasks, and the user
  chose to load them on demand.
- **Refines 0039.** Search results are a query re-run on each keystroke, on "Show more" and when search
  reopens, not a latest-value view stream: they need no fan-out, and live refresh while idle is not a
  requirement. 0039's view bounds don't apply to them.
- **Android.** The search overlay is drawn over Today, like the task detail, so closing it leaves the
  view, day and scroll position as they were. It opens from a magnifier in the bottom entry bar, with
  its field docked at the bottom above the keyboard. The latest query wins (`flatMapLatest`), and the
  last query lives for the process. Choosing a result reads the task's current state from
  `WatchTask`'s first message (deleted → "Task no longer exists"). It then moves the current mode's
  view to the task's day and shows that row even when the view would hide it (a done task with "show
  completed" off, a subtask under a collapsed parent), without changing either preference, and flashes
  it.

**Consequences.**

- One more RPC on the hot keystroke path, guarded by `BenchmarkSearchTasks` and `BenchmarkSearchTasksRPC`.
- A Kotlin highlight mirrors the core's match for presentation only: in a few Unicode special cases
  (e.g. 'İ') a found match may not be highlighted.
- The desktop's `/` filter is unchanged. A desktop global search could reuse `SearchTasks` later.

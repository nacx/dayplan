/**
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// The priority and status filter RULE (spec unified-filters): which tasks pass the selected
// priorities and statuses, and the per-option counts. Pure: it never imports the store (the
// caller binds Blocked to TaskStore.blocked). Not the `/` text filter (filter.svelte.ts) nor the
// filter STATE (task-filters.svelte.ts). Android's Filters.kt is its twin; both read
// test/fixtures/filters.json.

import type { Priority, Task } from "../gen/dayplan/v1/planner_pb";
import type { PriorityCounts } from "./priority";
import type { StatusKey } from "./status";

/** Whether an unfinished BLOCKED_BY prerequisite blocks `t` (bound to TaskStore.blocked). */
export type Blocked = (t: Task) => boolean;

/** The selected values; an empty set leaves that dimension off. */
export type FilterSel = {
  readonly priorities: ReadonlySet<Priority>;
  readonly statuses: ReadonlySet<StatusKey>;
};

/** Per-option counts of top-level tasks: each dimension applies only the other one's selection. */
export type FilterCounts = { priority: PriorityCounts; status: Record<StatusKey, number> };

/**
 * Whether `t` is in status `s`. Blocked also matches an open task blocked by a link; Done matches
 * only done tasks, and a done task matches no other status.
 */
export function statusMatches(_t: Task, _s: StatusKey, _blocked: Blocked): boolean {
  throw new Error("not implemented");
}

/** Both dimensions: OR within a dimension, AND across; true when nothing is selected. */
export function filterMatches(_t: Task, _f: FilterSel, _blocked: Blocked): boolean {
  throw new Error("not implemented");
}

/**
 * Counts over top-level `tasks`, done ones included (the caller applies only `/`). Priority:
 * open tasks (and done ones while Done is selected) passing the status selection. Status: open
 * tasks in that status (done tasks for Done) passing the priority selection.
 */
export function filterCounts(
  _tasks: Iterable<Task>,
  _f: FilterSel,
  _blocked: Blocked,
): FilterCounts {
  throw new Error("not implemented");
}

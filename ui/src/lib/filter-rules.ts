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

import { Priority, type Task } from "../gen/dayplan/v1/planner_pb";
import type { PriorityCounts } from "./priority";
import { STATUSES, statusInfo, type StatusKey } from "./status";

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
export function statusMatches(t: Task, s: StatusKey, blocked: Blocked): boolean {
  const own = statusInfo(t.phase).key;
  if (s === "done" || own === "done") return own === s;
  return own === s || (s === "blocked" && blocked(t));
}

/** Whether `t` passes the priority selection (none selected passes). */
function priorityPasses(t: Task, f: FilterSel): boolean {
  return f.priorities.size === 0 || f.priorities.has(t.priority);
}

/** Whether `t` passes the status selection (none selected passes). */
function statusPasses(t: Task, f: FilterSel, blocked: Blocked): boolean {
  if (f.statuses.size === 0) return true;
  for (const s of f.statuses) if (statusMatches(t, s, blocked)) return true;
  return false;
}

/** Both dimensions: OR within a dimension, AND across; true when nothing is selected. */
export function filterMatches(t: Task, f: FilterSel, blocked: Blocked): boolean {
  return priorityPasses(t, f) && statusPasses(t, f, blocked);
}

const PRIORITY_KEY: Record<Priority, keyof PriorityCounts> = {
  [Priority.UNSPECIFIED]: "none",
  [Priority.LOW]: "low",
  [Priority.MEDIUM]: "medium",
  [Priority.HIGH]: "high",
};

/**
 * Counts over top-level `tasks`, done ones included (the caller applies only `/`; it passes each
 * task once). Priority: open tasks (and done ones while Done is selected) passing the status
 * selection. Status: open tasks in that status (done tasks for Done) passing the priority
 * selection.
 */
export function filterCounts(tasks: Iterable<Task>, f: FilterSel, blocked: Blocked): FilterCounts {
  const priority: PriorityCounts = { high: 0, medium: 0, low: 0, none: 0 };
  const status = Object.fromEntries(STATUSES.map((s) => [s.key, 0])) as Record<StatusKey, number>;
  const withDone = f.statuses.has("done");
  for (const t of tasks) {
    const done = statusInfo(t.phase).key === "done";
    if ((!done || withDone) && statusPasses(t, f, blocked)) {
      priority[PRIORITY_KEY[t.priority] ?? "none"]++;
    }
    if (!priorityPasses(t, f)) continue;
    for (const s of STATUSES) if (statusMatches(t, s.key, blocked)) status[s.key]++;
  }
  return { priority, status };
}

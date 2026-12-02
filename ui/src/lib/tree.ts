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

// The rows of a day view as a tree (ADR 0019): each top-level task followed by its visible
// subtasks, one level deep. A pure projection of the store's tasks, no Svelte; TaskList renders
// it and the keys (Tab, Shift+Tab) read their targets from it.
import type { Task } from "../gen/dayplan/v1/planner_pb";

/** A visible row: the task, its depth (0 top-level, 1 subtask) and whether it is only context. */
export type Row = { task: Task; depth: 0 | 1; context: boolean };

/**
 * What a view shows: completed tasks (`showCompleted`, or their ID in `keep`, e.g. in their grace
 * period) and the `/` filter's query ("" shows everything).
 */
export type RowOpts = { showCompleted: boolean; keep: ReadonlySet<string>; query: string };

/**
 * The visible rows of a day in display order: each top-level task followed by its visible
 * subtasks (unless collapsed). With a query, a parent that doesn't match but has a matching
 * subtask is a context row (dimmed); a matching parent shows all its visible subtasks.
 */
export function rows(top: Task[], childrenOf: (id: string) => Task[], o: RowOpts): Row[] {
  throw new Error("not implemented");
}

/** done/total over all direct subtasks (hidden ones included); null when there are none. */
export function progress(children: Task[]): { done: number; total: number } | null {
  throw new Error("not implemented");
}

/**
 * The parent Tab would nest `id` under: the previous depth-0 row; null when there's none, it's
 * done, `id` is a subtask, or `id` has subtasks (the caller nudges the row).
 */
export function nestTarget(
  rows: Row[],
  id: string,
  hasChildren: (id: string) => boolean,
): string | null {
  throw new Error("not implemented");
}

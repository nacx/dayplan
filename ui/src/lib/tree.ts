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
import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";

/** A visible row: the task, its depth (0 top-level, 1 subtask) and whether it is only context. */
export type Row = { task: Task; depth: 0 | 1; context: boolean };

/**
 * What a view shows: completed tasks (`showCompleted`, or their ID in `keep`, e.g. in their grace
 * period) and the `/` filter's query ("" shows everything).
 */
export type RowOpts = {
  showCompleted: boolean;
  keep: ReadonlySet<string>;
  query: string;
  /** Another filter a row must also pass (the priority and status filters); absent = none. */
  also?: (t: Task) => boolean;
  /** Completed tasks show whatever `showCompleted` is (the Done status filter is selected). */
  showDone?: boolean;
};

/**
 * The visible rows of a day in display order: each shown top-level task of `top` (in order)
 * followed by its visible subtasks, unless it is collapsed. Completed tasks show as `o` says; a
 * parent in `keep` keeps the subtasks completed with it, so its block leaves together. With a
 * query, a top-level task whose title or notes match shows with all its visible subtasks; one that
 * doesn't match but has matching subtasks is a context row with only those under it (they show
 * even when it is collapsed: the filter finds them). `also` narrows what matches the same way.
 */
export function rows(top: Task[], childrenOf: (id: string) => Task[], o: RowOpts): Row[] {
  const shown = (t: Task) =>
    o.showCompleted || !!o.showDone || t.phase !== Phase.DONE || o.keep.has(t.id);
  const hit = (t: Task) => matches(t, o.query) && (o.also?.(t) ?? true);
  const out: Row[] = [];
  for (const t of top) {
    if (!shown(t)) continue;
    const kept = o.keep.has(t.id);
    const visible = (c: Task) => shown(c) || (kept && c.completedWithParent);
    if (hit(t)) {
      out.push({ task: t, depth: 0, context: false });
      if (t.collapsed) continue;
      for (const c of childrenOf(t.id)) {
        if (visible(c)) out.push({ task: c, depth: 1, context: false });
      }
      continue;
    }
    const hits = childrenOf(t.id).filter((c) => visible(c) && hit(c));
    if (hits.length === 0) continue;
    out.push({ task: t, depth: 0, context: true });
    for (const c of hits) out.push({ task: c, depth: 1, context: false });
  }
  return out;
}

/** Whether the task's title or notes contain the lower-cased `query` ("" matches every task). */
export function matches(t: Task, query: string): boolean {
  return !query || t.title.toLowerCase().includes(query) || t.notes.toLowerCase().includes(query);
}

/** done/total over all direct subtasks (hidden ones included); null when there are none. */
export function progress(children: Task[]): { done: number; total: number } | null {
  if (children.length === 0) return null;
  const done = children.filter((c) => c.phase === Phase.DONE).length;
  return { done, total: children.length };
}

/**
 * The parent Tab would nest `id` under: the previous depth-0 row; null when there's none, it's
 * done, `id` is a subtask, or `id` must stay top-level (`pinned`: see mayNest), so the caller
 * nudges the row.
 */
export function nestTarget(
  rows: Row[],
  id: string,
  pinned: (id: string) => boolean,
): string | null {
  const i = rows.findIndex((r) => r.task.id === id);
  if (i < 0 || rows[i].depth !== 0) return null;
  const prev = rows.slice(0, i).findLast((r) => r.depth === 0);
  return prev && mayNest(rows[i].task, prev.task, pinned(id)) ? prev.task.id : null;
}

/**
 * Whether `source` may sit under `parent` after a move (ADR 0019): it's already one of its
 * subtasks (a reorder among its siblings, allowed even under a done parent, as the core does), or
 * it becomes one: `parent` is another task, not done, and `source` isn't `pinned` to the top
 * level. A task is pinned when it has subtasks of its own (hidden ones included; core
 * checkParent) or repeats (core checkSeries). False when `parent` is unknown.
 */
export function mayNest(source: Task, parent: Task | undefined, pinned: boolean): boolean {
  if (!parent || parent.id === source.id) return false;
  if (source.parentId === parent.id) return true;
  return parent.phase !== Phase.DONE && !pinned;
}

/**
 * The parent Tab would nest a new-task line drawn below row `at` under: the depth-0 row at or
 * above it; null when there's none (`at` unset or not shown) or it's done. The line has no
 * subtasks of its own, so only the rows above it count.
 */
export function lineNestTarget(rows: Row[], at: string | undefined): string | null {
  const i = rows.findIndex((r) => r.task.id === at);
  return i < 0 ? null : parentAbove(rows, i + 1);
}

/**
 * The last row of `id`'s block: the row itself, or its last visible subtask when it's a
 * top-level task with subtasks shown; null when `id` isn't shown. A line opened below a parent
 * goes below its whole block.
 */
export function blockEnd(rows: Row[], id: string): string | null {
  let i = rows.findIndex((r) => r.task.id === id);
  if (i < 0) return null;
  if (rows[i].depth === 0) while (rows[i + 1]?.depth === 1) i++;
  return rows[i].task.id;
}

/** The last depth-0 row before row `end`, unless it is done. */
function parentAbove(rows: Row[], end: number): string | null {
  const prev = rows.slice(0, end).findLast((r) => r.depth === 0);
  if (!prev || prev.task.phase === Phase.DONE) return null;
  return prev.task.id;
}

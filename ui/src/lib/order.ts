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

// The landing rule of a move (ADR 0017): the UI reads a drop point in the view (the visible rows
// around it, the carried-over and completed groups, hidden rows) and turns it into an explicit
// target, the task's adjacent neighbours in the full order of the target day, which the core
// checks and places with the same rank the UI predicts. Pure, no Svelte.

import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";
import type { Date as PbDate } from "../gen/google/type/date_pb";
import { dayKey } from "./day";
import { rankBetween } from "./rank";

/** The visible rows around a drop point, by ID (the moved task excluded); undefined = list end. */
export interface Drop {
  above?: string;
  below?: string;
}

/** Where a move lands: the target day and the adjacent neighbours in that day's full order. */
export interface MoveTarget {
  day: PbDate;
  after?: Task;
  before?: Task;
  rank: string;
}

/** Every top-level task planned for a day, done or not, in the core's order (TaskStore.dayTasks). */
export type DayTasks = (day: PbDate) => readonly Task[];

/**
 * Applies the landing rule (spec "Where the task lands") to a drop in the view of `viewDay`.
 * `order` is the view's full top-level order, hidden rows included (TaskStore.dayOrder): it holds
 * only part of an earlier day (its unfinished tasks and those completed on the viewed day), so the
 * neighbours, the no-op check and the rank come from the target day's full order, `dayTasks`, as
 * the core checks them. Returns null for a no-op, and for a drop it can't place: an unknown task,
 * one with no day, an unknown row, or no row around it. A completed task of another day never
 * adopts the viewed day (ADR 0020): it only moves within its own day's group. Neighbours whose
 * ranks tie (nothing sorts between them until ranks are rebalanced, ADR 0006 and 0017) still give
 * the target, with an empty rank: TaskStore.move answers it with the quiet notice.
 */
export function planMove(
  order: readonly Task[],
  id: string,
  drop: Drop,
  viewDay: PbDate,
  dayTasks: DayTasks,
): MoveTarget | null {
  const task = order.find((t) => t.id === id);
  if (!task?.day) return null;
  const rest = order.filter((t) => t !== task);
  const above = rest.find((t) => t.id === drop.above);
  const below = rest.find((t) => t.id === drop.below);
  if ((drop.above !== undefined && !above) || (drop.below !== undefined && !below)) return null;
  const point = above ?? below;
  if (!point) return null;

  const own = dayKey(viewDay);
  const home = groupOf(task);
  // The target day, and where in it: right after a row (`between`) or at one end.
  let day: string;
  let at: At;
  // A completed task never changes day by a move (ADR 0020): it only reorders within its own.
  const adopts = home === own || !isDone(task);
  if (adopts && (groupOf(above) === own || groupOf(below) === own)) {
    // In the day's own section or at its boundary: a task of another day adopts the viewed day.
    day = own;
    at = "between";
  } else if (home === own) {
    // A task of the day dropped into another day's block: the nearest end of its own section.
    day = own;
    at = groupOf(point) < own ? "first" : "last";
  } else if (groupOf(above) === home || groupOf(below) === home) {
    // Among tasks of its own (other) day: it keeps that day.
    day = home;
    at = "between";
  } else {
    // Among tasks of yet other days: the nearest end of its own day's group.
    day = home;
    at = groupOf(point) < home ? "first" : "last";
  }
  return land(task, day === own ? viewDay : task.day, at, above, below, dayTasks);
}

/** Where in its target day a task lands: right after a row of that day, or at one end. */
type At = "between" | "first" | "last";

/**
 * The target for `task` landing on `target` at `at`, between the rows `above` and `below` of the
 * view. The neighbours come from the target day's full order, so hidden rows (filtered out,
 * completed, or not part of this view) stay together and the task sits right after the visible
 * row it was dropped below. Null when the task is already there.
 */
function land(
  task: Task,
  target: PbDate,
  at: At,
  above: Task | undefined,
  below: Task | undefined,
  dayTasks: DayTasks,
): MoveTarget | null {
  const day = dayKey(target);
  const full = dayTasks(target);
  const group = full.filter((t) => t.id !== task.id);
  const index = (t: Task) => group.findIndex((g) => g.id === t.id);
  let after: Task | undefined;
  if (at === "last") after = group.at(-1);
  else if (at === "between" && above && groupOf(above) === day) after = group[index(above)];
  else if (at === "between" && below) after = group[index(below) - 1];
  const before = after ? group[index(after) + 1] : group[0];

  if (day === groupOf(task)) {
    // Already there: its neighbours in its day's full order are the same.
    const i = full.findIndex((t) => t.id === task.id);
    if (i >= 0 && full[i - 1]?.id === after?.id && full[i + 1]?.id === before?.id) return null;
  }
  const tied = after !== undefined && before !== undefined && after.rank >= before.rank;
  return {
    day: target,
    after,
    before,
    rank: tied ? "" : rankBetween(after?.rank ?? "", before?.rank ?? ""),
  };
}

/**
 * The drop point one visible row up or down, with the group-boundary step; null at a list end.
 * Within a group the task passes the next row. When the next row belongs to another day's group,
 * the drop is the boundary on that side, naming only the row crossed into: planMove then adopts
 * the viewed day when that row is in its section, or keeps the task at the near end of its group.
 * (Naming the row on the other side too would let Alt+Up on a carried-over task right above the
 * day's section adopt the day, a move down.)
 */
export function keyboardDrop(
  visible: readonly Task[],
  id: string,
  dir: "up" | "down",
  viewDay: PbDate,
): Drop | null {
  const i = visible.findIndex((t) => t.id === id);
  if (i < 0) return null;
  if (dir === "down") {
    const next = visible[i + 1];
    if (!next) return null;
    if (groupOf(next) !== groupOf(visible[i])) return { below: next.id };
    return { above: next.id, below: visible[i + 2]?.id };
  }
  const prev = visible[i - 1];
  if (!prev) return null;
  if (groupOf(prev) !== groupOf(visible[i])) return { above: prev.id };
  return { above: visible[i - 2]?.id, below: prev.id };
}

/** Whether the task is completed (TaskStore's isDone; order.ts stays free of the store). */
function isDone(t: Task): boolean {
  return t.phase === Phase.DONE;
}

/** The group a row belongs to: its own day (carried-over and completed rows group by day). */
function groupOf(t: Task | undefined): string {
  return dayKey(t?.day);
}

/**
 * The landing rule for a row drop in a grid cell (ADR 0017 and 0020). `cellOrder` is the cell's
 * dayOrder (hidden rows included). When the source's own day is the cell's day, it is exactly
 * planMove(cellOrder, id, drop, cellDay, dayTasks). Otherwise an open task always lands on `cellDay`:
 * between the two rows around the drop point when they are in the cell day's own section; at the
 * nearest end of that section when the point is in another group of the cell (today's carried
 * block, a past cell's block of tasks completed on it): first when the group sorts before it,
 * last when after. An empty own section gives no neighbours. Neighbours and rank come from
 * dayTasks(cellDay). Returns null when the result is the task's current place, and for a completed
 * task of another day: it never changes day.
 */
export function planCellDrop(
  source: Task,
  drop: Drop,
  cellDay: PbDate,
  cellOrder: readonly Task[],
  dayTasks: DayTasks,
): MoveTarget | null {
  if (!source.day) return null;
  const own = dayKey(cellDay);
  if (groupOf(source) === own) return planMove(cellOrder, source.id, drop, cellDay, dayTasks);
  if (isDone(source)) return null; // a completed task never changes day
  const rest = cellOrder.filter((t) => t.id !== source.id);
  const above = rest.find((t) => t.id === drop.above);
  const below = rest.find((t) => t.id === drop.below);
  if ((drop.above !== undefined && !above) || (drop.below !== undefined && !below)) return null;
  const point = above ?? below;
  if (!point) return null;
  let at: At = "between";
  if (groupOf(above) !== own && groupOf(below) !== own) {
    at = groupOf(point) < own ? "first" : "last";
  }
  return land(source, cellDay, at, above, below, dayTasks);
}

/**
 * The end-of-day landing for a drop on a cell's empty area, its "+N more", or below a capped
 * cell's last shown row: after the last task of dayTasks(day), task `id` left out. Returns null
 * when the task is already last on that day (a no-op); an empty day gives no neighbours.
 */
export function planAppend(id: string, day: PbDate, dayTasks: DayTasks): MoveTarget | null {
  const full = dayTasks(day);
  if (full.at(-1)?.id === id) return null;
  const after = full.filter((t) => t.id !== id).at(-1);
  return { day, after, rank: rankBetween(after?.rank ?? "", "") };
}

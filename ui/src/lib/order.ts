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

// The landing rule of a move (ADR 0016): the UI reads a drop point in the view (the visible rows
// around it, the carried-over and completed groups, hidden rows) and turns it into an explicit
// target, the task's adjacent neighbours in the full order of the target day, which the core
// checks and places with the same rank the UI predicts. Pure, no Svelte.

import type { Task } from "../gen/dayplan/v1/planner_pb";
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

/**
 * Applies the landing rule (spec "Where the task lands") over `order`, the full top-level order of
 * the viewed day including hidden rows (TaskStore.dayOrder). Returns null for a no-op, and for a
 * drop it can't place: an unknown task or row, or no row around it. Neighbours whose ranks tie
 * (nothing sorts between them until ranks are rebalanced, ADR 0006 and 0016) still give the
 * target, with an empty rank: TaskStore.move answers it with the quiet notice.
 */
export function planMove(
  order: readonly Task[],
  id: string,
  drop: Drop,
  viewDay: PbDate,
): MoveTarget | null {
  const task = order.find((t) => t.id === id);
  if (!task) return null;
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
  let at: "between" | "first" | "last";
  if (groupOf(above) === own || groupOf(below) === own) {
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

  // Neighbours within the target day only, so hidden rows stay together and the task sits right
  // after the visible row it was dropped below.
  const group = rest.filter((t) => groupOf(t) === day);
  let after: Task | undefined;
  if (at === "last") after = group.at(-1);
  else if (at === "between" && above && groupOf(above) === day) after = above;
  else if (at === "between" && below) after = group[group.indexOf(below) - 1];
  const before = after ? group[group.indexOf(after) + 1] : group[0];

  if (day === home) {
    // Already there: its neighbours within its day are the same.
    const i = order.indexOf(task);
    const sameDay = (t?: Task) => (t && groupOf(t) === home ? t : undefined);
    if (sameDay(order[i - 1]) === after && sameDay(order[i + 1]) === before) return null;
  }
  const tied = after !== undefined && before !== undefined && after.rank >= before.rank;
  return {
    day: day === own ? viewDay : task.day!,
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

/** The group a row belongs to: its own day (carried-over and completed rows group by day). */
function groupOf(t: Task | undefined): string {
  return dayKey(t?.day);
}

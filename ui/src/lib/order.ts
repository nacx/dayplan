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
 * the viewed day including hidden rows (TaskStore.dayOrder). Returns null for a no-op.
 */
export function planMove(
  order: readonly Task[],
  id: string,
  drop: Drop,
  viewDay: PbDate,
): MoveTarget | null {
  throw new Error("not implemented");
}

/** The drop point one visible row up or down, with the group-boundary step; null at a list end. */
export function keyboardDrop(
  visible: readonly Task[],
  id: string,
  dir: "up" | "down",
  viewDay: PbDate,
): Drop | null {
  throw new Error("not implemented");
}

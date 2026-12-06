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

// Priority cycle and names, shared by the task row and the key table.
import { Priority, type Task } from "../gen/dayplan/v1/planner_pb";
import { isDone } from "./phase";

export type Direction = 1 | -1;

/** Open tasks per priority level; `none` counts the tasks without a priority. */
export type PriorityCounts = { high: number; medium: number; low: number; none: number };

/**
 * Counts the open tasks (not done; in progress counts as open) of each priority in `tasks`.
 * The caller passes each task once (dedupe echoes before calling).
 * Tasks without a priority count as `none`; done tasks are skipped.
 */
export function priorityCounts(tasks: Iterable<Task>): PriorityCounts {
  const counts = { high: 0, medium: 0, low: 0, none: 0 };
  for (const t of tasks) {
    if (isDone(t)) continue;
    if (t.priority === Priority.HIGH) counts.high++;
    else if (t.priority === Priority.MEDIUM) counts.medium++;
    else if (t.priority === Priority.LOW) counts.low++;
    else counts.none++;
  }
  return counts;
}

/** The digit keys that select a level (spec AC-2): 3 high, 2 medium, 1 low, 0 none. */
export const PRIORITY_KEYS: Readonly<Record<string, Priority>> = {
  "3": Priority.HIGH,
  "2": Priority.MEDIUM,
  "1": Priority.LOW,
  "0": Priority.UNSPECIFIED,
};

/** The next priority in the cycle none → low → medium → high → none (dir 1), or backwards. */
export function nextPriority(p: Priority, dir: Direction): Priority {
  return ((p + dir + 4) % 4) as Priority;
}

/** "none" | "low" | "medium" | "high", for accessible names and tooltips. */
export function priorityLabel(p: Priority): string {
  return LABELS[p] ?? LABELS[Priority.UNSPECIFIED];
}

const LABELS: Record<Priority, string> = {
  [Priority.UNSPECIFIED]: "none",
  [Priority.LOW]: "low",
  [Priority.MEDIUM]: "medium",
  [Priority.HIGH]: "high",
};

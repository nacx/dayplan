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
import { Priority } from "../gen/dayplan/v1/planner_pb";

export type Direction = 1 | -1;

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

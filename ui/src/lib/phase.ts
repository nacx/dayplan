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

// Phase predicates over a task, shared by the store and the pure helpers. Pure, no Svelte.
import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";

/** Whether the task is in progress. */
export function isDoing(t: Task): boolean {
  return t.phase === Phase.DOING;
}

/** Whether the task is completed. */
export function isDone(t: Task): boolean {
  return t.phase === Phase.DONE;
}

/** The header's counts: open tasks not in progress, tasks in progress, and completed tasks. */
export type StatusCounts = { open: number; doing: number; done: number };

/**
 * Counts `tasks` by status for the header: in progress apart from the other open ones (to do and
 * the waiting statuses), and done. The caller passes each task once (dedupe echoes before
 * calling), completed ones included whatever show completed is.
 */
export function statusCounts(tasks: Iterable<Task>): StatusCounts {
  const counts = { open: 0, doing: 0, done: 0 };
  for (const t of tasks) {
    if (isDone(t)) counts.done++;
    else if (isDoing(t)) counts.doing++;
    else counts.open++;
  }
  return counts;
}

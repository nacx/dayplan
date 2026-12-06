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

// Phase predicates over a task and the pure mirrors of domain.Task's phase transitions, shared
// by the store and the pure helpers. The store's #expected and subtasks.ts predict a transition
// only through these mirrors, so each rule lives in one place per language. Pure, no Svelte.
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";

/** Whether the task is in progress. */
export function isDoing(t: Task): boolean {
  return t.phase === Phase.DOING;
}

/** Whether the task is completed. */
export function isDone(t: Task): boolean {
  return t.phase === Phase.DONE;
}

/** Whether `p` is Blocked: open, and counts as blocked (Task.blocked) without blocking others. */
export const isBlockedStatus = (p: Phase): boolean => p === Phase.BLOCKED;

/**
 * domain.Task.Complete: done at `at`, completedWithParent cleared (a parent's completion sets it
 * afterwards). It records the phase it leaves in reopenPhase (unless it is done already, which
 * keeps the recorded one) and keeps the status note.
 */
export function completed(t: Task, at: Timestamp): Task {
  const reopenPhase = isDone(t) ? t.reopenPhase : t.phase;
  return { ...t, phase: Phase.DONE, reopenPhase, completedAt: at, completedWithParent: false };
}

/**
 * domain.Task.Reopen: back to the phase recorded at completion (To do when none was, or when
 * it reads UNSPECIFIED), no completion time, completedWithParent cleared, the status note kept.
 * reopenPhase reads UNSPECIFIED again, as the core sends it for an open task.
 */
export function reopened(t: Task): Task {
  return {
    ...t,
    phase: t.reopenPhase || Phase.TODO,
    reopenPhase: Phase.UNSPECIFIED,
    completedAt: undefined,
    completedWithParent: false,
  };
}

/**
 * domain.Task.WithPhase (an explicit status): DONE is completed(t, at); any other phase reopens it
 * (no completion time, completedWithParent cleared), clears the status note and resets
 * reopenPhase. The caller handles p === t.phase (a no-op, which keeps the note).
 */
export function withPhase(t: Task, p: Phase, at: Timestamp): Task {
  if (p === Phase.DONE) return completed(t, at);
  return {
    ...t,
    phase: p,
    statusNote: "",
    reopenPhase: Phase.UNSPECIFIED,
    completedAt: undefined,
    completedWithParent: false,
  };
}

/** domain.Task.WithStatusNote: the status note set to `note` (already trimmed); nothing else. */
export function withStatusNote(t: Task, note: string): Task {
  return { ...t, statusNote: note };
}

/** The header's counts: open tasks not in progress, tasks in progress, and completed tasks. */
export type StatusCounts = { open: number; doing: number; done: number };

/**
 * Counts `tasks` by status for the header: in progress apart from the other open ones (to do, the
 * waiting statuses and Blocked), and done. The caller passes each task once (dedupe echoes before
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

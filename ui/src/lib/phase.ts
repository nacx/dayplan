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

/**
 * domain.Task.Complete: done at `at`, completedWithParent cleared (a parent's completion sets it
 * afterwards).
 */
export function completed(t: Task, at: Timestamp): Task {
  return { ...t, phase: Phase.DONE, completedAt: at, completedWithParent: false };
}

/** domain.Task.Reopen: to do, no completion time, completedWithParent cleared. */
export function reopened(t: Task): Task {
  return { ...t, phase: Phase.TODO, completedAt: undefined, completedWithParent: false };
}

/**
 * domain.Task.WithPhase: DONE is completed(t, at); any other phase reopens it (no completion
 * time, completedWithParent cleared). The caller handles p === t.phase (a no-op).
 */
export function withPhase(t: Task, p: Phase, at: Timestamp): Task {
  if (p === Phase.DONE) return completed(t, at);
  return { ...t, phase: p, completedAt: undefined, completedWithParent: false };
}

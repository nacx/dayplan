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

// Prediction-only mirror of the subtask cascades in internal/core/tree.go (Service.tree, ADR
// 0019): which subtasks or parent a change of one task changes with it, so the view shows the
// whole step at once. The core is the authority: its `upserted` answer replaces the prediction.
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";
import { dayKey } from "./day";

/**
 * The tasks a change of one task changes with it, in their predicted new state, as the core's
 * Service.tree widens a step. `before`/`after` are the task before and after its direct change
 * (undefined: absent or removed); `now` stamps the cascaded completions and reopens.
 *  - a top-level task whose day changed: each subtask takes the same day (rank kept);
 *  - a top-level task that became done: open subtasks are completed with completedWithParent,
 *    done ones get completedWithParent cleared;
 *  - a top-level task that stopped being done: subtasks with completedWithParent reopen;
 *  - a top-level task that was removed: every subtask, which the caller removes too;
 *  - a subtask that stopped being done whose parent is done: the parent reopens.
 * The core's guard against a parent reopened by its own subtask reopening its other subtasks
 * needs no mirror: one direct change is either the parent's or a subtask's.
 */
export function cascade(
  before: Task | undefined,
  after: Task | undefined,
  childrenOf: (id: string) => Task[],
  get: (id: string) => Task | undefined,
  now: Timestamp,
): Task[] {
  if (!before) return []; // new: no subtasks yet
  const out: Task[] = [];
  if (!before.parentId) {
    const completed = !!after && !done(before) && done(after);
    const reopened = !!after && done(before) && !done(after);
    for (const c of childrenOf(before.id)) {
      if (!after) {
        out.push(c);
        continue;
      }
      let t = c;
      if (!after.parentId && dayKey(after.day) !== dayKey(t.day)) t = { ...t, day: after.day };
      if (completed && !done(t)) {
        t = { ...t, phase: Phase.DONE, completedAt: now, completedWithParent: true };
      } else if (completed && t.completedWithParent) {
        t = { ...t, completedWithParent: false }; // done before the parent: its reopen keeps it
      } else if (reopened && done(t) && t.completedWithParent) {
        t = reopen(t);
      }
      if (t !== c) out.push(t);
    }
  }
  if (after?.parentId && done(before) && !done(after)) {
    const p = get(after.parentId);
    if (p && done(p)) out.push(reopen(p));
  }
  return out;
}

/** domain.Task.Reopen: not started, no completion time, completedWithParent cleared. */
function reopen(t: Task): Task {
  return { ...t, phase: Phase.TODO, completedAt: undefined, completedWithParent: false };
}

function done(t: Task): boolean {
  return t.phase === Phase.DONE;
}

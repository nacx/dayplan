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

// The row intents shared by the list and the calendar cells, so every row action works the same
// in every view (ADR 0008): status, priority, delete, title and notes.

import type { Task } from "../gen/dayplan/v1/planner_pb";
import type { Grace } from "./grace.svelte";
import type { TaskStore } from "./stores/tasks.svelte";

/** What a row can do to its task. */
export interface RowActions {
  /** `x`: completes or reopens. */
  toggleDone(t: Task): void;
  /** `s`: starts or stops. */
  toggleDoing(t: Task): void;
  /** Space or a click on the check: open → in progress → done → open. */
  cycle(t: Task): void;
  /** `p` / Shift+P or a click on the dot: the next or previous priority. */
  cyclePriority(t: Task, dir: 1 | -1): void;
  /** Cmd+Backspace or the delete button. */
  remove(t: Task): void;
  /** An edit of the title ended with `title` (a blank title deletes a new task). */
  commit(t: Task, title: string): void;
  /** The notes changed to `text` in the editing session `session`. */
  saveNotes(t: Task, text: string, session: string): void;
}

/** onhide runs when a completed row's grace ends, so the view can move its selection. */
export function rowActions(_: TaskStore, __: Grace, ___: (id: string) => void): RowActions {
  throw new Error("not implemented");
}

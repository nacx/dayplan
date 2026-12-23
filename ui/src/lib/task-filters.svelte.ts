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

// The priority and status filter STATE (spec unified-filters): the selected values (multi-select),
// the filter grace of rows that stop matching, the tasks added while filtered and the match-diff
// baseline. App owns one, so it persists across views and navigation, like Filter. It replaces
// PriorityFilter. The rule itself is filter-rules.ts.

import type { Priority, Task } from "../gen/dayplan/v1/planner_pb";
import type { Blocked, FilterSel } from "./filter-rules";
import type { Grace } from "./grace.svelte";
import type { StatusKey } from "./status";

/** What a view does when a filtered-out row's grace ends: hide it, moving the selection off. */
export type OnHide = (id: string) => void;

export class TaskFilters implements FilterSel {
  readonly #grace: Grace;

  /** `grace` is the filter grace (rows that stop matching), never the completion grace. */
  constructor(grace: Grace) {
    this.#grace = grace;
  }

  /** The filter grace: rows that stopped matching, still shown. */
  get grace(): Grace {
    return this.#grace;
  }

  get priorities(): ReadonlySet<Priority> {
    throw new Error("not implemented");
  }

  get statuses(): ReadonlySet<StatusKey> {
    throw new Error("not implemented");
  }

  /** Some value is selected. */
  get active(): boolean {
    throw new Error("not implemented");
  }

  /** Done is selected: done rows show whatever show completed is. */
  get showsDone(): boolean {
    throw new Error("not implemented");
  }

  /** A stable key of the selection, part of every view's track scope. */
  get selectionKey(): string {
    throw new Error("not implemented");
  }

  /** Toggles `p` in or out (multi-select); clears the added set. */
  togglePriority(_p: Priority): void {
    throw new Error("not implemented");
  }

  /** Toggles `s` in or out (multi-select); clears the added set. */
  toggleStatus(_s: StatusKey): void {
    throw new Error("not implemented");
  }

  /** Clears both dimensions (Esc, Clear, a reveal); a no-op when nothing is selected. */
  clear(): void {
    throw new Error("not implemented");
  }

  /** Whether `t` passes the selection (no keep). */
  matches(_t: Task, _blocked: Blocked): boolean {
    throw new Error("not implemented");
  }

  /**
   * The views' `also`: `t` matches, or is in the filter grace, or was added while filtered, or is
   * pending (in the baseline of the current scope, not yet diffed). Never un-hides a done row.
   */
  shows(_t: Task, _blocked: Blocked): boolean {
    throw new Error("not implemented");
  }

  /** Task `id` was added while filtered: it stays shown until forgetAdded. */
  noteAdded(_id: string): void {
    throw new Error("not implemented");
  }

  /** Forgets the tasks added while filtered (navigation, a mode change, a selection change). */
  forgetAdded(): void {
    throw new Error("not implemented");
  }

  /**
   * The match diff, from the mounted view's $effect.pre: a new `scope` only seeds the baseline
   * (and clears the grace); on the same scope, each id in baseline ∩ present − matched starts the
   * grace with `onhide`, each id back in `matched` cancels its grace; then baseline = matched.
   */
  track(
    _scope: string,
    _present: ReadonlySet<string>,
    _matched: ReadonlySet<string>,
    _onhide: OnHide,
  ): void {
    throw new Error("not implemented");
  }
}

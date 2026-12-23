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

import { untrack } from "svelte";
import { SvelteSet } from "svelte/reactivity";
import type { Priority, Task } from "../gen/dayplan/v1/planner_pb";
import { filterMatches, type Blocked, type FilterSel } from "./filter-rules";
import type { Grace } from "./grace.svelte";
import type { StatusKey } from "./status";

/** What a view does when a filtered-out row's grace ends: hide it, moving the selection off. */
export type OnHide = (id: string) => void;

export class TaskFilters implements FilterSel {
  readonly #grace: Grace;
  readonly #priorities = new SvelteSet<Priority>();
  readonly #statuses = new SvelteSet<StatusKey>();
  readonly #added = new SvelteSet<string>();
  /** The ids that matched at the last diff of the current scope (track). */
  #baseline = $state.raw<ReadonlySet<string>>(new Set());
  /** The scope of #baseline: the mounted view's mode, day or period, and the selection. */
  #scope = "";

  /** `grace` is the filter grace (rows that stop matching), never the completion grace. */
  constructor(grace: Grace) {
    this.#grace = grace;
  }

  /** The filter grace: rows that stopped matching, still shown. */
  get grace(): Grace {
    return this.#grace;
  }

  get priorities(): ReadonlySet<Priority> {
    return this.#priorities;
  }

  get statuses(): ReadonlySet<StatusKey> {
    return this.#statuses;
  }

  /** Some value is selected. */
  get active(): boolean {
    return this.#priorities.size > 0 || this.#statuses.size > 0;
  }

  /** Done is selected: done rows show whatever show completed is. */
  get showsDone(): boolean {
    return this.#statuses.has("done");
  }

  /** A stable key of the selection, part of every view's track scope. */
  get selectionKey(): string {
    const p = [...this.#priorities].sort((a, b) => a - b).join(",");
    const s = [...this.#statuses].sort().join(",");
    return `${p}|${s}`;
  }

  /** Toggles `p` in or out (multi-select); clears the added set and the filter grace. */
  togglePriority(p: Priority): void {
    if (!this.#priorities.delete(p)) this.#priorities.add(p);
    this.#changed();
  }

  /** Toggles `s` in or out (multi-select); clears the added set and the filter grace. */
  toggleStatus(s: StatusKey): void {
    if (!this.#statuses.delete(s)) this.#statuses.add(s);
    this.#changed();
  }

  /** Clears both dimensions (Esc, Clear, a reveal); a no-op when nothing is selected. */
  clear(): void {
    if (!this.active) return;
    this.#priorities.clear();
    this.#statuses.clear();
    this.#changed();
  }

  /** Whether `t` passes the selection (no keep). */
  matches(t: Task, blocked: Blocked): boolean {
    return filterMatches(t, this, blocked);
  }

  /**
   * The views' `also`: `t` matches, or is in the filter grace, or was added while filtered, or is
   * pending (in the baseline of the current scope, not yet diffed). Never un-hides a done row.
   */
  shows(t: Task, blocked: Blocked): boolean {
    return (
      this.matches(t, blocked) ||
      this.#grace.leaving.has(t.id) ||
      this.#added.has(t.id) ||
      this.#baseline.has(t.id)
    );
  }

  /** Whether task `id` was added while filtered (it stays shown until forgetAdded). */
  wasAdded(id: string): boolean {
    return this.#added.has(id);
  }

  /** Task `id` was added while filtered: it stays shown until forgetAdded. */
  noteAdded(id: string): void {
    if (this.active) this.#added.add(id);
  }

  /** Forgets the tasks added while filtered (navigation, a mode change, a selection change). */
  forgetAdded(): void {
    if (this.#added.size > 0) this.#added.clear();
  }

  /**
   * The match diff, from the mounted view's $effect.pre: a new `scope` only seeds the baseline
   * (and clears the grace); on the same scope, each id in baseline ∩ present − matched starts the
   * grace with `onhide`, each id back in `matched` cancels its grace; then baseline = matched.
   */
  track(
    scope: string,
    present: ReadonlySet<string>,
    matched: ReadonlySet<string>,
    onhide: OnHide,
  ): void {
    // The effect depends on its arguments only: the baseline and the grace it writes are read
    // untracked, so it converges in one run.
    untrack(() => {
      if (scope !== this.#scope) {
        this.#scope = scope;
        this.#grace.clear();
      } else if (this.active) {
        for (const id of this.#baseline) {
          if (present.has(id) && !matched.has(id)) this.#grace.start(id, onhide);
        }
        for (const id of matched) if (this.#grace.leaving.has(id)) this.#grace.cancel(id);
      }
      // With no filter on nothing leaves, and turning one on is a new scope that seeds afresh:
      // the baseline isn't kept (so rows don't re-derive on every change).
      if (this.active) this.#baseline = matched;
    });
  }

  /**
   * A selection change: rows kept by the old selection, tasks added under it and its baseline are
   * forgotten (the next track seeds the new scope's baseline).
   */
  #changed(): void {
    this.#grace.clear();
    this.forgetAdded();
    this.#baseline = new Set();
  }
}

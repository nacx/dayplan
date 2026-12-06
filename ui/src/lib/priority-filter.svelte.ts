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

// The priority filter (spec priority-filter): the header's counter selects one level, and every
// view shows only the rows of that level. App owns one, next to Filter and Grace.

import type { Priority, Task } from "../gen/dayplan/v1/planner_pb";

/**
 * The priority filter (spec priority-filter): at most one level at a time. App owns one, so it
 * persists across views and navigation, like Filter. It applies after the counts.
 */
export class PriorityFilter {
  #level = $state<Priority | null>(null);
  readonly #onchange?: () => void;

  /** `onchange` runs after every level change (App passes `() => prioGrace.clear()`). */
  constructor(onchange?: () => void) {
    this.#onchange = onchange;
  }

  /** The active level; Priority.UNSPECIFIED filters tasks without a priority; null is off. */
  get level(): Priority | null {
    return this.#level;
  }

  /** Makes `p` the active level, or clears it when it already is; then onchange. */
  toggle(p: Priority): void {
    this.#level = this.#level === p ? null : p;
    this.#onchange?.();
  }

  /** Turns the filter off (onchange only if it was on). */
  clear(): void {
    if (this.#level === null) return;
    this.#level = null;
    this.#onchange?.();
  }

  /** Whether a level is active and `t`'s priority differs from it (hidePrio's predicate). */
  leaves(t: Task): boolean {
    return this.#level !== null && t.priority !== this.#level;
  }

  /**
   * Whether `t` is shown: no level, its priority equals the level, or it is in `keep` (its
   * re-prioritise grace). An arrow, so it can be passed around.
   */
  matches = (t: Task, keep: ReadonlySet<string>): boolean =>
    this.#level === null || t.priority === this.#level || keep.has(t.id);
}

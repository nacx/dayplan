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

// The `/` filter of the command bar. App owns one Filter, so the filter text persists across
// view switches and applies to every view (spec AC-27).

import type { Task } from "../gen/dayplan/v1/planner_pb";
import { matches } from "./tree";

export class Filter {
  /** The bar's text: a new task, or the filter while filtering. */
  draft = $state("");
  /**
   * Whether the bar filters. `/` turns it on as a command (the `/` is not kept in the text);
   * Backspace on an empty filter or Esc turns it off.
   */
  filtering = $state(false);

  readonly #query = $derived(this.filtering ? this.draft.trim().toLowerCase() : "");

  /** The filter, trimmed and lower-cased; empty when not filtering. */
  get query(): string {
    return this.#query;
  }

  /**
   * Whether task `t`'s title or notes contain the query; true when there is none. An arrow, so it
   * can be passed as is (`rows.filter(filter.matches)`). The rule is tree.ts's `matches`, the
   * one the list's rows use, so the list and the calendar agree on what matches.
   */
  matches = (t: Task): boolean => matches(t, this.#query);

  /** Starts filtering (`/`), with an empty filter. */
  open(): void {
    this.draft = "";
    this.filtering = true;
  }

  /** Stops filtering and clears the text. */
  clear(): void {
    this.draft = "";
    this.filtering = false;
  }
}

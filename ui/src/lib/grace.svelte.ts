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

// The grace period of a completion (spec today-list): a task completed while completed tasks are
// hidden stays, dimmed, for `--grace`, so a mis-click is easy to take back. App owns one Grace,
// so a grace period survives a view switch; its `leaving` set is forDay's `keep`.

import { SvelteSet } from "svelte/reactivity";

export class Grace {
  readonly #leaving = new SvelteSet<string>();

  /** Tasks completed in their grace period, still shown while completed tasks are hidden. */
  get leaving(): ReadonlySet<string> {
    return this.#leaving;
  }

  /** Starts task `id`'s grace period; `onhide` runs when it ends and the task hides. */
  start(_: string, __?: (id: string) => void): void {
    throw new Error("not implemented");
  }

  /** Ends task `id`'s grace period early (it was reopened): it doesn't hide. */
  cancel(_: string): void {
    throw new Error("not implemented");
  }

  /** Clears every timer. */
  dispose(): void {
    throw new Error("not implemented");
  }
}

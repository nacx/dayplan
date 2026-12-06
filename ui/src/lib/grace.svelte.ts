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
import { cssMs } from "./motion";

/** The grace period if the `--grace` token can't be read (it is the token's value). */
const GRACE_FALLBACK_MS = 600;

export class Grace {
  readonly #leaving = new SvelteSet<string>();
  /** The timers that end each grace period. */
  readonly #timers = new Map<string, ReturnType<typeof setTimeout>>();

  /** Tasks completed in their grace period, still shown while completed tasks are hidden. */
  get leaving(): ReadonlySet<string> {
    return this.#leaving;
  }

  /**
   * Starts task `id`'s grace period (again, if it is in one); `onhide` runs when it ends, while
   * the task is still in `leaving`, so the view can move its selection off the task.
   */
  start(id: string, onhide?: (id: string) => void): void {
    this.cancel(id);
    this.#leaving.add(id);
    this.#timers.set(
      id,
      setTimeout(
        () => {
          onhide?.(id);
          this.#timers.delete(id);
          this.#leaving.delete(id);
        },
        cssMs("--grace", GRACE_FALLBACK_MS),
      ),
    );
  }

  /** Ends task `id`'s grace period early (it was reopened): it doesn't hide. */
  cancel(id: string): void {
    clearTimeout(this.#timers.get(id));
    this.#timers.delete(id);
    this.#leaving.delete(id);
  }

  /** Cancels every grace period: timers cleared, `leaving` emptied, no onhide. */
  clear(): void {
    this.dispose();
    this.#leaving.clear();
  }

  /** Clears every timer. */
  dispose(): void {
    this.#timers.forEach((timer) => clearTimeout(timer));
    this.#timers.clear();
  }
}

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

// A reactive clock that moves at period boundaries (a day, a minute): a timer fires at the next
// boundary, and a periodic check catches what a timer can miss (the Mac asleep, the clock or
// time zone changed). Today and Minute are its instances.

/** How often the period is checked besides the boundary timer. */
const CHECK_MS = 30_000;

export class Ticker {
  #date = $state(new Date());
  #next: ReturnType<typeof setTimeout> | undefined;
  #check: ReturnType<typeof setInterval> | undefined;
  readonly #samePeriod: (a: Date, b: Date) => boolean;
  readonly #msUntilNext: (now: Date) => number;

  /**
   * samePeriod tells whether two times are in the same period; msUntilNext is the time from now
   * to the next boundary.
   */
  constructor(samePeriod: (a: Date, b: Date) => boolean, msUntilNext: (now: Date) => number) {
    this.#samePeriod = samePeriod;
    this.#msUntilNext = msUntilNext;
  }

  /** A time in the current period: when it was last checked or ticked. */
  get date(): Date {
    return this.#date;
  }

  start(): void {
    this.stop();
    this.#tick();
    this.#check = setInterval(() => this.#tick(), CHECK_MS);
  }

  stop(): void {
    clearTimeout(this.#next);
    clearInterval(this.#check);
  }

  /** Moves to the new period if it changed, and sets the timer to the next boundary. */
  #tick(): void {
    const now = new Date();
    if (!this.#samePeriod(now, this.#date)) this.#date = now;
    clearTimeout(this.#next);
    this.#next = setTimeout(() => this.#tick(), this.#msUntilNext(now));
  }
}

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

// The current day, as reactive state: it rolls over at local midnight while the app is open
// (spec "Day rollover"). A timer fires at the next midnight; a periodic check catches what a
// timer can miss (the Mac asleep at midnight, the clock or time zone changed).
import { isSameDay, msUntilNextDay } from "./day";

/** How often the day is checked besides the midnight timer: a rollover shows within a minute. */
const CHECK_MS = 30_000;

export class Today {
  #date = $state(new Date());
  #midnight: ReturnType<typeof setTimeout> | undefined;
  #check: ReturnType<typeof setInterval> | undefined;

  /** A time on the current day: when it was last checked or rolled over. */
  get date(): Date {
    return this.#date;
  }

  start(): void {
    this.stop();
    this.#roll();
    this.#check = setInterval(() => this.#roll(), CHECK_MS);
  }

  stop(): void {
    clearTimeout(this.#midnight);
    clearInterval(this.#check);
  }

  /** Moves to the new day if it changed, and sets the timer to the next midnight. */
  #roll(): void {
    const now = new Date();
    if (!isSameDay(now, this.#date)) this.#date = now;
    clearTimeout(this.#midnight);
    this.#midnight = setTimeout(() => this.#roll(), msUntilNextDay(now));
  }
}

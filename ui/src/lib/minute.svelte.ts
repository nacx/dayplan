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

// The current minute, as reactive state, for what reads the time of day (a reminder chip's
// accent, the picker's quick choices) without making the per-day Today tick more often.
import { Ticker } from "./ticker.svelte";

const MINUTE_MS = 60_000;

/** The minute since the epoch that d is in. */
const minuteOf = (d: Date): number => Math.floor(d.getTime() / MINUTE_MS);

export class Minute extends Ticker {
  constructor() {
    super(
      (a, b) => minuteOf(a) === minuteOf(b),
      (now) => MINUTE_MS - (now.getTime() % MINUTE_MS),
    );
  }
}

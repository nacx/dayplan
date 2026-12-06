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
// (spec "Day rollover"), or within 30 seconds of a missed midnight (see Ticker).
import { isSameDay, msUntilNextDay } from "./day";
import { Ticker } from "./ticker.svelte";

export class Today extends Ticker {
  constructor() {
    super(isSameDay, msUntilNextDay);
  }
}

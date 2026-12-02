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

import { afterEach, describe, expect, it, vi } from "vitest";
import { Today } from "./today.svelte";

describe("Today", () => {
  afterEach(() => vi.useRealTimers());

  it("rolls over at the next local midnight", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 23, 59, 50) });
    const today = new Today();
    today.start();
    vi.advanceTimersByTime(9_999);
    expect(today.date.getDate()).toBe(1);
    vi.advanceTimersByTime(1);
    expect(today.date.getDate()).toBe(2);
    // And again a day later.
    vi.advanceTimersByTime(24 * 3_600_000);
    expect(today.date.getDate()).toBe(3);
    today.stop();
  });

  it("catches a change of day the timer missed within a minute", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 9, 0) });
    const today = new Today();
    today.start();
    // The clock jumps (e.g. the Mac woke up after midnight); no timer is due yet.
    vi.setSystemTime(new Date(2026, 11, 2, 0, 0, 5));
    expect(today.date.getDate()).toBe(1);
    vi.advanceTimersByTime(30_000);
    expect(today.date.getDate()).toBe(2);
    today.stop();
  });

  it("stops checking once stopped", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 23, 59) });
    const today = new Today();
    today.start();
    today.stop();
    vi.advanceTimersByTime(120_000);
    expect(today.date.getDate()).toBe(1);
  });
});

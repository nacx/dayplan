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
import { Minute } from "./minute.svelte";

describe("Minute", () => {
  afterEach(() => vi.useRealTimers());

  it("ticks at each next minute", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 9, 0, 50) });
    const minute = new Minute();
    minute.start();
    vi.advanceTimersByTime(9_999);
    expect(minute.date.getMinutes()).toBe(0);
    vi.advanceTimersByTime(1);
    expect(minute.date.getMinutes()).toBe(1);
    vi.advanceTimersByTime(60_000);
    expect(minute.date.getMinutes()).toBe(2);
    minute.stop();
  });

  it("catches a clock change the timer missed within 30 seconds", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 9, 0) });
    const minute = new Minute();
    minute.start();
    // The clock jumps (e.g. the Mac woke up); no timer is due yet.
    vi.setSystemTime(new Date(2026, 11, 1, 11, 30, 5));
    expect(minute.date.getHours()).toBe(9);
    vi.advanceTimersByTime(30_000);
    expect(minute.date.getHours()).toBe(11);
    expect(minute.date.getMinutes()).toBe(30);
    minute.stop();
  });

  it("stops ticking once stopped", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 9, 0) });
    const minute = new Minute();
    minute.start();
    minute.stop();
    vi.advanceTimersByTime(120_000);
    expect(minute.date.getMinutes()).toBe(0);
  });
});

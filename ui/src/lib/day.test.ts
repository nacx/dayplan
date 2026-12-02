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

import { describe, expect, it } from "vitest";
import {
  addDays,
  dayKey,
  isSameDay,
  msUntilNextDay,
  otherDayLabel,
  shortDay,
  toPbDate,
} from "./day";

describe("day helpers", () => {
  it("formats and adds days across month boundaries", () => {
    const d = new Date(2026, 11, 31);
    expect(dayKey(toPbDate(d))).toBe("2026-12-31");
    expect(dayKey(toPbDate(addDays(d, 1)))).toBe("2027-01-01");
    expect(dayKey(undefined)).toBe("");
  });

  it("writes a day with its weekday, month and day", () => {
    const d = shortDay(toPbDate(new Date(2026, 11, 3)));
    expect(d).toContain("Thu");
    expect(d).toContain("Dec");
    expect(d).toContain("3");
  });

  it("labels a day only when it isn't the viewed one", () => {
    const viewed = new Date(2026, 11, 1, 15, 30);
    expect(otherDayLabel(toPbDate(new Date(2026, 11, 1)), viewed)).toBe("");
    expect(otherDayLabel(undefined, viewed)).toBe("");
    const other = toPbDate(new Date(2026, 11, 3));
    expect(otherDayLabel(other, viewed)).toBe(shortDay(other));
  });

  it("tells whether two times are on the same local day", () => {
    const d = new Date(2026, 11, 1, 9, 0);
    expect(isSameDay(d, new Date(2026, 11, 1, 0, 0))).toBe(true);
    expect(isSameDay(d, new Date(2026, 11, 1, 23, 59, 59, 999))).toBe(true);
    expect(isSameDay(d, new Date(2026, 11, 2, 0, 0))).toBe(false);
    expect(isSameDay(d, new Date(2025, 11, 1, 9, 0))).toBe(false);
    expect(isSameDay(d, new Date(2026, 10, 1, 9, 0))).toBe(false);
  });

  it("measures the time to the next local midnight across month ends and DST", () => {
    const hour = 3_600_000;
    const cases: [string, Date, number][] = [
      ["a minute before midnight", new Date(2026, 11, 1, 23, 59), 60_000],
      ["at midnight, a whole day", new Date(2026, 11, 1), 24 * hour],
      ["month end", new Date(2026, 10, 30, 23, 0), hour],
      ["year end", new Date(2026, 11, 31, 22, 30), 1.5 * hour],
      ["leap day", new Date(2028, 1, 28, 23, 0), hour],
      // Europe/Madrid (vite.config.ts): clocks go forward on 29 March and back on 25 October 2026.
      ["a 23-hour day", new Date(2026, 2, 29), 23 * hour],
      ["a 25-hour day", new Date(2026, 9, 25), 25 * hour],
    ];
    for (const [name, now, want] of cases) {
      expect(msUntilNextDay(now), name).toBe(want);
      const next = new Date(now.getTime() + want);
      expect(isSameDay(next, now), name).toBe(false);
      expect([next.getHours(), next.getMinutes()], name).toEqual([0, 0]);
    }
  });
});

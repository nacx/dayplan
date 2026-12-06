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
  addMonths,
  dayKey,
  fromDayKey,
  isoWeek,
  isSameDay,
  longDay,
  monthGrid,
  monthLabel,
  monthParts,
  msUntilNextDay,
  otherDayLabel,
  shortDay,
  startOfWeek,
  toPbDate,
  weekDays,
  weekLabel,
} from "./day";

const key = (d: Date) => dayKey(toPbDate(d));

describe("day helpers", () => {
  it("formats and adds days across month boundaries", () => {
    const d = new Date(2026, 11, 31);
    expect(dayKey(toPbDate(d))).toBe("2026-12-31");
    expect(dayKey(toPbDate(addDays(d, 1)))).toBe("2027-01-01");
    expect(dayKey(undefined)).toBe("");
  });

  it("reads a day key back as its local midnight, and rejects anything else", () => {
    const d = fromDayKey("2026-12-01");
    expect(d && key(d)).toBe("2026-12-01");
    expect(d?.getHours()).toBe(0);
    expect(key(fromDayKey("2027-01-01")!)).toBe("2027-01-01");
    for (const bad of ["", "2026-12-1", "2026-02-30", "2026-13-01", "today", "2026-12-01T09:00"]) {
      expect(fromDayKey(bad), bad).toBeUndefined();
    }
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

  it("starts weeks on Monday, across Sunday and month ends", () => {
    const cases: [string, Date, string][] = [
      ["a Monday", new Date(2026, 10, 30), "2026-11-30"],
      ["a Tuesday", new Date(2026, 11, 1, 15, 30), "2026-11-30"],
      ["a Sunday", new Date(2026, 11, 6), "2026-11-30"],
      ["the Monday after", new Date(2026, 11, 7), "2026-12-07"],
      ["across the year", new Date(2027, 0, 1), "2026-12-28"],
    ];
    for (const [name, d, want] of cases) expect(key(startOfWeek(d)), name).toBe(want);
    expect(weekDays(new Date(2026, 11, 6)).map(key)).toEqual([
      "2026-11-30",
      "2026-12-01",
      "2026-12-02",
      "2026-12-03",
      "2026-12-04",
      "2026-12-05",
      "2026-12-06",
    ]);
  });

  it("moves months on the same day, clamped to the month's last day", () => {
    const cases: [string, Date, number, string][] = [
      ["mid-month", new Date(2026, 11, 2), 1, "2027-01-02"],
      ["Jan 31 to Feb 28", new Date(2027, 0, 31), 1, "2027-02-28"],
      ["Jan 31 to Feb 29 in a leap year", new Date(2028, 0, 31), 1, "2028-02-29"],
      ["Mar 31 back to Feb 28", new Date(2027, 2, 31), -1, "2027-02-28"],
      ["Dec to Jan", new Date(2026, 11, 31), 1, "2027-01-31"],
      ["Jan back to Dec", new Date(2027, 0, 15), -1, "2026-12-15"],
      ["Oct 31 to Nov 30", new Date(2026, 9, 31), 1, "2026-11-30"],
      ["a year", new Date(2028, 1, 29), 12, "2029-02-28"],
    ];
    for (const [name, d, n, want] of cases) expect(key(addMonths(d, n)), name).toBe(want);
    const at = new Date(2026, 11, 2, 9, 30);
    expect(addMonths(at, 1).getHours()).toBe(9);
    expect(key(at)).toBe("2026-12-02");
  });

  it("covers a month with whole Monday-to-Sunday weeks", () => {
    const cases: [string, Date, string, string, number][] = [
      ["starts on Tuesday", new Date(2026, 11, 15), "2026-11-30", "2027-01-03", 35],
      ["starts on Monday, ends on Sunday", new Date(2027, 1, 10), "2027-02-01", "2027-02-28", 28],
      ["starts on Sunday", new Date(2026, 1, 1), "2026-01-26", "2026-03-01", 35],
      ["six weeks", new Date(2026, 7, 31), "2026-07-27", "2026-09-06", 42],
      ["starts on Monday", new Date(2026, 5, 1), "2026-06-01", "2026-07-05", 35],
    ];
    for (const [name, d, from, to, days] of cases) {
      const grid = monthGrid(d);
      expect(grid, name).toHaveLength(days);
      expect(key(grid[0]), name).toBe(from);
      expect(key(grid[grid.length - 1]), name).toBe(to);
      expect(new Set(grid.map(key)).size, name).toBe(days);
      expect(grid[0].getDay(), name).toBe(1);
    }
  });

  it("labels days, weeks and months", () => {
    const d = longDay(new Date(2026, 11, 1));
    for (const part of ["Tuesday", "December", "1"]) expect(d).toContain(part);
    const w = weekLabel(new Date(2026, 11, 2));
    for (const part of ["Nov 30", "Dec 6", "2026"]) expect(w).toContain(part);
    const y = weekLabel(new Date(2026, 11, 29));
    for (const part of ["Dec 28", "2026", "Jan 3", "2027"]) expect(y).toContain(part);
    expect(monthLabel(new Date(2026, 11, 31))).toBe("December 2026");
  });

  it("splits the month label so the year can be set apart", () => {
    const parts = monthParts(new Date(2026, 11, 1));
    expect(parts.map((p) => p.value).join("")).toBe("December 2026");
    expect(parts.find((p) => p.type === "month")?.value).toBe("December");
    expect(parts.find((p) => p.type === "year")?.value).toBe("2026");
  });

  it.each([
    ["a mid-year Monday", new Date(2026, 10, 30), 49],
    ["its Sunday", new Date(2026, 11, 6), 49],
    ["a Friday 1 January in the last year's week 53", new Date(2027, 0, 1), 53],
    ["the Monday of week 1", new Date(2027, 0, 4), 1],
    ["a 29 December in next year's week 1", new Date(2025, 11, 29), 1],
    ["a day after a change of daylight saving time", new Date(2026, 2, 30), 14],
  ])("numbers ISO weeks: %s", (_, d, want) => {
    expect(isoWeek(d)).toBe(want);
  });
});

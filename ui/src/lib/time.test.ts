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
  addMinutes,
  combine,
  hhmm,
  isSoon,
  parseTime,
  quickChoices,
  relativeTime,
  reminderLabel,
  reminderWhen,
  shortTime,
  stepTime,
  TOMORROW_MORNING,
} from "./time";

/** Tue Dec 1 2026 at h:m, local time. */
const dec1 = (h: number, m = 0) => new Date(2026, 11, 1, h, m);

describe("shortTime", () => {
  it("is two-digit hours and minutes on a 24-hour clock", () => {
    expect(shortTime(dec1(9, 5))).toBe("09:05");
    expect(shortTime(dec1(15))).toBe("15:00");
    expect(shortTime(dec1(0))).toBe("00:00");
  });
});

describe("reminderLabel", () => {
  const today = dec1(14, 20);

  it.each([
    ["today: the time alone", dec1(15), "15:00"],
    ["today, earlier", dec1(8, 30), "08:30"],
    ["tomorrow: the weekday", new Date(2026, 11, 2, 9), "Wed 09:00"],
    ["six days ahead: the weekday", new Date(2026, 11, 7, 9), "Mon 09:00"],
    ["seven days ahead: the date", new Date(2026, 11, 8, 9), "Dec 8, 09:00"],
    ["next year: the date", new Date(2027, 0, 4, 18), "Jan 4, 18:00"],
    ["a past day: the date", new Date(2026, 10, 30, 9), "Nov 30, 09:00"],
  ])("%s", (_, at, want) => {
    expect(reminderLabel(at, today)).toBe(want);
  });
});

describe("reminderWhen", () => {
  it("names the day and the time", () => {
    expect(reminderWhen(new Date(2026, 11, 8, 9))).toBe("Tue, Dec 8 at 09:00");
  });
});

describe("isSoon", () => {
  const now = dec1(14, 20);

  it.each([
    ["a minute ahead", dec1(14, 21), true],
    ["exactly an hour ahead", dec1(15, 20), true],
    ["just over an hour ahead", dec1(15, 21), false],
    ["now", dec1(14, 20), false],
    ["past", dec1(14, 0), false],
  ])("%s: %s", (_, at, want) => {
    expect(isSoon(at, now)).toBe(want);
  });
});

describe("combine", () => {
  it("sets the local time of day on the day", () => {
    expect(combine(dec1(14, 20), "09:30")).toEqual(dec1(9, 30));
    expect(combine(new Date(2026, 11, 31), "23:59")).toEqual(new Date(2026, 11, 31, 23, 59));
  });

  it.each(["", "9:30", "24:00", "12:60", "noon"])("is invalid for %j", (hhmm) => {
    expect(Number.isNaN(combine(dec1(0), hhmm).getTime())).toBe(true);
  });
});

describe("quickChoices", () => {
  /** The choices at now as "key at", the instants in local "YYYY-MM-DD HH:MM". */
  const at = (now: Date) =>
    quickChoices(now).map((c) => {
      const d = c.at;
      const p = (n: number) => String(n).padStart(2, "0");
      return `${c.key} ${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${hhmm(d)}`;
    });

  it.each([
    [
      "Tue 14:20",
      dec1(14, 20),
      [
        "hour 2026-12-01 15:20",
        "later 2026-12-01 18:00",
        "tomorrow 2026-12-02 09:00",
        "week 2026-12-07 09:00",
      ],
    ],
    [
      "16:59: later still offered",
      dec1(16, 59),
      [
        "hour 2026-12-01 17:59",
        "later 2026-12-01 18:00",
        "tomorrow 2026-12-02 09:00",
        "week 2026-12-07 09:00",
      ],
    ],
    [
      "17:00: no later",
      dec1(17),
      ["hour 2026-12-01 18:00", "tomorrow 2026-12-02 09:00", "week 2026-12-07 09:00"],
    ],
    [
      "a Monday: next week is a week later",
      new Date(2026, 10, 30, 9),
      [
        "hour 2026-11-30 10:00",
        "later 2026-11-30 18:00",
        "tomorrow 2026-12-01 09:00",
        "week 2026-12-07 09:00",
      ],
    ],
    [
      "a Sunday: next week is the next day",
      new Date(2026, 11, 6, 20, 30),
      ["hour 2026-12-06 21:30", "tomorrow 2026-12-07 09:00", "week 2026-12-07 09:00"],
    ],
    [
      "the month's (and year's) end",
      new Date(2026, 11, 31, 23, 30),
      ["hour 2027-01-01 00:30", "tomorrow 2027-01-01 09:00", "week 2027-01-04 09:00"],
    ],
  ])("%s", (_, now, want) => {
    expect(at(now)).toEqual(want);
  });

  it("drops the seconds of in an hour", () => {
    const [hour] = quickChoices(new Date(2026, 11, 1, 9, 0, 37, 500));
    expect(hour.at).toEqual(dec1(10));
  });

  it("labels each choice", () => {
    expect(quickChoices(dec1(9)).map((c) => c.label)).toEqual([
      "In 1 hour",
      "Later today",
      "Tomorrow",
      "Next week",
    ]);
  });

  it("uses the shared tomorrow hour", () => {
    expect(quickChoices(dec1(9))[2].at.getHours()).toBe(TOMORROW_MORNING);
  });
});

describe("hhmm", () => {
  it("is the time field's value", () => {
    expect(hhmm(dec1(9, 5))).toBe("09:05");
    expect(hhmm(dec1(23, 59))).toBe("23:59");
  });
});

describe("addMinutes", () => {
  it.each([
    ["09:00", 15, "09:15"],
    ["09:07", -15, "08:52"],
    ["23:50", 15, "00:05"],
    ["00:10", -15, "23:55"],
    ["", 15, ""],
    ["noon", -15, "noon"],
  ])("%s %d is %s", (time, by, want) => {
    expect(addMinutes(time, by)).toBe(want);
  });
});

describe("parseTime", () => {
  it.each([
    ["09:30", "09:30"],
    ["9:30", "09:30"],
    ["9:5", "09:05"],
    ["0930", "09:30"],
    ["930", "09:30"],
    ["9", "09:00"],
    ["17", "17:00"],
    [" 23:59 ", "23:59"],
    ["00:00", "00:00"],
  ])("reads %j as %s", (text, want) => {
    expect(parseTime(text)).toBe(want);
  });

  it.each(["", "24:00", "9:75", "2400", "abc", "9:30 PM", "12:3:4", "123456"])(
    "rejects %j",
    (text) => {
      expect(parseTime(text)).toBeNull();
    },
  );
});

describe("stepTime", () => {
  it.each([
    ["09:30", "hour", 1, "10:30"],
    ["23:30", "hour", 1, "00:30"],
    ["00:30", "hour", -1, "23:30"],
    ["09:30", "minute", 1, "09:31"],
    ["09:59", "minute", 1, "09:00"],
    ["09:00", "minute", -1, "09:59"],
    ["nope", "hour", 1, "nope"],
  ] as const)("%s %s %d is %s", (time, part, by, want) => {
    expect(stepTime(time, part, by)).toBe(want);
  });
});

describe("relativeTime", () => {
  const now = new Date(2026, 11, 19, 12, 0);
  const ago = (ms: number) => new Date(now.getTime() - ms);
  it("reads like a status line", () => {
    expect(relativeTime(ago(30_000), now)).toBe("just now");
    expect(relativeTime(ago(-60_000), now)).toBe("just now");
    expect(relativeTime(ago(5 * 60_000), now)).toBe("5 min ago");
    expect(relativeTime(ago(3 * 3_600_000), now)).toBe("3 h ago");
    expect(relativeTime(ago(30 * 3_600_000), now)).toBe("1 day ago");
    expect(relativeTime(ago(72 * 3_600_000), now)).toBe("3 days ago");
  });
});

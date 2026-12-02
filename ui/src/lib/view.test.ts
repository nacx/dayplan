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

import { create } from "@bufbuild/protobuf";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { dayKey, toPbDate } from "./day";
import { loadPrefChoice } from "./prefs";
import { Today } from "./today.svelte";
import { dayName, echoes, periodLabel, VIEW_PREF, ViewState } from "./view.svelte";

const key = (d: Date) => dayKey(toPbDate(d));

/** A ViewState over a Today fixed at `now` (local time). */
function viewAt(now: Date): ViewState {
  vi.useFakeTimers({ now });
  return new ViewState(new Today());
}

describe("ViewState", () => {
  afterEach(() => {
    vi.useRealTimers();
    localStorage.clear();
  });

  it("opens on today in the list until another view is remembered", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    expect(view.mode).toBe("list");
    expect(view.offset).toBe(0);
    expect(key(view.focused)).toBe("2026-12-01");
    expect(view.period.days.map(key)).toEqual(["2026-12-01"]);
  });

  it("remembers the view across instances, and ignores an unknown one", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    view.switchTo("month");
    expect(loadPrefChoice(VIEW_PREF, "list", ["list", "week", "month"])).toBe("month");
    expect(new ViewState(new Today()).mode).toBe("month");
    localStorage.setItem(VIEW_PREF, "agenda");
    expect(new ViewState(new Today()).mode).toBe("list");
  });

  it("keeps the focused day and the selection on a switch", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    view.focusDay(new Date(2026, 10, 18));
    view.selectedId = "a";
    view.switchTo("week");
    expect(key(view.focused)).toBe("2026-11-18");
    expect(view.selectedId).toBe("a");
    expect(view.period.days.map(key)).toEqual([
      "2026-11-16",
      "2026-11-17",
      "2026-11-18",
      "2026-11-19",
      "2026-11-20",
      "2026-11-21",
      "2026-11-22",
    ]);
    view.switchTo("month");
    expect(key(view.period.from)).toBe("2026-10-26");
    expect(key(view.period.to)).toBe("2026-12-06");
    expect(view.selectedId).toBe("a");
  });

  it.each([
    ["list", 1, "2026-12-02"],
    ["list", -1, "2026-11-30"],
    ["week", 1, "2026-12-08"],
    ["week", -1, "2026-11-24"],
    ["month", 1, "2027-01-01"],
    ["month", -1, "2026-11-01"],
  ] as const)("in the %s view, a step of %d focuses %s", (mode, dir, want) => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    view.switchTo(mode);
    view.step(dir);
    expect(key(view.focused)).toBe(want);
  });

  it("clamps a month step to the shorter month's last day", () => {
    const view = viewAt(new Date(2027, 0, 31, 9));
    view.switchTo("month");
    view.step(1);
    expect(key(view.focused)).toBe("2027-02-28");
    expect(view.period.label).toMatch(/February\s*2027/);
    view.step(1);
    expect(key(view.focused)).toBe("2027-03-28");
  });

  it("counts calendar days across a change of daylight saving time", () => {
    const view = viewAt(new Date(2026, 9, 1, 0, 30));
    view.switchTo("month");
    view.step(1);
    view.step(1);
    expect(key(view.focused)).toBe("2026-12-01");
    expect(view.offset).toBe(61);
  });

  it("goes back to today", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    view.switchTo("week");
    view.step(1);
    view.home();
    expect(view.offset).toBe(0);
    expect(view.period.label).toContain("Nov 30");
  });

  it("names the period per view", () => {
    const d = new Date(2026, 11, 1);
    expect(periodLabel("list", d)).toBe("Tue, Dec 1");
    expect(periodLabel("week", d)).toMatch(/Nov 30\s*–\s*Dec 6, 2026/);
    expect(periodLabel("month", d)).toBe("December 2026");
    expect(dayName(d, 0)).toBe("today");
    expect(dayName(d, 1)).toBe("tomorrow");
    expect(dayName(d, -1)).toBe("yesterday");
    expect(dayName(d, 3)).toBe("Tue, Dec 1");
  });
});

describe("echoes", () => {
  const MON = new Date(2026, 10, 30);
  const TUE = new Date(2026, 11, 1);
  const task = (id: string, day: Date) => create(TaskSchema, { id, title: id, day: toPbDate(day) });
  const cellOf = (day: Date, ...rows: ReturnType<typeof task>[]) => ({ day: key(day), rows });

  it("leaves tasks shown once alone", () => {
    expect(echoes([cellOf(MON, task("a", MON)), cellOf(TUE, task("b", TUE))]).size).toBe(0);
  });

  it("makes today's rendering of a carried task the echo", () => {
    const carried = task("c", MON);
    expect([...echoes([cellOf(MON, carried), cellOf(TUE, carried, task("t", TUE))])]).toEqual([
      `${key(TUE)}|c`,
    ]);
  });

  it("makes the completion day's rendering of a task completed elsewhere the echo", () => {
    // Completed on Tuesday, its own day Monday: its own cell is canonical, wherever it sorts.
    const done = task("d", MON);
    expect([...echoes([cellOf(TUE, done), cellOf(MON, done)])]).toEqual([`${key(TUE)}|d`]);
  });

  it("makes the first rendering canonical when the own day's cell isn't shown", () => {
    const earlier = task("e", new Date(2026, 10, 20));
    const wed = new Date(2026, 11, 2);
    expect([...echoes([cellOf(TUE, earlier), cellOf(wed, earlier)])]).toEqual([`${key(wed)}|e`]);
  });
});

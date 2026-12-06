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
import { createClient, createRouterTransport } from "@connectrpc/connect";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Phase, PlannerService, TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { dayKey, toPbDate } from "./day";
import { Filter } from "./filter.svelte";
import { loadPrefChoice } from "./prefs";
import { TaskStore } from "./stores/tasks.svelte";
import { Today } from "./today.svelte";
import {
  capRows,
  dayName,
  dayStep,
  echoes,
  MONTH_CAP,
  periodLabel,
  periodOf,
  rowStep,
  VIEW_PREF,
  ViewState,
} from "./view.svelte";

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

  it("reveals a task in the list on its day, pending until the list selects it", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    view.switchTo("month");
    view.selectedId = "other";
    view.reveal("t1", new Date(2026, 11, 8));
    expect(view.mode).toBe("list");
    expect(loadPrefChoice(VIEW_PREF, "week", ["list", "week", "month"])).toBe("list");
    expect(key(view.focused)).toBe("2026-12-08");
    expect(view.selectedId).toBeNull();
    expect(view.pendingReveal).toBe("t1");
  });

  it("reveals a task of a past day on today, where it is carried over", () => {
    const view = viewAt(new Date(2026, 11, 1, 9));
    for (let i = 0; i < 3; i++) view.step(1);
    view.reveal("t1", new Date(2026, 10, 20));
    expect(view.offset).toBe(0);
    expect(view.pendingReveal).toBe("t1");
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

  it.each([
    ["list", 2026, 11, 1],
    ["week", 2026, 11, 1],
    ["month", 2026, 11, 1],
    ["month", 2027, 0, 31],
    ["month", 2026, 11, 31],
    ["week", 2026, 11, 28],
    ["list", 2028, 0, 31],
  ] as const)("in the %s view from %d-%d-%d, neighbour is where step lands", (mode, y, m, d) => {
    for (const dir of [1, -1] as const) {
      const view = viewAt(new Date(y, m, d, 9));
      view.switchTo(mode);
      const want = key(view.neighbour(dir));
      view.step(dir);
      expect(key(view.focused)).toBe(want);
      vi.useRealTimers();
    }
  });

  it.each([
    ["month", 1, new Date(2027, 0, 31, 9), "2027-02-28"],
    ["month", 1, new Date(2028, 0, 31, 9), "2028-02-29"],
    ["month", -1, new Date(2027, 2, 31, 9), "2027-02-28"],
    ["month", 1, new Date(2026, 11, 15, 9), "2027-01-15"],
    ["month", -1, new Date(2027, 0, 15, 9), "2026-12-15"],
    ["week", 1, new Date(2026, 11, 28, 9), "2027-01-04"],
    ["week", -1, new Date(2027, 0, 3, 9), "2026-12-27"],
    ["list", 1, new Date(2026, 11, 31, 9), "2027-01-01"],
    ["list", -1, new Date(2027, 0, 1, 9), "2026-12-31"],
  ] as const)("in the %s view, neighbour(%d) from %s is %s", (mode, dir, now, want) => {
    const view = viewAt(now);
    view.switchTo(mode);
    expect(key(view.neighbour(dir))).toBe(want);
    expect(view.offset).toBe(0);
  });

  it.each([
    ["list", "2026-12-01", "2026-12-01", 1, /^Tue, Dec 1$/],
    ["week", "2026-11-30", "2026-12-06", 7, /^Nov 30\s*–\s*Dec 6, 2026$/],
    ["month", "2026-11-30", "2027-01-03", 35, /^December\s*2026$/],
  ] as const)("periodOf the %s view spans %s to %s", (mode, from, to, n, label) => {
    const d = new Date(2026, 11, 1);
    const p = periodOf(mode, d);
    expect(p.mode).toBe(mode);
    expect(key(p.from)).toBe(from);
    expect(key(p.to)).toBe(to);
    expect(p.days).toHaveLength(n);
    expect(p.days.map(key)).toContain("2026-12-01");
    expect(p.label).toMatch(label);
  });

  it.each(["list", "week", "month"] as const)(
    "the %s view's period is periodOf its focused day",
    (mode) => {
      const view = viewAt(new Date(2026, 11, 1, 9));
      view.switchTo(mode);
      view.step(1);
      const want = periodOf(mode, view.focused);
      expect(view.period.days.map(key)).toEqual(want.days.map(key));
      expect(view.period.label).toBe(want.label);
    },
  );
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

describe("capRows", () => {
  const THU = new Date(2026, 11, 3);
  /** Thursday's tasks a1..a6, with a2 and a4 done, in a store nothing is loaded into. */
  function thursday(): TaskStore {
    const store = new TaskStore(
      createClient(
        PlannerService,
        createRouterTransport(() => {}),
      ),
    );
    const tasks = [1, 2, 3, 4, 5, 6].map((i) =>
      create(TaskSchema, {
        id: `a${i}`,
        rank: String(i),
        title: i % 2 ? `odd ${i}` : `even ${i}`,
        day: toPbDate(THU),
        phase: i === 2 || i === 4 ? Phase.DONE : Phase.TODO,
      }),
    );
    store.tasks = new Map(tasks.map((t) => [t.id, t]));
    return store;
  }
  const ids = (rows: { id: string }[]) => rows.map((t) => t.id);

  afterEach(() => localStorage.clear());

  it("shows every row up to the cap, and none hidden without one", () => {
    expect(capRows(["a", "b", "c", "d"], MONTH_CAP)).toEqual({
      shown: ["a", "b", "c", "d"],
      hidden: 0,
    });
    expect(capRows(["a", "b", "c", "d", "e", "f"], null)).toEqual({
      shown: ["a", "b", "c", "d", "e", "f"],
      hidden: 0,
    });
    expect(capRows([], MONTH_CAP)).toEqual({ shown: [], hidden: 0 });
  });

  it("counts the rows past the cap after show completed", () => {
    const store = thursday();
    store.showCompleted = true;
    const all = capRows(store.forDay(THU), MONTH_CAP);
    expect(all.shown).toHaveLength(MONTH_CAP);
    expect(all.hidden).toBe(2);
    store.showCompleted = false;
    const open = capRows(store.forDay(THU), MONTH_CAP);
    expect(ids(open.shown)).toEqual(["a1", "a3", "a5", "a6"]);
    expect(open.hidden).toBe(0);
  });

  it("counts the rows past the cap after the filter", () => {
    const store = thursday();
    store.showCompleted = true;
    const filter = new Filter();
    filter.open();
    filter.draft = "odd";
    const odd = capRows(store.forDay(THU).filter(filter.matches), MONTH_CAP);
    expect(ids(odd.shown)).toEqual(["a1", "a3", "a5"]);
    expect(odd.hidden).toBe(0);
    filter.clear();
    expect(capRows(store.forDay(THU).filter(filter.matches), MONTH_CAP).hidden).toBe(2);
  });
});

describe("rowStep", () => {
  it("moves through the rows and stops at the ends", () => {
    expect(rowStep(0, 1, 3, false)).toBe(1);
    expect(rowStep(2, 1, 3, false)).toBe(2);
    expect(rowStep(1, -1, 3, false)).toBe(0);
    expect(rowStep(0, -1, 3, false)).toBe(0);
  });

  it("starts at the first row going down and the last going up", () => {
    expect(rowStep(-1, 1, 3, false)).toBe(0);
    expect(rowStep(-1, -1, 3, false)).toBe(2);
  });

  it("stops at +N more after the last shown row", () => {
    expect(rowStep(3, 1, 4, true)).toBe(4);
    expect(rowStep(4, 1, 4, true)).toBe(4);
    expect(rowStep(4, -1, 4, true)).toBe(3);
    expect(rowStep(-1, -1, 4, true)).toBe(4);
  });

  it("has nowhere to go in an empty cell", () => {
    expect(rowStep(-1, 1, 0, false)).toBe(-1);
    expect(rowStep(-1, -1, 0, false)).toBe(-1);
  });
});

describe("dayStep", () => {
  const sun = new Date(2026, 11, 13);

  it("selects the previous and next day in both grids", () => {
    for (const mode of ["week", "month"] as const) {
      expect(key(dayStep(mode, sun, "ArrowLeft")!)).toBe("2026-12-12");
      expect(key(dayStep(mode, sun, "ArrowRight")!)).toBe("2026-12-14");
    }
  });

  it("moves a week up or down in the month view only", () => {
    expect(dayStep("week", sun, "ArrowUp")).toBeNull();
    expect(dayStep("week", sun, "ArrowDown")).toBeNull();
    expect(key(dayStep("month", sun, "ArrowUp")!)).toBe("2026-12-06");
    expect(key(dayStep("month", sun, "ArrowDown")!)).toBe("2026-12-20");
  });

  it("ignores other keys", () => {
    expect(dayStep("month", sun, "Enter")).toBeNull();
  });

  it("moves the week once past Sunday", () => {
    vi.useFakeTimers({ now: sun });
    try {
      const view = new ViewState(new Today());
      view.switchTo("week");
      expect(key(view.period.from)).toBe("2026-12-07");
      view.focusDay(dayStep("week", view.focused, "ArrowRight")!);
      expect(key(view.focused)).toBe("2026-12-14");
      expect(key(view.period.from)).toBe("2026-12-14");
      expect(key(view.period.to)).toBe("2026-12-20");
    } finally {
      vi.useRealTimers();
      localStorage.clear();
    }
  });
});

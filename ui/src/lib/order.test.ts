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
import { describe, expect, it } from "vitest";
import { Phase, TaskSchema, type Task } from "../gen/dayplan/v1/planner_pb";
import type { Date as PbDate } from "../gen/google/type/date_pb";
import { addDays, dayKey, toPbDate } from "./day";
import {
  keyboardDrop,
  planAppend,
  planCellDrop,
  planMove,
  type Drop,
  type MoveTarget,
} from "./order";
import { rankBetween } from "./rank";

const viewed = new Date(2026, 11, 2);
const viewDay = toPbDate(viewed);
/** The day `offset` days from the viewed one. */
const on = (offset: number) => toPbDate(addDays(viewed, offset));
const task = (id: string, rank: string, offset = 0, done = false) =>
  create(TaskSchema, {
    id,
    rank,
    title: id,
    day: on(offset),
    phase: done ? Phase.DONE : Phase.TODO,
  });

/** Sorts as TaskStore.dayOrder: by day, rank, ID. */
const sorted = (tasks: Task[]) =>
  [...tasks].sort(
    (a, b) =>
      dayKey(a.day).localeCompare(dayKey(b.day)) ||
      (a.rank < b.rank ? -1 : a.rank > b.rank ? 1 : 0) ||
      (a.id < b.id ? -1 : 1),
  );

/** DayTasks over `tasks`: each day's tasks, sorted. */
const byDay = (tasks: readonly Task[]) => (day: PbDate) =>
  sorted(tasks.filter((t) => dayKey(t.day) === dayKey(day)));

/**
 * The order after moving `id` by `drop`, as `id` or `id@offset` for tasks not on the viewed day;
 * null when planMove finds nothing to do. `order` is the view's order; `all` holds every task
 * (defaults to `order`), the source of each day's full order.
 */
function land(order: Task[], id: string, drop: Drop, all: Task[] = order): string[] | null {
  return after(planMove(order, id, drop, viewDay, byDay(all)), id, all);
}

/** The order after moving `id` to `target`, written as in land; null for no target. */
function after(target: MoveTarget | null, id: string, all: Task[]): string[] | null {
  if (!target) return null;
  const { after, before, rank, day } = target;
  // The neighbours are adjacent in the target day and the rank sorts between them.
  if (after) expect(rank > after.rank).toBe(true);
  if (before) expect(rank < before.rank).toBe(true);
  const moved = all.map((t) => (t.id === id ? { ...t, day, rank } : t));
  const offset = (t: Task) =>
    Math.round((new Date(t.day!.year, t.day!.month - 1, t.day!.day).getTime() - +viewed) / 864e5);
  return sorted(moved).map((t) => (offset(t) === 0 ? t.id : `${t.id}@${offset(t)}`));
}

describe("planMove", () => {
  const [a, b, c, d] = [task("A", "1"), task("B", "2"), task("C", "3"), task("D", "4")];

  it("places a task between its neighbours among the day's own tasks", () => {
    // AC-1, AC-2
    expect(land([a, b, c], "C", { above: "A", below: "B" })).toEqual(["A", "C", "B"]);
    expect(land([a, b, c], "C", { below: "A" })).toEqual(["C", "A", "B"]);
    expect(land([a, b, c], "A", { above: "C" })).toEqual(["B", "C", "A"]);
    // The rank is the core's: domain.RankBetween("1", "2").
    expect(
      planMove([a, b, c], "C", { above: "A", below: "B" }, viewDay, byDay([a, b, c]))?.rank,
    ).toBe("1V");
  });

  it("returns null when the task stays where it is", () => {
    // AC-9
    expect(
      planMove([a, b, c], "B", { above: "A", below: "C" }, viewDay, byDay([a, b, c])),
    ).toBeNull();
    expect(planMove([a, b, c], "A", { below: "B" }, viewDay, byDay([a, b, c]))).toBeNull();
    expect(planMove([a, b, c], "C", { above: "B" }, viewDay, byDay([a, b, c]))).toBeNull();
  });

  it("returns null for an unknown task or row, or no row around the drop", () => {
    expect(planMove([a, b], "gone", { above: "A" }, viewDay, byDay([a, b]))).toBeNull();
    expect(planMove([a, b], "A", { above: "gone" }, viewDay, byDay([a, b]))).toBeNull();
    expect(planMove([a, b], "A", { above: "B", below: "gone" }, viewDay, byDay([a, b]))).toBeNull();
    expect(planMove([a, b], "A", {}, viewDay, byDay([a, b]))).toBeNull();
  });

  it("adopts the viewed day for a carried-over task dropped among its tasks", () => {
    // AC-4
    const x = task("X", "5", -1);
    expect(land([x, a, b], "X", { above: "A", below: "B" })).toEqual(["A", "X", "B"]);
    const target = planMove([x, a, b], "X", { above: "A", below: "B" }, viewDay, byDay([x, a, b]));
    expect(target?.day).toEqual(viewDay);
    expect([target?.after?.id, target?.before?.id]).toEqual(["A", "B"]);
  });

  it("never moves a completed task to another day, but reorders it within its own", () => {
    // ADR 0020: a task of an earlier day completed on the viewed day doesn't adopt it.
    const y = task("Y", "5", -1, true);
    expect(land([y, a, b], "Y", { above: "B" })).toBeNull();
    expect(land([y, a, b], "Y", { below: "A" })).toBeNull();
    const step = keyboardDrop([y, a, b], "Y", "down", viewDay);
    expect(step && planMove([y, a, b], "Y", step, viewDay, byDay([y, a, b]))).toBeNull();
    // Among the tasks of its own day it still moves, keeping that day.
    const z = task("Z", "7", -1, true);
    expect(land([y, z, a], "Y", { above: "Z", below: "A" })).toEqual(["Z@-1", "Y@-1", "A"]);
    // A completed task of the viewed day reorders as any other.
    const d = task("D", "3", 0, true);
    expect(land([a, b, d], "D", { above: "A", below: "B" })).toEqual(["A", "D", "B"]);
  });

  it("never moves a completed task of a later day dropped among another day's tasks", () => {
    const later = task("L", "1", 1, true);
    expect(planMove([a, b, later], "L", { above: "A" }, viewDay, byDay([a, b, later]))).toBeNull();
  });

  it("adopts the viewed day for a carried-over task dropped at the boundary, first", () => {
    const x1 = task("X1", "1", -1);
    const x2 = task("X2", "2", -1);
    const target = planMove(
      [x1, x2, a, b],
      "X1",
      { above: "X2", below: "A" },
      viewDay,
      byDay([x1, x2, a, b]),
    );
    expect(target?.day).toEqual(viewDay);
    expect(target?.after).toBeUndefined();
    expect(target?.before?.id).toBe("A");
    expect(land([x1, x2, a, b], "X1", { above: "X2", below: "A" })).toEqual([
      "X2@-1",
      "X1",
      "A",
      "B",
    ]);
  });

  it("puts a task of the day dropped into another day's block at the nearest end", () => {
    // AC-5: into the carried-over block above, it is first among the day's tasks.
    const x = task("X", "5", -1);
    expect(land([x, a, b], "B", { below: "X" })).toEqual(["X@-1", "B", "A"]);
    const x2 = task("X2", "6", -1);
    expect(land([x, x2, a, b], "B", { above: "X", below: "X2" })).toEqual([
      "X@-1",
      "X2@-1",
      "B",
      "A",
    ]);
    // Into a block below (a later-day task completed on the viewed day), it is last.
    const later = task("L", "0", 1, true);
    expect(land([a, b, later], "A", { above: "L" })).toEqual(["B", "A", "L@1"]);
    // Already first: nothing to do.
    expect(planMove([x, a, b], "A", { below: "X" }, viewDay, byDay([x, a, b]))).toBeNull();
  });

  it("keeps a foreign task's day when it moves within its day's group", () => {
    // AC-6
    const x1 = task("X1", "1", -1);
    const x2 = task("X2", "2", -1);
    expect(land([x1, x2, a], "X2", { below: "X1" })).toEqual(["X2@-1", "X1@-1", "A"]);
    expect(planMove([x1, x2, a], "X2", { below: "X1" }, viewDay, byDay([x1, x2, a]))?.day).toEqual(
      on(-1),
    );
  });

  it("places a foreign task in its day's full order, past tasks the view doesn't hold", () => {
    // AC-6: Y was completed on its own (earlier) day, so the view of today leaves it out, but
    // the core checks the neighbours against the whole day: X1, X2, Y, X3.
    const x1 = task("X1", "1", -1);
    const x2 = task("X2", "2", -1);
    const y = task("Y", "3", -1, true);
    const x3 = task("X3", "4", -1);
    const all = [x1, x2, y, x3, a];
    const view = [x1, x2, x3, a];
    const target = planMove(view, "X1", { above: "X2", below: "X3" }, viewDay, byDay(all));
    expect(target?.day).toEqual(on(-1));
    expect([target?.after?.id, target?.before?.id]).toEqual(["X2", "Y"]);
    expect(land(view, "X1", { above: "X2", below: "X3" }, all)).toEqual([
      "X2@-1",
      "X1@-1",
      "Y@-1",
      "X3@-1",
      "A",
    ]);
    // Alt+Up past X1 and Alt+Down past X3 step over Y too.
    expect(land(view, "X3", { above: undefined, below: "X1" }, all)).toEqual([
      "X3@-1",
      "X1@-1",
      "X2@-1",
      "Y@-1",
      "A",
    ]);
    expect(land(view, "X2", { above: "X3" }, all)).toEqual([
      "X1@-1",
      "Y@-1",
      "X3@-1",
      "X2@-1",
      "A",
    ]);
    // First and last of the day are its true ends, and the no-op check sees Y.
    const first = task("F", "05", -1, true);
    const ends = [first, x1, x2, y, x3, a];
    expect(land(view, "X2", { below: "X1" }, ends)).toEqual([
      "F@-1",
      "X2@-1",
      "X1@-1",
      "Y@-1",
      "X3@-1",
      "A",
    ]);
    expect(planMove(view, "X1", { below: "X2" }, viewDay, byDay(ends))).toBeNull();
    expect(planMove(view, "X3", { above: "X2" }, viewDay, byDay(all))?.before?.id).toBe("Y");
  });

  it("returns null for a task with no day", () => {
    const loose = create(TaskSchema, { id: "N", rank: "5", title: "N" });
    expect(planMove([a, loose], "N", { below: "A" }, viewDay, byDay([a, loose]))).toBeNull();
  });

  it("puts a foreign task dropped among another day's tasks at the nearest end of its day", () => {
    const x1 = task("X1", "1", -2);
    const x2 = task("X2", "2", -2);
    const y1 = task("Y1", "1", -1);
    const y2 = task("Y2", "2", -1);
    const order = [x1, x2, y1, y2, a];
    // Into the later group below its own: last of its day.
    expect(land(order, "X1", { above: "Y1", below: "Y2" })).toEqual([
      "X2@-2",
      "X1@-2",
      "Y1@-1",
      "Y2@-1",
      "A",
    ]);
    // Into the earlier group above its own: first of its day.
    expect(land(order, "Y2", { below: "X1" })).toEqual(["X1@-2", "X2@-2", "Y2@-1", "Y1@-1", "A"]);
    // Already at that end: nothing to do.
    expect(planMove(order, "X2", { above: "Y1", below: "Y2" }, viewDay, byDay(order))).toBeNull();
  });

  it("keeps hidden rows together, right after the visible row dropped below", () => {
    // AC-18: the filter shows A and D; D moved above A.
    expect(land([a, b, c, d], "D", { below: "A" })).toEqual(["D", "A", "B", "C"]);
    // Dropped below A (B and C hidden): right after A.
    expect(land([a, b, c, d], "D", { above: "A" })).toEqual(["A", "D", "B", "C"]);
    // AC-18: hidden completed H between A and B; B moved above A.
    const h = task("H", "15", 0, true);
    expect(land([a, h, b], "B", { below: "A" })).toEqual(["B", "A", "H"]);
  });

  it("moves completed tasks and uses them as neighbours", () => {
    // AC-7
    const done = task("D", "15", 0, true);
    expect(land([a, done, b], "D", { above: "B" })).toEqual(["A", "B", "D"]);
    const after = [a, b, { ...done, rank: "2V" }];
    expect(land(after, "A", { above: "B", below: "D" })).toEqual(["B", "A", "D"]);
  });

  it("returns the tied target, with no rank, when the neighbours' ranks tie", () => {
    const b1 = task("B", "1");
    const tied = [a, b1, c];
    expect(planMove(tied, "C", { above: "A", below: "B" }, viewDay, byDay(tied))).toEqual({
      day: viewDay,
      after: a,
      before: b1,
      rank: "",
    });
  });

  it("plans a move over 1000 rows well within a frame", () => {
    // AC-20 (planMove part): the drop handler's work is O(n).
    const ranks: string[] = [];
    for (let i = 0; i < 1000; i++) ranks.push(rankBetween(ranks.at(-1) ?? "", ""));
    const order = ranks.map((r, i) => task(`t${i}`, r, i < 100 ? -1 : 0));
    const runs = 200;
    const start = performance.now();
    for (let i = 0; i < runs; i++) {
      const at = (i * 37) % 999;
      planMove(
        order,
        `t${(i * 53) % 1000}`,
        { above: `t${at}`, below: `t${at + 1}` },
        viewDay,
        byDay(order),
      );
    }
    expect((performance.now() - start) / runs).toBeLessThan(2);
  });
});

describe("keyboardDrop", () => {
  const [a, b, c] = [task("A", "1"), task("B", "2"), task("C", "3")];
  const step = (order: Task[], visible: Task[], id: string, dir: "up" | "down") => {
    const drop = keyboardDrop(visible, id, dir, viewDay);
    return drop && land(order, id, drop);
  };

  it("passes the next visible row, and does nothing at a list end", () => {
    // AC-14
    expect(keyboardDrop([a, b, c], "B", "up", viewDay)).toEqual({ above: undefined, below: "A" });
    expect(keyboardDrop([a, b, c], "B", "down", viewDay)).toEqual({ above: "C", below: undefined });
    expect(step([a, b, c], [a, b, c], "B", "up")).toEqual(["B", "A", "C"]);
    expect(keyboardDrop([a, b, c], "A", "up", viewDay)).toBeNull();
    expect(keyboardDrop([a, b, c], "C", "down", viewDay)).toBeNull();
    expect(keyboardDrop([a, b, c], "gone", "down", viewDay)).toBeNull();
  });

  it("steps over hidden rows", () => {
    // AC-18
    const d = task("D", "4");
    expect(step([a, b, c, d], [a, d], "D", "up")).toEqual(["D", "A", "B", "C"]);
    const h = task("H", "15", 0, true);
    expect(step([a, h, b], [a, b], "B", "up")).toEqual(["B", "A", "H"]);
  });

  it("crosses the carry-over boundary into the viewed day, first", () => {
    // AC-15
    const x0 = task("X0", "1", -1);
    const x = task("X", "2", -1);
    expect(keyboardDrop([x0, x, a, b], "X", "down", viewDay)).toEqual({ below: "A" });
    expect(step([x0, x, a, b], [x0, x, a, b], "X", "down")).toEqual(["X0@-1", "X", "A", "B"]);
    // The first of the day's tasks under carried-over rows is already first: nothing changes.
    expect(step([x, a, b], [x, a, b], "A", "up")).toBeNull();
    expect(step([x, a], [x, a], "A", "up")).toBeNull();
    expect(keyboardDrop([x, a, b], "A", "up", viewDay)).toEqual({ above: "X" });
    // A carried-over task first in its group stays on its day, even right above the day's tasks.
    const y = task("Y", "1", -2);
    expect(step([y, x, a], [y, x, a], "X", "up")).toBeNull();
    expect(step([y, x0, x, a], [y, x0, x, a], "X0", "up")).toBeNull();
  });

  it("does nothing when the last task of the day passes a later-day row", () => {
    const later = task("L", "0", 1, true);
    expect(step([a, b, later], [a, b, later], "B", "down")).toBeNull();
  });
});

/**
 * The order after dropping `source` by `drop` in the viewed day's cell, written as in land.
 * `order` is the cell's order; `all` holds every task, the source included.
 */
function dropIn(source: Task, order: Task[], drop: Drop, all: Task[]): string[] | null {
  return after(planCellDrop(source, drop, viewDay, order, byDay(all)), source.id, all);
}

describe("planCellDrop", () => {
  const [a, b] = [task("A", "2"), task("B", "4")];
  /** A task of a later day, dragged into the viewed day's cell. */
  const s = task("S", "3", 2);
  /** Today's carried-over block: unfinished tasks of an earlier day. */
  const [x, y] = [task("X", "1", -1), task("Y", "5", -1)];

  it("lands between two rows of the cell day's own section", () => {
    // AC-17
    expect(dropIn(s, [x, y, a, b], { above: "A", below: "B" }, [x, y, a, b, s])).toEqual([
      "X@-1",
      "Y@-1",
      "A",
      "S",
      "B",
    ]);
    expect(dropIn(s, [a, b], { above: "B" }, [a, b, s])).toEqual(["A", "B", "S"]);
    expect(dropIn(s, [a, b], { below: "A" }, [a, b, s])).toEqual(["S", "A", "B"]);
  });

  it("lands first on the cell's day at the boundary under the carried-over block", () => {
    const target = planCellDrop(
      s,
      { above: "Y", below: "A" },
      viewDay,
      [x, y, a, b],
      byDay([x, y, a, b, s]),
    );
    expect(target?.day).toEqual(viewDay);
    expect([target?.after?.id, target?.before?.id]).toEqual([undefined, "A"]);
  });

  it("lands at the nearest end of the own section when dropped in another group", () => {
    // AC-17: within today's carried-over block, it lands on today, first.
    expect(dropIn(s, [x, y, a, b], { above: "X", below: "Y" }, [x, y, a, b, s])).toEqual([
      "X@-1",
      "Y@-1",
      "S",
      "A",
      "B",
    ]);
    // A past cell's block of tasks completed on it sorts by their own (earlier or later) day.
    const early = task("E", "1", -3, true);
    const late = task("L", "1", 1, true);
    expect(dropIn(s, [early, a, b, late], { below: "E" }, [early, a, b, late, s])).toEqual([
      "E@-3",
      "S",
      "A",
      "B",
      "L@1",
    ]);
    expect(dropIn(s, [early, a, b, late], { above: "L" }, [early, a, b, late, s])).toEqual([
      "E@-3",
      "A",
      "B",
      "S",
      "L@1",
    ]);
  });

  it("gives no neighbours when the cell day has no tasks of its own", () => {
    const target = planCellDrop(s, { above: "X" }, viewDay, [x], byDay([x, s]));
    expect(target).toEqual({ day: viewDay, after: undefined, before: undefined, rank: "V" });
  });

  it("moves a carried-over task dragged within today's cell to today", () => {
    // AC-23: even among the carried-over block, unlike planMove.
    expect(dropIn(x, [x, y, a, b], { above: "Y", below: "A" }, [x, y, a, b])).toEqual([
      "Y@-1",
      "X",
      "A",
      "B",
    ]);
    expect(dropIn(x, [x, y, a, b], { above: "Y" }, [x, y, a, b])).toEqual(["Y@-1", "X", "A", "B"]);
    // The list keeps it on its own day there.
    expect(planMove([x, y, a, b], "X", { above: "Y" }, viewDay, byDay([x, y, a, b]))?.day).toEqual(
      on(-1),
    );
  });

  it("is planMove for a task of the cell's day", () => {
    // AC-19
    expect(dropIn(b, [x, a, b], { below: "A" }, [x, a, b])).toEqual(["X@-1", "B", "A"]);
    expect(dropIn(b, [x, a, b], { above: "A" }, [x, a, b])).toBeNull();
    // AC-22: a completed task reorders within its own day.
    const done = task("D", "1", 0, true);
    expect(dropIn(done, [done, a], { above: "A" }, [done, a])).toEqual(["A", "D"]);
  });

  it("takes the neighbours from the day's full order, hidden rows included", () => {
    const h = task("H", "3", 0, true);
    const target = planCellDrop(
      s,
      { above: "A", below: "B" },
      viewDay,
      [a, b],
      byDay([a, h, b, s]),
    );
    expect([target?.after?.id, target?.before?.id]).toEqual(["A", "H"]);
  });

  it("never moves a completed task of another day into the cell", () => {
    // AC-22
    const done = task("D", "3", 2, true);
    expect(planCellDrop(done, { above: "A" }, viewDay, [a, b], byDay([a, b, done]))).toBeNull();
    const carried = task("C", "3", -1, true);
    expect(
      planCellDrop(carried, { above: "A" }, viewDay, [carried, a, b], byDay([carried, a, b])),
    ).toBeNull();
  });

  it("returns null for an unknown row, no row around the drop, or a task with no day", () => {
    expect(planCellDrop(s, { above: "gone" }, viewDay, [a, b], byDay([a, b, s]))).toBeNull();
    expect(planCellDrop(s, {}, viewDay, [a, b], byDay([a, b, s]))).toBeNull();
    const nowhere = create(TaskSchema, { id: "N", rank: "1" });
    expect(planCellDrop(nowhere, { above: "A" }, viewDay, [a, b], byDay([a, b]))).toBeNull();
  });
});

describe("planAppend", () => {
  const [a, b] = [task("A", "2"), task("B", "4")];
  const s = task("S", "3", 2);

  it("lands after the day's last task", () => {
    // AC-18
    expect(after(planAppend("S", viewDay, byDay([a, b, s])), "S", [a, b, s])).toEqual([
      "A",
      "B",
      "S",
    ]);
    const target = planAppend("A", viewDay, byDay([a, b]));
    expect([target?.after?.id, target?.before?.id]).toEqual(["B", undefined]);
  });

  it("gives no neighbours on an empty day", () => {
    expect(planAppend("S", viewDay, byDay([s]))).toEqual({
      day: viewDay,
      after: undefined,
      rank: "V",
    });
  });

  it("returns null when the task is already last on the day", () => {
    expect(planAppend("B", viewDay, byDay([a, b]))).toBeNull();
  });
});

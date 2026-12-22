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
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { Phase, TaskSchema, type Task } from "../gen/dayplan/v1/planner_pb";
import type { Date as PbDate } from "../gen/google/type/date_pb";
import { addDays, dayKey, toPbDate } from "./day";
import {
  dragDrop,
  keyboardDrop,
  planAppend,
  planCellDrop,
  planMove,
  type Drop,
  type MoveTarget,
} from "./order";
import { rankBetween } from "./rank";
import { mayNest, rows, type Row } from "./tree";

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

/** A subtask of `parent`, on the parent's day (`offset`). */
const sub = (id: string, rank: string, parent: string, offset = 0, done = false) =>
  create(TaskSchema, { ...task(id, rank, offset, done), parentId: parent });

/** childrenOf for a list with no subtasks. */
const noKids = () => [];

/** childrenOf over `tasks`: each parent's subtasks, sorted. */
const kids = (tasks: readonly Task[]) => (id: string) =>
  sorted(tasks.filter((t) => t.parentId === id));

/** DayTasks over `tasks`: each day's top-level tasks, sorted. */
const byDay = (tasks: readonly Task[]) => (day: PbDate) =>
  sorted(tasks.filter((t) => !t.parentId && dayKey(t.day) === dayKey(day)));

/** Tasks as visible rows, as they are (a subtask at depth 1). */
const asRows = (tasks: Task[]): Row[] =>
  tasks.map((t) => ({ task: t, depth: t.parentId ? 1 : 0, context: false }));

/**
 * The order after moving `id` by `drop`, as `id` or `id@offset` for tasks not on the viewed day;
 * null when planMove finds nothing to do. `order` is the view's order; `all` holds every task
 * (defaults to `order`), the source of each day's full order.
 */
function land(order: Task[], id: string, drop: Drop, all: Task[] = order): string[] | null {
  return after(planMove(order, id, drop, viewDay, byDay(all), noKids), id, all);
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
      planMove([a, b, c], "C", { above: "A", below: "B" }, viewDay, byDay([a, b, c]), noKids)?.rank,
    ).toBe("1V");
  });

  it("returns null when the task stays where it is", () => {
    // AC-9
    expect(
      planMove([a, b, c], "B", { above: "A", below: "C" }, viewDay, byDay([a, b, c]), noKids),
    ).toBeNull();
    expect(planMove([a, b, c], "A", { below: "B" }, viewDay, byDay([a, b, c]), noKids)).toBeNull();
    expect(planMove([a, b, c], "C", { above: "B" }, viewDay, byDay([a, b, c]), noKids)).toBeNull();
  });

  it("returns null for an unknown task or row, or no row around the drop", () => {
    expect(planMove([a, b], "gone", { above: "A" }, viewDay, byDay([a, b]), noKids)).toBeNull();
    expect(planMove([a, b], "A", { above: "gone" }, viewDay, byDay([a, b]), noKids)).toBeNull();
    expect(
      planMove([a, b], "A", { above: "B", below: "gone" }, viewDay, byDay([a, b]), noKids),
    ).toBeNull();
    expect(planMove([a, b], "A", {}, viewDay, byDay([a, b]), noKids)).toBeNull();
  });

  it("adopts the viewed day for a carried-over task dropped among its tasks", () => {
    // AC-4
    const x = task("X", "5", -1);
    expect(land([x, a, b], "X", { above: "A", below: "B" })).toEqual(["A", "X", "B"]);
    const target = planMove(
      [x, a, b],
      "X",
      { above: "A", below: "B" },
      viewDay,
      byDay([x, a, b]),
      noKids,
    );
    expect(target?.day).toEqual(viewDay);
    expect([target?.after?.id, target?.before?.id]).toEqual(["A", "B"]);
  });

  it("never moves a completed task to another day, but reorders it within its own", () => {
    // ADR 0020: a task of an earlier day completed on the viewed day doesn't adopt it.
    const y = task("Y", "5", -1, true);
    expect(land([y, a, b], "Y", { above: "B" })).toBeNull();
    expect(land([y, a, b], "Y", { below: "A" })).toBeNull();
    const step = keyboardDrop(asRows([y, a, b]), "Y", "down", viewDay);
    expect(step && planMove([y, a, b], "Y", step, viewDay, byDay([y, a, b]), noKids)).toBeNull();
    // Among the tasks of its own day it still moves, keeping that day.
    const z = task("Z", "7", -1, true);
    expect(land([y, z, a], "Y", { above: "Z", below: "A" })).toEqual(["Z@-1", "Y@-1", "A"]);
    // A completed task of the viewed day reorders as any other.
    const d = task("D", "3", 0, true);
    expect(land([a, b, d], "D", { above: "A", below: "B" })).toEqual(["A", "D", "B"]);
  });

  it("never moves a completed task of a later day dropped among another day's tasks", () => {
    const later = task("L", "1", 1, true);
    expect(
      planMove([a, b, later], "L", { above: "A" }, viewDay, byDay([a, b, later]), noKids),
    ).toBeNull();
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
      noKids,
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
    expect(planMove([x, a, b], "A", { below: "X" }, viewDay, byDay([x, a, b]), noKids)).toBeNull();
  });

  it("keeps a foreign task's day when it moves within its day's group", () => {
    // AC-6
    const x1 = task("X1", "1", -1);
    const x2 = task("X2", "2", -1);
    expect(land([x1, x2, a], "X2", { below: "X1" })).toEqual(["X2@-1", "X1@-1", "A"]);
    expect(
      planMove([x1, x2, a], "X2", { below: "X1" }, viewDay, byDay([x1, x2, a]), noKids)?.day,
    ).toEqual(on(-1));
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
    const target = planMove(view, "X1", { above: "X2", below: "X3" }, viewDay, byDay(all), noKids);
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
    expect(planMove(view, "X1", { below: "X2" }, viewDay, byDay(ends), noKids)).toBeNull();
    expect(planMove(view, "X3", { above: "X2" }, viewDay, byDay(all), noKids)?.before?.id).toBe(
      "Y",
    );
  });

  it("returns null for a task with no day", () => {
    const loose = create(TaskSchema, { id: "N", rank: "5", title: "N" });
    expect(
      planMove([a, loose], "N", { below: "A" }, viewDay, byDay([a, loose]), noKids),
    ).toBeNull();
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
    expect(
      planMove(order, "X2", { above: "Y1", below: "Y2" }, viewDay, byDay(order), noKids),
    ).toBeNull();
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
    expect(planMove(tied, "C", { above: "A", below: "B" }, viewDay, byDay(tied), noKids)).toEqual({
      day: viewDay,
      after: a,
      before: b1,
      rank: "",
      parent: "",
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
        noKids,
      );
    }
    expect((performance.now() - start) / runs).toBeLessThan(2);
  });
});

describe("keyboardDrop", () => {
  const [a, b, c] = [task("A", "1"), task("B", "2"), task("C", "3")];
  const step = (order: Task[], visible: Task[], id: string, dir: "up" | "down") => {
    const drop = keyboardDrop(asRows(visible), id, dir, viewDay);
    return drop && land(order, id, drop);
  };

  it("passes the next visible row, and does nothing at a list end", () => {
    // AC-14
    expect(keyboardDrop(asRows([a, b, c]), "B", "up", viewDay)).toEqual({
      above: undefined,
      below: "A",
    });
    expect(keyboardDrop(asRows([a, b, c]), "B", "down", viewDay)).toEqual({
      above: "C",
      below: undefined,
    });
    expect(step([a, b, c], [a, b, c], "B", "up")).toEqual(["B", "A", "C"]);
    expect(keyboardDrop(asRows([a, b, c]), "A", "up", viewDay)).toBeNull();
    expect(keyboardDrop(asRows([a, b, c]), "C", "down", viewDay)).toBeNull();
    expect(keyboardDrop(asRows([a, b, c]), "gone", "down", viewDay)).toBeNull();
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
    expect(keyboardDrop(asRows([x0, x, a, b]), "X", "down", viewDay)).toEqual({ below: "A" });
    expect(step([x0, x, a, b], [x0, x, a, b], "X", "down")).toEqual(["X0@-1", "X", "A", "B"]);
    // The first of the day's tasks under carried-over rows is already first: nothing changes.
    expect(step([x, a, b], [x, a, b], "A", "up")).toBeNull();
    expect(step([x, a], [x, a], "A", "up")).toBeNull();
    expect(keyboardDrop(asRows([x, a, b]), "A", "up", viewDay)).toEqual({ above: "X" });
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
 * The tree after moving `id` by `drop`: each top-level task (`id` or `id@offset` off the viewed
 * day) followed by its subtasks as `>id`; null when planMove finds nothing to do. The view's
 * order is the top-level tasks of `all`; a moved parent carries its subtasks to its new day.
 */
function landTree(all: Task[], id: string, drop: Drop): string[] | null {
  const order = sorted(all.filter((t) => !t.parentId));
  const target = planMove(order, id, drop, viewDay, byDay(all), kids(all));
  if (!target) return null;
  const { after, before, rank, day, parent } = target;
  if (after) expect(rank > after.rank).toBe(true);
  if (before) expect(rank < before.rank).toBe(true);
  const moved = all.map((t) =>
    t.id === id ? create(TaskSchema, { ...t, day, rank, parentId: parent }) : t,
  );
  const carried = moved.map((t) => (t.parentId === id ? create(TaskSchema, { ...t, day }) : t));
  return tree(carried);
}

/** The tree of `all` as landTree shows it. */
function tree(all: Task[]): string[] {
  const label = (t: Task) => {
    const offset = Math.round(
      (new Date(t.day!.year, t.day!.month - 1, t.day!.day).getTime() - +viewed) / 864e5,
    );
    return offset === 0 ? t.id : `${t.id}@${offset}`;
  };
  return sorted(all.filter((t) => !t.parentId)).flatMap((t) => [
    label(t),
    ...kids(all)(t.id).map((c) => `>${label(c)}`),
  ]);
}

describe("planMove under a parent", () => {
  const p = task("P", "1");
  const [s1, s2, s3] = [sub("S1", "1", "P"), sub("S2", "2", "P"), sub("S3", "3", "P")];
  const q = task("Q", "2");
  const all = [p, s1, s2, s3, q];

  it.each<[string, string, Drop, string[] | null]>([
    [
      "down past a sibling",
      "S1",
      { above: "S2", below: "S3", parent: "P" },
      ["P", ">S2", ">S1", ">S3", "Q"],
    ],
    [
      "up past a sibling",
      "S3",
      { above: "S1", below: "S2", parent: "P" },
      ["P", ">S1", ">S3", ">S2", "Q"],
    ],
    ["to the first sibling", "S2", { below: "S1", parent: "P" }, ["P", ">S2", ">S1", ">S3", "Q"]],
    ["to the last sibling", "S1", { above: "S3", parent: "P" }, ["P", ">S2", ">S3", ">S1", "Q"]],
    ["no row around it: last", "S1", { parent: "P" }, ["P", ">S2", ">S3", ">S1", "Q"]],
    ["already there (above)", "S2", { above: "S1", below: "S3", parent: "P" }, null],
    ["already there (below)", "S1", { below: "S2", parent: "P" }, null],
    ["already last", "S3", { parent: "P" }, null],
    ["an unknown parent", "S1", { above: "S2", parent: "gone" }, null],
    ["an unknown sibling", "S1", { above: "gone", parent: "P" }, null],
    ["a row of another parent", "S1", { above: "Q", parent: "P" }, null],
    [
      "a top-level task nests (drag)",
      "Q",
      { above: "S1", below: "S2", parent: "P" },
      ["P", ">S1", ">Q", ">S2", ">S3"],
    ],
    [
      "a subtask leaves its parent (drag)",
      "S2",
      { above: "P", below: "Q" },
      ["P", ">S1", ">S3", "S2", "Q"],
    ],
  ])("%s", (_, id, drop, want) => {
    expect(landTree(all, id, drop)).toEqual(want);
  });

  it("keeps hidden subtasks together, right after the visible row it passes", () => {
    const h = sub("H", "15", "P", 0, true);
    // S2 up past S1 with H (done, hidden) between them: H stays after S1.
    expect(landTree([p, s1, h, s2, q], "S2", { below: "S1", parent: "P" })).toEqual([
      "P",
      ">S2",
      ">S1",
      ">H",
      "Q",
    ]);
    // S1 down past S2: it lands right after S2.
    expect(landTree([p, s1, h, s2, q], "S1", { above: "S2", parent: "P" })).toEqual([
      "P",
      ">H",
      ">S2",
      ">S1",
      "Q",
    ]);
  });

  it("keeps the day of a carried-over parent", () => {
    const x = task("X", "1", -1);
    const [x1, x2] = [sub("X1", "1", "X", -1), sub("X2", "2", "X", -1)];
    const target = planMove(
      [x, p],
      "X1",
      { above: "X2", parent: "X" },
      viewDay,
      byDay([x, x1, x2, p]),
      kids([x, x1, x2, p]),
    );
    expect(target?.day).toEqual(on(-1));
    expect(target?.parent).toBe("X");
    expect(landTree([x, x1, x2, p], "X1", { above: "X2", parent: "X" })).toEqual([
      "X@-1",
      ">X2@-1",
      ">X1@-1",
      "P",
    ]);
  });

  it("reorders under a done parent", () => {
    // Settled: a reorder among the subtasks of a done parent is allowed.
    const d = task("D", "1", 0, true);
    const [d1, d2] = [sub("D1", "1", "D", 0, true), sub("D2", "2", "D", 0, true)];
    expect(landTree([d, d1, d2], "D1", { above: "D2", parent: "D" })).toEqual(["D", ">D2", ">D1"]);
  });

  it("gives an empty rank between tied siblings", () => {
    const [t1, t2, t3] = [sub("T1", "1", "P"), sub("T2", "1", "P"), sub("T3", "2", "P")];
    const ts = [p, t1, t2, t3];
    const target = planMove(
      [p],
      "T3",
      { above: "T1", below: "T2", parent: "P" },
      viewDay,
      byDay(ts),
      kids(ts),
    );
    expect(target?.rank).toBe("");
    expect(target?.after?.id).toBe("T1");
    expect(target?.before?.id).toBe("T2");
  });
});

describe("keyboardDrop over a tree", () => {
  const opts = { showCompleted: false, keep: new Set<string>(), query: "" };
  /** The visible rows of `all` (tree.ts rows, completed tasks shown when `done`). */
  const visible = (all: Task[], done = false) =>
    rows(sorted(all.filter((t) => !t.parentId)), kids(all), { ...opts, showCompleted: done });
  /** One Alt+arrow step of `id`: the tree after it, null where nothing moves. */
  const step = (all: Task[], id: string, dir: "up" | "down", done = false) => {
    const drop = keyboardDrop(visible(all, done), id, dir, viewDay);
    return drop && landTree(all, id, drop);
  };

  const p = task("P", "1");
  const [s1, s2] = [sub("S1", "1", "P"), sub("S2", "2", "P")];
  const q = task("Q", "2");
  const [q1] = [sub("Q1", "1", "Q")];
  const r = task("R", "3");

  it("reorders a subtask among its siblings and stops at the edges", () => {
    // AC-29
    const all = [p, s1, s2, q, r];
    expect(keyboardDrop(visible(all), "S1", "up", viewDay)).toBeNull();
    expect(keyboardDrop(visible(all), "S1", "down", viewDay)).toEqual({
      above: "S2",
      below: undefined,
      parent: "P",
    });
    expect(step(all, "S1", "down")).toEqual(["P", ">S2", ">S1", "Q", "R"]);
    expect(step(all, "S2", "up")).toEqual(["P", ">S2", ">S1", "Q", "R"]);
    expect(keyboardDrop(visible(all), "S2", "down", viewDay)).toBeNull();
  });

  it("never moves a subtask into the next parent's block or the top level", () => {
    const all = [p, s1, s2, q, q1, r];
    expect(keyboardDrop(visible(all), "S2", "down", viewDay)).toBeNull();
    expect(keyboardDrop(visible(all), "Q1", "up", viewDay)).toBeNull();
    expect(keyboardDrop(visible(all), "Q1", "down", viewDay)).toBeNull();
  });

  it("steps a subtask over hidden siblings", () => {
    const h = sub("H", "15", "P", 0, true);
    const all = [p, s1, h, s2, q];
    expect(step(all, "S2", "up")).toEqual(["P", ">S2", ">S1", ">H", "Q"]);
    expect(step(all, "S1", "down")).toEqual(["P", ">H", ">S2", ">S1", "Q"]);
    // Shown (show completed), H is a sibling row like any other.
    expect(step(all, "S2", "up", true)).toEqual(["P", ">S1", ">S2", ">H", "Q"]);
  });

  it("does nothing for a subtask of a collapsed parent", () => {
    const folded = create(TaskSchema, { ...p, collapsed: true });
    expect(keyboardDrop(visible([folded, s1, s2, q]), "S1", "down", viewDay)).toBeNull();
  });

  it("reorders subtasks under a done parent", () => {
    const d = task("D", "1", 0, true);
    const [d1, d2] = [sub("D1", "1", "D", 0, true), sub("D2", "2", "D", 0, true)];
    expect(step([d, d1, d2, q], "D1", "down", true)).toEqual(["D", ">D2", ">D1", "Q"]);
  });

  it("reorders the subtasks of a carried-over parent on its day", () => {
    const x = task("X", "1", -1);
    const [x1, x2] = [sub("X1", "1", "X", -1), sub("X2", "2", "X", -1)];
    expect(step([x, x1, x2, p], "X2", "up")).toEqual(["X@-1", ">X2@-1", ">X1@-1", "P"]);
  });

  it("moves a parent with its subtasks past whole blocks", () => {
    // AC-29
    const all = [p, s1, s2, q, q1, r];
    expect(keyboardDrop(visible(all), "P", "down", viewDay)).toEqual({ above: "Q", below: "R" });
    expect(step(all, "P", "down")).toEqual(["Q", ">Q1", "P", ">S1", ">S2", "R"]);
    expect(step(all, "Q", "up")).toEqual(["Q", ">Q1", "P", ">S1", ">S2", "R"]);
    expect(step(all, "R", "up")).toEqual(["P", ">S1", ">S2", "R", "Q", ">Q1"]);
    expect(step(all, "Q", "down")).toEqual(["P", ">S1", ">S2", "R", "Q", ">Q1"]);
    expect(keyboardDrop(visible(all), "P", "up", viewDay)).toBeNull();
    expect(keyboardDrop(visible(all), "R", "down", viewDay)).toBeNull();
    // Collapsed, the block is one row as well.
    const folded = create(TaskSchema, { ...p, collapsed: true });
    expect(step([folded, s1, s2, q, r], "P", "down")).toEqual(["Q", "P", ">S1", ">S2", "R"]);
  });

  it("carries a carried-over parent's subtasks into the viewed day", () => {
    // AC-15 with a block: the parent adopts the day, first, and its subtasks follow.
    const x = task("X", "1", -1);
    const [x1] = [sub("X1", "1", "X", -1)];
    expect(step([x, x1, p, s1], "X", "down")).toEqual(["X", ">X1", "P", ">S1"]);
    // The first block of the day under a carried-over block is already first.
    expect(step([x, x1, p, s1], "P", "up")).toBeNull();
  });
});

describe("dragDrop over a tree", () => {
  const opts = { showCompleted: false, keep: new Set<string>(), query: "" };
  const visible = (all: Task[], done = false) =>
    rows(sorted(all.filter((t) => !t.parentId)), kids(all), { ...opts, showCompleted: done });
  /** Whether `id` may land under a parent in `all` (mayNest, as TaskList asks it). */
  const nestable = (all: Task[], id: string) => (parent: string) => {
    const find = (x: string) => all.find((t) => t.id === x);
    return mayNest(find(id)!, find(parent), kids(all)(id).length > 0);
  };
  /** The drop of `id` over `target`'s `edge`, the tree it lands in and its indicator. */
  const drag = (all: Task[], id: string, target: string, edge: "top" | "bottom" | "child") => {
    const point = dragDrop(visible(all), id, { type: "row", id: target, edge }, nestable(all, id));
    return point && { tree: landTree(all, id, point.drop), line: point.line };
  };

  const a = task("A", "1");
  const b = task("B", "2");
  const p = task("P", "3");
  const [s1, s2] = [sub("S1", "1", "P"), sub("S2", "2", "P")];
  const q = task("Q", "4");

  it("nests a task on a top-level row's make-child zone and un-nests it into a gap", () => {
    // AC-30
    const nested = drag([a, b], "B", "A", "child");
    expect(nested).toEqual({ tree: ["A", ">B"], line: { id: "A", edge: "child" } });
    const b1 = sub("B", "1", "A");
    expect(drag([a, b1, q], "B", "Q", "top")).toEqual({
      tree: ["A", "B", "Q"],
      line: { id: "Q", edge: "top" },
    });
    expect(drag([a, b1, q], "B", "Q", "bottom")?.tree).toEqual(["A", "Q", "B"]);
  });

  it("lands as the last subtask behind the shown ones", () => {
    const all = [a, b, p, s1, s2, q];
    expect(drag(all, "A", "P", "child")?.tree).toEqual(["B", "P", ">S1", ">S2", ">A", "Q"]);
    // A subtask on its own parent's zone goes last.
    expect(drag(all, "S1", "P", "child")?.tree).toEqual(["A", "B", "P", ">S2", ">S1", "Q"]);
  });

  it("reads a subtask row's edges as gaps between its siblings", () => {
    const all = [a, p, s1, s2, q];
    expect(drag(all, "A", "S1", "bottom")).toEqual({
      tree: ["P", ">S1", ">A", ">S2", "Q"],
      line: { id: "S1", edge: "bottom" },
    });
    expect(drag(all, "Q", "S1", "top")?.tree).toEqual(["A", "P", ">Q", ">S1", ">S2"]);
    expect(drag(all, "S2", "S1", "top")?.tree).toEqual(["A", "P", ">S2", ">S1", "Q"]);
    // Already there.
    expect(drag(all, "S1", "S2", "top")?.tree).toBeNull();
  });

  it("reads a shown parent's bottom edge as the gap before its first subtask", () => {
    const all = [a, p, s1, s2, q];
    expect(drag(all, "A", "P", "bottom")).toEqual({
      tree: ["P", ">A", ">S1", ">S2", "Q"],
      line: { id: "S1", edge: "top" },
    });
    // The only shown subtask dragged: the gap below its parent is a top-level one.
    expect(drag([p, s1, q], "S1", "P", "bottom")).toEqual({
      tree: ["P", "S1", "Q"],
      line: { id: "P", edge: "bottom" },
    });
    // Collapsed, the parent's bottom edge is the gap after it.
    const folded = create(TaskSchema, { ...p, collapsed: true });
    expect(drag([a, folded, s1, s2, q], "A", "P", "bottom")?.tree).toEqual([
      "P",
      ">S1",
      ">S2",
      "A",
      "Q",
    ]);
  });

  it("offers a task with subtasks no make-child zone or subtask gap", () => {
    // AC-30
    const r = task("R", "5");
    const [r1] = [sub("R1", "1", "R")];
    const all = [a, p, s1, s2, q, r, r1];
    expect(drag(all, "R", "A", "child")).toBeNull();
    expect(drag(all, "R", "S1", "top")).toBeNull();
    expect(drag(all, "R", "S2", "bottom")).toBeNull();
    // Hidden (done) subtasks count.
    const hidden = sub("R1", "1", "R", 0, true);
    expect(drag([a, r, hidden], "R", "A", "child")).toBeNull();
    // A shown parent's bottom edge is the end of its block, drawn on its last subtask.
    expect(drag(all, "R", "P", "bottom")).toEqual({
      tree: ["A", "P", ">S1", ">S2", "R", ">R1", "Q"],
      line: { id: "S2", edge: "after" },
    });
    expect(drag(all, "R", "A", "top")?.tree).toEqual(["R", ">R1", "A", "P", ">S1", ">S2", "Q"]);
  });

  it("never nests under a done parent", () => {
    const d = task("D", "3", 0, true);
    const [d1] = [sub("D1", "1", "D", 0, true)];
    const all = [a, d, d1, q];
    const point = (target: string, edge: "top" | "bottom" | "child") =>
      dragDrop(visible(all, true), "A", { type: "row", id: target, edge }, nestable(all, "A"));
    expect(point("D", "child")).toBeNull();
    expect(point("D1", "top")).toBeNull();
    expect(point("D", "bottom")).toEqual({
      drop: { above: "D", below: "Q", parent: "" },
      line: { id: "D1", edge: "after" },
    });
  });

  it("reorders a subtask among its siblings under a done parent", () => {
    // settled [build]: the done-parent check applies only when a move changes the parent.
    const d = task("D", "3", 0, true);
    const [d1, d2] = [sub("D1", "1", "D", 0, true), sub("D2", "2", "D", 0, true)];
    const all = [a, d, d1, d2, q];
    const point = (id: string, target: string, edge: "top" | "bottom" | "child") => {
      const at = dragDrop(
        visible(all, true),
        id,
        { type: "row", id: target, edge },
        nestable(all, id),
      );
      return at && { tree: landTree(all, id, at.drop), line: at.line };
    };
    expect(point("D2", "D1", "top")).toEqual({
      tree: ["A", "D", ">D2", ">D1", "Q"],
      line: { id: "D1", edge: "top" },
    });
    expect(point("D1", "D2", "bottom")?.tree).toEqual(["A", "D", ">D2", ">D1", "Q"]);
    expect(point("D2", "D", "bottom")?.tree).toEqual(["A", "D", ">D2", ">D1", "Q"]);
    expect(point("D1", "D", "child")?.tree).toEqual(["A", "D", ">D2", ">D1", "Q"]);
    // Another task still can't nest there, nor a subtask of another parent.
    const p1 = sub("P1", "1", "P");
    const more = [...all, p, p1];
    const nest = (id: string, target: string, edge: "top" | "bottom" | "child") =>
      dragDrop(visible(more, true), id, { type: "row", id: target, edge }, nestable(more, id));
    expect(nest("A", "D1", "bottom")).toBeNull();
    expect(nest("P1", "D2", "top")).toBeNull();
    expect(nest("P1", "D", "child")).toBeNull();
  });

  it("finds nothing over a row that isn't shown or the task itself", () => {
    const all = [a, b];
    expect(drag(all, "A", "A", "top")).toBeNull();
    expect(drag(all, "A", "gone", "top")).toBeNull();
    // A subtask row has no make-child zone.
    expect(drag([a, p, s1], "A", "S1", "child")).toBeNull();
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
    expect(target).toEqual({
      day: viewDay,
      after: undefined,
      before: undefined,
      rank: "V",
      parent: "",
    });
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
    expect(
      planMove([x, y, a, b], "X", { above: "Y" }, viewDay, byDay([x, y, a, b]), noKids)?.day,
    ).toEqual(on(-1));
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
      parent: "",
    });
  });

  it("returns null when the task is already last on the day", () => {
    expect(planAppend("B", viewDay, byDay([a, b]))).toBeNull();
  });
});

/** A visible row of the shared fixtures' row-reading cases. */
interface RowFixture {
  id: string;
  day?: number;
  parent?: string;
  done?: boolean;
  pinned?: boolean;
}

/** A keyboardDrop case of the shared fixtures. */
interface StepCase {
  name: string;
  rows: RowFixture[];
  move: string;
  up: boolean;
  want: Drop | null;
}

/** A dragDrop case of the shared fixtures. */
interface DragCase {
  name: string;
  rows: RowFixture[];
  move: string;
  row: string;
  edge: "top" | "bottom" | "child";
  want: { drop: Drop; line: { id: string; edge: string } } | null;
}

/** The fixture rows as tree rows, with mayNest over them (pinned = has subtasks or repeats). */
function fixtureRows(fs: RowFixture[]) {
  const ts = fs.map((f) =>
    f.parent ? sub(f.id, "1", f.parent, f.day ?? 0, f.done) : task(f.id, "1", f.day ?? 0, f.done),
  );
  const visible: Row[] = ts.map((t) => ({ task: t, depth: t.parentId ? 1 : 0, context: false }));
  const nestable = (id: string) => (parent: string) =>
    mayNest(
      ts.find((t) => t.id === id)!,
      ts.find((t) => t.id === parent),
      !!fs.find((f) => f.id === id)?.pinned,
    );
  return { visible, nestable };
}

/** A case of the shared drop fixtures (test/fixtures/drops.json, ADR 0043). */
interface DropCase {
  name: string;
  coreOnly?: boolean;
  /** The viewed day's offset (default 0). */
  day?: number;
  tasks: {
    id: string;
    rank: string;
    day?: number;
    done?: boolean;
    completed?: number;
    parent?: string;
  }[];
  move: string;
  drop: Drop;
  want: string[] | "noop" | "refused";
}

describe("shared drop fixtures (the core's DropTask reads them too)", () => {
  const {
    planMove: cases,
    planCellDrop: cellCases,
    planAppend: appendCases,
    keyboardDrop: steps,
    dragDrop: drags,
  } = JSON.parse(
    // Vitest runs from ui/.
    readFileSync(resolve(process.cwd(), "../test/fixtures/drops.json"), "utf8"),
  ) as {
    planMove: DropCase[];
    planCellDrop: DropCase[];
    planAppend: DropCase[];
    keyboardDrop: StepCase[];
    dragDrop: DragCase[];
  };

  /** A case's tasks, and the view of its day (offset 0 is today: carry-over shows only there). */
  const setup = (c: DropCase) => {
    const all = c.tasks.map((f) =>
      f.parent
        ? sub(f.id, f.rank, f.parent, f.day ?? 0, f.done)
        : task(f.id, f.rank, f.day ?? 0, f.done),
    );
    const v = c.day ?? 0;
    const shown = c.tasks.filter((f) => {
      if (f.parent) return false;
      const day = f.day ?? 0;
      const completed = f.done ? (f.completed ?? day) : undefined;
      if (v === 0) return f.done ? day === 0 || completed === 0 : day <= 0;
      return day === v || completed === v;
    });
    const view = sorted(all.filter((t) => shown.some((f) => f.id === t.id)));
    return { all, view, cellDay: on(v) };
  };
  /** The tree after target moves c.move (its subtasks follow its day), or null for none. */
  const applied = (c: DropCase, all: Task[], target: MoveTarget | null) => {
    if (c.want === "noop" || c.want === "refused") {
      expect(target === null || target.rank === "").toBe(true);
      return;
    }
    expect(target).not.toBeNull();
    const { rank, day, parent } = target!;
    expect(rank).not.toBe("");
    const moved = all.map((t) =>
      t.id === c.move ? create(TaskSchema, { ...t, day, rank, parentId: parent }) : t,
    );
    const carried = moved.map((t) =>
      t.parentId === c.move ? create(TaskSchema, { ...t, day }) : t,
    );
    expect(tree(carried)).toEqual(c.want);
  };

  it.each(cellCases.filter((c) => !c.coreOnly).map((c) => [c.name, c] as const))(
    "planCellDrop: %s",
    (_, c) => {
      const { all, view, cellDay } = setup(c);
      const source = all.find((t) => t.id === c.move)!;
      const top = source.parentId ? all.find((t) => t.id === source.parentId)! : source;
      expect(view.map((t) => t.id)).not.toContain(top.id); // a cell drop: the view doesn't show it
      applied(c, all, planCellDrop(source, c.drop, cellDay, view, byDay(all)));
    },
  );

  it.each(appendCases.filter((c) => !c.coreOnly).map((c) => [c.name, c] as const))(
    "planAppend: %s",
    (_, c) => {
      const { all, cellDay } = setup(c);
      applied(c, all, planAppend(c.move, cellDay, byDay(all)));
    },
  );

  it.each(cases.filter((c) => !c.coreOnly).map((c) => [c.name, c] as const))("%s", (_, c) => {
    const all = c.tasks.map((f) =>
      f.parent
        ? sub(f.id, f.rank, f.parent, f.day ?? 0, f.done)
        : task(f.id, f.rank, f.day ?? 0, f.done),
    );
    // The view of the viewed day (TaskStore #topOf): its own tasks, the unfinished ones of
    // earlier days and the ones completed on it.
    const shown = c.tasks.filter((f) => {
      if (f.parent) return false;
      const day = f.day ?? 0;
      return f.done ? day === 0 || (f.completed ?? day) === 0 : day <= 0;
    });
    const view = sorted(all.filter((t) => shown.some((f) => f.id === t.id)));
    const target = planMove(view, c.move, c.drop, viewDay, byDay(all), kids(all));
    if (c.want === "noop" || c.want === "refused") {
      expect(target === null || target.rank === "").toBe(true);
      return;
    }
    expect(target).not.toBeNull();
    const { rank, day, parent } = target!;
    expect(rank).not.toBe("");
    const moved = all.map((t) =>
      t.id === c.move ? create(TaskSchema, { ...t, day, rank, parentId: parent }) : t,
    );
    const carried = moved.map((t) =>
      t.parentId === c.move ? create(TaskSchema, { ...t, day }) : t,
    );
    expect(tree(carried)).toEqual(c.want);
  });

  it.each(steps.map((c) => [c.name, c] as const))("keyboardDrop: %s", (_, c) => {
    const { visible } = fixtureRows(c.rows);
    expect(keyboardDrop(visible, c.move, c.up ? "up" : "down", viewDay)).toEqual(c.want);
  });

  it.each(drags.map((c) => [c.name, c] as const))("dragDrop: %s", (_, c) => {
    const { visible, nestable } = fixtureRows(c.rows);
    const read = dragDrop(
      visible,
      c.move,
      { type: "row", id: c.row, edge: c.edge },
      nestable(c.move),
    );
    expect(read).toEqual(c.want);
  });
});

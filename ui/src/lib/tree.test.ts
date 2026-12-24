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
import { toPbDate } from "./day";
import {
  blockEnd,
  lineNestTarget,
  mayNest,
  nestTarget,
  progress,
  rows,
  type RowOpts,
} from "./tree";

const today = toPbDate(new Date(2026, 11, 1));
const yesterday = toPbDate(new Date(2026, 10, 30));

type Spec = Partial<
  Pick<Task, "parentId" | "collapsed" | "notes" | "day" | "completedWithParent" | "seriesId">
> & {
  done?: boolean;
};

const task = (id: string, s: Spec = {}): Task =>
  create(TaskSchema, {
    id,
    title: id,
    day: s.day ?? today,
    parentId: s.parentId ?? "",
    collapsed: s.collapsed ?? false,
    notes: s.notes ?? "",
    completedWithParent: s.completedWithParent ?? false,
    seriesId: s.seriesId ?? "",
    phase: s.done ? Phase.DONE : Phase.TODO,
  });

/** The top-level tasks of `all` in order, and a childrenOf over the rest. */
function split(all: Task[]): [Task[], (id: string) => Task[]] {
  return [all.filter((t) => !t.parentId), (id) => all.filter((t) => t.parentId === id)];
}

const opts = (o: Partial<RowOpts> = {}): RowOpts => ({
  showCompleted: false,
  keep: new Set(),
  query: "",
  ...o,
});

/** The rows as "id" (top level) or "  id" (a subtask). */
function shown(all: Task[], o: Partial<RowOpts> = {}): string[] {
  const [top, childrenOf] = split(all);
  return rows(top, childrenOf, opts(o)).map((r) => (r.depth ? `  ${r.task.id}` : r.task.id));
}

describe("rows", () => {
  it.each<[string, Task[], Partial<RowOpts>, string[]]>([
    ["no subtasks", [task("A"), task("B")], {}, ["A", "B"]],
    [
      "subtasks right after their parent",
      [task("P"), task("S1", { parentId: "P" }), task("S2", { parentId: "P" }), task("Q")],
      {},
      ["P", "  S1", "  S2", "Q"],
    ],
    [
      "completed subtasks hidden",
      [task("P"), task("S1", { parentId: "P", done: true }), task("S2", { parentId: "P" })],
      {},
      ["P", "  S2"],
    ],
    [
      "completed subtasks shown in place",
      [task("P"), task("S1", { parentId: "P", done: true }), task("S2", { parentId: "P" })],
      { showCompleted: true },
      ["P", "  S1", "  S2"],
    ],
    [
      "the Done filter shows completed rows with show completed off",
      [task("P"), task("S1", { parentId: "P", done: true }), task("D", { done: true })],
      { showDone: true },
      ["P", "  S1", "D"],
    ],
    [
      "every subtask done",
      [
        task("P"),
        task("S1", { parentId: "P", done: true }),
        task("S2", { parentId: "P", done: true }),
      ],
      {},
      ["P"],
    ],
    [
      "a completed parent hides with its block",
      [task("P", { done: true }), task("S1", { parentId: "P", done: true }), task("Q")],
      {},
      ["Q"],
    ],
    [
      "collapsed",
      [task("P", { collapsed: true }), task("S1", { parentId: "P" }), task("Q")],
      {},
      ["P", "Q"],
    ],
    [
      "collapsed with completed shown",
      [task("P", { collapsed: true }), task("S1", { parentId: "P", done: true })],
      { showCompleted: true },
      ["P"],
    ],
    [
      "a carried-over parent keeps its subtasks",
      [task("P", { day: yesterday }), task("S1", { parentId: "P", day: yesterday }), task("Q")],
      {},
      ["P", "  S1", "Q"],
    ],
    [
      "a subtask in its grace period stays",
      [task("P"), task("S1", { parentId: "P", done: true })],
      { keep: new Set(["S1"]) },
      ["P", "  S1"],
    ],
    [
      "a parent in its grace period keeps the subtasks completed with it",
      [
        task("P", { done: true }),
        task("S1", { parentId: "P", done: true }),
        task("S2", { parentId: "P", done: true, completedWithParent: true }),
        task("S3", { parentId: "P", done: true, completedWithParent: true }),
      ],
      { keep: new Set(["P"]) },
      ["P", "  S2", "  S3"],
    ],
    [
      "a parent in its grace period with a subtask in its own",
      [
        task("P", { done: true }),
        task("S1", { parentId: "P", done: true }),
        task("S2", { parentId: "P", done: true, completedWithParent: true }),
      ],
      { keep: new Set(["P", "S1"]) },
      ["P", "  S1", "  S2"],
    ],
    [
      "a query keeps a matching parent with its subtasks",
      [task("Pack"), task("S1", { parentId: "Pack" }), task("Q")],
      { query: "pack" },
      ["Pack", "  S1"],
    ],
    ["a query matches notes", [task("P", { notes: "Boxes" }), task("Q")], { query: "box" }, ["P"]],
    [
      "a query keeps a matching parent collapsed",
      [task("Pack", { collapsed: true }), task("S1", { parentId: "Pack" })],
      { query: "pack" },
      ["Pack"],
    ],
    [
      "a query shows a matching subtask under its parent",
      [task("P"), task("Tag", { parentId: "P" }), task("Notes", { parentId: "P" }), task("Q")],
      { query: "tag" },
      ["P", "  Tag"],
    ],
    [
      "a query matches a subtask's notes",
      [task("P"), task("S1", { parentId: "P", notes: "Boxes" }), task("S2", { parentId: "P" })],
      { query: "box" },
      ["P", "  S1"],
    ],
    [
      "a query finds subtasks of a collapsed parent",
      [
        task("P", { collapsed: true }),
        task("Tag", { parentId: "P" }),
        task("Notes", { parentId: "P" }),
      ],
      { query: "tag" },
      ["P", "  Tag"],
    ],
    [
      "a query skips hidden completed subtasks",
      [task("P"), task("Tag", { parentId: "P", done: true })],
      { query: "tag" },
      [],
    ],
    [
      "a query shows a completed subtask with show completed",
      [task("P"), task("Tag", { parentId: "P", done: true })],
      { query: "tag", showCompleted: true },
      ["P", "  Tag"],
    ],
    [
      "a query skips a hidden completed parent",
      [task("P", { done: true }), task("Tag", { parentId: "P", done: true })],
      { query: "tag" },
      [],
    ],
  ])("%s", (_, all, o, want) => {
    expect(shown(all, o)).toEqual(want);
  });

  it("marks no row as context without a query", () => {
    const [top, childrenOf] = split([task("P"), task("S", { parentId: "P" })]);
    expect(rows(top, childrenOf, opts()).map((r) => r.context)).toEqual([false, false]);
  });

  it("marks a parent shown only for its matching subtasks as context", () => {
    const [top, childrenOf] = split([
      task("Release"),
      task("Tag", { parentId: "Release" }),
      task("Notes", { parentId: "Release" }),
      task("Tagline"),
    ]);
    const context = (query: string) =>
      rows(top, childrenOf, opts({ query })).map((r) => [r.task.id, r.context]);
    expect(context("tag")).toEqual([
      ["Release", true],
      ["Tag", false],
      ["Tagline", false],
    ]);
    expect(context("release")).toEqual([
      ["Release", false],
      ["Tag", false],
      ["Notes", false],
    ]);
  });

  // `also` (the priority filter) narrows the matches like the query: here a task "matches" when
  // its id is in `ids`.
  const only =
    (...ids: string[]) =>
    (t: Task) =>
      ids.includes(t.id);

  it.each<[string, Task[], Partial<RowOpts>, string[]]>([
    [
      "no also, unchanged",
      [task("P"), task("S1", { parentId: "P" }), task("Q")],
      {},
      ["P", "  S1", "Q"],
    ],
    [
      "also keeps only the matching top-level tasks",
      [task("A"), task("B"), task("C")],
      { also: only("A", "C") },
      ["A", "C"],
    ],
    [
      "a context parent with only its matching subtasks",
      [
        task("Release"),
        task("Tag", { parentId: "Release" }),
        task("Notes", { parentId: "Release" }),
      ],
      { also: only("Tag") },
      ["Release", "  Tag"],
    ],
    [
      "a matching parent with all its subtasks",
      [task("Budget"), task("Receipts", { parentId: "Budget" }), task("Q")],
      { also: only("Budget") },
      ["Budget", "  Receipts"],
    ],
    [
      "a collapsed parent shows its matching subtasks",
      [
        task("P", { collapsed: true }),
        task("Tag", { parentId: "P" }),
        task("Notes", { parentId: "P" }),
      ],
      { also: only("Tag") },
      ["P", "  Tag"],
    ],
    [
      "a row must match both the query and also",
      [
        task("deploy api"),
        task("deploy ui"),
        task("lunch"),
        task("P"),
        task("deploy docs", { parentId: "P" }),
        task("deploy web", { parentId: "P" }),
      ],
      { query: "deploy", also: only("deploy api", "lunch", "deploy web") },
      ["deploy api", "P", "  deploy web"],
    ],
    [
      "also doesn't show hidden completed tasks",
      [task("A", { done: true }), task("B")],
      { also: only("A", "B") },
      ["B"],
    ],
  ])("%s", (_, all, o, want) => {
    expect(shown(all, o)).toEqual(want);
  });

  it("marks a parent shown only for subtasks matching also as context", () => {
    const [top, childrenOf] = split([task("P"), task("S", { parentId: "P" })]);
    expect(
      rows(top, childrenOf, opts({ also: only("S") })).map((r) => [r.task.id, r.context]),
    ).toEqual([
      ["P", true],
      ["S", false],
    ]);
  });
});

describe("progress", () => {
  it("is null without subtasks", () => {
    expect(progress([])).toBeNull();
  });

  it("counts every direct subtask, completed ones included", () => {
    const children = [task("S1", { done: true }), task("S2"), task("S3", { done: true })];
    expect(progress(children)).toEqual({ done: 2, total: 3 });
  });
});

describe("nestTarget", () => {
  /**
   * The target of Tab on `id` over the rows of `all` as shown with `o`; a task with subtasks or
   * a series id (standing for an active series) is pinned, as TaskList asks it.
   */
  function target(all: Task[], id: string, o: Partial<RowOpts> = {}): string | null {
    const [top, childrenOf] = split(all);
    const pinned = (t: string) =>
      childrenOf(t).length > 0 || !!all.find((x) => x.id === t)?.seriesId;
    return nestTarget(rows(top, childrenOf, opts(o)), id, pinned);
  }

  it.each<[string, Task[], string, Partial<RowOpts>, string | null]>([
    ["the previous task", [task("A"), task("B")], "B", {}, "A"],
    [
      "past the previous task's subtasks",
      [task("A"), task("S", { parentId: "A" }), task("B")],
      "B",
      {},
      "A",
    ],
    [
      "a collapsed previous task",
      [task("A", { collapsed: true }), task("S", { parentId: "A" }), task("B")],
      "B",
      {},
      "A",
    ],
    [
      "past a hidden completed task",
      [task("A"), task("D", { done: true }), task("B")],
      "B",
      {},
      "A",
    ],
    ["a carried-over previous task", [task("A", { day: yesterday }), task("B")], "B", {}, "A"],
    ["none for the first task", [task("A"), task("B")], "A", {}, null],
    [
      "none when the previous visible task is done",
      [task("A"), task("D", { done: true }), task("B")],
      "B",
      { showCompleted: true },
      null,
    ],
    [
      "none when the previous task is done in its grace period",
      [task("D", { done: true }), task("B")],
      "B",
      { keep: new Set(["D"]) },
      null,
    ],
    ["none for a subtask", [task("A"), task("S", { parentId: "A" })], "S", {}, null],
    [
      "none for a task with subtasks",
      [task("A"), task("B"), task("S", { parentId: "B" })],
      "B",
      {},
      null,
    ],
    [
      "none for a task whose subtasks are all hidden",
      [task("A"), task("B"), task("S", { parentId: "B", done: true })],
      "B",
      {},
      null,
    ],
    ["none for a repeating task", [task("A"), task("B", { seriesId: "s1" })], "B", {}, null],
    ["under a repeating task", [task("A", { seriesId: "s1" }), task("B")], "B", {}, "A"],
    ["none for a task not shown", [task("A"), task("B")], "X", {}, null],
  ])("%s", (_, all, id, o, want) => {
    expect(target(all, id, o)).toBe(want);
  });
});

describe("mayNest", () => {
  const [p, d] = [task("P"), task("D", { done: true })];
  it.each<[string, Task, Task | undefined, boolean, boolean]>([
    ["a top-level task under an open parent", task("A"), p, false, true],
    ["a pinned task (it has subtasks or repeats)", task("A"), p, true, false],
    [
      "a pinned subtask reordered under its own parent",
      task("S", { parentId: "P" }),
      p,
      true,
      true,
    ],
    ["a top-level task under a done parent", task("A"), d, false, false],
    ["a subtask reordered under its own open parent", task("S", { parentId: "P" }), p, false, true],
    [
      "a subtask reordered under its own done parent",
      task("S", { parentId: "D", done: true }),
      d,
      false,
      true,
    ],
    ["a subtask re-parented under a done parent", task("S", { parentId: "P" }), d, false, false],
    ["a task under itself", p, p, false, false],
    ["a task under an unknown parent", task("A"), undefined, false, false],
  ])("%s", (_, source, parent, pinned, want) => {
    expect(mayNest(source, parent, pinned)).toBe(want);
  });
});

describe("lineNestTarget", () => {
  /** The target of Tab on a new-task line drawn below row `at` of `all` as shown with `o`. */
  function target(all: Task[], at: string | undefined, o: Partial<RowOpts> = {}): string | null {
    const [top, childrenOf] = split(all);
    return lineNestTarget(rows(top, childrenOf, opts(o)), at);
  }

  it.each<[string, Task[], string | undefined, Partial<RowOpts>, string | null]>([
    ["the task above", [task("A"), task("B")], "A", {}, "A"],
    ["the last task, for the line at the end", [task("A"), task("B")], "B", {}, "B"],
    ["the parent, below a subtask", [task("A"), task("S", { parentId: "A" })], "S", {}, "A"],
    [
      "a collapsed task above",
      [task("A", { collapsed: true }), task("S", { parentId: "A" })],
      "A",
      {},
      "A",
    ],
    [
      "none when the task above is done",
      [task("A"), task("D", { done: true })],
      "D",
      { showCompleted: true },
      null,
    ],
    ["none with no rows", [], undefined, {}, null],
    ["none below a row not shown", [task("A")], "X", {}, null],
  ])("%s", (_, all, at, o, want) => {
    expect(target(all, at, o)).toBe(want);
  });
});

describe("blockEnd", () => {
  /** The last row of `id`'s block in the rows of `all`. */
  function end(all: Task[], id: string): string | null {
    const [top, childrenOf] = split(all);
    return blockEnd(rows(top, childrenOf, opts()), id);
  }

  it.each<[string, Task[], string, string | null]>([
    ["a task without subtasks", [task("A"), task("B")], "A", "A"],
    [
      "a parent's last subtask",
      [task("P"), task("S1", { parentId: "P" }), task("S2", { parentId: "P" }), task("B")],
      "P",
      "S2",
    ],
    [
      "a collapsed parent",
      [task("P", { collapsed: true }), task("S", { parentId: "P" }), task("B")],
      "P",
      "P",
    ],
    [
      "a parent whose subtasks are hidden",
      [task("P"), task("S", { parentId: "P", done: true }), task("B")],
      "P",
      "P",
    ],
    [
      "a subtask is its own block",
      [task("P"), task("S1", { parentId: "P" }), task("S2", { parentId: "P" })],
      "S1",
      "S1",
    ],
    ["a parent at the end", [task("P"), task("S", { parentId: "P" })], "P", "S"],
    ["none for a row not shown", [task("A")], "X", null],
  ])("%s", (_, all, id, want) => {
    expect(end(all, id)).toBe(want);
  });
});

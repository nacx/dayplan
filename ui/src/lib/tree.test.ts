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
import { progress, rows, type RowOpts } from "./tree";

const today = toPbDate(new Date(2026, 11, 1));
const yesterday = toPbDate(new Date(2026, 10, 30));

type Spec = Partial<Pick<Task, "parentId" | "collapsed" | "notes" | "day">> & { done?: boolean };

const task = (id: string, s: Spec = {}): Task =>
  create(TaskSchema, {
    id,
    title: id,
    day: s.day ?? today,
    parentId: s.parentId ?? "",
    collapsed: s.collapsed ?? false,
    notes: s.notes ?? "",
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
      "a parent in its grace period keeps its block",
      [
        task("P", { done: true }),
        task("S1", { parentId: "P", done: true }),
        task("S2", { parentId: "P", done: true }),
      ],
      { keep: new Set(["P"]) },
      ["P", "  S1", "  S2"],
    ],
    [
      "a query keeps a matching parent with its subtasks",
      [task("Pack"), task("S1", { parentId: "Pack" }), task("Q")],
      { query: "pack" },
      ["Pack", "  S1"],
    ],
    ["a query matches notes", [task("P", { notes: "Boxes" }), task("Q")], { query: "box" }, ["P"]],
  ])("%s", (_, all, o, want) => {
    expect(shown(all, o)).toEqual(want);
  });

  it("marks no row as context", () => {
    const [top, childrenOf] = split([task("P"), task("S", { parentId: "P" })]);
    expect(rows(top, childrenOf, opts()).map((r) => r.context)).toEqual([false, false]);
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

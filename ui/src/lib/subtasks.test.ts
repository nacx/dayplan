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
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { describe, expect, it } from "vitest";
import { Phase, TaskSchema, type Task } from "../gen/dayplan/v1/planner_pb";
import { addDays, dayKey, toPbDate } from "./day";
import { completed, reopened, withPhase } from "./phase";
import { cascade } from "./subtasks";

const today = toPbDate(new Date(2026, 11, 5));
const later = toPbDate(addDays(new Date(2026, 11, 5), 1));
const at = timestampFromDate(new Date(2026, 11, 4));
const now = timestampFromDate(new Date(2026, 11, 5, 10));

const task = (id: string, parentId: string, rank: string) =>
  create(TaskSchema, { id, parentId, rank, title: id, day: today });
const complete = (t: Task, completedWithParent = false): Task => ({
  ...t,
  phase: Phase.DONE,
  completedAt: at,
  completedWithParent,
});

/** treeSeed (internal/core/tree_test.go): P with S1 (open) and S2 (done), T, and Q with R. */
const treeSeed = () => [
  task("P", "", "V"),
  task("S1", "P", "V"),
  complete(task("S2", "P", "l")),
  task("T", "", "l"),
  task("Q", "", "s"),
  task("R", "Q", "V"),
];

/** doneTreeSeed: P done, S1 closed by P's completion (completedWithParent), S2 done before. */
const doneTreeSeed = () =>
  treeSeed().map((t) => (t.id === "P" ? complete(t) : t.id === "S1" ? complete(t, true) : t));

/** treeSeed with S2's flag left by an earlier completion of P. */
const staleFlag = () =>
  treeSeed().map((t) => (t.id === "S2" ? { ...t, completedWithParent: true } : t));

// The direct changes of the core commands, as the store predicts them (phase.ts, domain.Task).
const completeNow = (t: Task): Task => completed(t, now);
const reopenNow = reopened;
const startNow = (t: Task): Task => withPhase(t, Phase.DOING, now);

/** A task's state as TestTreeComplete checks it: phase, flag, and a completion time iff done. */
const state = (t: Task) => {
  const phase = t.phase === Phase.DONE ? "done" : t.phase === Phase.DOING ? "doing" : "todo";
  const flag = t.completedWithParent ? "+with" : "";
  const consistent = (t.phase === Phase.DONE) === !!t.completedAt;
  return `${phase}${flag}${consistent ? "" : "!completedAt"}`;
};

/**
 * Applies one direct change of task `id` (`change`, or removal when undefined) over `seed` and
 * widens it with cascade, as Service.apply does with tree: returns the IDs cascade returned and
 * the view after the whole step.
 */
function run(seed: Task[], id: string, change?: (t: Task) => Task) {
  const view = new Map(seed.map((t) => [t.id, t]));
  const childrenOf = (p: string) =>
    [...view.values()].filter((t) => t.parentId === p).sort((a, b) => (a.rank < b.rank ? -1 : 1));
  const before = view.get(id)!;
  const after = change?.(before);
  const more = cascade(before, after, childrenOf, (i) => view.get(i), now);
  const next = new Map(view);
  if (after) next.set(id, after);
  else next.delete(id);
  for (const t of more) {
    if (after) next.set(t.id, t);
    else next.delete(t.id);
  }
  return { ids: [id, ...more.map((t) => t.id)].sort(), view: next };
}

describe("cascade", () => {
  // The rows of TestTreeComplete (internal/core/tree_test.go): the states after the command and
  // the tasks in its Change.Upserted.
  const tests: {
    name: string;
    seed: Task[];
    id: string;
    change: (t: Task) => Task;
    want: Record<string, string>;
    upserted: string[];
  }[] = [
    {
      name: "complete a parent closes its open subtasks",
      seed: treeSeed(),
      id: "P",
      change: completeNow,
      want: { P: "done", S1: "done+with", S2: "done" },
      upserted: ["P", "S1"],
    },
    {
      name: "complete a parent clears a stale flag",
      seed: staleFlag(),
      id: "P",
      change: completeNow,
      want: { P: "done", S1: "done+with", S2: "done" },
      upserted: ["P", "S1", "S2"],
    },
    {
      name: "reopen a parent reopens what it closed",
      seed: doneTreeSeed(),
      id: "P",
      change: reopenNow,
      want: { P: "todo", S1: "todo", S2: "done" },
      upserted: ["P", "S1"],
    },
    {
      name: "start a done parent reopens what it closed",
      seed: doneTreeSeed(),
      id: "P",
      change: startNow,
      want: { P: "doing", S1: "todo", S2: "done" },
      upserted: ["P", "S1"],
    },
    {
      name: "reopen a subtask reopens its parent only",
      seed: doneTreeSeed(),
      id: "S2",
      change: reopenNow,
      want: { P: "todo", S1: "done+with", S2: "todo" },
      upserted: ["P", "S2"],
    },
    {
      name: "reopen a subtask closed by its parent",
      seed: doneTreeSeed(),
      id: "S1",
      change: reopenNow,
      want: { P: "todo", S1: "todo", S2: "done" },
      upserted: ["P", "S1"],
    },
    {
      name: "start a done subtask reopens its parent",
      seed: doneTreeSeed(),
      id: "S2",
      change: startNow,
      want: { P: "todo", S1: "done+with", S2: "doing" },
      upserted: ["P", "S2"],
    },
    {
      name: "start an open subtask leaves the parent",
      seed: treeSeed(),
      id: "S1",
      change: startNow,
      want: { P: "todo", S1: "doing", S2: "done" },
      upserted: ["S1"],
    },
    {
      name: "complete the last open subtask leaves the parent open",
      seed: treeSeed(),
      id: "S1",
      change: completeNow,
      want: { P: "todo", S1: "done", S2: "done" },
      upserted: ["S1"],
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const { ids, view } = run(tt.seed, tt.id, tt.change);
      const got = Object.fromEntries(Object.keys(tt.want).map((id) => [id, state(view.get(id)!)]));
      expect(got).toEqual(tt.want);
      expect(ids).toEqual(tt.upserted.sort());
      // Q's subtree is never touched.
      expect(view.get("R")).toBe(tt.seed.find((t) => t.id === "R"));
    });
  }

  it("reopen a parent restores each subtask it closed to its status and note", () => {
    // TestTreeReopenRestores: complete P (S1 Blocked with a note), then reopen it.
    const seed = treeSeed().map((t) =>
      t.id === "S1" ? { ...t, phase: Phase.BLOCKED, statusNote: "Legal sign-off" } : t,
    );
    const done = run(seed, "P", completeNow).view;
    expect(done.get("S1")).toMatchObject({
      phase: Phase.DONE,
      reopenPhase: Phase.BLOCKED,
      statusNote: "Legal sign-off",
      completedWithParent: true,
    });
    const { view } = run([...done.values()], "P", reopenNow);
    expect(view.get("S1")).toMatchObject({
      phase: Phase.BLOCKED,
      reopenPhase: Phase.UNSPECIFIED,
      statusNote: "Legal sign-off",
      completedWithParent: false,
    });
    expect(view.get("P")?.phase).toBe(Phase.TODO);
  });

  it("removes a deleted parent's subtree, and only the subtask when one is deleted", () => {
    // TestTreeDelete
    const parent = run(treeSeed(), "P");
    expect(parent.ids).toEqual(["P", "S1", "S2"]);
    expect([...parent.view.keys()].sort()).toEqual(["Q", "R", "T"]);
    const sub = run(treeSeed(), "R");
    expect(sub.ids).toEqual(["R"]);
    expect([...sub.view.keys()].sort()).toEqual(["P", "Q", "S1", "S2", "T"]);
  });

  it("carries the subtasks of a parent moved to another day, keeping rank and phase", () => {
    // TestTreeMoveCarriesChildren
    const seed = treeSeed();
    const { ids, view } = run(seed, "P", (t) => ({ ...t, day: later }));
    expect(ids).toEqual(["P", "S1", "S2"]);
    for (const id of ["S1", "S2"]) {
      const b = seed.find((t) => t.id === id)!;
      expect(dayKey(view.get(id)!.day)).toBe(dayKey(later));
      expect([view.get(id)!.rank, view.get(id)!.phase]).toEqual([b.rank, b.phase]);
    }
    expect(run(seed, "P", (t) => ({ ...t, rank: "a" })).ids).toEqual(["P"]); // same day
  });

  it("changes nothing for a new task, or one nested or un-nested", () => {
    const seed = treeSeed();
    const view = new Map(seed.map((t) => [t.id, t]));
    const none = () => [];
    expect(cascade(undefined, task("N", "", "x"), none, (i) => view.get(i), now)).toEqual([]);
    expect(run(seed, "T", (t) => ({ ...t, parentId: "Q", rank: "x" })).ids).toEqual(["T"]);
    expect(run(seed, "R", (t) => ({ ...t, parentId: "", rank: "t" })).ids).toEqual(["R"]);
  });
});

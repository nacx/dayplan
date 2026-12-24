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
import { Phase, Priority, TaskSchema, type Task } from "../gen/dayplan/v1/planner_pb";
import fixture from "../../../test/fixtures/filters.json";
import { filterCounts, filterMatches, statusMatches, type FilterSel } from "./filter-rules";
import { rows } from "./tree";
import type { StatusKey } from "./status";

const task = (id: string, priority: Priority, phase: Phase, parentId = "") =>
  create(TaskSchema, { id, priority, phase, parentId });
const sel = (priorities: Priority[] = [], statuses: StatusKey[] = []): FilterSel => ({
  priorities: new Set(priorities),
  statuses: new Set(statuses),
});
const none = () => false;

describe("statusMatches", () => {
  it("matches a task's own status, To do for an unspecified phase", () => {
    expect(statusMatches(task("a", 0, Phase.NEEDS_FOLLOW_UP), "followup", none)).toBe(true);
    expect(statusMatches(task("a", 0, Phase.NEEDS_FOLLOW_UP), "todo", none)).toBe(false);
    expect(statusMatches(task("a", 0, Phase.UNSPECIFIED), "todo", none)).toBe(true);
  });

  it("matches Blocked for a Blocked status and for an open link-blocked task", () => {
    const linked = task("b", 0, Phase.TODO);
    expect(statusMatches(task("a", 0, Phase.BLOCKED), "blocked", none)).toBe(true);
    expect(statusMatches(linked, "blocked", () => true)).toBe(true);
    expect(statusMatches(linked, "todo", () => true)).toBe(true);
    expect(statusMatches(linked, "blocked", none)).toBe(false);
  });

  it("matches Done only for done tasks, and a done task nothing else", () => {
    const done = task("d", 0, Phase.DONE);
    expect(statusMatches(done, "done", none)).toBe(true);
    expect(statusMatches(done, "blocked", () => true)).toBe(false);
    expect(statusMatches(done, "todo", none)).toBe(false);
    expect(statusMatches(task("a", 0, Phase.TODO), "done", none)).toBe(false);
  });
});

describe("filterMatches", () => {
  const high = task("h", Priority.HIGH, Phase.NEEDS_FOLLOW_UP);
  const low = task("l", Priority.LOW, Phase.TODO);
  it.each([
    { name: "nothing selected passes", f: sel(), want: [true, true] },
    { name: "one priority", f: sel([Priority.HIGH]), want: [true, false] },
    { name: "OR within a dimension", f: sel([Priority.HIGH, Priority.LOW]), want: [true, true] },
    { name: "one status", f: sel([], ["todo"]), want: [false, true] },
    { name: "AND across", f: sel([Priority.LOW], ["followup"]), want: [false, false] },
    { name: "both match", f: sel([Priority.HIGH], ["followup", "todo"]), want: [true, false] },
  ])("$name", ({ f, want }) => {
    expect([high, low].map((t) => filterMatches(t, f, none))).toEqual(want);
  });
});

describe("filterCounts", () => {
  const tasks = [
    task("b1", Priority.HIGH, Phase.BLOCKED),
    task("b2", Priority.LOW, Phase.BLOCKED),
    task("t1", Priority.HIGH, Phase.TODO),
    task("d1", Priority.HIGH, Phase.DONE),
  ];

  // AC-7: each dimension applies only the other's selection; done tasks count only for Done.
  it("counts open tasks per option, and done ones under Done", () => {
    expect(filterCounts(tasks, sel(), none)).toEqual({
      priority: { high: 2, medium: 0, low: 1, none: 0 },
      status: { todo: 1, doing: 0, feedback: 0, review: 0, followup: 0, blocked: 2, done: 1 },
    });
  });

  it("applies the status selection to the priority counts, not to its own", () => {
    const c = filterCounts(tasks, sel([], ["blocked"]), none);
    expect(c.priority).toEqual({ high: 1, medium: 0, low: 1, none: 0 });
    expect(c.status.blocked).toBe(2);
    expect(c.status.todo).toBe(1);
  });

  it("applies the priority selection to the status counts", () => {
    const c = filterCounts(tasks, sel([Priority.LOW]), none);
    expect(c.status.blocked).toBe(1);
    expect(c.status.todo).toBe(0);
    expect(c.priority.high).toBe(2);
  });

  it("counts done tasks under their priority while Done is selected", () => {
    expect(filterCounts(tasks, sel([], ["done"]), none).priority.high).toBe(1);
  });

  it("counts a link-blocked To do task under both To do and Blocked", () => {
    const c = filterCounts([task("t", 0, Phase.TODO)], sel(), () => true);
    expect([c.status.todo, c.status.blocked]).toEqual([1, 1]);
  });
});

// The shared cases (test/fixtures/filters.json), also read by Android's FiltersTest.
type Case = {
  name: string;
  tasks: { id: string; priority: string; phase: string; linkBlocked?: boolean; parent?: string }[];
  priorities: string[];
  statuses: StatusKey[];
  showCompleted?: boolean;
  expectShown?: string[];
  expectContext?: string[];
  expectCounts?: { priority: Record<string, number>; status: Record<string, number> };
};
const prio = (name: string) => Priority[name.replace("PRIORITY_", "") as keyof typeof Priority];
const phase = (name: string) => Phase[name.replace("PHASE_", "") as keyof typeof Phase];
const all = (fixture as unknown as { cases: Case[] }).cases;
const cases = all.filter((c) => c.expectCounts);
const shownCases = all.filter((c) => c.expectShown);

describe.runIf(cases.length > 0)("filters.json counts", () => {
  it.each(cases)("$name", (c) => {
    const all = c.tasks.map((t) => task(t.id, prio(t.priority), phase(t.phase), t.parent ?? ""));
    const linked = new Set(c.tasks.filter((t) => t.linkBlocked).map((t) => t.id));
    const top = all.filter((t) => !t.parentId);
    const got = filterCounts(top, sel(c.priorities.map(prio), c.statuses), (t: Task) =>
      linked.has(t.id),
    );
    expect(got).toEqual({
      priority: { high: 0, medium: 0, low: 0, none: 0, ...c.expectCounts!.priority },
      status: {
        ...{ todo: 0, doing: 0, feedback: 0, review: 0, followup: 0, blocked: 0, done: 0 },
        ...c.expectCounts!.status,
      },
    });
  });
});

// The same cases through the list's row builder (tree.ts rows, as TaskStore.rows calls it).
describe.runIf(shownCases.length > 0)("filters.json rows", () => {
  it.each(shownCases)("$name", (c) => {
    const tasks = c.tasks.map((t) => task(t.id, prio(t.priority), phase(t.phase), t.parent ?? ""));
    const linked = new Set(c.tasks.filter((t) => t.linkBlocked).map((t) => t.id));
    const blocked = (t: Task) => linked.has(t.id);
    const f = sel(c.priorities.map(prio), c.statuses);
    const got = rows(
      tasks.filter((t) => !t.parentId),
      (id) => tasks.filter((t) => t.parentId === id),
      {
        showCompleted: !!c.showCompleted,
        keep: new Set(),
        query: "",
        also: (t) => filterMatches(t, f, blocked),
        showDone: f.statuses.has("done"),
      },
    );
    expect(got.map((r) => r.task.id)).toEqual(c.expectShown);
    expect(got.filter((r) => r.context).map((r) => r.task.id)).toEqual(c.expectContext ?? []);
  });
});

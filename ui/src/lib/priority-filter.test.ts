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
import { describe, expect, it, vi } from "vitest";
import { Priority, TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { Grace } from "./grace.svelte";
import { PriorityFilter } from "./priority-filter.svelte";

const task = (id: string, priority: Priority) => create(TaskSchema, { id, title: id, priority });
const NONE = new Set<string>();

describe("PriorityFilter", () => {
  it("starts off and matches every task", () => {
    const prio = new PriorityFilter();
    expect(prio.level).toBeNull();
    expect(prio.matches(task("a", Priority.HIGH), NONE)).toBe(true);
    expect(prio.matches(task("b", Priority.UNSPECIFIED), NONE)).toBe(true);
  });

  it("toggles a level on, off with the same level, and replaces it with another", () => {
    const prio = new PriorityFilter();
    prio.toggle(Priority.HIGH);
    expect(prio.level).toBe(Priority.HIGH);
    prio.toggle(Priority.MEDIUM);
    expect(prio.level).toBe(Priority.MEDIUM);
    prio.toggle(Priority.MEDIUM);
    expect(prio.level).toBeNull();
  });

  it("selects none (UNSPECIFIED) as a level of its own", () => {
    const prio = new PriorityFilter();
    prio.toggle(Priority.UNSPECIFIED);
    expect(prio.level).toBe(Priority.UNSPECIFIED);
    expect(prio.matches(task("a", Priority.UNSPECIFIED), NONE)).toBe(true);
    expect(prio.matches(task("b", Priority.LOW), NONE)).toBe(false);
    prio.toggle(Priority.UNSPECIFIED);
    expect(prio.level).toBeNull();
  });

  it("clears the level", () => {
    const prio = new PriorityFilter();
    prio.toggle(Priority.LOW);
    prio.clear();
    expect(prio.level).toBeNull();
  });

  it.each([
    ["the level", Priority.HIGH, false, true],
    ["another level", Priority.LOW, false, false],
    ["none", Priority.UNSPECIFIED, false, false],
    ["another level kept", Priority.LOW, true, true],
  ])("with high active, matches a task of %s: keep %s", (_, p, kept, want) => {
    const prio = new PriorityFilter();
    prio.toggle(Priority.HIGH);
    const keep = new Set(kept ? ["a"] : []);
    expect(prio.matches(task("a", p), keep)).toBe(want);
  });

  it("is an arrow, so it can be passed around", () => {
    const prio = new PriorityFilter();
    prio.toggle(Priority.MEDIUM);
    const { matches } = prio;
    const tasks = [task("a", Priority.MEDIUM), task("b", Priority.HIGH)];
    expect(tasks.filter((t) => matches(t, NONE)).map((t) => t.id)).toEqual(["a"]);
  });

  it("leaves: only with a level active and another priority", () => {
    const prio = new PriorityFilter();
    expect(prio.leaves(task("a", Priority.LOW))).toBe(false);
    prio.toggle(Priority.HIGH);
    expect(prio.leaves(task("a", Priority.LOW))).toBe(true);
    expect(prio.leaves(task("b", Priority.HIGH))).toBe(false);
  });

  it("calls onchange on every level change, and clear only when it was on", () => {
    const onchange = vi.fn();
    const prio = new PriorityFilter(onchange);
    prio.clear();
    expect(onchange).not.toHaveBeenCalled();
    prio.toggle(Priority.HIGH);
    prio.toggle(Priority.LOW);
    prio.toggle(Priority.LOW);
    expect(onchange).toHaveBeenCalledTimes(3);
    prio.toggle(Priority.HIGH);
    prio.clear();
    expect(onchange).toHaveBeenCalledTimes(5);
  });

  it("a level change ends the re-prioritise grace periods, as App wires it", () => {
    vi.useFakeTimers();
    try {
      const prioGrace = new Grace();
      const prio = new PriorityFilter(() => prioGrace.clear());
      const onhide = vi.fn();
      prio.toggle(Priority.HIGH);
      prioGrace.start("a", onhide);
      prio.toggle(Priority.LOW);
      expect(prioGrace.leaving.size).toBe(0);
      vi.advanceTimersByTime(1_000);
      expect(onhide).not.toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });
});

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
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Phase, Priority, TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { Grace } from "./grace.svelte";
import { TaskFilters } from "./task-filters.svelte";

const task = (id: string, priority: Priority, phase = Phase.TODO) =>
  create(TaskSchema, { id, priority, phase });
const none = () => false;

describe("TaskFilters", () => {
  it("toggles values in and out of each dimension (multi-select)", () => {
    const f = new TaskFilters(new Grace());
    expect(f.active).toBe(false);
    f.togglePriority(Priority.HIGH);
    f.togglePriority(Priority.MEDIUM);
    f.toggleStatus("blocked");
    expect([...f.priorities]).toEqual([Priority.HIGH, Priority.MEDIUM]);
    expect([...f.statuses]).toEqual(["blocked"]);
    f.togglePriority(Priority.HIGH);
    expect([...f.priorities]).toEqual([Priority.MEDIUM]);
    expect(f.active).toBe(true);
  });

  it("clears both dimensions", () => {
    const f = new TaskFilters(new Grace());
    f.togglePriority(Priority.LOW);
    f.toggleStatus("done");
    expect(f.showsDone).toBe(true);
    f.clear();
    expect(f.active).toBe(false);
    expect(f.showsDone).toBe(false);
  });

  it("keys the selection stably, whatever the toggle order", () => {
    const a = new TaskFilters(new Grace());
    const b = new TaskFilters(new Grace());
    a.togglePriority(Priority.HIGH);
    a.toggleStatus("todo");
    a.togglePriority(Priority.LOW);
    b.togglePriority(Priority.LOW);
    b.toggleStatus("todo");
    b.togglePriority(Priority.HIGH);
    expect(a.selectionKey).toBe(b.selectionKey);
    expect(a.selectionKey).not.toBe(new TaskFilters(new Grace()).selectionKey);
  });

  it("shows matches, the filter grace and tasks added while filtered", () => {
    const f = new TaskFilters(new Grace());
    f.togglePriority(Priority.HIGH);
    expect(f.shows(task("h", Priority.HIGH), none)).toBe(true);
    expect(f.shows(task("l", Priority.LOW), none)).toBe(false);
    f.grace.start("l");
    expect(f.shows(task("l", Priority.LOW), none)).toBe(true);
    f.noteAdded("n");
    expect(f.shows(task("n", Priority.UNSPECIFIED), none)).toBe(true);
    f.forgetAdded();
    expect(f.shows(task("n", Priority.UNSPECIFIED), none)).toBe(false);
    f.grace.dispose();
  });

  it("forgets the grace and the added tasks when the selection changes", () => {
    const f = new TaskFilters(new Grace());
    f.togglePriority(Priority.HIGH);
    f.grace.start("l");
    f.noteAdded("n");
    f.toggleStatus("todo");
    expect(f.grace.leaving.size).toBe(0);
    expect(f.shows(task("n", Priority.UNSPECIFIED), none)).toBe(false);
  });

  it("notes added tasks only while filtering", () => {
    const f = new TaskFilters(new Grace());
    f.noteAdded("n");
    f.togglePriority(Priority.HIGH);
    expect(f.shows(task("n", Priority.UNSPECIFIED), none)).toBe(false);
  });
});

describe("TaskFilters.track (the match diff)", () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
  afterEach(() => vi.useRealTimers());

  const ids = (...x: string[]) => new Set(x);

  /** Filters with high selected and a baseline of {a, b} seeded on scope "s". */
  function seeded() {
    const f = new TaskFilters(new Grace());
    f.togglePriority(Priority.HIGH);
    const onhide = vi.fn();
    f.track("s", ids("a", "b", "c"), ids("a", "b"), onhide);
    return { f, onhide };
  }

  // AC-10: a row that stops matching stays for the grace, pending until the diff runs.
  it("keeps a row that stopped matching, then hides it after the grace", async () => {
    const { f, onhide } = seeded();
    const a = task("a", Priority.LOW); // re-prioritised out of high
    expect(f.shows(a, none)).toBe(true); // pending: in the baseline, not diffed yet
    f.track("s", ids("a", "b", "c"), ids("b"), onhide);
    expect(f.grace.leaving.has("a")).toBe(true);
    expect(f.shows(a, none)).toBe(true);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).toHaveBeenCalledExactlyOnceWith("a");
    expect(f.shows(a, none)).toBe(false);
  });

  it("cancels the grace when the row matches again (undo)", async () => {
    const { f, onhide } = seeded();
    f.track("s", ids("a", "b", "c"), ids("b"), onhide);
    f.track("s", ids("a", "b", "c"), ids("a", "b"), onhide);
    expect(f.grace.leaving.has("a")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).not.toHaveBeenCalled();
  });

  it("starts no grace for a row that left the view (deleted, moved away)", () => {
    const { f, onhide } = seeded();
    f.track("s", ids("b", "c"), ids("b"), onhide);
    expect(f.grace.leaving.size).toBe(0);
  });

  it("only seeds the baseline on a new scope, and clears the grace", () => {
    const { f, onhide } = seeded();
    f.track("s", ids("a", "b", "c"), ids("b"), onhide);
    expect(f.grace.leaving.has("a")).toBe(true);
    f.track("t", ids("x", "y"), ids("x"), onhide);
    expect(f.grace.leaving.size).toBe(0);
    f.track("t", ids("x", "y"), ids(), onhide);
    expect(f.grace.leaving.has("x")).toBe(true);
    f.grace.dispose();
  });

  it("starts nothing when no filter is active", () => {
    const f = new TaskFilters(new Grace());
    const onhide = vi.fn();
    f.track("s", ids("a"), ids("a"), onhide);
    f.track("s", ids("a"), ids(), onhide);
    expect(f.grace.leaving.size).toBe(0);
  });

  it("keeps no baseline while no filter is on", () => {
    const f = new TaskFilters(new Grace());
    f.track("s", ids("a"), ids("a"), vi.fn());
    f.togglePriority(Priority.HIGH); // a is low: not pending from an inactive baseline
    expect(f.shows(task("a", Priority.LOW), none)).toBe(false);
  });

  it("forgets the baseline on a selection change, so the old matches don't linger", () => {
    const { f } = seeded();
    f.toggleStatus("blocked"); // high AND blocked: a (high, To do) no longer matches
    expect(f.shows(task("a", Priority.HIGH), none)).toBe(false);
  });
});

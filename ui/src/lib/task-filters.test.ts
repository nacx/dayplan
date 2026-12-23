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

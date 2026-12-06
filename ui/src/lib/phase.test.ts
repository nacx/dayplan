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
import { Phase, TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { isDoing, isDone, statusCounts } from "./phase";

describe("phase predicates", () => {
  it.each([
    { phase: Phase.UNSPECIFIED, doing: false, done: false },
    { phase: Phase.TODO, doing: false, done: false },
    { phase: Phase.DOING, doing: true, done: false },
    { phase: Phase.DONE, doing: false, done: true },
  ])("phase $phase: doing $doing, done $done", ({ phase, doing, done }) => {
    const t = create(TaskSchema, { id: "t", phase });
    expect(isDoing(t)).toBe(doing);
    expect(isDone(t)).toBe(done);
  });
});

describe("statusCounts", () => {
  const task = (id: string, phase: Phase) => create(TaskSchema, { id, phase });

  it("counts in progress apart from the other open tasks, and done ones", () => {
    const tasks = [
      task("a", Phase.TODO),
      task("b", Phase.DOING),
      task("c", Phase.DONE),
      task("d", Phase.DONE),
      task("e", Phase.WAITING_FOR_FEEDBACK),
      task("f", Phase.WAITING_FOR_REVIEW),
      task("g", Phase.NEEDS_FOLLOW_UP),
      task("h", Phase.UNSPECIFIED),
    ];
    expect(statusCounts(tasks)).toEqual({ open: 5, doing: 1, done: 2 });
  });

  it("is all zero for no tasks", () => {
    expect(statusCounts([])).toEqual({ open: 0, doing: 0, done: 0 });
  });
});

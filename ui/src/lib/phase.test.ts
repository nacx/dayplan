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
import { timestampFromMs } from "@bufbuild/protobuf/wkt";
import { describe, expect, it } from "vitest";
import { Phase, TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { completed, isDoing, isDone, reopened, withPhase } from "./phase";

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

describe("phase transitions", () => {
  const at = timestampFromMs(Date.UTC(2026, 11, 6, 9));
  const before = timestampFromMs(Date.UTC(2026, 11, 5, 9));
  const task = (phase: Phase, done = false) =>
    create(TaskSchema, {
      id: "t",
      title: "Write",
      phase,
      completedAt: done ? before : undefined,
      completedWithParent: done,
    });

  it.each([
    Phase.TODO,
    Phase.DOING,
    Phase.WAITING_FOR_FEEDBACK,
    Phase.WAITING_FOR_REVIEW,
    Phase.NEEDS_FOLLOW_UP,
  ])("completed from phase %s: done at the instant, completedWithParent cleared", (phase) => {
    const t = task(phase);
    const got = completed({ ...t, completedWithParent: true }, at);
    expect(got).toEqual({ ...t, phase: Phase.DONE, completedAt: at, completedWithParent: false });
  });

  it("completed leaves its input unchanged", () => {
    const t = task(Phase.TODO);
    completed(t, at);
    expect(t.phase).toBe(Phase.TODO);
  });

  it.each([Phase.DONE, Phase.DOING, Phase.TODO])(
    "reopened from phase %s: to do, no completion",
    (phase) => {
      const t = task(phase, phase === Phase.DONE);
      expect(reopened(t)).toEqual({
        ...t,
        phase: Phase.TODO,
        completedAt: undefined,
        completedWithParent: false,
      });
    },
  );

  it.each([
    { from: Phase.TODO, to: Phase.DOING, done: false },
    { from: Phase.DOING, to: Phase.TODO, done: false },
    { from: Phase.TODO, to: Phase.WAITING_FOR_FEEDBACK, done: false },
    { from: Phase.WAITING_FOR_FEEDBACK, to: Phase.NEEDS_FOLLOW_UP, done: false },
    { from: Phase.DONE, to: Phase.WAITING_FOR_REVIEW, done: true },
    { from: Phase.DONE, to: Phase.DOING, done: true },
  ])("withPhase $from → $to: the phase, no completion", ({ from, to, done }) => {
    const t = task(from, done);
    expect(withPhase(t, to, at)).toEqual({
      ...t,
      phase: to,
      completedAt: undefined,
      completedWithParent: false,
    });
  });

  it("withPhase DONE is completed", () => {
    const t = task(Phase.WAITING_FOR_REVIEW);
    expect(withPhase(t, Phase.DONE, at)).toEqual(completed(t, at));
  });
});

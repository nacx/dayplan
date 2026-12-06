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
import {
  completed,
  isBlockedStatus,
  isDoing,
  isDone,
  reopened,
  statusCounts,
  withPhase,
  withStatusNote,
} from "./phase";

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

describe("isBlockedStatus", () => {
  it("holds only for Blocked", () => {
    const all = Object.values(Phase).filter((p): p is Phase => typeof p === "number");
    expect(all.filter(isBlockedStatus)).toEqual([Phase.BLOCKED]);
  });
});

describe("phase transitions", () => {
  const at = timestampFromMs(Date.UTC(2026, 11, 6, 9));
  const before = timestampFromMs(Date.UTC(2026, 11, 5, 9));
  const task = (phase: Phase, done = false, reopenPhase = Phase.UNSPECIFIED) =>
    create(TaskSchema, {
      id: "t",
      title: "Write",
      phase,
      statusNote: "Legal sign-off",
      reopenPhase,
      completedAt: done ? before : undefined,
      completedWithParent: done,
    });

  it.each([
    Phase.TODO,
    Phase.DOING,
    Phase.WAITING_FOR_FEEDBACK,
    Phase.WAITING_FOR_REVIEW,
    Phase.NEEDS_FOLLOW_UP,
    Phase.BLOCKED,
  ])("completed from phase %s: done at the instant, records the phase, keeps the note", (phase) => {
    const t = task(phase);
    const got = completed({ ...t, completedWithParent: true }, at);
    expect(got).toEqual({
      ...t,
      phase: Phase.DONE,
      reopenPhase: phase,
      completedAt: at,
      completedWithParent: false,
    });
  });

  it("completed on a done task keeps the recorded phase", () => {
    const t = task(Phase.DONE, true, Phase.BLOCKED);
    expect(completed(t, at).reopenPhase).toBe(Phase.BLOCKED);
  });

  it("completed leaves its input unchanged", () => {
    const t = task(Phase.TODO);
    completed(t, at);
    expect(t.phase).toBe(Phase.TODO);
  });

  it.each([
    { recorded: Phase.BLOCKED, want: Phase.BLOCKED },
    { recorded: Phase.DOING, want: Phase.DOING },
    { recorded: Phase.NEEDS_FOLLOW_UP, want: Phase.NEEDS_FOLLOW_UP },
    { recorded: Phase.TODO, want: Phase.TODO },
    { recorded: Phase.UNSPECIFIED, want: Phase.TODO },
  ])(
    "reopened with $recorded recorded: restores $want, keeps the note, no completion",
    ({ recorded, want }) => {
      const t = task(Phase.DONE, true, recorded);
      expect(reopened(t)).toEqual({
        ...t,
        phase: want,
        reopenPhase: Phase.UNSPECIFIED,
        completedAt: undefined,
        completedWithParent: false,
      });
    },
  );

  it("reopening a completed open task gives back the task it was", () => {
    const t = task(Phase.BLOCKED);
    expect(reopened(completed(t, at))).toEqual(t);
  });

  it.each([
    { from: Phase.TODO, to: Phase.DOING, done: false },
    { from: Phase.DOING, to: Phase.TODO, done: false },
    { from: Phase.TODO, to: Phase.WAITING_FOR_FEEDBACK, done: false },
    { from: Phase.WAITING_FOR_FEEDBACK, to: Phase.BLOCKED, done: false },
    { from: Phase.BLOCKED, to: Phase.DOING, done: false },
    { from: Phase.DONE, to: Phase.WAITING_FOR_REVIEW, done: true },
    { from: Phase.DONE, to: Phase.DOING, done: true },
  ])(
    "withPhase $from → $to: the phase, no completion, the note and reopen phase cleared",
    ({ from, to, done }) => {
      const t = task(from, done, done ? Phase.BLOCKED : Phase.UNSPECIFIED);
      expect(withPhase(t, to, at)).toEqual({
        ...t,
        phase: to,
        statusNote: "",
        reopenPhase: Phase.UNSPECIFIED,
        completedAt: undefined,
        completedWithParent: false,
      });
    },
  );

  it("withPhase DONE is completed", () => {
    const t = task(Phase.WAITING_FOR_REVIEW);
    expect(withPhase(t, Phase.DONE, at)).toEqual(completed(t, at));
  });

  it("withStatusNote sets only the note", () => {
    const t = task(Phase.DONE, true, Phase.BLOCKED);
    expect(withStatusNote(t, "Ana's review")).toEqual({ ...t, statusNote: "Ana's review" });
    expect(withStatusNote(t, "")).toEqual({ ...t, statusNote: "" });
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

  it("counts Blocked as open, not done, whatever its note", () => {
    const blocked = create(TaskSchema, {
      id: "b",
      phase: Phase.BLOCKED,
      statusNote: "Ana's review",
    });
    expect(statusCounts([blocked, task("c", Phase.BLOCKED)])).toEqual({
      open: 2,
      doing: 0,
      done: 0,
    });
  });
});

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

import { describe, expect, it } from "vitest";
import { Phase } from "../gen/dayplan/v1/planner_pb";
import { isWaiting, STATUSES, statusInfo } from "./status";

describe("STATUSES", () => {
  it("lists the seven statuses in picker order (index + 1 is the number key)", () => {
    expect(STATUSES.map((s) => s.phase)).toEqual([
      Phase.TODO,
      Phase.DOING,
      Phase.WAITING_FOR_FEEDBACK,
      Phase.WAITING_FOR_REVIEW,
      Phase.NEEDS_FOLLOW_UP,
      Phase.BLOCKED,
      Phase.DONE,
    ]);
  });

  it("names each status, with a short tag for in progress, the waiting ones and Blocked", () => {
    expect(STATUSES.map((s) => [s.key, s.name, s.tag])).toEqual([
      ["todo", "To do", ""],
      ["doing", "In progress", "In progress"],
      ["feedback", "Waiting for feedback", "Feedback"],
      ["review", "Waiting for review", "Review"],
      ["followup", "Needs follow-up", "Follow-up"],
      ["blocked", "Blocked", "Blocked"],
      ["done", "Done", ""],
    ]);
  });
});

describe("statusInfo", () => {
  it("finds every status by phase", () => {
    for (const s of STATUSES) expect(statusInfo(s.phase)).toBe(s);
  });

  it("reads UNSPECIFIED as To do", () => {
    expect(statusInfo(Phase.UNSPECIFIED).key).toBe("todo");
  });
});

describe("isWaiting", () => {
  it("holds only for the three waiting statuses", () => {
    expect(STATUSES.filter((s) => isWaiting(s.phase)).map((s) => s.key)).toEqual([
      "feedback",
      "review",
      "followup",
    ]);
    expect(isWaiting(Phase.UNSPECIFIED)).toBe(false);
  });
});

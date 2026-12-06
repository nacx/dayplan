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

// The seven task statuses (phases), shared by the task row, the status picker and the key table:
// display data only (the phase rules live in phase.ts).
import { Phase } from "../gen/dayplan/v1/planner_pb";

/** A status's key: drives `data-status` and the glyph. */
export type StatusKey = "todo" | "doing" | "feedback" | "review" | "followup" | "blocked" | "done";

/** One status: its phase, a key for CSS and glyphs, and its names. */
export type StatusInfo = {
  phase: Phase;
  /** Drives `data-status` and the glyph. */
  key: StatusKey;
  /** Full name: accessible description, tooltip and picker label. */
  name: string;
  /** Short quiet tag shown on the row; empty when the row shows none. */
  tag: string;
};

/** The statuses in picker order; index + 1 is the number key that picks it. */
export const STATUSES: readonly StatusInfo[] = [
  { phase: Phase.TODO, key: "todo", name: "To do", tag: "" },
  { phase: Phase.DOING, key: "doing", name: "In progress", tag: "In progress" },
  {
    phase: Phase.WAITING_FOR_FEEDBACK,
    key: "feedback",
    name: "Waiting for feedback",
    tag: "Feedback",
  },
  { phase: Phase.WAITING_FOR_REVIEW, key: "review", name: "Waiting for review", tag: "Review" },
  { phase: Phase.NEEDS_FOLLOW_UP, key: "followup", name: "Needs follow-up", tag: "Follow-up" },
  { phase: Phase.BLOCKED, key: "blocked", name: "Blocked", tag: "Blocked" },
  { phase: Phase.DONE, key: "done", name: "Done", tag: "" },
];

/** The status of `phase`; UNSPECIFIED and unknown values read as To do. */
export function statusInfo(phase: Phase): StatusInfo {
  return STATUSES.find((s) => s.phase === phase) ?? STATUSES[0];
}

/** Whether `phase` is one of the waiting statuses (open, entered only from the picker). */
export function isWaiting(phase: Phase): boolean {
  return (
    phase === Phase.WAITING_FOR_FEEDBACK ||
    phase === Phase.WAITING_FOR_REVIEW ||
    phase === Phase.NEEDS_FOLLOW_UP
  );
}

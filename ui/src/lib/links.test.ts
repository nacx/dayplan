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
import {
  LinkKind,
  LinkRole,
  Phase,
  TaskLinkSchema,
  TaskSchema,
  type Task,
} from "../gen/dayplan/v1/planner_pb";
import { isBlocked, predictLink, predictUnlink, roleLabel } from "./links";

const link = (taskId: string, role: LinkRole) => create(TaskLinkSchema, { taskId, role });
const task = (id: string, links: ReturnType<typeof link>[] = [], phase = Phase.TODO) =>
  create(TaskSchema, { id, title: id, phase, links });
const viewOf = (...tasks: Task[]) => new Map(tasks.map((t) => [t.id, t]));

/** A task's links as `role:other`, in order. */
const linksOf = (view: Map<string, Task>, id: string) =>
  view.get(id)!.links.map((l) => `${LinkRole[l.role]}:${l.taskId}`);

describe("isBlocked", () => {
  // The cases of TestBlocked (internal/domain/link_test.go), from task t's side: the core sends
  // each task only its own links, so "other tasks' links" become links t doesn't carry.
  const open = task("open");
  const done = task("done", [], Phase.DONE);
  const done2 = task("done2", [], Phase.DONE);
  const tests: { name: string; links: ReturnType<typeof link>[]; want: boolean }[] = [
    { name: "no links", links: [], want: false },
    { name: "unfinished blocker", links: [link("open", LinkRole.BLOCKED_BY)], want: true },
    { name: "done blocker", links: [link("done", LinkRole.BLOCKED_BY)], want: false },
    {
      name: "one of two blockers done",
      links: [link("done", LinkRole.BLOCKED_BY), link("open", LinkRole.BLOCKED_BY)],
      want: true,
    },
    {
      name: "both blockers done",
      links: [link("done", LinkRole.BLOCKED_BY), link("done2", LinkRole.BLOCKED_BY)],
      want: false,
    },
    { name: "soft link never blocks", links: [link("open", LinkRole.DEPENDS_ON)], want: false },
    { name: "blocking others doesn't block", links: [link("open", LinkRole.BLOCKS)], want: false },
    { name: "being needed doesn't block", links: [link("open", LinkRole.NEEDED_BY)], want: false },
    // Mirror only: a prerequisite missing from the view is deleted (or pending delete).
    { name: "missing blocker", links: [link("gone", LinkRole.BLOCKED_BY)], want: false },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const t = task("t", tt.links);
      expect(isBlocked(t, viewOf(t, open, done, done2))).toBe(tt.want);
    });
  }

  it("ignores the server's blocked value", () => {
    const t = { ...task("t", [link("done", LinkRole.BLOCKED_BY)]), blocked: true };
    expect(isBlocked(t, viewOf(t, task("done", [], Phase.DONE)))).toBe(false);
  });
});

describe("predictLink", () => {
  it("adds the link on both tasks, as each reads it", () => {
    const view = viewOf(task("a"), task("b"), task("c"));
    let next = predictLink(view, "b", "a", LinkKind.BLOCKED_BY);
    expect(linksOf(next, "b")).toEqual(["BLOCKED_BY:a"]);
    expect(linksOf(next, "a")).toEqual(["BLOCKS:b"]);
    next = predictLink(next, "c", "a", LinkKind.DEPENDS_ON);
    expect(linksOf(next, "c")).toEqual(["DEPENDS_ON:a"]);
    expect(linksOf(next, "a")).toEqual(["BLOCKS:b", "NEEDED_BY:c"]);
    expect(linksOf(view, "a")).toEqual([]); // the view itself is unchanged
  });

  it("keeps links sorted by role, then by the other task's ID", () => {
    const view = viewOf(
      task("t", [link("b", LinkRole.BLOCKED_BY), link("x", LinkRole.BLOCKS)]),
      task("a"),
      task("b"),
      task("x"),
    );
    const next = predictLink(view, "t", "a", LinkKind.BLOCKED_BY);
    expect(linksOf(next, "t")).toEqual(["BLOCKED_BY:a", "BLOCKED_BY:b", "BLOCKS:x"]);
  });

  it("replaces a link between the two, whatever its kind or direction", () => {
    const view = viewOf(
      task("a", [link("b", LinkRole.BLOCKS), link("c", LinkRole.BLOCKS)]),
      task("b", [link("a", LinkRole.BLOCKED_BY)]),
      task("c", [link("a", LinkRole.BLOCKED_BY)]),
    );
    let next = predictLink(view, "b", "a", LinkKind.DEPENDS_ON);
    expect(linksOf(next, "a")).toEqual(["BLOCKS:c", "NEEDED_BY:b"]);
    expect(linksOf(next, "b")).toEqual(["DEPENDS_ON:a"]);
    next = predictLink(next, "a", "b", LinkKind.BLOCKED_BY); // reversed
    expect(linksOf(next, "a")).toEqual(["BLOCKED_BY:b", "BLOCKS:c"]);
    expect(linksOf(next, "b")).toEqual(["BLOCKS:a"]);
  });

  it("changes nothing for a missing task, a self link or an unspecified kind", () => {
    const view = viewOf(task("a"), task("b"));
    expect(predictLink(view, "a", "gone", LinkKind.BLOCKED_BY)).toBe(view);
    expect(predictLink(view, "gone", "a", LinkKind.BLOCKED_BY)).toBe(view);
    expect(predictLink(view, "a", "a", LinkKind.BLOCKED_BY)).toBe(view);
    expect(predictLink(view, "a", "b", LinkKind.UNSPECIFIED)).toBe(view);
  });
});

describe("predictUnlink", () => {
  it("removes the link from both tasks, in either direction", () => {
    const view = viewOf(
      task("a", [link("b", LinkRole.BLOCKS), link("c", LinkRole.NEEDED_BY)]),
      task("b", [link("a", LinkRole.BLOCKED_BY)]),
      task("c", [link("a", LinkRole.DEPENDS_ON)]),
    );
    let next = predictUnlink(view, "b", "a");
    expect(linksOf(next, "a")).toEqual(["NEEDED_BY:c"]);
    expect(linksOf(next, "b")).toEqual([]);
    next = predictUnlink(next, "a", "c");
    expect(linksOf(next, "a")).toEqual([]);
    expect(linksOf(next, "c")).toEqual([]);
  });

  it("changes nothing without a link, and unlinks the one end left in the view", () => {
    const view = viewOf(task("a"), task("b", [link("gone", LinkRole.BLOCKED_BY)]));
    expect(predictUnlink(view, "a", "b")).toBe(view);
    expect(linksOf(predictUnlink(view, "b", "gone"), "b")).toEqual([]);
  });
});

describe("roleLabel", () => {
  it("reads each role from the task", () => {
    expect(roleLabel(LinkRole.BLOCKED_BY)).toBe("Blocked by");
    expect(roleLabel(LinkRole.BLOCKS)).toBe("Blocks");
    expect(roleLabel(LinkRole.DEPENDS_ON)).toBe("Depends on");
    expect(roleLabel(LinkRole.NEEDED_BY)).toBe("Needed by");
    expect(roleLabel(LinkRole.UNSPECIFIED)).toBe("");
  });
});

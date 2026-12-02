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
import { cleanup, fireEvent, render, screen, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  LinkRole,
  Phase,
  TaskLinkSchema,
  TaskSchema,
  type Task,
} from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import TaskLinks from "./TaskLinks.svelte";

const DAY = new Date(2026, 11, 1);

const task = (id: string, day: Date = DAY, phase = Phase.TODO) =>
  create(TaskSchema, { id, title: `Task ${id}`, day: toPbDate(day), phase });
const link = (taskId: string, role: LinkRole) => create(TaskLinkSchema, { taskId, role });

function show(tasks: Task[], links: ReturnType<typeof link>[], onunlink = vi.fn()) {
  const byId = new Map(tasks.map((t) => [t.id, t]));
  render(TaskLinks, { links, resolve: (id: string) => byId.get(id), day: DAY, onunlink });
  return onunlink;
}

describe("TaskLinks", () => {
  afterEach(cleanup);

  it("groups links by role, omitting empty groups", () => {
    show(
      [task("a"), task("b"), task("c")],
      [
        link("a", LinkRole.BLOCKED_BY),
        link("c", LinkRole.BLOCKED_BY),
        link("b", LinkRole.NEEDED_BY),
      ],
    );
    const groups = screen.getAllByRole("group");
    expect(groups.map((g) => g.getAttribute("aria-label"))).toEqual(["Blocked by", "Needed by"]);
    expect(
      within(groups[0])
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([expect.stringContaining("Task a"), expect.stringContaining("Task c")]);
  });

  it("shows nothing without links", () => {
    const { container } = render(TaskLinks, {
      links: [],
      resolve: () => undefined,
      day: DAY,
      onunlink: vi.fn(),
    });
    expect(container.querySelector(".links")).toBeNull();
  });

  it("shows the other task's day only when it isn't the viewed day", () => {
    show(
      [task("a", new Date(2026, 11, 3)), task("b")],
      [link("a", LinkRole.BLOCKS), link("b", LinkRole.DEPENDS_ON)],
    );
    expect(screen.getByRole("group", { name: "Blocks" }).textContent).toContain("Dec 3");
    expect(screen.getByRole("group", { name: "Depends on" }).textContent).not.toMatch(/Dec/);
  });

  it("dims done tasks and emphasises unfinished blockers", () => {
    show(
      [task("a"), task("b", DAY, Phase.DONE)],
      [link("a", LinkRole.BLOCKED_BY), link("b", LinkRole.BLOCKED_BY)],
    );
    const [open, done] = screen.getAllByRole("listitem");
    expect(open.classList.contains("blocker")).toBe(true);
    expect(done.classList.contains("blocker")).toBe(false);
    expect(done.classList.contains("done")).toBe(true);
  });

  it("skips links to tasks it can't resolve", () => {
    show([task("a")], [link("a", LinkRole.BLOCKS), link("gone", LinkRole.BLOCKS)]);
    expect(screen.getAllByRole("listitem")).toHaveLength(1);
  });

  it("unlinks the other task", async () => {
    const onunlink = show([task("a")], [link("a", LinkRole.NEEDED_BY)]);
    await fireEvent.click(screen.getByRole("button", { name: "Unlink Task a" }));
    expect(onunlink).toHaveBeenCalledExactlyOnceWith("a");
  });
});

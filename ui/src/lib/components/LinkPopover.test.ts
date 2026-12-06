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
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  LinkCandidateSchema,
  LinkKind,
  LinkRole,
  TaskLinkSchema,
  TaskSchema,
  type LinkCandidate,
  type Task,
  type TaskLink,
} from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import { LINK_TOGGLE } from "../linking.svelte";
import type { TaskStore } from "../stores/tasks.svelte";
import LinkPopover from "./LinkPopover.svelte";

const DAY = new Date(2026, 11, 1);

const task = (id: string, day: Date = DAY, links: TaskLink[] = []) =>
  create(TaskSchema, { id, title: `Task ${id}`, day: toPbDate(day), links });
const candidate = (t: Task, createsCycle = false) =>
  create(LinkCandidateSchema, { task: t, createsCycle });

/**
 * A store double: `searchCandidates` answers `results` (by query when a function), and the
 * task's links are `links`.
 */
function fakeStore(
  results: LinkCandidate[] | ((query: string) => LinkCandidate[]),
  links: TaskLink[] = [],
) {
  return {
    searchCandidates: vi.fn(
      async (_id: string, query: string, _near?: Date, _signal?: AbortSignal) =>
        typeof results === "function" ? results(query) : results,
    ),
    linksOf: vi.fn(() => links),
    link: vi.fn(),
    unlink: vi.fn(),
  };
}

async function show(store: ReturnType<typeof fakeStore>, self: Task = task("self")) {
  const anchor = document.createElement("li");
  anchor.tabIndex = -1;
  document.body.append(anchor);
  const onclose = vi.fn();
  const view = render(LinkPopover, {
    props: { store: store as unknown as TaskStore, task: self, anchor, day: DAY, onclose },
  });
  const input = screen.getByRole("combobox");
  await vi.waitFor(() => expect(store.searchCandidates).toHaveBeenCalled());
  return { anchor, input, onclose, view };
}

const options = () => screen.getAllByRole("option");
const radio = (name: string) => screen.getByRole("radio", { name });

describe("LinkPopover", () => {
  afterEach(() => {
    cleanup();
    document.body.replaceChildren();
  });

  it("opens with the filter focused, Blocked by chosen and the day's tasks listed", async () => {
    const store = fakeStore([candidate(task("a")), candidate(task("b", new Date(2026, 11, 3)))]);
    const { input } = await show(store);
    expect(document.activeElement).toBe(input);
    expect(radio("Blocked by").getAttribute("aria-checked")).toBe("true");
    expect(store.searchCandidates).toHaveBeenCalledWith("self", "", DAY, expect.any(AbortSignal));
    await vi.waitFor(() => expect(options()).toHaveLength(2));
    expect(options()[0].textContent).not.toMatch(/Dec/);
    expect(options()[1].textContent).toContain("Dec 3");
    expect(options()[0].getAttribute("aria-selected")).toBe("true");
  });

  it("searches as the user types", async () => {
    const store = fakeStore((q) => (q === "b" ? [candidate(task("b"))] : []));
    const { input } = await show(store);
    await fireEvent.input(input, { target: { value: "b" } });
    await vi.waitFor(() => expect(options()).toHaveLength(1));
    expect(store.searchCandidates).toHaveBeenLastCalledWith(
      "self",
      "b",
      DAY,
      expect.any(AbortSignal),
    );
  });

  it("links the highlighted task with Enter, then clears the filter", async () => {
    const store = fakeStore([candidate(task("a")), candidate(task("b"))]);
    const { input } = await show(store);
    await vi.waitFor(() => expect(options()).toHaveLength(2));
    await fireEvent.input(input, { target: { value: "task" } });
    await fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(options()[1].getAttribute("aria-selected")).toBe("true");
    await fireEvent.keyDown(input, { key: "Enter" });
    expect(store.link).toHaveBeenCalledExactlyOnceWith("self", "b", LinkKind.BLOCKED_BY);
    expect((input as HTMLInputElement).value).toBe("");
  });

  it("switches the kind with Tab, both ways", async () => {
    const store = fakeStore([candidate(task("a"))]);
    const { input } = await show(store);
    await vi.waitFor(() => expect(options()).toHaveLength(1));
    await fireEvent.keyDown(input, { key: "Tab" });
    expect(radio("Depends on").getAttribute("aria-checked")).toBe("true");
    await fireEvent.keyDown(input, { key: "Enter" });
    expect(store.link).toHaveBeenCalledExactlyOnceWith("self", "a", LinkKind.DEPENDS_ON);
    await fireEvent.keyDown(input, { key: "Tab" });
    expect(radio("Blocked by").getAttribute("aria-checked")).toBe("true");
  });

  it("shows linked tasks with their kind and unlinks them with the same kind", async () => {
    const store = fakeStore(
      [candidate(task("a")), candidate(task("b"))],
      [
        create(TaskLinkSchema, { taskId: "a", role: LinkRole.BLOCKED_BY }),
        create(TaskLinkSchema, { taskId: "b", role: LinkRole.NEEDED_BY }),
      ],
    );
    const { input } = await show(store);
    await vi.waitFor(() => expect(options()).toHaveLength(2));
    expect(options()[0].textContent).toContain("Blocked by");
    expect(options()[1].textContent).toContain("Needed by");
    await fireEvent.keyDown(input, { key: "Enter" });
    expect(store.unlink).toHaveBeenCalledExactlyOnceWith("self", "a");
    await fireEvent.keyDown(input, { key: "Tab" });
    await fireEvent.keyDown(input, { key: "Enter" });
    expect(store.link).toHaveBeenCalledExactlyOnceWith("self", "a", LinkKind.DEPENDS_ON);
  });

  it("disables cycle candidates for Blocked by only", async () => {
    const store = fakeStore([candidate(task("c"), true)]);
    const { input } = await show(store);
    await vi.waitFor(() => expect(options()).toHaveLength(1));
    const c = options()[0];
    expect(c.getAttribute("aria-disabled")).toBe("true");
    expect(c.textContent).toContain("would create a cycle");
    await fireEvent.keyDown(input, { key: "Enter" });
    await fireEvent.click(c);
    expect(store.link).not.toHaveBeenCalled();

    await fireEvent.keyDown(input, { key: "Tab" });
    expect(c.hasAttribute("aria-disabled")).toBe(false);
    await fireEvent.click(c);
    expect(store.link).toHaveBeenCalledExactlyOnceWith("self", "c", LinkKind.DEPENDS_ON);
  });

  it("keeps the list when a search is superseded or fails", async () => {
    let answer: LinkCandidate[] | null = [candidate(task("a"))];
    const store = fakeStore([]);
    store.searchCandidates.mockImplementation(async () => answer as LinkCandidate[]);
    const { input } = await show(store);
    await vi.waitFor(() => expect(options()).toHaveLength(1));
    answer = null;
    await fireEvent.input(input, { target: { value: "x" } });
    await vi.waitFor(() => expect(store.searchCandidates).toHaveBeenCalledTimes(2));
    expect(options()).toHaveLength(1);
  });

  it("searches again only when the task's links change, not on a new task object", async () => {
    const store = fakeStore([candidate(task("a"))]);
    const self = task("self");
    const { view } = await show(store, self);
    await vi.waitFor(() => expect(options()).toHaveLength(1));
    await view.rerender({ task: task("self") });
    await view.rerender({ task: task("self") });
    expect(store.searchCandidates).toHaveBeenCalledOnce();
    const linked = [create(TaskLinkSchema, { taskId: "a", role: LinkRole.BLOCKED_BY })];
    await view.rerender({ task: task("self", DAY, linked) });
    await view.rerender({ task: task("self", DAY, linked) });
    expect(store.searchCandidates).toHaveBeenCalledTimes(2);
  });

  it("aborts its search when it closes", async () => {
    const store = fakeStore([]);
    const { view } = await show(store);
    const signal = store.searchCandidates.mock.calls[0][3]!;
    expect(signal.aborted).toBe(false);
    view.unmount();
    expect(signal.aborted).toBe(true);
  });

  it("says when nothing matches", async () => {
    await show(fakeStore([]));
    await vi.waitFor(() => expect(screen.getByText("No matching tasks")).toBeTruthy());
  });

  it("closes on Esc", async () => {
    const { input, onclose } = await show(fakeStore([]));
    await fireEvent.keyDown(input, { key: "Escape" });
    expect(onclose).toHaveBeenCalledOnce();
  });

  /** A link glyph (with an SVG inside, as TaskRow draws it) appended to `row`. */
  function glyph(row: HTMLElement) {
    const button = document.createElement("button");
    button.setAttribute(LINK_TOGGLE, "");
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    button.append(svg);
    row.append(button);
    return { button, svg };
  }

  it("stays open on a press on its row's link glyph, and closes on another row's", async () => {
    const { anchor, onclose } = await show(fakeStore([]));
    const own = glyph(anchor);
    const otherRow = document.createElement("li");
    document.body.append(otherRow);
    const other = glyph(otherRow);
    await fireEvent.pointerDown(own.button);
    await fireEvent.pointerDown(own.svg);
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(other.button);
    expect(onclose).toHaveBeenCalledOnce();
  });
});

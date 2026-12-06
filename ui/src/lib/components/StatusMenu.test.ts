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
import { Phase, TaskSchema } from "../../gen/dayplan/v1/planner_pb";
import StatusMenu from "./StatusMenu.svelte";

const NAMES = [
  "To do",
  "In progress",
  "Waiting for feedback",
  "Waiting for review",
  "Needs follow-up",
  "Blocked",
  "Done",
];

/** Renders the menu for a task in `phase`, hung from a check inside a focusable row. */
function show(phase: Phase = Phase.TODO) {
  const restore = document.createElement("li");
  restore.tabIndex = -1;
  const anchor = document.createElement("button");
  restore.append(anchor);
  document.body.append(restore);
  const onchoose = vi.fn();
  const onclose = vi.fn();
  const task = create(TaskSchema, { id: "t1", title: "Send proposal", phase });
  const r = render(StatusMenu, { props: { task, anchor, restore, onchoose, onclose } });
  return { anchor, restore, onchoose, onclose, ...r };
}

const item = (name: string) => screen.getByRole("menuitemradio", { name: new RegExp(name) });

/**
 * Presses `key` (with `mods`, e.g. metaKey) on the focused item; returns the event and whether it
 * reached the window.
 */
async function press(key: string, mods: KeyboardEventInit = {}) {
  const outer = vi.fn();
  window.addEventListener("keydown", outer);
  const e = new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...mods });
  await fireEvent(document.activeElement as HTMLElement, e);
  window.removeEventListener("keydown", outer);
  return { e, reached: outer.mock.calls.length > 0 };
}

describe("StatusMenu", () => {
  afterEach(() => {
    cleanup();
    document.body.replaceChildren();
  });

  it("is a menu named after the task, owning seven radio items in order", () => {
    show();
    const menu = screen.getByRole("menu", { name: "Status of Send proposal" });
    const items = screen.getAllByRole("menuitemradio");
    expect(items.map((i) => i.textContent?.replace(/\s+/g, " ").trim())).toEqual(
      NAMES.map((n, i) => `${i + 1} ${n}${n === "To do" ? " ✓" : ""}`),
    );
    for (const i of items) expect(menu.contains(i)).toBe(true);
  });

  it("marks and focuses the current status", () => {
    show(Phase.WAITING_FOR_REVIEW);
    const checked = screen
      .getAllByRole("menuitemradio")
      .filter((i) => i.getAttribute("aria-checked") === "true");
    expect(checked).toEqual([item("Waiting for review")]);
    expect(document.activeElement).toBe(item("Waiting for review"));
  });

  it.each([
    ["1", Phase.TODO],
    ["2", Phase.DOING],
    ["3", Phase.WAITING_FOR_FEEDBACK],
    ["4", Phase.WAITING_FOR_REVIEW],
    ["5", Phase.NEEDS_FOLLOW_UP],
    ["6", Phase.BLOCKED],
    ["7", Phase.DONE],
  ])("chooses with the number key %s (from In progress)", async (key, phase) => {
    const { onchoose, onclose } = show(Phase.DOING);
    await press(key);
    if (phase === Phase.DOING) {
      expect(onchoose).not.toHaveBeenCalled();
      expect(onclose).toHaveBeenCalledOnce();
    } else {
      expect(onchoose).toHaveBeenCalledExactlyOnceWith(phase);
      expect(onclose).not.toHaveBeenCalled();
    }
  });

  it("draws each status's check, Blocked with its own circle-slash glyph", () => {
    show();
    const check = (name: string) => item(name).querySelector(".check");
    expect(check("Blocked")?.getAttribute("data-status")).toBe("blocked");
    expect(check("Blocked")?.querySelector("svg.blocked")).not.toBeNull();
    for (const name of NAMES.filter((n) => n !== "Blocked")) {
      expect(check(name)?.querySelector("svg.blocked")).toBeNull();
    }
  });

  it("moves with the arrows, clamped at both ends, and Home and End", async () => {
    show(Phase.DOING);
    await press("ArrowUp");
    expect(document.activeElement).toBe(item("To do"));
    await press("ArrowUp");
    expect(document.activeElement).toBe(item("To do"));
    await press("End");
    expect(document.activeElement).toBe(item("Done"));
    await press("ArrowDown");
    expect(document.activeElement).toBe(item("Done"));
    await press("Home");
    await press("ArrowDown");
    await press("ArrowDown");
    expect(document.activeElement).toBe(item("Waiting for feedback"));
  });

  it("chooses the highlighted status with Enter", async () => {
    const { onchoose } = show();
    await press("ArrowDown");
    await press("ArrowDown");
    await press("ArrowDown");
    await press("Enter");
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.WAITING_FOR_REVIEW);
  });

  it.each(["1", "4", "ArrowDown", "ArrowUp", "Home", "End", "Enter", "Tab"])(
    "keeps %s from the rest of the app",
    async (key) => {
      show(Phase.DOING);
      const focused = document.activeElement;
      const { e, reached } = await press(key);
      expect(e.defaultPrevented).toBe(true);
      expect(reached).toBe(false);
      if (key === "Tab") expect(document.activeElement).toBe(focused);
    },
  );

  it.each<[string, KeyboardEventInit]>([
    ["j", {}],
    ["x", {}],
    [" ", {}],
    ["S", { shiftKey: true }],
    ["Backspace", { metaKey: true }],
    ["z", { metaKey: true }],
    ["1", { metaKey: true }],
  ])("keeps %j %j from the rest of the app without preventing it", async (key, mods) => {
    const { onchoose, onclose } = show();
    const { e, reached } = await press(key, mods);
    expect(reached).toBe(false);
    expect(e.defaultPrevented).toBe(false);
    expect(onchoose).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("closes on Esc without choosing", async () => {
    const { onchoose, onclose } = show();
    const { reached } = await press("Escape");
    expect(onclose).toHaveBeenCalledOnce();
    expect(onchoose).not.toHaveBeenCalled();
    expect(reached).toBe(false);
  });

  it("only closes when the current status is chosen", async () => {
    const { onchoose, onclose } = show(Phase.NEEDS_FOLLOW_UP);
    await press("Enter");
    await fireEvent.click(item("Needs follow-up"));
    expect(onclose).toHaveBeenCalledTimes(2);
    expect(onchoose).not.toHaveBeenCalled();
  });

  it("highlights on mouse move, keeps the focus on mouse down and chooses on click", async () => {
    const { onchoose } = show();
    await fireEvent.mouseMove(item("Done"));
    expect(document.activeElement).toBe(item("Done"));
    const down = new MouseEvent("mousedown", { bubbles: true, cancelable: true });
    await fireEvent(item("Waiting for feedback"), down);
    expect(down.defaultPrevented).toBe(true);
    await fireEvent.click(item("Waiting for feedback"));
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.WAITING_FOR_FEEDBACK);
  });

  it("gives the focus back to the row when removed", () => {
    const { restore, anchor, unmount } = show();
    unmount();
    expect(document.activeElement).toBe(restore);
    expect(document.activeElement).not.toBe(anchor);
  });
});

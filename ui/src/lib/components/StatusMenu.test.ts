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

/**
 * Renders the menu for a task in `phase` with `statusNote`, hung from a check inside a focusable
 * row; `note` opens it as the row's note does.
 */
function show(phase: Phase = Phase.TODO, statusNote = "", note = false) {
  const restore = document.createElement("li");
  restore.tabIndex = -1;
  const anchor = document.createElement("button");
  restore.append(anchor);
  document.body.append(restore);
  const onchoose = vi.fn();
  const onnote = vi.fn();
  const onclose = vi.fn();
  const task = create(TaskSchema, { id: "t1", title: "Send proposal", phase, statusNote });
  const r = render(StatusMenu, {
    props: { task, anchor, restore, note, onchoose, onnote, onclose },
  });
  return { anchor, restore, onchoose, onnote, onclose, ...r };
}

const item = (name: string) => screen.getByRole("menuitemradio", { name: new RegExp(name) });
const line = () => screen.getByRole("textbox", { name: "Status note" }) as HTMLInputElement;

/** Types `text` into the focused note line. */
async function type(text: string) {
  await fireEvent.input(line(), { target: { value: line().value + text } });
}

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
    } else if (phase === Phase.BLOCKED) {
      // Staged: the note line takes the focus, and nothing is applied yet.
      expect(onchoose).not.toHaveBeenCalled();
      expect(onclose).not.toHaveBeenCalled();
      expect(document.activeElement).toBe(line());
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
      const { e, reached } = await press(key);
      expect(e.defaultPrevented).toBe(true);
      expect(reached).toBe(false);
      // Tab stays in the menu: it moves to the note line.
      if (key === "Tab") expect(document.activeElement).toBe(line());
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

  it("stages Blocked: Enter on the note line applies it with the note, once", async () => {
    const { onchoose, onnote, onclose } = show(Phase.DOING, "Draft first");
    await press("6");
    expect(item("Blocked").classList.contains("staged")).toBe(true);
    expect(line().value).toBe(""); // another status's note isn't Blocked's
    expect(line().placeholder).toBe("What is it blocked on?");
    await type("Legal sign-off");
    const { e, reached } = await press("Enter");
    expect(e.defaultPrevented).toBe(true);
    expect(reached).toBe(false);
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.BLOCKED, "Legal sign-off");
    expect(onnote).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("stages Blocked from a click and from arrows and Enter too", async () => {
    const clicked = show();
    await fireEvent.click(item("Blocked"));
    expect(document.activeElement).toBe(line());
    expect(clicked.onchoose).not.toHaveBeenCalled();
    cleanup();
    document.body.replaceChildren();
    const { onchoose } = show();
    await press("End");
    await press("ArrowUp");
    await press("Enter");
    expect(document.activeElement).toBe(line());
    expect(onchoose).not.toHaveBeenCalled();
  });

  it("applies a staged Blocked with no note on Esc at the note line", async () => {
    const { onchoose, onclose } = show();
    await press("6");
    await type("half typed");
    const { e, reached } = await press("Escape");
    expect(e.defaultPrevented).toBe(true);
    expect(reached).toBe(false);
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.BLOCKED);
    expect(onclose).not.toHaveBeenCalled();
  });

  it("applies a staged Blocked with no note on Esc at the items or a press outside", async () => {
    const { onchoose, onclose } = show();
    await press("6");
    await press("Tab");
    expect(document.activeElement).toBe(item("Blocked"));
    await press("Escape");
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.BLOCKED);
    cleanup();
    document.body.replaceChildren();

    const outside = show();
    await press("6");
    await fireEvent.pointerDown(document.body);
    expect(outside.onchoose).toHaveBeenCalledExactlyOnceWith(Phase.BLOCKED);
    expect(onclose).not.toHaveBeenCalled();
    expect(outside.onclose).not.toHaveBeenCalled();
  });

  it("closes with no change on a press outside when nothing is staged", async () => {
    const { onchoose, onclose } = show();
    await fireEvent.pointerDown(document.body);
    expect(onclose).toHaveBeenCalledOnce();
    expect(onchoose).not.toHaveBeenCalled();
  });

  it("drops a staged Blocked when another status is chosen", async () => {
    const { onchoose, onclose } = show(Phase.DOING);
    await press("6");
    await press("Tab");
    await press("3");
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.WAITING_FOR_FEEDBACK);
    cleanup();
    document.body.replaceChildren();

    const same = show(Phase.DOING);
    await press("6");
    await press("Tab");
    await press("2"); // the current status: only closes
    expect(same.onclose).toHaveBeenCalledOnce();
    expect(same.onchoose).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("prefills Blocked's note when the task is already Blocked", async () => {
    const { onchoose, onclose } = show(Phase.BLOCKED, "Legal sign-off");
    await press("Enter"); // the current status, Blocked: focuses the note instead of closing
    expect(onclose).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(line());
    expect(line().value).toBe("Legal sign-off");
    expect(line().selectionStart).toBe("Legal sign-off".length);
    await type(" and budget");
    await press("Enter");
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(Phase.BLOCKED, "Legal sign-off and budget");
  });

  it.each([
    [Phase.TODO, "To do"],
    [Phase.DOING, "In progress"],
    [Phase.WAITING_FOR_FEEDBACK, "Waiting for feedback"],
    [Phase.BLOCKED, "Blocked"],
    [Phase.DONE, "Done"],
  ])("Tab reaches the note of the current status (%i, %s)", async (phase, name) => {
    const { onchoose, onnote, onclose } = show(phase, "Old note");
    await press("Tab");
    expect(document.activeElement).toBe(line());
    expect(line().value).toBe("Old note");
    expect(line().placeholder).toBe(
      phase === Phase.BLOCKED ? "What is it blocked on?" : `Note for ${name}`,
    );
    await fireEvent.input(line(), { target: { value: "New note" } });
    await press("Enter");
    expect(onnote).toHaveBeenCalledExactlyOnceWith("New note");
    expect(onchoose).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("starts on the note line when opened from the row's note", async () => {
    const { onchoose, onnote } = show(Phase.WAITING_FOR_REVIEW, "Ana's review", true);
    expect(document.activeElement).toBe(line());
    expect(line().value).toBe("Ana's review");
    expect(line().selectionStart).toBe("Ana's review".length);
    await type(" and Bo's");
    await press("Enter");
    expect(onnote).toHaveBeenCalledExactlyOnceWith("Ana's review and Bo's");
    expect(onchoose).not.toHaveBeenCalled();
  });

  it("closes with no change on Esc at the note of the current status", async () => {
    const { onchoose, onnote, onclose } = show(Phase.DOING, "Old note");
    await press("Tab");
    await type(" edited");
    await press("Escape");
    expect(onclose).toHaveBeenCalledOnce();
    expect(onnote).not.toHaveBeenCalled();
    expect(onchoose).not.toHaveBeenCalled();
  });

  it("goes back to the items with Tab, keeping the text", async () => {
    show(Phase.DOING);
    await press("ArrowDown");
    await press("Tab");
    await type("draft");
    const { e } = await press("Tab");
    expect(e.defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(item("Waiting for feedback"));
    await press("Tab");
    expect(line().value).toBe("draft");
  });

  it.each<[string, KeyboardEventInit]>([
    ["6", {}],
    ["j", {}],
    ["x", {}],
    [" ", {}],
    ["ArrowDown", {}],
    ["Home", {}],
    ["S", { shiftKey: true }],
    ["Backspace", { metaKey: true }],
    ["z", { metaKey: true }],
  ])("keeps %j %j at the note line, unprevented", async (key, mods) => {
    const { onchoose, onnote, onclose } = show();
    await press("Tab");
    const { e, reached } = await press(key, mods);
    expect(reached).toBe(false);
    expect(e.defaultPrevented).toBe(false);
    expect(document.activeElement).toBe(line());
    expect(onchoose).not.toHaveBeenCalled();
    expect(onnote).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("caps the note line at the status note limit", () => {
    show();
    expect(line().maxLength).toBe(200);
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

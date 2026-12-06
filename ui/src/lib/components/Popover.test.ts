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

import { createRawSnippet, flushSync } from "svelte";
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Popover from "./Popover.svelte";

const content = createRawSnippet(() => ({ render: () => "<input aria-label='Inside' />" }));

/** Renders a popover on a focusable anchor, with an input inside focused. */
function show(
  extra: {
    role?: "dialog" | "menu";
    restore?: HTMLElement;
    inside?: (target: Node) => boolean;
  } = {},
) {
  const anchor = document.createElement("button");
  anchor.textContent = "Anchor";
  document.body.append(anchor);
  const outside = document.createElement("p");
  document.body.append(outside);
  const onclose = vi.fn();
  const r = render(Popover, {
    props: { anchor, onclose, label: "Pick", children: content, ...extra },
  });
  screen.getByRole("textbox", { name: "Inside" }).focus();
  return { anchor, outside, onclose, ...r };
}

describe("Popover", () => {
  afterEach(() => {
    cleanup();
    document.body.replaceChildren();
  });

  it("is a dialog named by its label", () => {
    show();
    expect(screen.getByRole("dialog", { name: "Pick" })).toBeTruthy();
  });

  it("is a menu named by its label when asked", () => {
    show({ role: "menu" });
    expect(screen.getByRole("menu", { name: "Pick" })).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("closes on Esc, and keeps the key from the rest of the app", async () => {
    const { onclose } = show();
    const outer = vi.fn();
    window.addEventListener("keydown", outer);
    await fireEvent.keyDown(screen.getByRole("textbox"), { key: "Escape" });
    window.removeEventListener("keydown", outer);
    expect(onclose).toHaveBeenCalledOnce();
    expect(outer).not.toHaveBeenCalled();
  });

  it("closes on a press outside, not inside", async () => {
    const { onclose, outside } = show();
    await fireEvent.pointerDown(screen.getByRole("textbox"));
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(outside);
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("doesn't close on an outside press that `inside` claims, and closes on the others", async () => {
    const claimed = document.createElement("span");
    const { anchor, onclose, outside } = show({ inside: (t) => t === claimed });
    anchor.append(claimed);
    await fireEvent.pointerDown(claimed);
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(anchor);
    expect(onclose).toHaveBeenCalledOnce();
    await fireEvent.pointerDown(outside);
    expect(onclose).toHaveBeenCalledTimes(2);
  });

  it("gives the focus back to the anchor when removed with the focus inside", () => {
    const { anchor, unmount } = show();
    unmount();
    expect(document.activeElement).toBe(anchor);
  });

  it("gives the focus back to `restore` instead of the anchor when set", () => {
    const row = document.createElement("li");
    row.tabIndex = -1;
    document.body.append(row);
    const { anchor, unmount } = show({ restore: row });
    unmount();
    expect(document.activeElement).toBe(row);
    expect(document.activeElement).not.toBe(anchor);
  });

  it("follows the anchor while a box around it transitions, and only then", () => {
    vi.useFakeTimers({ toFake: ["requestAnimationFrame", "cancelAnimationFrame"] });
    /** Runs the next animation frame and the updates it made. */
    const frame = () => {
      vi.advanceTimersToNextFrame();
      flushSync();
    };
    const column = document.createElement("section");
    const anchor = document.createElement("button");
    column.append(anchor);
    document.body.append(column);
    let left = 40;
    anchor.getBoundingClientRect = () => ({ top: 100, bottom: 130, left }) as DOMRect;
    render(Popover, { props: { anchor, onclose: vi.fn(), label: "Pick", children: content } });
    const popover = screen.getByRole("dialog");
    expect(popover.style.left).toBe("40px");

    // A transition elsewhere (a hover) doesn't move the anchor: no following.
    document.body.append(document.createElement("p"));
    document.body.lastElementChild?.dispatchEvent(new Event("transitionrun", { bubbles: true }));
    left = 60;
    frame();
    expect(popover.style.left).toBe("40px");

    column.dispatchEvent(new Event("transitionrun", { bubbles: true }));
    left = 200;
    frame();
    expect(popover.style.left).toBe("200px");
    left = 300;
    frame();
    expect(popover.style.left).toBe("300px");

    column.dispatchEvent(new Event("transitionend", { bubbles: true }));
    frame(); // the last frame places it once more, then stops
    left = 400;
    frame();
    expect(popover.style.left).toBe("300px");
    vi.useRealTimers();
  });

  it("leaves the focus alone when it has moved elsewhere", () => {
    const { anchor, unmount } = show();
    const other = document.createElement("input");
    document.body.append(other);
    other.focus();
    unmount();
    expect(document.activeElement).toBe(other);
    expect(document.activeElement).not.toBe(anchor);
  });
});

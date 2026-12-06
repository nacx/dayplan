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

import { createRawSnippet } from "svelte";
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Popover from "./Popover.svelte";

const content = createRawSnippet(() => ({ render: () => "<input aria-label='Inside' />" }));

/** Renders a popover on a focusable anchor, with an input inside focused. */
function show(extra: { role?: "dialog" | "menu"; restore?: HTMLElement } = {}) {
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

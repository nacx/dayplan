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

import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { tick } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import NotesView from "./NotesView.svelte";

/** Renders the notes with spy callbacks; `focus` false unless given. */
function show(notes: string, focus = false) {
  const props = {
    notes,
    focus,
    onfocused: vi.fn(),
    onstartedit: vi.fn(),
    onclose: vi.fn(),
    ontick: vi.fn(),
    onopen: vi.fn(),
    onpointer: vi.fn(),
  };
  const r = render(NotesView, { props });
  return { ...props, ...r, view: screen.getByRole("group", { name: "Notes" }) };
}

describe("NotesView", () => {
  afterEach(() => {
    cleanup();
    getSelection()?.removeAllRanges();
  });

  it("renders the notes as Markdown (AC-1)", () => {
    const { view } = show("Some **bold** text");
    expect(view.querySelector("strong")?.textContent).toBe("bold");
    expect(view.textContent).toBe("Some bold text");
  });

  it("renders again when the notes change (AC-16)", async () => {
    const { view, rerender } = show("First");
    await rerender({ notes: "Second *one*" });
    expect(view.querySelector("em")?.textContent).toBe("one");
    expect(view.textContent).toBe("Second one");
  });

  it("keeps the focus on the notes when a focused link is rendered again", async () => {
    const { view, rerender } = show("[a](https://example.com/a)");
    screen.getByRole("link").focus();
    await rerender({ notes: "[b](https://example.com/b)" });
    expect(document.activeElement).toBe(view);
  });

  it("edits on a click on the text (AC-3)", async () => {
    const { onstartedit } = show("Click me");
    await fireEvent.click(screen.getByText("Click me"));
    expect(onstartedit).toHaveBeenCalledOnce();
  });

  it("doesn't edit on a click that ends a text selection inside (AC-18)", async () => {
    const { view, onstartedit } = show("Select me");
    const range = document.createRange();
    range.selectNodeContents(view);
    getSelection()?.addRange(range);
    await fireEvent.click(screen.getByText("Select me"));
    expect(onstartedit).not.toHaveBeenCalled();
  });

  it("opens a clicked link instead of navigating or editing", async () => {
    const { onstartedit, onopen } = show("See [site](https://example.com/a)");
    const link = screen.getByRole("link", { name: "site" });
    const click = new MouseEvent("click", { bubbles: true, cancelable: true });
    link.dispatchEvent(click);
    expect(click.defaultPrevented).toBe(true);
    expect(onopen).toHaveBeenCalledWith("https://example.com/a");
    expect(onstartedit).not.toHaveBeenCalled();
  });

  it.each([
    ["a Cmd+click", "click", { metaKey: true }],
    ["a Shift+click", "click", { shiftKey: true }],
    ["a middle click", "auxclick", { button: 1 }],
  ])("opens a link on %s instead of navigating", async (_, type, init) => {
    const { onstartedit, onopen } = show("See [site](https://example.com/a)");
    const link = screen.getByRole("link", { name: "site" });
    const e = new MouseEvent(type, { bubbles: true, cancelable: true, ...init });
    link.dispatchEvent(e);
    expect(e.defaultPrevented).toBe(true);
    expect(onopen).toHaveBeenCalledExactlyOnceWith("https://example.com/a");
    expect(onstartedit).not.toHaveBeenCalled();
  });

  it("opens nothing on another button's auxclick, and never navigates", async () => {
    const { onopen } = show("See [site](https://example.com/a)");
    const e = new MouseEvent("auxclick", { bubbles: true, cancelable: true, button: 2 });
    screen.getByRole("link", { name: "site" }).dispatchEvent(e);
    expect(e.defaultPrevented).toBe(true);
    expect(onopen).not.toHaveBeenCalled();
  });

  it("hands a clicked checkbox's line over and keeps it as rendered", async () => {
    const { onstartedit, ontick } = show("- [ ] one\n- [ ] two");
    const box = screen.getAllByRole("checkbox", { name: "Done" })[1] as HTMLInputElement;
    await fireEvent.click(box);
    expect(ontick).toHaveBeenCalledWith(1);
    expect(box.checked).toBe(false);
    expect(onstartedit).not.toHaveBeenCalled();
  });

  it("edits on Enter on the notes themselves (AC-4)", async () => {
    const { view, onstartedit, onclose } = show("Text");
    expect(await fireEvent.keyDown(view, { key: "Enter" })).toBe(false); // default prevented
    expect(onstartedit).toHaveBeenCalledOnce();
    await fireEvent.keyDown(view, { key: "Enter", metaKey: true });
    expect(onstartedit).toHaveBeenCalledOnce();
    expect(onclose).not.toHaveBeenCalled();
  });

  it.each([
    ["Escape", false],
    ["Enter", true],
  ])("closes on %s (shift %s), from the notes or a link inside", async (key, shiftKey) => {
    const { view, onclose, onstartedit } = show("[a](https://example.com/a)");
    expect(await fireEvent.keyDown(view, { key, shiftKey })).toBe(false);
    await fireEvent.keyDown(screen.getByRole("link"), { key, shiftKey });
    expect(onclose).toHaveBeenCalledTimes(2);
    expect(onstartedit).not.toHaveBeenCalled();
  });

  it("keeps Enter and Space on a link from the rest of the app", async () => {
    const { onstartedit, onopen } = show("[a](https://example.com/a)");
    const outer = vi.fn();
    window.addEventListener("keydown", outer);
    const enter = await fireEvent.keyDown(screen.getByRole("link"), { key: "Enter" });
    const space = await fireEvent.keyDown(screen.getByRole("link"), { key: " " });
    await fireEvent.keyDown(screen.getByRole("link"), { key: "j" });
    window.removeEventListener("keydown", outer);
    expect(outer).toHaveBeenCalledOnce(); // j only
    expect(onstartedit).not.toHaveBeenCalled();
    // Enter activates the link natively; Space neither scrolls nor opens it.
    expect(enter).toBe(true);
    expect(space).toBe(false);
    expect(onopen).not.toHaveBeenCalled();
  });

  it("keeps the native context menu off links only", () => {
    const { onopen } = show("See [site](https://example.com/a) and text");
    const onLink = new MouseEvent("contextmenu", { bubbles: true, cancelable: true, button: 2 });
    screen.getByRole("link", { name: "site" }).dispatchEvent(onLink);
    expect(onLink.defaultPrevented).toBe(true);
    expect(onopen).not.toHaveBeenCalled();
    const onText = new MouseEvent("contextmenu", { bubbles: true, cancelable: true, button: 2 });
    screen.getByRole("group", { name: "Notes" }).querySelector("p")!.dispatchEvent(onText);
    expect(onText.defaultPrevented).toBe(false);
  });

  it("takes the focus when asked, at mount or later", async () => {
    const first = show("Text", true);
    expect(document.activeElement).toBe(first.view);
    expect(first.onfocused).toHaveBeenCalledOnce();
    cleanup();

    const later = show("Text");
    expect(document.activeElement).not.toBe(later.view);
    await later.rerender({ focus: true });
    await tick();
    expect(document.activeElement).toBe(later.view);
    expect(later.onfocused).toHaveBeenCalledOnce();
  });

  it("reports the pointer down inside until it goes up anywhere", async () => {
    const { onpointer } = show("Text");
    await fireEvent.pointerDown(screen.getByText("Text"));
    expect(onpointer).toHaveBeenLastCalledWith(true);
    window.dispatchEvent(new Event("pointerup"));
    expect(onpointer).toHaveBeenLastCalledWith(false);
    window.dispatchEvent(new Event("pointercancel"));
    expect(onpointer).toHaveBeenCalledTimes(2);
  });
});

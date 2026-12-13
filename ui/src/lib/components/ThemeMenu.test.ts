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

import { cleanup, fireEvent, render, screen, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Effective, Theme } from "../theme";
import ThemeMenu from "./ThemeMenu.svelte";

describe("ThemeMenu", () => {
  afterEach(cleanup);

  const menu = () => screen.queryByRole("menu", { name: "Appearance" });
  const item = (name: string) => screen.getByRole("menuitemradio", { name });
  const show = (open: boolean, choice: Theme = "system", system: Effective = "light") => {
    const ontoggle = vi.fn();
    const onclose = vi.fn();
    const onchoose = vi.fn();
    render(ThemeMenu, { choice, system, open, ontoggle, onclose, onchoose });
    return { ontoggle, onclose, onchoose };
  };

  // AC-13: the button names the current choice and is a collapsed menu button while closed.
  it("names the current choice on the collapsed button", () => {
    show(false, "dark");
    const b = screen.getByRole("button", { name: "Appearance: Dark" });
    expect(b.getAttribute("aria-haspopup")).toBe("menu");
    expect(b.getAttribute("aria-expanded")).toBe("false");
    expect(menu()).toBeNull();
  });

  it("toggles on a click of the button", async () => {
    const { ontoggle } = show(false);
    await fireEvent.click(screen.getByRole("button", { name: "Appearance: System" }));
    expect(ontoggle).toHaveBeenCalledOnce();
  });

  // AC-13: open, three radio items, the current one checked and focused.
  it("lists the three choices with the current one checked and focused", () => {
    show(true, "light");
    const items = within(menu()!).getAllByRole("menuitemradio");
    expect(items.map((i) => i.getAttribute("aria-label"))).toEqual(["System", "Light", "Dark"]);
    expect(items.map((i) => i.getAttribute("aria-checked"))).toEqual(["false", "true", "false"]);
    expect(document.activeElement).toBe(item("Light"));
  });

  it("says what macOS shows now on System's row", () => {
    show(true, "dark", "light");
    expect(item("System").textContent).toContain("Light now");
  });

  it("moves with the arrows, Home and End, and chooses with Enter", async () => {
    const { onchoose, onclose } = show(true, "system");
    await fireEvent.keyDown(item("System"), { key: "ArrowDown" });
    expect(document.activeElement).toBe(item("Light"));
    await fireEvent.keyDown(item("Light"), { key: "End" });
    expect(document.activeElement).toBe(item("Dark"));
    await fireEvent.keyDown(item("Dark"), { key: "ArrowDown" }); // no wrap
    expect(document.activeElement).toBe(item("Dark"));
    await fireEvent.keyDown(item("Dark"), { key: "Home" });
    await fireEvent.keyDown(item("System"), { key: "ArrowUp" });
    expect(document.activeElement).toBe(item("System"));
    await fireEvent.keyDown(item("System"), { key: "End" });
    await fireEvent.keyDown(item("Dark"), { key: "Enter" });
    expect(onchoose).toHaveBeenCalledExactlyOnceWith("dark");
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("chooses with Space and with a click", async () => {
    const space = show(true, "system");
    await fireEvent.keyDown(item("System"), { key: "ArrowDown" });
    await fireEvent.keyDown(item("Light"), { key: " " });
    expect(space.onchoose).toHaveBeenCalledExactlyOnceWith("light");
    cleanup();
    const click = show(true, "system");
    await fireEvent.click(item("Dark"));
    expect(click.onchoose).toHaveBeenCalledExactlyOnceWith("dark");
    expect(click.onclose).toHaveBeenCalledOnce();
  });

  it("only closes when the current choice is picked", async () => {
    const { onchoose, onclose } = show(true, "dark");
    await fireEvent.click(item("Dark"));
    expect(onchoose).not.toHaveBeenCalled();
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("keeps every key but Esc from the rest of the app", async () => {
    const { onclose } = show(true);
    const outside = vi.fn();
    window.addEventListener("keydown", outside);
    try {
      for (const key of ["x", "?", "ArrowLeft", "Backspace"]) {
        await fireEvent.keyDown(item("System"), { key });
      }
      await fireEvent.keyDown(item("System"), { key: "Backspace", metaKey: true });
      expect(outside).not.toHaveBeenCalled();
      await fireEvent.keyDown(item("System"), { key: "Escape" });
      expect(onclose).toHaveBeenCalledOnce();
    } finally {
      window.removeEventListener("keydown", outside);
    }
  });

  it("closes on a press outside, not on the button", async () => {
    const { onclose } = show(true);
    await fireEvent.pointerDown(screen.getByRole("button", { name: "Appearance: System" }));
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(document.body);
    expect(onclose).toHaveBeenCalledOnce();
  });
});

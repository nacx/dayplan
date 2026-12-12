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
import ShortcutHelp from "./ShortcutHelp.svelte";

describe("ShortcutHelp", () => {
  afterEach(cleanup);

  const button = () => screen.getByRole("button", { name: "Keyboard shortcuts" });
  const panel = () => screen.queryByRole("dialog", { name: "Keyboard shortcuts" });
  const show = (open: boolean, mode: "list" | "week" | "month" = "list") => {
    const ontoggle = vi.fn();
    const onclose = vi.fn();
    render(ShortcutHelp, { mode, open, ontoggle, onclose });
    return { ontoggle, onclose };
  };

  // AC-1, AC-9: closed, only the button shows, collapsed.
  it("shows only the collapsed button while closed", () => {
    show(false);
    expect(button().getAttribute("aria-expanded")).toBe("false");
    expect(panel()).toBeNull();
  });

  // AC-2, AC-9: open, the panel lists the view's groups and the button is expanded.
  it("shows the view's groups while open", () => {
    show(true);
    expect(button().getAttribute("aria-expanded")).toBe("true");
    const p = panel()!;
    const headings = within(p)
      .getAllByRole("heading")
      .map((h) => h.textContent);
    expect(headings).toEqual(["Move", "Edit", "Status", "View"]);
    const terms = [...p.querySelectorAll("dt")].map((d) => d.textContent);
    const labels = [...p.querySelectorAll("dd")].map((d) => d.textContent);
    expect(labels[terms.indexOf("⇧S")]).toBe("pick status");
    expect(labels[terms.indexOf("?")]).toBe("shortcuts");
  });

  // AC-3: the month lists Shift+↑/↓ and names its step.
  it("lists the month's keys in the month", () => {
    show(true, "month");
    const p = panel()!;
    expect(p.textContent).toContain("Month");
    const labels = [...p.querySelectorAll("dd")].map((d) => d.textContent);
    expect(labels).toContain("week");
    expect(labels).toContain("month");
  });

  it("toggles on a click of the button", async () => {
    const { ontoggle } = show(false);
    await fireEvent.click(button());
    expect(ontoggle).toHaveBeenCalledOnce();
  });

  // AC-6: a press outside closes it; a press on the button is its own toggle, not outside.
  it("closes on a press outside, not on the button", async () => {
    const { onclose } = show(true);
    await fireEvent.pointerDown(button());
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.pointerDown(document.body);
    expect(onclose).toHaveBeenCalledOnce();
  });
});

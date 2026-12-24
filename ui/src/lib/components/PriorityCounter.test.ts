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
import { Priority } from "../../gen/dayplan/v1/planner_pb";
import type { PriorityCounts } from "../priority";
import PriorityCounter from "./PriorityCounter.svelte";

describe("PriorityCounter", () => {
  afterEach(cleanup);

  const group = () => screen.queryByRole("group", { name: "Filter by priority" });
  const level = (l: string) => document.querySelector<HTMLElement>(`.level[data-priority="${l}"]`)!;
  const ZERO: PriorityCounts = { high: 0, medium: 0, low: 0, none: 0 };
  const show = (counts: Partial<PriorityCounts>, active: Priority[] = [], ontoggle = vi.fn()) =>
    render(PriorityCounter, { counts: { ...ZERO, ...counts }, active: new Set(active), ontoggle });

  // unified-filters: the counter always shows in the filter strip, zeros included.
  it("renders when every level is 0 and no level is active", () => {
    show({});
    expect(group()).not.toBeNull();
  });

  // priority-filter AC-9: the counter stays while filtering, even when every count is 0.
  it("renders with every level 0 while a level is active", () => {
    show({}, [Priority.HIGH]);
    expect(group()).not.toBeNull();
  });

  // priority-filter AC-4: none counts too, so a view of tasks without a priority shows it.
  it("renders when only none has open tasks", () => {
    show({ none: 2 });
    expect(group()).not.toBeNull();
  });

  it("shows all four levels in order, zeros included, beside a non-zero one", () => {
    show({ high: 2 });
    const levels = [...group()!.querySelectorAll<HTMLElement>(".level")];
    expect(levels.map((l) => l.dataset.priority)).toEqual(["high", "medium", "low", "none"]);
    expect(levels.map((l) => l.textContent?.trim())).toEqual(["2", "0", "0", "0"]);
  });

  it("names each level as a filter button, singular for 1", () => {
    show({ high: 2, medium: 1, none: 3 });
    const g = group()!;
    const button = (name: string) => within(g).getByRole("button", { name });
    expect(button("Filter by high priority: 2 open tasks")).toBe(level("high"));
    expect(button("Filter by medium priority: 1 open task")).toBe(level("medium"));
    expect(button("Filter by low priority: 0 open tasks")).toBe(level("low"));
    expect(button("Filter by no priority: 3 open tasks")).toBe(level("none"));
    expect(level("high").title).toBe("High priority (3)");
    expect(level("none").title).toBe("No priority (0)");
  });

  it.each([
    [[], [false, false, false, false]],
    [[Priority.HIGH], [true, false, false, false]],
    [[Priority.LOW], [false, false, true, false]],
    [[Priority.UNSPECIFIED], [false, false, false, true]],
    // unified-filters: multi-select presses every active level.
    [
      [Priority.HIGH, Priority.UNSPECIFIED],
      [true, false, false, true],
    ],
  ])("with %j active, presses exactly those levels", (active, want) => {
    show({ high: 1 }, active);
    const pressed = within(group()!)
      .getAllByRole("button")
      .map((b) => b.getAttribute("aria-pressed") === "true");
    expect(pressed).toEqual(want);
    expect(group()!.classList.contains("active")).toBe(active.length > 0);
  });

  it("toggles the clicked level", async () => {
    const ontoggle = vi.fn();
    show({ high: 1, none: 1 }, [Priority.HIGH], ontoggle);
    await fireEvent.click(level("high"));
    await fireEvent.click(level("none"));
    expect(ontoggle.mock.calls).toEqual([[Priority.HIGH], [Priority.UNSPECIFIED]]);
  });

  it("is a group of plain buttons, reachable with Tab", () => {
    show({ high: 1 });
    const buttons = within(group()!).getAllByRole("button");
    expect(buttons).toHaveLength(4);
    for (const b of buttons) {
      expect(b.tagName).toBe("BUTTON");
      expect(b.getAttribute("type")).toBe("button");
      expect(b.hasAttribute("tabindex")).toBe(false);
    }
  });
});

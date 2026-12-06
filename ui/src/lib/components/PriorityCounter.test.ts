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

import { cleanup, render, screen, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import PriorityCounter from "./PriorityCounter.svelte";

describe("PriorityCounter", () => {
  afterEach(cleanup);

  const group = () => screen.queryByRole("group", { name: "Open tasks by priority" });
  const level = (l: string) => document.querySelector<HTMLElement>(`.level[data-priority="${l}"]`)!;

  it("renders nothing when every level is 0", () => {
    render(PriorityCounter, { counts: { high: 0, medium: 0, low: 0, none: 0 } });
    expect(group()).toBeNull();
  });

  it("shows all three levels in order, zeros included, beside a non-zero one", () => {
    render(PriorityCounter, { counts: { high: 2, medium: 0, low: 0, none: 0 } });
    expect(group()).not.toBeNull();
    const levels = [...group()!.querySelectorAll<HTMLElement>(".level")];
    expect(levels.map((l) => l.dataset.priority)).toEqual(["high", "medium", "low"]);
    expect(levels.map((l) => l.textContent?.trim())).toEqual(["2", "0", "0"]);
  });

  it("names each level, singular for 1", () => {
    render(PriorityCounter, { counts: { high: 2, medium: 1, low: 0, none: 0 } });
    const g = group()!;
    expect(within(g).getByRole("img", { name: "2 high priority open tasks" })).toBe(level("high"));
    expect(within(g).getByRole("img", { name: "1 medium priority open task" })).toBe(
      level("medium"),
    );
    expect(within(g).getByRole("img", { name: "0 low priority open tasks" })).toBe(level("low"));
    expect(level("high").title).toBe("2 high priority open tasks");
  });

  it("has nothing focusable", () => {
    render(PriorityCounter, { counts: { high: 1, medium: 1, low: 1, none: 0 } });
    const focusable = group()!.querySelectorAll(
      "button, a[href], input, select, textarea, [tabindex]",
    );
    expect(focusable).toHaveLength(0);
    expect(group()!.hasAttribute("tabindex")).toBe(false);
  });
});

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
import type { StatusKey } from "../status";
import StatusCounter from "./StatusCounter.svelte";

afterEach(cleanup);

const ZERO: Record<StatusKey, number> = {
  todo: 0,
  doing: 0,
  feedback: 0,
  review: 0,
  followup: 0,
  blocked: 0,
  done: 0,
};

describe("StatusCounter", () => {
  const group = () => screen.getByRole("group", { name: "Filter by status" });
  const show = (
    counts: Partial<Record<StatusKey, number>>,
    active: StatusKey[] = [],
    ontoggle = vi.fn(),
  ) => render(StatusCounter, { counts: { ...ZERO, ...counts }, active: new Set(active), ontoggle });

  it("shows the seven statuses in picker order, zeros included", () => {
    show({ blocked: 2, done: 1 });
    const buttons = within(group()).getAllByRole("button");
    expect(buttons.map((b) => b.dataset.status)).toEqual([
      "todo",
      "doing",
      "feedback",
      "review",
      "followup",
      "blocked",
      "done",
    ]);
    expect(buttons.map((b) => b.textContent?.trim())).toEqual(["0", "0", "0", "0", "0", "2", "1"]);
  });

  it("names each status as a filter button, singular for 1, its tooltip the status", () => {
    show({ followup: 2, done: 1 });
    const g = group();
    const followup = within(g).getByRole("button", { name: "Filter by Needs follow-up: 2 tasks" });
    expect(followup.title).toBe("Needs follow-up");
    within(g).getByRole("button", { name: "Filter by Done: 1 task" });
  });

  it("presses exactly the selected statuses and fades the others", () => {
    show({}, ["blocked", "done"]);
    const pressed = within(group())
      .getAllByRole("button")
      .filter((b) => b.getAttribute("aria-pressed") === "true")
      .map((b) => b.dataset.status);
    expect(pressed).toEqual(["blocked", "done"]);
    expect(group().classList.contains("active")).toBe(true);
  });

  it("toggles the clicked status", async () => {
    const ontoggle = vi.fn();
    show({}, [], ontoggle);
    await fireEvent.click(within(group()).getByRole("button", { name: /Blocked/ }));
    expect(ontoggle).toHaveBeenCalledExactlyOnceWith("blocked");
  });
});

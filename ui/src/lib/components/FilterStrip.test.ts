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
import { afterEach, describe, expect, it, vi } from "vitest";
import { Priority } from "../../gen/dayplan/v1/planner_pb";
import type { FilterCounts } from "../filter-rules";
import { Grace } from "../grace.svelte";
import { TaskFilters } from "../task-filters.svelte";
import FilterStrip from "./FilterStrip.svelte";

afterEach(cleanup);

const COUNTS: FilterCounts = {
  priority: { high: 1, medium: 0, low: 2, none: 0 },
  status: { todo: 2, doing: 0, feedback: 0, review: 0, followup: 1, blocked: 0, done: 3 },
};

describe("FilterStrip", () => {
  it("holds the priority and status filters, and toggles them", async () => {
    const filters = new TaskFilters(new Grace());
    render(FilterStrip, { counts: COUNTS, filters, onclear: vi.fn() });
    screen.getByRole("group", { name: "Filter by priority" });
    screen.getByRole("group", { name: "Filter by status" });
    await fireEvent.click(screen.getByRole("button", { name: /Filter by low priority/ }));
    await fireEvent.click(screen.getByRole("button", { name: /Filter by Done/ }));
    expect([...filters.priorities]).toEqual([Priority.LOW]);
    expect([...filters.statuses]).toEqual(["done"]);
  });

  it("offers Clear, enabled only while a filter is active", async () => {
    const filters = new TaskFilters(new Grace());
    const onclear = vi.fn();
    render(FilterStrip, { counts: COUNTS, filters, onclear });
    const clear = screen.getByRole("button", { name: "Clear" });
    expect(clear).toHaveProperty("disabled", true);
    await fireEvent.click(screen.getByRole("button", { name: /Filter by To do/ }));
    expect(clear).toHaveProperty("disabled", false);
    await fireEvent.click(clear);
    expect(onclear).toHaveBeenCalledOnce();
  });
});

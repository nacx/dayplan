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
import MiniCalendar from "./MiniCalendar.svelte";

/** Tue Dec 1 2026 (today in these tests). */
const TODAY = new Date(2026, 11, 1);

function show(selected: Date | null = null, month: Date = TODAY) {
  const onpick = vi.fn();
  render(MiniCalendar, { props: { month, selected, min: TODAY, onpick } });
  return { onpick };
}

const day = (name: string) => screen.getByRole("button", { name });

describe("MiniCalendar", () => {
  afterEach(cleanup);

  it("shows the month's days, the earlier ones disabled", () => {
    show();
    expect(screen.getByText("December 2026")).toBeTruthy();
    expect(screen.getAllByRole("button", { name: /December/ })).toHaveLength(31);
    expect(screen.queryByRole("button", { name: "Monday, November 30" })).toBeNull();
    expect((day("Tuesday, December 1") as HTMLButtonElement).disabled).toBe(false);
    expect(day("Tuesday, December 1").classList.contains("today")).toBe(true);
    expect((day("Wednesday, December 2") as HTMLButtonElement).disabled).toBe(false);
  });

  it("picks a day and shows the picked one pressed", async () => {
    const { onpick } = show(new Date(2026, 11, 8));
    expect(day("Tuesday, December 8").getAttribute("aria-pressed")).toBe("true");
    expect(day("Wednesday, December 9").getAttribute("aria-pressed")).toBe("false");
    await fireEvent.click(day("Thursday, December 10"));
    expect(onpick).toHaveBeenCalledExactlyOnceWith(new Date(2026, 11, 10));
  });

  it("steps a month ahead and back, never before today's month", async () => {
    show();
    const prev = screen.getByRole("button", { name: "Previous month" }) as HTMLButtonElement;
    expect(prev.disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: "Next month" }));
    expect(screen.getByText("January 2027")).toBeTruthy();
    expect((day("Friday, January 1") as HTMLButtonElement).disabled).toBe(false);
    expect(prev.disabled).toBe(false);
    await fireEvent.click(prev);
    expect(screen.getByText("December 2026")).toBeTruthy();
  });

  it("disables every day of an earlier month", () => {
    show(null, new Date(2026, 10, 15));
    const days = screen.getAllByRole("button", { name: /November/ }) as HTMLButtonElement[];
    expect(days).toHaveLength(30);
    expect(days.every((b) => b.disabled)).toBe(true);
  });
});

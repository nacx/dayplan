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

import { create } from "@bufbuild/protobuf";
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { tick } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SeriesSchema, TaskSchema, type Task } from "../../gen/dayplan/v1/planner_pb";
import { DayOfWeek } from "../../gen/google/type/dayofweek_pb";
import { toPbDate } from "../day";
import { ruleToProto, type Rule } from "../recurrence";
import type { TaskStore } from "../stores/tasks.svelte";
import RepeatPopover from "./RepeatPopover.svelte";

/** Tuesday, December 1st. */
const TUE = new Date(2026, 11, 1);

const task = (seriesId = "") =>
  create(TaskSchema, { id: "a", title: "Water plants", day: toPbDate(TUE), seriesId });

/** A store double whose task repeats by `rule` (doesn't repeat when unset). */
function fakeStore(rule?: Rule) {
  const series = rule && create(SeriesSchema, { id: "s", recurrence: ruleToProto(rule) });
  return {
    seriesOf: vi.fn((t: Task) => (t.seriesId && series) || undefined),
    ruleOf: vi.fn((t: Task) => (t.seriesId && rule) || undefined),
    setRecurrence: vi.fn(),
    stopRecurrence: vi.fn(),
  };
}

function show(rule?: Rule) {
  const store = fakeStore(rule);
  const anchor = document.createElement("li");
  anchor.tabIndex = -1;
  document.body.append(anchor);
  const onclose = vi.fn();
  render(RepeatPopover, {
    props: {
      store: store as unknown as TaskStore,
      task: task(rule ? "s" : ""),
      anchor,
      onclose,
    },
  });
  return { store, onclose, anchor };
}

const radio = (name: RegExp) => screen.getByRole("radio", { name });
const focused = () => document.activeElement as HTMLElement;

/** Presses `key` on the focused element and lets the popover update. */
async function press(key: string, init: KeyboardEventInit = {}) {
  fireEvent.keyDown(focused(), { key, ...init });
  await tick();
  await tick();
}

describe("RepeatPopover", () => {
  afterEach(() => {
    cleanup();
    document.body.replaceChildren();
  });

  it("is the dialog named after the task, with the six kinds and their keys", () => {
    show();
    expect(screen.getByRole("dialog", { name: "Repeat Water plants" })).toBeDefined();
    const kinds = ["Daily", "Weekdays", "Weekly on…", "Every N days", "Every N weeks"];
    for (const [i, name] of [...kinds, "Monthly on day…"].entries()) {
      // The key cap shows but is not part of the name.
      expect(screen.getByRole("radio", { name }).textContent).toContain(String(i + 1));
    }
    expect(screen.getAllByRole("radio")).toHaveLength(6);
    expect(screen.getByRole("radiogroup", { name: "Repeat" })).toBeDefined();
  });

  it("opens a plain task on Daily, nothing checked, without Stop repeating", () => {
    show();
    expect(focused()).toBe(radio(/^Daily/));
    expect(screen.getAllByRole("radio").filter((r) => r.ariaChecked === "true")).toHaveLength(0);
    expect(screen.getByText("Not repeating")).toBeDefined();
    expect(screen.queryByRole("button", { name: "Stop repeating" })).toBeNull();
  });

  it("applies Daily with 1 and Weekdays with 2, closing", async () => {
    const { store, onclose } = show();
    await press("1");
    expect(store.setRecurrence).toHaveBeenCalledWith("a", { kind: "daily" });
    expect(onclose).toHaveBeenCalledOnce();
    cleanup();

    const second = show();
    await press("2");
    expect(second.store.setRecurrence).toHaveBeenCalledWith("a", { kind: "weekdays" });
    expect(second.onclose).toHaveBeenCalledOnce();
  });

  it("opens every N days with 4, its field focused and selected; a typed number and Enter set it", async () => {
    const { store, onclose } = show();
    await press("4");
    expect(radio(/^Every N days/).ariaChecked).toBe("true");
    const field = screen.getByRole("textbox", { name: "Every how many" }) as HTMLInputElement;
    expect(focused()).toBe(field);
    expect(field.value).toBe("2");
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, 1]);
    expect(store.setRecurrence).not.toHaveBeenCalled();

    // Keys in the field are text: a digit is not a kind's key.
    fireEvent.keyDown(field, { key: "3" });
    expect(radio(/^Every N days/).ariaChecked).toBe("true");
    await fireEvent.input(field, { target: { value: "3" } });
    // A non-digit after it leaves the number unchanged, and the field shows only the digits.
    await fireEvent.input(field, { target: { value: "3a" } });
    expect(field.value).toBe("3");
    await press("Enter");
    expect(store.setRecurrence).toHaveBeenCalledWith("a", { kind: "everyNDays", n: 3 });
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("steps every N weeks with −/+ within its bounds and names the anchor weekday", async () => {
    const { store } = show({ kind: "everyNWeeks", n: 52 });
    expect(radio(/^Every N weeks/).ariaChecked).toBe("true");
    expect(focused()).toBe(radio(/^Every N weeks/));
    const field = screen.getByRole("textbox", { name: "Every how many" }) as HTMLInputElement;
    expect(field.value).toBe("52");
    expect(screen.getByText(/weeks, Tue/)).toBeDefined();
    await fireEvent.click(screen.getByRole("button", { name: "One more" }));
    expect(field.value).toBe("52");
    await fireEvent.click(screen.getByRole("button", { name: "One less" }));
    await fireEvent.click(screen.getByRole("button", { name: "Set" }));
    expect(store.setRecurrence).toHaveBeenCalledWith("a", { kind: "everyNWeeks", n: 51 });
  });

  it("opens a weekly task with its days pressed; toggles change the days Set applies", async () => {
    const { store } = show({ kind: "weekly", days: [DayOfWeek.MONDAY, DayOfWeek.THURSDAY] });
    expect(focused()).toBe(radio(/^Weekly on/));
    expect(screen.getByText("Mon Thu")).toBeDefined();
    const day = (name: string) => screen.getByRole("button", { name });
    expect(day("Monday").ariaPressed).toBe("true");
    expect(day("Tuesday").ariaPressed).toBe("false");
    expect(day("Thursday").ariaPressed).toBe("true");

    await fireEvent.click(day("Thursday"));
    await fireEvent.click(day("Tuesday"));
    day("Tuesday").focus();
    await press("Enter");
    expect(store.setRecurrence).toHaveBeenCalledWith("a", {
      kind: "weekly",
      days: [DayOfWeek.MONDAY, DayOfWeek.TUESDAY],
    });
  });

  it("can't set a weekly cadence without days or a month day out of range", async () => {
    const { store } = show({ kind: "weekly", days: [DayOfWeek.MONDAY] });
    await fireEvent.click(screen.getByRole("button", { name: "Monday" }));
    expect((screen.getByRole("button", { name: "Set" }) as HTMLButtonElement).disabled).toBe(true);
    await press("6");
    const field = screen.getByRole("textbox", { name: "Day of the month" }) as HTMLInputElement;
    expect(field.value).toBe("1"); // the task's day of the month
    await fireEvent.input(field, { target: { value: "32" } });
    await press("Enter");
    await fireEvent.input(field, { target: { value: "" } });
    await press("Enter");
    expect(store.setRecurrence).not.toHaveBeenCalled();
    await fireEvent.input(field, { target: { value: "3x1" } });
    expect(field.value).toBe("31");
    await press("Enter");
    expect(store.setRecurrence).toHaveBeenCalledWith("a", { kind: "monthly", day: 31 });
  });

  it("stops a repeating task with s", async () => {
    const { store, onclose } = show({ kind: "daily" });
    expect(radio(/^Daily/).ariaChecked).toBe("true");
    expect(screen.getByRole("button", { name: "Stop repeating" })).toBeDefined();
    await press("s");
    expect(store.stopRecurrence).toHaveBeenCalledWith("a");
    expect(store.setRecurrence).not.toHaveBeenCalled();
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("ignores s on a task that doesn't repeat", async () => {
    const { store, onclose } = show();
    await press("s");
    expect(store.stopRecurrence).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("moves through the kinds with ↑/↓, wrapping, without applying", async () => {
    const { store } = show();
    await press("ArrowUp");
    expect(focused()).toBe(radio(/^Monthly/));
    expect(radio(/^Monthly/).ariaChecked).toBe("true");
    await press("ArrowDown");
    expect(focused()).toBe(radio(/^Daily/));
    await press("ArrowDown");
    expect(focused()).toBe(radio(/^Weekdays/));
    expect(radio(/^Weekdays/).tabIndex).toBe(0);
    expect(radio(/^Daily/).tabIndex).toBe(-1);
    expect(store.setRecurrence).not.toHaveBeenCalled();
  });

  it("cycles Tab inside the popover", async () => {
    show({ kind: "monthly", day: 15 });
    const start = radio(/^Monthly/);
    expect(focused()).toBe(start);
    await press("Tab");
    expect(focused()).toBe(screen.getByRole("textbox", { name: "Day of the month" }));
    await press("Tab");
    expect(focused()).toBe(screen.getByRole("button", { name: "Set" }));
    await press("Tab");
    expect(focused()).toBe(screen.getByRole("button", { name: "Stop repeating" }));
    await press("Tab");
    expect(focused()).toBe(start);
    await press("Tab", { shiftKey: true });
    expect(focused()).toBe(screen.getByRole("button", { name: "Stop repeating" }));
  });

  it("keeps its keys from the list and closes on Esc", async () => {
    const { onclose } = show();
    const seen = vi.fn();
    window.addEventListener("keydown", seen);
    try {
      await press("j");
      await press("x");
      await press("Tab");
      expect(seen).not.toHaveBeenCalled();
      await press("Escape");
      expect(onclose).toHaveBeenCalledOnce();
    } finally {
      window.removeEventListener("keydown", seen);
    }
  });
});

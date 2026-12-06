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
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TaskSchema } from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import { fakeShell } from "../shell";
import type { TaskStore } from "../stores/tasks.svelte";
import ReminderPopover from "./ReminderPopover.svelte";

/** Tue Dec 1 2026 at h:m, local time. */
const dec = (d: number, h: number, m = 0) => new Date(2026, 11, d, h, m);
const NOW = dec(1, 14, 20);

/** A store double: the task's reminder is `reminder`. */
function fakeStore(reminder?: Date) {
  return {
    reminderOf: vi.fn(() => reminder),
    setReminder: vi.fn(),
    clearReminder: vi.fn(),
  };
}

function show(store = fakeStore(), shell = fakeShell(), title = "Call Ann") {
  const anchor = document.createElement("li");
  anchor.tabIndex = -1;
  document.body.append(anchor);
  const onclose = vi.fn();
  const task = create(TaskSchema, { id: "t1", title, day: toPbDate(dec(1, 0)) });
  const props = { store: store as unknown as TaskStore, task, anchor, shell, now: NOW, onclose };
  const { rerender } = render(ReminderPopover, { props });
  /** Moves the clock to at and ticks the minute, as the app's Minute does. */
  const tick = async (at: Date) => {
    vi.setSystemTime(at);
    await rerender({ ...props, now: at });
  };
  return {
    store,
    shell,
    onclose,
    tick,
    list: screen.getByRole("listbox", { name: "Quick choices" }),
  };
}

const options = () => screen.getAllByRole("option");
const button = (name: string) => screen.getByRole("button", { name }) as HTMLButtonElement;

describe("ReminderPopover", () => {
  beforeEach(() => vi.useFakeTimers({ now: NOW, toFake: ["Date"] }));
  afterEach(() => {
    cleanup();
    document.body.replaceChildren();
    vi.useRealTimers();
  });

  it("opens on the chips with each choice's time, the first one highlighted", () => {
    const { list } = show();
    expect(document.activeElement).toBe(list);
    expect(options().map((o) => o.getAttribute("aria-label"))).toEqual([
      "In 1 hour, Tue, Dec 1 at 15:20",
      "Later today, Tue, Dec 1 at 18:00",
      "Tomorrow, Wed, Dec 2 at 09:00",
      "Next week, Mon, Dec 7 at 09:00",
    ]);
    expect(options()[0].textContent).toContain("15:20");
    expect(list.getAttribute("aria-activedescendant")).toBe(options()[0].id);
    expect(screen.getByText("Remind me")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Remove reminder/ })).toBeNull();
  });

  it("moves through the 2×2 grid with the arrows and picks with Enter", async () => {
    const { list, store, onclose } = show();
    await fireEvent.keyDown(list, { key: "ArrowDown" });
    expect(options()[2].getAttribute("aria-selected")).toBe("true");
    await fireEvent.keyDown(list, { key: "ArrowRight" });
    expect(options()[3].getAttribute("aria-selected")).toBe("true");
    await fireEvent.keyDown(list, { key: "ArrowRight" });
    expect(options()[3].getAttribute("aria-selected")).toBe("true");
    await fireEvent.keyDown(list, { key: "ArrowUp" });
    await fireEvent.keyDown(list, { key: "ArrowLeft" });
    expect(options()[0].getAttribute("aria-selected")).toBe("true");
    await fireEvent.keyDown(list, { key: "ArrowRight" });
    await fireEvent.keyDown(list, { key: "Enter" });
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(1, 18));
    expect(onclose).toHaveBeenCalledOnce();
  });

  it.each([
    ["1", dec(1, 15, 20)],
    ["2", dec(1, 18)],
    ["3", dec(2, 9)],
    ["4", dec(7, 9)],
  ])("picks with %s", async (key, want) => {
    const { list, store } = show();
    await fireEvent.keyDown(list, { key });
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", want);
  });

  it("picks on a click, timed at the moment of the pick", async () => {
    const { store } = show();
    vi.setSystemTime(dec(1, 14, 25));
    await fireEvent.click(options()[0]);
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(1, 15, 25));
  });

  it("offers three choices from 17:00, keyed 1–3", async () => {
    vi.setSystemTime(dec(1, 17));
    const { list, store } = show();
    expect(options().map((o) => o.getAttribute("aria-label"))).toEqual([
      "In 1 hour, Tue, Dec 1 at 18:00",
      "Tomorrow, Wed, Dec 2 at 09:00",
      "Next week, Mon, Dec 7 at 09:00",
    ]);
    await fireEvent.keyDown(list, { key: "4" });
    expect(store.setReminder).not.toHaveBeenCalled();
    await fireEvent.keyDown(list, { key: "3" });
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(7, 9));
  });

  it("keeps the highlighted choice when Later today drops out at 17:00", async () => {
    vi.setSystemTime(dec(1, 16, 59));
    const { list, store, tick } = show();
    await fireEvent.keyDown(list, { key: "ArrowDown" });
    await fireEvent.keyDown(list, { key: "ArrowRight" });
    expect(options()[3].getAttribute("aria-selected")).toBe("true");

    await tick(dec(1, 17));
    expect(options()).toHaveLength(3);
    expect(options()[2].getAttribute("aria-selected")).toBe("true");
    expect(list.getAttribute("aria-activedescendant")).toBe(options()[2].id);
    await fireEvent.keyDown(list, { key: "Enter" });
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(7, 9));
  });

  it("highlights the first choice when the highlighted one drops out", async () => {
    vi.setSystemTime(dec(1, 16, 59));
    const { list, tick } = show();
    await fireEvent.keyDown(list, { key: "ArrowRight" });
    expect(options()[1].getAttribute("aria-selected")).toBe("true");

    await tick(dec(1, 17));
    expect(options()[0].getAttribute("aria-selected")).toBe("true");
    expect(list.getAttribute("aria-activedescendant")).toBe(options()[0].id);
  });

  it("names a task without a title Untitled task", () => {
    show(fakeStore(), fakeShell(), "");
    expect(screen.getByRole("dialog", { name: "Reminder for Untitled task" })).toBeTruthy();
  });

  it("removes the reminder with Backspace or a click, and shows it in the head", async () => {
    const store = fakeStore(dec(8, 9));
    const { list, onclose } = show(store);
    expect(screen.getByText("Remind me · Tue, Dec 8 at 09:00")).toBeTruthy();
    await fireEvent.keyDown(list, { key: "Backspace" });
    expect(store.clearReminder).toHaveBeenCalledExactlyOnceWith("t1");
    expect(onclose).toHaveBeenCalledOnce();
    await fireEvent.click(button("Remove reminder"));
    expect(store.clearReminder).toHaveBeenCalledTimes(2);
  });

  it("does nothing on Backspace without a reminder", async () => {
    const { list, store, onclose } = show();
    await fireEvent.keyDown(list, { key: "Backspace" });
    expect(store.clearReminder).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
  });

  it("keeps its keys from the view behind, but lets Esc close it", async () => {
    const seen = vi.fn();
    window.addEventListener("keydown", seen);
    const { list, onclose } = show();
    await fireEvent.keyDown(list, { key: "x" });
    await fireEvent.keyDown(list, { key: "z", metaKey: true });
    expect(seen).not.toHaveBeenCalled();
    await fireEvent.keyDown(list, { key: "Escape" });
    expect(onclose).toHaveBeenCalledOnce();
    window.removeEventListener("keydown", seen);
  });

  it("sets a custom date and time only in the future", async () => {
    const { store, onclose } = show();
    const set = button("Set");
    expect(set.disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: "Tuesday, December 1" }));
    const time = screen.getByLabelText("Time") as HTMLInputElement;
    expect(time.value).toBe("09:00");
    expect(set.disabled).toBe(true);
    await fireEvent.click(set);
    expect(store.setReminder).not.toHaveBeenCalled();
    await fireEvent.input(time, { target: { value: "14:20" } });
    expect(set.disabled).toBe(true);
    await fireEvent.click(button("15 minutes later"));
    expect(time.value).toBe("14:35");
    expect(set.disabled).toBe(false);
    await fireEvent.click(set);
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(1, 14, 35));
    expect(onclose).toHaveBeenCalledOnce();
  });

  it("sets the custom time with Enter in the field and steps it back", async () => {
    const { store } = show();
    await fireEvent.click(screen.getByRole("button", { name: "Thursday, December 3" }));
    const time = screen.getByLabelText("Time") as HTMLInputElement;
    await fireEvent.click(button("15 minutes earlier"));
    expect(time.value).toBe("08:45");
    await fireEvent.keyDown(time, { key: "1" });
    expect(store.setReminder).not.toHaveBeenCalled();
    await fireEvent.keyDown(time, { key: "Enter" });
    expect(store.setReminder).toHaveBeenCalledExactlyOnceWith("t1", dec(3, 8, 45));
  });

  it("starts the custom fields at the task's reminder", () => {
    show(fakeStore(dec(8, 16, 30)));
    expect((screen.getByLabelText("Time") as HTMLInputElement).value).toBe("16:30");
    expect(
      screen.getByRole("button", { name: "Tuesday, December 8" }).getAttribute("aria-pressed"),
    ).toBe("true");
    expect(button("Set").disabled).toBe(false);
  });

  it("asks the shell on open and hints when notifications are off", async () => {
    const shell = fakeShell();
    const check = vi.spyOn(shell, "checkNotifications");
    const settings = vi.spyOn(shell, "openNotificationSettings");
    shell.setAllowed(false);
    show(fakeStore(), shell);
    expect(check).toHaveBeenCalledOnce();
    await vi.waitFor(() => expect(screen.getByText(/Notifications are off/)).toBeTruthy());
    await fireEvent.click(button("Open Notifications settings"));
    expect(settings).toHaveBeenCalledOnce();
    shell.setAllowed(true);
    await vi.waitFor(() => expect(screen.queryByText(/Notifications are off/)).toBeNull());
  });

  it("shows no hint until the shell answers", () => {
    show();
    expect(screen.queryByText(/Notifications are off/)).toBeNull();
  });
});

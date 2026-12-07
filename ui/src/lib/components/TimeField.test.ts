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
import { afterEach, describe, expect, it } from "vitest";
import TimeField from "./TimeField.svelte";

/** Renders the field with `value`; `current()` is the bound value after the field's changes. */
function show(value: string) {
  let bound = value;
  render(TimeField, {
    props: {
      label: "Time",
      get value() {
        return bound;
      },
      set value(v: string) {
        bound = v;
      },
    },
  });
  return { field: screen.getByLabelText("Time") as HTMLInputElement, current: () => bound };
}

describe("TimeField", () => {
  afterEach(cleanup);

  it("is a text field on a 24-hour clock, not the locale's time control", () => {
    const { field } = show("17:30");
    expect(field.type).toBe("text");
    expect(field.value).toBe("17:30");
    expect(field.placeholder).toBe("HH:MM");
  });

  it("steps the hour with the caret in it, around the clock", async () => {
    const { field, current } = show("23:30");
    field.setSelectionRange(1, 1);
    await fireEvent.keyDown(field, { key: "ArrowUp" });
    expect(current()).toBe("00:30");
    expect(field.value).toBe("00:30");
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, 2]);
    await fireEvent.keyDown(field, { key: "ArrowDown" });
    expect(current()).toBe("23:30");
  });

  it("steps the minute with the caret in it, without carrying into the hour", async () => {
    const { field, current } = show("09:59");
    field.setSelectionRange(4, 4);
    await fireEvent.keyDown(field, { key: "ArrowUp" });
    expect(current()).toBe("09:00");
    expect([field.selectionStart, field.selectionEnd]).toEqual([3, 5]);
    await fireEvent.keyDown(field, { key: "ArrowDown" });
    expect(current()).toBe("09:59");
  });

  it("reads a short time on leaving it", async () => {
    const { field, current } = show("09:00");
    await fireEvent.focus(field);
    await fireEvent.input(field, { target: { value: "930" } });
    expect(current()).toBe("930");
    await fireEvent.blur(field);
    expect(current()).toBe("09:30");
  });

  it("keeps only digits and the colon", async () => {
    const { field, current } = show("");
    await fireEvent.input(field, { target: { value: "9:3a" } });
    expect(field.value).toBe("9:3");
    expect(current()).toBe("9:3");
  });

  it("shows as invalid once left with text that isn't a time, and not while typing", async () => {
    const { field } = show("09:00");
    await fireEvent.focus(field);
    await fireEvent.input(field, { target: { value: "25:00" } });
    expect(field.getAttribute("aria-invalid")).toBe("false");
    await fireEvent.blur(field);
    expect(field.getAttribute("aria-invalid")).toBe("true");
  });

  it("doesn't step a field that isn't a time", async () => {
    const { field, current } = show("25:00");
    await fireEvent.keyDown(field, { key: "ArrowUp" });
    expect(current()).toBe("25:00");
  });
});

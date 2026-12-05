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
import { afterEach, describe, expect, it, vi } from "vitest";
import { TaskSchema } from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import TaskRow from "./TaskRow.svelte";

const MON = new Date(2026, 10, 30);
const TUE = new Date(2026, 11, 1);
const task = create(TaskSchema, { id: "a", title: "Carried", day: toPbDate(MON) });

/** Renders the task's row in the cell of `day`, an echo or not. */
function row(
  day: Date,
  slot: string,
  echo: boolean,
  init: { compact?: boolean; selected?: boolean } = {},
) {
  render(TaskRow, {
    task,
    selected: init.selected ?? false,
    editing: false,
    expanded: false,
    leaving: false,
    blocked: false,
    linked: false,
    links: [],
    resolve: () => undefined,
    day,
    compact: init.compact ?? true,
    slot,
    echo,
    onselect: vi.fn(),
    onedit: vi.fn(),
    oncommit: vi.fn(),
    oncancel: vi.fn(),
    ontoggle: vi.fn(),
    onnotes: vi.fn(),
    onexpand: vi.fn(),
    ondelete: vi.fn(),
    onunlink: vi.fn(),
    onpriority: vi.fn(),
  });
}

describe("TaskRow twin renderings", () => {
  afterEach(cleanup);

  it("gives an echo its own IDs and data-echo, so both renderings stay unique and named", () => {
    row(MON, "2026-11-30", false);
    row(TUE, "2026-12-01", true);
    const [canonical, echo] = screen.getAllByRole("option", { name: "Carried" });

    expect(canonical.id).toBe("task-a");
    expect(canonical.dataset.id).toBe("a");
    expect(canonical.dataset.echo).toBeUndefined();
    expect(echo.id).toBe("task-a-2026-12-01");
    expect(echo.dataset.id).toBeUndefined();
    expect(echo.dataset.echo).toBe("a");
    const ids = [...document.querySelectorAll("[id]")].map((e) => e.id);
    expect(new Set(ids).size).toBe(ids.length);
  });
});

describe("TaskRow compact", () => {
  afterEach(cleanup);

  it("renders the notes disclosure only once selected", () => {
    row(MON, "2026-11-30", false);
    expect(screen.queryByRole("button", { name: "Notes" })).toBeNull();
    cleanup();
    row(MON, "2026-11-30", false, { selected: true });
    expect(screen.getByRole("button", { name: "Notes" }).getAttribute("aria-expanded")).toBe(
      "false",
    );
    cleanup();
    row(MON, "2026-11-30", false, { compact: false });
    expect(screen.getByRole("button", { name: "Notes" })).toBeDefined();
  });
});

describe("TaskRow notes glyph", () => {
  afterEach(cleanup);

  /** Renders a full row of a task with `notes`, maybe expanded or edited; returns its props. */
  function glyphRow(notes: string, expanded = false, editing = false) {
    const props = {
      task: create(TaskSchema, { id: "n", title: "Noted", day: toPbDate(MON), notes }),
      selected: editing,
      editing,
      expanded,
      leaving: false,
      blocked: false,
      linked: false,
      links: [],
      resolve: () => undefined,
      day: MON,
      compact: false,
      slot: "2026-11-30",
      echo: false,
      onselect: vi.fn(),
      onedit: vi.fn(),
      oncommit: vi.fn(),
      oncancel: vi.fn(),
      ontoggle: vi.fn(),
      onnotes: vi.fn(),
      onexpand: vi.fn(),
      ondelete: vi.fn(),
      onunlink: vi.fn(),
      onpriority: vi.fn(),
    };
    render(TaskRow, props);
    return props;
  }

  it("is a button named Show notes that reports whether the row is expanded", () => {
    glyphRow("Some notes");
    expect(screen.getByRole("button", { name: "Show notes" }).getAttribute("aria-expanded")).toBe(
      "false",
    );
    cleanup();
    glyphRow("Some notes", true);
    expect(screen.getByRole("button", { name: "Show notes" }).getAttribute("aria-expanded")).toBe(
      "true",
    );
  });

  it("expands on a click, without selecting or editing the row", async () => {
    const props = glyphRow("Some notes");
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    expect(props.onexpand).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
    expect(props.onedit).not.toHaveBeenCalled();
  });

  it("commits a title edit and opens the notes on a click during the edit", async () => {
    const props = glyphRow("Some notes", false, true);
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    expect(props.oncommit).toHaveBeenCalledExactlyOnceWith("Noted", "notes");
    expect(props.onexpand).not.toHaveBeenCalled();
  });

  it("commits a title edit and collapses an expanded row on a click during the edit", async () => {
    const props = glyphRow("Some notes", true, true);
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    expect(props.oncommit).toHaveBeenCalledExactlyOnceWith("Noted", "none");
    expect(props.onexpand).toHaveBeenCalledOnce();
  });

  it("deletes a blanked task without toggling the row on a click during the edit", async () => {
    const props = glyphRow("Some notes", true, true);
    await fireEvent.input(screen.getByRole("textbox", { name: "Title" }), {
      target: { value: "  " },
    });
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    expect(props.oncommit).toHaveBeenCalledExactlyOnceWith("  ", "none");
    expect(props.onexpand).not.toHaveBeenCalled();
  });

  it("isn't shown when the task has no notes", () => {
    glyphRow("");
    expect(screen.queryByRole("button", { name: "Show notes" })).toBeNull();
  });
});

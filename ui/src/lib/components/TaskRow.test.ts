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
import {
  LinkRole,
  Phase,
  type TaskLink,
  TaskLinkSchema,
  TaskSchema,
} from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import { LINK_TOGGLE } from "../linking.svelte";
import { setOpener } from "../openurl";
import type { Rule } from "../recurrence";
import TaskRow from "./TaskRow.svelte";

const MON = new Date(2026, 10, 30);
const TUE = new Date(2026, 11, 1);
const task = create(TaskSchema, { id: "a", title: "Carried", day: toPbDate(MON) });

/** Renders the task's row in the cell of `day`, an echo or not. */
function row(
  day: Date,
  slot: string,
  echo: boolean,
  init: { compact?: boolean; selected?: boolean; editing?: boolean } = {},
) {
  render(TaskRow, {
    task,
    selected: init.selected ?? false,
    editing: init.editing ?? false,
    expanded: false,
    leaving: false,
    blocked: false,
    linked: false,
    links: [],
    resolve: () => undefined,
    day,
    now: day,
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
    onlink: vi.fn(),
    onpriority: vi.fn(),
    onreminder: vi.fn(),
    onclearreminder: vi.fn(),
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

describe("TaskRow priority dot", () => {
  afterEach(cleanup);

  it("shows the empty ring on an unselected compact row without a priority", () => {
    row(MON, "2026-11-30", false);
    const ring = screen.getByRole("button", { name: "Priority: none" });
    expect(ring.classList.contains("empty")).toBe(true);
    expect(ring.classList.contains("quiet")).toBe(false);
    expect(ring.dataset.priority).toBe("none");
  });

  it("sits right after the check, before the title", () => {
    row(MON, "2026-11-30", false, { compact: false });
    const line = screen.getByRole("checkbox", { name: "Done" }).parentElement!;
    const [check, dot, title] = line.children;
    expect(check.getAttribute("role")).toBe("checkbox");
    expect(dot.classList.contains("priority")).toBe(true);
    expect(title.classList.contains("title")).toBe(true);
  });

  it("holds its place with an inert slot while the title is edited", () => {
    row(MON, "2026-11-30", false, { compact: false, selected: true, editing: true });
    expect(screen.queryByRole("button", { name: /^Priority: / })).toBeNull();
    const line = screen.getByRole("checkbox", { name: "Done" }).parentElement!;
    const slot = line.children[1];
    expect(slot.tagName).toBe("SPAN");
    expect(slot.classList.contains("slot")).toBe(true);
    expect(slot.getAttribute("aria-hidden")).toBe("true");
    expect(line.children[2]).toBe(screen.getByRole("textbox", { name: "Title" }));
  });
});

/**
 * Renders a selected list row of a task with `notes`, collapsed, whose callbacks act like the
 * parent's: the disclosure toggles `expanded` and saved notes become the task's.
 */
function notesRow(notes: string) {
  let t = create(TaskSchema, { id: "n", title: "Errand", day: toPbDate(TUE), notes });
  let expanded = false;
  const onnotes = vi.fn();
  const r = render(TaskRow, {
    task: t,
    selected: true,
    editing: false,
    expanded,
    leaving: false,
    blocked: false,
    linked: false,
    links: [],
    resolve: () => undefined,
    day: TUE,
    now: TUE,
    onselect: vi.fn(),
    onedit: vi.fn(),
    oncommit: vi.fn(),
    oncancel: vi.fn(),
    ontoggle: vi.fn(),
    onnotes: (text: string, session?: string) => {
      onnotes(text, session);
      t = create(TaskSchema, { ...t, notes: text });
      void r.rerender({ task: t });
    },
    onexpand: () => {
      expanded = !expanded;
      void r.rerender({ expanded });
    },
    ondelete: vi.fn(),
    onunlink: vi.fn(),
    onlink: vi.fn(),
    onpriority: vi.fn(),
    onreminder: vi.fn(),
    onclearreminder: vi.fn(),
  });
  const row = screen.getByRole("option");
  row.focus();
  /** Expands the row from the keyboard (the parent's Shift+Enter). */
  const expand = async () => {
    expanded = true;
    await r.rerender({ expanded });
    await tick();
  };
  return { row, expand, onnotes };
}

const rendered = () => screen.queryByRole("group", { name: "Notes" });
const field = () => screen.queryByRole("textbox", { name: "Notes" }) as HTMLTextAreaElement | null;

describe("TaskRow notes", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("expands notes with text rendered, with the focus on them (AC-1)", async () => {
    const { expand } = notesRow("Some **bold** text");
    await expand();
    expect(field()).toBeNull();
    expect(rendered()?.querySelector("strong")?.textContent).toBe("bold");
    expect(document.activeElement).toBe(rendered());
  });

  it("renders no notes while collapsed (AC-20)", async () => {
    const { expand } = notesRow("Some **bold** text");
    expect(rendered()).toBeNull();
    expect(field()).toBeNull();
    await expand();
    expect(rendered()).not.toBeNull();
  });

  it("expands blank notes into the focused field (AC-7)", async () => {
    const { expand } = notesRow("  ");
    await expand();
    expect(rendered()).toBeNull();
    expect(document.activeElement).toBe(field());
  });

  it("opens notes with text rendered and focused from the notes glyph, like the disclosure", async () => {
    notesRow("Some **bold** text");
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    await tick();
    expect(field()).toBeNull();
    expect(document.activeElement).toBe(rendered());
  });

  it("opens whitespace-only notes into the focused field from the notes glyph", async () => {
    notesRow("  ");
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    await tick();
    expect(rendered()).toBeNull();
    expect(document.activeElement).toBe(field());
  });

  it("keeps the field while typing into blank notes saves them", async () => {
    vi.useFakeTimers();
    const { expand, onnotes } = notesRow("");
    await expand();
    const f = field()!;
    f.value = "Now **text**";
    await fireEvent.input(f);
    await vi.advanceTimersByTimeAsync(300);
    expect(onnotes).toHaveBeenCalledWith("Now **text**", expect.any(String));
    expect(field()).toBe(f);
    expect(document.activeElement).toBe(f);
    expect(rendered()).toBeNull();
  });

  it("renders on Esc in the field, focused, and collapses on a second Esc (AC-6)", async () => {
    const { row, expand, onnotes } = notesRow("Draft");
    await expand();
    await fireEvent.keyDown(rendered()!, { key: "Enter" });
    await tick();
    const f = field()!;
    expect(document.activeElement).toBe(f);
    f.value = "Draft **done**";
    await fireEvent.input(f);

    await fireEvent.keyDown(f, { key: "Escape" });
    await tick();
    expect(onnotes).toHaveBeenCalledWith("Draft **done**", expect.any(String));
    expect(field()).toBeNull();
    expect(rendered()?.querySelector("strong")?.textContent).toBe("done");
    expect(document.activeElement).toBe(rendered());

    await fireEvent.keyDown(rendered()!, { key: "Escape" });
    await tick();
    expect(rendered()).toBeNull();
    expect(document.activeElement).toBe(row);
  });

  it("collapses on Esc in a blank field", async () => {
    const { row, expand } = notesRow("");
    await expand();
    await fireEvent.keyDown(field()!, { key: "Escape" });
    await tick();
    expect(field()).toBeNull();
    expect(screen.getByRole("button", { name: "Notes" }).getAttribute("aria-expanded")).toBe(
      "false",
    );
    expect(document.activeElement).toBe(row);
  });

  it("renders once the field is left, unless the whole window lost the focus", async () => {
    const { row, expand } = notesRow("Text");
    await expand();
    await fireEvent.click(screen.getByText("Text"));
    await tick();
    const focused = vi.spyOn(document, "hasFocus").mockReturnValue(false);
    field()!.blur();
    await tick();
    expect(field()).not.toBeNull();

    focused.mockReturnValue(true);
    field()!.focus();
    row.focus();
    await tick();
    expect(field()).toBeNull();
    expect(rendered()?.textContent).toBe("Text");
  });

  it("saves a ticked checkbox at once, as its own undo step, and stays rendered (AC-11)", async () => {
    const { expand, onnotes } = notesRow("- [ ] buy milk\n- [x] call Ann");
    await expand();
    const ticks = () => [...rendered()!.querySelectorAll<HTMLInputElement>("input.tick")];
    await fireEvent.click(ticks()[0]);
    await tick();
    expect(onnotes).toHaveBeenCalledExactlyOnceWith("- [x] buy milk\n- [x] call Ann", undefined);
    expect(field()).toBeNull();
    expect(ticks().map((b) => b.checked)).toEqual([true, true]);
  });

  it("opens a clicked link outside the app (AC-8)", async () => {
    const OpenURL = vi.fn(() => Promise.resolve());
    setOpener({ OpenURL });
    try {
      const { expand } = notesRow("See [site](https://example.com/a)");
      await expand();
      await fireEvent.click(screen.getByRole("link", { name: "site" }));
      await tick();
      expect(OpenURL).toHaveBeenCalledExactlyOnceWith("https://example.com/a");
      expect(field()).toBeNull();
    } finally {
      setOpener(null);
    }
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
      now: MON,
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
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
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

  // The view ignores the toggle of a task that's gone (TaskList/CalendarGrid `known`), so the row
  // doesn't need to know a blank title deletes it.
  it("commits a blanked title, then toggles the row, on a click during the edit", async () => {
    const props = glyphRow("Some notes", true, true);
    await fireEvent.input(screen.getByRole("textbox", { name: "Title" }), {
      target: { value: "  " },
    });
    await fireEvent.click(screen.getByRole("button", { name: "Show notes" }));
    expect(props.oncommit).toHaveBeenCalledExactlyOnceWith("  ", "none");
    expect(props.onexpand).toHaveBeenCalledOnce();
    expect(props.oncommit).toHaveBeenCalledBefore(props.onexpand);
  });

  it("isn't shown when the task has no notes", () => {
    glyphRow("");
    expect(screen.queryByRole("button", { name: "Show notes" })).toBeNull();
  });
});

describe("TaskRow reminder", () => {
  afterEach(cleanup);

  /** Tue Dec 1 2026 at 14:20, the time the rows are seen at. */
  const NOW = new Date(2026, 11, 1, 14, 20);

  /** Renders a row with `reminder` seen at NOW; returns its props. */
  function reminderRow(
    reminder: Date | undefined,
    init: { compact?: boolean; selected?: boolean; expanded?: boolean; done?: boolean } = {},
  ) {
    const props = {
      task: create(TaskSchema, {
        id: "r",
        title: "Call the bank",
        day: toPbDate(TUE),
        phase: init.done ? Phase.DONE : Phase.TODO,
      }),
      selected: init.selected ?? false,
      editing: false,
      expanded: init.expanded ?? false,
      leaving: false,
      blocked: false,
      linked: false,
      links: [],
      resolve: () => undefined,
      day: TUE,
      reminder,
      now: NOW,
      compact: init.compact ?? false,
      slot: "2026-12-01",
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
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
    };
    render(TaskRow, props);
    return props;
  }

  const chip = () => screen.getByRole("button", { name: /^Reminder / });

  it("shows a chip with the time, named with the full date", () => {
    reminderRow(new Date(2026, 11, 1, 18, 0));
    expect(chip().textContent?.trim()).toBe("18:00");
    expect(chip().getAttribute("aria-label")).toBe("Reminder Tue, Dec 1 at 18:00");
    expect(chip().classList.contains("soon")).toBe(false);
    expect(screen.queryByRole("button", { name: "Set reminder" })).toBeNull();
    cleanup();
    reminderRow(new Date(2026, 11, 3, 9, 0));
    expect(chip().textContent?.trim()).toBe("Thu 09:00");
  });

  it("takes the accent within the next hour", () => {
    reminderRow(new Date(2026, 11, 1, 15, 0));
    expect(chip().classList.contains("soon")).toBe(true);
  });

  it("opens the reminder on a click of the chip or the bell, without selecting the row", async () => {
    let props = reminderRow(new Date(2026, 11, 1, 18, 0));
    await fireEvent.click(chip());
    expect(props.onreminder).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
    cleanup();
    props = reminderRow(undefined);
    await fireEvent.click(screen.getByRole("button", { name: "Set reminder" }));
    expect(props.onreminder).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
  });

  it("renders a compact row's bell only while hovered or selected, its chip always", async () => {
    reminderRow(undefined, { compact: true });
    expect(screen.queryByRole("button", { name: "Set reminder" })).toBeNull();
    const option = screen.getByRole("option", { name: "Call the bank" });
    await fireEvent.pointerEnter(option);
    expect(screen.getByRole("button", { name: "Set reminder" })).toBeDefined();
    await fireEvent.pointerLeave(option);
    expect(screen.queryByRole("button", { name: "Set reminder" })).toBeNull();
    cleanup();
    reminderRow(undefined, { compact: true, selected: true });
    expect(screen.getByRole("button", { name: "Set reminder" })).toBeDefined();
    cleanup();
    reminderRow(new Date(2026, 11, 1, 18, 0), { compact: true });
    expect(chip().textContent?.trim()).toBe("18:00");
  });

  it("offers no bell on a completed task", () => {
    reminderRow(undefined, { done: true, selected: true });
    expect(screen.queryByRole("button", { name: "Set reminder" })).toBeNull();
  });

  it("lists the reminder in the expanded row, with Change and Remove", async () => {
    const props = reminderRow(new Date(2026, 11, 8, 9, 0), { selected: true, expanded: true });
    expect(screen.getByText("Tue, Dec 8 at 09:00")).toBeDefined();
    await fireEvent.click(screen.getByRole("button", { name: "Change" }));
    expect(props.onreminder).toHaveBeenCalledOnce();
    await fireEvent.click(screen.getByRole("button", { name: "Remove" }));
    expect(props.onclearreminder).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
  });

  it("offers Add reminder in the expanded row without one", async () => {
    const props = reminderRow(undefined, { selected: true, expanded: true });
    await fireEvent.click(screen.getByRole("button", { name: "Add reminder" }));
    expect(props.onreminder).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Remove" })).toBeNull();
  });
});

describe("TaskRow status", () => {
  afterEach(cleanup);

  /** Renders a row of a task in `phase`: a list row, or a compact cell row maybe selected. */
  function statusRow(phase: Phase, init: { compact?: boolean; selected?: boolean } = {}) {
    const onstatus = vi.fn();
    const ontoggle = vi.fn();
    const onselect = vi.fn();
    render(TaskRow, {
      task: create(TaskSchema, { id: "s", title: "Chase", day: toPbDate(MON), phase }),
      selected: init.selected ?? false,
      editing: false,
      expanded: false,
      leaving: false,
      blocked: false,
      linked: false,
      links: [],
      resolve: () => undefined,
      day: MON,
      now: MON,
      compact: init.compact ?? false,
      slot: "2026-11-30",
      echo: false,
      onselect,
      onedit: vi.fn(),
      oncommit: vi.fn(),
      oncancel: vi.fn(),
      ontoggle,
      onnotes: vi.fn(),
      onexpand: vi.fn(),
      ondelete: vi.fn(),
      onunlink: vi.fn(),
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
      onstatus,
    });
    const check = screen.getByRole("checkbox", { name: "Done" });
    return { check, onstatus, ontoggle, onselect };
  }

  it.each([
    [Phase.TODO, "To do", "false", "To do · click to start · right-click for status"],
    [Phase.DOING, "In progress", "mixed", "In progress · click to complete"],
    [
      Phase.WAITING_FOR_FEEDBACK,
      "Waiting for feedback",
      "mixed",
      "Waiting for feedback · click to start · right-click for status",
    ],
    [
      Phase.WAITING_FOR_REVIEW,
      "Waiting for review",
      "mixed",
      "Waiting for review · click to start · right-click for status",
    ],
    [
      Phase.NEEDS_FOLLOW_UP,
      "Needs follow-up",
      "mixed",
      "Needs follow-up · click to start · right-click for status",
    ],
    [Phase.BLOCKED, "Blocked", "mixed", "Blocked · click to start · right-click for status"],
    [Phase.DONE, "Done", "true", "Done · click to reopen"],
  ])("names status %i in the check's description and tooltip", (phase, name, checked, tip) => {
    const { check } = statusRow(phase);
    expect(check.getAttribute("aria-description")).toBe(name);
    expect(check.getAttribute("aria-checked")).toBe(checked);
    expect(check.title).toBe(tip);
  });

  it.each([
    [Phase.WAITING_FOR_FEEDBACK, "Feedback", "Waiting for feedback", "feedback"],
    [Phase.WAITING_FOR_REVIEW, "Review", "Waiting for review", "review"],
    [Phase.NEEDS_FOLLOW_UP, "Follow-up", "Needs follow-up", "followup"],
  ])("shows waiting status %i's glyph and tag", (phase, tag, name, key) => {
    const { check } = statusRow(phase);
    expect(check.dataset.status).toBe(key);
    expect(check.querySelector("svg")).not.toBeNull();
    const button = screen.getByRole("button", { name: tag });
    expect(button.title).toBe(`${name} · click to change`);
    expect(button.tabIndex).toBe(-1);
  });

  it("shows Blocked's own glyph in its check and a tag that asks for the picker", async () => {
    const { check, onstatus, ontoggle, onselect } = statusRow(Phase.BLOCKED);
    expect(check.dataset.status).toBe("blocked");
    expect(check.querySelector("svg.blocked")).not.toBeNull();
    const button = screen.getByRole("button", { name: /^Blocked$/ });
    expect(button.title).toBe("Blocked · click to change");
    expect(button.tabIndex).toBe(-1);
    expect(button.classList.contains("blocked")).toBe(true);
    await fireEvent.click(button);
    expect(onstatus).toHaveBeenCalledExactlyOnceWith(check);
    expect(ontoggle).not.toHaveBeenCalled();
    expect(onselect).not.toHaveBeenCalled();
  });

  it("shows no waiting or Blocked tag for the other statuses", () => {
    for (const phase of [Phase.TODO, Phase.DOING, Phase.DONE]) {
      statusRow(phase);
      for (const tag of ["Feedback", "Review", "Follow-up", "Blocked"]) {
        expect(screen.queryByRole("button", { name: tag })).toBeNull();
      }
      cleanup();
    }
  });

  it("asks for the picker at the check on a tag click, without selecting or toggling", async () => {
    const { check, onstatus, ontoggle, onselect } = statusRow(Phase.WAITING_FOR_REVIEW);
    await fireEvent.click(screen.getByRole("button", { name: "Review" }));
    expect(onstatus).toHaveBeenCalledExactlyOnceWith(check);
    expect(ontoggle).not.toHaveBeenCalled();
    expect(onselect).not.toHaveBeenCalled();
  });

  it("shows a compact row's glyph always and its tag only once selected", () => {
    const { check } = statusRow(Phase.NEEDS_FOLLOW_UP, { compact: true });
    expect(check.dataset.status).toBe("followup");
    expect(screen.queryByRole("button", { name: "Follow-up" })).toBeNull();
    cleanup();
    statusRow(Phase.NEEDS_FOLLOW_UP, { compact: true, selected: true });
    expect(screen.getByRole("button", { name: "Follow-up" })).toBeDefined();
  });
});

describe("TaskRow link glyph", () => {
  afterEach(cleanup);

  const blocker = create(TaskSchema, { id: "b", title: "Blocker", day: toPbDate(MON) });
  const other = create(TaskSchema, { id: "c", title: "Other", day: toPbDate(MON) });
  const blockedBy = create(TaskLinkSchema, { taskId: "b", role: LinkRole.BLOCKED_BY });
  const dependsOn = create(TaskLinkSchema, { taskId: "c", role: LinkRole.DEPENDS_ON });

  /** Renders a full row in a link state, maybe edited; returns its props. */
  function linkRow(
    init: { blocked?: boolean; linked?: boolean; links?: TaskLink[] },
    editing = false,
  ) {
    const props = {
      task: create(TaskSchema, { id: "l", title: "Linked row", day: toPbDate(MON) }),
      selected: editing,
      editing,
      expanded: false,
      leaving: false,
      blocked: init.blocked ?? false,
      linked: init.linked ?? false,
      links: init.links ?? [],
      resolve: (id: string) => [blocker, other].find((t) => t.id === id),
      day: MON,
      compact: false,
      slot: "2026-11-30",
      now: MON,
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
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
    };
    render(TaskRow, props);
    return props;
  }

  /** The row's link glyphs: every element marked as its link toggle. */
  function toggles() {
    return [...document.querySelectorAll<HTMLElement>(`[${LINK_TOGGLE}]`)];
  }

  it.each([
    {
      state: "blocked",
      init: { blocked: true, links: [blockedBy] },
      name: "Blocked by 1 task",
      cls: "blocked",
    },
    {
      state: "linked",
      init: { linked: true, links: [dependsOn] },
      name: "Linked to 1 task",
      cls: "linked",
    },
    {
      state: "linked to two",
      init: {
        linked: true,
        links: [dependsOn, create(TaskLinkSchema, { taskId: "b", role: LinkRole.BLOCKS })],
      },
      name: "Linked to 2 tasks",
      cls: "linked",
    },
    { state: "none", init: {}, name: "Link task", cls: "quiet" },
  ])("renders one button named $name when $state", ({ init, name, cls }) => {
    linkRow(init);
    const [glyph, ...rest] = toggles();
    expect(rest).toHaveLength(0);
    expect(glyph.tagName).toBe("BUTTON");
    expect(glyph.getAttribute("aria-label")).toBe(name);
    expect(glyph.title).toBe(`${name} · link (l)`);
    expect(glyph.tabIndex).toBe(-1);
    expect(glyph.classList.contains(cls)).toBe(true);
    expect(glyph.hasAttribute("aria-expanded")).toBe(false);
    expect(glyph.hasAttribute("aria-haspopup")).toBe(false);
  });

  it("shows only the blocked glyph when the task is also linked", () => {
    linkRow({ blocked: true, linked: true, links: [blockedBy, dependsOn] });
    const glyphs = toggles();
    expect(glyphs).toHaveLength(1);
    expect(glyphs[0].getAttribute("aria-label")).toBe("Blocked by 1 task");
    expect(glyphs[0].classList.contains("linked")).toBe(false);
  });

  it("draws the blocked glyph in another shape than the linked and empty ones", () => {
    const shape = (init: Parameters<typeof linkRow>[0]) => {
      linkRow(init);
      const svg = toggles()[0].querySelector("svg")?.innerHTML;
      cleanup();
      return svg;
    };
    const blocked = shape({ blocked: true, links: [blockedBy] });
    const linked = shape({ linked: true, links: [dependsOn] });
    expect(blocked).toBeTruthy();
    expect(linked).toBeTruthy();
    expect(blocked).not.toBe(linked);
  });

  it("calls onlink with the row on a click, without selecting, editing or expanding it", async () => {
    const props = linkRow({ linked: true, links: [dependsOn] });
    await fireEvent.click(toggles()[0]);
    expect(props.onlink).toHaveBeenCalledExactlyOnceWith(screen.getByRole("option"));
    expect(props.onselect).not.toHaveBeenCalled();
    expect(props.onedit).not.toHaveBeenCalled();
    expect(props.onexpand).not.toHaveBeenCalled();
  });

  it("commits a title edit, then calls onlink, on a click during the edit", async () => {
    const props = linkRow({}, true);
    await fireEvent.click(toggles()[0]);
    expect(props.oncommit).toHaveBeenCalledExactlyOnceWith("Linked row", "none");
    expect(props.onlink).toHaveBeenCalledOnce();
    expect(props.oncommit).toHaveBeenCalledBefore(props.onlink);
  });

  it("isn't rendered on an unselected compact row", () => {
    row(MON, "2026-11-30", false);
    expect(toggles()).toHaveLength(0);
  });
});

describe("TaskRow repeat", () => {
  afterEach(cleanup);

  type Init = {
    repeat?: Rule;
    depth?: 0 | 1;
    done?: boolean;
    compact?: boolean;
    selected?: boolean;
    editing?: boolean;
    onrepeat?: (() => void) | null;
  };

  /** Renders a row of a task in the list (or a compact cell); returns its callbacks. */
  function repeatRow(init: Init = {}) {
    const props = {
      task: create(TaskSchema, {
        id: "r",
        title: "Water plants",
        day: toPbDate(TUE),
        parentId: init.depth === 1 ? "p" : "",
        phase: init.done ? Phase.DONE : Phase.TODO,
      }),
      selected: init.selected ?? false,
      editing: init.editing ?? false,
      expanded: false,
      leaving: false,
      blocked: false,
      linked: false,
      links: [],
      resolve: () => undefined,
      day: TUE,
      now: TUE,
      depth: init.depth ?? 0,
      compact: init.compact ?? false,
      repeat: init.repeat,
      onrepeat: init.onrepeat === null ? undefined : (init.onrepeat ?? vi.fn()),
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
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
      onlink: vi.fn(),
    };
    render(TaskRow, props);
    return props;
  }

  const label = () => screen.queryByRole("button", { name: /^Repeat: / });
  const glyph = () => screen.queryByRole("button", { name: "Repeat" });

  it("shows a repeating task's cadence after the title, a button that opens the popover", async () => {
    const props = repeatRow({ repeat: { kind: "everyNDays", n: 3 } });
    const button = screen.getByRole("button", { name: "Repeat: every 3d" });
    expect(button.textContent?.trim()).toBe("every 3d");
    const title = screen.getByText("Water plants");
    expect(title.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(glyph()).toBeNull();

    await fireEvent.click(button);
    expect(props.onrepeat).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
  });

  it("shows the cadence on a completed task of a repeating series", () => {
    repeatRow({ repeat: { kind: "daily" }, done: true });
    expect(label()?.textContent?.trim()).toBe("daily");
  });

  it("gives a top-level task that doesn't repeat a quiet repeat glyph button", async () => {
    const props = repeatRow();
    const button = screen.getByRole("button", { name: "Repeat" });
    expect(button.title).toBe("Repeat (Shift+R)");
    expect(button.classList.contains("quiet")).toBe(true);
    expect(label()).toBeNull();

    await fireEvent.click(button);
    expect(props.onrepeat).toHaveBeenCalledOnce();
    expect(props.onselect).not.toHaveBeenCalled();
  });

  // A subtask, or a completed task that doesn't repeat, may not repeat (TaskStore.mayRepeat): its
  // owner passes no onrepeat, and seriesOf gives a subtask no cadence.
  it("has no repeat control on a subtask", () => {
    repeatRow({ depth: 1, selected: true, onrepeat: null });
    expect(glyph()).toBeNull();
    expect(label()).toBeNull();
  });

  it("has no repeat glyph button on a completed task that doesn't repeat", () => {
    repeatRow({ done: true, selected: true, onrepeat: null });
    expect(glyph()).toBeNull();
  });

  it("has no repeat control without onrepeat, nor while the title is edited", () => {
    repeatRow({ onrepeat: null });
    expect(glyph()).toBeNull();
    cleanup();
    repeatRow({ editing: true, selected: true });
    expect(glyph()).toBeNull();
    cleanup();
    repeatRow({ editing: true, selected: true, repeat: { kind: "daily" } });
    expect(label()).toBeNull();
  });

  it("shows only the repeat glyph on an unselected compact row, and the label once selected", () => {
    repeatRow({ compact: true, repeat: { kind: "daily" } });
    const img = screen.getByRole("img", { name: "Repeat: daily" });
    expect(img.textContent?.trim()).toBe("");
    expect(label()).toBeNull();
    expect(screen.queryByText("daily")).toBeNull();
    cleanup();
    repeatRow({ compact: true, selected: true, repeat: { kind: "daily" } });
    expect(screen.queryByRole("img", { name: /^Repeat/ })).toBeNull();
    expect(label()?.textContent?.trim()).toBe("daily");
  });

  it("shows no repeat glyph on a compact row that doesn't repeat", () => {
    repeatRow({ compact: true });
    expect(screen.queryByRole("img", { name: /^Repeat/ })).toBeNull();
  });

  it("renders no repeat glyph button on an unselected compact row", () => {
    repeatRow({ compact: true });
    expect(glyph()).toBeNull();
    cleanup();
    repeatRow({ compact: true, selected: true });
    expect(glyph()).not.toBeNull();
  });
});

describe("TaskRow status note", () => {
  afterEach(cleanup);

  /**
   * Renders a row of a task in `phase` with `statusNote`: a list row, or a compact cell row maybe
   * selected, maybe expanded.
   */
  function noteRow(
    phase: Phase,
    statusNote: string,
    init: { compact?: boolean; selected?: boolean; expanded?: boolean } = {},
  ) {
    const onstatus = vi.fn();
    const onnote = vi.fn();
    const onselect = vi.fn();
    const task = create(TaskSchema, {
      id: "s",
      title: "Sign the order form",
      day: toPbDate(MON),
      phase,
      statusNote,
    });
    const r = render(TaskRow, {
      task,
      selected: init.selected ?? true,
      editing: false,
      expanded: init.expanded ?? false,
      leaving: false,
      blocked: false,
      linked: false,
      links: [],
      resolve: () => undefined,
      day: MON,
      now: MON,
      compact: init.compact ?? false,
      slot: "2026-11-30",
      echo: false,
      onselect,
      onedit: vi.fn(),
      oncommit: vi.fn(),
      oncancel: vi.fn(),
      ontoggle: vi.fn(),
      onnotes: vi.fn(),
      onexpand: vi.fn(),
      ondelete: vi.fn(),
      onunlink: vi.fn(),
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
      onstatus,
      onnote,
    });
    const check = screen.getByRole("checkbox", { name: "Done" });
    const row = screen.getByRole("option");
    return { r, task, check, row, onstatus, onnote, onselect };
  }

  const note = () => screen.queryByRole("button", { name: /^Note: / });
  const stline = () => screen.queryByRole("textbox", { name: "Status note" }) as HTMLInputElement;

  it.each([
    [Phase.DOING, "In progress", true],
    [Phase.WAITING_FOR_REVIEW, "Waiting for review", true],
    [Phase.BLOCKED, "Blocked", true],
    [Phase.TODO, "To do", false],
    [Phase.DONE, "Done", false],
  ])("shows status %i's note after its tag, or alone", (phase, name, tagged) => {
    noteRow(phase, "Legal sign-off");
    const n = note()!;
    expect(n.getAttribute("aria-label")).toBe("Note: Legal sign-off");
    expect(n.textContent?.trim()).toBe("Legal sign-off");
    expect(n.title).toBe(`${name}: Legal sign-off · click to change`);
    expect(n.tabIndex).toBe(-1);
    expect(n.classList.contains("tagged")).toBe(tagged);
    if (tagged) expect(n.previousElementSibling?.classList.contains("tag")).toBe(true);
  });

  it("shows no note button without a note", () => {
    for (const phase of [Phase.TODO, Phase.BLOCKED, Phase.DONE]) {
      noteRow(phase, "");
      expect(note()).toBeNull();
      cleanup();
    }
  });

  it("gives the tag the full note as its tooltip and description (AC-17)", () => {
    const long = "Waiting on their legal team's redlines of the DPA before anyone signs";
    noteRow(Phase.BLOCKED, long);
    const tag = screen.getByRole("button", { name: "Blocked" });
    expect(tag.title).toBe(`Blocked: ${long} · click to change`);
    expect(tag.getAttribute("aria-description")).toBe(long);
    cleanup();
    noteRow(Phase.DOING, long);
    const doing = screen.getByText("In progress");
    expect(doing.title).toBe(`In progress: ${long}`);
    expect(doing.getAttribute("aria-description")).toBe(long);
    cleanup();
    noteRow(Phase.BLOCKED, "");
    const bare = screen.getByRole("button", { name: "Blocked" });
    expect(bare.title).toBe("Blocked · click to change");
    expect(bare.hasAttribute("aria-description")).toBe(false);
  });

  it("asks for the picker with its note line on a click of the note, alone", async () => {
    const { check, onstatus, onselect } = noteRow(Phase.WAITING_FOR_REVIEW, "Ana's review");
    await fireEvent.click(note()!);
    expect(onstatus).toHaveBeenCalledExactlyOnceWith(check, true);
    expect(onselect).not.toHaveBeenCalled();
  });

  it("shows a compact row's note only once selected", () => {
    noteRow(Phase.BLOCKED, "Legal sign-off", { compact: true, selected: false });
    expect(note()).toBeNull();
    cleanup();
    noteRow(Phase.BLOCKED, "Legal sign-off", { compact: true, selected: true });
    expect(note()).not.toBeNull();
  });

  it("heads the expanded row with the status and its note, never focused by itself", async () => {
    noteRow(Phase.BLOCKED, "Legal sign-off", { expanded: true });
    await tick();
    const input = stline();
    expect(input.value).toBe("Legal sign-off");
    expect(input.placeholder).toBe("What is it blocked on?");
    expect(input.maxLength).toBe(200);
    expect(input.closest(".stline")?.textContent).toContain("Blocked");
    expect(document.activeElement).not.toBe(input);
    cleanup();
    noteRow(Phase.TODO, "", { expanded: true });
    expect(stline().placeholder).toBe("Add a note");
    cleanup();
    noteRow(Phase.TODO, "");
    expect(stline()).toBeNull();
  });

  it("saves the status line on Enter and gives the row the focus", async () => {
    const { row, onnote, onselect } = noteRow(Phase.BLOCKED, "Legal sign-off", {
      expanded: true,
    });
    const input = stline();
    input.focus();
    await fireEvent.click(input);
    await fireEvent.input(input, { target: { value: "Budget" } });
    await fireEvent.keyDown(input, { key: "Enter" });
    expect(onnote).toHaveBeenCalledExactlyOnceWith("Budget");
    expect(document.activeElement).toBe(row);
    expect(onselect).not.toHaveBeenCalled();
  });

  it("saves the status line on leaving it, and not when unchanged", async () => {
    const { onnote } = noteRow(Phase.TODO, "after budget OK", { expanded: true });
    const input = stline();
    input.focus();
    await fireEvent.input(input, { target: { value: " after budget OK " } });
    input.blur();
    expect(onnote).not.toHaveBeenCalled();
    input.focus();
    await fireEvent.input(input, { target: { value: "" } });
    input.blur();
    expect(onnote).toHaveBeenCalledExactlyOnceWith("");
  });

  it("puts the note back on Esc, with no save", async () => {
    const { row, onnote } = noteRow(Phase.BLOCKED, "Legal sign-off", { expanded: true });
    const input = stline();
    input.focus();
    await fireEvent.input(input, { target: { value: "Bud" } });
    await fireEvent.keyDown(input, { key: "Escape" });
    await tick();
    expect(input.value).toBe("Legal sign-off");
    expect(document.activeElement).toBe(row);
    expect(onnote).not.toHaveBeenCalled();
  });

  it("shows another client's note change in the status line while not edited", async () => {
    const { r, task } = noteRow(Phase.BLOCKED, "Legal sign-off", { expanded: true });
    await r.rerender({ task: create(TaskSchema, { ...task, statusNote: "Budget" }) });
    expect(stline().value).toBe("Budget");
  });
});

describe("TaskRow icons", () => {
  afterEach(cleanup);

  /** Renders a carried-over list row (or a cell's) with notes, a reminder and no links. */
  function iconRow(init: { reminder?: Date; linked?: boolean; slot?: string } = {}) {
    render(TaskRow, {
      task: create(TaskSchema, { id: "i", title: "Call Ann", notes: "n", day: toPbDate(MON) }),
      selected: false,
      editing: false,
      expanded: false,
      leaving: false,
      blocked: false,
      linked: init.linked ?? false,
      links: [],
      resolve: () => undefined,
      carried: true,
      day: TUE,
      now: TUE,
      slot: init.slot,
      reminder: init.reminder,
      onrepeat: vi.fn(),
      onselect: vi.fn(),
      onedit: vi.fn(),
      oncommit: vi.fn(),
      oncancel: vi.fn(),
      ontoggle: vi.fn(),
      onnotes: vi.fn(),
      onexpand: vi.fn(),
      ondelete: vi.fn(),
      onunlink: vi.fn(),
      onlink: vi.fn(),
      onpriority: vi.fn(),
      onreminder: vi.fn(),
      onclearreminder: vi.fn(),
    });
    const icons = document.querySelector(".icons")!;
    return [...icons.children].map((c) => ({
      name: c.getAttribute("aria-label"),
      quiet: c.classList.contains("quiet"),
    }));
  }

  it("puts the always-visible icons together, before the quiet ones", () => {
    const icons = iconRow({ reminder: new Date(2026, 11, 1, 15) });
    expect(icons.map((i) => i.name)).toEqual([
      "Carried over",
      "Show notes",
      "Link task",
      expect.stringMatching(/^Reminder /),
      "Repeat",
      "Notes",
      "Delete",
    ]);
    // Only the quiet link sits among the visible ones' group, and it comes after them.
    const lead = icons.slice(0, 3);
    expect(lead.map((i) => i.quiet)).toEqual([false, false, true]);
    expect(icons.slice(4).every((i) => i.quiet)).toBe(true);
  });

  it("leads the trailing group with the quiet bell when there is no reminder", () => {
    const names = iconRow().map((i) => i.name);
    expect(names.slice(3)).toEqual(["Set reminder", "Repeat", "Notes", "Delete"]);
  });

  it("marks a calendar cell's row, whose quiet icons go last", () => {
    iconRow({ slot: "2026-12-01" });
    expect(screen.getByRole("option").classList.contains("incell")).toBe(true);
    cleanup();
    iconRow();
    expect(screen.getByRole("option").classList.contains("incell")).toBe(false);
  });
});

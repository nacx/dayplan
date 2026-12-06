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

// Blocked status and status notes (#28): the Blocked check and tag on a row, the seven statuses in
// the picker and its note line (Blocked with a note, and the note of any status, in the day list
// and the week and month views), the note in the row (after the tag, its full text on hover and in
// the tag's description, dimmed when done, a click that opens the picker on its note line) and in
// the expanded row's status line, reopening that restores the earlier status and note, the keys on
// a Blocked task, a Blocked task that is edited, moved, nested and linked like any other, the
// filter that ignores notes, and the rollback of a status change the core rejects. The note is
// seeded through the API (fixtures setStatusNote) and read back from the core as well as the row.
//
// Accessible names these specs rely on: rows are options named by title; the check is the
// checkbox "Done", described by its status's name; a Blocked task's tag is the button "Blocked"
// (the link glyph is "Blocked by N task(s)", so tags match exactly); the row's note is the button
// "Note: <note>"; the picker is the menu "Status of <title>" with one menuitemradio per status and
// the textbox "Status note", and the expanded row's status line is the textbox "Status note" too.
import type { Locator, Page } from "@playwright/test";
import { cellRow, open as openCalendar, tab, THU, TUE } from "./calendar";
import {
  expect,
  failNextWrites,
  glyphs,
  notesField,
  NOW,
  pbDate,
  rpc,
  seedTask,
  selectRow,
  setDelay,
  setPhase,
  setStatusNote,
  statusItem,
  statusMenu,
  test,
  type PhaseName,
} from "./fixtures";

/** The day list's row titled `title`. */
function row(page: Page, title: string): Locator {
  return page.getByRole("listbox", { name: "Tasks" }).getByRole("option").filter({
    hasText: title,
  });
}

/** The check of the row titled `title`. */
function check(page: Page, title: string): Locator {
  return row(page, title).getByRole("checkbox", { name: "Done" });
}

/** The Blocked status tag of `r` (exact: the link glyph's name starts with "Blocked" too). */
function blockedTag(r: Locator): Locator {
  return r.getByRole("button", { name: "Blocked", exact: true });
}

/** Task `id`'s status and note as the core has it on `on` (today): `PHASE_…:note`. */
async function coreStatus(page: Page, id: string, on = NOW.slice(0, 10)): Promise<string> {
  const day = pbDate(on);
  const res = await rpc<{ tasks?: { id: string; phase?: string; statusNote?: string }[] }>(
    page,
    "GetSnapshot",
    { from: day, to: day },
  );
  const t = res.tasks?.find((t) => t.id === id);
  return `${t?.phase ?? ""}:${t?.statusNote ?? ""}`;
}

/** The status note button of row `r` (any note). */
function noteOf(r: Locator): Locator {
  return r.getByRole("button", { name: /^Note: / });
}

/** The expanded row `r`'s status line. */
function statusLine(r: Locator): Locator {
  return r.getByRole("textbox", { name: "Status note" });
}

/** The picker's note line. */
function noteLine(page: Page): Locator {
  return statusMenu(page).getByRole("textbox", { name: "Status note" });
}

/** Whether `el`'s top border is drawn in --link-blocked (computed through a probe element). */
function isLinkBlocked(el: Element): boolean {
  const probe = document.createElement("span");
  probe.style.color = "var(--link-blocked)";
  el.append(probe);
  const want = getComputedStyle(probe).color;
  probe.remove();
  return getComputedStyle(el).borderTopColor === want;
}

/** Seeds a task in Blocked with `note` (under the seed client) and returns its ID. */
async function seedBlocked(page: Page, title: string, note: string): Promise<string> {
  const id = await seedTask(page, title);
  await setPhase(page, id, "PHASE_BLOCKED");
  if (note) await setStatusNote(page, id, note);
  return id;
}

/** Opens the list on the seeded tasks, with the focus out of the bar and `title` selected. */
async function open(page: Page, title: string): Promise<void> {
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await selectRow(page, title);
}

// AC-16: the picker lists the seven statuses with keys 1–7, Blocked before Done with its own
// glyph, and marks the current one. The row shows a Blocked task's own check and tag, and a click
// on the tag opens the picker on it.
test("the picker lists seven statuses and a Blocked row shows its check and tag", async ({
  page,
}) => {
  await seedTask(page, "Book flights");
  await seedBlocked(page, "Sign the order form", "");
  await open(page, "Book flights");

  await page.keyboard.press("Shift+S");
  const menu = statusMenu(page);
  await expect(menu.getByRole("menuitemradio")).toHaveText([
    /^\s*1\s*To do/,
    /^\s*2\s*In progress/,
    /^\s*3\s*Waiting for feedback/,
    /^\s*4\s*Waiting for review/,
    /^\s*5\s*Needs follow-up/,
    /^\s*6\s*Blocked/,
    /^\s*7\s*Done/,
  ]);
  await expect(statusItem(page, "To do")).toHaveAttribute("aria-checked", "true");
  const glyph = statusItem(page, "Blocked").locator(".check");
  await expect(glyph).toHaveAttribute("data-status", "blocked");
  await expect(glyph).toHaveCSS("border-top-style", "dashed");
  await expect(glyph.locator("svg circle")).toHaveCount(1);
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);

  const c = check(page, "Sign the order form");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect(c).toHaveAttribute("aria-checked", "mixed");
  await expect(c).toHaveAttribute("title", "Blocked · click to start · right-click for status");
  await expect(c).toHaveCSS("border-top-style", "dashed");
  // The rose of the link blocker (--link-blocked), not the waiting statuses' muted outline.
  await expect.poll(() => c.evaluate(isLinkBlocked)).toBe(true);
  const tag = blockedTag(row(page, "Sign the order form"));
  await expect(tag).toBeVisible();
  await expect(tag).toHaveAttribute("title", "Blocked · click to change");
  await expect(glyphs(page, "Sign the order form").blocked).toHaveCount(0);

  await tag.click();
  await expect(menu).toHaveAccessibleName("Status of Sign the order form");
  await expect(statusItem(page, "Blocked")).toHaveAttribute("aria-checked", "true");
  await expect(statusItem(page, "Blocked")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
});

// AC-10: a task completed from Blocked with the note "Legal sign-off" reopens Blocked with that
// note, with `x`, Space or a click on the check; a task completed from In progress reopens In
// progress.
test("reopening restores the status and the note", async ({ page }) => {
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  const doing = await seedTask(page, "Draft roadmap");
  await setPhase(page, doing, "PHASE_DOING");
  await open(page, "Sign the order form");
  const c = check(page, "Sign the order form");

  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await page.keyboard.press("x"); // within the grace period: the row is still there
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect(blockedTag(row(page, "Sign the order form"))).toBeVisible();
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await c.click();
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

  await selectRow(page, "Draft roadmap");
  const d = check(page, "Draft roadmap");
  await page.keyboard.press("x");
  await expect(d).toHaveAccessibleDescription("Done");
  await page.keyboard.press("x");
  await expect(d).toHaveAccessibleDescription("In progress");

  await page.reload();
  await expect(check(page, "Sign the order form")).toHaveAccessibleDescription("Blocked");
  await expect(check(page, "Draft roadmap")).toHaveAccessibleDescription("In progress");
});

// AC-14: on a Blocked task with a note, Space and `s` make it In progress with no note; `x` makes
// it Done with the note kept.
test("Space, s and x on a Blocked task", async ({ page }) => {
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await open(page, "Sign the order form");
  const c = check(page, "Sign the order form");

  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("In progress");
  await expect(blockedTag(row(page, "Sign the order form"))).toHaveCount(0);
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DOING:");

  await setPhase(page, id, "PHASE_BLOCKED");
  await setStatusNote(page, id, "Legal sign-off");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await page.keyboard.press("s");
  await expect(c).toHaveAccessibleDescription("In progress");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DOING:");

  await setPhase(page, id, "PHASE_BLOCKED");
  await setStatusNote(page, id, "Legal sign-off");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await expect(c).toBeChecked();
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DONE:Legal sign-off");
});

// AC-18: a Blocked task's title can be edited, it can be moved, nested and linked, and completed,
// as any other task; it stays Blocked with its note throughout.
test("a Blocked task is not locked", async ({ page }) => {
  await seedTask(page, "Buy paint");
  await seedTask(page, "Plan the week");
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await open(page, "Sign the order form");
  const rows = page.getByRole("listbox", { name: "Tasks" }).getByRole("option");

  // Edit the title.
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" now");
  await page.keyboard.press("Enter"); // the last row: commits and focuses the bar
  await expect(title).toHaveCount(0);
  await expect(row(page, "Sign the order form now")).toHaveCount(1);
  const c = check(page, "Sign the order form now");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await selectRow(page, "Sign the order form now");

  // Move it up within the day.
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows.nth(1)).toHaveAccessibleName("Sign the order form now");

  // Nest it under the task above, and back.
  await page.keyboard.press("Tab");
  await expect(row(page, "Buy paint").getByRole("button", { name: /subtasks done/ })).toHaveCount(
    1,
  );
  await expect(c).toHaveAccessibleDescription("Blocked");
  await page.keyboard.press("Shift+Tab");
  await expect(row(page, "Buy paint").getByRole("button", { name: /subtasks done/ })).toHaveCount(
    0,
  );

  // Link it: blocked by Buy paint.
  await page.keyboard.press("l");
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByRole("combobox")).toBeFocused();
  await page.keyboard.type("paint");
  await expect(dialog.getByRole("option").filter({ hasText: "Buy paint" })).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(glyphs(page, "Sign the order form now").blocked).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

  // Complete it.
  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DONE:Legal sign-off");
});

// AC-24: a status change on a Blocked task shows at once; when the core rejects it, the row goes
// back to Blocked (its note untouched) and the quiet notice shows.
test("a rejected status change is rolled back with the notice", async ({ page }) => {
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await open(page, "Sign the order form");
  const c = check(page, "Sign the order form");
  await setDelay(page, 500);
  await failNextWrites(page, 1);

  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("In progress"); // before the core answers
  await expect(page.getByRole("status")).toHaveText("Couldn't save — change reverted");
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect(blockedTag(row(page, "Sign the order form"))).toBeVisible();
  await setDelay(page, 0);
  expect(await coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");
});

// AC-1: on a task in progress, Shift+S, 6, "Legal sign-off" and Enter make it Blocked with that
// note in one go, and both survive a restart (a reload on the same core).
test("Blocked with a note from the picker", async ({ page }) => {
  const id = await seedTask(page, "Sign the order form");
  await setPhase(page, id, "PHASE_DOING");
  await open(page, "Sign the order form");
  const c = check(page, "Sign the order form");

  await page.keyboard.press("Shift+S");
  await page.keyboard.press("6");
  await expect(noteLine(page)).toBeFocused();
  await expect(noteLine(page)).toHaveAttribute("placeholder", "What is it blocked on?");
  await expect(c).toHaveAccessibleDescription("In progress"); // staged, not applied yet
  await page.keyboard.type("Legal sign-off");
  await page.keyboard.press("Enter");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Blocked");
  await expect(blockedTag(row(page, "Sign the order form"))).toBeVisible();
  await expect(row(page, "Sign the order form")).toBeFocused();
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

  await page.reload();
  await expect(check(page, "Sign the order form")).toHaveAccessibleDescription("Blocked");
  expect(await coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");
});

// AC-2: picking Blocked and pressing Esc on the note line makes it Blocked with no note; a press
// outside the picker does the same (the pick was made).
test("Blocked without a note", async ({ page }) => {
  const id = await seedTask(page, "Sign the order form");
  const other = await seedTask(page, "Book flights");
  await open(page, "Sign the order form");

  await page.keyboard.press("Shift+S");
  await page.keyboard.press("6");
  await expect(noteLine(page)).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(check(page, "Sign the order form")).toHaveAccessibleDescription("Blocked");
  await expect(row(page, "Sign the order form")).toBeFocused();
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:");

  await selectRow(page, "Book flights");
  await page.keyboard.press("Shift+S");
  await page.keyboard.press("6");
  await expect(noteLine(page)).toBeFocused();
  await page.keyboard.type("half typed");
  await row(page, "Sign the order form").click();
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(check(page, "Book flights")).toHaveAccessibleDescription("Blocked");
  await expect.poll(() => coreStatus(page, other)).toBe("PHASE_BLOCKED:");
});

// AC-3: any other status, by number, arrows and Enter, or a click, applies and closes the picker
// at once, with no note focus.
test("other statuses apply at once with no note", async ({ page }) => {
  const id = await seedTask(page, "Book flights");
  await open(page, "Book flights");
  const c = check(page, "Book flights");

  await page.keyboard.press("Shift+S");
  await page.keyboard.press("3");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Waiting for feedback");
  await expect(row(page, "Book flights")).toBeFocused();

  await page.keyboard.press("Shift+S");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Waiting for review");
  await expect(row(page, "Book flights")).toBeFocused();

  await page.keyboard.press("Shift+S");
  await statusItem(page, "In progress").click();
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("In progress");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DOING:");
});

// AC-4: on To do, In progress, a waiting status, Blocked and Done, Shift+S, Tab, a note and Enter
// save the note and keep the status.
test("Tab reaches the note of any status", async ({ page }) => {
  const tasks: { title: string; phase: PhaseName; placeholder: string }[] = [
    { title: "Book flights", phase: "PHASE_TODO", placeholder: "Note for To do" },
    { title: "Draft roadmap", phase: "PHASE_DOING", placeholder: "Note for In progress" },
    {
      title: "Send proposal",
      phase: "PHASE_WAITING_FOR_FEEDBACK",
      placeholder: "Note for Waiting for feedback",
    },
    { title: "Sign the order form", phase: "PHASE_BLOCKED", placeholder: "What is it blocked on?" },
    { title: "Reply to Dana", phase: "PHASE_DONE", placeholder: "Note for Done" },
  ];
  const ids: string[] = [];
  for (const t of tasks) {
    const id = await seedTask(page, t.title);
    if (t.phase !== "PHASE_TODO") await setPhase(page, id, t.phase);
    ids.push(id);
  }
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("h"); // shows the task done today

  for (const [i, t] of tasks.entries()) {
    await selectRow(page, t.title);
    await page.keyboard.press("Shift+S");
    await expect(statusMenu(page)).toHaveAccessibleName(`Status of ${t.title}`);
    await page.keyboard.press("Tab");
    await expect(noteLine(page)).toBeFocused();
    await expect(noteLine(page)).toHaveAttribute("placeholder", t.placeholder);
    await page.keyboard.type(`Note ${i + 1}`);
    await page.keyboard.press("Enter");
    await expect(statusMenu(page)).toHaveCount(0);
    await expect.poll(() => coreStatus(page, ids[i])).toBe(`${t.phase}:Note ${i + 1}`);
  }

  // Back in the picker, the line shows the note, and typing keys like x stay in it.
  await selectRow(page, "Book flights");
  await page.keyboard.press("Shift+S");
  await page.keyboard.press("Tab");
  await expect(noteLine(page)).toHaveValue("Note 1");
  await page.keyboard.press("End");
  await page.keyboard.type(" x");
  await page.keyboard.press("Enter");
  await expect.poll(() => coreStatus(page, ids[0])).toBe("PHASE_TODO:Note 1 x");
  await expect(check(page, "Book flights")).toHaveAccessibleDescription("To do");
});

// AC-19: in the week and month views, the picker sets Blocked with a note and edits the note
// through Tab, as in the day list.
for (const view of [
  { key: "w", name: "Week view" },
  { key: "m", name: "Month view" },
] as const) {
  test(`the picker's note line in the ${view.name.toLowerCase()}`, async ({ page }) => {
    const id = await seedTask(page, "Sign the order form", TUE);
    await openCalendar(page);
    await page.keyboard.press(view.key);
    await expect(tab(page, view.name)).toHaveAttribute("aria-selected", "true");
    const r = cellRow(page, TUE, "Sign the order form");
    await expect(r).toHaveAttribute("aria-selected", "true");
    const c = r.getByRole("checkbox", { name: "Done" });

    await page.keyboard.press("Shift+S");
    await page.keyboard.press("6");
    await expect(noteLine(page)).toBeFocused();
    await page.keyboard.type("Legal sign-off");
    await page.keyboard.press("Enter");
    await expect(statusMenu(page)).toHaveCount(0);
    await expect(c).toHaveAccessibleDescription("Blocked");
    await expect(r).toBeFocused();
    await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off");

    await page.keyboard.press("Shift+S");
    await page.keyboard.press("Tab");
    await expect(noteLine(page)).toHaveValue("Legal sign-off");
    await page.keyboard.press("ControlOrMeta+a");
    await page.keyboard.type("Budget");
    await page.keyboard.press("Enter");
    await expect(statusMenu(page)).toHaveCount(0);
    await expect(c).toHaveAccessibleDescription("Blocked");
    await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Budget");
  });
}

// AC-5, AC-6: the row shows the note after the tag; the expanded row's status line edits it in
// place (Enter or leaving it saves, Esc puts it back) and never takes the focus by itself; saving
// it empty in place, or whitespace in the picker, removes the note. A click on the note opens the
// picker on its note line.
test("the row's note and the expanded status line", async ({ page }) => {
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await open(page, "Sign the order form");
  const r = row(page, "Sign the order form");
  await expect(noteOf(r)).toHaveAccessibleName("Note: Legal sign-off");
  await expect(noteOf(r)).toHaveText("Legal sign-off");
  await expect(blockedTag(r)).toBeVisible();

  await page.keyboard.press("Shift+Enter");
  const line = statusLine(r);
  await expect(line).toHaveValue("Legal sign-off");
  await expect(line).toHaveAttribute("placeholder", "What is it blocked on?");
  await expect(notesField(r)).toBeFocused(); // blank notes keep the focus, not the status line
  await expect(line).not.toBeFocused();

  // Enter saves and gives the row the focus.
  await line.click();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type("Budget");
  await page.keyboard.press("Enter");
  await expect(r).toBeFocused();
  await expect(noteOf(r)).toHaveAccessibleName("Note: Budget");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Budget");

  // Esc puts the note back, with no change.
  await line.click();
  await page.keyboard.type(" typo");
  await page.keyboard.press("Escape");
  await expect(line).toHaveValue("Budget");
  await expect(r).toBeFocused();
  await expect(statusLine(r)).toHaveCount(1); // still expanded

  // Leaving the field saves.
  await line.click();
  await page.keyboard.press("End");
  await page.keyboard.type(" and legal");
  await notesField(r).click();
  await expect(noteOf(r)).toHaveAccessibleName("Note: Budget and legal");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Budget and legal");

  // AC-6: saved empty in place, the note is gone.
  await line.click();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Enter");
  await expect(noteOf(r)).toHaveCount(0);
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:");
  await page.keyboard.press("Shift+Enter"); // collapses
  await expect(statusLine(r)).toHaveCount(0);

  // A click on the note opens the picker on its note line; whitespace there removes the note.
  await setStatusNote(page, id, "Legal sign-off");
  await expect(noteOf(r)).toHaveAccessibleName("Note: Legal sign-off");
  await noteOf(r).click();
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Sign the order form");
  await expect(noteLine(page)).toBeFocused();
  await expect(noteLine(page)).toHaveValue("Legal sign-off");
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type("   ");
  await page.keyboard.press("Enter");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(noteOf(r)).toHaveCount(0);
  await expect(check(page, "Sign the order form")).toHaveAccessibleDescription("Blocked");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:");
});

// AC-8: Space on a task Waiting for review with the note "Ana's review" makes it In progress and
// the note is gone from the row; one undo brings back both.
test("a status change clears the note, and one undo restores both", async ({ page }) => {
  const id = await seedTask(page, "Merge the retry budget");
  await setPhase(page, id, "PHASE_WAITING_FOR_REVIEW");
  await setStatusNote(page, id, "Ana's review");
  await open(page, "Merge the retry budget");
  const r = row(page, "Merge the retry budget");
  const c = check(page, "Merge the retry budget");
  await expect(noteOf(r)).toHaveAccessibleName("Note: Ana's review");

  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("In progress");
  await expect(noteOf(r)).toHaveCount(0);
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DOING:");

  await page.keyboard.press("Meta+z");
  await expect(c).toHaveAccessibleDescription("Waiting for review");
  await expect(noteOf(r)).toHaveAccessibleName("Note: Ana's review");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_WAITING_FOR_REVIEW:Ana's review");
});

// AC-9: completing a Blocked task keeps its note, and the done row shows it alone, dimmed.
test("the done row shows the note, dimmed", async ({ page }) => {
  const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await open(page, "Sign the order form");
  await page.keyboard.press("h"); // shows completed tasks, so the row stays after the grace
  const r = row(page, "Sign the order form");

  await page.keyboard.press("x");
  await expect(check(page, "Sign the order form")).toBeChecked();
  await expect(blockedTag(r)).toHaveCount(0);
  await expect(noteOf(r)).toHaveAccessibleName("Note: Legal sign-off");
  await expect(noteOf(r)).toHaveCSS("opacity", "0.6");
  await expect.poll(() => coreStatus(page, id)).toBe("PHASE_DONE:Legal sign-off");
  await page.reload();
  await expect(noteOf(row(page, "Sign the order form"))).toHaveAccessibleName(
    "Note: Legal sign-off",
  );
});

// AC-17: a long note is cut in the row; hovering the tag or the note shows the full note (the
// tooltip), and the tag's accessible description is the note.
test("the full note on hover and in the tag's description", async ({ page }) => {
  const long =
    "Waiting on their legal team's redlines of the DPA before anyone at Acme can sign it";
  await seedBlocked(page, "Sign the order form", long);
  await open(page, "Sign the order form");
  const r = row(page, "Sign the order form");
  const note = noteOf(r);
  const tag = blockedTag(r);

  await expect(note).toHaveAccessibleName(`Note: ${long}`);
  expect(await note.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(true); // truncated
  await tag.hover();
  await expect(tag).toHaveAttribute("title", `Blocked: ${long} · click to change`);
  await note.hover();
  await expect(note).toHaveAttribute("title", `Blocked: ${long} · click to change`);
  await expect(tag).toHaveAccessibleDescription(long);
  await expect(r).toBeFocused(); // the selected row holds the focus, its tag described
});

// AC-19: compact rows show the tag and note only when selected, in week and month; the selected
// row's note opens the picker on its note line, and the expanded row's status line edits it.
for (const view of [
  { key: "w", name: "Week view" },
  { key: "m", name: "Month view" },
] as const) {
  test(`the row's note in the ${view.name.toLowerCase()}`, async ({ page }) => {
    const id = await seedBlocked(page, "Sign the order form", "Legal sign-off");
    const other = await seedTask(page, "Chase legal", THU);
    await setPhase(page, other, "PHASE_WAITING_FOR_REVIEW");
    await setStatusNote(page, other, "Ana's review");
    await openCalendar(page);
    await page.keyboard.press(view.key);
    await expect(tab(page, view.name)).toHaveAttribute("aria-selected", "true");
    const r = cellRow(page, TUE, "Sign the order form");
    const o = cellRow(page, THU, "Chase legal");
    await expect(r).toHaveAttribute("aria-selected", "true");
    await expect(noteOf(r)).toHaveAccessibleName("Note: Legal sign-off");
    await expect(noteOf(o)).toHaveCount(0); // compact and not selected
    await expect(o.getByRole("button", { name: "Review", exact: true })).toHaveCount(0);

    // The selected row's note: the picker on its note line.
    await noteOf(r).click();
    await expect(statusMenu(page)).toHaveAccessibleName("Status of Sign the order form");
    await expect(noteLine(page)).toBeFocused();
    await page.keyboard.press("End");
    await page.keyboard.type(" and budget");
    await page.keyboard.press("Enter");
    await expect(statusMenu(page)).toHaveCount(0);
    await expect(noteOf(r)).toHaveAccessibleName("Note: Legal sign-off and budget");
    await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Legal sign-off and budget");

    // The expanded row's status line.
    await page.keyboard.press("Shift+Enter");
    await statusLine(r).click();
    await page.keyboard.press("ControlOrMeta+a");
    await page.keyboard.type("Budget");
    await page.keyboard.press("Enter");
    await expect(noteOf(r)).toHaveAccessibleName("Note: Budget");
    await expect.poll(() => coreStatus(page, id)).toBe("PHASE_BLOCKED:Budget");
    await page.keyboard.press("Shift+Enter");

    // Selected, the other row shows its tag and note.
    await page.keyboard.press("Shift+ArrowRight");
    await page.keyboard.press("Shift+ArrowRight");
    await expect(o).toHaveAttribute("aria-selected", "true");
    await expect(o.getByRole("button", { name: "Review", exact: true })).toBeVisible();
    await expect(noteOf(o)).toHaveAccessibleName("Note: Ana's review");
    await expect(noteOf(r)).toHaveCount(0); // Tuesday's row: now compact and not selected
  });
}

// AC-23: a task whose note says "legal" but whose title and notes don't is not matched by
// "/legal".
test("the filter ignores notes", async ({ page }) => {
  await seedBlocked(page, "Sign the order form", "Legal sign-off");
  await seedTask(page, "Order a legal pad");
  await open(page, "Sign the order form");

  await page.keyboard.press("/");
  await expect(page.getByRole("textbox", { name: "New task" })).toBeFocused();
  await page.keyboard.type("legal");
  await expect(page.getByRole("listbox", { name: "Tasks" }).getByRole("option")).toHaveText([
    "Order a legal pad",
  ]);
});

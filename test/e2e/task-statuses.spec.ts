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

// Task statuses: the waiting glyphs, tags and descriptions on rows, the keys on a waiting task, and
// the status picker in the day list and in the week and month views.
import type { Locator, Page } from "@playwright/test";
import { cell, cellRow, open as openCalendar, shortcuts, tab, THU, TUE } from "./calendar";
import {
  expect,
  failNextWrites,
  type PhaseName,
  seedTask,
  setDelay,
  setPhase,
  statusItem,
  statusMenu,
  test,
} from "./fixtures";

/** The row titled `title`. */
function row(page: Page, title: string): Locator {
  return page.getByRole("option").filter({ hasText: title });
}

/** The check of the row titled `title`. */
function check(page: Page, title: string): Locator {
  return row(page, title).getByRole("checkbox", { name: "Done" });
}

/** Each status: a task title, its phase, full name, tooltip and tag (none for "In progress"'s span). */
const STATUSES: { title: string; phase: PhaseName; name: string; tip: string; tag?: string }[] = [
  {
    title: "Book flights",
    phase: "PHASE_TODO",
    name: "To do",
    tip: "To do · click to start · right-click for status",
  },
  {
    title: "Draft roadmap",
    phase: "PHASE_DOING",
    name: "In progress",
    tip: "In progress · click to complete",
  },
  {
    title: "Send proposal",
    phase: "PHASE_WAITING_FOR_FEEDBACK",
    name: "Waiting for feedback",
    tip: "Waiting for feedback · click to start · right-click for status",
    tag: "Feedback",
  },
  {
    title: "Retry budget PR",
    phase: "PHASE_WAITING_FOR_REVIEW",
    name: "Waiting for review",
    tip: "Waiting for review · click to start · right-click for status",
    tag: "Review",
  },
  {
    title: "Chase legal",
    phase: "PHASE_NEEDS_FOLLOW_UP",
    name: "Needs follow-up",
    tip: "Needs follow-up · click to start · right-click for status",
    tag: "Follow-up",
  },
  { title: "Reply to Dana", phase: "PHASE_DONE", name: "Done", tip: "Done · click to reopen" },
];

// AC-17: each check's accessible description and tooltip name its status, the three waiting rows
// show different tags, and none of them shows the blocked glyph.
test("each status has its description, tooltip and tag", async ({ page }) => {
  for (const s of STATUSES) {
    const id = await seedTask(page, s.title);
    if (s.phase !== "PHASE_TODO") await setPhase(page, id, s.phase);
  }
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("h"); // shows the task done today
  await expect(page.getByRole("option")).toHaveCount(STATUSES.length);

  for (const s of STATUSES) {
    const c = check(page, s.title);
    await expect(c).toHaveAccessibleDescription(s.name);
    await expect(c).toHaveAttribute("title", s.tip);
    expect(s.tip).toContain(s.name);
  }
  await expect(check(page, "Book flights")).toHaveAttribute("aria-checked", "false");
  await expect(check(page, "Draft roadmap")).toHaveAttribute("aria-checked", "mixed");
  await expect(check(page, "Reply to Dana")).toBeChecked();

  const waiting = STATUSES.filter((s) => s.tag);
  for (const s of waiting) {
    const r = row(page, s.title);
    await expect(check(page, s.title)).toHaveAttribute("aria-checked", "mixed");
    const tag = r.getByRole("button", { name: s.tag, exact: true });
    await expect(tag).toBeVisible();
    await expect(tag).toHaveAttribute("title", `${s.name} · click to change`);
    for (const other of waiting.filter((o) => o !== s)) {
      await expect(r.getByRole("button", { name: other.tag, exact: true })).toHaveCount(0);
    }
    await expect(r.getByRole("button", { name: /^Blocked by/ })).toHaveCount(0);
    // Its own glyph, in a dashed outline.
    await expect(check(page, s.title)).toHaveCSS("border-top-style", "dashed");
  }
  await expect(check(page, "Book flights")).toHaveCSS("border-top-style", "solid");
  await expect(row(page, "Draft roadmap").getByText("In progress", { exact: true })).toBeVisible();
});

// AC-15: on a task in Needs follow-up, Space and `s` start it, `x` completes it, and `x` again
// reopens it to its earlier waiting status (amended by blocker-reason AC-10: reopen restores).
test("Space, s and x on a waiting task", async ({ page }) => {
  const id = await seedTask(page, "Chase legal");
  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const c = check(page, "Chase legal");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText(/Chase legal/);

  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("In progress");

  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("s");
  await expect(c).toHaveAccessibleDescription("In progress");

  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await expect(c).toBeChecked();
  await page.keyboard.press("x"); // within the grace period: the row is still there
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await expect(c).toHaveAttribute("aria-checked", "mixed");

  await page.reload();
  await expect(check(page, "Chase legal")).toHaveAccessibleDescription("Needs follow-up");
});

/** Opens the list on the seeded tasks, with no row selected and the focus out of the bar. */
async function open(page: Page): Promise<void> {
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
}

// AC-12: Shift+S opens the picker at the selected task's check, listing the seven statuses in order
// with the current one marked; 4 applies Waiting for review at once, closes the picker and leaves
// the task selected with the focus in the list.
test("Shift+S opens the picker and a number chooses", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+S");

  const menu = statusMenu(page);
  await expect(menu).toBeVisible();
  await expect(menu).toHaveAccessibleName("Status of Book flights");
  await expect(menu.getByRole("menuitemradio")).toHaveText([
    /To do/,
    /In progress/,
    /Waiting for feedback/,
    /Waiting for review/,
    /Needs follow-up/,
    /Blocked/,
    /Done/,
  ]);
  await expect(statusItem(page, "To do")).toHaveAttribute("aria-checked", "true");
  await expect(menu.getByRole("menuitemradio", { checked: true })).toHaveCount(1);
  // Hung from the check: right below it (or above, with no room below), starting at its left.
  const c = await check(page, "Book flights").boundingBox();
  const m = await menu.boundingBox();
  expect(c && m).toBeTruthy();
  if (c && m) {
    expect(Math.abs(m.y - (c.y + c.height)) < 12 || Math.abs(m.y + m.height - c.y) < 12).toBe(true);
    expect(Math.abs(m.x - c.x)).toBeLessThan(12);
  }

  await page.keyboard.press("4");
  await expect(check(page, "Book flights")).toHaveAccessibleDescription("Waiting for review");
  await expect(row(page, "Book flights").getByRole("button", { name: "Review" })).toBeVisible();
  await expect(menu).toHaveCount(0);
  await expect(page.getByRole("option", { selected: true })).toHaveText(/Book flights/);
  await expect(row(page, "Book flights")).toBeFocused();
});

// AC-13: ↓ twice and Enter from To do choose Waiting for feedback; Esc closes the picker and the
// status stays.
test("arrows and Enter choose, Esc closes", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  const c = check(page, "Book flights");
  await page.keyboard.press("j");

  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toBeVisible();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Waiting for feedback");

  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toBeVisible();
  await expect(statusItem(page, "Waiting for feedback")).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Escape");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Waiting for feedback");
  await expect(row(page, "Book flights")).toBeFocused();
});

// AC-14: a right-click on the check selects the task and opens the picker, a click on a waiting
// tag opens it (and a second click closes it), a click on an item applies that status, and a
// plain click on the check still cycles.
test("the mouse opens the picker", async ({ page }) => {
  await seedTask(page, "Book flights");
  await seedTask(page, "Chase legal");
  await open(page);
  const c = check(page, "Chase legal");

  await c.click({ button: "right" });
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Chase legal");
  await expect(page.getByRole("option", { selected: true })).toHaveText(/Chase legal/);
  await statusItem(page, "Needs follow-up").click();
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(c).toHaveAccessibleDescription("Needs follow-up");

  const tag = row(page, "Chase legal").getByRole("button", { name: "Follow-up" });
  await tag.click();
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Chase legal");
  await expect(statusItem(page, "Needs follow-up")).toHaveAttribute("aria-checked", "true");
  await tag.click(); // the same tag again closes it
  await expect(statusMenu(page)).toHaveCount(0);

  await tag.click();
  await statusItem(page, "Waiting for review").click();
  await expect(c).toHaveAccessibleDescription("Waiting for review");

  // A right-click on another task's check moves the picker there.
  await c.click({ button: "right" });
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Chase legal");
  await check(page, "Book flights").click({ button: "right" });
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Book flights");
  await expect(page.getByRole("option", { selected: true })).toHaveText(/Book flights/);
  await page.keyboard.press("Escape");
  await expect(statusMenu(page)).toHaveCount(0);

  await c.click();
  await expect(c).toHaveAccessibleDescription("In progress");
  await expect(statusMenu(page)).toHaveCount(0);
});

// The picker owns the keyboard while open: ⌘⌫, x and p don't act on the task behind it, and Esc
// still closes it.
test("row keys don't reach the task behind the open picker", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toBeVisible();

  await page.keyboard.press("Meta+Backspace");
  await page.keyboard.press("x");
  await page.keyboard.press("p");
  await expect(statusMenu(page)).toBeVisible();
  await expect(statusItem(page, "To do")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(row(page, "Book flights")).toHaveCount(1);
  await expect(check(page, "Book flights")).toHaveAccessibleDescription("To do");
  await expect(
    row(page, "Book flights").getByRole("button", { name: "Priority: none" }),
  ).toHaveCount(1);
});

// AC-16: Cmd+Z after a picker choice shows the earlier status, Cmd+Shift+Z the chosen one again.
test("Cmd+Z and Cmd+Shift+Z after a picker choice", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  const c = check(page, "Book flights");
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+S");
  await page.keyboard.press("4");
  await expect(c).toHaveAccessibleDescription("Waiting for review");

  await page.keyboard.press("Meta+z");
  await expect(c).toHaveAccessibleDescription("To do");
  await page.keyboard.press("Meta+Shift+z");
  await expect(c).toHaveAccessibleDescription("Waiting for review");
  await page.reload();
  await expect(check(page, "Book flights")).toHaveAccessibleDescription("Waiting for review");
});

// AC-19: a status the core rejects shows at once, then reverts with the quiet notice.
test("a failed picker choice is rolled back with the quiet notice", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  const c = check(page, "Book flights");
  await setDelay(page, 500);
  await failNextWrites(page, 1);
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+S");
  await page.keyboard.press("3");
  await expect(c).toHaveAccessibleDescription("Waiting for feedback"); // before the core answers
  await expect(page.getByRole("status")).toHaveText("Couldn't save — change reverted");
  await expect(c).toHaveAccessibleDescription("To do");
});

// AC-20: the day list's shortcuts list Shift+S for the status picker (in the shortcuts panel
// since shortcut-help, as "pick status").
test("the day list's shortcuts list Shift+S", async ({ page }) => {
  await openCalendar(page);
  expect(await shortcuts(page)).toContain("⇧S pick status");
});

// AC-21: Shift+S opens no picker with no task selected, nor while typing, where it types an "S".
test("Shift+S with nothing selected or while typing", async ({ page }) => {
  await seedTask(page, "Book flights");
  await open(page);
  await expect(page.getByRole("option", { selected: true })).toHaveCount(0);
  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toHaveCount(0);

  const bar = page.getByRole("textbox", { name: "New task" });
  await bar.focus();
  await page.keyboard.press("Shift+S");
  await expect(bar).toHaveValue("S");
  await expect(statusMenu(page)).toHaveCount(0);

  await bar.fill("");
  await bar.blur();
  await page.keyboard.press("j");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.press("Shift+S");
  await expect(title).toHaveValue("Book flightsS");
  await expect(statusMenu(page)).toHaveCount(0);
});

// AC-18: in the week view, Shift+S and 5 on the selected task show it as Needs follow-up in its
// cell; a right-click on the check of a task in another column selects it and opens the picker
// there.
test("the picker in the week view", async ({ page }) => {
  await seedTask(page, "Book flights", TUE);
  await seedTask(page, "Chase legal", THU);
  await openCalendar(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");

  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await expect(cellRow(page, TUE, "Book flights")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Book flights");
  await page.keyboard.press("Meta+Backspace"); // the picker keeps it from the grid
  await page.keyboard.press("5");
  await expect(statusMenu(page)).toHaveCount(0);
  const c = cellRow(page, TUE, "Book flights").getByRole("checkbox", { name: "Done" });
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await expect(c).toHaveAttribute("data-status", "followup");
  await expect(cellRow(page, TUE, "Book flights")).toBeFocused();

  const other = cellRow(page, THU, "Chase legal").getByRole("checkbox", { name: "Done" });
  await other.click({ button: "right" });
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Chase legal");
  await expect(cell(page, THU)).toHaveClass(/\bselected\b/);
  await expect(cellRow(page, THU, "Chase legal")).toHaveAttribute("aria-selected", "true");
  // Hung from the check, once the column has widened to its focused width.
  await expect
    .poll(async () => {
      const box = await other.boundingBox();
      const menu = await statusMenu(page).boundingBox();
      return box && menu ? Math.abs(menu.x - box.x) : Infinity;
    })
    .toBeLessThan(12);
  await statusItem(page, "Waiting for review").click();
  await expect(other).toHaveAccessibleDescription("Waiting for review");
  await expect(statusMenu(page)).toHaveCount(0);
});

// AC-18: in the month view, Shift+S and 5 work on the selected task as in the week, and a
// right-click on a cell task's check opens the picker there.
test("the picker in the month view", async ({ page }) => {
  await seedTask(page, "Book flights", TUE);
  await seedTask(page, "Chase legal", THU);
  await openCalendar(page);
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");

  await expect(cellRow(page, TUE, "Book flights")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Shift+S");
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Book flights");
  await page.keyboard.press("5");
  await expect(statusMenu(page)).toHaveCount(0);
  await expect(
    cellRow(page, TUE, "Book flights").getByRole("checkbox", { name: "Done" }),
  ).toHaveAccessibleDescription("Needs follow-up");

  const c = cellRow(page, THU, "Chase legal").getByRole("checkbox", { name: "Done" });
  await c.click({ button: "right" });
  await expect(statusMenu(page)).toHaveAccessibleName("Status of Chase legal");
  await expect(cell(page, THU)).toHaveClass(/\bselected\b/);
  await expect(cellRow(page, THU, "Chase legal")).toHaveAttribute("aria-selected", "true");
  await statusItem(page, "Waiting for feedback").click();
  await expect(c).toHaveAccessibleDescription("Waiting for feedback");
  await expect(statusMenu(page)).toHaveCount(0);
});

// AC-20: the week and month views' shortcuts list Shift+S for the status picker.
test("the week and month shortcuts list Shift+S", async ({ page }) => {
  await openCalendar(page);
  await page.keyboard.press("w");
  expect(await shortcuts(page)).toContain("⇧S pick status");
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  expect(await shortcuts(page)).toContain("⇧S pick status");
});

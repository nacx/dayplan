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

// Open notes by clicking the notes icon (notes-icon-opens AC-1..AC-7): the notes glyph of a row
// with notes is the button "Show notes" and toggles the row like the disclosure "Notes" does, in
// the list and in the week and month views. The disclosure's name is a substring of the glyph's,
// so disclosure locators always match it exactly. Like the disclosure, the glyph opens notes with
// text rendered (the group "Notes") with the focus on them; Enter edits them in the field.
import type { Locator, Page } from "@playwright/test";
import { cell, cellRow, cellRows, open, selectedRow, TUE } from "./calendar";
import {
  disclosure,
  expect,
  expectTitles,
  notesField,
  notesSaved,
  renderedNotes,
  seedNotes,
  seedTask,
  test,
} from "./fixtures";

/** The notes glyph of `row`. */
function glyph(row: Locator): Locator {
  return row.getByRole("button", { name: "Show notes" });
}

/** The row titled `title` in the list view. */
function listRow(page: Page, title: string): Locator {
  return page.getByRole("option").filter({ hasText: title });
}

/** Counts the requests the UI sends that change a task. */
function writes(page: Page): () => number {
  const rpcs = [
    "UpdateTask",
    "SetPriority",
    "MoveTask",
    "CompleteTask",
    "UncompleteTask",
    "StartTask",
    "StopTask",
    "DeleteTask",
  ];
  let n = 0;
  page.on("request", (r) => {
    if (rpcs.some((m) => r.url().endsWith(`/${m}`))) n++;
  });
  return () => n;
}

// AC-1: a click on a collapsed row's notes glyph selects and expands the row and shows its notes,
// rendered with the focus on them (markdown-notes).
test("a click on the notes glyph opens the notes", async ({ page }) => {
  await seedTask(page, "Buy milk");
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  const row = listRow(page, "Call mum");
  await expect(notesField(page)).toHaveCount(0);
  await expect(selectedRow(page)).toHaveCount(0);

  await glyph(row).click();
  await expect(selectedRow(page)).toHaveAccessibleName("Call mum");
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await expect(renderedNotes(row)).toHaveText("Ask about Sunday");
  await expect(renderedNotes(page)).toBeFocused();
});

// AC-2: a second click on the glyph collapses the row and saves the text typed in the notes,
// which survives a reload.
test("a second click on the notes glyph closes and saves the notes", async ({ page }) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  const saved = notesSaved(page);
  await open(page);
  const row = listRow(page, "Call mum");

  await glyph(row).click();
  await expect(renderedNotes(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(notesField(page)).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type("\nAnd Monday");

  await glyph(row).click();
  await expect(notesField(page)).toHaveCount(0);
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "false");
  await saved();

  await page.reload();
  await expect(glyph(row)).toBeVisible();
  await disclosure(row).click();
  await page.keyboard.press("Enter");
  await expect(notesField(page)).toHaveValue("Ask about Sunday\nAnd Monday");
});

// AC-3: with the first row expanded, a click on the second row's glyph expands the second row
// with the focus on its rendered notes and collapses the first.
test("a click on another row's notes glyph moves the expansion there", async ({ page }) => {
  await seedNotes(page, "Buy milk", "Oat, not soy");
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  const first = listRow(page, "Buy milk");
  const second = listRow(page, "Call mum");

  await disclosure(first).click();
  await expect(renderedNotes(first)).toBeFocused();

  await glyph(second).click();
  await expect(selectedRow(page)).toHaveAccessibleName("Call mum");
  await expect(disclosure(second)).toHaveAttribute("aria-expanded", "true");
  await expect(disclosure(first)).toHaveAttribute("aria-expanded", "false");
  await expect(renderedNotes(page)).toHaveCount(1);
  await expect(renderedNotes(second)).toHaveText("Ask about Sunday");
  await expect(renderedNotes(second)).toBeFocused();
  await expect(renderedNotes(first)).toHaveCount(0);
});

// AC-4: a click on the glyph doesn't put the title in edit mode and changes none of the task's
// title, status, priority or day.
test("a click on the notes glyph doesn't edit the task", async ({ page }) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  const sent = writes(page);
  await open(page);
  const row = listRow(page, "Call mum");

  await glyph(row).click();
  await expect(renderedNotes(page)).toBeFocused();
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
  await glyph(row).click();
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
  expect(sent()).toBe(0);

  await page.reload();
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await expect(page.getByRole("option")).toHaveText(["Call mum"]);
  await expect(row.getByRole("checkbox", { name: "Done" })).not.toBeChecked();
  await expect(row.getByRole("button", { name: /^Priority: / })).toHaveAccessibleName(
    "Priority: none",
  );
});

// AC-5: the glyph is a button named differently from the disclosure, with aria-expanded false
// while collapsed and true once clicked.
test("the notes glyph is a named button reporting its expanded state", async ({ page }) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  const row = listRow(page, "Call mum");
  const notes = glyph(row);

  await expect(notes).toHaveCount(1);
  await expect(notes).toHaveAccessibleName("Show notes");
  await expect(disclosure(row)).toHaveAccessibleName("Notes");
  await expect(notes).not.toHaveAccessibleName("Notes");
  await expect(notes).toHaveAttribute("aria-expanded", "false");

  await notes.click();
  await expect(notes).toHaveAttribute("aria-expanded", "true");
  await notes.click();
  await expect(notes).toHaveAttribute("aria-expanded", "false");
});

// AC-6: in the week view's focused (wide) column and on a selected month row, a click on the glyph
// expands the row with the focus on its rendered notes, and a second click collapses it.
test("the notes glyph toggles the notes in the week and month views", async ({ page }) => {
  await seedNotes(page, "Call mum", "Ask about Sunday", TUE);
  const saved = notesSaved(page);
  await open(page);

  // Week: today's column is the focused, wide one.
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  const week = cellRow(page, TUE, "Call mum");
  await glyph(week).click();
  await expect(disclosure(week)).toHaveAttribute("aria-expanded", "true");
  await expect(renderedNotes(week)).toHaveText("Ask about Sunday");
  await expect(renderedNotes(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(notesField(page)).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" and Monday");
  await glyph(week).click();
  await expect(notesField(page)).toHaveCount(0);
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(disclosure(week)).toHaveAttribute("aria-expanded", "false");
  await saved();

  // Month: the selected compact row shows the glyph.
  await page.keyboard.press("m");
  const month = cellRow(page, TUE, "Call mum");
  await expect(selectedRow(page)).toHaveText("Call mum");
  await glyph(month).click();
  await expect(disclosure(month)).toHaveAttribute("aria-expanded", "true");
  await expect(renderedNotes(month)).toHaveText("Ask about Sunday and Monday");
  await expect(renderedNotes(page)).toBeFocused();
  await glyph(month).click();
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(disclosure(month)).toHaveAttribute("aria-expanded", "false");
});

// AC-6 (edge case): in the week view, a click on the notes glyph of an expanded row whose title
// is being edited and was cleared: the commit deletes the task and the selection moves to the
// next row; the toggle then finds no task (CalendarGrid's unknown-ID guard), so nothing expands
// and nothing throws (the noErrors fixture fails the test on any page error).
test("a notes glyph click in the week on a row whose title was cleared deletes it", async ({
  page,
}) => {
  await seedTask(page, "Buy milk", TUE);
  await seedNotes(page, "Call mum", "Ask about Sunday", TUE);
  await seedTask(page, "Water the plants", TUE);
  await open(page);
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  const rows = cellRows(page, TUE);
  const row = cellRow(page, TUE, "Call mum");

  await glyph(row).click();
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await row.getByText("Call mum").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await title.fill("");

  // The edited row's title is the field's value, so the row is found by its place.
  await glyph(rows.nth(1)).click();
  await expect(rows).toHaveText(["Buy milk", "Water the plants"]);
  await expect(selectedRow(page)).toHaveAccessibleName("Water the plants");
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(notesField(page)).toHaveCount(0);
});

// AC-7: the disclosure, and Shift+Enter with Esc, still expand and collapse a row that has notes.
test("the disclosure and Shift+Enter still open the notes", async ({ page }) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  const row = listRow(page, "Call mum");

  await disclosure(row).click();
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await expect(renderedNotes(page)).toHaveText("Ask about Sunday");
  await expect(renderedNotes(page)).toBeFocused();
  await disclosure(row).click();
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "false");

  await expect(selectedRow(page)).toHaveText("Call mum");
  await page.keyboard.press("Shift+Enter");
  await expect(renderedNotes(page)).toBeFocused();
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("Escape");
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(row).toBeFocused();
});

// Edge case (AC-1): a click on the glyph while the same row's title is being edited commits the
// title edit, then opens the notes.
test("a click on the notes glyph during a title edit commits it and opens the notes", async ({
  page,
}) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  // While the title is edited its text is the textbox's value, so the row has no text to filter by.
  const row = page.getByRole("option").first();

  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveText("Call mum");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" tonight");

  await glyph(row).click();
  await expect(title).toHaveCount(0);
  await expect(page.getByRole("option")).toHaveAccessibleName("Call mum tonight");
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await expect(renderedNotes(page)).toHaveText("Ask about Sunday");
  await expect(renderedNotes(page)).toBeFocused();

  await page.reload();
  await expect(page.getByRole("option")).toHaveText(["Call mum tonight"]);
});

// Edge case (AC-2): on an expanded row whose title is being edited, a click on the glyph commits
// the title edit and collapses the row, like the disclosure.
test("a click on the notes glyph during a title edit of an expanded row commits it and collapses", async ({
  page,
}) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await open(page);
  const row = page.getByRole("option").first();

  await glyph(row).click();
  await expect(renderedNotes(page)).toBeFocused();
  await row.getByText("Call mum").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("End");
  await page.keyboard.type(" tonight");

  await glyph(row).click();
  await expect(title).toHaveCount(0);
  await expect(page.getByRole("option")).toHaveText(["Call mum tonight"]);
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "false");
  await expect(renderedNotes(page)).toHaveCount(0);

  await page.reload();
  await expect(page.getByRole("option")).toHaveText(["Call mum tonight"]);
  await expect(glyph(page.getByRole("option").first())).toHaveCount(1);
});

// Edge case (AC-2): a blank title deletes the task, so a click on the glyph during that edit
// deletes it and selects nothing new: the list ignores the toggle of a task it no longer has.
test("a click on the notes glyph during a blanking edit of an expanded row deletes the task", async ({
  page,
}) => {
  await seedNotes(page, "Call mum", "Ask about Sunday");
  await seedTask(page, "Buy milk");
  await open(page);
  const row = page.getByRole("option").first();

  await glyph(row).click();
  await expect(renderedNotes(page)).toBeFocused();
  await row.getByText("Call mum").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await title.fill("");

  await glyph(row).click();
  await expectTitles(page.getByRole("option"), ["Buy milk"]);
  await expect(selectedRow(page)).toHaveAccessibleName("Buy milk");
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(notesField(page)).toHaveCount(0);
});

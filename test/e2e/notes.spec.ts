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

// AC-16: notes edited in place, below the title.
import { addTasks, expect, notesSaved, test } from "./fixtures";

// AC-16: Shift+Enter expands the notes, typing saves them, Esc renders them and a second Esc
// collapses; they persist with the glyph.
test("notes typed after Shift+Enter are saved and the row shows the notes glyph", async ({
  page,
}) => {
  const saved = notesSaved(page);
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const notes = page.getByRole("textbox", { name: "Notes" });
  const glyph = rows.first().getByRole("button", { name: "Show notes" });
  await expect(glyph).toHaveCount(0);

  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
  await expect(notes).toBeFocused();
  await page.keyboard.type("Oat, not soy\nTwo litres");
  await expect(rows).toHaveText(["Buy milk", "Call mum"]);
  await expect(rows.filter({ hasText: "Call mum" })).toBeVisible();

  await page.keyboard.press("Escape");
  await expect(notes).toHaveCount(0);
  const rendered = page.getByRole("group", { name: "Notes", exact: true });
  await expect(rendered).toBeFocused();
  await expect(glyph).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(rendered).toHaveCount(0);
  await expect(rows.first()).toBeFocused();
  await expect(rows).toHaveText(["Buy milk", "Call mum"]);
  await saved();

  // After a reload the disclosure shows the saved notes rendered; Enter edits the raw text.
  await page.reload();
  await expect(glyph).toBeVisible();
  await expect(rows.nth(1).getByRole("button", { name: "Show notes" })).toHaveCount(0);
  await rows.first().getByRole("button", { name: "Notes", exact: true }).click();
  await expect(rendered).toHaveText("Oat, not soy Two litres");
  await page.keyboard.press("Enter");
  await expect(notes).toHaveValue("Oat, not soy\nTwo litres");
});

// AC-16: the disclosure expands and collapses the notes with the mouse.
test("notes typed after clicking the disclosure are saved", async ({ page }) => {
  const saved = notesSaved(page);
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const rows = page.getByRole("option");
  const row = rows.filter({ hasText: "Call mum" });
  const disclosure = row.getByRole("button", { name: "Notes", exact: true });
  const notes = page.getByRole("textbox", { name: "Notes" });

  await disclosure.click();
  await expect(disclosure).toHaveAttribute("aria-expanded", "true");
  await expect(notes).toBeFocused();
  await notes.pressSequentially("Ask about Sunday");
  await expect(rows.filter({ hasText: "Buy milk" })).toBeVisible();

  await disclosure.click();
  await expect(notes).toHaveCount(0);
  await expect(row.getByRole("button", { name: "Show notes" })).toBeVisible();
  await saved();

  // After a reload the disclosure shows the saved notes rendered; Enter edits the raw text.
  await page.reload();
  await expect(row.getByRole("button", { name: "Show notes" })).toBeVisible();
  await disclosure.click();
  await expect(page.getByRole("group", { name: "Notes", exact: true })).toHaveText(
    "Ask about Sunday",
  );
  await page.keyboard.press("Enter");
  await expect(notes).toHaveValue("Ask about Sunday");
  await expect(rows).toHaveText(["Buy milk", "Call mum"]);
});

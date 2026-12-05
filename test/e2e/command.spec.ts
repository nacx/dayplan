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

// The command bar layout: the bar filters with `/`, Shift+Enter in a title edit opens the
// notes, and each row has a delete button.
import { addTasks, expect, test } from "./fixtures";

test("/ in the bar filters the list in place, and Esc clears it", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum", "Buy bread");
  const rows = page.getByRole("option");
  const bar = page.getByRole("textbox", { name: "New task" });

  await bar.fill("/buy");
  await expect(bar).toHaveValue("buy"); // "/" is the command, not text
  await expect(rows).toHaveText(["Buy milk", "Buy bread"]);
  await expect(page.getByText("2 matching “buy”")).toBeVisible();
  // Enter on a filter adds nothing and goes to the first match.
  await bar.press("Enter");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Buy milk");
  await page.keyboard.press("Escape"); // leaves the row
  await page.keyboard.press("Escape"); // clears the filter
  await expect(rows).toHaveText(["Buy milk", "Call mum", "Buy bread"]);
  await page.reload();
  await expect(rows).toHaveText(["Buy milk", "Call mum", "Buy bread"]);

  // "/" from the list starts a filter on an empty bar; Backspace on it ends the filter.
  await bar.blur();
  await page.keyboard.press("/");
  await expect(bar).toBeFocused();
  await expect(bar).toHaveValue("");
  await expect(page.getByText("Filter: type to narrow the list")).toBeVisible();
  await page.keyboard.press("Backspace");
  await expect(page.getByText("Filter: type to narrow the list")).toHaveCount(0);
});

test("Shift+Enter in a title edit saves it and opens the notes", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report");
  const rows = page.getByRole("option");
  await rows.getByText("Write report").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await title.fill("Write the Q1 report");
  await title.press("Shift+Enter");

  const notes = page.getByRole("textbox", { name: "Notes" });
  await expect(notes).toBeFocused();
  await expect(rows).toHaveText(["Write the Q1 report"]);
  await page.keyboard.type("Numbers from finance");
  // Esc renders the typed notes, focused, with the row still expanded.
  await page.keyboard.press("Escape");
  await expect(notes).toHaveCount(0);
  await expect(page.getByRole("group", { name: "Notes", exact: true })).toBeFocused();
  await expect(rows.first().getByRole("button", { name: "Show notes" })).toBeVisible();
  await page.reload();
  await expect(rows).toHaveText(["Write the Q1 report"]);
});

test("the row's delete button deletes the task", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Keep", "Drop");
  const rows = page.getByRole("option");
  const drop = rows.filter({ hasText: "Drop" });
  await drop.hover();
  await drop.getByRole("button", { name: "Delete" }).click();
  await expect(rows).toHaveText(["Keep"]);
  await page.reload();
  await expect(rows).toHaveText(["Keep"]);
});

test("Esc steps back to the empty bar from anywhere", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const bar = page.getByRole("textbox", { name: "New task" });
  const rows = page.getByRole("option");
  const notes = page.getByRole("textbox", { name: "Notes" });

  // Notes open on a filtered row: Esc closes the notes, then leaves the row for the filter,
  // then clears the filter. The bar keeps the focus, empty.
  await bar.fill("/call");
  await bar.press("Enter");
  await page.keyboard.press("Shift+Enter");
  await expect(notes).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(notes).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(bar).toBeFocused();
  await expect(bar).toHaveValue("call");
  await page.keyboard.press("Escape");
  await expect(bar).toBeFocused();
  await expect(bar).toHaveValue("");
  await expect(rows).toHaveText(["Buy milk", "Call mum"]);

  // From a title edit: Esc cancels it, then goes to the bar.
  await rows.getByText("Buy milk").click();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Escape");
  await expect(bar).toBeFocused();
  await expect(page.getByRole("option", { selected: true })).toHaveCount(0);

  // With nothing focused at all, Esc goes to the bar too.
  await bar.blur();
  await page.keyboard.press("Escape");
  await expect(bar).toBeFocused();
});

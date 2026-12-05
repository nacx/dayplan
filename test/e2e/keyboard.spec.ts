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

// AC-21: moving through the list and acting on tasks without the mouse.
import { addTasks, expect, test } from "./fixtures";

// AC-21: ↓/↑ and j/k move the selection row by row, staying within the list; n and ↑ move between the add bar and the rows.
test("arrows and j/k move the selection row by row", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "One", "Two", "Three");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.blur();
  const rows = page.getByRole("option");
  const selected = page.getByRole("option", { selected: true });

  await page.keyboard.press("ArrowDown");
  await expect(selected).toHaveText("One");
  await expect(rows.first()).toBeFocused();
  await page.keyboard.press("j");
  await expect(selected).toHaveText("Two");
  await page.keyboard.press("ArrowDown");
  await expect(selected).toHaveText("Three");
  await page.keyboard.press("k");
  await expect(selected).toHaveText("Two");
  await page.keyboard.press("ArrowUp");
  await expect(selected).toHaveText("One");
  await page.keyboard.press("ArrowUp"); // stays on the first row
  await expect(selected).toHaveText("One");

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await page.keyboard.press("j"); // stays on the last row
  await expect(selected).toHaveText("Three");
  await expect(rows.nth(2)).toBeFocused();

  // n goes to the add bar; ↑ on the empty bar goes back to the last row.
  await page.keyboard.press("n");
  await expect(input).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(selected).toHaveText("Three");
  await expect(rows.nth(2)).toBeFocused();
});

// AC-21: every action in the key table (add, edit, cancel, delete, notes, complete, show completed, undo and redo) works from the keyboard alone.
test("every action in the key table is reachable from the keyboard", async ({ page }) => {
  await page.goto("/");
  const rows = page.getByRole("option");
  const input = page.getByRole("textbox", { name: "New task" });
  // An empty day opens with the new-task line focused; leave it so keys reach the app.
  await expect(input).toBeFocused();
  await input.blur();

  // n starts a new task; Enter adds it; Esc clears the bar but stays in it.
  await page.keyboard.press("n");
  await expect(input).toBeFocused();
  for (const title of ["One", "Two", "Three"]) {
    await page.keyboard.type(title);
    await page.keyboard.press("Enter");
  }
  await page.keyboard.type("half typed");
  await page.keyboard.press("Escape");
  await expect(input).toBeFocused();
  await expect(input).toHaveValue("");
  await input.blur();
  await expect(rows).toHaveText(["One", "Two", "Three"]);

  // k from nowhere selects the last row; Enter edits it; Esc cancels.
  await page.keyboard.press("k");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.type(" changed");
  await page.keyboard.press("Escape");
  await expect(rows).toHaveText(["One", "Two", "Three"]);

  // Enter edits again; Enter commits and opens a line below the row; ↑ goes back to it.
  await page.keyboard.press("k");
  await page.keyboard.press("Enter");
  await page.keyboard.press("End");
  await page.keyboard.type("!");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText(["One", "Two!", "", "Three"]);
  await expect(input.last()).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Two!");
  await expect(rows).toHaveText(["One", "Two!", "Three"]);

  // Cmd+Backspace deletes the selected row.
  await page.keyboard.press("Meta+Backspace");
  await expect(rows).toHaveText(["One", "Three"]);
  await expect(page.getByRole("option", { selected: true })).toHaveText("Three");

  // Shift+Enter expands the notes of the selected row; Esc saves and renders them, and a second
  // Esc collapses the row.
  const three = rows.filter({ hasText: "Three" });
  await page.keyboard.press("Shift+Enter");
  const notes = page.getByRole("textbox", { name: "Notes" });
  await expect(notes).toBeFocused();
  await page.keyboard.type("A note");
  await page.keyboard.press("Escape");
  await expect(notes).toHaveCount(0);
  await expect(page.getByRole("group", { name: "Notes", exact: true })).toBeFocused();
  await expect(three.getByRole("button", { name: "Show notes" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("group", { name: "Notes", exact: true })).toHaveCount(0);
  await expect(three).toBeFocused();

  // x completes the selected row, which hides; h shows completed tasks and hides them again.
  await page.keyboard.press("x");
  await expect(rows).toHaveText(["One"]);
  await page.keyboard.press("h");
  await expect(rows).toHaveText(["One", "Three"]);
  await expect(three.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await page.keyboard.press("h");
  await expect(rows).toHaveText(["One"]);

  // Cmd+Z undoes the complete; Cmd+Shift+Z redoes it.
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["One", "Three"]);
  await expect(three.getByRole("checkbox", { name: "Done" })).not.toBeChecked();
  await page.keyboard.press("Meta+Shift+z");
  await expect(rows).toHaveText(["One"]);
});

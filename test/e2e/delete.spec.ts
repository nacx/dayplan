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

// AC-19: deleting a task from the keyboard, with no confirmation.
import { addTasks, expect, test } from "./fixtures";

// AC-19: Cmd+Backspace on the selected task removes it at once, with no prompt, and the next row is selected.
test("Cmd+Backspace deletes the selected task at once", async ({ page }) => {
  page.on("dialog", (d) => {
    throw new Error(`unexpected dialog: ${d.message()}`);
  });
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum", "Water plants");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(rows.nth(1)).toHaveAttribute("aria-selected", "true");
  const deleted = page.waitForResponse((r) => r.url().endsWith("/DeleteTask") && r.ok());
  await page.keyboard.press("Meta+Backspace");

  await expect(rows).toHaveText(["Buy milk", "Water plants", ""], { timeout: 250 });
  await expect(rows.filter({ hasText: "Water plants" })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("alertdialog")).toHaveCount(0);

  // The selection moved on, so the key deletes the next one too.
  await page.keyboard.press("Meta+Backspace");
  await expect(rows).toHaveText(["Buy milk", ""]);

  await deleted;
  await page.reload();
  await expect(rows).toHaveText(["Buy milk", ""]);
});

// AC-19: Cmd+Backspace while editing a title edits the text and deletes no task.
test("Cmd+Backspace inside a title edits the text", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  await page.keyboard.press("Meta+Backspace");
  await expect(rows).toHaveCount(2);
  await expect(page.getByRole("textbox", { name: "Title" })).toBeFocused();
});

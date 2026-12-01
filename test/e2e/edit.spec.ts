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

// AC-14, AC-15: editing a task's title in place.
import type { Page } from "@playwright/test";
import { addTasks, expect, test } from "./fixtures";

/** Resolves once the core has answered the next call to `rpc` (e.g. "UpdateTask"). */
function saved(page: Page, rpc: string) {
  return page.waitForResponse((r) => r.url().endsWith(`/${rpc}`) && r.ok());
}

// AC-14: clicking a title, changing it and pressing Enter saves it and opens a new-task line right below.
test("a title edited with a click is saved and a new-task line opens below", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const rows = page.getByRole("option");

  await rows.filter({ hasText: "Buy milk" }).getByText("Buy milk").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await expect(title).toHaveValue("Buy milk");
  const update = saved(page, "UpdateTask");
  await title.fill("Buy oat milk");
  await title.press("Enter");

  await expect(rows).toHaveText(["Buy oat milk", "", "Call mum", ""]);
  const below = page.getByRole("textbox", { name: "New task" }).first();
  await expect(below).toBeFocused();
  await update;

  await page.reload();
  await expect(rows).toHaveText(["Buy oat milk", "Call mum", ""]);
});

// AC-14: selecting a task and pressing Enter edits it; Enter on the last row commits and focuses the new-task line.
test("a title edited from the keyboard is saved", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(rows.nth(1)).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  const update = saved(page, "UpdateTask");
  await page.keyboard.press("End");
  await page.keyboard.type(" tonight");
  await page.keyboard.press("Enter");

  await expect(rows).toHaveText(["Buy milk", "Call mum tonight", ""]);
  await expect(page.getByRole("textbox", { name: "New task" })).toBeFocused();
  await update;
  await page.reload();
  await expect(rows).toHaveText(["Buy milk", "Call mum tonight", ""]);
});

// AC-14: tasks typed on the line opened below an edit go right below the edited row, in the
// order typed, the line stays focused below them, and they stay there after a reload.
test("the line opened below an edit adds tasks right below the edited row", async ({ page }) => {
  let added = 0;
  page.on("response", (r) => {
    if (r.url().endsWith("/AddTask") && r.ok()) added++;
  });
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  await page.keyboard.press("Enter");
  const below = page.getByRole("textbox", { name: "New task" }).first();
  await expect(below).toBeFocused();

  await page.keyboard.type("Water plants");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText(["Buy milk", "Water plants", "", "Call mum", ""]);
  await expect(below).toBeFocused();
  await expect(below).toHaveValue("");
  await page.keyboard.type("Feed the cat");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText(["Buy milk", "Water plants", "Feed the cat", "", "Call mum", ""]);
  await expect(below).toBeFocused();

  await expect.poll(() => added).toBe(4);
  await page.reload();
  await expect(rows).toHaveText(["Buy milk", "Water plants", "Feed the cat", "Call mum", ""]);
});

// AC-14: clicking elsewhere commits the edit.
test("clicking elsewhere commits a title edit", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  const update = saved(page, "UpdateTask");
  await page.getByRole("textbox", { name: "Title" }).fill("Buy bread");
  await page.getByRole("heading").click();

  await expect(rows).toHaveText(["Buy bread", ""]);
  await update;
  await page.reload();
  await expect(rows).toHaveText(["Buy bread", ""]);
});

// AC-14: Esc while editing restores the old title and saves nothing.
test("Esc cancels a title edit", async ({ page }) => {
  let updates = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/UpdateTask")) updates++;
  });
  await page.goto("/");
  await addTasks(page, "Buy milk");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  await page.getByRole("textbox", { name: "Title" }).fill("Something else");
  await page.keyboard.press("Escape");

  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
  await expect(rows).toHaveText(["Buy milk", ""]);
  await expect(rows.first()).toHaveAttribute("aria-selected", "true");
  await page.reload();
  await expect(rows).toHaveText(["Buy milk", ""]);
  expect(updates).toBe(0);
});

// AC-15: committing an empty title deletes the task.
test("an empty title deletes the task", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  const del = saved(page, "DeleteTask");
  await page.getByRole("textbox", { name: "Title" }).fill("   ");
  await page.keyboard.press("Enter");

  await expect(rows).toHaveText(["Call mum", ""]);
  await del;
  await page.reload();
  await expect(rows).toHaveText(["Call mum", ""]);
});

// AC-15: Cmd+Z brings back a task deleted by an empty title (undo in the UI lands in slice 9).
test.fixme("Cmd+Z restores a task deleted by an empty title", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  const rows = page.getByRole("option");
  await rows.getByText("Buy milk").click();
  await page.getByRole("textbox", { name: "Title" }).fill("");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText(["Call mum", ""]);

  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["Buy milk", "Call mum", ""]);
});

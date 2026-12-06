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

// AC-18: the show-completed toggle brings back the tasks completed today, greyed and in place.
import type { Locator, Page } from "@playwright/test";
import { addTasks, expect, expectTitles, NOW, setNow, test } from "./fixtures";

/** Whether the element's text is greyed out (drawn in another colour than body text). */
function greyed(el: Locator): Promise<boolean> {
  return el.evaluate((e) => getComputedStyle(e).color !== getComputedStyle(document.body).color);
}

/**
 * Sets up today's list with "Carried over" (added yesterday) and "Done today" completed today,
 * and "Still open" unfinished; completed tasks are hidden.
 */
async function completedToday(page: Page) {
  let completed = 0;
  page.on("response", (r) => {
    if (r.url().endsWith("/CompleteTask") && r.ok()) completed++;
  });
  await setNow(page, "2026-11-30T09:00:00+01:00");
  await page.goto("/");
  await addTasks(page, "Carried over");
  await setNow(page, NOW);
  await page.reload();
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await addTasks(page, "Done today", "Still open");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open"]);

  for (const title of ["Carried over", "Done today"]) {
    // The first click starts the task, the second completes it.
    await rows.filter({ hasText: title }).getByRole("checkbox", { name: "Done" }).click();
    await rows.filter({ hasText: title }).getByRole("checkbox", { name: "Done" }).click();
  }
  await expect(rows).toHaveText(["Still open"]);
  await expect.poll(() => completed).toBe(2);
  await page.getByRole("textbox", { name: "New task" }).blur();
}

// AC-18: h shows today's completed tasks, a carried-over one among them, greyed in place, and the setting survives a reload.
test("h shows the tasks completed today and is kept after a reload", async ({ page }) => {
  await completedToday(page);
  const rows = page.getByRole("option");
  const toggle = page.getByRole("button", { name: "Show completed" });
  await expect(toggle).toHaveAttribute("aria-pressed", "false");

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open"]);
  for (const title of ["Carried over", "Done today"]) {
    await expect(rows.filter({ hasText: title }).getByRole("checkbox")).toBeChecked();
    await expect.poll(() => greyed(rows.getByText(title))).toBe(true);
  }
  await expect.poll(() => greyed(rows.getByText("Still open"))).toBe(false);

  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open"]);

  // Uncompleting one restores it to normal, in place, in the status it was completed from
  // (blocker-reason AC-10: In progress, so its row shows the tag).
  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(rows.first().getByRole("checkbox")).not.toBeChecked();
  await expect(rows.first().getByRole("checkbox")).toHaveAccessibleDescription("In progress");
  await expect.poll(() => greyed(rows.getByText("Carried over"))).toBe(false);

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expectTitles(rows, ["Carried over", "Still open"]);
});

// AC-18: the quiet header control toggles show completed with the mouse, and is kept after a reload.
test("the header control toggles show completed", async ({ page }) => {
  await completedToday(page);
  const rows = page.getByRole("option");
  const toggle = page.getByRole("button", { name: "Show completed" });

  await toggle.click();
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open"]);
  await toggle.click();
  await expect(rows).toHaveText(["Still open"]);
  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(rows).toHaveText(["Still open"]);

  await toggle.click();
  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open"]);
});

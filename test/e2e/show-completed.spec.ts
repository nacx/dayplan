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

// AC-18: the show-completed toggle brings back the tasks completed today, dimmed and in place.
import type { Locator, Page } from "@playwright/test";
import { addTasks, expect, NOW, setNow, test } from "./fixtures";

/** The opacity the element is shown with, including its ancestors'. */
function shownOpacity(el: Locator): Promise<number> {
  return el.evaluate((e) => {
    let o = 1;
    for (let n: Element | null = e; n; n = n.parentElement)
      o *= Number(getComputedStyle(n).opacity);
    return o;
  });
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
  await expect(page.getByRole("heading")).toHaveText("Tuesday, December 1");
  await addTasks(page, "Done today", "Still open");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open", ""]);

  for (const title of ["Carried over", "Done today"]) {
    await rows.filter({ hasText: title }).getByRole("checkbox", { name: "Done" }).click();
  }
  await expect(rows).toHaveText(["Still open", ""]);
  await expect.poll(() => completed).toBe(2);
  await page.getByRole("textbox", { name: "New task" }).blur();
}

// AC-18: h shows today's completed tasks, a carried-over one among them, dimmed in place, and the setting survives a reload.
test("h shows the tasks completed today and is kept after a reload", async ({ page }) => {
  await completedToday(page);
  const rows = page.getByRole("option");
  const toggle = page.getByRole("button", { name: "Show completed" });
  await expect(toggle).toHaveAttribute("aria-pressed", "false");

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open", ""]);
  for (const title of ["Carried over", "Done today"]) {
    await expect(rows.filter({ hasText: title }).getByRole("checkbox")).toBeChecked();
    await expect.poll(() => shownOpacity(rows.getByText(title))).toBeLessThan(1);
  }
  await expect.poll(() => shownOpacity(rows.getByText("Still open"))).toBe(1);

  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open", ""]);

  // Uncompleting one restores it to normal, in place.
  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(rows.first().getByRole("checkbox")).not.toBeChecked();
  await expect.poll(() => shownOpacity(rows.getByText("Carried over"))).toBe(1);

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(rows).toHaveText(["Carried over", "Still open", ""]);
});

// AC-18: the quiet header control toggles show completed with the mouse, and is kept after a reload.
test("the header control toggles show completed", async ({ page }) => {
  await completedToday(page);
  const rows = page.getByRole("option");
  const toggle = page.getByRole("button", { name: "Show completed" });

  await toggle.click();
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open", ""]);
  await toggle.click();
  await expect(rows).toHaveText(["Still open", ""]);
  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(rows).toHaveText(["Still open", ""]);

  await toggle.click();
  await page.reload();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(rows).toHaveText(["Carried over", "Done today", "Still open", ""]);
});

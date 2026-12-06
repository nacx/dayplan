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

// AC-17: completing a task, with a grace period before it hides.
import type { Locator, Page } from "@playwright/test";
import { addTasks, expect, expectTitles, test } from "./fixtures";

/** Whether the element's text is greyed out (drawn in another colour than body text). */
function greyed(el: Locator): Promise<boolean> {
  return el.evaluate((e) => getComputedStyle(e).color !== getComputedStyle(document.body).color);
}

/** Counts the core's successful answers to `rpc` (e.g. "CompleteTask"). */
function answers(page: Page, rpc: string): () => number {
  let n = 0;
  page.on("response", (r) => {
    if (r.url().endsWith(`/${rpc}`) && r.ok()) n++;
  });
  return () => n;
}

// AC-17: x completes the selected task: greyed at once, hidden after about 600 ms, and saved.
test("x completes a task, which dims and then hides", async ({ page }) => {
  const completed = answers(page, "CompleteTask");
  await page.goto("/");
  await addTasks(page, "One", "Two", "Three");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const two = rows.filter({ hasText: "Two" });

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Two");
  const start = Date.now();
  await page.keyboard.press("x");
  await expect(two.getByRole("checkbox", { name: "Done" })).toBeChecked();
  // Completed titles turn grey (still readable), rather than fading.
  await expect.poll(() => greyed(two.getByText("Two"))).toBe(true);

  await expect(rows).toHaveText(["One", "Three"]);
  expect(Date.now() - start).toBeGreaterThanOrEqual(500);
  await expect(page.getByRole("option", { selected: true })).toHaveText("Three");

  await expect.poll(completed).toBe(1);
  await page.reload();
  await expect(rows).toHaveText(["One", "Three"]);
});

// AC-17: x again within the grace period keeps the task visible and unfinished.
test("x again before the task hides keeps it", async ({ page }) => {
  const completed = answers(page, "CompleteTask");
  const reopened = answers(page, "UncompleteTask");
  await page.goto("/");
  await addTasks(page, "One", "Two");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const one = rows.filter({ hasText: "One" });
  const check = one.getByRole("checkbox", { name: "Done" });

  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(check).toBeChecked();
  await page.keyboard.press("x");
  await expect(check).not.toBeChecked();
  await page.waitForTimeout(1000); // well past the grace period
  await expect(rows).toHaveText(["One", "Two"]);
  await expect.poll(() => greyed(one.getByText("One"))).toBe(false);

  await expect.poll(() => completed() + reopened()).toBe(2);
  await page.reload();
  await expect(rows).toHaveText(["One", "Two"]);
  await expect(check).not.toBeChecked();
});

// AC-17: clicking the check glyph completes the task the same way, and a second click keeps it.
test("clicking the check twice completes a task: first in progress, then done", async ({
  page,
}) => {
  const completed = answers(page, "CompleteTask");
  await page.goto("/");
  await addTasks(page, "One", "Two");
  const rows = page.getByRole("option");
  const check = (title: string) =>
    rows.filter({ hasText: title }).getByRole("checkbox", { name: "Done" });

  await check("Two").click(); // in progress
  await check("Two").click(); // done
  // A mis-click, taken back within the grace period: open again, back in the status it was
  // completed from (blocker-reason AC-10: reopening restores it, here In progress).
  await check("Two").click();
  await page.waitForTimeout(1000);
  await expectTitles(rows, ["One", "Two"]);
  await expect(check("Two")).toHaveAttribute("aria-checked", "mixed");
  await expect(check("Two")).toHaveAccessibleDescription("In progress");

  await check("One").click();
  await expect(check("One")).toHaveAttribute("aria-checked", "mixed");
  await check("One").click();
  await expect(check("One")).toBeChecked();
  await expect.poll(() => greyed(rows.getByText("One"))).toBe(true);
  await expectTitles(rows, ["Two"]);

  await expect.poll(completed).toBe(2);
  await page.reload();
  await expectTitles(rows, ["Two"]);
});

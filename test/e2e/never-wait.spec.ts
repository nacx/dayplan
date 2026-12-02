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

// AC-22: the UI never waits for the core, even when every call is slow.
import type { Page } from "@playwright/test";
import { addTasks, expect, setDelay, test } from "./fixtures";

/** Well under the core's artificial delay: a change seen this soon did not wait for it. */
const AT_ONCE = { timeout: 250 };

async function expectNoLoadingState(page: Page) {
  await expect(page.getByRole("progressbar")).toHaveCount(0);
  await expect(page.locator("[aria-busy='true']")).toHaveCount(0);
}

// AC-22: with every core call delayed by 1 s, an added task is listed at once, with no loading state.
test("adding shows the task at once while the core is slow", async ({ page }) => {
  let added = 0;
  page.on("response", (r) => {
    if (r.url().endsWith("/AddTask") && r.ok()) added++;
  });
  await page.goto("/");
  await setDelay(page, 1000);
  const input = page.getByRole("textbox", { name: "New task" });
  await input.fill("Slow core");
  await input.press("Enter");
  await expect(page.getByRole("option").filter({ hasText: "Slow core" })).toBeVisible(AT_ONCE);
  await expectNoLoadingState(page);

  // Rapid adds keep their order, and the core ends up with the same list.
  await input.fill("Second");
  await input.press("Enter");
  await input.fill("Third");
  await input.press("Enter");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["Slow core", "Second", "Third"], AT_ONCE);
  await expectNoLoadingState(page);

  // Once the core has answered every add, it has the same list.
  await expect.poll(() => added, { timeout: 10_000 }).toBe(3);
  await setDelay(page, 0);
  await page.reload();
  await expect(rows).toHaveText(["Slow core", "Second", "Third"]);
});

// AC-22: with every core call delayed by 1 s, an edited title and a deleted task show at once, with no loading state.
test("editing and deleting show at once while the core is slow", async ({ page }) => {
  let answered = 0;
  page.on("response", (r) => {
    if (/\/(UpdateTask|DeleteTask)$/.test(r.url()) && r.ok()) answered++;
  });
  await page.goto("/");
  await addTasks(page, "Edit me", "Delete me", "Keep me");
  await setDelay(page, 1000);
  const rows = page.getByRole("option");

  await rows.getByText("Edit me").click();
  await page.getByRole("textbox", { name: "Title" }).fill("Edited");
  await page.keyboard.press("Enter");
  await expect(rows.filter({ hasText: "Edited" })).toBeVisible(AT_ONCE);
  await expectNoLoadingState(page);

  await page.keyboard.press("Escape"); // leaves the line opened below, back to the edited row
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Delete me", AT_ONCE);
  await page.keyboard.press("Meta+Backspace");
  await expect(rows).toHaveText(["Edited", "Keep me"], AT_ONCE);
  await expectNoLoadingState(page);

  // Once the core has answered both, it has the same list.
  await expect.poll(() => answered, { timeout: 10_000 }).toBe(2);
  await setDelay(page, 0);
  await page.reload();
  await expect(rows).toHaveText(["Edited", "Keep me"]);
});

// AC-22: with every core call delayed by 1 s, a task completed with `x` or the check glyph shows done at once, with no loading state.
test("completing shows at once while the core is slow", async ({ page }) => {
  let completed = 0;
  page.on("response", (r) => {
    if (r.url().endsWith("/CompleteTask") && r.ok()) completed++;
  });
  await page.goto("/");
  await addTasks(page, "Press x", "Click me", "Keep me");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await setDelay(page, 1000);
  const rows = page.getByRole("option");
  const check = (title: string) =>
    rows.filter({ hasText: title }).getByRole("checkbox", { name: "Done" });

  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(check("Press x")).toBeChecked(AT_ONCE);
  await check("Click me").click(); // in progress
  await check("Click me").click(); // done
  await expect(check("Click me")).toBeChecked(AT_ONCE);
  await expectNoLoadingState(page);

  // Both hide after the grace period, before the core has answered the second one.
  await expect(rows).toHaveText(["Keep me"], { timeout: 1500 });
  await expectNoLoadingState(page);

  // Once the core has answered both, it has the same list.
  await expect.poll(() => completed, { timeout: 10_000 }).toBe(2);
  await setDelay(page, 0);
  await page.reload();
  await expect(rows).toHaveText(["Keep me"]);
});

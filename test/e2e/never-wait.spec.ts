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
import { expect, setDelay, test } from "./fixtures";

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
  await expect(page.getByRole("listitem").filter({ hasText: "Slow core" })).toBeVisible(AT_ONCE);
  await expectNoLoadingState(page);

  // Rapid adds keep their order, and the core ends up with the same list.
  await input.fill("Second");
  await input.press("Enter");
  await input.fill("Third");
  await input.press("Enter");
  const rows = page.getByRole("listitem");
  await expect(rows).toHaveText(["Slow core", "Second", "Third", ""], AT_ONCE);
  await expectNoLoadingState(page);

  // Once the core has answered every add, it has the same list.
  await expect.poll(() => added, { timeout: 10_000 }).toBe(3);
  await setDelay(page, 0);
  await page.reload();
  await expect(rows).toHaveText(["Slow core", "Second", "Third", ""]);
});

// AC-22: editing, completing and deleting from the list come with the task rows (slices 7 and 8).
test.fixme("editing, completing and deleting show at once while the core is slow", async () => {});

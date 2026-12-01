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

// AC-23: a change the core rejects is rolled back in place with a quiet, self-dismissing notice.
import { expect, failNextWrites, setDelay, test } from "./fixtures";

// AC-23: a failed add disappears, a quiet notice shows and dismisses itself, no dialog appears, and typing elsewhere is kept.
test("a failed add is rolled back with a quiet notice", async ({ page }) => {
  page.on("dialog", (d) => {
    throw new Error(`unexpected dialog: ${d.message()}`);
  });
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.fill("Kept");
  await input.press("Enter");
  await expect(page.getByRole("listitem").filter({ hasText: "Kept" })).toBeVisible();

  await setDelay(page, 500);
  await failNextWrites(page, 1);
  await input.fill("Lost");
  await input.press("Enter");
  const lost = page.getByRole("listitem").filter({ hasText: "Lost" });
  await expect(lost).toBeVisible(); // optimistic, before the core answers
  await page.keyboard.type("Draft"); // an edit in progress while the change fails

  const notice = page.getByRole("status");
  await expect(notice).toHaveText("Couldn't save — change reverted");
  await expect(lost).toHaveCount(0);
  await expect(page.getByRole("listitem").filter({ hasText: "Kept" })).toBeVisible();
  await expect(input).toBeFocused();
  await expect(input).toHaveValue("Draft");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("alertdialog")).toHaveCount(0);

  await page.clock.fastForward(5000);
  await expect(notice).toHaveText("");

  await page.reload();
  await expect(page.getByRole("listitem")).toHaveText(["Kept", ""]);
});

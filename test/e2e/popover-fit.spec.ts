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
// Anchored popovers always fit in the window (#51): below the row, above it when there's no room
// below, and moved up over it when there's room on neither side, never past the window's edges.
// The reminder picker's time field is on a 24-hour clock whatever the locale.
import type { Locator, Page } from "@playwright/test";
import { chip, listRow, open } from "./calendar";
import { expect, remindAt, seedTask, selectRow, test } from "./fixtures";

/** The reminder picker. */
function picker(page: Page): Locator {
  return page.getByRole("dialog", { name: /^Reminder for / });
}

/** Asserts `el` lies wholly inside the window. */
async function expectInWindow(page: Page, el: Locator): Promise<void> {
  const box = (await el.boundingBox())!;
  const { width, height } = page.viewportSize()!;
  expect(box.y).toBeGreaterThanOrEqual(0);
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.y + box.height).toBeLessThanOrEqual(height);
  expect(box.x + box.width).toBeLessThanOrEqual(width);
}

/** Seeds `n` tasks for today, "Task 1" to "Task n". */
async function seedTasks(page: Page, n: number): Promise<void> {
  for (let i = 1; i <= n; i++) await seedTask(page, `Task ${i}`);
}

test("the reminder picker opens above a row near the bottom of the window", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 600 });
  await seedTasks(page, 14);
  await open(page);
  await selectRow(page, "Task 14");
  const row = listRow(page, "Task 14");
  await row.scrollIntoViewIfNeeded();
  await page.keyboard.press("r");
  await expect(picker(page)).toBeVisible();
  await expectInWindow(page, picker(page));
  // Above the row, not over it.
  const p = (await picker(page).boundingBox())!;
  const r = (await row.boundingBox())!;
  expect(p.y + p.height).toBeLessThanOrEqual(r.y);
});

test("the reminder picker moves up to fit a short window, and still sets", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 420 });
  const id = await seedTask(page, "Call Ann");
  await seedTasks(page, 3);
  await open(page);
  await selectRow(page, "Task 2");
  await page.keyboard.press("r");
  await expect(picker(page)).toBeVisible();
  await expectInWindow(page, picker(page));
  await page.keyboard.press("Escape");

  // Every row's picker is reachable, its Set button too.
  await page.setViewportSize({ width: 784, height: 340 });
  await selectRow(page, "Call Ann");
  await page.keyboard.press("r");
  await expectInWindow(page, picker(page));
  const set = picker(page).getByRole("button", { name: "Set", exact: true });
  await picker(page).getByRole("button", { name: "Wednesday, December 2", exact: true }).click();
  await set.scrollIntoViewIfNeeded();
  await expectInWindow(page, set);
  await set.click();
  await expect(picker(page)).toHaveCount(0);
  await expect.poll(() => remindAt(page, id)).toBe("2026-12-02T08:00:00Z");
});

test("the reminder's time field is on a 24-hour clock", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("r");
  const time = picker(page).getByLabel("Time");
  await expect(time).toHaveValue("09:00");
  expect(await time.getAttribute("type")).toBe("text");

  await picker(page).getByRole("button", { name: "Thursday, December 3", exact: true }).click();
  await time.fill("1730");
  await time.blur();
  await expect(time).toHaveValue("17:30");

  // ↑/↓ step the part under the caret: the hour, then the minute.
  const caret = (at: number) =>
    time.evaluate((el: HTMLInputElement, at) => el.setSelectionRange(at, at), at);
  await time.focus();
  await caret(1);
  await time.press("ArrowUp");
  await expect(time).toHaveValue("18:30");
  await caret(4);
  await time.press("ArrowDown");
  await expect(time).toHaveValue("18:29");

  await time.press("Enter");
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(listRow(page, "Call Ann"))).toHaveText("Thu 18:29");
  await expect.poll(() => remindAt(page, id)).toBe("2026-12-03T17:29:00Z");
});

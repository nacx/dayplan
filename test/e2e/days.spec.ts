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

// In progress and day navigation: Space and the check cycle open → in progress → done, `s`
// starts and stops; ←/→ and the header arrows move between days, `t` goes back to today.
import { addTasks, expect, test } from "./fixtures";

test("s starts and stops a task, and Space cycles its status", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report", "Call mum");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const check = rows.filter({ hasText: "Write report" }).getByRole("checkbox", { name: "Done" });
  const head = page.locator("header");

  await page.keyboard.press("j");
  await page.keyboard.press("s");
  await expect(check).toHaveAttribute("aria-checked", "mixed");
  await expect(rows.filter({ hasText: "Write report" })).toContainText("In progress");
  await expect(head).toContainText("1 open · 1 in progress");
  await page.reload();
  await expect(check).toHaveAttribute("aria-checked", "mixed");

  await page.keyboard.press("j");
  await page.keyboard.press("s"); // stops
  await expect(check).toHaveAttribute("aria-checked", "false");
  await page.keyboard.press("Space"); // in progress
  await expect(check).toHaveAttribute("aria-checked", "mixed");
  await page.keyboard.press("Space"); // done, then hides
  await expect(rows).toHaveText(["Call mum"]);

  // Undo takes back the complete: the task is in progress again.
  await page.keyboard.press("Meta+z");
  await expect(check).toHaveAttribute("aria-checked", "mixed");
});

test("arrows move between days; tasks added go to the day shown", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Today's task");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const heading = page.getByRole("heading");

  await page.keyboard.press("ArrowRight");
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expect(rows).toHaveCount(0);
  await expect(page.getByText("Nothing planned for tomorrow.")).toBeVisible();
  const bar = page.getByRole("textbox", { name: "New task" });
  await bar.fill("Tomorrow's task");
  await expect(page.getByText("to tomorrow")).toBeVisible();
  await bar.press("Enter");
  await expect(rows).toHaveText(["Tomorrow's task"]);
  await bar.blur();

  // The header's Today button and `t` go back; ← goes to yesterday.
  await page.getByRole("button", { name: "Today" }).click();
  await expect(heading).toHaveText("Tue, Dec 1");
  await expect(rows).toHaveText(["Today's task"]);
  await expect(page.getByRole("button", { name: "Today" })).toHaveCount(0);
  await page.getByRole("button", { name: "Previous day" }).click();
  await expect(heading).toHaveText("Yesterday, Nov 30");
  await page.keyboard.press("t");
  await expect(heading).toHaveText("Tue, Dec 1");

  await page.reload();
  await page.getByRole("button", { name: "Next day" }).click();
  await expect(rows).toHaveText(["Tomorrow's task"]);
});

test("unfinished tasks are carried over into today only, not into other days", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Previous day" }).click();
  await addTasks(page, "From yesterday");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["From yesterday"]);
  await page.keyboard.press("ArrowRight"); // today: carried over
  await expect(rows).toHaveText(["From yesterday"]);
  await page.keyboard.press("ArrowRight"); // tomorrow: not carried
  await expect(rows).toHaveCount(0);
});

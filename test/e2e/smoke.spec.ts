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

// Smoke test for the e2e setup: the UI loads against the real core and adding works.
import { expect, setNow, test } from "./fixtures";

test("the list loads at the fixed time and starts empty", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Tuesday, December 1" })).toBeVisible();
  await expect(page.getByRole("listitem")).toHaveCount(1); // only the "Add a task" row
});

test("a new task is added and kept by the core", async ({ page }) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.fill("Buy milk");
  await input.press("Enter");
  await expect(page.getByRole("listitem").filter({ hasText: "Buy milk" })).toBeVisible();

  await page.reload();
  await expect(page.getByRole("listitem").filter({ hasText: "Buy milk" })).toBeVisible();
});

test("each test starts from a fresh database", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("textbox", { name: "New task" })).toBeVisible();
  await expect(page.getByRole("listitem").filter({ hasText: "Buy milk" })).toHaveCount(0);
});

test("setNow moves the browser and the core clocks together", async ({ page }) => {
  await setNow(page, "2026-12-02T10:00:00+01:00");
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Wednesday, December 2" })).toBeVisible();
  const input = page.getByRole("textbox", { name: "New task" });
  await input.fill("Tomorrow's task");
  await input.press("Enter");
  await page.reload();
  await expect(page.getByRole("listitem").filter({ hasText: "Tomorrow's task" })).toBeVisible();
});

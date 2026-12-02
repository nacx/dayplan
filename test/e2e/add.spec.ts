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

// AC-13: adding a task in place, from the new-task line.
import { expect, test } from "./fixtures";

// AC-13: clicking the empty line, typing and pressing Enter adds the task at the end at once, and the line stays focused.
test("a task added from the new-task line appears at the end and the line stays focused", async ({
  page,
}) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.click();
  await input.fill("First");
  await input.press("Enter");
  await expect(input).toBeFocused();
  await expect(input).toHaveValue("");
  await page.keyboard.type("Second");
  await page.keyboard.press("Enter");

  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["First", "Second"]);
  await expect(input).toBeFocused();

  await page.reload();
  await expect(rows).toHaveText(["First", "Second"]);
});

// AC-13: pressing Enter on a blank or whitespace-only line adds nothing.
test("a blank new-task line adds nothing", async ({ page }) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.click();
  await input.press("Enter");
  await input.fill("   ");
  await input.press("Enter");

  await expect(page.getByRole("option")).toHaveCount(0);
  await expect(input).toBeFocused();
  await page.reload();
  await expect(page.getByRole("option")).toHaveCount(0);
});

// AC-13: an empty day opens ready to type, and pressing `n` focuses the new-task line, and a task typed there is added at the end.
test("pressing n starts a new task", async ({ page }) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  // An empty day opens with the new-task line focused; leave it to try `n`.
  await expect(input).toBeFocused();
  await input.blur();
  await expect(input).not.toBeFocused();
  await page.keyboard.press("n");
  await expect(input).toBeFocused();
  await expect(input).toHaveValue("");
  await page.keyboard.type("From the keyboard");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("option")).toHaveText(["From the keyboard"]);
  await expect(input).toBeFocused();
});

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

// AC-20: undo and redo from the keyboard.
import type { Page } from "@playwright/test";
import { addTasks, expect, test } from "./fixtures";

/** Counts the core's successful answers to `rpc` (e.g. "Undo"). */
function answers(page: Page, rpc: string): () => number {
  let n = 0;
  page.on("response", (r) => {
    if (r.url().endsWith(`/${rpc}`) && r.ok()) n++;
  });
  return () => n;
}

// AC-20: Cmd+Z reverts add, edit, complete and delete newest first, Cmd+Shift+Z re-applies them,
// and with nothing to undo nothing happens.
test("Cmd+Z undoes each step newest first and Cmd+Shift+Z redoes them", async ({ page }) => {
  const undone = answers(page, "Undo");
  const redone = answers(page, "Redo");
  await page.goto("/");
  const rows = page.getByRole("option");
  const input = page.getByRole("textbox", { name: "New task" });
  // An empty day opens with the new-task line focused; leave it so keys reach the app.
  await expect(input).toBeFocused();
  await input.blur();

  // Nothing to undo yet.
  await page.keyboard.press("Meta+z");
  await expect.poll(undone).toBe(1);
  await expect(rows).toHaveText([]);

  // Add two, edit one, complete the other and delete the edited one.
  await addTasks(page, "Buy milk", "Call mum");
  await rows.getByText("Call mum").click();
  await page.getByRole("textbox", { name: "Title" }).fill("Call dad");
  await page.keyboard.press("Enter");
  await input.blur();
  await expect(rows).toHaveText(["Buy milk", "Call dad"]);
  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(rows).toHaveText(["Call dad"]); // hidden after the grace period
  await expect(page.getByRole("option", { selected: true })).toHaveText("Call dad");
  await page.keyboard.press("Meta+Backspace");
  await expect(rows).toHaveText([]);

  const states = [
    ["Call dad"], // the delete undone
    ["Buy milk", "Call dad"], // the complete undone
    ["Buy milk", "Call mum"], // the edit undone
    ["Buy milk"], // the second add undone
    [], // the first add undone
  ];
  for (const state of states) {
    await page.keyboard.press("Meta+z");
    await expect(rows).toHaveText(state);
  }
  await expect(rows.getByRole("checkbox", { name: "Done" })).toHaveCount(0); // none left

  // Nothing left to undo: nothing happens.
  await page.keyboard.press("Meta+z");
  await expect.poll(undone).toBe(7);
  await expect(rows).toHaveText([]);

  for (const state of [...[...states].reverse().slice(1), []]) {
    await page.keyboard.press("Meta+Shift+z");
    await expect(rows).toHaveText(state);
  }
  await expect(page.getByRole("status")).toHaveText("");

  await expect.poll(redone).toBe(5);
  await page.reload();
  await expect(rows).toHaveText([]);
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText(["Buy milk"]);
});

// AC-20: undone steps are saved: after a reload the list is as undone.
test("an undo is saved", async ({ page }) => {
  const undone = answers(page, "Undo");
  await page.goto("/");
  await addTasks(page, "Buy milk", "Call mum");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");

  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["Buy milk"]);
  await expect.poll(undone).toBe(1);
  await page.reload();
  await expect(rows).toHaveText(["Buy milk"]);
});

// AC-20: inside a text field Cmd+Z acts on the text, not on the tasks.
test("Cmd+Z while typing does not undo a task", async ({ page }) => {
  let undos = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/Undo") || r.url().endsWith("/Redo")) undos++;
  });
  await page.goto("/");
  await addTasks(page, "Buy milk");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.focus();
  await page.keyboard.type("Call");
  await page.keyboard.press("Meta+z");
  await page.keyboard.press("Meta+Shift+z");

  await expect(page.getByRole("option").first()).toHaveText("Buy milk");
  await expect(input).toBeFocused();
  expect(undos).toBe(0);
});

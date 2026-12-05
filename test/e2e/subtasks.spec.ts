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

// AC-22..AC-24 of subtasks: the tree in the day list, the count that collapses it, and a parent's
// notes above its subtasks. Subtasks are seeded through the API (fixtures seedSubtask).
//
// Accessible names these specs rely on: rows are options named by title; a parent's count is the
// button "N of M subtasks done" with aria-expanded (expanded = its subtasks show).
import type { Locator, Page } from "@playwright/test";
import { expect, rpc, SEED, seedSubtask, seedTask, test } from "./fixtures";

/** The row of the task titled `title`. */
const row = (page: Page, title: string) => page.getByRole("option", { name: title, exact: true });

/** The left edge of a row's check: a subtask's sits one indent to the right of its parent's. */
async function checkLeft(r: Locator): Promise<number> {
  const box = await r.getByRole("checkbox", { name: "Done" }).boundingBox();
  if (!box) throw new Error("row check not visible");
  return box.x;
}

/** The colour a row's title is drawn in. */
function titleColor(r: Locator, title: string): Promise<string> {
  return r.getByText(title, { exact: true }).evaluate((e) => getComputedStyle(e).color);
}

/** Resolves once the core has answered a SetCollapsed. */
function collapsedSaved(page: Page) {
  return page.waitForResponse((r) => r.url().endsWith("/SetCollapsed") && r.ok());
}

/** P "Pack the car" with S1 and S2, then the top-level Q "Buy snacks", all open. */
async function seedTree(page: Page): Promise<{ p: string; s1: string; s2: string }> {
  const p = await seedTask(page, "Pack the car");
  const s1 = await seedSubtask(page, "Fill the tank", p);
  const s2 = await seedSubtask(page, "Check the oil", p);
  await seedTask(page, "Buy snacks");
  return { p, s1, s2 };
}

// AC-22: an open subtask shows indented right below its parent, a completed one is hidden but counted.
test("subtasks show indented under their parent with a done count", async ({ page }) => {
  const { s1 } = await seedTree(page);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: s1 });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);
  const parent = row(page, "Pack the car");
  const count = parent.getByRole("button", { name: "1 of 2 subtasks done" });
  await expect(count).toHaveText("1/2");
  await expect(count).toHaveAttribute("aria-expanded", "true");
  expect(await checkLeft(row(page, "Check the oil"))).toBeGreaterThan(await checkLeft(parent));
  expect(await checkLeft(row(page, "Buy snacks"))).toBe(await checkLeft(parent));
  // The header counts top-level tasks only.
  await expect(page.locator("header")).toContainText("2 open");
});

// AC-22: with show completed on, the completed subtask shows dimmed in its place.
test("a completed subtask shows dimmed in place with show completed on", async ({ page }) => {
  const { s1 } = await seedTree(page);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: s1 });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);

  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  const done = row(page, "Fill the tank");
  const open = row(page, "Check the oil");
  expect(await checkLeft(done)).toBe(await checkLeft(open));
  expect(await titleColor(done, "Fill the tank")).not.toBe(await titleColor(open, "Check the oil"));
});

// AC-23: c on a subtask hides its parent's subtasks and selects the parent; it survives a restart; c shows them again.
test("c collapses a parent from its subtask and expands it again", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const count = row(page, "Pack the car").getByRole("button", { name: "0 of 2 subtasks done" });
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(row(page, "Fill the tank")).toHaveAttribute("aria-selected", "true");
  let saved = collapsedSaved(page);
  await page.keyboard.press("c");
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  await expect(row(page, "Pack the car")).toBeFocused();
  await expect(count).toHaveAttribute("aria-expanded", "false");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "false");

  await page.keyboard.press("j");
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  saved = collapsedSaved(page);
  await page.keyboard.press("c");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "true");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

// AC-23: the count is also the chevron: a click hides the subtasks and another shows them.
test("clicking the count collapses and expands the subtasks", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const count = row(page, "Pack the car").getByRole("button", { name: "0 of 2 subtasks done" });
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  // A selected subtask that hides hands the selection to its parent.
  await row(page, "Check the oil").click();
  await expect(row(page, "Check the oil")).toHaveAttribute("aria-selected", "true");
  const saved = collapsedSaved(page);
  await count.click();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "false");
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await count.click();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "true");
});

// AC-24: a parent's expanded notes show right below it, above its subtasks.
test("a parent's notes open between it and its subtasks", async ({ page }) => {
  const { p } = await seedTree(page);
  await rpc(page, "UpdateTask", {
    clientId: SEED,
    task: { id: p, notes: "Jack and spare wheel" },
    updateMask: "notes",
  });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
  const notes = page.getByRole("textbox", { name: "Notes" });
  await expect(notes).toHaveValue("Jack and spare wheel");
  const parent = await row(page, "Pack the car")
    .getByRole("checkbox", { name: "Done" })
    .boundingBox();
  const box = await notes.boundingBox();
  const first = await row(page, "Fill the tank").boundingBox();
  if (!parent || !box || !first) throw new Error("rows not visible");
  expect(box.y).toBeGreaterThan(parent.y + parent.height);
  expect(box.y + box.height).toBeLessThanOrEqual(first.y);
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

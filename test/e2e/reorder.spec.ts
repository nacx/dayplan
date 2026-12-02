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

// Drag and drop reordering in the day list (AC-7, AC-12, AC-13, AC-17, AC-18), and the
// calendar-views rule that a completed task never changes day. Rows are dragged
// with Playwright's mouse (down, move in steps, up), which WebKit turns into native drag events.
import type { Locator, Page } from "@playwright/test";
import {
  addTasks,
  answers,
  expect,
  failNextWrites,
  rpc,
  SEED,
  seedTask,
  setDelay,
  settled,
  test,
} from "./fixtures";

/** Presses on `row` and moves the pointer, in steps, to the `edge` of `over`, without dropping. */
async function dragTo(page: Page, row: Locator, over: Locator, edge: "top" | "bottom") {
  await settled(page); // rows still sliding after the last move aren't where they'll be
  const from = (await row.boundingBox())!;
  const to = (await over.boundingBox())!;
  await page.mouse.move(from.x + 40, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + 44, from.y + from.height / 2 - 6, { steps: 4 });
  await page.mouse.move(to.x + 44, edge === "top" ? to.y + 4 : to.y + to.height - 4, {
    steps: 10,
  });
}

/** Drags `row` and drops it on the `edge` of `over`. */
async function drag(page: Page, row: Locator, over: Locator, edge: "top" | "bottom") {
  await dragTo(page, row, over, edge);
  await page.mouse.up();
}

/** Opens today's list with the given tasks and leaves the new-task line, so keys reach the list. */
async function open(page: Page, ...titles: string[]) {
  await page.goto("/");
  await addTasks(page, ...titles);
  await page.getByRole("textbox", { name: "New task" }).blur();
}

// AC-12: dragging C between A and B shows A, C, B at once, without waiting on the core, and after a reload.
test("dragging a task between two others reorders the list", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");

  // The drop indicator shows where the task would land while it is dragged.
  await dragTo(page, rows.nth(2), rows.nth(0), "bottom");
  await expect(rows.nth(0)).toHaveClass(/drop-bottom/);
  await expect(rows.nth(2)).toHaveClass(/dragging/);
  await setDelay(page, 3000);
  await page.mouse.up();
  await expect(rows).toHaveText(["A", "C", "B"], { timeout: 1000 });
  await expect(page.locator(".drop-top, .drop-bottom, .dragging")).toHaveCount(0);
  // The drag didn't start an edit.
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);

  await expect.poll(moved, { timeout: 10_000 }).toBe(1);
  await setDelay(page, 0);
  await page.reload();
  await expect(rows).toHaveText(["A", "C", "B"]);

  // To the top and to the bottom.
  await drag(page, rows.nth(2), rows.nth(0), "top");
  await expect(rows).toHaveText(["B", "A", "C"]);
  await drag(page, rows.nth(0), rows.nth(2), "bottom");
  await expect(rows).toHaveText(["A", "C", "B"]);
  await expect.poll(moved).toBe(3);
});

// AC-13: releasing a drag outside the list, or dropping a task on its own place, changes nothing and records no undo step.
test("a drag released outside the list changes nothing", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");

  await dragTo(page, rows.nth(2), rows.nth(0), "bottom");
  await expect(rows.nth(0)).toHaveClass(/drop-bottom/);
  await page.mouse.move(10, 10, { steps: 10 }); // out of the list, over the window's top
  await expect(page.locator(".drop-top, .drop-bottom")).toHaveCount(0);
  await page.mouse.up();
  await expect(rows).toHaveText(["A", "B", "C"]);

  // Dropped where it already is: between its own neighbours.
  await drag(page, rows.nth(1), rows.nth(0), "bottom");
  await expect(rows).toHaveText(["A", "B", "C"]);
  await expect(page.locator(".dragging")).toHaveCount(0);

  // No move was sent or recorded: Cmd+Z undoes the last add.
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["A", "B"]);
  expect(moved()).toBe(0);
});

// AC-13: after a drag released outside the list, the next drag still lands. WebKit sends the
// cancelled drag's last "dragleave" at the start of the next one (guarded in lib/dragfix.ts).
test("a drag after a cancelled one still lands", async ({ page }) => {
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");

  await dragTo(page, rows.nth(2), rows.nth(0), "bottom");
  await page.mouse.move(10, 10, { steps: 10 }); // out of the list
  await page.mouse.up();
  await expect(rows).toHaveText(["A", "B", "C"]);

  await dragTo(page, rows.nth(2), rows.nth(0), "top");
  await expect(rows.nth(0)).toHaveClass(/drop-top/);
  await page.mouse.up();
  await expect(rows).toHaveText(["C", "A", "B"]);
  await drag(page, rows.nth(0), rows.nth(2), "bottom");
  await expect(rows).toHaveText(["A", "B", "C"]);
});

// AC-13: Esc during a drag cancels it.
test("Esc during a drag cancels it", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");

  await dragTo(page, rows.nth(2), rows.nth(0), "bottom");
  await expect(rows.nth(0)).toHaveClass(/drop-bottom/);
  await page.keyboard.press("Escape");
  await page.mouse.up();
  await expect(rows).toHaveText(["A", "B", "C"]);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["A", "B"]);
  expect(moved()).toBe(0);
});

// AC-12: a row being edited isn't dragged from its title field, so text selection keeps working.
test("a row is not dragged from its title field while it is edited", async ({ page }) => {
  await open(page, "A", "B", "Call the plumber tomorrow");
  const rows = page.getByRole("option");
  await rows.getByText("Call the plumber").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();

  await drag(page, title, rows.nth(0), "bottom");
  await expect(page.locator(".dragging")).toHaveCount(0);
  await expect(rows.nth(2).getByRole("textbox", { name: "Title" })).toBeFocused();

  // Pressing and moving across the title selects text.
  const box = (await title.boundingBox())!;
  await page.mouse.move(box.x + 5, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + 80, box.y + box.height / 2, { steps: 8 });
  await page.mouse.up();
  const selected = await title.evaluate(
    (e: HTMLInputElement) => e.selectionEnd! - e.selectionStart!,
  );
  expect(selected).toBeGreaterThan(0);
  await title.press("Escape");
  await expect(rows).toHaveText(["A", "B", "Call the plumber tomorrow"]);
});

// AC-7: with show completed on, a done task is dragged like any other, stays done, and is a neighbour.
test("completed tasks are dragged and are neighbours", async ({ page }) => {
  await open(page, "A", "D", "B");
  const rows = page.getByRole("option");
  await page.getByRole("button", { name: "Show completed" }).click();
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(rows.nth(1).getByRole("checkbox")).toBeChecked();

  await drag(page, rows.nth(1), rows.nth(2), "bottom");
  await expect(rows).toHaveText(["A", "B", "D"]);
  await expect(rows.nth(2).getByRole("checkbox")).toBeChecked();

  await drag(page, rows.nth(0), rows.nth(2), "top");
  await expect(rows).toHaveText(["B", "A", "D"]);
  await page.reload();
  await expect(rows).toHaveText(["B", "A", "D"]);
  await expect(rows.nth(2).getByRole("checkbox")).toBeChecked();
});

// A completed task never changes day by drag (calendar-views ADR 0020): a task of yesterday
// completed today shows in today's list but can't be dropped among today's tasks.
test("a completed task of another day can't be dragged into today", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  const y = await seedTask(page, "Y", "2026-11-30");
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: y });
  await open(page, "A", "B");
  const rows = page.getByRole("option");
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText(["Y", "A", "B"]);

  await dragTo(page, rows.nth(0), rows.nth(1), "bottom");
  await expect(page.locator(".drop-top, .drop-bottom")).toHaveCount(0);
  await page.mouse.up();
  await expect(rows).toHaveText(["Y", "A", "B"]);
  expect(moved()).toBe(0);

  // Today's tasks still drag after the refused drop.
  await drag(page, rows.nth(2), rows.nth(1), "top");
  await expect(rows).toHaveText(["Y", "B", "A"]);
  await page.reload();
  await expect(rows).toHaveText(["Y", "B", "A"]);
  await expect(rows.nth(0).getByRole("checkbox", { name: "Done" })).toBeChecked();
});

// AC-18: dragged while the filter shows only A and D, D lands right before A among all tasks.
test("a drag while filtering places the task among the hidden rows", async ({ page }) => {
  await open(page, "A match", "B", "C", "D match");
  const rows = page.getByRole("option");
  const bar = page.getByRole("textbox", { name: "New task" });
  await bar.fill("/match");
  await expect(rows).toHaveText(["A match", "D match"]);
  await bar.blur();

  await drag(page, rows.nth(1), rows.nth(0), "top");
  await expect(rows).toHaveText(["D match", "A match"]);
  await bar.focus();
  await bar.press("Escape");
  await expect(rows).toHaveText(["D match", "A match", "B", "C"]);
});

// AC-18: with completed tasks hidden, B dragged above A lands before A, and H stays after A.
test("a drag with completed tasks hidden keeps them in place", async ({ page }) => {
  await open(page, "A", "H", "B");
  const rows = page.getByRole("option");
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await page.keyboard.press("x");
  await expect(rows).toHaveText(["A", "B"]); // H hides after its grace period

  await drag(page, rows.nth(1), rows.nth(0), "top");
  await expect(rows).toHaveText(["B", "A"]);
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText(["B", "A", "H"]);
});

// AC-17: a drop the core rejects returns the task to its place with the quiet notice.
test("a rejected drop is rolled back with a quiet notice", async ({ page }) => {
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");
  await setDelay(page, 500);
  await failNextWrites(page, 1);

  await drag(page, rows.nth(2), rows.nth(0), "bottom");
  await expect(rows).toHaveText(["A", "C", "B"]); // optimistic, before the core answers
  await expect(page.getByRole("status")).toHaveText("Couldn't save — change reverted");
  await expect(rows).toHaveText(["A", "B", "C"]);
});

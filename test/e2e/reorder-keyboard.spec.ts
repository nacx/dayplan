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

// Reordering from the keyboard (AC-14, AC-15, AC-16, AC-18): Alt+↑/↓ move the selected task past
// the visible row above or below it.
import type { Page } from "@playwright/test";
import { addTasks, answers, expect, NOW, rpc, SEED, seedTask, setNow, test } from "./fixtures";

/** Opens today's list with the given tasks and leaves the new-task line, so keys reach the list. */
async function open(page: Page, ...titles: string[]) {
  await page.goto("/");
  await addTasks(page, ...titles);
  await page.getByRole("textbox", { name: "New task" }).blur();
}

/** Selects the row titled `title` from the keyboard: ↓ to the first row, then j until it. */
async function selectRow(page: Page, title: string) {
  const selected = page.getByRole("option", { selected: true });
  await page.keyboard.press("ArrowDown");
  for (let i = 0; i < 10 && (await selected.textContent())?.trim() !== title; i++) {
    await page.keyboard.press("j");
  }
  await expect(selected).toHaveText(title);
}

// AC-14: Alt+↑/↓ move the selected task one row, it stays selected; at the ends and while typing nothing happens.
test("Alt+arrows move the selected task", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");
  const selected = page.getByRole("option", { selected: true });

  await selectRow(page, "B");
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows).toHaveText(["B", "A", "C"]);
  await expect(selected).toHaveText("B");
  await page.keyboard.press("Alt+ArrowUp"); // already first
  await expect(rows).toHaveText(["B", "A", "C"]);

  await page.keyboard.press("Alt+ArrowDown");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["A", "C", "B"]);
  await expect(selected).toHaveText("B");
  await expect(rows.nth(2)).toBeFocused();
  await page.keyboard.press("Alt+ArrowDown"); // already last
  await expect(rows).toHaveText(["A", "C", "B"]);
  await expect.poll(moved).toBe(3);

  // While the title is edited, Alt+↑ belongs to the text field.
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("Alt+ArrowUp");
  await title.press("Escape");
  await expect(rows).toHaveText(["A", "C", "B"]);

  await page.reload();
  await expect(rows).toHaveText(["A", "C", "B"]);
  expect(moved()).toBe(3);
});

// AC-15: a carried-over task moved down into today's tasks becomes today's, first; Alt+↑ on today's first task under carried-over rows changes nothing.
test("Alt+arrows across the carried-over boundary", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await setNow(page, "2026-11-30T09:00:00+01:00");
  await page.goto("/");
  await addTasks(page, "X", "Y");
  await setNow(page, NOW);
  await page.reload();
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await open(page, "A");
  const rows = page.getByRole("option");
  const selected = page.getByRole("option", { selected: true });
  const carried = (title: string) =>
    rows.filter({ hasText: title }).getByRole("img", { name: "Carried over" });
  await expect(rows).toHaveText(["X", "Y", "A"]);
  await expect(carried("X")).toBeVisible();
  await expect(carried("Y")).toBeVisible();
  await expect(carried("A")).toHaveCount(0);

  await selectRow(page, "X");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["Y", "X", "A"]);
  await expect(carried("X")).toHaveCount(0);
  await expect(carried("Y")).toBeVisible();
  await expect(selected).toHaveText("X");
  await expect.poll(moved).toBe(1);

  // X is now today's first task, right under carried-over Y.
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows).toHaveText(["Y", "X", "A"]);
  await expect(carried("X")).toHaveCount(0);

  await page.reload();
  await expect(rows).toHaveText(["Y", "X", "A"]);
  await expect(carried("X")).toHaveCount(0);
  expect(moved()).toBe(1);
});

// AC-6: within a carried-over block, Alt+↓ moves a task past a task completed on that earlier day (not shown today) and the order holds after a reload.
test("Alt+arrows within a carried-over block with tasks completed on that day", async ({
  page,
}) => {
  const moved = answers(page, "MoveTask");
  await setNow(page, "2026-11-30T09:00:00+01:00");
  await page.goto("/");
  await addTasks(page, "X1", "X2", "Y", "X3");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await selectRow(page, "Y");
  await page.keyboard.press("x");
  await expect(
    page.getByRole("option", { name: "Y" }).getByRole("checkbox", { name: "Done" }),
  ).toBeChecked();
  await setNow(page, NOW);
  await page.reload();
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText(["X1", "X2", "X3"]);
  await page.getByRole("textbox", { name: "New task" }).blur();

  await selectRow(page, "X1");
  await page.keyboard.press("Alt+ArrowDown");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["X2", "X3", "X1"]);
  await expect.poll(moved).toBe(2);
  await expect(page.getByRole("status")).toHaveText("");

  await page.reload();
  await expect(rows).toHaveText(["X2", "X3", "X1"]);
  await expect(
    rows.filter({ hasText: "X1" }).getByRole("img", { name: "Carried over" }),
  ).toBeVisible();
});

// AC-16: Alt+↓ three times then Cmd+Z restores the order: the run is one undo step.
test("consecutive keyboard moves undo together", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C", "D");
  const rows = page.getByRole("option");

  await selectRow(page, "A");
  for (let i = 0; i < 3; i++) await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["B", "C", "D", "A"]);
  await expect.poll(moved).toBe(3);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["A", "B", "C", "D"]);
  await page.reload();
  await expect(rows).toHaveText(["A", "B", "C", "D"]);
});

// AC-16: after a drag, a keyboard move is its own undo step.
test("Cmd+Z after a drag and a keyboard move undoes only the keyboard move", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");

  // Drag C above A.
  const from = (await rows.nth(2).boundingBox())!;
  const to = (await rows.nth(0).boundingBox())!;
  await page.mouse.move(from.x + 40, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + 44, from.y + from.height / 2 - 6, { steps: 4 });
  await page.mouse.move(to.x + 44, to.y + 4, { steps: 10 });
  await page.mouse.up();
  await expect(rows).toHaveText(["C", "A", "B"]);

  await selectRow(page, "C");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["A", "C", "B"]);
  await expect.poll(moved).toBe(2);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["C", "A", "B"]);
});

// AC-18: Alt+↑ while the filter shows only A and D places D right before A among all tasks.
test("a keyboard move while filtering places the task among the hidden rows", async ({ page }) => {
  await open(page, "A match", "B", "C", "D match");
  const rows = page.getByRole("option");
  const bar = page.getByRole("textbox", { name: "New task" });
  await bar.fill("/match");
  await expect(rows).toHaveText(["A match", "D match"]);
  await bar.blur();

  await selectRow(page, "D match");
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows).toHaveText(["D match", "A match"]);
  await bar.focus();
  await bar.press("Escape");
  await expect(rows).toHaveText(["D match", "A match", "B", "C"]);
});

// AC-18: with completed tasks hidden, Alt+↑ on B lands it before A, and H stays after A.
test("a keyboard move with completed tasks hidden keeps them in place", async ({ page }) => {
  await open(page, "A", "H", "B");
  const rows = page.getByRole("option");
  await selectRow(page, "H");
  await page.keyboard.press("x");
  await expect(rows).toHaveText(["A", "B"]); // H hides after its grace period

  await selectRow(page, "B");
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows).toHaveText(["B", "A"]);
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText(["B", "A", "H"]);
});

// A completed task never changes day by a move (calendar-views ADR 0020): tasks of yesterday
// completed today reorder among themselves with Alt+↑/↓ but never adopt today.
test("Alt+arrows keep a completed task of another day on its day", async ({ page }) => {
  const moved = answers(page, "MoveTask");
  for (const t of ["Y", "Z"]) {
    const id = await seedTask(page, t, "2026-11-30");
    await rpc(page, "CompleteTask", { clientId: SEED, taskId: id });
  }
  await open(page, "A", "B");
  const rows = page.getByRole("option");
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText(["Y", "Z", "A", "B"]);

  await selectRow(page, "Y");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText(["Z", "Y", "A", "B"]);
  await page.keyboard.press("Alt+ArrowDown"); // into today's tasks: nothing
  await expect(rows).toHaveText(["Z", "Y", "A", "B"]);
  await expect.poll(moved).toBe(1);

  await page.reload();
  await expect(rows).toHaveText(["Z", "Y", "A", "B"]);
  await page.getByRole("button", { name: "Previous day" }).click();
  await expect(rows).toHaveText(["Z", "Y"]);
  expect(moved()).toBe(1);
});

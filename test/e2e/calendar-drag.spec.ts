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

// Drag and drop between days in the week and month views (calendar-views AC-17..AC-23, AC-25).
// Rows are dragged with Playwright's mouse (down, move in steps, up), which WebKit turns into
// native drag events, as in reorder.spec.ts. The UI contract is listed in calendar.ts.
import type { Locator, Page } from "@playwright/test";
import {
  cell,
  cellRow,
  cellRows,
  FRI,
  listRows,
  MON,
  open,
  SAT,
  slice,
  TUE,
  WED,
} from "./calendar";
import {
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

/** Where a drag ends over its target: the top or bottom edge of a row, or a cell's empty area. */
type Spot = { row: Locator; edge: "top" | "bottom" } | { empty: Locator };

/** Presses on `row` and moves the pointer, in steps, to `to`, without dropping. */
async function dragTo(page: Page, row: Locator, to: Spot) {
  await settled(page); // rows still sliding after the last move aren't where they'll be
  const from = (await row.boundingBox())!;
  let x: number;
  let y: number;
  if ("row" in to) {
    const box = (await to.row.boundingBox())!;
    x = box.x + Math.min(44, box.width / 2);
    y = to.edge === "top" ? box.y + 4 : box.y + box.height - 4;
  } else {
    const box = (await to.empty.boundingBox())!;
    x = box.x + box.width / 2;
    y = box.y + box.height - 12; // below the cell's rows
  }
  const fx = from.x + Math.min(40, from.width / 2);
  await page.mouse.move(fx, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(fx + 4, from.y + from.height / 2 - 6, { steps: 4 });
  await page.mouse.move(x, y, { steps: 12 });
  // WebKit applies a drag's pointer moves one move late: one more lands the last one.
  await page.mouse.move(x, y + 1);
}

/** Drags `row` and drops it at `to`. */
async function drag(page: Page, row: Locator, to: Spot) {
  await dragTo(page, row, to);
  await page.mouse.up();
}

/** Any drop indicator or drop-target highlight on screen. */
function indicators(page: Page): Locator {
  return page.locator(".drop-top, .drop-bottom, [data-day].drop");
}

/** Opens the week view on the current week (Monday 30 November to Sunday 6 December). */
async function openWeek(page: Page) {
  await open(page);
  await page.keyboard.press("w");
  await expect(cell(page, MON)).toBeVisible();
}

// AC-17: C dragged from Monday between Wednesday's A and B: Wednesday reads A, C, B at once,
// before the core answers, Monday no longer shows C, and the core keeps it.
test("a task dragged between two rows of another day lands there", slice(7), async ({ page }) => {
  const moved = answers(page, "MoveTask");
  await seedTask(page, "A", WED);
  await seedTask(page, "B", WED);
  await seedTask(page, "C", MON);
  await seedTask(page, "M2", MON);
  await openWeek(page);

  await dragTo(page, cellRow(page, MON, "C"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await expect(cellRow(page, WED, "A")).toHaveClass(/drop-bottom/);
  await setDelay(page, 3000);
  await page.mouse.up();
  await expect(cellRows(page, WED)).toHaveText(["A", "C", "B"], { timeout: 1000 });
  await expect(cellRows(page, MON)).toHaveText(["M2"]);
  await expect(indicators(page)).toHaveCount(0);

  await expect.poll(moved, { timeout: 10_000 }).toBe(1);
  await setDelay(page, 0);
  await page.reload();
  await expect(cellRows(page, WED)).toHaveText(["A", "C", "B"]);
  await expect(cellRows(page, MON)).toHaveText(["M2"]);
});

// AC-18: dropped on Friday's empty area, a task lands after B; dropped on empty Saturday, it is
// alone there.
test("a drop on a cell's empty area appends to that day", slice(7), async ({ page }) => {
  await seedTask(page, "A", FRI);
  await seedTask(page, "B", FRI);
  await seedTask(page, "X", MON);
  await seedTask(page, "Y", WED);
  await openWeek(page);

  await drag(page, cellRow(page, MON, "X"), { empty: cell(page, FRI) });
  await expect(cellRows(page, FRI)).toHaveText(["A", "B", "X"]);
  await expect(cellRows(page, MON)).toHaveCount(0);

  await drag(page, cellRow(page, WED, "Y"), { empty: cell(page, SAT) });
  await expect(cellRows(page, SAT)).toHaveText(["Y"]);
  await expect(cellRows(page, WED)).toHaveCount(0);

  await page.reload();
  await expect(cellRows(page, FRI)).toHaveText(["A", "B", "X"]);
  await expect(cellRows(page, SAT)).toHaveText(["Y"]);
});

// AC-19: C dragged above A in its own cell reorders the day to C, A, B, as in the list. Dropping
// a task back on its own place changes nothing and sends no move.
test("a drag inside a cell reorders the day", slice(7), async ({ page }) => {
  const moved = answers(page, "MoveTask");
  for (const t of ["A", "B", "C"]) await seedTask(page, t, WED);
  await openWeek(page);

  await drag(page, cellRow(page, WED, "B"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await expect(cellRows(page, WED)).toHaveText(["A", "B", "C"]);
  await expect(indicators(page)).toHaveCount(0);

  await drag(page, cellRow(page, WED, "C"), { row: cellRow(page, WED, "A"), edge: "top" });
  await expect(cellRows(page, WED)).toHaveText(["C", "A", "B"]);
  await expect.poll(moved).toBe(1);

  await page.keyboard.press("Shift+L");
  await page.keyboard.press("t");
  await page.keyboard.press("ArrowRight"); // Wednesday's list
  await expect(listRows(page)).toHaveText(["C", "A", "B"]);
});

// AC-20: in month view, a task dragged to a day in another week row lands on that day at the drop
// position.
test("a month view drag lands on a day of another week", slice(7), async ({ page }) => {
  const [later1, later2] = ["2026-12-16", "2026-12-17"];
  await seedTask(page, "P", later1);
  await seedTask(page, "Q", later1);
  await seedTask(page, "Mover", WED);
  await open(page);
  await page.keyboard.press("m");

  await dragTo(page, cellRow(page, WED, "Mover"), { row: cellRow(page, later1, "P"), edge: "top" });
  await expect(cellRow(page, later1, "P")).toHaveClass(/drop-top/);
  await page.mouse.up();
  await expect(cellRows(page, later1)).toHaveText(["Mover", "P", "Q"]);
  await expect(cellRows(page, WED)).toHaveCount(0);

  // And onto an empty day of yet another week row.
  await drag(page, cellRow(page, later1, "Mover"), { empty: cell(page, "2026-12-29") });
  await expect(cellRows(page, "2026-12-29")).toHaveText(["Mover"]);
  await expect(cellRows(page, later1)).toHaveText(["P", "Q"]);
  await expect(cellRows(page, later2)).toHaveCount(0);

  await page.reload();
  await expect(cellRows(page, "2026-12-29")).toHaveText(["Mover"]);
});

// AC-21: a drop from Monday onto Wednesday is one undo step: Cmd+Z puts it back on Monday at its
// old place, Cmd+Shift+Z on Wednesday again, also after switching views between the drop and
// the undo. No reload between the steps (undo history is per page load).
test("a drop is undone and redone in every view", slice(7), async ({ page }) => {
  for (const t of ["M1", "Mover", "M3"]) await seedTask(page, t, MON);
  await seedTask(page, "A", WED);
  await seedTask(page, "B", WED);
  await openWeek(page);

  await drag(page, cellRow(page, MON, "Mover"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await expect(cellRows(page, WED)).toHaveText(["A", "Mover", "B"]);
  await expect(cellRows(page, MON)).toHaveText(["M1", "M3"]);

  await page.keyboard.press("Meta+z");
  await expect(cellRows(page, MON)).toHaveText(["M1", "Mover", "M3"]);
  await expect(cellRows(page, WED)).toHaveText(["A", "B"]);
  await page.keyboard.press("Meta+Shift+z");
  await expect(cellRows(page, WED)).toHaveText(["A", "Mover", "B"]);
  await expect(cellRows(page, MON)).toHaveText(["M1", "M3"]);

  // Switch views, then undo in the month view and redo in the list.
  await page.keyboard.press("m");
  await expect(cellRows(page, WED)).toHaveText(["A", "Mover", "B"]);
  await page.keyboard.press("Meta+z");
  await expect(cellRows(page, MON)).toHaveText(["M1", "Mover", "M3"]);
  await expect(cellRows(page, WED)).toHaveText(["A", "B"]);
  await page.keyboard.press("Shift+L");
  await page.keyboard.press("t");
  await page.keyboard.press("ArrowRight"); // Wednesday's list
  await expect(listRows(page)).toHaveText(["A", "B"]);
  await page.keyboard.press("Meta+Shift+z");
  await expect(listRows(page)).toHaveText(["A", "Mover", "B"]);
});

// AC-22: with show completed on, a completed task dragged to another day's cell shows no drop
// indicator and stays on its day; dragged within its own cell, it reorders.
test("a completed task stays on its day", slice(7), async ({ page }) => {
  const moved = answers(page, "MoveTask");
  const [mon, wed] = ["2026-12-07", "2026-12-09"]; // next week: no completion-day twins
  const done = await seedTask(page, "Done", mon);
  await seedTask(page, "Open", mon);
  await seedTask(page, "A", wed);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: done });
  await open(page);
  await page.keyboard.press("h");
  await page.keyboard.press("w");
  await page.keyboard.press("ArrowRight");
  await expect(cellRows(page, mon)).toHaveText(["Done", "Open"]);

  await dragTo(page, cellRow(page, mon, "Done"), { row: cellRow(page, wed, "A"), edge: "bottom" });
  await expect(indicators(page)).toHaveCount(0);
  await page.mouse.up();
  await dragTo(page, cellRow(page, mon, "Done"), { empty: cell(page, wed) });
  await expect(indicators(page)).toHaveCount(0);
  await page.mouse.up();
  await expect(cellRows(page, mon)).toHaveText(["Done", "Open"]);
  await expect(cellRows(page, wed)).toHaveText(["A"]);
  expect(moved()).toBe(0);

  await drag(page, cellRow(page, mon, "Done"), { row: cellRow(page, mon, "Open"), edge: "bottom" });
  await expect(cellRows(page, mon)).toHaveText(["Open", "Done"]);
  await expect(cellRow(page, mon, "Done").getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect.poll(moved).toBe(1);
});

// AC-23: a task carried over from Monday, dragged from today's cell onto Friday, shows only on
// Friday (no longer in today's cell or Monday's); the same from its own past cell.
test(
  "a carried-over task dragged from today's cell moves to that day",
  slice(7),
  async ({ page }) => {
    await seedTask(page, "Carried", MON);
    await seedTask(page, "Old", MON);
    await seedTask(page, "F1", FRI);
    await openWeek(page);
    await expect(cellRow(page, TUE, "Carried")).toHaveCount(1);
    await expect(cellRow(page, MON, "Carried")).toHaveCount(1);

    await drag(page, cellRow(page, TUE, "Carried"), { empty: cell(page, FRI) });
    await expect(cellRows(page, FRI)).toHaveText(["F1", "Carried"]);
    await expect(cellRow(page, TUE, "Carried")).toHaveCount(0);
    await expect(cellRow(page, MON, "Carried")).toHaveCount(0);

    // From its own past cell, onto a row of a later day.
    await drag(page, cellRow(page, MON, "Old"), { row: cellRow(page, FRI, "F1"), edge: "top" });
    await expect(cellRows(page, FRI)).toHaveText(["Old", "F1", "Carried"]);
    await expect(cellRows(page, MON)).toHaveCount(0);
    await expect(cellRows(page, TUE)).toHaveCount(0);

    await page.reload();
    await expect(cellRows(page, FRI)).toHaveText(["Old", "F1", "Carried"]);
    await expect(cellRows(page, TUE)).toHaveCount(0);
  },
);

// AC-25: a drop the core rejects shows at once, then returns the task to its day and place with
// the quiet inline notice.
test("a rejected drop is rolled back with a quiet notice", slice(7), async ({ page }) => {
  for (const t of ["M1", "Mover", "M3"]) await seedTask(page, t, MON);
  await seedTask(page, "A", WED);
  await seedTask(page, "B", WED);
  await openWeek(page);
  await setDelay(page, 500);
  await failNextWrites(page, 1);

  await drag(page, cellRow(page, MON, "Mover"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await expect(cellRows(page, WED)).toHaveText(["A", "Mover", "B"]); // optimistic
  await expect(page.getByRole("status")).toHaveText("Couldn't save — change reverted");
  await expect(cellRows(page, MON)).toHaveText(["M1", "Mover", "M3"]);
  await expect(cellRows(page, WED)).toHaveText(["A", "B"]);
  await expect(page.getByRole("dialog")).toHaveCount(0);
});

// AC-17: after a drag released outside the grid, the next drag still lands. WebKit sends the
// cancelled drag's last "dragleave" at the start of the next one (guarded in lib/dragfix.ts).
test("a drag after a cancelled one still lands in a cell", slice(7), async ({ page }) => {
  await seedTask(page, "A", WED);
  await seedTask(page, "C", MON);
  await openWeek(page);

  await dragTo(page, cellRow(page, MON, "C"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await page.mouse.move(10, 10, { steps: 10 }); // out of the grid
  await expect(indicators(page)).toHaveCount(0);
  await page.mouse.up();
  await expect(cellRows(page, MON)).toHaveText(["C"]);

  await dragTo(page, cellRow(page, MON, "C"), { row: cellRow(page, WED, "A"), edge: "bottom" });
  await expect(cellRow(page, WED, "A")).toHaveClass(/drop-bottom/);
  await page.mouse.up();
  await expect(cellRows(page, WED)).toHaveText(["A", "C"]);
  await expect(cellRows(page, MON)).toHaveCount(0);
});

test.describe("with reduced motion", () => {
  test.use({ reducedMotion: "reduce" });

  // AC-17: with reduced motion a drop to another day lands without a slide.
  test("a drop to another day lands without a slide", slice(7), async ({ page }) => {
    await seedTask(page, "A", WED);
    await seedTask(page, "C", MON);
    await openWeek(page);

    await drag(page, cellRow(page, MON, "C"), { row: cellRow(page, WED, "A"), edge: "bottom" });
    await expect(cellRows(page, WED)).toHaveText(["A", "C"]);
    const running = await page.evaluate(
      () => document.getAnimations().filter((a) => a.playState === "running").length,
    );
    expect(running).toBe(0);
  });
});

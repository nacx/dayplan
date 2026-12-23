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

// Add a task in place by clicking below the last task in the list view (list-inline-add,
// AC-1..AC-14): a click in the empty space below the list's rows opens the in-place new-task line
// at the end of the shown day; Enter adds there and chains, Esc or an empty blur closes it; the
// `/` filter blocks the click, the priority filter gives the task its level. Hovering that empty
// space shows a faint "+ Add a task" hint where the line will open, in the list and in the week
// and month cells.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - the empty area below a day's rows (the list's, a week column's, a month card's) is the element
//   `[data-add-area]`; its hover hint is its `.ghost` child (aria-hidden), whose plus is `.plus`;
// - the new-task line is the textbox "New task" in an option of its own, whose plus is `.plus`
//   (the command bar is the first "New task" textbox);
// - the list's empty-state message reads "Nothing here yet…" today and "Nothing planned for …"
//   on another day; with a filter that hides every row it reads "No matches.".
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  cell,
  cellRows,
  counterLevel,
  listRow,
  listRows,
  MON,
  open,
  TUE,
  THU,
  FRI,
  WED,
  showFilters,
} from "./calendar";
import {
  answers,
  expect,
  expectTitles,
  pbDate,
  requests,
  rpc,
  seedComplete,
  seedSubtask,
  seedTask,
  seedWith,
  selectRow,
  test,
  settled,
} from "./fixtures";

/** Every "New task" textbox: the bar first, then any new-task line. */
function newTasks(page: Page | Locator): Locator {
  return page.getByRole("textbox", { name: "New task" });
}

/** The list's new-task line (the bar is the first "New task"). */
function line(page: Page): Locator {
  return newTasks(page).nth(1);
}

/** The list's option holding the new-task line. */
function lineRow(page: Page): Locator {
  return listRows(page).filter({ has: newTasks(page) });
}

/** The list's task rows, without the new-task line's option. */
function tasks(page: Page): Locator {
  return listRows(page).filter({ hasNot: newTasks(page) });
}

/** The selected task rows (the new-task line's option is always aria-selected: not counted). */
function selectedTasks(page: Page): Locator {
  return page.getByRole("option", { selected: true }).filter({ hasNot: newTasks(page) });
}

/** The list's empty area below its rows (the click target and the hint's host). */
function listArea(page: Page): Locator {
  return page.locator('[data-page="live"] [data-add-area]');
}

/** The empty area of `day`'s week column or month card. */
function cellArea(page: Page, day: string): Locator {
  return cell(page, day).locator("[data-add-area]");
}

/** The hover hint of an area. */
function ghost(area: Locator): Locator {
  return area.locator(".ghost");
}

/** The plus of the option holding the new-task line inside `scope` (the list, or a cell). */
function linePlus(scope: Locator): Locator {
  // `has` is queried inside each option, so it is rooted at the page, not at `scope`.
  return scope
    .getByRole("option")
    .filter({ has: newTasks(scope.page()) })
    .locator(".plus");
}

/**
 * Whether `el` is drawn: it exists, has a size, and neither it nor an ancestor is hidden by
 * display, visibility or a zero opacity (`toBeVisible` counts opacity 0 as visible).
 */
async function drawn(el: Locator): Promise<boolean> {
  if ((await el.count()) === 0) return false;
  return el.first().evaluate((e) => {
    const r = e.getBoundingClientRect();
    if (r.width === 0 || r.height === 0) return false;
    for (let n: Element | null = e; n; n = n.parentElement) {
      const s = getComputedStyle(n);
      if (s.display === "none" || s.visibility === "hidden" || Number(s.opacity) === 0) {
        return false;
      }
    }
    return true;
  });
}

/** The box of `el`, which must be shown. */
async function box(el: Locator): Promise<{ x: number; y: number; width: number; height: number }> {
  const b = await el.boundingBox();
  if (!b) throw new Error("element not shown");
  return b;
}

/** A point in the empty space `dy` pixels below `row`, at the row's horizontal centre. */
async function below(row: Locator, dy = 40): Promise<{ x: number; y: number }> {
  const b = await box(row);
  return { x: b.x + b.width / 2, y: b.y + b.height + dy };
}

/** Clicks the empty space `dy` pixels below `row`. */
async function clickBelow(page: Page, row: Locator, dy = 40): Promise<void> {
  const at = await below(row, dy);
  await page.mouse.click(at.x, at.y);
}

/** Moves the pointer onto the empty space `dy` pixels below `row`. */
async function hoverBelow(page: Page, row: Locator, dy = 40): Promise<void> {
  const at = await below(row, dy);
  await page.mouse.move(at.x, at.y);
}

/** A task as the core's snapshot has it (the fields these specs read). */
type CoreTask = {
  id: string;
  title: string;
  parentId?: string;
  day?: { year: number; month: number; day: number };
  rank?: string;
  priority?: string;
  completedAt?: string;
};

/** The top-level tasks the core has on `day`, completed ones included, in the day's order. */
async function coreDay(page: Page, day: string): Promise<CoreTask[]> {
  const res = await rpc<{ tasks?: CoreTask[] }>(page, "GetSnapshot", {
    from: pbDate(day),
    to: pbDate(day),
  });
  const want = pbDate(day);
  return (res.tasks ?? [])
    .filter((t) => !t.parentId)
    .filter(
      (t) => t.day?.year === want.year && t.day.month === want.month && t.day.day === want.day,
    )
    .sort((a, b) =>
      (a.rank ?? "") < (b.rank ?? "") ? -1 : (a.rank ?? "") > (b.rank ?? "") ? 1 : 0,
    );
}

/** The titles of the top-level tasks the core has on `day`, in order. */
async function coreTitles(page: Page, day: string): Promise<string[]> {
  return (await coreDay(page, day)).map((t) => t.title);
}

/** Task `title` as the core has it, among `day`'s tasks and subtasks. */
async function coreTask(page: Page, title: string, day = TUE): Promise<CoreTask> {
  const res = await rpc<{ tasks?: CoreTask[] }>(page, "GetSnapshot", {
    from: pbDate(day),
    to: pbDate(day),
  });
  const task = res.tasks?.find((t) => t.title === title);
  if (!task) throw new Error(`no task "${title}" on ${day}`);
  return task;
}

/** The left edge of a row's check: a subtask's sits one indent to the right of its parent's. */
async function checkLeft(r: Locator): Promise<number> {
  return (await box(r.getByRole("checkbox", { name: "Done" }))).x;
}

/** Seeds today's A, B, C and opens the list with the keyboard free. */
async function seedABC(page: Page): Promise<void> {
  for (const t of ["A", "B", "C"]) await seedTask(page, t, TUE);
  await open(page);
  await expectTitles(listRows(page), ["A", "B", "C"]);
}

// AC-1: with A, B, C and B selected, a click on the empty space below C opens a focused, empty
// "New task" line after C, the last option of the list, and clears the selection.
test("AC-1: a click below the last task opens the line at the end", async ({ page }) => {
  await seedABC(page);
  await selectRow(page, "B");
  await expect(selectedTasks(page)).toHaveCount(1);

  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("");
  await expect(line(page)).toHaveAttribute("placeholder", "Add a task");
  await expect(newTasks(page)).toHaveCount(2);
  await expect(lineRow(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveCount(4);
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  await expectTitles(tasks(page), ["A", "B", "C"]);
  expect((await box(lineRow(page))).y).toBeGreaterThanOrEqual(
    (await box(listRow(page, "C"))).y + (await box(listRow(page, "C"))).height - 1,
  );
  await expect(selectedTasks(page)).toHaveCount(0);
});

// AC-1 (edge: a title edit open when clicking below): the edit is committed first, then the line
// opens at the end.
test("AC-1: a click below commits an open title edit, then opens the line", async ({ page }) => {
  await seedABC(page);
  await listRow(page, "B").getByText("B", { exact: true }).click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  const update = page.waitForResponse((r) => r.url().endsWith("/UpdateTask") && r.ok());
  await title.fill("B edited");

  await clickBelow(page, listRows(page).last());
  await update;
  await expect(line(page)).toBeFocused();
  await expectTitles(tasks(page), ["A", "B edited", "C"]);
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  expect(await coreTitles(page, TUE)).toEqual(["A", "B edited", "C"]);
});

// AC-2: with one task in a tall window, a click near the bottom of the list area, far below the
// task, opens the line after it.
test("AC-2: the whole empty area below the rows is the target", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 1000 });
  await seedTask(page, "Only", TUE);
  await open(page);
  await expectTitles(listRows(page), ["Only"]);

  const row = await box(listRow(page, "Only"));
  const y = 1000 - 120; // near the bottom of the window, inside the list area
  expect(y - (row.y + row.height)).toBeGreaterThan(600);
  await page.mouse.click(row.x + row.width / 2, y);

  await expect(line(page)).toBeFocused();
  await expect(listRows(page)).toHaveCount(2);
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  await expectTitles(tasks(page), ["Only"]);
});

// AC-3: typing D, Enter, E, Enter on the line opened below A, B, C adds D and E at the end, in
// order; the line stays open, empty and focused below E; after a reload D and E follow C on today.
test("AC-3: Enter adds at the end of the day and chains", async ({ page }) => {
  const saved = answers(page, "AddTask");
  await seedABC(page);
  const seeded = saved();

  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  await page.keyboard.type("D");
  await page.keyboard.press("Enter");
  await expectTitles(tasks(page), ["A", "B", "C", "D"]);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("");
  await page.keyboard.type("E");
  await page.keyboard.press("Enter");

  await expectTitles(tasks(page), ["A", "B", "C", "D", "E"]);
  await expect(listRows(page)).toHaveCount(6);
  const last = listRows(page).last().getByRole("textbox", { name: "New task" });
  await expect(last).toBeFocused();
  await expect(last).toHaveValue("");
  await expect.poll(() => saved() - seeded).toBe(2);

  await page.reload();
  await expectTitles(listRows(page), ["A", "B", "C", "D", "E"]);
  expect(await coreTitles(page, TUE)).toEqual(["A", "B", "C", "D", "E"]);
});

// AC-3 (edge: carried-over tasks at the top of today): they don't change "the end": the new task
// goes after today's last task, and the carried-over one keeps its day.
test("AC-3: carried-over tasks don't change where the line adds", async ({ page }) => {
  await seedTask(page, "Old errand", MON); // unfinished on Monday: carried into today, first
  for (const t of ["A", "B", "C"]) await seedTask(page, t, TUE);
  await open(page);
  await expectTitles(listRows(page), ["Old errand", "A", "B", "C"]);

  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("D");
  await page.keyboard.press("Enter");
  await done;

  await expectTitles(tasks(page), ["Old errand", "A", "B", "C", "D"]);
  expect(await coreTitles(page, TUE)).toEqual(["A", "B", "C", "D"]);
  expect(await coreTitles(page, MON)).toEqual(["Old errand"]);
});

// AC-4: on tomorrow's list with X, a click below X and "Y", Enter puts Y on tomorrow after X,
// not on today.
test("AC-4: the line adds to the day the list shows", async ({ page }) => {
  await seedTask(page, "Today's task", TUE);
  await seedTask(page, "X", WED);
  await open(page);
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("heading")).toHaveText("Tomorrow, Dec 2");
  await expectTitles(listRows(page), ["X"]);
  await settled(page); // the day slides in: measure where it settles

  await clickBelow(page, listRow(page, "X"));
  await expect(line(page)).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("Y");
  await page.keyboard.press("Enter");
  await done;

  await expectTitles(tasks(page), ["X", "Y"]);
  expect(await coreTitles(page, WED)).toEqual(["X", "Y"]);
  expect(await coreTitles(page, TUE)).toEqual(["Today's task"]);

  await page.keyboard.press("Escape");
  await expect(newTasks(page)).toHaveCount(1);
  await bar(page).blur();
  await page.keyboard.press("ArrowLeft");
  await expect(page.getByRole("heading")).toContainText("Dec 1");
  await expectTitles(listRows(page), ["Today's task"]);
});

// AC-5: Enter on the empty line adds nothing and the line stays; Esc closes it. Opened again and
// left empty, a click on a task row closes it.
test("AC-5: blank Enter adds nothing; Esc and an empty blur close the line", async ({ page }) => {
  const adds = requests(page, "AddTask");
  await seedABC(page);
  const seeded = adds();

  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(line(page)).toBeFocused();
  await expect(newTasks(page)).toHaveCount(2);
  await expectTitles(tasks(page), ["A", "B", "C"]);
  expect(adds() - seeded).toBe(0);

  await page.keyboard.press("Escape");
  await expect(newTasks(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveCount(3);

  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  await listRow(page, "A").click({ position: { x: 4, y: 6 } });
  await expect(newTasks(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveCount(3);
  expect(adds() - seeded).toBe(0);
  expect(await coreTitles(page, TUE)).toEqual(["A", "B", "C"]);
});

// AC-6: when the last visible row is subtask S of the last task P, the line opens after S and
// adds a top-level task, not a subtask of P.
test("AC-6: the line opens after a subtask's block and adds a top-level task", async ({ page }) => {
  await seedTask(page, "First", TUE);
  const p = await seedTask(page, "Pack the car", TUE);
  await seedSubtask(page, "Fill the tank", p);
  await open(page);
  await expectTitles(listRows(page), ["First", "Pack the car", "Fill the tank"]);

  await clickBelow(page, listRow(page, "Fill the tank"));
  await expect(line(page)).toBeFocused();
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("N");
  await page.keyboard.press("Enter");
  await done;

  await expectTitles(tasks(page), ["First", "Pack the car", "Fill the tank", "N"]);
  const n = page.getByRole("option", { name: "N", exact: true });
  const parent = page.getByRole("option", { name: "Pack the car", exact: true });
  expect(await checkLeft(n)).toBe(await checkLeft(parent));
  expect((await coreTask(page, "N")).parentId ?? "").toBe("");
  expect(await coreTitles(page, TUE)).toEqual(["First", "Pack the car", "N"]);
});

// AC-7: with completed tasks shown and a completed Z last, the line opens after Z and adds an
// unfinished N after it.
test("AC-7: the line opens after a completed last task", async ({ page }) => {
  await seedTask(page, "A", TUE);
  await seedComplete(page, await seedTask(page, "Z", TUE));
  await open(page);
  await page.keyboard.press("h");
  await expect(page.getByRole("button", { name: "Show completed" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await expectTitles(listRows(page), ["A", "Z"]);

  await clickBelow(page, listRow(page, "Z"));
  await expect(line(page)).toBeFocused();
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("N");
  await page.keyboard.press("Enter");
  await done;

  await expectTitles(tasks(page), ["A", "Z", "N"]);
  await expect(listRow(page, "N").getByRole("checkbox", { name: "Done" })).not.toBeChecked();
  expect((await coreTask(page, "N")).completedAt).toBeUndefined();
  expect(await coreTitles(page, TUE)).toEqual(["A", "Z", "N"]);
});

// AC-7 (edge: a completed task still fading out as the last row): the line opens after it, and
// the task goes after it in the day's order.
test("AC-7: the line opens after a last task that is fading out", async ({ page }) => {
  await seedTask(page, "A", TUE);
  await seedTask(page, "Z", TUE);
  await open(page);
  await selectRow(page, "Z");
  await page.keyboard.press("x"); // completes Z: it fades out over the grace period

  await clickBelow(page, listRow(page, "Z"));
  await expect(line(page)).toBeFocused();
  await expect(listRows(page).last().getByRole("textbox", { name: "New task" })).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("N");
  await page.keyboard.press("Enter");
  await done;

  await expect(tasks(page).last()).toHaveAccessibleName("N");
  expect(await coreTitles(page, TUE)).toEqual(["A", "Z", "N"]);
});

// AC-8: on an empty day, a click on the empty-state message opens the line as the only row,
// focused, and hides the message; Esc without typing closes it and the message comes back. The
// same from a click below the message, on today and on another day.
test("AC-8: a click on an empty day opens the line", async ({ page }) => {
  await open(page);
  const message = page.getByText("Nothing here yet");
  await expect(message).toBeVisible();

  await message.click();
  await expect(line(page)).toBeFocused();
  await expect(listRows(page)).toHaveCount(1);
  await expect(listRows(page).first().getByRole("textbox", { name: "New task" })).toBeFocused();
  await expect(message).toBeHidden();
  await page.keyboard.press("Escape");
  await expect(newTasks(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveCount(0);
  await expect(message).toBeVisible();

  // Below the message.
  await clickBelow(page, message, 120);
  await expect(line(page)).toBeFocused();
  await expect(listRows(page)).toHaveCount(1);
  await expect(message).toBeHidden();
  await page.keyboard.press("Escape");
  await expect(message).toBeVisible();

  // Another empty day: the line adds there.
  await bar(page).blur();
  await page.keyboard.press("ArrowRight");
  const tomorrow = page.getByText("Nothing planned for tomorrow.");
  await expect(tomorrow).toBeVisible();
  await settled(page); // the day slides in: measure where it settles
  await clickBelow(page, tomorrow, 120);
  await expect(line(page)).toBeFocused();
  await expect(listRows(page)).toHaveCount(1);
  await expect(tomorrow).toBeHidden();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("First of the day");
  await page.keyboard.press("Enter");
  await done;
  await expectTitles(tasks(page), ["First of the day"]);
  expect(await coreTitles(page, WED)).toEqual(["First of the day"]);
});

// AC-9: with the `/` filter on, a click below the matching rows, or on "No matches.", opens no
// line and leaves the filter as it was.
test("AC-9: the text filter blocks the click", async ({ page }) => {
  for (const t of ["Buy milk", "Call mum", "Buy bread"]) await seedTask(page, t, TUE);
  await open(page);
  await page.keyboard.press("/");
  await page.keyboard.type("buy");
  await expect(page.getByText("2 matching “buy”")).toBeVisible();
  await expectTitles(listRows(page), ["Buy milk", "Buy bread"]);
  await expect(listArea(page)).toHaveCount(1); // the area is there, but does nothing

  await clickBelow(page, listRow(page, "Buy bread"));
  await expect(newTasks(page)).toHaveCount(1);
  await expect(bar(page)).toHaveValue("buy");
  await expect(page.getByText("2 matching “buy”")).toBeVisible();
  await expectTitles(listRows(page), ["Buy milk", "Buy bread"]);

  const a = await box(listArea(page));
  await page.mouse.click(a.x + a.width / 2, a.y + a.height / 2);
  await expect(newTasks(page)).toHaveCount(1);
  await expect(bar(page)).toHaveValue("buy");

  // No matches.
  await bar(page).fill("zzz");
  const none = page.getByText("No matches.");
  await expect(none).toBeVisible();
  await none.click();
  await expect(newTasks(page)).toHaveCount(1);
  await expect(bar(page)).toHaveValue("zzz");
  await expect(none).toBeVisible();
  await expect(listRows(page)).toHaveCount(0);
});

// AC-10, revised by unified-filters (AC-11 there): with the medium filter on, a click below the
// rows and "N", Enter gives N with no priority, and it stays in the filtered list.
test("AC-10: with the priority filter on, the task stays shown without the level", async ({
  page,
}) => {
  await seedWith(page, "Review the PR", "medium", TUE);
  await seedWith(page, "Pay the rent", "high", TUE);
  await open(page);
  await showFilters(page);
  await page.keyboard.press("2");
  await expect(counterLevel(page, "medium")).toHaveAttribute("aria-pressed", "true");
  await expectTitles(listRows(page), ["Review the PR"]);

  await clickBelow(page, listRow(page, "Review the PR"));
  await expect(line(page)).toBeFocused();
  const done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("N");
  await page.keyboard.press("Enter");
  await done;

  await expectTitles(tasks(page), ["Review the PR", "N"]);
  await expect(
    listRow(page, "N").getByRole("button", { name: /^Priority: / }),
  ).toHaveAccessibleName("Priority: none");
  await expect.poll(async () => (await coreTask(page, "N")).priority).toBeUndefined();
  await page.clock.runFor(2000); // well past any grace period: it stays
  await expectTitles(tasks(page), ["Review the PR", "N"]);
  await expect(counterLevel(page, "medium")).toHaveAttribute("aria-pressed", "true");
});

// AC-11: with the line opened by a click and "dra" typed, another click below the rows keeps one
// line, focused, with "dra".
test("AC-11: a repeated click keeps one line and its draft", async ({ page }) => {
  await seedABC(page);
  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();
  await page.keyboard.type("dra");

  await clickBelow(page, lineRow(page));
  await expect(newTasks(page)).toHaveCount(2);
  await expect(lineRow(page)).toHaveCount(1);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("dra");
  await expectTitles(tasks(page), ["A", "B", "C"]);

  // Far below, too.
  const a = await box(listArea(page));
  await page.mouse.click(a.x + a.width / 2, a.y + a.height - 12);
  await expect(newTasks(page)).toHaveCount(2);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("dra");
});

// AC-12: the bar still adds at the end, `n` still focuses the bar, and Enter on the last row's
// title edit still focuses the bar; none of them opens an in-list line.
test("AC-12: the existing add paths are unchanged", async ({ page }) => {
  await seedABC(page);

  // The bar adds at the end.
  await bar(page).focus();
  let done = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("From the bar");
  await page.keyboard.press("Enter");
  await done;
  await expect(bar(page)).toBeFocused();
  await expect(bar(page)).toHaveValue("");
  await expectTitles(listRows(page), ["A", "B", "C", "From the bar"]);
  await expect(newTasks(page)).toHaveCount(1);
  expect(await coreTitles(page, TUE)).toEqual(["A", "B", "C", "From the bar"]);

  // `n` focuses the bar.
  await bar(page).blur();
  await page.keyboard.press("n");
  await expect(bar(page)).toBeFocused();
  await expect(newTasks(page)).toHaveCount(1);

  // Enter on the last row's title edit commits it and focuses the bar.
  await bar(page).blur();
  await selectRow(page, "From the bar");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  done = page.waitForResponse((r) => r.url().endsWith("/UpdateTask") && r.ok());
  await page.keyboard.press("End");
  await page.keyboard.type(" too");
  await page.keyboard.press("Enter");
  await done;
  await expect(bar(page)).toBeFocused();
  await expect(newTasks(page)).toHaveCount(1);
  await expectTitles(listRows(page), ["A", "B", "C", "From the bar too"]);
});

// AC-13: hovering the empty space below the last task shows the "+ Add a task" hint directly
// below the last row, not focusable nor announced; it goes when the pointer leaves; a click there
// opens the line where the hint was (its plus at the same left edge and top).
test("AC-13: the list shows a hover hint where the line will open", async ({ page }) => {
  await seedABC(page);
  const area = listArea(page);
  const hint = ghost(area);
  await expect(area).toHaveCount(1);
  await expect(hint).toHaveAttribute("aria-hidden", "true");
  await expect(hint).toHaveText(/Add a task/);
  await expect(page.getByRole("listbox", { name: "Tasks" }).locator(".ghost")).toHaveCount(0);
  expect(await drawn(hint)).toBe(false);

  await hoverBelow(page, listRow(page, "C"));
  await expect.poll(() => drawn(hint)).toBe(true);
  const last = await box(listRow(page, "C"));
  const g = await box(hint);
  expect(Math.abs(g.y - (last.y + last.height))).toBeLessThanOrEqual(2);
  expect(await hint.evaluate((e) => (e as HTMLElement).tabIndex)).toBeLessThan(0);

  // The pointer leaves: the hint goes.
  const row = await box(listRow(page, "A"));
  await page.mouse.move(row.x + row.width / 2, row.y + row.height / 2);
  await expect.poll(() => drawn(hint)).toBe(false);

  // Back, then a click on the hint: the line opens in its place.
  await hoverBelow(page, listRow(page, "C"));
  await expect.poll(() => drawn(hint)).toBe(true);
  const plus = await box(hint.locator(".plus"));
  await page.mouse.click(plus.x + plus.width / 2, plus.y + plus.height / 2);
  await expect(line(page)).toBeFocused();
  const opened = await box(linePlus(page.getByRole("listbox", { name: "Tasks" })));
  expect(Math.abs(opened.x - plus.x)).toBeLessThanOrEqual(1);
  expect(Math.abs(opened.y - plus.y)).toBeLessThanOrEqual(1);
});

// AC-13: while the line is open, hovering below it shows no hint.
test("AC-13: no hint while the line is open", async ({ page }) => {
  await seedABC(page);
  const hint = ghost(listArea(page));
  await clickBelow(page, listRow(page, "C"));
  await expect(line(page)).toBeFocused();

  await hoverBelow(page, lineRow(page));
  await expect(listArea(page)).toHaveCount(1);
  expect(await drawn(hint)).toBe(false);
  await page.mouse.move(640, 600);
  expect(await drawn(hint)).toBe(false);
});

// AC-13: while the `/` filter is on, hovering below the rows shows no hint.
test("AC-13: no hint while the text filter is on", async ({ page }) => {
  for (const t of ["Buy milk", "Call mum", "Buy bread"]) await seedTask(page, t, TUE);
  await open(page);
  const hint = ghost(listArea(page));
  // Without the filter, the hint shows.
  await hoverBelow(page, listRow(page, "Buy bread"));
  await expect.poll(() => drawn(hint)).toBe(true);
  await page.mouse.move(0, 0);
  await expect.poll(() => drawn(hint)).toBe(false);

  await page.keyboard.press("/");
  await page.keyboard.type("buy");
  await expectTitles(listRows(page), ["Buy milk", "Buy bread"]);
  await hoverBelow(page, listRow(page, "Buy bread"));
  await expect(listArea(page)).toHaveCount(1);
  expect(await drawn(hint)).toBe(false);
});

// AC-13 (empty day): the hint shows under the empty-state message.
test("AC-13: on an empty day the hint shows under the message", async ({ page }) => {
  await open(page);
  const message = page.getByText("Nothing here yet");
  await expect(message).toBeVisible();
  const hint = ghost(listArea(page));

  await hoverBelow(page, message, 120);
  await expect.poll(() => drawn(hint)).toBe(true);
  const m = await box(message);
  expect((await box(hint)).y).toBeGreaterThanOrEqual(m.y + m.height - 1);
});

// AC-14: in the week view, hovering a column's empty area shows the hint below its last row; a
// click there opens that day's line in the hint's place; while it is open, no hint shows in
// that column.
test("AC-14: week columns show the hover hint", async ({ page }) => {
  await seedTask(page, "Existing", THU);
  await open(page);
  await page.keyboard.press("w");
  await expectTitles(cellRows(page, THU), ["Existing"]);
  // Thursday is the focused (wide) column first: a click on another column focuses its day,
  // which widens it, so its line opens a few pixels aside (settled: accepted week behaviour).
  await cell(page, THU).locator("button.day").click();
  await settled(page);
  const area = cellArea(page, THU);
  const hint = ghost(area);
  await expect(area).toHaveCount(1);
  await expect(hint).toHaveAttribute("aria-hidden", "true");
  expect(await drawn(hint)).toBe(false);

  const a = await box(area);
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await expect.poll(() => drawn(hint)).toBe(true);
  const last = await box(cellRows(page, THU).last());
  expect(Math.abs((await box(hint)).y - (last.y + last.height))).toBeLessThanOrEqual(2);

  await page.mouse.move(0, 0);
  await expect.poll(() => drawn(hint)).toBe(false);

  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await expect.poll(() => drawn(hint)).toBe(true);
  const plus = await box(hint.locator(".plus"));
  await page.mouse.click(plus.x + plus.width / 2, plus.y + plus.height / 2);
  const l = cell(page, THU).getByRole("textbox", { name: "New task" });
  await expect(l).toBeFocused();
  const opened = await box(linePlus(cell(page, THU)));
  expect(Math.abs(opened.x - plus.x)).toBeLessThanOrEqual(1);
  expect(Math.abs(opened.y - plus.y)).toBeLessThanOrEqual(1);

  // The line is open: no hint in Thursday's column.
  const b = await box(area);
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
  expect(await drawn(hint)).toBe(false);
});

// AC-14: in the month view, a card with room shows the hint below its last row and a click opens
// its line there; a card with "+N more" (no room) shows no hint.
test("AC-14: month cards show the hover hint where it fits", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 1000 });
  await seedTask(page, "Existing", THU);
  for (let i = 1; i <= 6; i++) await seedTask(page, `F${i}`, FRI);
  await open(page);
  await page.keyboard.press("m");
  await expectTitles(cellRows(page, THU), ["Existing"]);
  await expect(cell(page, FRI).getByRole("button", { name: "+2 more" })).toBeVisible();

  const area = cellArea(page, THU);
  const hint = ghost(area);
  await expect(area).toHaveCount(1);
  const a = await box(area);
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await expect.poll(() => drawn(hint)).toBe(true);
  const last = await box(cellRows(page, THU).last());
  expect(Math.abs((await box(hint)).y - (last.y + last.height))).toBeLessThanOrEqual(2);

  const plus = await box(hint.locator(".plus"));
  await page.mouse.click(plus.x + plus.width / 2, plus.y + plus.height / 2);
  await expect(cell(page, THU).getByRole("textbox", { name: "New task" })).toBeFocused();
  const opened = await box(linePlus(cell(page, THU)));
  expect(Math.abs(opened.x - plus.x)).toBeLessThanOrEqual(1);
  expect(Math.abs(opened.y - plus.y)).toBeLessThanOrEqual(1);
  const b = await box(area);
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
  expect(await drawn(hint)).toBe(false);
  await page.keyboard.press("Escape");
  await expect(cell(page, THU).getByRole("textbox", { name: "New task" })).toHaveCount(0);

  // Friday's card is full ("+2 more"): no hint.
  const full = cellArea(page, FRI);
  await expect(full).toHaveCount(1);
  const f = await box(full);
  await page.mouse.move(f.x + f.width / 2, f.y + Math.max(1, f.height / 2));
  expect(await drawn(ghost(full))).toBe(false);
});

// AC-14 (edge case): a cell with no "+N more" whose empty area is shorter than the hint shows no
// hint on hover (the fit check), and a click there still opens that day's line.
test("AC-14: a cell too short for the hint shows none, and its click still adds", async ({
  page,
}) => {
  for (let i = 1; i <= 30; i++) await seedTask(page, `T${i}`, THU);
  await open(page);
  await page.keyboard.press("w");
  await expect(cellRows(page, THU)).toHaveCount(30);
  await cell(page, THU).locator("button.day").click();
  await settled(page);

  // The week column scrolls: the area after its 30 rows is at its least height.
  const area = cellArea(page, THU);
  await area.scrollIntoViewIfNeeded();
  await settled(page);
  const a = await box(area);
  // The hint's own height: the line's padding and one line in the cell's font.
  const needed = await area.evaluate((e) => 16 + 1.45 * parseFloat(getComputedStyle(e).fontSize));
  expect(a.height).toBeLessThan(needed);
  expect(a.height).toBeGreaterThan(0);

  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await settled(page);
  expect(await drawn(ghost(area))).toBe(false);

  await page.mouse.click(a.x + a.width / 2, a.y + a.height / 2);
  await expect(cell(page, THU).getByRole("textbox", { name: "New task" })).toBeFocused();
});

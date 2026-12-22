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

// AC-18..AC-24 of recurring-tasks: the repeat popover (`Shift+R`, the row's `↻ label` and its
// repeat glyph button), the cadence label on full and compact rows, the next occurrence after
// completing, and Stop repeating.
//
// Accessible names these specs rely on (design.md → Visual design; the UI slices implement them):
// - the popover is the dialog "Repeat <title>" with a radiogroup of the six kinds, radios named
//   "Daily", "Weekdays", "Weekly on…", "Every N days", "Every N weeks" and "Monthly on day…" (a
//   name may go on with the kind's key), a "Set" button and, on a repeating task, "Stop repeating";
// - on a full row the cadence is the button "Repeat: <label>" ("Repeat: daily", "Repeat: every
//   3d"), which shows the label as text; a non-repeating top-level row has the quiet button
//   "Repeat" (exact name) among its hover/selection controls;
// - on an unselected compact row the cadence is only the ↻ glyph, an image whose name starts with
//   "Repeat" (like the rows' "Blocked" and "Linked" glyph images), not a button.
import type { Locator, Page } from "@playwright/test";
import { cellRow, MON, open, selectedRow, THU, TUE } from "./calendar";
import {
  answers,
  expect,
  requests,
  rpc,
  SEED,
  seedSubtask,
  seedTask,
  setDelay,
  shakes,
  test,
} from "./fixtures";

/** Well under the core's artificial delay: a change seen this soon did not wait for it. */
const AT_ONCE = { timeout: 250 };

/** Adds a task (on `day`, or today) that repeats by `recurrence` (Connect JSON), by the seed client. */
async function seedRepeat(
  page: Page,
  title: string,
  recurrence: object,
  day?: string,
): Promise<string> {
  const id = await seedTask(page, title, day);
  await rpc(page, "SetRecurrence", { clientId: SEED, taskId: id, recurrence });
  return id;
}

/** The rows of the day list. */
function rows(page: Page): Locator {
  return page.getByRole("listbox", { name: "Tasks" }).getByRole("option");
}

/** The row of the task titled `title` in the day list. */
function row(page: Page, title: string): Locator {
  return rows(page).filter({ hasText: title });
}

/** The repeat popover of the task titled `title`. */
function popover(page: Page, title: string): Locator {
  return page.getByRole("dialog", { name: `Repeat ${title}`, exact: true });
}

/** Any repeat popover. */
function anyPopover(page: Page): Locator {
  return page.getByRole("dialog", { name: /^Repeat / });
}

/** The `↻ label` button of a full row showing the cadence `text` ("daily", "every 3d"). */
function label(scope: Locator, text: string): Locator {
  return scope.getByRole("button", { name: `Repeat: ${text}`, exact: true });
}

/** Any `↻ label` button inside `scope`. */
function anyLabel(scope: Locator): Locator {
  return scope.getByRole("button", { name: /^Repeat: / });
}

/** The quiet repeat glyph button of a non-repeating row. */
function glyphButton(scope: Locator): Locator {
  return scope.getByRole("button", { name: "Repeat", exact: true });
}

/** The done checkbox of `r`. */
function check(r: Locator): Locator {
  return r.getByRole("checkbox", { name: "Done" });
}

/** Fails unless `dialog` sits right below or right above `r`, overlapping it horizontally. */
async function expectAnchored(dialog: Locator, r: Locator): Promise<void> {
  const d = await dialog.boundingBox();
  const b = await r.boundingBox();
  expect(d, "the popover has a box").not.toBeNull();
  expect(b, "the row has a box").not.toBeNull();
  if (!d || !b) return;
  const below = d.y + d.height / 2 > b.y + b.height / 2;
  const gap = below ? d.y - (b.y + b.height) : b.y - (d.y + d.height);
  expect(Math.abs(gap), "distance between the popover and its row").toBeLessThan(24);
  expect(d.x < b.x + b.width && d.x + d.width > b.x, "the popover overlaps the row").toBe(true);
}

/** Fails unless the keyboard focus is on `r` or inside it. */
async function expectFocusIn(r: Locator): Promise<void> {
  await expect
    .poll(() => r.evaluate((el) => el.contains(document.activeElement)), {
      message: "focus is on the row",
    })
    .toBe(true);
}

// AC-18: `Shift+R` on a focused top-level task, then `1`, closes the popover and the row shows
// `↻ daily` after the title, without a reload.
test("Shift+R then 1 makes the focused task repeat daily", async ({ page }) => {
  await seedTask(page, "Water plants");
  await open(page);
  await page.keyboard.press("j");
  const plants = row(page, "Water plants");
  await expect(plants).toHaveAttribute("aria-selected", "true");

  await page.keyboard.press("Shift+R");
  const dialog = popover(page, "Water plants");
  await expect(dialog).toBeVisible();
  await page.keyboard.press("1");
  await expect(dialog).toHaveCount(0);
  await expect(label(plants, "daily")).toBeVisible();
  await expect(label(plants, "daily")).toContainText("daily");
  await expect(plants).toContainText(/Water plants[\s\S]*daily/);

  // The core has it too.
  await open(page);
  await expect(label(row(page, "Water plants"), "daily")).toBeVisible();
});

// AC-19: in the popover, `4`, typing 3 and Enter closes it and the row shows `↻ every 3d`.
test("4, a number and Enter set every N days", async ({ page }) => {
  await seedTask(page, "Water plants");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+R");
  const dialog = popover(page, "Water plants");
  await expect(dialog).toBeVisible();

  await page.keyboard.press("4");
  await page.keyboard.type("3");
  await page.keyboard.press("Enter");
  await expect(dialog).toHaveCount(0);
  const plants = row(page, "Water plants");
  await expect(label(plants, "every 3d")).toBeVisible();
  await expect(label(plants, "every 3d")).toContainText("every 3d");

  await open(page);
  await expect(label(row(page, "Water plants"), "every 3d")).toBeVisible();
});

// AC-20: a click on a recurring task's `↻` label, or on the repeat glyph button of a selected or
// hovered non-recurring task, opens the popover anchored to that row (with the recurring task's
// cadence selected); Esc closes it with no change and focus returns to the row.
test("the label and the glyph button open the popover at the row; Esc closes it", async ({
  page,
}) => {
  await seedRepeat(page, "Review budget", { everyNWeeks: { n: 2 } });
  await seedTask(page, "Call mum");
  await seedTask(page, "Book dentist");
  const sets = requests(page, "SetRecurrence");
  const stops = requests(page, "StopRecurrence");
  await open(page);
  const budget = row(page, "Review budget");
  const mum = row(page, "Call mum");
  const dentist = row(page, "Book dentist");
  await expect(label(budget, "every 2w")).toBeVisible();

  // A selected non-recurring task: its glyph button.
  await page.mouse.move(1, 1);
  for (let i = 0; i < 3; i++) await page.keyboard.press("j");
  await expect(dentist).toHaveAttribute("aria-selected", "true");
  await glyphButton(dentist).click();
  const d1 = popover(page, "Book dentist");
  await expect(d1).toBeVisible();
  await expectAnchored(d1, dentist);
  await page.keyboard.press("Escape");
  await expect(d1).toHaveCount(0);
  await expectFocusIn(dentist);
  await expect(anyLabel(dentist)).toHaveCount(0);

  // A hovered non-recurring task: its glyph button.
  await mum.hover();
  await glyphButton(mum).click();
  const d2 = popover(page, "Call mum");
  await expect(d2).toBeVisible();
  await expectAnchored(d2, mum);
  await page.keyboard.press("Escape");
  await expect(d2).toHaveCount(0);
  await expectFocusIn(mum);
  await expect(anyLabel(mum)).toHaveCount(0);

  // A recurring task: its always-visible `↻ label`, with the current cadence selected.
  await page.mouse.move(1, 1);
  await label(budget, "every 2w").click();
  const d3 = popover(page, "Review budget");
  await expect(d3).toBeVisible();
  await expectAnchored(d3, budget);
  await expect(d3.getByRole("radio", { name: /^Every N weeks/ })).toBeChecked();
  await page.keyboard.press("Escape");
  await expect(d3).toHaveCount(0);
  await expectFocusIn(budget);
  await expect(label(budget, "every 2w")).toBeVisible();

  expect(sets()).toBe(0);
  expect(stops()).toBe(0);
});

// AC-21: completing a daily recurring task on today with `x` shows the next occurrence on
// tomorrow's list with its glyph and label; Cmd+Z removes it and reopens the completed one.
test("completing a recurring task shows the next one tomorrow; Cmd+Z takes it back", async ({
  page,
}) => {
  await seedRepeat(page, "Water plants", { daily: {} });
  await open(page);
  await page.keyboard.press("j");
  await expect(row(page, "Water plants")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("x");

  await page.getByRole("button", { name: "Next day" }).click();
  await expect(page.getByRole("heading")).toHaveText("Tomorrow, Dec 2");
  const next = row(page, "Water plants");
  await expect(next).toHaveCount(1);
  await expect(label(next, "daily")).toBeVisible();
  await expect(check(next)).toHaveAttribute("aria-checked", "false");

  await page.keyboard.press("Meta+z");
  await expect(rows(page)).toHaveCount(0);
  await page.keyboard.press("t");
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  const reopened = row(page, "Water plants");
  await expect(reopened).toHaveCount(1);
  await expect(check(reopened)).toHaveAttribute("aria-checked", "false");
  await expect(label(reopened, "daily")).toBeVisible();

  // The core agrees: no occurrence tomorrow, the task open today.
  await open(page);
  await expect(check(row(page, "Water plants"))).toHaveAttribute("aria-checked", "false");
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("heading")).toHaveText("Tomorrow, Dec 2");
  await expect(rows(page)).toHaveCount(0);
});

// AC-22: `s` in the popover of a recurring task removes its glyph and label at once, before the
// core answers.
test("s in the popover stops repeating at once", async ({ page }) => {
  await seedRepeat(page, "Water plants", { daily: {} });
  const stopped = answers(page, "StopRecurrence");
  await open(page);
  const plants = row(page, "Water plants");
  await expect(label(plants, "daily")).toBeVisible();
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+R");
  const dialog = popover(page, "Water plants");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Stop repeating" })).toBeVisible();

  await setDelay(page, 1000);
  await page.keyboard.press("s");
  await expect(anyLabel(plants)).toHaveCount(0, AT_ONCE);
  await expect(plants.getByRole("img", { name: /^Repeat/ })).toHaveCount(0);
  await expect(plants).not.toContainText("daily");

  await expect.poll(stopped, { timeout: 10_000 }).toBe(1);
  await setDelay(page, 0);
  await open(page);
  await expect(anyLabel(row(page, "Water plants"))).toHaveCount(0);
});

// AC-23: `Shift+R` on a focused subtask opens nothing and changes nothing, and subtask rows have
// no repeat glyph button (selected or hovered); the parent, a top-level task, has both.
test("Shift+R on a subtask does nothing, and subtasks have no repeat button", async ({ page }) => {
  const parent = await seedTask(page, "Pack the car");
  await seedSubtask(page, "Check the oil", parent);
  const sets = requests(page, "SetRecurrence");
  await open(page);
  const car = row(page, "Pack the car");
  const oil = row(page, "Check the oil");
  await page.mouse.move(1, 1);
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(oil).toHaveAttribute("aria-selected", "true");
  await expect(glyphButton(oil)).toHaveCount(0);

  // `Shift+R` then `k`: keys are handled in order, so once k has selected the parent, Shift+R was
  // handled too, and with no popover open k reached the list.
  await page.keyboard.press("Shift+R");
  await page.keyboard.press("k");
  await expect(car).toHaveAttribute("aria-selected", "true");
  await expect(anyPopover(page)).toHaveCount(0);
  await expect(anyLabel(oil)).toHaveCount(0);

  await oil.hover();
  await expect(glyphButton(oil)).toHaveCount(0);

  // The parent is a top-level task: it has the button, and `Shift+R` opens its popover.
  await expect(glyphButton(car)).toHaveCount(1);
  await page.keyboard.press("Shift+R");
  await expect(popover(page, "Pack the car")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(popover(page, "Pack the car")).toHaveCount(0);
  expect(sets()).toBe(0);
});

// A repeating task can't become a subtask (the core refuses it): Tab on its row nudges it and
// sends nothing, so no rollback notice shows.
test("Tab on a repeating task nudges it and sends no nest", async ({ page }) => {
  await seedTask(page, "Book the ferry");
  await seedRepeat(page, "Water plants", { daily: {} });
  const nests = requests(page, "NestTask");
  await open(page);
  const plants = row(page, "Water plants");
  await plants.click();
  await expect(plants).toHaveAttribute("aria-selected", "true");

  const shook = await shakes(plants);
  await page.keyboard.press("Tab");
  expect(await shook(), "Tab on the repeating task nudges it").toBe(true);
  await expect(rows(page)).toHaveText([/Book the ferry/, /Water plants/]);
  await expect(label(plants, "daily")).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: /./ })).toHaveCount(0);
  expect(nests()).toBe(0);
});

// AC-24: a recurring task on a day shown as a compact column of the week view shows `↻` without
// the cadence label; selected, its row shows the label.
test("compact week rows show the repeat glyph only, and the label when selected", async ({
  page,
}) => {
  await seedRepeat(page, "Gym", { daily: {} }, THU);
  await open(page);
  await page.keyboard.press("w");
  const gym = cellRow(page, THU, "Gym");
  await expect(gym).toBeVisible();
  await expect(gym.getByRole("img", { name: /^Repeat/ })).toBeVisible();
  await expect(anyLabel(gym)).toHaveCount(0);
  await expect(gym).not.toContainText("daily");

  // Thursday is two days right of today's (Tuesday's) column.
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toContainText("Gym");
  await expect(label(selectedRow(page), "daily")).toBeVisible();
});

// The grid's `Shift+R` (slice 8): in the week and month views it opens the popover at the selected
// row of the focused day, its rendering there for a carried-over task, and Esc gives the focus
// back.
test("Shift+R in the week and month views opens the popover at the selected row", async ({
  page,
}) => {
  await seedTask(page, "Call mum", TUE);
  await seedTask(page, "Book dentist", MON);
  await seedRepeat(page, "Gym", { daily: {} }, THU);
  await open(page);
  await page.keyboard.press("w");

  // Today's column, its first row selected: "Book dentist" is carried over, shown in Monday's
  // column too.
  await expect(selectedRow(page)).toContainText("Book dentist");
  await page.keyboard.press("Shift+R");
  const dentist = popover(page, "Book dentist");
  await expect(dentist).toBeVisible();
  await expectAnchored(dentist, cellRow(page, TUE, "Book dentist"));
  await page.keyboard.press("Escape");
  await expect(anyPopover(page)).toHaveCount(0);
  await expectFocusIn(cellRow(page, TUE, "Book dentist"));

  await page.keyboard.press("j");
  await expect(selectedRow(page)).toContainText("Call mum");
  await page.keyboard.press("Shift+R");
  await expect(popover(page, "Call mum")).toBeVisible();
  await page.keyboard.press("1");
  await expect(anyPopover(page)).toHaveCount(0);
  await expect(label(cellRow(page, TUE, "Call mum"), "daily")).toBeVisible();

  // Month view: a compact card's selected row.
  await page.keyboard.press("m");
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("j");
  const gym = cellRow(page, THU, "Gym");
  await expect(gym).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Shift+R");
  const dialog = popover(page, "Gym");
  await expect(dialog).toBeVisible();
  await expectAnchored(dialog, gym);
  await page.keyboard.press("Escape");
  await expect(anyPopover(page)).toHaveCount(0);
  await expectFocusIn(gym);
});

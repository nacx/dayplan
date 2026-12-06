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

// Filter tasks by priority (priority-filter, list view): the header's per-priority counter is
// the filter. A click on a level, or its digit key (3 high, 2 medium, 1 low, 0 none), shows only
// that level's rows; again clears it. The counts ignore the active level. Week and month, Esc,
// navigation, `/` and the reminder reveal are covered by the later slices' tests.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - the counter is the group "Filter by priority" in the header, one button per level (high,
//   medium, low, none), named "Filter by high priority: 2 open tasks", pressed (`aria-pressed`)
//   while its level is active;
// - the list's empty line reads "No matches." while a level is active and no row matches;
// - a parent shown only for its matching subtasks is greyed, as with `/`.
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  counter,
  counterLevel,
  greyed,
  hints,
  levelName,
  listRow,
  listRows,
  MON,
  open,
  TUE,
  WED,
} from "./calendar";
import {
  expect,
  expectTitles,
  type Level,
  seedComplete,
  seedPriority,
  seedSubtask,
  seedWith,
  selectRow,
  shortSwipe,
  swipeIdle,
  test,
} from "./fixtures";

const LEVELS = ["high", "medium", "low", "none"] as const;

/** Today's mixed list (seeded order), with a low task carried over from Monday. */
const HIGH = ["Ship the release", "Pay the rent"];
const MEDIUM = ["Review the PR", "Write the docs", "Plan the sprint"];
const LOW = ["Water the plants", "Old errand"];
const NONE = ["Read the mail"];

/** Seeds today's mixed list: 2 high, 3 medium, 2 low (one carried over) and 1 without priority. */
async function seedMix(page: Page): Promise<void> {
  for (const t of HIGH) await seedWith(page, t, "high", TUE);
  for (const t of MEDIUM) await seedWith(page, t, "medium", TUE);
  await seedWith(page, LOW[0], "low", TUE);
  await seedWith(page, NONE[0], "none", TUE);
  await seedWith(page, LOW[1], "low", MON); // unfinished on Monday: carried into today
}

/** Every row of the mix, in the list's order (the carried-over task sorts first). */
const ALL = [LOW[1], ...HIGH, ...MEDIUM, LOW[0], ...NONE];

/** The rows of `want`, kept in ALL's order. */
const only = (...want: string[][]) => ALL.filter((t) => want.flat().includes(t));

/** Asserts that `active` is the one pressed level (none pressed for null). */
async function expectPressed(page: Page, active: Level | null): Promise<void> {
  for (const l of LEVELS) {
    await expect(counterLevel(page, l), l).toHaveAttribute("aria-pressed", String(l === active));
  }
}

/** The list's empty line. */
function empty(page: Page): Locator {
  return page.locator('[data-page="live"] p.empty');
}

/** The live list's title text of row `title`. */
function title(page: Page, t: string): Locator {
  return listRow(page, t).getByText(t, { exact: true });
}

// AC-1: a click on the high counter shows only the high rows (the carried-over task filtered like
// any row); the high level is pressed and the others aren't.
test("AC-1: clicking a counter filters the day list", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);

  await counterLevel(page, "high").click();
  await expectTitles(listRows(page), HIGH);
  await expectPressed(page, "high");

  // Another level replaces it.
  await counterLevel(page, "low").click();
  await expectTitles(listRows(page), only(LOW));
  await expectPressed(page, "low");
});

// AC-2: with focus on the rows, 2, 1, 0 and 3 each show only that level's rows and press its
// counter; the key-hint footer lists them.
test("AC-2: digit keys mirror the counters", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await selectRow(page, HIGH[0]); // focus on the rows
  await expect(hints(page)).toContainText("3210 priority");

  const steps: [string, Level, string[]][] = [
    ["2", "medium", MEDIUM],
    ["1", "low", only(LOW)],
    ["0", "none", NONE],
    ["3", "high", HIGH],
  ];
  for (const [key, l, rows] of steps) {
    await page.keyboard.press(key);
    await expectTitles(listRows(page), rows);
    await expectPressed(page, l);
  }
});

// AC-3: the active level clicked again, or its key pressed again, shows every row and presses
// none.
test("AC-3: the active level again clears the filter", async ({ page }) => {
  await seedMix(page);
  await open(page);

  await counterLevel(page, "high").click();
  await expectTitles(listRows(page), HIGH);
  await counterLevel(page, "high").click();
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);

  await page.keyboard.press("3");
  await expectTitles(listRows(page), HIGH);
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);
});

// AC-4: the counter has a fourth "none" level after low, counting the open tasks without a
// priority (a done one doesn't count); activating it shows only those.
test("AC-4: a none level filters the tasks without priority", async ({ page }) => {
  await seedMix(page);
  await seedWith(page, "Call the bank", "none", TUE);
  await seedComplete(page, await seedWith(page, "Done chore", "none", TUE));
  await open(page);

  await expect(counterLevel(page, "none")).toHaveAccessibleName(levelName(2, "none"));
  await expect(counterLevel(page, "none")).toHaveText("2");
  const order = await counter(page)
    .getByRole("button")
    .evaluateAll((bs) => bs.map((b) => b.getAttribute("data-priority")));
  expect(order).toEqual(["high", "medium", "low", "none"]);
  const low = (await counterLevel(page, "low").boundingBox())!;
  const none = (await counterLevel(page, "none").boundingBox())!;
  expect(none.x).toBeGreaterThan(low.x);

  await counterLevel(page, "none").click();
  await expectTitles(listRows(page), [...NONE, "Call the bank"]);
  await expectPressed(page, "none");
});

// AC-8: with 2 high and 3 medium open tasks, the high filter still shows high 2 and medium 3.
test("AC-8: the counts ignore the priority filter", async ({ page }) => {
  await seedMix(page);
  await open(page);
  const counts = { high: 2, medium: 3, low: 2, none: 1 };

  await page.keyboard.press("3");
  await expectTitles(listRows(page), HIGH);
  for (const l of LEVELS) {
    await expect(counterLevel(page, l)).toHaveAccessibleName(levelName(counts[l], l));
    await expect(counterLevel(page, l)).toHaveText(String(counts[l]));
  }
});

// AC-9: completing the only high task with the high filter on leaves the counter shown, high 0
// pressed, and "No matches."; clearing the filter then hides the counter (every count is 0).
test("AC-9: the counter stays while filtering", async ({ page }) => {
  await seedWith(page, "Only high", "high", TUE);
  await open(page);

  await page.keyboard.press("3");
  await selectRow(page, "Only high");
  await page.keyboard.press("x");
  await page.clock.runFor(1000); // well past the grace period
  await expect(listRows(page)).toHaveCount(0);
  await expect(empty(page)).toHaveText("No matches.");
  await expect(counter(page)).toBeVisible();
  await expect(counterLevel(page, "high")).toHaveAccessibleName(levelName(0, "high"));
  await expectPressed(page, "high");

  await counterLevel(page, "high").click();
  await expect(counter(page)).toHaveCount(0);
  await expect(empty(page)).not.toHaveText("No matches.");
});

// AC-10: with show completed on, the high filter shows the done high task (dimmed) and the open
// one; with it off, only the open one.
test("AC-10: done tasks follow show completed", async ({ page }) => {
  await seedComplete(page, await seedWith(page, "Done high", "high", TUE));
  await seedWith(page, "Open high", "high", TUE);
  await seedWith(page, "Open low", "low", TUE);
  await open(page);

  await page.keyboard.press("h");
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["Done high", "Open high"]);
  expect(await greyed(title(page, "Done high"))).toBe(true);
  expect(await greyed(title(page, "Open high"))).toBe(false);

  await page.keyboard.press("h");
  await expectTitles(listRows(page), ["Open high"]);
});

// AC-14: a digit typed in the new-task bar, the `/` filter or a title edit is text: the priority
// filter doesn't change, with a level active or none.
test("AC-14: digits don't fire while typing", async ({ page }) => {
  await seedMix(page);
  await open(page);

  // No level: "3" and "0" in the new-task bar.
  await page.keyboard.press("n");
  await expect(bar(page)).toBeFocused();
  await page.keyboard.type("3 apples 0");
  await expect(bar(page)).toHaveValue("3 apples 0");
  await expectPressed(page, null);
  await page.keyboard.press("Escape");
  await bar(page).blur();

  // High active: "30" in the `/` filter.
  await page.keyboard.press("3");
  await expectPressed(page, "high");
  await page.keyboard.press("/");
  await expect(bar(page)).toBeFocused();
  await page.keyboard.type("30");
  await expect(bar(page)).toHaveValue("30");
  await expectPressed(page, "high");
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await bar(page).blur();

  // High active: "0" and "3" in a title edit.
  await selectRow(page, HIGH[0]);
  await page.keyboard.press("Enter");
  const edit = page.getByRole("textbox", { name: "Title" });
  await expect(edit).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" 03");
  await expect(edit).toHaveValue(`${HIGH[0]} 03`);
  await expectPressed(page, "high");
  await page.keyboard.press("Escape");
  await expectTitles(listRows(page), HIGH);
});

// AC-15: Tab reaches each level; Space and Enter toggle it like a click; each level is a button
// with aria-pressed and a name like "Filter by high priority: 2 open tasks".
test("AC-15: the levels are accessible buttons", async ({ page }) => {
  await seedMix(page);
  await open(page);

  const names = { high: 2, medium: 3, low: 2, none: 1 };
  for (const l of LEVELS) {
    const b = counter(page).getByRole("button", { name: levelName(names[l], l), exact: true });
    await expect(b).toHaveCount(1);
    await expect(b).toHaveAttribute("aria-pressed", "false");
  }

  // From the header's day navigation, Tab goes to the high level. WebKit's Tab visits only text
  // fields unless macOS keyboard navigation is on; Option+Tab visits every control, as in Safari.
  const high = counterLevel(page, "high");
  await page.getByRole("button", { name: "Next day" }).focus();
  await page.keyboard.press("Alt+Tab");
  await expect(high).toBeFocused();

  await page.keyboard.press("Space");
  await expectTitles(listRows(page), HIGH);
  await expectPressed(page, "high");
  await page.keyboard.press("Enter");
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);

  // The next Tab is the medium level.
  await page.keyboard.press("Alt+Tab");
  await expect(counterLevel(page, "medium")).toBeFocused();
  await page.keyboard.press("Enter");
  await expectTitles(listRows(page), MEDIUM);
  await expectPressed(page, "medium");
});

// AC-17: subtasks follow the `/` rule: with high active, the low parent "Release" is a greyed
// context row with only its high subtask "Tag build"; the high parent "Budget" shows with its low
// subtask; the high counter counts "Budget" only (top level).
test("AC-17: subtasks follow the / rule", async ({ page }) => {
  const release = await seedWith(page, "Release", "low", TUE);
  await seedPriority(page, await seedSubtask(page, "Tag build", release), "high");
  await seedPriority(page, await seedSubtask(page, "Notes", release), "low");
  const budget = await seedWith(page, "Budget", "high", TUE);
  await seedPriority(page, await seedSubtask(page, "Receipts", budget), "low");
  await open(page);
  await expectTitles(listRows(page), ["Release", "Tag build", "Notes", "Budget", "Receipts"]);

  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["Release", "Tag build", "Budget", "Receipts"]);
  await expect.poll(() => greyed(title(page, "Release"))).toBe(true);
  expect(await greyed(title(page, "Budget"))).toBe(false);
  await expect(counterLevel(page, "high")).toHaveAccessibleName(levelName(1, "high"));
  await expect(counterLevel(page, "low")).toHaveAccessibleName(levelName(1, "low"));
});

// The swipe preview of the next day shows the same filtered rows as the live page.
test("the swipe preview shows the filtered rows", async ({ page }) => {
  await seedMix(page);
  await seedWith(page, "Wed high", "high", WED);
  await seedWith(page, "Wed low", "low", WED);
  await open(page);
  const peek = page.locator('[data-page="peek"]');

  await page.keyboard.press("3");
  await expectTitles(listRows(page), HIGH);
  await shortSwipe(page, 1);
  await expect(peek).toContainText("Wed high");
  await expect(peek).not.toContainText("Wed low");
  await swipeIdle(page);

  // A neighbour with nothing at the level shows "No matches.", as it will once it settles.
  await counterLevel(page, "medium").click();
  await shortSwipe(page, 1);
  await expect(peek).toHaveText("No matches.");
  await swipeIdle(page);
  await expect(peek).toHaveCount(0);
});

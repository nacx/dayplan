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

// Filter tasks by priority (priority-filter): the header's per-priority counter is the filter. A
// click on a level, or its digit key (3 high, 2 medium, 1 low, 0 none), shows only that level's
// rows, in the list, week and month views; again clears it. The counts ignore the active level. A
// row re-prioritised out of the level stays for the grace period; a task added gets the level.
// The filter survives navigation, combines with `/`, and Esc on the rows with no selection clears
// both; a reminder that opens a task the filter hides clears it.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - the counter is the group "Filter by priority" in the header, one button per level (high,
//   medium, low, none), named "Filter by high priority: 2 open tasks", pressed (`aria-pressed`)
//   while its level is active;
// - the list's empty line reads "No matches." while a level is active and no row matches;
// - a parent shown only for its matching subtasks is greyed, as with `/`;
// - a month cell past its cap ends with "+N more" (its `aria-expanded` button).
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  cell,
  cellRow,
  cellRows,
  counter,
  counterLevel,
  FRI,
  greyed,
  shortcuts,
  levelName,
  listRow,
  listRows,
  MON,
  open,
  selectedRow,
  tab,
  THU,
  TUE,
  WED,
  showFilters,
} from "./calendar";
import {
  expect,
  expectTitles,
  type Level,
  pauseClock,
  pbDate,
  rpc,
  seedComplete,
  seedPriority,
  seedSubtask,
  seedWith,
  selectRow,
  shellEvent,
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

/**
 * Asserts that exactly the `active` levels are pressed (none for null). The filter is
 * multi-select (unified-filters), so several can be.
 */
async function expectPressed(page: Page, active: Level | Level[] | null): Promise<void> {
  const on = active === null ? [] : Array.isArray(active) ? active : [active];
  for (const l of LEVELS) {
    await expect(counterLevel(page, l), l).toHaveAttribute("aria-pressed", String(on.includes(l)));
  }
}

/** The list's empty line. */
function empty(page: Page): Locator {
  return page.locator('[data-page="live"] p.empty');
}

/** The priority dot of the live list's row `title`. */
function dot(page: Page, t: string): Locator {
  return listRow(page, t).getByRole("button", { name: /^Priority: / });
}

/** Task `t`'s priority on `day` as the core has it ("PRIORITY_HIGH"; absent for none). */
async function corePriority(page: Page, t: string, day = TUE): Promise<string | undefined> {
  const res = await rpc<{ tasks?: { title: string; priority?: string }[] }>(page, "GetSnapshot", {
    from: pbDate(day),
    to: pbDate(day),
  });
  const task = res.tasks?.find((x) => x.title === t);
  if (!task) throw new Error(`no task "${t}" on ${day}`);
  return task.priority;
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
  await showFilters(page);
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);

  await counterLevel(page, "high").click();
  await expectTitles(listRows(page), HIGH);
  await expectPressed(page, "high");

  // Another level adds to it (multi-select, unified-filters).
  await counterLevel(page, "low").click();
  await expectTitles(listRows(page), only(HIGH, LOW));
  await expectPressed(page, ["high", "low"]);
});

// AC-2: with focus on the rows, 2, 1, 0 and 3 each add their level (multi-select since
// unified-filters): the rows of every pressed level show and their counters are pressed; the
// shortcuts panel lists them.
test("AC-2: digit keys mirror the counters", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);
  await selectRow(page, HIGH[0]); // focus on the rows
  expect(await shortcuts(page)).toContain("3210 filter priority");

  const steps: [string, Level[], string[]][] = [
    ["2", ["medium"], MEDIUM],
    ["1", ["medium", "low"], only(MEDIUM, LOW)],
    ["0", ["medium", "low", "none"], only(MEDIUM, LOW, NONE)],
    ["3", ["high", "medium", "low", "none"], ALL],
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
  await showFilters(page);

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
  await showFilters(page);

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
  await showFilters(page);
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
  await showFilters(page);

  await page.keyboard.press("3");
  await selectRow(page, "Only high");
  await page.keyboard.press("x");
  await page.clock.runFor(1000); // well past the grace period
  await expect(listRows(page)).toHaveCount(0);
  await expect(empty(page)).toHaveText("No matches.");
  await expect(counter(page)).toBeVisible();
  await expect(counterLevel(page, "high")).toHaveAccessibleName(levelName(0, "high"));
  await expectPressed(page, "high");

  // Off, the counter stays in the filter strip (always shown since unified-filters).
  await counterLevel(page, "high").click();
  await expectPressed(page, null);
  await expect(empty(page)).not.toHaveText("No matches.");
});

// AC-10: with show completed on, the high filter shows the done high task (dimmed) and the open
// one; with it off, only the open one.
test("AC-10: done tasks follow show completed", async ({ page }) => {
  await seedComplete(page, await seedWith(page, "Done high", "high", TUE));
  await seedWith(page, "Open high", "high", TUE);
  await seedWith(page, "Open low", "low", TUE);
  await open(page);
  await showFilters(page);

  await page.keyboard.press("h");
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["Done high", "Open high"]);
  expect(await greyed(title(page, "Done high"))).toBe(true);
  expect(await greyed(title(page, "Open high"))).toBe(false);

  await page.keyboard.press("h");
  await expectTitles(listRows(page), ["Open high"]);
});

// AC-11: with high active, `p` on a high row makes it none: it stays, with its new dot, for the
// grace period, then hides; `p` again within the grace keeps it; Cmd+Z after it hid brings it
// back as high. The selection moves off the row as it hides. The presses in a row are one undo
// step. No reload between the steps.
test("AC-11: a re-prioritised row stays for the grace period", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);
  const t = HIGH[0];

  await page.keyboard.press("3");
  await expectTitles(listRows(page), HIGH);
  await selectRow(page, t);
  await pauseClock(page); // the grace counts runFor's time only

  await page.keyboard.press("p"); // high → none
  await expect(dot(page, t)).toHaveAccessibleName("Priority: none");
  await expectTitles(listRows(page), HIGH);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), HIGH);

  await page.keyboard.press("p"); // none → low: the grace starts again
  await expect(dot(page, t)).toHaveAccessibleName("Priority: low");
  await page.clock.runFor(400); // 800 ms since the first press, 400 since this one
  await expectTitles(listRows(page), HIGH);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), [HIGH[1]]);
  await expect(selectedRow(page)).toHaveAccessibleName(HIGH[1]); // the selection moved off it
  await expectPressed(page, "high");

  await page.keyboard.press("Meta+z");
  await expectTitles(listRows(page), HIGH);
  await expect(dot(page, t)).toHaveAccessibleName("Priority: high");
  await expect.poll(() => corePriority(page, t)).toBe("PRIORITY_HIGH");
});

// AC-11 (with AC-17): `p` on a context parent (its priority never matched) changes its dot only:
// it doesn't become a match, so its non-matching subtasks never show.
test("AC-11: p on a context parent shows no other subtasks", async ({ page }) => {
  const release = await seedWith(page, "Release", "low", TUE);
  await seedPriority(page, await seedSubtask(page, "Tag build", release), "high");
  await seedPriority(page, await seedSubtask(page, "Notes", release), "low");
  await open(page);
  await showFilters(page);

  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["Release", "Tag build"]);
  await selectRow(page, "Release");
  await page.keyboard.press("p"); // low → medium
  await expect(dot(page, "Release")).toHaveAccessibleName("Priority: medium");
  await expectTitles(listRows(page), ["Release", "Tag build"]);
  await page.clock.runFor(1000); // well past the grace period
  await expectTitles(listRows(page), ["Release", "Tag build"]);
});

// AC-12, revised by unified-filters (AC-11 there): with medium active, a task added with `n`
// gets no priority and stays shown, past any grace period, until the filter changes. One Cmd+Z
// removes it.
test("AC-12: a task added while filtered stays shown without the level", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);

  await page.keyboard.press("2");
  await page.keyboard.press("n");
  await expect(bar(page)).toBeFocused();
  const saved = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type("Book the venue");
  await page.keyboard.press("Enter");
  await saved;
  // The bar is empty: Esc there would clear the level too (AC-13), so it just loses focus.
  await bar(page).blur();
  await expectTitles(listRows(page), [...MEDIUM, "Book the venue"]);
  await expect(dot(page, "Book the venue")).toHaveAccessibleName("Priority: none");
  expect(await corePriority(page, "Book the venue")).toBeUndefined();
  await page.clock.runFor(2000); // well past any grace period: it stays
  await expectTitles(listRows(page), [...MEDIUM, "Book the venue"]);

  // A filter change forgets it: with medium again, it is hidden (it has no priority).
  await page.keyboard.press("2");
  await page.keyboard.press("2");
  await expectTitles(listRows(page), MEDIUM);

  // One undo step removes the task.
  await page.keyboard.press("0");
  await expect(listRow(page, "Book the venue")).toHaveCount(1);
  await page.keyboard.press("Meta+z");
  await expect(listRow(page, "Book the venue")).toHaveCount(0);
});

// AC-14: a digit typed in the new-task bar, the `/` filter or a title edit is text: the priority
// filter doesn't change, with a level active or none.
test("AC-14: digits don't fire while typing", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);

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
  await page.keyboard.press("Escape"); // clears the `/` filter, and the level with it (AC-13)
  await expect(bar(page)).toHaveValue("");
  await expectPressed(page, null);
  await bar(page).blur();
  await page.keyboard.press("3");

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
  await showFilters(page);

  const names = { high: 2, medium: 3, low: 2, none: 1 };
  for (const l of LEVELS) {
    const b = counter(page).getByRole("button", { name: levelName(names[l], l), exact: true });
    await expect(b).toHaveCount(1);
    await expect(b).toHaveAttribute("aria-pressed", "false");
  }

  // From the header's last view tab, Tab goes to the high level, first in the filter strip under
  // the header (unified-filters). WebKit's Tab visits only text fields unless macOS keyboard
  // navigation is on; Option+Tab visits every control, as in Safari.
  const high = counterLevel(page, "high");
  await page.getByRole("tab", { name: "Month view" }).focus();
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
  await showFilters(page);
  await expectTitles(listRows(page), ["Release", "Tag build", "Notes", "Budget", "Receipts"]);

  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["Release", "Tag build", "Budget", "Receipts"]);
  await expect.poll(() => greyed(title(page, "Release"))).toBe(true);
  expect(await greyed(title(page, "Budget"))).toBe(false);
  await expect(counterLevel(page, "high")).toHaveAccessibleName(levelName(1, "high"));
  await expect(counterLevel(page, "low")).toHaveAccessibleName(levelName(1, "low"));
});

// spec: Swipe previews
// The swipe preview of the next day shows the same filtered rows as the live page.
test("the swipe preview shows the filtered rows", async ({ page }) => {
  await seedMix(page);
  await seedWith(page, "Wed high", "high", WED);
  await seedWith(page, "Wed low", "low", WED);
  await open(page);
  await showFilters(page);
  const peek = page.locator('[data-page="peek"]');

  await page.keyboard.press("3");
  await expectTitles(listRows(page), HIGH);
  await shortSwipe(page, 1);
  // One assertion while the peek is shown: two in a row can outlive a short slide on a slow runner.
  await expect(peek).toHaveText(/^(?![\s\S]*Wed low)[\s\S]*Wed high/);
  await swipeIdle(page);

  // A neighbour with nothing at the level shows "No matches.", as it will once it settles.
  await page.keyboard.press("3"); // off: the filter is multi-select
  await counterLevel(page, "medium").click();
  await shortSwipe(page, 1);
  await expect(peek).toHaveText("No matches.");
  await swipeIdle(page);
  await expect(peek).toHaveCount(0);
});

// AC-5: in the week view the medium filter leaves only medium rows in every cell; switched to the
// month, it is still active, Thursday's card shows its first medium rows and "+N more" counts only
// the medium ones behind it. The counts ignore the level, as in the list.
test("AC-5: the filter applies to the week and month views", async ({ page }) => {
  await seedWith(page, "Wed medium", "medium", WED);
  await seedWith(page, "Wed high", "high", WED);
  await seedWith(page, "Fri low", "low", FRI);
  const thu: [string, Level][] = [
    ["Thu medium 1", "medium"],
    ["Thu high 1", "high"],
    ["Thu medium 2", "medium"],
    ["Thu medium 3", "medium"],
    ["Thu high 2", "high"],
    ["Thu medium 4", "medium"],
    ["Thu medium 5", "medium"],
    ["Thu medium 6", "medium"],
  ];
  for (const [t, l] of thu) await seedWith(page, t, l, THU);
  const thuMedium = thu.filter(([, l]) => l === "medium").map(([t]) => t);
  await open(page);
  await showFilters(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect(cellRows(page, THU)).toHaveCount(8);

  await page.keyboard.press("2");
  await expectPressed(page, "medium");
  await expectTitles(cellRows(page, WED), ["Wed medium"]);
  await expect(cellRows(page, FRI)).toHaveCount(0);
  await expectTitles(cellRows(page, THU), thuMedium);
  await expect(counterLevel(page, "high")).toHaveAccessibleName(levelName(3, "high"));
  await expect(counterLevel(page, "medium")).toHaveAccessibleName(levelName(7, "medium"));
  expect(await shortcuts(page)).toContain("3210 filter priority");

  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectPressed(page, "medium");
  await expectTitles(cellRows(page, WED), ["Wed medium"]);
  await expect(cellRows(page, FRI)).toHaveCount(0);
  await expectTitles(cellRows(page, THU), thuMedium.slice(0, 4));
  const more = cell(page, THU).locator("button[aria-expanded]");
  await expect(more).toHaveText("+2 more");
  await more.click();
  await expectTitles(cellRows(page, THU), thuMedium);

  // Off, the card holds every row again.
  await counterLevel(page, "medium").click();
  await page.keyboard.press("Escape"); // collapses the week
  await expect(cellRows(page, THU)).toHaveCount(4);
  await expect(more).toHaveText("+4 more");
});

// AC-6: the low filter stays on across → and ←, and each day shows only its low rows.
test("AC-6: the filter persists across navigation", async ({ page }) => {
  await seedMix(page);
  await seedWith(page, "Wed low", "low", WED);
  await seedWith(page, "Wed high", "high", WED);
  await open(page);
  await showFilters(page);
  const heading = page.getByRole("heading", { level: 1 });

  await page.keyboard.press("1");
  await expectTitles(listRows(page), only(LOW));
  await page.keyboard.press("ArrowRight");
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expectTitles(listRows(page), ["Wed low"]);
  await expectPressed(page, "low");
  await page.keyboard.press("ArrowLeft");
  await expect(heading).toHaveText("Tue, Dec 1");
  await expectTitles(listRows(page), only(LOW));
  await expectPressed(page, "low");
});

// AC-7: `/deploy` and the high filter combine (a row must match both), set in either order, and
// either one clears without touching the other.
test("AC-7: the filter combines with /", async ({ page }) => {
  await seedWith(page, "deploy api", "high", TUE);
  await seedWith(page, "lunch", "high", TUE);
  await seedWith(page, "deploy ui", "medium", TUE);
  await open(page);
  await showFilters(page);

  /** Starts a `/` filter for `q` from the rows, then leaves the bar with the filter on. */
  const find = async (q: string) => {
    await page.keyboard.press("/");
    await expect(bar(page)).toBeFocused();
    await page.keyboard.type(q);
    await bar(page).blur();
  };

  // `/` first, then the level.
  await find("deploy");
  await expectTitles(listRows(page), ["deploy api", "deploy ui"]);
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["deploy api"]);
  await page.keyboard.press("3"); // the level off: `/` stays
  await expectTitles(listRows(page), ["deploy api", "deploy ui"]);
  await expect(bar(page)).toHaveValue("deploy");
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["deploy api"]);
  // The `/` text off with Backspace (Esc in the bar would clear the level too, AC-13).
  await bar(page).focus();
  await page.keyboard.press("ControlOrMeta+a"); // select all: Meta on macOS, Control on Linux CI
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Backspace"); // on the empty filter: it ends
  await expect(bar(page)).toHaveValue("");
  await bar(page).blur();
  await expectTitles(listRows(page), ["deploy api", "lunch"]);
  await expectPressed(page, "high");

  // The level first, then `/`.
  await page.keyboard.press("3");
  await expectTitles(listRows(page), ["deploy api", "lunch", "deploy ui"]);
  await page.keyboard.press("3");
  await find("deploy");
  await expectTitles(listRows(page), ["deploy api"]);
  await expectPressed(page, "high");
});

// AC-13: with the low filter and a `/` filter on and no row selected, Esc on the rows clears both,
// in the list and in the week. With a row selected, the first Esc only leaves the row.
test("AC-13: Esc on the rows clears both filters", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);

  // The list: a selected row first.
  await page.keyboard.press("1");
  await page.keyboard.press("/");
  await page.keyboard.type("errand");
  await bar(page).blur();
  await expectTitles(listRows(page), [LOW[1]]);
  await selectRow(page, LOW[1]);
  await page.keyboard.press("Escape"); // leaves the row for the bar
  await expect(bar(page)).toBeFocused();
  await expect(bar(page)).toHaveValue("errand");
  await expectPressed(page, "low");
  await bar(page).blur();
  await expect(selectedRow(page)).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectTitles(listRows(page), ALL);
  await expectPressed(page, null);
  await bar(page).blur();

  // The week.
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("1");
  await page.keyboard.press("/");
  await page.keyboard.type("plants");
  await bar(page).blur();
  await expectTitles(cellRows(page, TUE), [LOW[0]]);
  await expect(selectedRow(page)).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectTitles(cellRows(page, TUE), ALL);
  await expectPressed(page, null);
});

// AC-18: a reminder that opens a task the high filter hides clears the filter and selects the
// task; one the filter shows (a high task, or a low subtask under a high parent) keeps it.
test("AC-18: a reminder reveal clears a hiding priority filter", async ({ page }) => {
  const low = await seedWith(page, "Low errand", "low", WED);
  const high = await seedWith(page, "High errand", "high", WED);
  const budget = await seedWith(page, "Budget", "high", WED);
  const receipts = await seedSubtask(page, "Receipts", budget);
  await seedPriority(page, receipts, "low");
  await open(page);
  await showFilters(page);
  const heading = page.getByRole("heading", { level: 1 });
  const reveal = (id: string) => shellEvent(page, "reveal", { id, day: WED });

  // A matching task: the filter stays.
  await page.keyboard.press("3");
  await reveal(high);
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("High errand");
  await expectPressed(page, "high");
  await expectTitles(listRows(page), ["High errand", "Budget", "Receipts"]);

  // A low subtask shown under its high parent: the filter stays.
  await reveal(receipts);
  await expect(selectedRow(page)).toHaveAccessibleName("Receipts");
  await expectPressed(page, "high");
  await expectTitles(listRows(page), ["High errand", "Budget", "Receipts"]);

  // A task the filter hides: it clears, from another day too.
  await page.keyboard.press("ArrowLeft");
  await expect(heading).toHaveText("Tue, Dec 1");
  await reveal(low);
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Low errand");
  await expect(selectedRow(page)).toBeFocused();
  await expectPressed(page, null);
  await expectTitles(listRows(page), ["Low errand", "High errand", "Budget", "Receipts"]);
});

// AC-11 in the week view: with high active, `p` on a high row of the focused cell keeps it for
// the grace period with its new dot, then hides it and moves the selection; Cmd+Z brings it back.
test("AC-11: a re-prioritised cell row stays for the grace period", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  const t = HIGH[0];
  const cellDot = () => cellRow(page, TUE, t).getByRole("button", { name: /^Priority: / });

  await page.keyboard.press("3");
  await expectTitles(cellRows(page, TUE), HIGH);
  await expect(cellRows(page, MON)).toHaveCount(0); // the carried-over low task, in both cells
  await selectRow(page, t);
  await pauseClock(page); // the grace counts runFor's time only

  await page.keyboard.press("p"); // high → none
  await expect(cellDot()).toHaveAccessibleName("Priority: none");
  await page.clock.runFor(400);
  await expectTitles(cellRows(page, TUE), HIGH);
  await page.clock.runFor(400);
  await expectTitles(cellRows(page, TUE), [HIGH[1]]);
  await expect(selectedRow(page)).toHaveAccessibleName(HIGH[1]);

  await page.keyboard.press("Meta+z");
  await expectTitles(cellRows(page, TUE), HIGH);
  await expect(cellDot()).toHaveAccessibleName("Priority: high");
});

// spec: Swipe previews
// The swipe preview of the next week shows the same filtered cells as its live page.
test("the week's swipe preview shows the filtered rows", async ({ page }) => {
  await seedMix(page);
  await seedWith(page, "Next high", "high", "2026-12-09");
  await seedWith(page, "Next low", "low", "2026-12-09");
  await open(page);
  await showFilters(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  const peek = page.locator('[data-page="peek"]');

  await page.keyboard.press("3");
  await expectTitles(cellRows(page, TUE), HIGH);
  await shortSwipe(page, 1);
  await expect(peek).toHaveText(/^(?![\s\S]*Next low)[\s\S]*Next high/);
  await swipeIdle(page);
  await expect(peek).toHaveCount(0);
});

// AC-13 from the bar: with the high filter and `/deploy` on and a row selected, Esc leaves the
// row for the bar, and Esc there clears both filters. Esc on a new task's text only clears it.
test("AC-13: Esc in the bar clears both filters", async ({ page }) => {
  await seedWith(page, "deploy api", "high", TUE);
  await seedWith(page, "lunch", "high", TUE);
  await seedWith(page, "deploy ui", "medium", TUE);
  await open(page);
  await showFilters(page);

  await page.keyboard.press("3");
  await page.keyboard.press("/");
  await page.keyboard.type("deploy");
  await bar(page).blur();
  await expectTitles(listRows(page), ["deploy api"]);
  await selectRow(page, "deploy api");
  await page.keyboard.press("Escape"); // leaves the row
  await expect(bar(page)).toBeFocused();
  await expectPressed(page, "high");
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectPressed(page, null);
  await expectTitles(listRows(page), ["deploy api", "lunch", "deploy ui"]);

  // A new task's text: Esc clears the text, the level stays.
  await bar(page).blur();
  await page.keyboard.press("3");
  await bar(page).focus();
  await page.keyboard.type("Draft");
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectPressed(page, "high");
});

// AC-12 in the week, revised by unified-filters (AC-11 there): with medium active, a task added
// from the bar, with `n` on the focused day's line, or by a click on another cell's empty area gets
// no priority and stays in its filtered cell.
test("AC-12: a task added in the week stays shown without the level", async ({ page }) => {
  await seedWith(page, "Review the PR", "medium", TUE);
  await seedWith(page, "Pay the rent", "high", TUE);
  await seedWith(page, "Wed medium", "medium", WED);
  await open(page);
  await showFilters(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  const saved = () => page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  const cellDot = (day: string, t: string) =>
    cellRow(page, day, t).getByRole("button", { name: /^Priority: / });

  await page.keyboard.press("2");
  await expectTitles(cellRows(page, TUE), ["Review the PR"]);

  // The command bar.
  await bar(page).focus();
  let done = saved();
  await page.keyboard.type("From the bar");
  await page.keyboard.press("Enter");
  await done;
  await bar(page).blur();
  await expectTitles(cellRows(page, TUE), ["Review the PR", "From the bar"]);
  await expect(cellDot(TUE, "From the bar")).toHaveAccessibleName("Priority: none");
  expect(await corePriority(page, "From the bar")).toBeUndefined();

  // `n`: the focused day's new-task line.
  await page.keyboard.press("n");
  const line = cell(page, TUE).getByRole("textbox", { name: "New task" });
  await expect(line).toBeFocused();
  done = saved();
  await page.keyboard.type("With n");
  await page.keyboard.press("Enter");
  await done;
  await page.keyboard.press("Escape"); // closes the line
  await expect(line).toHaveCount(0);
  await expectTitles(cellRows(page, TUE), ["Review the PR", "From the bar", "With n"]);
  await expect(cellDot(TUE, "With n")).toHaveAccessibleName("Priority: none");
  expect(await corePriority(page, "With n")).toBeUndefined();

  // A click on Wednesday's empty area.
  const box = (await cell(page, WED).boundingBox())!;
  await page.mouse.click(box.x + box.width / 2, box.y + box.height - 12);
  const wedLine = cell(page, WED).getByRole("textbox", { name: "New task" });
  await expect(wedLine).toBeFocused();
  done = saved();
  await page.keyboard.type("From a click");
  await page.keyboard.press("Enter");
  await done;
  await page.keyboard.press("Escape");
  await expect(wedLine).toHaveCount(0);
  await expectTitles(cellRows(page, WED), ["Wed medium", "From a click"]);
  await expect(cellDot(WED, "From a click")).toHaveAccessibleName("Priority: none");
  expect(await corePriority(page, "From a click", WED)).toBeUndefined();
  await expectPressed(page, "medium");
  // They stay past any grace period, while the period and the filter stay.
  await page.clock.runFor(2000);
  await expectTitles(cellRows(page, TUE), ["Review the PR", "From the bar", "With n"]);
  await expectTitles(cellRows(page, WED), ["Wed medium", "From a click"]);
});

// AC-13 from the bar in the week: with the low filter and `/plants` on and a cell row selected,
// Esc leaves the row for the bar, and Esc there clears both filters; Esc on a new task's text
// keeps the level.
test("AC-13: Esc in the week's bar clears both filters", async ({ page }) => {
  await seedMix(page);
  await open(page);
  await showFilters(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");

  await page.keyboard.press("1");
  await page.keyboard.press("/");
  await page.keyboard.type("plants");
  await bar(page).blur();
  await expectTitles(cellRows(page, TUE), [LOW[0]]);
  await selectRow(page, LOW[0]);
  await page.keyboard.press("Escape"); // leaves the row
  await expect(bar(page)).toBeFocused();
  await expect(bar(page)).toHaveValue("plants");
  await expectPressed(page, "low");
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectPressed(page, null);
  await expectTitles(cellRows(page, TUE), ALL);

  // A new task's text: Esc clears the text, the level stays.
  await bar(page).blur();
  await page.keyboard.press("1");
  await bar(page).focus();
  await page.keyboard.type("Draft");
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectPressed(page, "low");
  await expectTitles(cellRows(page, TUE), only(LOW));
});

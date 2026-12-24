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

// Unified task filters on mac (spec unified-filters): a filter strip under the header holds the
// priority counter and a status counter (To do … Blocked, Done), each value one click away and
// multi-select (OR within a dimension, AND across, and with `/`). The counts ignore their own
// dimension. A status filter without Done hides done rows; Done shows them whatever show
// completed is. A row that stops matching stays for the 600 ms grace; a task added while filtered
// is To do with no priority and stays until the day or period changes. Esc on the rows clears
// every filter; a reminder that opens a hidden task clears them.
//
// What these specs rely on in the UI, besides calendar.ts's contract (design.md → Interfaces):
// - the priority group is the group "Filter by priority", one button per level named
//   "Filter by high priority: 2 open tasks" (as priority-filter), `aria-pressed` while selected;
// - the status group is the group "Filter by status", seven buttons in picker order (To do,
//   In progress, Waiting for feedback, Waiting for review, Needs follow-up, Blocked, Done), each
//   named "Filter by Needs follow-up: 2 tasks", `aria-pressed` while selected;
// - both groups are always shown, with 0 counts, outside any menu or popover;
// - the list's empty line reads "No matches." while a filter is on and no row matches;
// - done rows and context parents are greyed (as with `/`).
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  cell,
  cellRows,
  greyed,
  levelName,
  listRow,
  listRows,
  open,
  selectedRow,
  tab,
  THU,
  TUE,
  WED,
  showFilters,
  filtersToggle,
} from "./calendar";
import {
  expect,
  expectTitles,
  glyphs,
  type Level,
  pauseClock,
  pbDate,
  type PhaseName,
  rpc,
  SEED,
  seedComplete,
  seedLink,
  seedNotes,
  seedSubtask,
  seedWith,
  selectRow,
  setPhase,
  shellEvent,
  test,
} from "./fixtures";

/** The status filter values, in the strip's (the picker's) order. */
const STATUSES = [
  "To do",
  "In progress",
  "Waiting for feedback",
  "Waiting for review",
  "Needs follow-up",
  "Blocked",
  "Done",
] as const;
type StatusName = (typeof STATUSES)[number];

const LEVELS = ["high", "medium", "low", "none"] as const;

/** The strip's priority group. */
function priorityGroup(page: Page): Locator {
  return page.getByRole("group", { name: "Filter by priority", exact: true });
}

/** The strip's status group. */
function statusGroup(page: Page): Locator {
  return page.getByRole("group", { name: "Filter by status", exact: true });
}

/** The priority filter's button for `l`. */
function priorityOption(page: Page, l: Level): Locator {
  const word = l === "none" ? "no" : l;
  return priorityGroup(page).getByRole("button", {
    name: new RegExp(`^Filter by ${word} priority:`),
  });
}

/** The status filter's button for `s`. */
function statusOption(page: Page, s: StatusName): Locator {
  return statusGroup(page).getByRole("button", { name: new RegExp(`^Filter by ${s}:`) });
}

/** The accessible name of a status option counting `n`: "Filter by Blocked: 2 tasks". */
function statusName(n: number, s: StatusName): RegExp {
  return new RegExp(`^Filter by ${s}: ${n} tasks?$`);
}

/**
 * Clicks the status option `s`, then moves the focus off it, so the keys that follow reach the
 * rows as they would after the pointer leaves the strip.
 */
async function pick(page: Page, s: StatusName): Promise<void> {
  await statusOption(page, s).click();
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
}

/** Asserts that exactly `levels` and `statuses` are the pressed values of the strip. */
async function expectSelected(
  page: Page,
  levels: readonly Level[],
  statuses: readonly StatusName[],
): Promise<void> {
  for (const l of LEVELS) {
    await expect(priorityOption(page, l), l).toHaveAttribute(
      "aria-pressed",
      String(levels.includes(l)),
    );
  }
  for (const s of STATUSES) {
    await expect(statusOption(page, s), s).toHaveAttribute(
      "aria-pressed",
      String(statuses.includes(s)),
    );
  }
}

/** Adds a task on `day` (or today) with `phase` and `level` through the API; returns its ID. */
async function seed(
  page: Page,
  title: string,
  phase: PhaseName,
  level: Level = "none",
  day: string = TUE,
): Promise<string> {
  const id = await seedWith(page, title, level, day);
  if (phase === "PHASE_DONE") await seedComplete(page, id);
  else if (phase !== "PHASE_TODO") await setPhase(page, id, phase);
  return id;
}

/** The list's empty line. */
function empty(page: Page): Locator {
  return page.locator('[data-page="live"] p.empty');
}

/** The live list's title text of row `t`. */
function title(page: Page, t: string): Locator {
  return listRow(page, t).getByText(t, { exact: true });
}

/** The status check of the list row `t` (its accessible description is the status name). */
function check(page: Page, t: string): Locator {
  return listRow(page, t).getByRole("checkbox", { name: "Done" });
}

/** The priority dot of the list row `t`. */
function dot(page: Page, t: string): Locator {
  return listRow(page, t).getByRole("button", { name: /^Priority: / });
}

/** Task `t` on `day` as the core has it (priority and phase are absent when unset). */
async function coreTask(
  page: Page,
  t: string,
  day = TUE,
): Promise<{ priority?: string; phase?: string }> {
  const res = await rpc<{ tasks?: { title: string; priority?: string; phase?: string }[] }>(
    page,
    "GetSnapshot",
    { from: pbDate(day), to: pbDate(day) },
  );
  const task = res.tasks?.find((x) => x.title === t);
  if (!task) throw new Error(`no task "${t}" on ${day}`);
  return task;
}

/** Starts a `/` filter for `q` from the rows, then leaves the bar with the filter on. */
async function find(page: Page, q: string): Promise<void> {
  await page.keyboard.press("/");
  await expect(bar(page)).toBeFocused();
  await page.keyboard.type(q);
  await bar(page).blur();
}

/** Types `t` into the new-task line opened with `n` and leaves it once the core saved it. */
async function addWithN(page: Page, line: Locator, t: string): Promise<void> {
  await page.keyboard.press("n");
  await expect(line).toBeFocused();
  const saved = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
  await page.keyboard.type(t);
  await page.keyboard.press("Enter");
  await saved;
}

/** Shows the week view, freeing the keyboard from the bar first. */
async function showWeek(page: Page): Promise<void> {
  await bar(page).blur();
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
}

/** Today's statuses mix: two follow-ups among the other statuses. */
async function seedStatuses(page: Page): Promise<void> {
  await seed(page, "Book flights", "PHASE_TODO");
  await seed(page, "Draft roadmap", "PHASE_DOING");
  await seed(page, "Chase legal", "PHASE_NEEDS_FOLLOW_UP");
  await seed(page, "Ship release", "PHASE_BLOCKED");
  await seed(page, "Call Ana", "PHASE_NEEDS_FOLLOW_UP");
}
const MIX = ["Book flights", "Draft roadmap", "Chase legal", "Ship release", "Call Ana"];

// AC-1: a click on the Needs follow-up option shows only the follow-up rows and presses that
// option alone.
test("AC-1: a status option filters the day list", async ({ page }) => {
  await seedStatuses(page);
  await open(page);
  await showFilters(page);
  await expectTitles(listRows(page), MIX);
  await expectSelected(page, [], []);

  await pick(page, "Needs follow-up");
  await expectTitles(listRows(page), ["Chase legal", "Call Ana"]);
  await expectSelected(page, [], ["Needs follow-up"]);
});

// AC-2: with Needs follow-up active, choosing it again (multi-select: it deselects) shows every
// row and presses nothing.
test("AC-2: the active status option again clears it", async ({ page }) => {
  await seedStatuses(page);
  await open(page);
  await showFilters(page);

  await pick(page, "Needs follow-up");
  await expectTitles(listRows(page), ["Chase legal", "Call Ana"]);
  await pick(page, "Needs follow-up");
  await expectTitles(listRows(page), MIX);
  await expectSelected(page, [], []);
});

// AC-3: A (To do) blocked by the unfinished B and C (status Blocked) both match Blocked; B doesn't.
// A also matches To do (it counts under both).
test("AC-3: Blocked includes link-blocked tasks", async ({ page }) => {
  const a = await seed(page, "Write report", "PHASE_TODO");
  const b = await seed(page, "Get the data", "PHASE_TODO");
  await seed(page, "Deploy", "PHASE_BLOCKED");
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await open(page);
  await showFilters(page);
  await expect(glyphs(page, "Write report").blocked).toBeVisible();

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Write report", "Deploy"]);
  await expect(statusOption(page, "Blocked")).toHaveAccessibleName(statusName(2, "Blocked"));
  await expect(statusOption(page, "To do")).toHaveAccessibleName(statusName(2, "To do"));

  await pick(page, "Blocked");
  await pick(page, "To do");
  await expectTitles(listRows(page), ["Write report", "Get the data"]);
});

// AC-4: high and Needs follow-up together show only the high follow-ups.
test("AC-4: priority and status combine", async ({ page }) => {
  await seed(page, "High todo", "PHASE_TODO", "high");
  await seed(page, "Low todo", "PHASE_TODO", "low");
  await seed(page, "High follow-up", "PHASE_NEEDS_FOLLOW_UP", "high");
  await seed(page, "Low follow-up", "PHASE_NEEDS_FOLLOW_UP", "low");
  await open(page);
  await showFilters(page);

  await page.keyboard.press("3");
  await pick(page, "Needs follow-up");
  await expectTitles(listRows(page), ["High follow-up"]);
  await expectSelected(page, ["high"], ["Needs follow-up"]);
});

// AC-5: with Blocked active, `/deploy` shows only the Blocked tasks whose title or notes match.
test("AC-5: the status filter combines with /", async ({ page }) => {
  await seed(page, "deploy api", "PHASE_BLOCKED");
  await seed(page, "deploy ui", "PHASE_TODO");
  const release = await seedNotes(page, "Release", "the deploy steps", TUE);
  await setPhase(page, release, "PHASE_BLOCKED");
  await seed(page, "lunch", "PHASE_BLOCKED");
  await open(page);
  await showFilters(page);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["deploy api", "Release", "lunch"]);
  await find(page, "deploy");
  await expectTitles(listRows(page), ["deploy api", "Release"]);
  await expectSelected(page, [], ["Blocked"]);
});

// AC-6: In progress applies in every week cell and month card, the rows behind "+N more" too, and
// is still active back in the list.
test("AC-6: the status filter applies in week and month", async ({ page }) => {
  await seed(page, "Tue doing", "PHASE_DOING");
  await seed(page, "Tue todo", "PHASE_TODO");
  await seed(page, "Wed doing", "PHASE_DOING", "none", WED);
  await seed(page, "Wed blocked", "PHASE_BLOCKED", "none", WED);
  const thu: [string, PhaseName][] = [
    ["Thu doing 1", "PHASE_DOING"],
    ["Thu todo 1", "PHASE_TODO"],
    ["Thu doing 2", "PHASE_DOING"],
    ["Thu doing 3", "PHASE_DOING"],
    ["Thu todo 2", "PHASE_TODO"],
    ["Thu doing 4", "PHASE_DOING"],
    ["Thu doing 5", "PHASE_DOING"],
    ["Thu doing 6", "PHASE_DOING"],
  ];
  for (const [t, p] of thu) await seed(page, t, p, "none", THU);
  const thuDoing = thu.filter(([, p]) => p === "PHASE_DOING").map(([t]) => t);
  await open(page);
  await showFilters(page);
  await showWeek(page);
  await expect(cellRows(page, THU)).toHaveCount(8);

  await pick(page, "In progress");
  await expectTitles(cellRows(page, TUE), ["Tue doing"]);
  await expectTitles(cellRows(page, WED), ["Wed doing"]);
  await expectTitles(cellRows(page, THU), thuDoing);

  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectSelected(page, [], ["In progress"]);
  await expectTitles(cellRows(page, WED), ["Wed doing"]);
  await expectTitles(cellRows(page, THU), thuDoing.slice(0, 4));
  const more = cell(page, THU).locator("button[aria-expanded]");
  await expect(more).toHaveText("+2 more");
  await more.click();
  await expectTitles(cellRows(page, THU), thuDoing);

  await tab(page, "List view").click();
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expectSelected(page, [], ["In progress"]);
  await expectTitles(listRows(page), ["Tue doing"]);
});

// AC-7: 2 open Blocked (high, low), 1 open high To do and 1 done high: Blocked 2, To do 1, high 2,
// Done 1. With Blocked active, high 1 and low 1, and Blocked still 2.
test("AC-7: each option counts what it would match", async ({ page }) => {
  await seed(page, "Blocked high", "PHASE_BLOCKED", "high");
  await seed(page, "Blocked low", "PHASE_BLOCKED", "low");
  await seed(page, "Todo high", "PHASE_TODO", "high");
  await seed(page, "Done high", "PHASE_DONE", "high");
  await open(page);
  await showFilters(page);

  await expect(statusOption(page, "Blocked")).toHaveAccessibleName(statusName(2, "Blocked"));
  await expect(statusOption(page, "To do")).toHaveAccessibleName(statusName(1, "To do"));
  await expect(statusOption(page, "Done")).toHaveAccessibleName(statusName(1, "Done"));
  await expect(statusOption(page, "In progress")).toHaveAccessibleName(
    statusName(0, "In progress"),
  );
  await expect(priorityOption(page, "high")).toHaveAccessibleName(levelName(2, "high"));
  await expect(priorityOption(page, "low")).toHaveAccessibleName(levelName(1, "low"));

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Blocked high", "Blocked low"]);
  await expect(priorityOption(page, "high")).toHaveAccessibleName(levelName(1, "high"));
  await expect(priorityOption(page, "low")).toHaveAccessibleName(levelName(1, "low"));
  await expect(statusOption(page, "Blocked")).toHaveAccessibleName(statusName(2, "Blocked"));
  await expect(statusOption(page, "To do")).toHaveAccessibleName(statusName(1, "To do"));
});

// AC-8: with show completed on, Blocked hides the done task; cleared, the done task shows again,
// greyed.
test("AC-8: a status filter without Done hides done rows", async ({ page }) => {
  await seed(page, "Filed taxes", "PHASE_DONE");
  await seed(page, "Wait for parts", "PHASE_BLOCKED");
  await seed(page, "Buy milk", "PHASE_TODO");
  await open(page);
  await showFilters(page);
  await page.keyboard.press("h");
  await expect(page.getByRole("button", { name: "Show completed" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await expectTitles(listRows(page), ["Filed taxes", "Wait for parts", "Buy milk"]);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Wait for parts"]);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Filed taxes", "Wait for parts", "Buy milk"]);
  await expect.poll(() => greyed(title(page, "Filed taxes"))).toBe(true);
  expect(await greyed(title(page, "Wait for parts"))).toBe(false);
});

// AC-25: with show completed off, Done shows only the done tasks, greyed; Done and Blocked show
// both; Done counts the completed tasks. The week cells and the month cards follow it.
test("AC-25: the Done status filter", async ({ page }) => {
  await seed(page, "Filed taxes", "PHASE_DONE", "high");
  await seed(page, "Wait for parts", "PHASE_BLOCKED");
  await seed(page, "Buy milk", "PHASE_TODO");
  await seed(page, "Paid rent", "PHASE_DONE");
  await open(page);
  await showFilters(page);
  await expect(page.getByRole("button", { name: "Show completed" })).toHaveAttribute(
    "aria-pressed",
    "false",
  );
  await expectTitles(listRows(page), ["Wait for parts", "Buy milk"]);
  await expect(statusOption(page, "Done")).toHaveAccessibleName(statusName(2, "Done"));

  await pick(page, "Done");
  await expectTitles(listRows(page), ["Filed taxes", "Paid rent"]);
  await expect.poll(() => greyed(title(page, "Filed taxes"))).toBe(true);
  // While Done is selected, the priority counts include the done tasks it shows.
  await expect(priorityOption(page, "high")).toHaveAccessibleName(/^Filter by high priority: 1 /);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Filed taxes", "Wait for parts", "Paid rent"]);
  await expectSelected(page, [], ["Blocked", "Done"]);

  await showWeek(page);
  await expectTitles(cellRows(page, TUE), ["Filed taxes", "Wait for parts", "Paid rent"]);
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectTitles(cellRows(page, TUE), ["Filed taxes", "Wait for parts", "Paid rent"]);
});

// AC-9: with show completed on, high shows the done high task (greyed) and the open one, not the
// done low one.
test("AC-9: show completed under a priority filter", async ({ page }) => {
  await seed(page, "Done high", "PHASE_DONE", "high");
  await seed(page, "Done low", "PHASE_DONE", "low");
  await seed(page, "Open high", "PHASE_TODO", "high");
  await open(page);
  await showFilters(page);

  await page.keyboard.press("h");
  await priorityOption(page, "high").click();
  await expectTitles(listRows(page), ["Done high", "Open high"]);
  await expect.poll(() => greyed(title(page, "Done high"))).toBe(true);
  expect(await greyed(title(page, "Open high"))).toBe(false);
});

// AC-10: with Needs follow-up active, Space on a follow-up row makes it In progress: it stays,
// with its new status, for the 600 ms grace, then hides and the selection moves off; Cmd+Z brings
// it back as Needs follow-up. No reload between the steps.
test("AC-10: a row whose status leaves the filter stays for the grace", async ({ page }) => {
  await seedStatuses(page);
  await open(page);
  await showFilters(page);
  const follow = ["Chase legal", "Call Ana"];

  await pick(page, "Needs follow-up");
  await expectTitles(listRows(page), follow);
  await selectRow(page, "Chase legal");
  await pauseClock(page); // the grace counts runFor's time only

  await page.keyboard.press("Space");
  await expect(check(page, "Chase legal")).toHaveAccessibleDescription("In progress");
  await expectTitles(listRows(page), follow);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), follow);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Call Ana"]);
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ana");
  await expectSelected(page, [], ["Needs follow-up"]);

  await page.keyboard.press("Meta+z");
  await expectTitles(listRows(page), follow);
  await expect(check(page, "Chase legal")).toHaveAccessibleDescription("Needs follow-up");
  await expect
    .poll(async () => (await coreTask(page, "Chase legal")).phase)
    .toBe("PHASE_NEEDS_FOLLOW_UP");
});

// AC-10 (the status picker): with Blocked active, Shift+S and "To do" on a Blocked row keeps it for
// the grace, then hides it.
test("AC-10: a status picked from the picker leaves after the grace", async ({ page }) => {
  await seed(page, "Ship release", "PHASE_BLOCKED");
  await seed(page, "Wait for parts", "PHASE_BLOCKED");
  await open(page);
  await showFilters(page);

  await pick(page, "Blocked");
  await selectRow(page, "Ship release");
  await pauseClock(page);
  await page.keyboard.press("Shift+S");
  await page.getByRole("menuitemradio", { name: "To do", exact: true }).click();
  await expect(check(page, "Ship release")).toHaveAccessibleDescription("To do");
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Ship release", "Wait for parts"]);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Wait for parts"]);
});

// AC-10 (priority): with high active, `p` makes a high row none and `p` again low within the
// grace: it stays until 600 ms after the last change, then hides; Cmd+Z brings it back as high.
test("AC-10: a row whose priority leaves the filter stays for the grace", async ({ page }) => {
  await seed(page, "Ship it", "PHASE_TODO", "high");
  await seed(page, "Pay rent", "PHASE_TODO", "high");
  await open(page);
  await showFilters(page);
  const high = ["Ship it", "Pay rent"];

  await page.keyboard.press("3");
  await expectTitles(listRows(page), high);
  await selectRow(page, "Ship it");
  await pauseClock(page);

  await page.keyboard.press("p"); // high → none
  await expect(dot(page, "Ship it")).toHaveAccessibleName("Priority: none");
  await page.clock.runFor(400);
  await expectTitles(listRows(page), high);
  await page.keyboard.press("p"); // none → low: the grace starts again
  await expect(dot(page, "Ship it")).toHaveAccessibleName("Priority: low");
  await page.clock.runFor(400); // 800 ms since the first change, 400 since this one
  await expectTitles(listRows(page), high);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Pay rent"]);

  await page.keyboard.press("Meta+z");
  await expectTitles(listRows(page), high);
  await expect(dot(page, "Ship it")).toHaveAccessibleName("Priority: high");
});

// AC-10 (edge: another route, a remote change): with Blocked active, B's prerequisite completed by
// another client unblocks A, which stays for the grace and then hides; a task another client makes
// Blocked appears.
test("AC-10: a row unblocked elsewhere leaves after the grace", async ({ page }) => {
  const a = await seed(page, "Write report", "PHASE_TODO");
  const b = await seed(page, "Get the data", "PHASE_TODO");
  await seed(page, "Deploy", "PHASE_BLOCKED");
  const c = await seed(page, "Call Ana", "PHASE_TODO");
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await open(page);
  await showFilters(page);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Write report", "Deploy"]);
  await pauseClock(page);

  await seedComplete(page, b); // the seed client: a change from elsewhere
  await expect(glyphs(page, "Write report").blocked).toHaveCount(0);
  await expectTitles(listRows(page), ["Write report", "Deploy"]);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Write report", "Deploy"]);
  await page.clock.runFor(400);
  await expectTitles(listRows(page), ["Deploy"]);

  await setPhase(page, c, "PHASE_BLOCKED");
  await expectTitles(listRows(page), ["Deploy", "Call Ana"]);
});

// AC-11: with high and Blocked active, a task added with `n` is To do with no priority and stays
// in the filtered list (well past any grace); moving to the next day and back hides it.
test("AC-11: a task added while filtered doesn't inherit and stays", async ({ page }) => {
  await seed(page, "Ship release", "PHASE_BLOCKED", "high");
  await seed(page, "Buy milk", "PHASE_TODO", "low");
  await open(page);
  await showFilters(page);
  const heading = page.getByRole("heading", { level: 1 });

  await page.keyboard.press("3");
  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Ship release"]);

  await addWithN(page, bar(page), "New idea");
  await bar(page).blur();
  await expectTitles(listRows(page), ["Ship release", "New idea"]);
  await expect(dot(page, "New idea")).toHaveAccessibleName("Priority: none");
  await expect(check(page, "New idea")).toHaveAccessibleDescription("To do");
  const stored = await coreTask(page, "New idea");
  expect(stored.priority).toBeUndefined();
  expect(stored.phase ?? "PHASE_TODO").toBe("PHASE_TODO");
  await page.clock.runFor(2000); // well past any grace period: it stays
  await expectTitles(listRows(page), ["Ship release", "New idea"]);

  await page.keyboard.press("ArrowRight");
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await page.keyboard.press("ArrowLeft");
  await expect(heading).toHaveText("Tue, Dec 1");
  await expectTitles(listRows(page), ["Ship release"]);
  await expectSelected(page, ["high"], ["Blocked"]);
});

// AC-11 in the week: with high and Blocked active, a task added with `n` on the focused day's line
// is To do with no priority and stays in its cell; the next week and back hides it.
test("AC-11: a task added in a week cell doesn't inherit and stays", async ({ page }) => {
  await seed(page, "Ship release", "PHASE_BLOCKED", "high");
  await seed(page, "Buy milk", "PHASE_TODO", "low");
  await open(page);
  await showFilters(page);
  await showWeek(page);

  await page.keyboard.press("3");
  await pick(page, "Blocked");
  await expectTitles(cellRows(page, TUE), ["Ship release"]);

  const line = cell(page, TUE).getByRole("textbox", { name: "New task" });
  await addWithN(page, line, "In the cell");
  await page.keyboard.press("Escape"); // closes the line
  await expect(line).toHaveCount(0);
  await expectTitles(cellRows(page, TUE), ["Ship release", "In the cell"]);
  const stored = await coreTask(page, "In the cell");
  expect(stored.priority).toBeUndefined();
  expect(stored.phase ?? "PHASE_TODO").toBe("PHASE_TODO");
  await page.clock.runFor(2000);
  await expectTitles(cellRows(page, TUE), ["Ship release", "In the cell"]);

  await page.getByRole("button", { name: "Next week" }).click();
  await expect(cell(page, TUE)).toHaveCount(0);
  await page.getByRole("button", { name: "Previous week" }).click();
  await expectTitles(cellRows(page, TUE), ["Ship release"]);
});

// AC-12: with `/milk`, low and To do active and no row selected, Esc on the rows clears all three;
// show completed stays on. With a row selected, the first Esc only leaves the row.
test("AC-12: Esc on the rows clears every filter", async ({ page }) => {
  await seed(page, "Buy milk", "PHASE_TODO", "low");
  await seed(page, "Milk the cow", "PHASE_BLOCKED", "low");
  await seed(page, "Pay rent", "PHASE_TODO", "high");
  await open(page);
  await showFilters(page);
  const toggle = page.getByRole("button", { name: "Show completed" });
  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "true");

  await page.keyboard.press("1");
  await pick(page, "To do");
  await find(page, "milk");
  await expectTitles(listRows(page), ["Buy milk"]);

  await selectRow(page, "Buy milk");
  await page.keyboard.press("Escape"); // leaves the row for the bar
  await expect(bar(page)).toHaveValue("milk");
  await expectSelected(page, ["low"], ["To do"]);
  await bar(page).blur();
  await expect(selectedRow(page)).toHaveCount(0);

  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expectSelected(page, [], []);
  await expectTitles(listRows(page), ["Buy milk", "Milk the cow", "Pay rent"]);
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
});

// AC-13: `3` toggles high at once, and a click on high toggles it back, with no menu or popover;
// every status option is on screen from the start and one click toggles it.
test("AC-13: the filters are one key or click away", async ({ page }) => {
  await seed(page, "Ship it", "PHASE_TODO", "high");
  await seed(page, "Review it", "PHASE_WAITING_FOR_REVIEW", "low");
  await open(page);
  await showFilters(page);
  const popups = page.locator('[role="menu"], [role="dialog"]');

  for (const s of STATUSES) await expect(statusOption(page, s), s).toBeVisible();
  const buttons = statusGroup(page).getByRole("button");
  await expect(buttons).toHaveCount(STATUSES.length);
  for (const [i, s] of STATUSES.entries()) {
    await expect(buttons.nth(i)).toHaveAccessibleName(new RegExp(`^Filter by ${s}:`));
  }

  await page.keyboard.press("3");
  await expectSelected(page, ["high"], []);
  await expectTitles(listRows(page), ["Ship it"]);
  await expect(popups).toHaveCount(0);
  await priorityOption(page, "high").click();
  await expectSelected(page, [], []);

  await pick(page, "Waiting for review");
  await expectSelected(page, [], ["Waiting for review"]);
  await expectTitles(listRows(page), ["Review it"]);
  await expect(popups).toHaveCount(0);
});

// AC-13 (revised 2026-12-24): the strip is hidden at start and the filter icon after "N done"
// shows and hides it; with the strip hidden, the icon still says how many values are on, and the
// strip's Clear clears them. The count line always names "in progress", even at 0.
test("AC-13: the filter icon shows the strip and what is on", async ({ page }) => {
  await seed(page, "Ship it", "PHASE_TODO", "high");
  await seed(page, "Review it", "PHASE_WAITING_FOR_REVIEW", "low");
  await open(page);
  await expect(page.locator("header")).toContainText("0 in progress");
  const toggle = filtersToggle(page);
  await expect(toggle).toHaveAccessibleName("Filters");
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(statusGroup(page)).toHaveCount(0);
  await expect(priorityGroup(page)).toHaveCount(0);

  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(statusGroup(page)).toBeVisible();
  await expect(page.getByRole("button", { name: "Clear" })).toBeDisabled();
  await pick(page, "Waiting for review");
  await page.keyboard.press("3");
  await expectSelected(page, ["high"], ["Waiting for review"]);

  // Hidden while filtering: the icon names how many values are on, and the rows stay filtered.
  await toggle.click();
  await expect(statusGroup(page)).toHaveCount(0);
  await expect(toggle).toHaveAccessibleName("Filters: 2 on");
  await expect(listRows(page)).toHaveCount(0);

  await toggle.click();
  await page.getByRole("button", { name: "Clear" }).click();
  await expectSelected(page, [], []);
  await expect(toggle).toHaveAccessibleName("Filters");
  await expectTitles(listRows(page), ["Ship it", "Review it"]);
});

// AC-14: with low, Blocked and show completed on, a reload (a restart of the UI) clears the
// priority and status filters and keeps show completed on.
test("AC-14: the filters are not kept, show completed is", async ({ page }) => {
  await seed(page, "Wait for parts", "PHASE_BLOCKED", "low");
  await seed(page, "Pay rent", "PHASE_TODO", "high");
  await seed(page, "Filed taxes", "PHASE_DONE");
  await open(page);
  await showFilters(page);
  const toggle = page.getByRole("button", { name: "Show completed" });

  await page.keyboard.press("h");
  await page.keyboard.press("1");
  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Wait for parts"]);

  await page.reload();
  await expect(page.getByRole("tablist", { name: "View" })).toBeVisible();
  // The strip is hidden at every start (revised AC-13): no filter shows on its icon either.
  await expect(statusGroup(page)).toHaveCount(0);
  await expect(filtersToggle(page)).toHaveAccessibleName("Filters");
  await showFilters(page);
  await expectSelected(page, [], []);
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expectTitles(listRows(page), ["Wait for parts", "Pay rent", "Filed taxes"]);
});

// AC-20: Blocked stays active and applied on the next day, and in the week and month views.
test("AC-20: the filters persist across navigation and views", async ({ page }) => {
  await seed(page, "Tue blocked", "PHASE_BLOCKED");
  await seed(page, "Tue todo", "PHASE_TODO");
  await seed(page, "Wed blocked", "PHASE_BLOCKED", "none", WED);
  await seed(page, "Wed todo", "PHASE_TODO", "none", WED);
  await open(page);
  await showFilters(page);
  const heading = page.getByRole("heading", { level: 1 });

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Tue blocked"]);
  await page.keyboard.press("ArrowRight");
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expectTitles(listRows(page), ["Wed blocked"]);
  await expectSelected(page, [], ["Blocked"]);

  await showWeek(page);
  await expectSelected(page, [], ["Blocked"]);
  await expectTitles(cellRows(page, TUE), ["Tue blocked"]);
  await expectTitles(cellRows(page, WED), ["Wed blocked"]);
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectSelected(page, [], ["Blocked"]);
  await expectTitles(cellRows(page, WED), ["Wed blocked"]);
});

// AC-21: under Blocked, the To do parent is a greyed context row with only its Blocked subtask, even
// when collapsed; the counts are of top-level tasks.
test("AC-21: subtasks under a non-matching parent", async ({ page }) => {
  const release = await seed(page, "Release", "PHASE_TODO");
  await setPhase(page, await seedSubtask(page, "Tag build", release), "PHASE_BLOCKED");
  await seedSubtask(page, "Write notes", release);
  await seed(page, "Budget", "PHASE_TODO");
  await open(page);
  await showFilters(page);
  await expectTitles(listRows(page), ["Release", "Tag build", "Write notes", "Budget"]);

  await pick(page, "Blocked");
  await expectTitles(listRows(page), ["Release", "Tag build"]);
  await expect.poll(() => greyed(title(page, "Release"))).toBe(true);
  await expect(statusOption(page, "Blocked")).toHaveAccessibleName(statusName(0, "Blocked"));
  await expect(statusOption(page, "To do")).toHaveAccessibleName(statusName(2, "To do"));

  // Collapsed, the context parent still shows its matching subtask.
  await rpc(page, "SetCollapsed", { clientId: SEED, taskId: release, collapsed: true });
  await expectTitles(listRows(page), ["Release", "Tag build"]);
});

// AC-22: two priorities (digit keys) and two statuses (clicks) each stay selected together and show
// either; choosing one again leaves only the other.
test("AC-22: multi-select in both dimensions", async ({ page }) => {
  await seed(page, "High todo", "PHASE_TODO", "high");
  await seed(page, "Medium blocked", "PHASE_BLOCKED", "medium");
  await seed(page, "Low follow-up", "PHASE_NEEDS_FOLLOW_UP", "low");
  await seed(page, "None review", "PHASE_WAITING_FOR_REVIEW");
  await open(page);
  await showFilters(page);

  await page.keyboard.press("3");
  await page.keyboard.press("1");
  await expectSelected(page, ["high", "low"], []);
  await expectTitles(listRows(page), ["High todo", "Low follow-up"]);
  await page.keyboard.press("3");
  await expectSelected(page, ["low"], []);
  await expectTitles(listRows(page), ["Low follow-up"]);
  await priorityOption(page, "low").click();
  await expectSelected(page, [], []);

  await pick(page, "Blocked");
  await pick(page, "Waiting for review");
  await expectSelected(page, [], ["Waiting for review", "Blocked"]);
  await expectTitles(listRows(page), ["Medium blocked", "None review"]);
  await pick(page, "Blocked");
  await expectSelected(page, [], ["Waiting for review"]);
  await expectTitles(listRows(page), ["None review"]);
});

// AC-23: a filter whose count is 0 can be selected and shows "No matches.".
test("AC-23: an empty result reads No matches.", async ({ page }) => {
  await seed(page, "Buy milk", "PHASE_TODO");
  await open(page);
  await showFilters(page);
  await expect(statusOption(page, "Blocked")).toHaveAccessibleName(statusName(0, "Blocked"));

  await pick(page, "Blocked");
  await expect(listRows(page)).toHaveCount(0);
  await expect(empty(page)).toHaveText("No matches.");
  await expectSelected(page, [], ["Blocked"]);
});

// AC-24: a reminder that opens a task the Blocked filter hides clears the filters and selects it;
// one the filter shows keeps them.
test("AC-24: a reminder reveal clears hiding filters", async ({ page }) => {
  const errand = await seed(page, "Low errand", "PHASE_TODO", "none", WED);
  const stuck = await seed(page, "Stuck", "PHASE_BLOCKED", "none", WED);
  await open(page);
  await showFilters(page);
  const heading = page.getByRole("heading", { level: 1 });
  const reveal = (id: string) => shellEvent(page, "reveal", { id, day: WED });

  await pick(page, "Blocked");
  await reveal(stuck);
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Stuck");
  await expectSelected(page, [], ["Blocked"]);

  await page.keyboard.press("ArrowLeft");
  await expect(heading).toHaveText("Tue, Dec 1");
  await reveal(errand);
  await expect(heading).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Low errand");
  await expectSelected(page, [], []);
  await expectTitles(listRows(page), ["Low errand", "Stuck"]);
});

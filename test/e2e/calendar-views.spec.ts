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

// Week and month views (calendar-views AC-1..AC-5, AC-7..AC-16, AC-26..AC-29): switching, what
// the cells show, stepping through periods, the grid keys, adding in a cell, show completed, the
// filter, the scroll on a switch and the scroll regions (the window resize itself has no
// runtime here: windowfit.ts's unit tests). Drag and drop is calendar-drag.spec.ts, the switch
// budget calendar-perf.spec.ts. The UI contract these specs rely on is listed in calendar.ts.
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  cell,
  cellDays,
  cellRow,
  cellRows,
  columnRegion,
  daysBetween,
  FRI,
  greyed,
  header,
  hints,
  inflight,
  listRows,
  longDay,
  MON,
  open,
  plusDays,
  region,
  SAT,
  scrollTops,
  selectedRow,
  SUN,
  tab,
  THU,
  TUE,
  WED,
} from "./calendar";
import {
  expect,
  pbDate,
  rpc,
  SEED,
  seedComplete,
  seedTask,
  setDelay,
  setNow,
  test,
} from "./fixtures";

/**
 * Waits until no snapshot read is in flight (the initial load and any prefetch are done). A
 * prefetch started under setDelay keeps its delay after the delay is lifted, so the wait outlasts
 * the longest delay the specs set (5 s).
 */
async function loaded(page: Page, snapshots: () => number): Promise<void> {
  await expect.poll(snapshots, { timeout: 10_000 }).toBe(0);
}

/** The days of the week containing NOW, Monday to Sunday. */
const WEEK = daysBetween(MON, SUN);
/** The days of December 2026's month grid: Monday 30 November to Sunday 3 January. */
const DECEMBER = daysBetween(MON, "2027-01-03");

// AC-1: w shows the week containing today (seven columns, Monday first), Shift+L the list of
// today, with the same tasks for each day.
test("w shows this week and Shift+L the list of today", async ({ page }) => {
  await seedTask(page, "Plan sprint", TUE);
  await seedTask(page, "Review PR", TUE);
  await seedTask(page, "Dentist", THU);
  await seedTask(page, "Gym", SAT);
  await open(page);
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");

  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await expect(cell(page, MON)).toContainText("Mon");
  await expect(cell(page, MON)).toContainText("30");
  await expect(cell(page, SUN)).toContainText("Sun");
  await expect(cell(page, SUN)).toContainText("6");
  await expect(cell(page, TUE)).toHaveClass(/\btoday\b/);
  await expect(cellRows(page, TUE)).toHaveText(["Plan sprint", "Review PR"]);
  await expect(cellRows(page, THU)).toHaveText(["Dentist"]);
  await expect(cellRows(page, SAT)).toHaveText(["Gym"]);
  for (const day of [MON, WED, FRI, SUN]) await expect(cellRows(page, day)).toHaveCount(0);
  await expect(page.getByRole("listbox", { name: "Tasks" })).toHaveCount(0);

  await page.keyboard.press("Shift+L");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "false");
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await expect(listRows(page)).toHaveText(["Plan sprint", "Review PR"]);
  await expect(page.locator("[data-day]")).toHaveCount(0);
});

// AC-1: w, m, Shift+L: the week, then the month containing today (weeks starting Monday, today
// marked), then the list of today, with the same tasks for each day in every view.
test("m shows this month with today marked", async ({ page }) => {
  await seedTask(page, "Plan sprint", TUE);
  await seedTask(page, "Dentist", THU);
  await seedTask(page, "New year", "2027-01-01");
  await open(page);

  await page.keyboard.press("w");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toContainText(/December\s*2026/);
  await expect.poll(() => cellDays(page)).toEqual(DECEMBER);
  await expect(cell(page, TUE)).toHaveClass(/\btoday\b/);
  await expect(page.locator("[data-day].today")).toHaveCount(1);
  await expect(cellRows(page, TUE)).toHaveText(["Plan sprint"]);
  await expect(cellRows(page, THU)).toHaveText(["Dentist"]);
  await expect(cellRows(page, "2027-01-01")).toHaveText(["New year"]);

  await page.keyboard.press("Shift+L");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await expect(listRows(page)).toHaveText(["Plan sprint"]);
});

// AC-28: a switch starts at the top, whatever the last view was scrolled to: from a list
// scrolled down to a low row, and from a month scrolled down. Only the content region scrolls
// (AC-29), so the reset is the region's.
test("a switch of view shows the header, not the last view's scroll", async ({ page }) => {
  // A short window, so the month scrolls too.
  await page.setViewportSize({ width: 1280, height: 480 });
  for (let i = 1; i <= 40; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
  await open(page);
  for (let i = 0; i < 35; i++) await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveText("Task 35");
  await expect.poll(() => scrollTop(page)).toBeGreaterThan(0);

  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toBeInViewport();
  await expect.poll(() => scrollTop(page)).toBe(0);

  // Scrolled down in the month with nothing selected (an empty day focused): the week starts at
  // the top too.
  await cell(page, WED)
    .getByRole("button", { name: longDay(WED) })
    .click();
  await expect(selectedRow(page)).toHaveCount(0);
  await region(page).evaluate((el) => el.scrollTo(0, el.scrollHeight));
  await expect.poll(() => scrollTop(page)).toBeGreaterThan(0);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toBeInViewport();
  await expect.poll(() => scrollTops(page)).toEqual([0, 0, 0, 0, 0, 0, 0]);
});

/** How far the shown view's content region is scrolled down. */
function scrollTop(page: Page): Promise<number> {
  return region(page).evaluate((el) => el.scrollTop);
}

/** Whether the document itself scrolls: it is taller than the window, or scrolled. */
function documentScrolls(page: Page): Promise<boolean> {
  return page.evaluate(
    () => window.scrollY !== 0 || document.documentElement.scrollHeight > window.innerHeight,
  );
}

/** The top edges of `els`, in viewport px. */
function tops(...els: Locator[]): Promise<number[]> {
  return Promise.all(els.map(async (el) => (await el.boundingBox())!.y));
}

/** Scrolls `scroller` (default: the content region) down with the mouse wheel, until it moved. */
async function wheelDown(page: Page, dy: number, scroller = region(page)): Promise<void> {
  const box = (await scroller.boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.wheel(0, dy);
  // A wheel scroll lands over several frames (slower on CI): wait until it has started and then
  // stopped moving, so later position reads all see the same scrollTop.
  let last = -1;
  await expect
    .poll(async () => {
      const now = await scroller.evaluate((el) => el.scrollTop);
      const settled = now > 0 && now === last;
      last = now;
      return settled;
    })
    .toBe(true);
}

/** The key hints are on screen in full, at the bottom of the window. */
async function hintsAtBottom(page: Page): Promise<void> {
  const box = (await hints(page).boundingBox())!;
  const height = page.viewportSize()!.height;
  expect(box.y + box.height).toBeLessThanOrEqual(height);
  expect(box.y + box.height).toBeGreaterThan(height - 60);
}

// AC-29: with more rows than fit, the wheel scrolls only the list: the bar and the header keep
// their places, the key hints stay at the bottom of the window, and the document never scrolls.
// A keyboard selection below the fold scrolls the list to it.
test("only the list's rows scroll", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 560 });
  for (let i = 1; i <= 40; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
  await open(page);
  await expect(listRows(page)).toHaveCount(40);
  const before = await tops(bar(page), header(page), hints(page));
  await hintsAtBottom(page);
  await expect(listRows(page).last()).not.toBeInViewport();

  await wheelDown(page, 400);
  expect(await tops(bar(page), header(page), hints(page))).toEqual(before);
  await hintsAtBottom(page);
  expect(await documentScrolls(page)).toBe(false);

  await region(page).evaluate((el) => el.scrollTo(0, 0));
  for (let i = 0; i < 38; i++) await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveText("Task 38");
  await expect(selectedRow(page)).toBeInViewport({ ratio: 1 });
  expect(await tops(bar(page), header(page), hints(page))).toEqual(before);
  expect(await documentScrolls(page)).toBe(false);
});

// AC-29: a short list has its key hints right below its last row, not at the window's bottom.
test("a short list has its key hints right below the last row", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 720 });
  await seedTask(page, "One", TUE);
  await seedTask(page, "Two", TUE);
  await seedTask(page, "Three", TUE);
  await open(page);
  await expect(listRows(page)).toHaveCount(3);
  const last = (await listRows(page).last().boundingBox())!;
  const footer = (await hints(page).boundingBox())!;
  expect(footer.y).toBeGreaterThan(last.y + last.height);
  expect(footer.y - (last.y + last.height)).toBeLessThan(40);
  expect(footer.y + footer.height).toBeLessThan(page.viewportSize()!.height - 200);
  expect(await documentScrolls(page)).toBe(false);
});

// AC-29: in the week, each column scrolls on its own under its heading: scrolling the busy focus
// column leaves the other days' rows where they are, and the bar, the header, the headings and
// the key hints stay put. A keyboard selection below the fold scrolls its own column.
test("each week column scrolls on its own", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 560 });
  for (let i = 1; i <= 30; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
  for (let i = 1; i <= 20; i++) await seedTask(page, `Thu ${String(i).padStart(2, "0")}`, THU);
  await open(page);
  await page.keyboard.press("w");
  await expect(cellRows(page, TUE)).toHaveCount(30);
  const heading = (day: string) => cell(page, day).getByRole("button", { name: longDay(day) });
  const fixed = [bar(page), header(page), heading(TUE), heading(THU), heading(SUN), hints(page)];
  const before = await tops(...fixed);
  const rows = await tops(cellRow(page, TUE, "Task 10"), cellRow(page, THU, "Thu 10"));
  await hintsAtBottom(page);

  await wheelDown(page, 200, columnRegion(page, TUE));
  const moved = await columnRegion(page, TUE).evaluate((el) => el.scrollTop);
  expect(await tops(...fixed)).toEqual(before);
  expect(await tops(cellRow(page, TUE, "Task 10"), cellRow(page, THU, "Thu 10"))).toEqual([
    rows[0] - moved,
    rows[1],
  ]);
  expect(await columnRegion(page, THU).evaluate((el) => el.scrollTop)).toBe(0);
  await hintsAtBottom(page);
  expect(await documentScrolls(page)).toBe(false);

  // A keyboard selection below the fold scrolls its own column, not the others.
  await columnRegion(page, TUE).evaluate((el) => el.scrollTo(0, 0));
  for (let i = 0; i < 29; i++) await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveText("Task 30");
  await expect(selectedRow(page)).toBeInViewport({ ratio: 1 });
  expect(await columnRegion(page, TUE).evaluate((el) => el.scrollTop)).toBeGreaterThan(0);
  expect(await columnRegion(page, THU).evaluate((el) => el.scrollTop)).toBe(0);
  await expect(cellRow(page, THU, "Thu 01")).toBeInViewport();
  expect(await tops(...fixed)).toEqual(before);
});

// AC-29: in the month, the weeks scroll under the bar, the header and the weekday row; the key
// hints stay at the bottom, and "+N more" on a low week comes into view by keyboard.
test("only the month's weeks scroll", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 480 });
  const last = "2026-12-31";
  for (let i = 1; i <= 6; i++) await seedTask(page, `Late ${i}`, last);
  for (let i = 1; i <= 4; i++) await seedTask(page, `Early ${i}`, TUE);
  await open(page);
  await page.keyboard.press("m");
  await expect(cellRows(page, TUE)).toHaveCount(4);
  const weekday = page.locator(".weekday").first();
  const fixed = [bar(page), header(page), weekday, hints(page)];
  const before = await tops(...fixed);
  await hintsAtBottom(page);
  await expect(cell(page, last)).not.toBeInViewport();

  await wheelDown(page, 300);
  expect(await tops(...fixed)).toEqual(before);
  await hintsAtBottom(page);
  expect(await documentScrolls(page)).toBe(false);

  // Selecting a low week's day and stepping to its "+N more" brings them into view.
  await region(page).evaluate((el) => el.scrollTo(0, 0));
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowRight");
  await expect(cell(page, last)).toHaveClass(/\bselected\b/);
  for (let i = 0; i < 4; i++) await page.keyboard.press("j");
  const more = cell(page, last).getByRole("button", { name: "+2 more" });
  await expect(more).toBeInViewport({ ratio: 1 });
  await page.keyboard.press("Enter");
  await expect(cellRows(page, last)).toHaveCount(6);
  await expect(cell(page, last).getByRole("button", { name: "Show less" })).toBeInViewport({
    ratio: 1,
  });
  expect(await tops(...fixed)).toEqual(before);
});

// AC-29: in a scrolled month, a row the keyboard selects while moving up (⇧↑ to an earlier
// week, then k within the day) comes into view fully below the sticky weekday row.
test("a row selected upward in a scrolled month clears the weekday row", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 480 });
  const weds = [WED, plusDays(WED, 7), plusDays(WED, 14), plusDays(WED, 21), plusDays(WED, 28)];
  for (const day of weds) for (let i = 1; i <= 4; i++) await seedTask(page, `${day} ${i}`, day);
  await open(page);
  await page.keyboard.press("m");
  await expect(cellRows(page, WED)).toHaveCount(4);
  await region(page).evaluate((el) => el.scrollTo(0, el.scrollHeight));
  await cell(page, weds[4])
    .getByRole("button", { name: longDay(weds[4]) })
    .click();
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveText(`${weds[4]} 4`);
  const weekday = page.locator(".weekday").first();

  /** The selected row's top is at or below the weekday row's bottom. */
  async function clear() {
    const row = (await selectedRow(page).boundingBox())!;
    const names = (await weekday.boundingBox())!;
    expect(row.y).toBeGreaterThanOrEqual(names.y + names.height);
  }
  let scrolled = false;
  for (let week = 3; week >= 0; week--) {
    const from = await scrollTop(page);
    await page.keyboard.press("Shift+ArrowUp");
    await expect(cell(page, weds[week])).toHaveClass(/\bselected\b/);
    await expect(selectedRow(page)).toBeInViewport();
    await clear();
    if ((await scrollTop(page)) < from) scrolled = true;
    // Down to the day's last row and back up with k.
    for (let i = 0; i < 3; i++) await page.keyboard.press("j");
    for (let i = 0; i < 3; i++) await page.keyboard.press("k");
    await expect(selectedRow(page)).toHaveText(`${weds[week]} 1`);
    await clear();
  }
  expect(scrolled).toBe(true);
});

// AC-2: the Week and List tabs switch the view with one click and mark the current one.
test("the Week and List tabs switch the view", async ({ page }) => {
  await seedTask(page, "Plan sprint", TUE);
  await open(page);

  await tab(page, "Week view").click();
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "false");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "false");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  await expect(cellRows(page, TUE)).toHaveText(["Plan sprint"]);

  await tab(page, "List view").click();
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "false");
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await expect(listRows(page)).toHaveText(["Plan sprint"]);
});

// AC-2: the Month tab switches to the month with one click and marks it.
test("the Month tab switches to the month view", async ({ page }) => {
  await seedTask(page, "Plan sprint", TUE);
  await open(page);

  await tab(page, "Month view").click();
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "false");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "false");
  await expect.poll(() => cellDays(page)).toEqual(DECEMBER);
  await expect(cellRows(page, TUE)).toHaveText(["Plan sprint"]);

  await tab(page, "Week view").click();
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
});

/** Day D for AC-3: Wednesday 18 November 2026, outside the current week and month. */
const D = "2026-11-18";

/** Opens the list and steps back from today to D. */
async function openOnD(page: Page): Promise<void> {
  await seedTask(page, "Old errand", D);
  await open(page);
  for (let i = 0; i < 13; i++) await page.keyboard.press("ArrowLeft");
  await expect(page.getByRole("heading")).toContainText("Nov 18");
  await expect(listRows(page)).toHaveText(["Old errand"]);
}

// AC-3: from the list on D, the week shows D's week with D's cell selected, and the list comes
// back on D.
test("switching to the week keeps the focused day", async ({ page }) => {
  await openOnD(page);

  await page.keyboard.press("w");
  await expect.poll(() => cellDays(page)).toEqual(daysBetween("2026-11-16", "2026-11-22"));
  await expect(header(page)).toContainText("Nov 16 – 22, 2026");
  await expect(cell(page, D)).toHaveClass(/\bselected\b/);
  await expect(page.locator("[data-day].selected")).toHaveCount(1);
  await expect(cellRows(page, D)).toHaveText(["Old errand"]);

  await page.keyboard.press("Shift+L");
  await expect(page.getByRole("heading")).toContainText("Nov 18");
  await expect(listRows(page)).toHaveText(["Old errand"]);
});

// AC-3: list on D → week → month → list: D's week, then D's month, each with D's cell
// selected, then the list on D.
test("switching through every view keeps the focused day", async ({ page }) => {
  await openOnD(page);

  await page.keyboard.press("w");
  await expect(cell(page, D)).toHaveClass(/\bselected\b/);
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/November\s*2026/);
  // November 2026 starts on a Sunday and ends on a Monday: Monday 26 October to Sunday 6 December.
  await expect.poll(() => cellDays(page)).toEqual(daysBetween("2026-10-26", SUN));
  await expect(cell(page, D)).toHaveClass(/\bselected\b/);
  await expect(page.locator("[data-day].selected")).toHaveCount(1);
  await expect(cellRows(page, D)).toHaveText(["Old errand"]);

  await page.keyboard.press("Shift+L");
  await expect(page.getByRole("heading")).toContainText("Nov 18");
  await expect(listRows(page)).toHaveText(["Old errand"]);
});

// AC-4: L, w and m typed in a title edit or in the filter go into the text; the view stays.
test("view keys are typed into text fields", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  await listRows(page).getByText("Buy milk").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" Lwm");
  await expect(title).toHaveValue("Buy milk Lwm");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("heading")).toHaveText("Tue, Dec 1");
  await title.press("Escape");

  // In week view, typed in the filter.
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await bar(page).focus();
  await page.keyboard.type("/mLw");
  await expect(bar(page)).toHaveValue("mLw"); // "/" is the filter command, not text
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
});

// AC-5: the last view is remembered: after a restart the app opens in month view, on today's
// month, even if another month was shown.
test("the last view is remembered across launches", async ({ page }) => {
  await open(page);
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toContainText(/December\s*2026/);
  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/January\s*2027/);

  await page.reload();
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expect(header(page)).toContainText(/December\s*2026/);
});

/** Seeds Wednesday's W3, W1, W2 (in that order), Thursday's T1, T2 and Saturday's S1. */
async function seedWeek(page: Page): Promise<void> {
  const w1 = await seedTask(page, "W1", WED);
  await seedTask(page, "W2", WED);
  const w3 = await seedTask(page, "W3", WED);
  await rpc(page, "MoveTask", { clientId: SEED, taskId: w3, beforeTaskId: w1 });
  await seedTask(page, "T1", THU);
  await seedTask(page, "T2", THU);
  await seedTask(page, "S1", SAT);
}

// AC-7: each week cell lists exactly its day's tasks, in the list's order for that day.
test("week cells show each day's tasks in order", async ({ page }) => {
  await seedWeek(page);
  await open(page);

  await page.keyboard.press("w");
  await expect(cellRows(page, WED)).toHaveText(["W3", "W1", "W2"]);
  await expect(cellRows(page, THU)).toHaveText(["T1", "T2"]);
  await expect(cellRows(page, SAT)).toHaveText(["S1"]);
  for (const day of [MON, TUE, FRI, SUN]) await expect(cellRows(page, day)).toHaveCount(0);

  // The list for Wednesday and Thursday reads the same.
  await page.keyboard.press("Shift+L");
  await page.keyboard.press("ArrowRight");
  await expect(listRows(page)).toHaveText(["W3", "W1", "W2"]);
  await page.keyboard.press("ArrowRight");
  await expect(listRows(page)).toHaveText(["T1", "T2"]);
});

// AC-7: each month cell lists exactly its day's tasks, in the same order.
test("month cells show each day's tasks in order", async ({ page }) => {
  await seedWeek(page);
  await open(page);

  await page.keyboard.press("m");
  await expect(cellRows(page, WED)).toHaveText(["W3", "W1", "W2"]);
  await expect(cellRows(page, THU)).toHaveText(["T1", "T2"]);
  await expect(cellRows(page, SAT)).toHaveText(["S1"]);
  for (const day of [MON, TUE, FRI, SUN]) await expect(cellRows(page, day)).toHaveCount(0);
});

// AC-8: an unfinished task from Monday shows in Monday's cell and, with the carried glyph, in
// today's; a task completed today shows in today's cell.
test("carried-over tasks show in their day and in today's cell", async ({ page }) => {
  await seedTask(page, "Carried", MON);
  const done = await seedTask(page, "Finished", MON);
  await seedComplete(page, done); // completed on C = today
  await seedTask(page, "Today's", TUE);
  await open(page);

  await page.keyboard.press("w");
  await page.keyboard.press("h"); // completed tasks only show with show completed on
  await expect(cellRow(page, MON, "Carried")).toHaveCount(1);
  await expect(
    cellRow(page, MON, "Carried").getByRole("img", { name: "Carried over" }),
  ).toHaveCount(0);
  await expect(cellRow(page, TUE, "Carried")).toHaveCount(1);
  await expect(
    cellRow(page, TUE, "Carried").getByRole("img", { name: "Carried over" }),
  ).toBeVisible();
  await expect(cellRow(page, TUE, "Finished")).toHaveCount(1);
  await expect(
    cellRow(page, TUE, "Finished").getByRole("checkbox", { name: "Done" }),
  ).toBeChecked();
  await expect(cellRow(page, TUE, "Today's")).toHaveCount(1);
  // As in the list of today.
  await page.keyboard.press("Shift+L");
  await expect(listRows(page).filter({ hasText: "Carried" })).toHaveCount(1);
  await expect(listRows(page).filter({ hasText: "Finished" })).toHaveCount(1);
});

// AC-9: December 2026 starts on a Tuesday: the first row starts with Monday 30 November, quieter,
// and its task is shown and usable.
test("neighbouring-month days are shown quieter and usable", async ({ page }) => {
  await seedTask(page, "November task", MON);
  await open(page);

  await page.keyboard.press("m");
  const days = await cellDays(page);
  expect(days[0]).toBe(MON);
  await expect(cell(page, MON)).toHaveClass(/\boutside\b/);
  await expect(cell(page, "2027-01-03")).toHaveClass(/\boutside\b/);
  await expect(cell(page, TUE)).not.toHaveClass(/\boutside\b/);
  await expect(cell(page, "2026-12-31")).not.toHaveClass(/\boutside\b/);
  const shade = (day: string, n: string) =>
    cell(page, day)
      .getByText(n, { exact: true })
      .evaluate((e) => getComputedStyle(e).color);
  await expect.poll(async () => (await shade(MON, "30")) !== (await shade(WED, "2"))).toBe(true);

  // Usable: its check starts the task.
  const check = cellRow(page, MON, "November task").getByRole("checkbox", { name: "Done" });
  await check.click();
  await expect(check).toHaveAttribute("aria-checked", "mixed");
});

// AC-10: a day with more rows than a month cell shows ends with "+N more"; clicking it (or
// Enter) shows all of that week's tasks in place, and clicking again (or Esc) collapses it.
test("month overflow expands its week in place", async ({ page }) => {
  for (let i = 1; i <= 6; i++) await seedTask(page, `T${i}`, THU);
  for (let i = 1; i <= 5; i++) await seedTask(page, `F${i}`, FRI);
  await open(page);

  await page.keyboard.press("m");
  const more = cell(page, THU).locator("button[aria-expanded]");
  const fridayMore = cell(page, FRI).locator("button[aria-expanded]");
  await expect(cellRows(page, THU)).toHaveText(["T1", "T2", "T3", "T4"]);
  await expect(more).toHaveText("+2 more");
  await expect(more).toHaveAttribute("aria-expanded", "false");
  await expect(cellRows(page, FRI)).toHaveText(["F1", "F2", "F3", "F4"]);
  await expect(fridayMore).toHaveText("+1 more");

  // A click expands the whole week row: Thursday and Friday show every task.
  await more.click();
  await expect(more).toHaveAttribute("aria-expanded", "true");
  await expect(cellRows(page, THU)).toHaveText(["T1", "T2", "T3", "T4", "T5", "T6"]);
  await expect(cellRows(page, FRI)).toHaveText(["F1", "F2", "F3", "F4", "F5"]);
  await more.click();
  await expect(more).toHaveAttribute("aria-expanded", "false");
  await expect(cellRows(page, THU)).toHaveText(["T1", "T2", "T3", "T4"]);
  await expect(cellRows(page, FRI)).toHaveText(["F1", "F2", "F3", "F4"]);

  // Enter expands, Esc collapses.
  await more.focus();
  await page.keyboard.press("Enter");
  await expect(cellRows(page, THU)).toHaveCount(6);
  await page.keyboard.press("Escape");
  await expect(cellRows(page, THU)).toHaveCount(4);
  await expect(more).toHaveText("+2 more");
});

// AC-11: in week view, → → ← shows the next week with its tasks at once, even while the core is
// slow, and t returns to the week containing today.
test("arrows step weeks with their tasks shown at once", async ({ page }) => {
  const snapshots = inflight(page, "GetSnapshot");
  await seedTask(page, "Next Tuesday", "2026-12-08");
  await seedTask(page, "Following Tuesday", "2026-12-15");
  await open(page);
  await page.keyboard.press("w");
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await loaded(page, snapshots);
  await setDelay(page, 3000); // a fetch made at the step would show late

  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await expect(cellRows(page, "2026-12-08")).toHaveText(["Next Tuesday"], { timeout: 1000 });
  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText("Dec 14 – 20, 2026");
  await expect(cellRows(page, "2026-12-15")).toHaveText(["Following Tuesday"], { timeout: 1000 });
  await page.keyboard.press("ArrowLeft");
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await expect.poll(() => cellDays(page)).toEqual(daysBetween("2026-12-07", "2026-12-13"));
  await expect(cellRows(page, "2026-12-08")).toHaveText(["Next Tuesday"], { timeout: 1000 });
  await expect(page.getByRole("button", { name: "Next week" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Previous week" })).toBeVisible();

  await page.keyboard.press("t");
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  await expect(page.getByRole("button", { name: "Today", exact: true })).toHaveCount(0);

  // The header's › steps too, and its Today control comes back to this week.
  await page.getByRole("button", { name: "Next week" }).click();
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await page.getByRole("button", { name: "Today", exact: true }).click();
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
});

// AC-11: in month view, → → ← steps one month each with its tasks shown at once, and t returns
// to the month containing today.
test("arrows step months with their tasks shown at once", async ({ page }) => {
  const snapshots = inflight(page, "GetSnapshot");
  await seedTask(page, "January task", "2027-01-15");
  await seedTask(page, "February task", "2027-02-10");
  await open(page);
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/December\s*2026/);
  await loaded(page, snapshots);
  await setDelay(page, 3000);

  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/January\s*2027/);
  await expect(cellRows(page, "2027-01-15")).toHaveText(["January task"], { timeout: 1000 });
  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/February\s*2027/);
  await expect(cellRows(page, "2027-02-10")).toHaveText(["February task"], { timeout: 1000 });
  await page.keyboard.press("ArrowLeft");
  await expect(header(page)).toContainText(/January\s*2027/);
  await expect(cellRows(page, "2027-01-15")).toHaveText(["January task"], { timeout: 1000 });
  await expect(page.getByRole("button", { name: "Next month" })).toBeVisible();

  await page.keyboard.press("t");
  await expect(header(page)).toContainText(/December\s*2026/);
  await expect.poll(() => cellDays(page)).toEqual(DECEMBER);
});

// AC-12: tasks two months before and after today, outside the initial load, are already there
// when the month view steps to them, even with the core slowed down at the step.
test("neighbouring months are loaded ahead", async ({ page }) => {
  const snapshots = inflight(page, "GetSnapshot");
  await seedTask(page, "October task", "2026-10-01");
  await seedTask(page, "February task", "2027-02-01");
  await open(page);
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/December\s*2026/);

  // Back: November, then October.
  await loaded(page, snapshots);
  await page.keyboard.press("ArrowLeft");
  await expect(header(page)).toContainText(/November\s*2026/);
  await loaded(page, snapshots);
  await setDelay(page, 5000);
  await page.keyboard.press("ArrowLeft");
  await expect(header(page)).toContainText(/October\s*2026/);
  await expect(cellRows(page, "2026-10-01")).toHaveText(["October task"], { timeout: 1000 });

  // Forward: January, then February.
  await setDelay(page, 0);
  await page.keyboard.press("t");
  await expect(header(page)).toContainText(/December\s*2026/);
  await loaded(page, snapshots);
  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/January\s*2027/);
  await loaded(page, snapshots);
  await setDelay(page, 5000);
  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/February\s*2027/);
  await expect(cellRows(page, "2027-02-01")).toHaveText(["February task"], { timeout: 1000 });
});

// AC-13: → in the month view focused on January 31 shows February with its last day selected.
test("a month step clamps the day to the shorter month", async ({ page }) => {
  await setNow(page, "2027-01-31T09:00:00+01:00");
  await open(page);
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/January\s*2027/);
  await expect(cell(page, "2027-01-31")).toHaveClass(/\bselected\b/);

  await page.keyboard.press("ArrowRight");
  await expect(header(page)).toContainText(/February\s*2027/);
  await expect(cell(page, "2027-02-28")).toHaveClass(/\bselected\b/);
  await expect(page.locator("[data-day].selected")).toHaveCount(1);
});

// AC-14: j/k move through Monday's rows and stop at the ends, Shift+→ selects Tuesday's first
// row, Shift+↓ does nothing in week view and selects the day a week later in month view, and
// Shift+→ past Sunday moves one week.
test("grid keys move the selection through rows and days", async ({ page }) => {
  const [mon, tue] = ["2026-12-07", "2026-12-08"]; // next week: nothing carried over
  for (const t of ["M1", "M2", "M3"]) await seedTask(page, t, mon);
  for (const t of ["T1", "T2"]) await seedTask(page, t, tue);
  await seedTask(page, "Later", "2026-12-15");
  await open(page);
  await page.keyboard.press("w");
  await page.keyboard.press("ArrowRight"); // the week of 7 December, focused on Tuesday 8
  await expect(cell(page, tue)).toHaveClass(/\bselected\b/);
  await expect(selectedRow(page)).toHaveText("T1");

  await page.keyboard.press("Shift+ArrowLeft");
  await expect(cell(page, mon)).toHaveClass(/\bselected\b/);
  await expect(selectedRow(page)).toHaveText("M1");
  for (const [key, want] of [
    ["j", "M2"],
    ["ArrowDown", "M3"],
    ["j", "M3"], // stops at the last row
    ["k", "M2"],
    ["ArrowUp", "M1"],
    ["k", "M1"], // stops at the first row
  ]) {
    await page.keyboard.press(key);
    await expect(selectedRow(page)).toHaveText(want);
    await expect(selectedRow(page)).toHaveCount(1);
    await expect(cell(page, mon)).toHaveClass(/\bselected\b/);
  }

  await page.keyboard.press("Shift+ArrowRight");
  await expect(cell(page, tue)).toHaveClass(/\bselected\b/);
  await expect(selectedRow(page)).toHaveText("T1");

  // Shift+↓ only moves a week in month view.
  await page.keyboard.press("Shift+ArrowDown");
  await expect(cell(page, tue)).toHaveClass(/\bselected\b/);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");

  await page.keyboard.press("m");
  await expect(cell(page, tue)).toHaveClass(/\bselected\b/);
  await page.keyboard.press("Shift+ArrowDown");
  await expect(cell(page, "2026-12-15")).toHaveClass(/\bselected\b/);
  await expect(selectedRow(page)).toHaveText("Later");
  await page.keyboard.press("Shift+ArrowUp");
  await expect(cell(page, tue)).toHaveClass(/\bselected\b/);

  // Shift+→ on Sunday selects the next Monday and moves the week once.
  await page.keyboard.press("w");
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  for (let i = 0; i < 5; i++) await page.keyboard.press("Shift+ArrowRight");
  await expect(cell(page, "2026-12-13")).toHaveClass(/\bselected\b/);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await page.keyboard.press("Shift+ArrowRight");
  await expect(header(page)).toContainText("Dec 14 – 20, 2026");
  await expect(cell(page, "2026-12-14")).toHaveClass(/\bselected\b/);
});

// AC-15: on a task selected in a week cell, p, an Enter edit and x each show in the cell at once
// and in the list for that day.
test("row actions work in a week cell", async ({ page }) => {
  await seedTask(page, "Write report", TUE);
  await seedTask(page, "Call mum", TUE);
  await open(page);
  await page.keyboard.press("h"); // keep the completed row in sight
  await page.keyboard.press("w");
  await expect(selectedRow(page)).toHaveText("Write report");
  const row = cellRows(page, TUE).first();

  await page.keyboard.press("p");
  await expect(row.getByRole("button", { name: /^Priority: / })).toHaveAccessibleName(
    "Priority: low",
  );

  await page.keyboard.press("Enter");
  const title = cell(page, TUE).getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" draft");
  await page.keyboard.press("Enter");
  await expect(cellRows(page, TUE).first()).toHaveText("Write report draft");
  await page.keyboard.press("Escape"); // leaves the line Enter opened, if any
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);

  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowLeft"); // reselects Tuesday's first row
  await expect(selectedRow(page)).toHaveText("Write report draft");
  await page.keyboard.press("x");
  await expect(row.getByRole("checkbox", { name: "Done" })).toBeChecked();

  await page.keyboard.press("Shift+L");
  const first = listRows(page).first();
  await expect(listRows(page)).toHaveText(["Write report draft", "Call mum"]);
  await expect(first.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(first.getByRole("button", { name: /^Priority: / })).toHaveAccessibleName(
    "Priority: low",
  );
});

// AC-16: a click on Thursday's empty area opens a line at its end; Enter adds the task at the end
// of Thursday and opens another line below; n on a selected day does the same.
test("tasks are added in a cell", async ({ page }) => {
  const adding = inflight(page, "AddTask");
  await seedTask(page, "Existing", THU);
  await open(page);
  await page.keyboard.press("w");
  await expect(cellRows(page, THU)).toHaveText(["Existing"]);

  const box = (await cell(page, THU).boundingBox())!;
  await page.mouse.click(box.x + box.width / 2, box.y + box.height - 12);
  const line = cell(page, THU).getByRole("textbox", { name: "New task" });
  await expect(line).toBeFocused();
  await page.keyboard.type("Book flights");
  await page.keyboard.press("Enter");
  await expect(cellRows(page, THU).filter({ hasText: /\S/ })).toHaveText([
    "Existing",
    "Book flights",
  ]);
  await expect(line).toBeFocused();
  await expect(line).toHaveValue("");
  await page.keyboard.press("Escape");
  await expect(line).toHaveCount(0);
  await expect.poll(adding).toBe(0);

  await page.reload(); // still the week view, focused on today
  await expect(cellRows(page, THU)).toHaveText(["Existing", "Book flights"]);
  await bar(page).blur();

  // n on Friday, selected from the keyboard; adds chain in order.
  for (let i = 0; i < 3; i++) await page.keyboard.press("Shift+ArrowRight");
  await expect(cell(page, FRI)).toHaveClass(/\bselected\b/);
  await page.keyboard.press("n");
  const friday = cell(page, FRI).getByRole("textbox", { name: "New task" });
  await expect(friday).toBeFocused();
  await page.keyboard.type("Pack");
  await page.keyboard.press("Enter");
  await page.keyboard.type("Charge camera");
  await page.keyboard.press("Enter");
  await expect(cellRows(page, FRI).filter({ hasText: /\S/ })).toHaveText(["Pack", "Charge camera"]);
  await page.keyboard.press("Escape");
  await expect(friday).toHaveCount(0);
  await expect.poll(adding).toBe(0);
  await page.reload();
  await expect(cellRows(page, FRI)).toHaveText(["Pack", "Charge camera"]);
});

// Every view's header counts its tasks by status, completed ones included whatever show
// completed is: the list its day, the week and month their period. The "N done" count is the
// show completed toggle.
test("the header counts open, in progress and done tasks in every view", async ({ page }) => {
  const done = await seedTask(page, "Done task", TUE);
  const started = await seedTask(page, "Started task", TUE);
  await seedTask(page, "Open task", TUE);
  await seedTask(page, "Wednesday task", WED);
  await seedTask(page, "Later task", "2026-12-20");
  await seedComplete(page, done);
  await rpc(page, "StartTask", { clientId: SEED, taskId: started });
  await open(page);
  const counts = header(page).locator(".count");
  const toggle = page.getByRole("button", { name: "Show completed" });

  await expect(counts).toHaveText(/^1 open\s·\s1 in progress\s·\s1 done$/);
  await page.keyboard.press("w");
  await expect(counts).toHaveText(/^2 open\s·\s1 in progress\s·\s1 done$/);
  await page.keyboard.press("m");
  await expect(counts).toHaveText(/^3 open\s·\s1 in progress\s·\s1 done$/);

  await expect(toggle).toHaveAccessibleName("Show completed (1 done)");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(cellRow(page, TUE, "Done task")).toBeVisible();
  await expect(counts).toHaveText(/^3 open\s·\s1 in progress\s·\s1 done$/);
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(cellRow(page, TUE, "Done task")).toHaveCount(0);
});

// AC-26: h in week view shows completed tasks dimmed in place, in week, month and list alike,
// and hiding them hides them in each; a task completed in a cell with the setting off stays for
// the grace period, then hides.
test("show completed applies to every view", async ({ page }) => {
  const done = await seedTask(page, "Done task", TUE);
  await seedTask(page, "Open task", TUE);
  await seedTask(page, "Wednesday task", WED);
  await seedComplete(page, done);
  await open(page);
  const toggle = page.getByRole("button", { name: "Show completed" });
  await page.keyboard.press("w");
  await expect(cellRows(page, TUE)).toHaveText(["Open task"]);

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await expect(cellRows(page, TUE)).toHaveText(["Done task", "Open task"]);
  await expect(cellRow(page, TUE, "Done task").getByRole("checkbox")).toBeChecked();
  await expect
    .poll(() => greyed(cellRow(page, TUE, "Done task").getByText("Done task")))
    .toBe(true);
  await page.keyboard.press("m");
  await expect(cellRows(page, TUE)).toHaveText(["Done task", "Open task"]);
  await expect
    .poll(() => greyed(cellRow(page, TUE, "Done task").getByText("Done task")))
    .toBe(true);
  await page.keyboard.press("Shift+L");
  await expect(listRows(page)).toHaveText(["Done task", "Open task"]);

  await page.keyboard.press("h");
  await expect(toggle).toHaveAttribute("aria-pressed", "false");
  await expect(listRows(page)).toHaveText(["Open task"]);
  await page.keyboard.press("w");
  await expect(cellRows(page, TUE)).toHaveText(["Open task"]);
  await expect(cellRows(page, WED)).toHaveText(["Wednesday task"]);
  await page.keyboard.press("m");
  await expect(cellRows(page, TUE)).toHaveText(["Open task"]);

  // Completed in a cell with the setting off: visible for the grace period, then hidden.
  await page.keyboard.press("w");
  await expect(selectedRow(page)).toHaveText("Open task");
  await page.keyboard.press("x");
  await expect(cellRow(page, TUE, "Open task").getByRole("checkbox")).toBeChecked();
  await expect(cellRow(page, TUE, "Open task")).toHaveCount(1); // dimmed, still in the cell
  await page.clock.runFor(1000); // well past the grace period
  await expect(cellRows(page, TUE)).toHaveCount(0);
});

// AC-27: /milk in week view shows only "buy milk" in week, month and list (on Monday), with
// Wednesday's cell empty; "+N more" counts only matches; clearing the filter brings all back.
test("the filter applies to every view", async ({ page }) => {
  const [mon, wed, thu] = ["2026-12-07", "2026-12-09", "2026-12-10"]; // nothing carried over
  await seedTask(page, "buy milk", mon);
  await seedTask(page, "write report", wed);
  for (const t of ["oat milk 1", "bread", "oat milk 2", "eggs", "oat milk 3", "oat milk 4"]) {
    await seedTask(page, t, thu);
  }
  await seedTask(page, "oat milk 5", thu);
  await open(page);
  await page.keyboard.press("w");
  await page.keyboard.press("ArrowRight"); // the week of 7 December, focused on Tuesday 8
  await page.keyboard.press("Shift+ArrowLeft"); // Monday 7

  await page.keyboard.press("/");
  await expect(bar(page)).toBeFocused();
  await page.keyboard.type("milk");
  await expect(cellRows(page, mon)).toHaveText(["buy milk"]);
  await expect(cellRows(page, wed)).toHaveCount(0);
  await expect(cellRows(page, thu)).toHaveText([
    "oat milk 1",
    "oat milk 2",
    "oat milk 3",
    "oat milk 4",
    "oat milk 5",
  ]);
  await expect.poll(() => cellDays(page)).toEqual(daysBetween(mon, plusDays(mon, 6)));
  await bar(page).blur();

  await page.keyboard.press("m");
  await expect(bar(page)).toHaveValue("milk");
  await expect(cellRows(page, mon)).toHaveText(["buy milk"]);
  await expect(cellRows(page, wed)).toHaveCount(0);
  await expect(cellRows(page, thu)).toHaveCount(4);
  await expect(cell(page, thu).locator("button[aria-expanded]")).toHaveText("+1 more");

  await page.keyboard.press("Shift+L");
  await expect(page.getByRole("heading")).toContainText("Dec 7");
  await expect(listRows(page)).toHaveText(["buy milk"]);
  await expect(bar(page)).toHaveValue("milk");

  // Clearing it brings every task back, in every view.
  await bar(page).focus();
  await page.keyboard.press("Escape");
  await expect(bar(page)).toHaveValue("");
  await expect(listRows(page)).toHaveText(["buy milk"]);
  await bar(page).blur();
  await page.keyboard.press("m");
  await expect(cellRows(page, wed)).toHaveText(["write report"]);
  await expect(cell(page, thu).locator("button[aria-expanded]")).toHaveText("+3 more");
  await page.keyboard.press("w");
  await expect(cellRows(page, wed)).toHaveText(["write report"]);
  await expect(cellRows(page, thu)).toHaveCount(7);
});

// AC-27: in week and month the filter's count is the period's matching tasks, each once: a
// carried-over task shown twice counts once, rows under a month cell's cap count, and the count
// holds on a day with no match, where Enter has no row to go to.
test("the filter count covers the whole period", async ({ page }) => {
  const [wed, thu] = ["2026-12-09", "2026-12-10"];
  await seedTask(page, "old milk", MON); // carried over: in Monday's cell and in today's
  for (let i = 1; i <= 6; i++) await seedTask(page, `oat milk ${i}`, thu);
  await seedTask(page, "bread", wed);
  await open(page);
  await page.keyboard.press("m");

  await page.keyboard.press("/");
  await page.keyboard.type("milk");
  await expect(page.getByText("7 matching “milk”")).toBeVisible();
  await bar(page).blur();

  // Thursday 10 has more matches than its cap: the count is still the month's.
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowRight");
  await expect(cellRows(page, thu)).toHaveCount(4);
  await expect(cell(page, thu).getByRole("button", { name: "+2 more" })).toBeVisible();
  await expect(page.getByText("7 matching “milk”")).toBeVisible();

  // Wednesday 9 has no match, other days do.
  await page.keyboard.press("Shift+ArrowLeft");
  await expect(cell(page, wed)).toHaveClass(/selected/);
  await expect(page.getByText("7 matching “milk”")).toBeVisible();
  await bar(page).focus();
  await page.keyboard.press("Enter");
  await expect(bar(page)).toBeFocused();
  await expect(selectedRow(page)).toHaveCount(0);
  await bar(page).blur();

  // The week of 7 December: Thursday's six, nothing carried over into it.
  await page.keyboard.press("w");
  await expect(page.getByText("6 matching “milk”")).toBeVisible();
});

// AC-11: an empty week shows seven empty cells, with no empty-state message in any cell.
test("an empty week shows empty cells without messages", async ({ page }) => {
  await open(page);
  await page.keyboard.press("w");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  for (const day of WEEK) await expect(cellRows(page, day)).toHaveCount(0);
  await expect(page.getByText(/Nothing planned/)).toHaveCount(0);
});

// AC-4: switching the view while a title is being edited saves the edit, as a blur would, then
// switches (the switch is the header tab: keys typed in the field go into the text).
test("a view switch during an edit saves the edit", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);
  await listRows(page).getByText("Buy milk").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await title.fill("Buy oat milk");
  const saved = page.waitForResponse((r) => r.url().endsWith("/UpdateTask") && r.ok());

  await tab(page, "Week view").click();
  await saved;
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expect(cellRows(page, TUE)).toHaveText(["Buy oat milk"]);
  await page.reload();
  await expect(cellRows(page, TUE)).toHaveText(["Buy oat milk"]);
});

// AC-21: a move made by another client shows at once in the week and the month views.
test("another client's move shows in every view", async ({ page }) => {
  const id = await seedTask(page, "Remote", MON);
  await open(page);
  await page.keyboard.press("w");
  await expect(cellRows(page, MON)).toHaveText(["Remote"]);

  await rpc(page, "MoveTask", { clientId: SEED, taskId: id, day: pbDate(FRI) });
  await expect(cellRows(page, FRI)).toHaveText(["Remote"]);
  await expect(cellRows(page, MON)).toHaveCount(0);
  await expect(cellRow(page, TUE, "Remote")).toHaveCount(0);
  await page.keyboard.press("m");
  await expect(cellRows(page, FRI)).toHaveText(["Remote"]);
  await expect(cellRows(page, MON)).toHaveCount(0);
});

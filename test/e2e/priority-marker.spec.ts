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

// Priority marker (priority-marker AC-1..AC-13): the priority dot sits in a fixed slot right
// after the checkbox on every row of the list, the week and the month, rows without a priority
// always show a faint empty ring there, and the header shows a per-priority counter of the open
// tasks the view shows.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - every row (full and compact, selected or not) has one button "Priority: none|low|medium|high"
//   unless its title is being edited; the title is the row's `.title` element (an `input.title`
//   while editing);
// - the empty ring of a row without a priority is an SVG `circle` with no fill and a stroke;
// - the counter is the group "Open tasks by priority" in the header, with one image per level
//   carrying `data-priority="high|medium|low"`, named such as "2 high priority open tasks", and
//   the number as its text; it renders nothing when all three counts are 0.
import type { Locator, Page } from "@playwright/test";
import {
  cell,
  cellRow,
  cellRows,
  FRI,
  listRows,
  MON,
  open,
  selectedRow,
  THU,
  TUE,
  WED,
} from "./calendar";
import {
  addTasks,
  expect,
  rpc,
  SEED,
  seedComplete,
  seedLink,
  seedSubtask,
  seedTask,
  selectRow,
  setDelay,
  settled,
  test,
} from "./fixtures";

type Level = "none" | "low" | "medium" | "high";
type Counts = { high: number; medium: number; low: number };

const PRIORITY: Record<Level, string> = {
  none: "PRIORITY_UNSPECIFIED",
  low: "PRIORITY_LOW",
  medium: "PRIORITY_MEDIUM",
  high: "PRIORITY_HIGH",
};

/** Sets a task's priority through the API. */
async function seedPriority(page: Page, id: string, level: Level): Promise<void> {
  await rpc(page, "SetPriority", { clientId: SEED, taskId: id, priority: PRIORITY[level] });
}

/** Adds a task through the API on `day` with `level`, and returns its ID. */
async function seedWith(page: Page, title: string, level: Level, day?: string): Promise<string> {
  const id = await seedTask(page, title, day);
  if (level !== "none") await seedPriority(page, id, level);
  return id;
}

/** Marks a task in progress through the API. */
async function seedStart(page: Page, id: string): Promise<void> {
  await rpc(page, "StartTask", { clientId: SEED, taskId: id });
}

/** Gives a task notes through the API. */
async function seedNotesOn(page: Page, id: string, notes: string): Promise<void> {
  await rpc(page, "UpdateTask", { clientId: SEED, task: { id, notes }, updateMask: "notes" });
}

/** A title long enough to be truncated with an ellipsis in any view. */
function longTitle(tag: string): string {
  return `Truncated ${tag} ` + "a title that goes on and on well past the edge ".repeat(8);
}

/**
 * Seeds four rows on `day` (suffixed by `tag` so titles stay unique): a short high one, a long
 * medium one in progress, a truncated low one and one without a priority that has notes.
 */
async function seedVariety(page: Page, day: string, tag: string): Promise<void> {
  await seedWith(page, `Ship ${tag}`, "high", day);
  const doing = await seedWith(
    page,
    `Prepare the quarterly planning document for the whole team ${tag}`,
    "medium",
    day,
  );
  await seedStart(page, doing);
  await seedWith(page, longTitle(tag), "low", day);
  const notes = await seedWith(page, `Call mum ${tag}`, "none", day);
  await seedNotesOn(page, notes, "Ask about Sunday");
}

/** The priority dot (or empty ring) of `row`. */
function dot(row: Locator): Locator {
  return row.getByRole("button", { name: /^Priority: / });
}

/** Moves the mouse off every row, so nothing is hovered. */
async function away(page: Page): Promise<void> {
  await page.mouse.move(1, 1);
}

/** The horizontal centre of every row's dot, in order; every row must have one. */
async function dotCentres(rows: Locator): Promise<number[]> {
  const n = await rows.count();
  const out: number[] = [];
  for (let i = 0; i < n; i++) {
    const d = dot(rows.nth(i));
    await expect(d, `row ${i} has a priority dot or empty ring`).toHaveCount(1, { timeout: 2000 });
    const box = (await d.boundingBox())!;
    out.push(box.x + box.width / 2);
  }
  return out;
}

/** The left edge of every row's title, in order. */
async function titleLefts(rows: Locator): Promise<number[]> {
  const n = await rows.count();
  const out: number[] = [];
  for (let i = 0; i < n; i++) {
    const box = (await rows.nth(i).locator(".title").first().boundingBox())!;
    out.push(box.x);
  }
  return out;
}

/**
 * Whether the row's title doesn't fit on one line: it is cut off (truncated with an ellipsis) or
 * wraps onto more lines.
 */
async function overflows(row: Locator): Promise<boolean> {
  return row
    .locator(".title")
    .first()
    .evaluate((e) => {
      const line = parseFloat(getComputedStyle(e).lineHeight) || 20;
      return e.scrollWidth > e.clientWidth || e.clientHeight > 1.5 * line;
    });
}

/** Whether the row's title is cut off on one line (truncated). */
async function truncated(row: Locator): Promise<boolean> {
  return row
    .locator(".title")
    .first()
    .evaluate((e) => e.scrollWidth > e.clientWidth);
}

/** Asserts the values (at least two) are the same within 1 px. */
function aligned(xs: number[], what: string): void {
  expect(xs.length, `${what}: rows measured`).toBeGreaterThan(1);
  expect(
    Math.max(...xs) - Math.min(...xs),
    `${what}: spread of ${xs.join(", ")}`,
  ).toBeLessThanOrEqual(1);
}

/** The header's per-priority counter. */
function counter(page: Page): Locator {
  return page.locator("header").getByRole("group", { name: "Open tasks by priority" });
}

/** One level of the counter. */
function level(page: Page, l: keyof Counts): Locator {
  return counter(page).locator(`[data-priority="${l}"]`);
}

/** The accessible name of a counter level: "2 high priority open tasks". */
function levelName(n: number, l: keyof Counts): string {
  return `${n} ${l} priority open task${n === 1 ? "" : "s"}`;
}

/** Asserts the counter shows all three levels with these counts. */
async function expectCounts(page: Page, c: Counts, timeout?: number): Promise<void> {
  await expect(counter(page)).toBeVisible({ timeout });
  for (const l of ["high", "medium", "low"] as const) {
    await expect(level(page, l)).toHaveRole("img", { timeout });
    await expect(level(page, l)).toHaveAccessibleName(levelName(c[l], l), { timeout });
    await expect(level(page, l)).toHaveText(String(c[l]), { timeout });
  }
}

/** A colour as the browser's normalised `rgb(...)` string. */
async function normalise(page: Page, colour: string): Promise<string> {
  return page.evaluate((c) => {
    const probe = document.createElement("span");
    probe.style.color = c;
    document.body.append(probe);
    const out = getComputedStyle(probe).color;
    probe.remove();
    return out;
  }, colour);
}

/** The fill colour of a row's dot. */
async function dotColour(page: Page, d: Locator): Promise<string> {
  return normalise(page, await d.locator("circle").evaluate((c) => getComputedStyle(c).fill));
}

/** The colour of a counter level's dot (an SVG circle's fill, or the dot element's background). */
async function levelColour(page: Page, l: Locator): Promise<string> {
  const raw = await l.evaluate((el) => {
    const circle = el.querySelector("circle");
    if (circle) return getComputedStyle(circle).fill;
    const mark = el.firstElementChild ?? el;
    return getComputedStyle(mark).backgroundColor;
  });
  return normalise(page, raw);
}

// AC-1: in the day list, every row's dot (and the empty ring of rows without a priority) has the
// same horizontal centre, for short, long and truncated titles, and rows with the in-progress
// tag, the carried-over, blocked, linked and notes glyphs, selected or not.
test("AC-1: dots align in the day list", async ({ page }) => {
  await seedVariety(page, TUE, "today");
  await seedWith(page, "Old errand", "high", MON); // carried over into today
  const paint = await seedWith(page, "Paint the wall", "medium", TUE);
  const buy = await seedWith(page, "Buy paint", "none", TUE);
  await seedLink(page, paint, buy, "LINK_KIND_BLOCKED_BY");
  // Every other glyph at once: carried over, in progress, linked and notes.
  const all = await seedWith(page, "Everything at once", "low", MON);
  const passport = await seedWith(page, "Renew passport", "none", TUE);
  await seedStart(page, all);
  await seedNotesOn(page, all, "Lots to say");
  await seedLink(page, all, passport, "LINK_KIND_DEPENDS_ON");
  await open(page);

  const rows = listRows(page);
  await expect(rows).toHaveCount(9);
  // The rows show what the AC asks for.
  const row = (t: string) => rows.filter({ hasText: t });
  await expect(row("Prepare the quarterly")).toContainText("In progress");
  await expect(row("Old errand").getByRole("img", { name: "Carried over" })).toBeVisible();
  await expect(row("Paint the wall").getByRole("button", { name: /^Blocked by/ })).toBeVisible();
  await expect(row("Call mum today").getByRole("button", { name: "Show notes" })).toBeVisible();
  const everything = row("Everything at once");
  await expect(everything).toContainText("In progress");
  await expect(everything.getByRole("img", { name: "Carried over" })).toBeVisible();
  await expect(everything.getByRole("button", { name: "Linked" })).toBeVisible();
  await expect(everything.getByRole("button", { name: "Show notes" })).toBeVisible();
  // The list wraps a long title rather than truncating it: the longest one spans several lines.
  expect(await overflows(row("Truncated today")), "the longest title doesn't fit one line").toBe(
    true,
  );

  await away(page);
  await settled(page);
  aligned(await dotCentres(rows), "list, nothing selected");

  // Selected and hovered rows keep the same column.
  await selectRow(page, "Everything at once");
  await row("Call mum today").hover();
  await settled(page);
  aligned(await dotCentres(rows), "list, one row selected and one hovered");
});

// AC-2: in the week view, every row's dot has the same centre within the focused (wide) column
// and within each compact column (empty slots included), whether or not the row is selected.
test("AC-2: dots align in the week view", async ({ page }) => {
  await seedWith(page, "Old errand", "high", MON); // in Monday's cell and, carried, in today's
  await seedWith(page, "Monday loose end", "none", MON);
  await seedVariety(page, TUE, "tue");
  await seedVariety(page, WED, "wed");
  await seedVariety(page, THU, "thu");
  const paint = await seedWith(page, "Paint the wall", "medium", FRI);
  const buy = await seedWith(page, "Buy paint", "none", FRI);
  await seedLink(page, paint, buy, "LINK_KIND_BLOCKED_BY");
  await open(page);
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/); // today's column is the wide one
  expect(await truncated(cellRow(page, WED, "Truncated wed")), "a truncated title").toBe(true);

  const days = [MON, TUE, WED, THU, FRI];
  const measure = async (when: string) => {
    await away(page);
    await settled(page);
    for (const day of days) aligned(await dotCentres(cellRows(page, day)), `week ${day}, ${when}`);
  };
  await measure("today focused");

  // A row selected in the wide column.
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveCount(1);
  await measure("a row selected in today's column");

  // The focus moves to Wednesday: Tuesday becomes a compact column, Wednesday the wide one.
  await page.keyboard.press("Shift+ArrowRight");
  await expect(cell(page, WED)).toHaveClass(/\bselected\b/);
  await measure("Wednesday focused");
});

// AC-3: in the month view, within each cell every row's dot (or empty slot) has the same centre,
// selected or not.
test("AC-3: dots align in the month view", async ({ page }) => {
  await seedVariety(page, TUE, "tue");
  await seedVariety(page, "2026-12-09", "wed9");
  await seedVariety(page, "2026-12-17", "thu17");
  await open(page);
  await page.keyboard.press("m");
  await expect(cell(page, "2026-12-17")).toBeVisible();
  expect(await truncated(cellRow(page, TUE, "Truncated tue")), "a truncated title").toBe(true);

  const days = [TUE, "2026-12-09", "2026-12-17"];
  const measure = async (when: string) => {
    await away(page);
    await settled(page);
    for (const day of days) aligned(await dotCentres(cellRows(page, day)), `month ${day}, ${when}`);
  };
  await measure("nothing selected");

  // A selected compact row shows its glyphs after the title; the dot stays in its column.
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveCount(1);
  await measure("a row selected");
  await page.keyboard.press("j");
  await page.keyboard.press("j"); // the in-progress or notes row, with its glyphs
  await measure("another row selected");
});

// AC-4: rows with and without a priority start their titles at the same horizontal position, in
// the list, in a week column and in a month cell.
test("AC-4: titles line up regardless of priority", async ({ page }) => {
  await seedVariety(page, TUE, "tue");
  await seedWith(page, "No priority here", "none", TUE);
  await seedVariety(page, WED, "wed");
  await seedWith(page, "Nothing either", "none", WED);
  await open(page);

  await away(page);
  await settled(page);
  aligned(await titleLefts(listRows(page)), "list titles");

  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await away(page);
  await settled(page);
  aligned(await titleLefts(cellRows(page, TUE)), "week wide column titles");
  aligned(await titleLefts(cellRows(page, WED)), "week compact column titles");

  await page.keyboard.press("m");
  await away(page);
  await settled(page);
  aligned(await titleLefts(cellRows(page, TUE)), "month cell titles (Tuesday)");
  aligned(await titleLefts(cellRows(page, WED)), "month cell titles (Wednesday)");
});

/** How opaque the element is drawn: its opacity times its ancestors'. */
async function shownOpacity(el: Locator): Promise<number> {
  return el.evaluate((e) => {
    let o = 1;
    for (let n: Element | null = e; n; n = n.parentElement)
      o *= Number(getComputedStyle(n).opacity);
    return o;
  });
}

/** Asserts `ring` is a visible faint outline: shown, not transparent, stroked, with no fill. */
async function expectEmptyRing(ring: Locator, where: string): Promise<void> {
  await expect(ring, where).toHaveCount(1, { timeout: 2000 });
  await expect(ring, where).toHaveAccessibleName("Priority: none");
  await expect(ring, where).toBeVisible();
  const opacity = await shownOpacity(ring.locator("circle"));
  expect(opacity, `${where}: opacity`).toBeGreaterThan(0);
  const circle = ring.locator("circle");
  const style = await circle.evaluate((c) => {
    const s = getComputedStyle(c);
    return { fill: s.fill, stroke: s.stroke };
  });
  expect(style.fill, `${where}: no fill`).toBe("none");
  expect(style.stroke, `${where}: stroked`).not.toBe("none");
}

// AC-5: a task with no priority shows its empty ring, hovered or not, selected or not, in full
// and compact rows: a faint outline, unlike the filled low, medium and high dots.
test("AC-5: the empty ring is always shown", async ({ page }) => {
  await seedWith(page, "First high", "high", TUE);
  await seedWith(page, "Loose today", "none", TUE);
  await seedWith(page, "Low one", "low", TUE);
  await seedWith(page, "Medium one", "medium", TUE);
  await seedWith(page, "Loose wednesday", "none", WED);
  await seedWith(page, "Wednesday high", "high", WED);
  await open(page);
  const loose = listRows(page).filter({ hasText: "Loose today" });

  // Full row: not hovered and not selected, hovered, selected.
  await away(page);
  await expectEmptyRing(dot(loose), "list, idle");
  await loose.hover();
  await expectEmptyRing(dot(loose), "list, hovered");
  await away(page);
  await selectRow(page, "Loose today");
  await expectEmptyRing(dot(loose), "list, selected");

  // The filled dots are filled.
  for (const t of ["First high", "Low one", "Medium one"]) {
    const fill = await dot(listRows(page).filter({ hasText: t }))
      .locator("circle")
      .evaluate((c) => getComputedStyle(c).fill);
    expect(fill, `${t}: filled`).not.toBe("none");
  }

  // Compact rows: Wednesday's week column (today's is the wide one), then month cells.
  await page.keyboard.press("Escape");
  // Escape on a selected row focuses the New task bar; leave it so `w` reaches the view.
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await away(page);
  await expectEmptyRing(dot(cellRow(page, WED, "Loose wednesday")), "week compact, idle");
  await cellRow(page, WED, "Loose wednesday").hover();
  await expectEmptyRing(dot(cellRow(page, WED, "Loose wednesday")), "week compact, hovered");

  await page.keyboard.press("m");
  await away(page);
  await expectEmptyRing(dot(cellRow(page, WED, "Loose wednesday")), "month, idle");
  await expectEmptyRing(dot(cellRow(page, TUE, "Loose today")), "month, idle (today)");
  // Selected compact row in a month cell.
  await selectRow(page, "Loose today");
  await expect(selectedRow(page)).toContainText("Loose today");
  await expectEmptyRing(dot(cellRow(page, TUE, "Loose today")), "month, selected");
});

// AC-6: in every view, a click on the dot or `p` / Shift+P on the selected row cycles the
// priority as before, starts no edit, doesn't move the selection and keeps the name
// "Priority: <level>"; a done task's dot stays dimmed.
test("AC-6: dot behaviour is unchanged in every view", async ({ page }) => {
  await seedWith(page, "Today first", "none", TUE);
  await seedWith(page, "Today second", "none", TUE);
  await seedWith(page, "Wednesday loose", "none", WED);
  await seedWith(page, "Wednesday other", "low", WED);
  const done = await seedWith(page, "Finished high", "high", TUE);
  await seedComplete(page, done);
  await open(page);
  const title = page.getByRole("textbox", { name: "Title" });

  // List: a click on another row's ring, then p and Shift+P on the selected row.
  await selectRow(page, "Today first");
  const second = dot(listRows(page).filter({ hasText: "Today second" }));
  for (const l of ["low", "medium", "high", "none"]) {
    await second.click();
    await expect(second).toHaveAccessibleName(`Priority: ${l}`);
    await expect(title).toHaveCount(0);
    await expect(selectedRow(page)).toContainText("Today first");
  }
  const first = dot(listRows(page).filter({ hasText: "Today first" }));
  await page.keyboard.press("p");
  await expect(first).toHaveAccessibleName("Priority: low");
  await page.keyboard.press("Shift+P");
  await expect(first).toHaveAccessibleName("Priority: none");
  await page.keyboard.press("Shift+P");
  await expect(first).toHaveAccessibleName("Priority: high");
  await expect(selectedRow(page)).toContainText("Today first");

  // A done task's dot stays dimmed (show completed on).
  await page.keyboard.press("h");
  const finished = dot(listRows(page).filter({ hasText: "Finished high" }));
  await expect(finished).toHaveAccessibleName("Priority: high");
  const openDot = await shownOpacity(
    dot(listRows(page).filter({ hasText: "Today first" })).locator("circle"),
  );
  expect(
    await shownOpacity(finished.locator("circle")),
    "a done task's dot is dimmed",
  ).toBeLessThan(openDot);
  await page.keyboard.press("h");

  // Week: a click on the empty ring of an unselected compact row (Wednesday's column).
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  const before = await selectedRow(page).count();
  const beforeText = before ? await selectedRow(page).textContent() : null;
  const wed = dot(cellRow(page, WED, "Wednesday loose"));
  await wed.click();
  await expect(wed).toHaveAccessibleName("Priority: low");
  await expect(title).toHaveCount(0);
  await expect(selectedRow(page)).toHaveCount(before);
  if (beforeText !== null) await expect(selectedRow(page)).toHaveText(beforeText);
  await wed.click();
  await expect(wed).toHaveAccessibleName("Priority: medium");

  // Month: p and Shift+P on the selected compact row, and a click on another row's dot.
  await page.keyboard.press("m");
  await page.keyboard.press("Shift+ArrowRight"); // Wednesday 2
  await expect(cell(page, WED)).toHaveClass(/\bselected\b/);
  await selectRow(page, "Wednesday other");
  await expect(selectedRow(page)).toContainText("Wednesday other");
  const other = dot(cellRow(page, WED, "Wednesday other"));
  await page.keyboard.press("p");
  await expect(other).toHaveAccessibleName("Priority: medium");
  await page.keyboard.press("Shift+P");
  await expect(other).toHaveAccessibleName("Priority: low");
  const monthLoose = dot(cellRow(page, WED, "Wednesday loose"));
  await monthLoose.click();
  await expect(monthLoose).toHaveAccessibleName("Priority: high");
  await expect(title).toHaveCount(0);
  await expect(selectedRow(page)).toContainText("Wednesday other");
});

// AC-7: starting to edit a row's title hides its dot, and the title's left edge doesn't move, in
// the list and in a compact month row.
test("AC-7: no jump while editing", async ({ page }) => {
  await seedWith(page, "Write report", "high", TUE);
  await seedWith(page, "Call mum", "low", TUE);
  await open(page);

  // List: the first row, located by position (a row in edit has no text of its own).
  const row = listRows(page).first();
  await expect(row).toHaveText("Write report");
  await expect(dot(row)).toHaveAccessibleName("Priority: high");
  await selectRow(page, "Write report");
  await settled(page);
  const x = (await row.locator(".title").first().boundingBox())!.x;
  await page.keyboard.press("Enter");
  const input = page.getByRole("textbox", { name: "Title" });
  await expect(input).toBeFocused();
  await expect(dot(row)).toHaveCount(0);
  expect(
    Math.abs((await input.boundingBox())!.x - x),
    "list title's left edge",
  ).toBeLessThanOrEqual(1);
  await page.keyboard.press("Escape");
  await expect(input).toHaveCount(0);

  // Month: the selected compact row.
  await page.keyboard.press("m");
  const mrow = cellRows(page, TUE).first();
  await expect(mrow).toHaveText("Write report");
  await selectRow(page, "Write report");
  await expect(selectedRow(page)).toContainText("Write report");
  await settled(page);
  const mx = (await mrow.locator(".title").first().boundingBox())!.x;
  await page.keyboard.press("Enter");
  await expect(input).toBeFocused();
  await expect(dot(mrow)).toHaveCount(0);
  expect(
    Math.abs((await input.boundingBox())!.x - mx),
    "month title's left edge",
  ).toBeLessThanOrEqual(1);
});

// AC-8: a day with 2 high, 1 medium and 3 low open tasks (one in progress, one carried over), 1
// open task without priority and 1 done high task, with show completed on: high 2, medium 1, low 3.
test("AC-8: the counter counts the open tasks of the day list", async ({ page }) => {
  await seedWith(page, "High one", "high", TUE);
  const doing = await seedWith(page, "High two", "high", TUE);
  await seedStart(page, doing); // in progress counts as open
  await seedWith(page, "Medium one", "medium", TUE);
  await seedWith(page, "Low one", "low", TUE);
  await seedWith(page, "Low two", "low", TUE);
  await seedWith(page, "Low carried", "low", MON); // carried over into today's list
  await seedWith(page, "No priority", "none", TUE);
  const done = await seedWith(page, "Done high", "high", TUE);
  await seedComplete(page, done);
  await open(page);

  await page.keyboard.press("h"); // show completed
  await expect(listRows(page).filter({ hasText: "Done high" })).toHaveCount(1);
  await expect(listRows(page).filter({ hasText: "Low carried" })).toHaveCount(1);
  await expectCounts(page, { high: 2, medium: 1, low: 3 });
});

// AC-9: the week counts a task shown twice (carried over into today) once; the month counts the
// tasks behind a cell's "+N more".
test("AC-9: the counter counts the period once per task", async ({ page }) => {
  await seedWith(page, "Old errand", "high", MON); // in Monday's cell and in today's
  await seedWith(page, "Medium thursday", "medium", THU);
  await seedWith(page, "Medium friday", "medium", FRI);
  const thu10 = "2026-12-10";
  for (let i = 1; i <= 6; i++) await seedWith(page, `Low ${i}`, "low", thu10);
  await open(page);

  await page.keyboard.press("w");
  await expect(cellRow(page, MON, "Old errand")).toHaveCount(1);
  await expect(cellRow(page, TUE, "Old errand")).toHaveCount(1);
  await expectCounts(page, { high: 1, medium: 2, low: 0 });

  await page.keyboard.press("m");
  await expect(cellRows(page, thu10)).toHaveCount(4);
  await expect(cell(page, thu10).getByRole("button", { name: "+2 more" })).toBeVisible();
  await expectCounts(page, { high: 1, medium: 2, low: 6 });
});

// AC-10: the counter follows the `/` filter: "deploy" leaves high 1, clearing it brings back 2.
test("AC-10: the counter follows the filter", async ({ page }) => {
  await seedWith(page, "deploy", "high", TUE);
  await seedWith(page, "lunch", "high", TUE);
  await open(page);
  await expectCounts(page, { high: 2, medium: 0, low: 0 });

  await page.keyboard.press("/");
  const bar = page.getByRole("textbox", { name: "New task" }).first();
  await expect(bar).toBeFocused();
  await page.keyboard.type("deploy");
  await expect(listRows(page)).toHaveText(["deploy"]);
  await expectCounts(page, { high: 1, medium: 0, low: 0 });

  await page.keyboard.press("Escape");
  await expect(bar).toHaveValue("");
  await expectCounts(page, { high: 2, medium: 0, low: 0 });
});

// AC-11: the counter follows `p`, a complete, a new high task, a delete and the undo of each, at
// once (before the core answers), without a reload or a loading state.
test("AC-11: the counter updates in place", async ({ page }) => {
  await seedWith(page, "Alpha", "high", TUE);
  await seedWith(page, "Bravo", "medium", TUE);
  await seedWith(page, "Charlie", "low", TUE);
  let navigations = 0;
  page.on("framenavigated", (f) => {
    if (f === page.mainFrame()) navigations++;
  });
  await open(page);
  await expectCounts(page, { high: 1, medium: 1, low: 1 });

  /** Runs `act` with the core slowed down and checks the counter before the core answers. */
  const fast = async (rpcName: string, act: () => Promise<void>, want: Counts) => {
    await setDelay(page, 1500);
    const answered = page.waitForResponse((r) => r.url().endsWith(`/${rpcName}`), {
      timeout: 10_000,
    });
    await act();
    await expectCounts(page, want, 800);
    await answered;
    await setDelay(page, 0);
  };
  const undo = async (want: Counts) => {
    await page.keyboard.press("Meta+z");
    await expectCounts(page, want);
  };

  // p on Alpha: high → none.
  await selectRow(page, "Alpha");
  await fast("SetPriority", () => page.keyboard.press("p"), { high: 0, medium: 1, low: 1 });
  await undo({ high: 1, medium: 1, low: 1 });

  // Complete Bravo (Space twice: in progress, still counted; then done).
  await selectRow(page, "Bravo");
  await page.keyboard.press("Space");
  await expectCounts(page, { high: 1, medium: 1, low: 1 });
  await fast("CompleteTask", () => page.keyboard.press("Space"), { high: 1, medium: 0, low: 1 });
  await undo({ high: 1, medium: 1, low: 1 });

  // A new task, made high with p.
  await addTasks(page, "Delta");
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  await selectRow(page, "Delta");
  await page.keyboard.press("p");
  await page.keyboard.press("p");
  await fast("SetPriority", () => page.keyboard.press("p"), { high: 2, medium: 1, low: 1 });
  await undo({ high: 1, medium: 1, low: 1 }); // a run of p presses is one undo step

  // Delete Charlie.
  await selectRow(page, "Charlie");
  await fast("DeleteTask", () => page.keyboard.press("Meta+Backspace"), {
    high: 1,
    medium: 1,
    low: 0,
  });
  await undo({ high: 1, medium: 1, low: 1 });

  expect(navigations, "no reload").toBe(1);
});

// AC-12: no counter when the open tasks have no priority or there are none; with only high tasks
// the counter shows all three levels, medium 0 and low 0.
test("AC-12: the counter hides when empty and keeps its positions", async ({ page }) => {
  const doneHigh = await seedWith(page, "Done high", "high", TUE);
  await seedComplete(page, doneHigh);
  await seedWith(page, "No priority", "none", TUE);
  await seedWith(page, "Only high", "high", WED);
  await open(page);

  // Today: open tasks without a priority, and a done high one (shown or not).
  await expect(listRows(page)).toHaveText(["No priority"]);
  await expect(counter(page)).toHaveCount(0);
  await page.keyboard.press("h");
  await expect(listRows(page).filter({ hasText: "Done high" })).toHaveCount(1);
  await expect(counter(page)).toHaveCount(0);
  await page.keyboard.press("h");

  // A day with no tasks at all (Monday, nothing carried from it).
  await page.keyboard.press("ArrowLeft");
  await expect(page.getByRole("heading")).toContainText("Nov 30");
  await expect(counter(page)).toHaveCount(0);

  // Wednesday: only a high task.
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  await expect(listRows(page)).toHaveText(["Only high"]);
  await expectCounts(page, { high: 1, medium: 0, low: 0 });
  // All three levels sit in a stable order: high, medium, low.
  const xs = await Promise.all(
    (["high", "medium", "low"] as const).map(async (l) => (await level(page, l).boundingBox())!.x),
  );
  expect(xs[0]).toBeLessThan(xs[1]);
  expect(xs[1]).toBeLessThan(xs[2]);
});

// AC-13: clicking the counter does nothing and Tab never focuses it; each level has its
// accessible name; its colours are the dots' colours in light and dark mode.
test("AC-13: the counter is quiet and accessible", async ({ page }) => {
  await seedWith(page, "High one", "high", TUE);
  await seedWith(page, "High two", "high", TUE);
  await seedWith(page, "Medium one", "medium", TUE);
  await seedWith(page, "Low one", "low", TUE);
  let writes = 0;
  page.on("request", (r) => {
    if (
      r.url().includes("/dayplan.v1.PlannerService/") &&
      !/GetSnapshot|Watch|Pending/.test(r.url())
    ) {
      writes++;
    }
  });
  await open(page);
  await expectCounts(page, { high: 2, medium: 1, low: 1 });
  await expect(counter(page).getByRole("img", { name: "2 high priority open tasks" })).toHaveCount(
    1,
  );
  await expect(counter(page).getByRole("img", { name: "1 medium priority open task" })).toHaveCount(
    1,
  );

  // A click on each level changes nothing.
  await selectRow(page, "Medium one");
  const url = page.url();
  writes = 0;
  for (const l of ["high", "medium", "low"] as const) {
    await level(page, l).click();
    await expect(selectedRow(page)).toContainText("Medium one");
    await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
    await expect(page.getByRole("dialog")).toHaveCount(0);
    const focusedInside = await counter(page).evaluate((g) => g.contains(document.activeElement));
    expect(focusedInside, `click on ${l} focuses the counter`).toBe(false);
  }
  expect(page.url()).toBe(url);
  expect(writes, "requests sent by a click on the counter").toBe(0);
  await expectCounts(page, { high: 2, medium: 1, low: 1 });

  // Nothing in it is focusable, and Tab through the window never lands in it.
  expect(
    await counter(page).evaluate(
      (g) => g.querySelectorAll("button, a[href], input, select, textarea, [tabindex]").length,
    ),
  ).toBe(0);
  await page.locator("body").click({ position: { x: 1, y: 1 } });
  for (let i = 0; i < 40; i++) {
    await page.keyboard.press("Tab");
    const inside = await counter(page).evaluate((g) => g.contains(document.activeElement));
    expect(inside, `Tab #${i + 1} focused the counter`).toBe(false);
  }

  // Colours: each level's dot is drawn in its priority's dot colour, light and dark.
  const titles = { high: "High one", medium: "Medium one", low: "Low one" } as const;
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme });
    for (const l of ["high", "medium", "low"] as const) {
      const want = await dotColour(page, dot(listRows(page).filter({ hasText: titles[l] })));
      expect(await levelColour(page, level(page, l)), `${scheme} ${l}`).toBe(want);
    }
  }
});

// AC-14: the list counter counts top-level tasks only, like "N open" and the week/month counter:
// expanded subtasks don't count, and with a filter that matches only a subtask, neither that
// subtask nor its parent (shown dimmed, as context) counts, so the counter is hidden.
test("AC-14: the counter counts top-level tasks only", async ({ page }) => {
  const parent = await seedWith(page, "Ship the release", "high", TUE);
  const changelog = await seedSubtask(page, "Write the changelog", parent);
  await seedPriority(page, changelog, "high");
  const bump = await seedSubtask(page, "Bump the version", parent);
  await seedPriority(page, bump, "medium");
  await open(page);

  await expect(listRows(page)).toHaveText([
    /Ship the release/,
    "Write the changelog",
    "Bump the version",
  ]);
  await expectCounts(page, { high: 1, medium: 0, low: 0 });

  await page.keyboard.press("/");
  const bar = page.getByRole("textbox", { name: "New task" }).first();
  await expect(bar).toBeFocused();
  await page.keyboard.type("changelog");
  await expect(listRows(page)).toHaveText([/Ship the release/, "Write the changelog"]);
  await expect(counter(page)).toHaveCount(0);

  await page.keyboard.press("Escape");
  await expect(bar).toHaveValue("");
  await expectCounts(page, { high: 1, medium: 0, low: 0 });
});

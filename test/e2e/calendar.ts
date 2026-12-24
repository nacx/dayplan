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

// Shared helpers of the calendar-views specs (calendar-views, calendar-drag, calendar-perf) and
// of the paging specs (swipe, swipe-perf).
//
// What these specs rely on in the UI:
// - the header's view selector is the tablist "View" with the tabs "List view", "Week view" and
//   "Month view"; the current one is aria-selected;
// - in week and month views, each day is a cell element carrying `data-day="YYYY-MM-DD"`, in
//   grid order (Monday first). The cell holds a listbox named by the long date ("Tuesday,
//   December 1") whose options are the day's rows (TaskRow, named by title). The cell element has
//   the class `today` on today's cell, `selected` on the selected (focused) day's cell and
//   `outside` on a neighbouring month's day in month view, and `drop` while it is the target of
//   a drag onto its empty area (rows keep the list's `drop-top`/`drop-bottom`/`dragging`);
// - a capped month cell ends with a `<button aria-expanded>` reading "+N more", which toggles
//   the expansion of its week;
// - the header names the period ("Nov 30 – Dec 6, 2026", "December 2026"); the list keeps its
//   `h1` heading ("Tue, Dec 1") and its listbox "Tasks";
// - rows keep the list's names: checkbox "Done", textbox "Title", button "Priority: …", image
//   "Carried over", and the new-task line is the textbox "New task";
// - the parts of the window that scroll carry `data-region`: the list's rows and the month's
//   weeks are each in one, and each week column's rows are in their own inside the cell; the
//   month's weekday names carry the class `weekday`;
// - the keyboard shortcuts are in the dialog "Keyboard shortcuts", shown by the button of the
//   same name in the window's corner, one `dt` of key caps and its `dd` label per shortcut;
// - the shown page (the list's rows, the week's columns, the month's weeks) is the element
//   `[data-page="live"]`. While a page slides, its neighbour is rendered beside it (inert) with
//   the same days and rows, so the helpers below that find cells, rows or regions look inside the
//   live page only.
import type { Locator, Page } from "@playwright/test";
import { expect, SEED, type Level } from "./fixtures";

/** Days of the week containing NOW (Tuesday 1 December 2026), Monday to Sunday. */
export const MON = "2026-11-30";
export const TUE = "2026-12-01"; // today
export const WED = "2026-12-02";
export const THU = "2026-12-03";
export const FRI = "2026-12-04";
export const SAT = "2026-12-05";
export const SUN = "2026-12-06";

/** The local Date of a day ("YYYY-MM-DD"). */
function dateOf(day: string): Date {
  const [y, m, d] = day.split("-").map(Number);
  return new Date(y, m - 1, d);
}

/** The day `n` days after `day`, as "YYYY-MM-DD". */
export function plusDays(day: string, n: number): string {
  const d = dateOf(day);
  d.setDate(d.getDate() + n);
  const p = (v: number) => String(v).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** The days from `from` to `to`, both included. */
export function daysBetween(from: string, to: string): string[] {
  const out: string[] = [];
  for (let d = from; d <= to; d = plusDays(d, 1)) out.push(d);
  return out;
}

/** The long date naming a cell's listbox: "Tuesday, December 1". */
export function longDay(day: string): string {
  return dateOf(day).toLocaleDateString("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
  });
}

/** The view selector's tab: "List view", "Week view" or "Month view". */
export function tab(page: Page, name: "List view" | "Week view" | "Month view"): Locator {
  return page.getByRole("tablist", { name: "View" }).getByRole("tab", { name });
}

/** The header (period label, ‹ ›, Today, the counts with show completed, the view selector). */
export function header(page: Page): Locator {
  return page.locator("header");
}

/** The header's filter icon: shows or hides the filter strip (hidden at start). */
export function filtersToggle(page: Page): Locator {
  return page.getByRole("button", { name: /^Filters/ });
}

/** Shows the filter strip (unified-filters: hidden at start) if it isn't already. */
export async function showFilters(page: Page): Promise<void> {
  const toggle = filtersToggle(page);
  if ((await toggle.getAttribute("aria-pressed")) !== "true") await toggle.click();
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
}

/**
 * The per-priority counter: the priority filter (spec priority-filter), in the filter strip under
 * the header since unified-filters.
 */
export function counter(page: Page): Locator {
  return page.getByRole("group", { name: "Filter by priority" });
}

/** One level of the counter. */
export function counterLevel(page: Page, l: Level): Locator {
  return counter(page).locator(`[data-priority="${l}"]`);
}

/** The accessible name of a counter level: "Filter by high priority: 2 open tasks". */
export function levelName(n: number, l: Level): string {
  return `Filter by ${l === "none" ? "no" : l} priority: ${n} open task${n === 1 ? "" : "s"}`;
}

/** The shown page: the list's rows, the week's columns or the month's weeks (not a peek). */
function live(page: Page): Locator {
  return page.locator('[data-page="live"]');
}

/** The grid cell of `day`. */
export function cell(page: Page, day: string): Locator {
  return live(page).locator(`[data-day="${day}"]`);
}

/** The rows shown in `day`'s cell, in order. */
export function cellRows(page: Page, day: string): Locator {
  return live(page)
    .getByRole("listbox", { name: longDay(day), exact: true })
    .getByRole("option");
}

/** The row titled `title` in `day`'s cell. */
export function cellRow(page: Page, day: string, title: string): Locator {
  return cellRows(page, day).filter({ hasText: title });
}

/** The rows of the list view. */
export function listRows(page: Page): Locator {
  return page.getByRole("listbox", { name: "Tasks" }).getByRole("option");
}

/** The list row titled `title`. */
export function listRow(page: Page, title: string): Locator {
  return listRows(page).filter({ hasText: title });
}

/** The reminder chip of `row`. */
export function chip(row: Locator): Locator {
  return row.getByRole("button", { name: /^Reminder / });
}

/** The list's or the month's content region: the one part of the window that scrolls. */
export function region(page: Page): Locator {
  return live(page).locator("[data-region]");
}

/** The scroll region of `day`'s week column. */
export function columnRegion(page: Page, day: string): Locator {
  return cell(page, day).locator("[data-region]");
}

/** How far each scroll region of the shown page is scrolled down, in page order. */
export function scrollTops(page: Page): Promise<number[]> {
  return live(page)
    .locator("[data-region]")
    .evaluateAll((els) => els.map((e) => e.scrollTop));
}

/** The ? button in the window's corner that shows the keyboard shortcuts. */
export function helpButton(page: Page): Locator {
  return page.getByRole("button", { name: "Keyboard shortcuts", exact: true });
}

/** The keyboard shortcuts panel the ? button shows. */
export function shortcutsPanel(page: Page): Locator {
  return page.getByRole("dialog", { name: "Keyboard shortcuts", exact: true });
}

/**
 * The shown view's keyboard shortcuts as "keys label" (e.g. "⇧S pick status"), read from the
 * shortcuts panel, which is opened for it and closed again.
 */
export async function shortcuts(page: Page): Promise<string[]> {
  const panel = shortcutsPanel(page);
  await helpButton(page).click();
  await expect(panel).toBeVisible();
  const list = await panel
    .locator("dt")
    .evaluateAll((dts) =>
      dts.map(
        (dt) =>
          `${dt.textContent!.replace(/\s/g, "")} ${dt.nextElementSibling!.textContent!.trim()}`,
      ),
    );
  await helpButton(page).click();
  await expect(panel).toHaveCount(0);
  return list;
}

/** The days of the shown page's cells, in grid order. */
export function cellDays(page: Page): Promise<string[]> {
  return live(page)
    .locator("[data-day]")
    .evaluateAll((els) => els.map((e) => e.getAttribute("data-day")!));
}

/** The one selected row on the shown page. */
export function selectedRow(page: Page): Locator {
  return live(page).getByRole("option", { selected: true });
}

/** The command bar (adds, and filters with "/"). */
export function bar(page: Page): Locator {
  return page.getByRole("textbox", { name: "New task" }).first();
}

/** Whether the element's text is greyed out (drawn in another colour than body text). */
export function greyed(el: Locator): Promise<boolean> {
  return el.evaluate((e) => getComputedStyle(e).color !== getComputedStyle(document.body).color);
}

/**
 * Opens the app (with whatever was seeded), waits for the view selector and frees the keyboard
 * from the command bar, so keys reach the view.
 */
export async function open(page: Page): Promise<void> {
  await page.goto("/");
  await expect(page.getByRole("tablist", { name: "View" })).toBeVisible();
  await bar(page).blur();
}

/** Counts the requests to `rpc` the page sent that haven't finished yet. */
export function inflight(page: Page, rpc: string): () => number {
  let n = 0;
  const mine = (url: string) => url.endsWith(`/${rpc}`);
  page.on("request", (r) => {
    if (mine(r.url())) n++;
  });
  const done = (r: { url(): string }) => {
    if (mine(r.url())) n--;
  };
  page.on("requestfinished", done);
  page.on("requestfailed", done);
  return () => n;
}

/** Tasks the perf specs seed: the size their budgets are stated for. */
const BUSY_TASKS = 1000;
/** Days those tasks are spread over, centred on today: inside the loaded ±42-day range. */
const BUSY_SPAN = 70;

/** A day on the wall clock, as "YYYY-MM-DD" in the browser's time zone. */
export function localDay(d: Date): string {
  const p = (v: number) => String(v).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/**
 * Adds BUSY_TASKS tasks through the API, spread over BUSY_SPAN days around `today`, a few at a
 * time. The ones before today carry over, so today's list holds about half of them (~500 rows):
 * the worst single list.
 */
export async function seedBusy(page: Page, today: Date): Promise<void> {
  const calls: Promise<void>[] = [];
  for (let i = 0; i < BUSY_TASKS; i++) {
    const d = new Date(today);
    d.setDate(d.getDate() + (i % BUSY_SPAN) - BUSY_SPAN / 2);
    const day = { year: d.getFullYear(), month: d.getMonth() + 1, day: d.getDate() };
    calls.push(
      page.request
        .post("/dayplan.v1.PlannerService/AddTask", {
          data: { clientId: SEED, title: `Task ${String(i + 1).padStart(4, "0")}`, day },
        })
        .then((res) => expect(res.ok()).toBe(true)),
    );
    if (calls.length === 20) await Promise.all(calls.splice(0));
  }
  await Promise.all(calls);
}

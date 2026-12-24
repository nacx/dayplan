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

// Keyboard shortcuts behind a ? help icon (shortcut-help): no view shows a footer of key hints
// any more; a round ? button in the window's corner opens a panel listing the current view's
// shortcuts, grouped by purpose, keys in one column and labels in the next. `?` toggles it
// outside text fields; Esc, the icon and a click outside close it; switching view closes it. The
// panel isn't modal: every other key keeps acting on the view.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - the icon is the button "Keyboard shortcuts" with `aria-expanded`, fixed in the window;
// - the panel is the dialog "Keyboard shortcuts"; each group is a heading text (Move, Edit,
//   Status, View) plus a `<dl>` whose `<dt>` holds the key caps and `<dd>` the label;
// - there is no `footer` (the former key hints) in any view.
import type { Locator, Page } from "@playwright/test";
import {
  bar,
  cell,
  cellRows,
  counterLevel,
  helpButton,
  listRows,
  open,
  selectedRow,
  shortcutsPanel,
  tab,
  TUE,
  showFilters,
} from "./calendar";
import { expect, expectTitles, seedTask, seedWith, selectRow, test } from "./fixtures";

/** Asserts the panel is open (shown, the icon expanded). */
async function expectOpen(page: Page): Promise<void> {
  await expect(shortcutsPanel(page)).toBeVisible();
  await expect(helpButton(page)).toHaveAttribute("aria-expanded", "true");
}

/** Asserts the panel is closed (gone, the icon collapsed). */
async function expectClosed(page: Page): Promise<void> {
  await expect(shortcutsPanel(page)).toHaveCount(0);
  await expect(helpButton(page)).toHaveAttribute("aria-expanded", "false");
}

/** One shortcut as the panel shows it: its key caps (whitespace dropped), then its label. */
type Item = [keys: string, label: string];

const VIEW_GROUP: Item[] = [
  ["Lwm", "view"],
  ["/", "filter"],
  ["3210", "filter priority"],
  ["h", "completed"],
  ["esc", "back, clear filters"],
  ["?", "shortcuts"],
];

/** The Edit keys every view shares after ↵. */
const EDIT_KEYS: Item[] = [
  ["⇧↵", "notes"],
  ["n", "new"],
  ["l", "link"],
  ["r", "reminder"],
  ["⇧R", "repeat"],
  ["⌘⌫", "delete"],
  ["⌘Z", "undo"],
  ["⌘⇧Z", "redo"],
];

/** The Status group every view shares. */
const STATUS_GROUP: Item[] = [
  ["␣", "next status"],
  ["x", "done"],
  ["s", "start"],
  ["⇧S", "pick status"],
  ["p⇧P", "priority"],
];

/** The day list's groups, in the panel's order. */
const LIST: Item[][] = [
  [
    ["↑↓", "select"],
    ["jk", "select"],
    ["←→", "day"],
    ["t", "today"],
    ["⌥↑↓", "move"],
    ["⇥⇧⇥", "nest"],
    ["c", "subtasks"],
  ],
  [["↵", "edit"], ...EDIT_KEYS],
  STATUS_GROUP,
  VIEW_GROUP,
];

/** The week's or the month's groups: ← → steps by the view's period; the month adds ⇧ ↑ ↓. */
function grid(mode: "week" | "month"): Item[][] {
  return [
    [
      ["↑↓", "select"],
      ["jk", "select"],
      ["⇧←→", "day"],
      ...(mode === "month" ? [["⇧↑↓", "week"] as Item] : []),
      ["←→", mode],
      ["t", "today"],
      ["⌥↑↓", "move"],
    ],
    [["↵", "edit, +N more"], ...EDIT_KEYS],
    STATUS_GROUP,
    VIEW_GROUP,
  ];
}

/** The panel's groups as shown: each `<dl>`'s items, in order. */
function shownGroups(page: Page): Promise<Item[][]> {
  return shortcutsPanel(page)
    .locator("dl")
    .evaluateAll((dls) =>
      dls.map((dl) => {
        const dts = [...dl.querySelectorAll("dt")];
        const dds = [...dl.querySelectorAll("dd")];
        return dts.map(
          (dt, i) =>
            [
              (dt.textContent ?? "").replace(/\s+/g, ""),
              (dds[i]?.textContent ?? "").trim(),
            ] as Item,
        );
      }),
    );
}

/** Sorts a group's items, so groups compare as sets. */
const sorted = (g: Item[]) => [...g].sort((a, b) => (a.join(" ") < b.join(" ") ? -1 : 1));

/**
 * Asserts the panel lists exactly `want`: four groups under the headings Move, Edit, Status and
 * View, in that order, each holding exactly its shortcuts.
 */
async function expectGroups(page: Page, want: Item[][]): Promise<void> {
  for (const name of ["Move", "Edit", "Status", "View"]) {
    await expect(shortcutsPanel(page).getByText(name, { exact: true })).toBeVisible();
  }
  const shown = await shownGroups(page);
  expect(shown.map(sorted)).toEqual(want.map(sorted));
}

/** Asserts `el` lies wholly inside the window. */
async function expectInWindow(page: Page, el: Locator): Promise<void> {
  const box = (await el.boundingBox())!;
  const win = page.viewportSize()!;
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.y).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width).toBeLessThanOrEqual(win.width);
  expect(box.y + box.height).toBeLessThanOrEqual(win.height);
}

/** Asserts no key hints are on screen: no footer, no hint label. */
async function expectNoHints(page: Page): Promise<void> {
  await expect(page.locator("footer")).toHaveCount(0);
  await expect(page.getByText("filter priority")).toHaveCount(0);
}

/** Seeds enough tasks today that the list scrolls. */
async function seedLongList(page: Page): Promise<void> {
  for (let i = 1; i <= 40; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
}

// AC-1: right after launch, the list, week and month views show no key hints and the ? icon is
// on screen without scrolling (the list long enough to scroll), closed.
test("AC-1: the key hints are hidden by default and the ? icon is visible", async ({ page }) => {
  await seedLongList(page);
  await open(page);

  // The list.
  await expect(listRows(page)).toHaveCount(40);
  await expectNoHints(page);
  await expect(helpButton(page)).toBeVisible();
  await expectInWindow(page, helpButton(page));
  await expectClosed(page);

  // The week.
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expectNoHints(page);
  await expect(helpButton(page)).toBeVisible();
  await expectInWindow(page, helpButton(page));
  await expectClosed(page);

  // The month.
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectNoHints(page);
  await expect(helpButton(page)).toBeVisible();
  await expectInWindow(page, helpButton(page));
  await expectClosed(page);

  // A reload (a new launch) starts closed too.
  await page.reload();
  await expect(page.getByRole("tablist", { name: "View" })).toBeVisible();
  await expectNoHints(page);
  await expectClosed(page);
});

// AC-2: a click on the ? icon in the day list shows every list shortcut plus ? "shortcuts", under
// the group headings, keys right-aligned in one column and labels starting in the next.
test("AC-2: a click shows the day list's shortcuts, grouped and aligned", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  await helpButton(page).click();
  await expectOpen(page);
  await expectInWindow(page, shortcutsPanel(page));
  await expectGroups(page, LIST);

  // It opens above the ? with its right edge flush with the ?'s, so it keeps the ?'s margin to
  // the window's right edge.
  const button = (await helpButton(page).boundingBox())!;
  const box = (await shortcutsPanel(page).boundingBox())!;
  expect(Math.abs(box.x + box.width - (button.x + button.width))).toBeLessThanOrEqual(1);
  expect(box.y + box.height).toBeLessThanOrEqual(button.y);

  // Alignment: within each column of groups, every key cell ends at one right edge and every
  // label starts at one left edge, right of the keys.
  const cells = await shortcutsPanel(page)
    .locator("dl")
    .evaluateAll((dls) => {
      // Where an element's content is drawn (its key caps or its label), not its box.
      const drawn = (e: Element) => {
        const r = document.createRange();
        r.selectNodeContents(e);
        return r.getBoundingClientRect();
      };
      return dls.map((dl) => ({
        column: Math.round(dl.getBoundingClientRect().left),
        keys: [...dl.querySelectorAll("dt")].map((e) => drawn(e).right),
        labels: [...dl.querySelectorAll("dd")].map((e) => drawn(e).left),
      }));
    });
  const columns = new Map<number, { keys: number[]; labels: number[] }>();
  for (const c of cells) {
    const col = columns.get(c.column) ?? { keys: [], labels: [] };
    col.keys.push(...c.keys);
    col.labels.push(...c.labels);
    columns.set(c.column, col);
  }
  expect(columns.size).toBeLessThanOrEqual(2);
  for (const { keys, labels } of columns.values()) {
    expect(Math.max(...keys) - Math.min(...keys)).toBeLessThanOrEqual(1);
    expect(Math.max(...labels) - Math.min(...labels)).toBeLessThanOrEqual(1);
    expect(Math.min(...labels)).toBeGreaterThanOrEqual(Math.max(...keys));
  }
});

// AC-3: the week's panel lists the week's shortcuts with "← → week"; the month's adds
// "⇧ ↑ ↓ week" and steps with "← → month".
test("AC-3: the week and month panels list their own shortcuts", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await helpButton(page).click();
  await expectOpen(page);
  await expectInWindow(page, shortcutsPanel(page));
  await expectGroups(page, grid("week"));
  await helpButton(page).click();
  await expectClosed(page);

  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await helpButton(page).click();
  await expectOpen(page);
  await expectInWindow(page, shortcutsPanel(page));
  await expectGroups(page, grid("month"));
});

// AC-4: with no text field focused, ? opens the panel and ? again closes it; it doesn't start a
// filter, and / alone still does.
test("AC-4: the ? key toggles the panel", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);
  await expectClosed(page);

  await page.keyboard.press("?");
  await expectOpen(page);
  await expect(bar(page)).not.toBeFocused();
  await expect(bar(page)).toHaveValue("");

  await page.keyboard.press("?");
  await expectClosed(page);

  await page.keyboard.press("/");
  await expect(bar(page)).toBeFocused();
  await expectClosed(page);
});

// AC-5: with focus in the command bar, a title edit, the notes or a cell's new-task line, ? types
// a ? and the panel doesn't open.
test("AC-5: ? in a text field types a ?", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  // The command bar.
  await bar(page).focus();
  await page.keyboard.type("why");
  await page.keyboard.press("?");
  await expect(bar(page)).toHaveValue("why?");
  await expectClosed(page);
  await bar(page).fill("");
  await bar(page).blur();

  // A title edit.
  await selectRow(page, "Buy milk");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.press("?");
  await expect(title).toHaveValue("Buy milk?");
  await expectClosed(page);
  await page.keyboard.press("Escape"); // cancels the edit

  // The notes.
  await selectRow(page, "Buy milk");
  await page.keyboard.press("Shift+Enter");
  const notes = page.getByRole("textbox", { name: "Notes", exact: true });
  await expect(notes).toBeFocused();
  await page.keyboard.press("?");
  await expect(notes).toHaveValue("?");
  await expectClosed(page);
  await page.keyboard.press("Escape");
  await page.keyboard.press("Escape");
  await bar(page).blur();

  // A week cell's new-task line.
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("n");
  const line = cell(page, TUE).getByRole("textbox", { name: "New task" });
  await expect(line).toBeFocused();
  await page.keyboard.press("?");
  await expect(line).toHaveValue("?");
  await expectClosed(page);
});

// AC-6: with the high priority filter and a `/` filter on, no row selected and focus off the
// bar, Esc closes the panel and nothing else (both filters stay); with a row selected, Esc keeps
// the selection; a click on the icon or outside the panel closes it.
test("AC-6: Esc, the icon and a click outside close the panel", async ({ page }) => {
  await seedWith(page, "Deploy api", "high", TUE);
  await seedWith(page, "Deploy ui", "medium", TUE);
  await seedWith(page, "Lunch", "high", TUE);
  await open(page);
  await showFilters(page);

  // Esc with both filters on and no row selected.
  await page.keyboard.press("3");
  await page.keyboard.press("/");
  await page.keyboard.type("deploy");
  await bar(page).blur();
  await expectTitles(listRows(page), ["Deploy api"]);
  await expect(selectedRow(page)).toHaveCount(0);
  await page.keyboard.press("?");
  await expectOpen(page);
  await page.keyboard.press("Escape");
  await expectClosed(page);
  await expect(bar(page)).toHaveValue("deploy");
  await expect(bar(page)).not.toBeFocused();
  await expect(counterLevel(page, "high")).toHaveAttribute("aria-pressed", "true");
  await expectTitles(listRows(page), ["Deploy api"]);
  await expect(selectedRow(page)).toHaveCount(0);

  // Esc with a row selected.
  await selectRow(page, "Deploy api");
  await page.keyboard.press("?");
  await expectOpen(page);
  await page.keyboard.press("Escape");
  await expectClosed(page);
  await expect(selectedRow(page)).toHaveAccessibleName("Deploy api");
  await expect(bar(page)).not.toBeFocused();
  await expect(bar(page)).toHaveValue("deploy");
  await expect(counterLevel(page, "high")).toHaveAttribute("aria-pressed", "true");

  // A click on the icon.
  await helpButton(page).click();
  await expectOpen(page);
  await helpButton(page).click();
  await expectClosed(page);

  // A click outside the panel (the day's heading).
  await helpButton(page).click();
  await expectOpen(page);
  await page.getByRole("heading", { level: 1 }).click();
  await expectClosed(page);
});

// AC-7: with the panel open and a row selected, ↓ moves the selection and the panel stays open;
// after a click inside the panel, ↓ still moves it, and Esc then closes the panel.
test("AC-7: the panel isn't modal", async ({ page }) => {
  await seedTask(page, "First", TUE);
  await seedTask(page, "Second", TUE);
  await seedTask(page, "Third", TUE);
  await open(page);

  await selectRow(page, "First");
  await page.keyboard.press("?");
  await expectOpen(page);
  await page.keyboard.press("ArrowDown");
  await expect(selectedRow(page)).toHaveAccessibleName("Second");
  await expectOpen(page);

  await shortcutsPanel(page).getByText("Move", { exact: true }).click();
  await expectOpen(page);
  await page.keyboard.press("ArrowDown");
  await expect(selectedRow(page)).toHaveAccessibleName("Third");
  await expectOpen(page);

  await page.keyboard.press("Escape");
  await expectClosed(page);
  await expect(selectedRow(page)).toHaveAccessibleName("Third");
});

// AC-8: the panel open in the day list is closed after switching to the week (by key); open in
// the week, it is closed after switching to the month (by tab).
test("AC-8: switching view closes the panel", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  await page.keyboard.press("?");
  await expectOpen(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  await expectClosed(page);
  await expect(cellRows(page, TUE)).toHaveCount(1);

  await helpButton(page).click();
  await expectOpen(page);
  await tab(page, "Month view").click();
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  await expectClosed(page);
});

// AC-9: in every view the icon is a button named "Keyboard shortcuts", aria-expanded false while
// closed and true while open, and the open panel's shortcuts are exposed to assistive tech.
test("AC-9: the icon is an accessible toggle", async ({ page }) => {
  await seedTask(page, "Buy milk", TUE);
  await open(page);

  for (const key of ["L", "w", "m"]) {
    await page.keyboard.press(key);
    const name = { L: "List view", w: "Week view", m: "Month view" }[key] as
      "List view" | "Week view" | "Month view";
    await expect(tab(page, name)).toHaveAttribute("aria-selected", "true");
    await expect(helpButton(page)).toHaveCount(1);
    await expect(helpButton(page)).toHaveAttribute("aria-expanded", "false");

    await helpButton(page).click();
    await expect(helpButton(page)).toHaveAttribute("aria-expanded", "true");
    await expect(shortcutsPanel(page)).toBeVisible();
    await expect(shortcutsPanel(page).getByRole("term").first()).toBeVisible();
    await expect(
      shortcutsPanel(page).getByRole("definition").filter({ hasText: "shortcuts" }),
    ).toHaveCount(1);

    await helpButton(page).click();
    await expect(helpButton(page)).toHaveAttribute("aria-expanded", "false");
  }
});

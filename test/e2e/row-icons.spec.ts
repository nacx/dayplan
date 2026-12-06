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
// The row's icons (#52, #53): the always-visible ones sit together with no gap kept for the
// hover-only ones, which come after them, so a hover never moves the others; in the week and
// month cells the selected row's icons never run past the cell: the title gives way first, then
// the hover-only icons drop, before any always-visible one.
import type { Locator, Page } from "@playwright/test";
import { cellRow, listRow, MON, open, tab, TUE } from "./calendar";
import { expect, seedNotes, seedReminder, setPhase, setStatusNote, test } from "./fixtures";

/** The icons of `row` in visual order: name, left and right edge, quiet, and whether shown. */
type Icon = { name: string; left: number; right: number; quiet: boolean; shown: boolean };

function icons(row: Locator): Promise<Icon[]> {
  return row.evaluate((r) => {
    const box = r.querySelector(".icons")!.getBoundingClientRect();
    return [...r.querySelectorAll(".icons > *")]
      .map((el) => {
        const b = el.getBoundingClientRect();
        return {
          name: el.getAttribute("aria-label") ?? "",
          left: b.left,
          right: b.right,
          top: b.top,
          quiet: el.classList.contains("quiet"),
          // A wrapped icon is on the second line, which the box clips.
          shown: b.top < box.bottom && b.width > 0,
        };
      })
      .sort((a, b) => a.top - b.top || a.left - b.left)
      .map(({ top: _, ...i }) => i);
  });
}

/** Whether the icon's glyph is drawn (opacity), as opposed to only taking its place. */
function drawn(row: Locator, name: string): Promise<boolean> {
  return row
    .getByRole(name === "Carried over" ? "img" : "button", { name, exact: true })
    .evaluate((el) => getComputedStyle(el).opacity !== "0");
}

test("the always-visible icons sit together, the hover-only ones after them", async ({ page }) => {
  await seedNotes(page, "Pay rent", "IBAN in the email", MON); // carried over, with notes
  await open(page);
  const row = listRow(page, "Pay rent");
  await page.mouse.move(0, 0);

  const rest = await icons(row);
  const carried = rest.find((i) => i.name === "Carried over")!;
  const notes = rest.find((i) => i.name === "Show notes")!;
  const link = rest.find((i) => i.name === "Link task")!;
  expect(await drawn(row, "Link task")).toBe(false);
  // Next to each other, the line's gap apart (the notes button's hit area reaches 3 px out of
  // it): no hole for the hidden link glyph.
  expect(notes.left + 3 - carried.right).toBeCloseTo(10, 0);
  expect(link.left).toBeGreaterThan(notes.right);

  // On hover the link glyph shows after them, and nothing moves.
  await row.hover();
  await expect.poll(() => drawn(row, "Link task")).toBe(true);
  const hovered = await icons(row);
  for (const i of rest) {
    expect(hovered.find((h) => h.name === i.name)!.left).toBeCloseTo(i.left, 0);
  }
});

/** Asserts the selected row's icons stay in its cell, dropping the hover-only ones first. */
async function expectFits(row: Locator, compact: boolean): Promise<void> {
  const cell = (await row.locator("xpath=ancestor::*[@data-day]").boundingBox())!;
  const all = await icons(row);
  const shown = all.filter((i) => i.shown);
  for (const i of shown) expect(i.right, i.name).toBeLessThanOrEqual(cell.x + cell.width + 0.5);
  const line = await row
    .locator(".line")
    .evaluate((l) => ({ ...l.getBoundingClientRect().toJSON(), scroll: l.scrollWidth }));
  expect(line.right).toBeLessThanOrEqual(cell.x + cell.width + 0.5);
  // The always-visible icons stay as long as any hover-only one does.
  const droppedVisible = all.some((i) => !i.shown && !i.quiet);
  if (droppedVisible) expect(shown.filter((i) => i.quiet)).toEqual([]);
  // The title never collapses into a column of letters: it wraps between words at most.
  const title = row.locator(".title");
  const { lines, words } = await title.evaluate((t) => ({
    lines: Math.round(
      t.getBoundingClientRect().height / parseFloat(getComputedStyle(t).lineHeight),
    ),
    words: t.textContent!.trim().split(/\s+/).length,
  }));
  expect(lines).toBeLessThanOrEqual(words);
  // In a compact row, nothing drops while the title still has room to give.
  if (compact && shown.length < all.length) {
    expect(await title.evaluate((t) => t.scrollWidth > t.clientWidth)).toBe(true);
  }
}

for (const view of [
  { key: "w", name: "Week view", widths: [1520, 1000, 760, 600] },
  { key: "m", name: "Month view", widths: [1600, 1200, 900, 700] },
] as const) {
  test(`the selected row's icons stay inside the ${view.name.toLowerCase()}'s cell`, async ({
    page,
  }) => {
    const id = await seedNotes(page, "Review the quarterly budget with finance", "Q4 numbers");
    await seedReminder(page, id, "2026-12-01T16:30:00+01:00");
    // A status tag and note take room from the title too.
    await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
    await setStatusNote(page, id, "Waiting on the finance team");
    await open(page);
    await page.keyboard.press(view.key);
    await expect(tab(page, view.name)).toHaveAttribute("aria-selected", "true");
    const row = cellRow(page, TUE, "Review the quarterly budget");
    await expect(row).toHaveAttribute("aria-selected", "true");
    for (const width of view.widths) {
      await page.setViewportSize({ width, height: 860 });
      await expect(row.getByRole("button", { name: /^Reminder / })).toBeVisible();
      await expectFits(row, view.key === "m");
      await row.hover();
      await expectFits(row, view.key === "m");
      await page.mouse.move(0, 0);
    }
  });
}

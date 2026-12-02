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

// Motion (AC-19): the rows that change place slide to it (FLIP, 160 ms, transform only) on a
// keyboard move, a drop, undo and a move from another client; with reduced motion they jump.
// The slides are Web Animations, read in the page with getAnimations() as the list changes.
import type { Page } from "@playwright/test";
import { addTasks, expect, settled, test } from "./fixtures";

/** A row's slide: its title and the running animation's timing and animated properties. */
type Slide = { title: string; duration: number; easing: string; props: string[] };

/**
 * Records, each time the list's rows change, the slides running on its rows; returns a reader
 * that takes the slides recorded so far, the most recent change last.
 */
async function watchSlides(page: Page): Promise<() => Promise<Slide[][]>> {
  await page.evaluate(() => {
    const list = document.querySelector('[role="listbox"]')!;
    const seen: Slide[][] = [];
    (window as unknown as { slides: Slide[][] }).slides = seen;
    // Svelte updates the rows and starts the slides in one task; this runs right after it.
    new MutationObserver(() => {
      const slides: Slide[] = [];
      for (const row of list.querySelectorAll<HTMLElement>("[data-id]")) {
        for (const a of row.getAnimations()) {
          const effect = a.effect as KeyframeEffect;
          const timing = effect.getComputedTiming();
          slides.push({
            title: row.querySelector('[id^="title-"]')?.textContent?.trim() ?? "",
            duration: Number(timing.duration),
            easing: effect.getTiming().easing ?? "",
            props: [
              ...new Set(
                effect
                  .getKeyframes()
                  .flatMap((k) =>
                    Object.keys(k).filter(
                      (p) => !["offset", "easing", "composite", "computedOffset"].includes(p),
                    ),
                  ),
              ),
            ],
          });
        }
      }
      seen.push(slides);
    }).observe(list, { childList: true });
  });
  return () =>
    page.evaluate(() => {
      const w = window as unknown as { slides: Slide[][] };
      return w.slides.splice(0);
    });
}

/** Opens today's list with the given tasks and leaves the new-task line, so keys reach the list. */
async function open(page: Page, ...titles: string[]) {
  await page.goto("/");
  await addTasks(page, ...titles);
  await page.getByRole("textbox", { name: "New task" }).blur();
}

/** The titles of the rows that slid at the last change of the list, sorted. */
async function slid(read: () => Promise<Slide[][]>): Promise<string[]> {
  const changes = await read();
  return (changes.at(-1) ?? []).map((s) => s.title).sort();
}

// AC-19: a keyboard move and its undo slide the rows that change place, 160 ms, transform only.
test("rows slide to their new places on a keyboard move and on undo", async ({ page }) => {
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");
  const read = await watchSlides(page);

  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("j");
  await page.keyboard.press("Alt+ArrowUp");
  await expect(rows).toHaveText(["B", "A", "C"]);
  const changes = await read();
  const last = changes.at(-1) ?? [];
  expect(last.map((s) => s.title).sort()).toEqual(["A", "B"]);
  for (const s of last) {
    expect(s.duration).toBe(160);
    expect(s.easing.replace(/\s/g, "")).toBe("cubic-bezier(0.2,0,0,1)");
    expect(s.props).toEqual(["transform"]);
  }
  await expect(rows.nth(0)).toBeFocused(); // the slide doesn't take the focus away

  // Undo once the rows are in place: rows still on their way only slide from where they are.
  await settled(page);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["A", "B", "C"]);
  expect(await slid(read)).toEqual(["A", "B"]);
});

// AC-19: a move from another client slides the rows that change place.
test("rows slide when another client moves a task", async ({ page }) => {
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");
  const ids = await rows.evaluateAll((els) => els.map((el) => (el as HTMLElement).dataset.id!));
  const read = await watchSlides(page);

  // Connect's JSON form of MoveTask, from a client other than the page: C goes first.
  const res = await page.request.post("/dayplan.v1.PlannerService/MoveTask", {
    data: { clientId: "e2e-other", taskId: ids[2], beforeTaskId: ids[0] },
  });
  expect(res.ok()).toBe(true);
  await expect(rows).toHaveText(["C", "A", "B"]);
  expect(await slid(read)).toEqual(["A", "B", "C"]);
});

// AC-19: on a drop the other rows slide out of the way; the dropped row lands where it was released.
test("a dropped row lands without a slide while the others make way", async ({ page }) => {
  await open(page, "A", "B", "C");
  const rows = page.getByRole("option");
  const read = await watchSlides(page);

  const from = (await rows.nth(2).boundingBox())!;
  const to = (await rows.nth(0).boundingBox())!;
  await page.mouse.move(from.x + 40, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + 44, from.y + from.height / 2 - 6, { steps: 4 });
  await page.mouse.move(to.x + 44, to.y + 4, { steps: 10 });
  await page.mouse.up();
  await expect(rows).toHaveText(["C", "A", "B"]);
  expect(await slid(read)).toEqual(["A", "B"]);
});

test.describe("with reduced motion", () => {
  test.use({ reducedMotion: "reduce" });

  // AC-19: with reduced motion the rows jump to their places without a slide.
  test("rows jump without a slide", async ({ page }) => {
    await open(page, "A", "B", "C");
    const rows = page.getByRole("option");
    const read = await watchSlides(page);

    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("Alt+ArrowDown");
    await expect(rows).toHaveText(["B", "A", "C"]);
    expect((await read()).flat()).toEqual([]);
    await page.keyboard.press("Meta+z");
    await expect(rows).toHaveText(["A", "B", "C"]);
    expect((await read()).flat()).toEqual([]);
  });
});

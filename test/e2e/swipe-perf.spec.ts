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

// The swipe budgets (swipe-navigation, tenet 9), measured in the page with 1,000 tasks over the
// loaded range, so today's list carries about 500 rows (the worst list) and the months are busy:
// - follow: the work the first wheel events of a swipe trigger (the handler, the update, and the
//   style and layout of the moved page) fits in one frame, under 16 ms, and the next frame shows
//   the page moved, with its neighbour (the peek, which mounts at the start of that frame);
// - commit: from the wheel event that crosses the threshold to the first animation frame that
//   shows the new page, under 50 ms (the view-switch budget, timed as calendar-perf.spec.ts does).
// Each swipe goes to the next page and back, so both directions land on today's ~500 rows once,
// either as the new page or as its peek. It needs real frames, so it runs without the fake clock
// and with the core on the wall clock. Tagged @perf: see README.md (Performance budgets).
import type { Page } from "@playwright/test";
import { localDay, open, seedBusy, tab } from "./calendar";
import { expect, reset, settled, SWIPE_GAP, test } from "./fixtures";

// No trace: recording one snapshots the whole DOM around every action, on the page's own main
// thread, so it would be measured as the app's frames (README, Performance budgets).
test.use({ fakeClock: false, trace: "off" });

/** The follow budget: one frame. */
const FOLLOW_MS = 16;
/** The commit budget: the view-switch budget. */
const COMMIT_MS = 50;

/** What one swipe cost: the follow work and the time to the new page's first frame, in ms. */
type Timing = { follow: number; followShown: boolean; commit: number };

/**
 * Swipes once towards `dir` with stamps from `t`, and times it: the first two events (4 + 10 px:
 * the axis locks and the page follows), at the start of a frame, are timed to the end of the
 * layout they cause, and checked on the next frame; right after it, the next events cross the
 * threshold (80 px), and are timed to the first frame that shows a new page: a new header label
 * and the live page's rows.
 */
async function timeSwipe(page: Page, dir: -1 | 1, t: number): Promise<Timing> {
  const timing = await page.locator("main").evaluate(
    async (main, { dir, t }) => {
      let stamp = t;
      const wheel = (dx: number) => {
        const ev = new WheelEvent("wheel", {
          deltaX: dir * dx,
          deltaMode: WheelEvent.DOM_DELTA_PIXEL,
          bubbles: true,
          cancelable: true,
        });
        Object.defineProperty(ev, "timeStamp", { value: stamp });
        stamp += 8;
        main.dispatchEvent(ev);
      };
      const frame = () => new Promise<number>((done) => requestAnimationFrame(done));
      const label = () =>
        [...document.querySelectorAll("header [aria-live]")].map((e) => e.textContent).join("|");
      const moved = () => {
        const slide = document.querySelector<HTMLElement>('[data-page="live"]')?.parentElement;
        const moving = !!slide?.style.transform || !!slide?.getAnimations().length;
        return moving && !!document.querySelector('[data-page="peek"]');
      };

      // Follow: input at the start of a frame; the work runs to the end of its layout.
      await frame();
      const before = label();
      const at = performance.now();
      wheel(4);
      wheel(10);
      await new Promise<void>((done) => queueMicrotask(done)); // the update's flush
      document.querySelector('[data-page="live"]')?.getBoundingClientRect(); // style + layout
      const follow = performance.now() - at;
      await frame();
      const followShown = moved();

      // Commit, as input between frames: 18 + 26 + 30 px cross the threshold at 88 px.
      await new Promise((done) => setTimeout(done));
      const from = performance.now();
      for (const dx of [18, 26, 30]) wheel(dx);
      const shown = () =>
        label() !== before && !!document.querySelector('[data-page="live"] [role=option]');
      let commit = -1;
      for (let i = 0; i < 30 && commit < 0; i++) {
        await frame();
        if (shown()) commit = performance.now() - from;
      }
      return { follow, followShown, commit };
    },
    { dir, t },
  );
  await settled(page);
  return timing;
}

// With 1,000 tasks over the loaded range, a swipe follows the fingers within one frame and shows
// the new page within 50 ms, in the list (today's ~500 rows) and in a busy month.
test("swipes follow within a frame and page within 50 ms", { tag: "@perf" }, async ({ page }) => {
  const now = new Date();
  await reset(page, now.toISOString());
  await seedBusy(page, now);
  await open(page);
  await expect(
    page.getByRole("listbox", { name: "Tasks" }).getByRole("option").first(),
  ).toBeVisible();
  const today = localDay(now);

  const timings: Record<string, Timing> = {};
  let t = 1000;
  const run = async (name: string) => {
    for (const dir of [1, -1] as const) {
      const key = `${name} ${dir > 0 ? "next" : "back"}`;
      timings[key] = await timeSwipe(page, dir, t);
      t += 1000 + SWIPE_GAP; // a new gesture, well past the last one's stamps
    }
  };
  // Twice round, so the second lap measures swipes with every view's code already loaded.
  for (const lap of [1, 2]) {
    await run(`list ${lap}`);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(/./);
    await page.keyboard.press("m");
    await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
    await expect(page.locator(`[data-page="live"] [data-day="${today}"]`)).toBeVisible();
    await run(`month ${lap}`);
    await page.keyboard.press("Shift+L");
    await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  }

  test.info().annotations.push({
    type: "swipe budgets",
    description: Object.entries(timings)
      .map(([k, v]) => `${k}: follow ${v.follow.toFixed(1)} ms, commit ${v.commit.toFixed(1)} ms`)
      .join("; "),
  });
  for (const [name, v] of Object.entries(timings)) {
    expect(v.followShown, `${name}: the next frame shows the page moved`).toBe(true);
    expect(v.follow, `${name} follow (ms)`).toBeLessThanOrEqual(FOLLOW_MS);
    expect(v.commit, `${name} commit (ms)`).toBeGreaterThanOrEqual(0);
    expect(v.commit, `${name} commit (ms)`).toBeLessThanOrEqual(COMMIT_MS);
  }
});

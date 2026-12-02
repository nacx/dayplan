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

// The view-switch budget (calendar-views AC-6), measured in the page: with 1,000 tasks over the
// loaded range, each switch between list, week and month must be on screen within 50 ms of the
// key press. The time runs from the keydown to the end of the first animation frame that shows
// the new view. It needs real frames, so it runs without the fake clock and with the core on the
// wall clock. Tagged @perf: see README.md (Performance budgets). `test.fixme` until slice 8.
import type { Page } from "@playwright/test";
import { open, slice, tab } from "./calendar";
import { expect, reset, SEED, test } from "./fixtures";

test.use({ fakeClock: false });

/** Tasks seeded: the size the budget is stated for. */
const TASKS = 1000;
/** Days the tasks are spread over, centred on today: inside the loaded ±42-day range. */
const SPAN = 70;
/** The view-switch budget (tenet 9). */
const BUDGET_MS = 50;

/** Today on the wall clock, as "YYYY-MM-DD" in the browser's time zone. */
function localDay(d: Date): string {
  const p = (v: number) => String(v).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** Adds TASKS tasks through the API, spread over SPAN days around today, a few at a time. */
async function seed(page: Page, today: Date) {
  const calls: Promise<void>[] = [];
  for (let i = 0; i < TASKS; i++) {
    const d = new Date(today);
    d.setDate(d.getDate() + (i % SPAN) - SPAN / 2);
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

/** The view a switch goes to, and the today it must show. */
type Target = { view: "list" | "week" | "month"; today: string };

/**
 * Presses `key` and resolves with the ms from its keydown to the end of the first animation
 * frame that shows the target view with today's tasks: the list's rows, the seven week cells
 * with today's rows, or a month grid (28 to 42 cells) with today's rows.
 */
async function timeSwitch(page: Page, key: string, target: Target): Promise<number> {
  await page.evaluate(({ view, today }) => {
    const w = window as unknown as { switched: Promise<number> };
    const shown = () => {
      const cells = document.querySelectorAll("[data-day]").length;
      const todays = document.querySelector(`[data-day="${today}"] [role=option]`);
      if (view === "list") {
        return (
          cells === 0 &&
          !!document.querySelector('[role=listbox][aria-label="Tasks"] [role=option]')
        );
      }
      return !!todays && (view === "week" ? cells === 7 : cells >= 28);
    };
    w.switched = new Promise((resolve) => {
      window.addEventListener(
        "keydown",
        () => {
          const at = performance.now();
          const check = () => {
            if (shown()) resolve(performance.now() - at);
            else requestAnimationFrame(check);
          };
          requestAnimationFrame(check);
        },
        { capture: true, once: true },
      );
    });
  }, target);
  await page.keyboard.press(key);
  return page.evaluate(() => (window as unknown as { switched: Promise<number> }).switched);
}

// AC-6: with 1,000 tasks over the loaded range, list → week → month → list each render within 50 ms.
test.fixme("view switches render within 50 ms", { tag: "@perf", ...slice(8) }, async ({ page }) => {
  const now = new Date();
  await reset(page, now.toISOString());
  await seed(page, now);
  const today = localDay(now);
  await open(page);
  await expect(
    page.getByRole("listbox", { name: "Tasks" }).getByRole("option").first(),
  ).toBeVisible();

  const timings: Record<string, number> = {};
  // Twice round, so the second lap measures switches with every view's code already loaded.
  for (const lap of [1, 2]) {
    timings[`list→week ${lap}`] = await timeSwitch(page, "w", { view: "week", today });
    await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
    timings[`week→month ${lap}`] = await timeSwitch(page, "m", { view: "month", today });
    await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
    timings[`month→list ${lap}`] = await timeSwitch(page, "Shift+L", { view: "list", today });
    await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  }

  test.info().annotations.push({
    type: "AC-6",
    description: Object.entries(timings)
      .map(([k, v]) => `${k}: ${v.toFixed(1)} ms`)
      .join("; "),
  });
  for (const [name, ms] of Object.entries(timings)) {
    expect(ms, `${name} (ms)`).toBeLessThanOrEqual(BUDGET_MS);
  }
});

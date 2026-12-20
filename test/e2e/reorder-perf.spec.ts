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

// The drag performance budget (AC-20, and subtasks' 60 fps for a parent dragged with its block),
// measured in the page: WebKit has no tracing protocol, so the spec samples the gaps between
// animation frames while a row is dragged over 200 rows, and checks the drop is on screen by the
// next frame. It needs real frames, so it runs without the
// fake clock (which drives requestAnimationFrame from its own timers) and with the core on the
// wall clock, so both agree on today. Tagged @perf: see README.md (Performance budgets).
import type { Page } from "@playwright/test";
import { answers, expect, reset, test } from "./fixtures";

// No trace: recording one snapshots the whole DOM around every action, on the page's own main
// thread, so it would be measured as the app's frames (README, Performance budgets).
test.use({ fakeClock: false, trace: "off" });

/** Rows in the list: the size the budget is stated for. */
const ROWS = 200;
/** Pointer moves over the list during the drag. */
const STEPS = 60;
/**
 * The longest gap allowed between two frames while dragging. 60 fps is a frame every 16.7 ms;
 * the sampler only sees whole frames, so one dropped frame (a gap of two) is tolerated for the
 * browser's own hiccups, and anything longer is a frame our handlers blew.
 */
const MAX_GAP_MS = 2 * (1000 / 60) - 1;

/** Adds `n` tasks to today through the API, as another client would, faster than typing them. */
async function seed(page: Page, n: number) {
  for (let i = 1; i <= n; i++) {
    const res = await page.request.post("/dayplan.v1.PlannerService/AddTask", {
      data: { clientId: "e2e-seed", title: `Task ${String(i).padStart(3, "0")}` },
    });
    expect(res.ok()).toBe(true);
  }
}

/** Adds `parents` tasks with `kids` subtasks each to today through the API. */
async function seedTree(page: Page, parents: number, kids: number) {
  const add = async (title: string, parentTaskId?: string) => {
    const res = await page.request.post("/dayplan.v1.PlannerService/AddTask", {
      data: { clientId: "e2e-seed", title, parentTaskId },
    });
    expect(res.ok()).toBe(true);
    return ((await res.json()) as { task: { id: string } }).task.id;
  };
  for (let i = 1; i <= parents; i++) {
    const p = await add(`Task ${String(i).padStart(3, "0")}`);
    for (let j = 1; j <= kids; j++) await add(`Step ${i}.${j}`, p);
  }
}

/** Starts recording the time of every animation frame, until `stopFrames`. */
async function startFrames(page: Page) {
  await page.evaluate(() => {
    const w = window as unknown as { frames_: number[]; framing: boolean };
    w.frames_ = [];
    w.framing = true;
    const tick = (t: number) => {
      w.frames_.push(t);
      if (w.framing) requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
}

/** Waits for the page's next animation frame. */
async function nextFrame(page: Page) {
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(resolve)));
}

/** Stops recording frames and returns the gaps between them, in ms. */
async function stopFrames(page: Page): Promise<number[]> {
  return page.evaluate(() => {
    const w = window as unknown as { frames_: number[]; framing: boolean };
    w.framing = false;
    return w.frames_.slice(1).map((t, i) => t - w.frames_[i]);
  });
}

/**
 * Watches the next drop: resolves, once the frame after it has run, with whether the list showed
 * `id` first by then and how long the drop's frame took from the drop event.
 */
async function watchDrop(page: Page, id: string) {
  await page.evaluate((id) => {
    const w = window as unknown as { dropped: Promise<{ first: boolean; ms: number }> };
    w.dropped = new Promise((resolve) => {
      window.addEventListener(
        "drop",
        () => {
          const at = performance.now();
          requestAnimationFrame(() => {
            const first = document.querySelector<HTMLElement>("[role=listbox] [data-id]");
            resolve({ first: first?.dataset.id === id, ms: performance.now() - at });
          });
        },
        { capture: true, once: true },
      );
    });
  }, id);
  return () =>
    page.evaluate(
      () => (window as unknown as { dropped: Promise<{ first: boolean; ms: number }> }).dropped,
    );
}

// AC-20: dragging over 200 tasks keeps 60 fps, and the drop is on screen by the next frame.
test("dragging over 200 tasks keeps up with the frame rate", { tag: "@perf" }, async ({ page }) => {
  await reset(page, new Date().toISOString());
  await seed(page, ROWS);
  const moved = answers(page, "MoveTask");
  // Tall enough that the sweep below stays clear of the list's bottom edge, where a drag
  // scrolls the list instead (calendar-views AC-29).
  await page.setViewportSize({ width: 1280, height: 1300 });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveCount(ROWS);

  // Drag the 13th row up to the top of the list, over the 12 rows above it.
  const row = rows.nth(12);
  const id = (await row.getAttribute("data-id"))!;
  const from = (await row.boundingBox())!;
  const to = (await rows.nth(0).boundingBox())!;
  await page.mouse.move(from.x + 40, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + 44, from.y + from.height / 2 - 6, { steps: 4 });

  // Down eight rows and back up to the top of the list, one pointer move a frame as a hand
  // would: the drop indicator crosses a row every few frames.
  const x = to.x + 44;
  const start = from.y + from.height / 2 - 6;
  const [bottom, top] = [from.y + from.height * 8, to.y + 4];
  const half = STEPS / 2;
  await startFrames(page);
  for (let i = 1; i <= STEPS; i++) {
    const y =
      i <= half
        ? start + ((bottom - start) * i) / half
        : bottom + ((top - bottom) * (i - half)) / half;
    await page.mouse.move(x, y);
    await nextFrame(page);
  }
  const gaps = await stopFrames(page);
  // WebKit reports a drag's pointer moves one move late: one more lands the last one.
  await page.mouse.move(x, top + 1);
  await expect(rows.first()).toHaveClass(/drop-top/);

  const dropped = await watchDrop(page, id);
  await page.mouse.up();
  const drop = await dropped();
  await expect(rows.first()).toHaveAttribute("data-id", id);

  const worst = Math.max(...gaps);
  test.info().annotations.push({
    type: "AC-20",
    description: `${gaps.length} frames while dragging, worst gap ${worst.toFixed(1)} ms; drop frame ${drop.ms.toFixed(1)} ms`,
  });
  expect(gaps.length, "frames sampled while dragging").toBeGreaterThan(STEPS / 2);
  expect(worst, "longest gap between frames while dragging (ms)").toBeLessThanOrEqual(MAX_GAP_MS);
  expect(drop.first, "the dropped row is first in the frame after the drop").toBe(true);
  expect(drop.ms, "time from the drop to its frame (ms)").toBeLessThanOrEqual(MAX_GAP_MS);
  await expect.poll(moved).toBe(1);
});

// Subtasks: dragging a parent with its block over 200 rows (tops and subtasks, over the right part
// where a make-child zone would be) keeps 60 fps, and the block's drop is on screen by the next
// frame.
test(
  "dragging a parent block over 200 rows keeps up with the frame rate",
  { tag: "@perf" },
  async ({ page }) => {
    await reset(page, new Date().toISOString());
    await seedTree(page, ROWS / 5, 4);
    const moved = answers(page, "MoveTask");
    // Tall enough that the block and the sweep below it stay clear of the list's bottom edge,
    // where a drag scrolls the list instead (calendar-views AC-29).
    await page.setViewportSize({ width: 1280, height: 1300 });
    await page.goto("/");
    const rows = page.getByRole("option");
    await expect(rows).toHaveCount(ROWS);

    // Drag the fourth parent (row 16, its block below it) up to the top of the list.
    const row = rows.nth(15);
    const id = (await row.getAttribute("data-id"))!;
    const from = (await row.boundingBox())!;
    const to = (await rows.nth(0).boundingBox())!;
    await page.mouse.move(from.x + 40, from.y + from.height / 2);
    await page.mouse.down();
    await page.mouse.move(from.x + 44, from.y + from.height / 2 - 6, { steps: 4 });
    await expect(rows.nth(16)).toHaveClass(/dragging/);

    const x = to.x + to.width * 0.75;
    const start = from.y + from.height / 2 - 6;
    const [bottom, top] = [from.y + from.height * 8, to.y + 4];
    const half = STEPS / 2;
    await startFrames(page);
    for (let i = 1; i <= STEPS; i++) {
      const y =
        i <= half
          ? start + ((bottom - start) * i) / half
          : bottom + ((top - bottom) * (i - half)) / half;
      await page.mouse.move(x, y);
      await nextFrame(page);
    }
    const gaps = await stopFrames(page);
    // WebKit reports a drag's pointer moves one move late: one more lands the last one.
    await page.mouse.move(x, top + 1);
    await expect(rows.first()).toHaveClass(/drop-top/);

    const dropped = await watchDrop(page, id);
    await page.mouse.up();
    const drop = await dropped();
    await expect(rows.first()).toHaveAttribute("data-id", id);
    await expect(rows.nth(1)).toHaveText("Step 4.1");

    const worst = Math.max(...gaps);
    test.info().annotations.push({
      type: "subtasks",
      description: `${gaps.length} frames while dragging a block, worst gap ${worst.toFixed(1)} ms; drop frame ${drop.ms.toFixed(1)} ms`,
    });
    expect(gaps.length, "frames sampled while dragging").toBeGreaterThan(STEPS / 2);
    expect(worst, "longest gap between frames while dragging (ms)").toBeLessThanOrEqual(MAX_GAP_MS);
    expect(drop.first, "the dropped parent is first in the frame after the drop").toBe(true);
    expect(drop.ms, "time from the drop to its frame (ms)").toBeLessThanOrEqual(MAX_GAP_MS);
    await expect.poll(moved).toBe(1);
  },
);

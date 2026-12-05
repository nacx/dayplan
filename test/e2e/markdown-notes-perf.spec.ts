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

// The notes rendering budget (markdown-notes AC-20), measured in the page: rendering notes of
// 10,000 characters must take under one frame (16 ms), and notes at the 100,000-code-point
// limit under 50 ms, both on expand (Shift+Enter) and on leaving the field (Esc). The time runs
// from the keydown to the moment the rendered notes are in the document with their layout done
// (a forced layout in the first mutation callback that sees them), so it measures the work and
// not the wait for the next frame. It needs real timers, so it runs without the fake clock and
// with the core on the wall clock. Tagged @perf: see README.md (Performance budgets).
import type { Page } from "@playwright/test";
import { open } from "./calendar";
import { expect, reset, rpc, SEED, seedTask, test } from "./fixtures";

test.use({ fakeClock: false });

/** Laps per size; the median is checked, so one slow lap from the machine doesn't fail it. */
const LAPS = 5;
/** How long a lap waits for the rendered notes before it reports that they never appeared. */
const GIVE_UP_MS = 3000;

/** Notes of exactly `n` characters (ASCII, so as many code points) in realistic Markdown. */
function notesOf(n: number): string {
  const block = [
    "## Section heading",
    "",
    "Some **bold** words, some *emphasis*, `inline code` and a [link](https://example.com/x).",
    "",
    "- [ ] an open task item",
    "- [x] a done task item",
    "  - a nested bullet with https://example.com/auto",
    "",
    "> a quoted line of text",
    "",
    "| col a | col b | col c |",
    "| ----- | ----- | ----- |",
    "| one   | two   | three |",
    "",
    "```",
    "const code = block(of, text);",
    "```",
    "",
    "",
  ].join("\n");
  return block.repeat(Math.ceil(n / block.length)).slice(0, n);
}

/**
 * Presses `key` and resolves with the ms from its keydown to the moment the rendered notes are
 * in the document, filled, with layout forced; null when they don't appear within GIVE_UP_MS.
 */
async function timeRender(page: Page, key: string): Promise<number> {
  await page.evaluate((giveUp) => {
    const w = window as unknown as { renderedIn: Promise<number | null> };
    const find = () => document.querySelector('[role="group"][aria-label="Notes"]');
    w.renderedIn = new Promise((resolve) => {
      window.addEventListener(
        "keydown",
        () => {
          const at = performance.now();
          const obs = new MutationObserver(() => {
            const el = find();
            if (!el || el.childElementCount === 0) return;
            el.getBoundingClientRect();
            void document.body.offsetHeight;
            obs.disconnect();
            resolve(performance.now() - at);
          });
          obs.observe(document.body, { childList: true, subtree: true });
          setTimeout(() => {
            obs.disconnect();
            resolve(null);
          }, giveUp);
        },
        { capture: true, once: true },
      );
    });
  }, GIVE_UP_MS);
  await page.keyboard.press(key);
  const ms = await page.evaluate(
    () => (window as unknown as { renderedIn: Promise<number | null> }).renderedIn,
  );
  expect(ms, `the rendered notes appear after ${key}`).not.toBeNull();
  return ms as number;
}

/** The median of `xs`. */
function median(xs: number[]): number {
  const s = [...xs].sort((a, b) => a - b);
  return s[Math.floor(s.length / 2)];
}

for (const [label, size, budget] of [
  ["10,000 characters", 10_000, 16],
  ["100,000 code points", 100_000, 50],
] as const) {
  // AC-20: notes of this size render within the budget on expand and on leaving the field.
  test(
    `AC-20: notes of ${label} render within ${budget} ms`,
    { tag: "@perf" },
    async ({ page }) => {
      await reset(page, new Date().toISOString());
      const id = await seedTask(page, "Long notes");
      await rpc(page, "UpdateTask", {
        clientId: SEED,
        task: { id, notes: notesOf(size) },
        updateMask: "notes",
      });
      await open(page);
      const row = page.getByRole("listbox", { name: "Tasks" }).getByRole("option");
      await expect(row).toHaveCount(1);
      await page.keyboard.press("j");
      const view = page.getByRole("group", { name: "Notes", exact: true });
      const field = page.getByRole("textbox", { name: "Notes", exact: true });

      const expand: number[] = [];
      const leave: number[] = [];
      for (let lap = 0; lap < LAPS; lap++) {
        expand.push(await timeRender(page, "Shift+Enter"));
        await expect(view).toBeFocused();
        await page.keyboard.press("Enter");
        await expect(field).toBeFocused();
        leave.push(await timeRender(page, "Escape"));
        await expect(view).toBeFocused();
        await page.keyboard.press("Escape");
        await expect(view).toHaveCount(0);
      }

      test.info().annotations.push({
        type: "AC-20",
        description:
          `expand: ${expand.map((v) => v.toFixed(1)).join(", ")} ms; ` +
          `leave: ${leave.map((v) => v.toFixed(1)).join(", ")} ms`,
      });
      expect(median(expand), `expand median (ms)`).toBeLessThan(budget);
      expect(median(leave), `leave median (ms)`).toBeLessThan(budget);
    },
  );
}

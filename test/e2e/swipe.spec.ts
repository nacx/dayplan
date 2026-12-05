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

// Swipe navigation (swipe-navigation AC-1..AC-17): a horizontal swipe pages exactly like ← / →
// and the ‹ › header buttons, one page per gesture, never while dragging, over a focused text
// field or over a popover; and the keys and buttons play the same page slide as a swipe.
//
// Swipes are bursts of synthetic wheel events with stamped timestamps (`swipe`, `swipeOnce`,
// `longSwipe`, `shortSwipe` in fixtures.ts); the scroll cases (AC-9, AC-10) use the trusted
// `page.mouse.wheel`, so the default scroll really happens.
//
// What these specs rely on in the UI, besides calendar.ts's contract:
// - the paged part of each view (the list's rows, the week's columns, the month's weeks) is the
//   element `[data-page="live"]`; while a page moves, the neighbouring page is rendered beside it
//   as `[data-page="peek"]` (inert, aria-hidden), and both move together inside one element that
//   slides with a `transform` Web Animation. At rest there is no peek;
// - after a page change the peek is the old page, on the side it leaves towards;
// - `--motion` (160 ms) and `--ease` time the slide; under reduced motion nothing slides and no
//   peek is ever shown.
import type { Locator, Page } from "@playwright/test";
import {
  cellDays,
  daysBetween,
  header,
  inflight,
  listRows,
  MON,
  open,
  region,
  scrollTops,
  selectedRow,
  SUN,
  THU,
  TUE,
  WED,
} from "./calendar";
import {
  expect,
  longSwipe,
  moveTo,
  pointOf,
  press,
  seedTask,
  setDelay,
  settled,
  shortSwipe,
  swipe,
  swipeIdle,
  SWIPE_GAP,
  swipeOnce,
  test,
} from "./fixtures";

/** The days of the week containing NOW, Monday to Sunday. */
const WEEK = daysBetween(MON, SUN);
/** The days of December 2026's month grid: Monday 30 November to Sunday 3 January. */
const DECEMBER = daysBetween(MON, "2027-01-03");

/** The list's day heading ("Tue, Dec 1"). */
function heading(page: Page): Locator {
  return page.getByRole("heading");
}

/** The live page (the paged part of the view on screen). */
function live(page: Page): Locator {
  return page.locator('[data-page="live"]');
}

/** The neighbouring page shown beside the live one while a page moves. */
function peek(page: Page): Locator {
  return page.locator('[data-page="peek"]');
}

/** Opens the app on the week of NOW. */
async function openWeek(page: Page): Promise<void> {
  await open(page);
  await page.keyboard.press("w");
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
}

/** Opens the app on the month of NOW. */
async function openMonth(page: Page): Promise<void> {
  await open(page);
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/December\s*2026/);
}

/** Waits until no snapshot read is in flight (the initial load and the prefetch are done). */
async function loaded(page: Page, snapshots: () => number): Promise<void> {
  await expect.poll(snapshots, { timeout: 10_000 }).toBe(0);
}

/** Everything a page change can affect that the user sees, read once the page is at rest. */
type ViewState = {
  header: string;
  heading: string[];
  rows: string[];
  days: string[];
  focused: string[];
  selected: string[];
  expanded: number;
};

/** Reads the view's state once every motion has finished. */
async function state(page: Page): Promise<ViewState> {
  await settled(page);
  await expect(peek(page)).toHaveCount(0);
  return {
    header: (await header(page).innerText()).replace(/\s+/g, " "),
    heading: await heading(page).allInnerTexts(),
    rows: await listRows(page).allInnerTexts(),
    days: await cellDays(page),
    focused: await page
      .locator("[data-day].selected")
      .evaluateAll((els) => els.map((e) => e.getAttribute("data-day")!)),
    selected: await selectedRow(page).allInnerTexts(),
    expanded: await page.locator("[data-day]").getByRole("button", { expanded: true }).count(),
  };
}

/** The keys' result from the same start: undoes the swipe's step with `back`, then presses `key`. */
async function sameAsKeys(page: Page, back: string, key: string): Promise<void> {
  const swiped = await state(page);
  await page.keyboard.press(back);
  await page.keyboard.press(key);
  expect(await state(page)).toEqual(swiped);
}

/** A page slide: where the peek sat, what it showed, and the animations that moved the page. */
type Motion = {
  /** -1: the peek sat left of the live page; 1: right of it. */
  side: number;
  /** The peek's days (week and month) and text (list). */
  days: string[];
  text: string;
  /** The animations running on the live page or an element around it, one frame after. */
  slides: { duration: number; easing: string; props: string[] }[];
};

/**
 * Records every peek that appears (a page starting to move), one frame after it appears; returns
 * a reader that takes the motions recorded so far.
 */
async function watchMotion(page: Page): Promise<() => Promise<Motion[]>> {
  await page.evaluate(() => {
    const seen: Motion[] = [];
    (window as unknown as { motions: Motion[] }).motions = seen;
    const record = (p: Element) => {
      const l = document.querySelector('[data-page="live"]');
      if (!l) return;
      const slides = document
        .getAnimations()
        .filter((a) => {
          const target = (a.effect as KeyframeEffect | null)?.target;
          return target instanceof Element && target.contains(l);
        })
        .map((a) => {
          const effect = a.effect as KeyframeEffect;
          return {
            duration: Number(effect.getComputedTiming().duration),
            easing: (effect.getTiming().easing ?? "").replace(/\s/g, ""),
            props: [
              ...new Set(
                effect
                  .getKeyframes()
                  .flatMap((k) =>
                    Object.keys(k).filter(
                      (key) => !["offset", "easing", "composite", "computedOffset"].includes(key),
                    ),
                  ),
              ),
            ],
          };
        });
      seen.push({
        side: Math.sign(p.getBoundingClientRect().x - l.getBoundingClientRect().x),
        days: [...p.querySelectorAll("[data-day]")].map((e) => e.getAttribute("data-day")!),
        text: p.textContent ?? "",
        slides,
      });
    };
    new MutationObserver((changes) => {
      for (const c of changes) {
        for (const n of c.addedNodes) {
          if (!(n instanceof Element)) continue;
          const p = n.matches('[data-page="peek"]') ? n : n.querySelector('[data-page="peek"]');
          if (p) requestAnimationFrame(() => record(p));
        }
      }
    }).observe(document.body, { childList: true, subtree: true });
  });
  return () => page.evaluate(() => (window as unknown as { motions: Motion[] }).motions.splice(0));
}

/** The motions recorded since the last read, once at least `n` of them are in. */
async function motions(read: () => Promise<Motion[]>, n: number): Promise<Motion[]> {
  const got: Motion[] = [];
  await expect
    .poll(async () => got.push(...(await read())) && got.length)
    .toBeGreaterThanOrEqual(n);
  return got;
}

/** The animations running now on the live page or around it. */
function pageAnimations(page: Page): Promise<number> {
  return page.evaluate(() => {
    const l = document.querySelector('[data-page="live"]');
    return document.getAnimations().filter((a) => {
      const target = (a.effect as KeyframeEffect | null)?.target;
      return l && target instanceof Element && target.contains(l);
    }).length;
  });
}

/** How far an element is from the nearest edge of each box that clips it, left and right, in px. */
function clipRoom(el: Locator): Promise<{ left: number; right: number }> {
  return el.evaluate((e) => {
    const r = e.getBoundingClientRect();
    let [left, right] = [Infinity, Infinity];
    for (let a = e.parentElement; a; a = a.parentElement) {
      if (getComputedStyle(a).overflowX === "visible") continue;
      const b = a.getBoundingClientRect();
      left = Math.min(left, r.left - b.left);
      right = Math.min(right, b.right - r.right);
    }
    return { left, right };
  });
}

/** The --space-1 token, in px. */
function space1(page: Page): Promise<number> {
  return page.evaluate(() =>
    parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--space-1")),
  );
}

/** Waits for `n` animation frames. */
function frames(page: Page, n: number): Promise<void> {
  return page.evaluate(async (n) => {
    for (let i = 0; i < n; i++) await new Promise((done) => requestAnimationFrame(done));
  }, n);
}

// AC-1: in the list on Tuesday 2026-12-01, one swipe "next" shows Wednesday 2026-12-02 with its
// tasks, exactly as →.
test("AC-1: a swipe next in the list shows the next day", async ({ page }) => {
  await seedTask(page, "Tuesday thing", TUE);
  await seedTask(page, "Wednesday errand", WED);
  await open(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");

  await swipeOnce(page, 1);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await expect(listRows(page)).toHaveText(["Wednesday errand"]);
  await sameAsKeys(page, "ArrowLeft", "ArrowRight");
});

// AC-2: in the list on Tuesday 2026-12-01, one swipe "previous" shows Monday 2026-11-30, exactly
// as ←.
test("AC-2: a swipe previous in the list shows the previous day", async ({ page }) => {
  await open(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");

  await swipeOnce(page, -1);
  await expect(heading(page)).toHaveText("Yesterday, Nov 30");
  await sameAsKeys(page, "ArrowRight", "ArrowLeft");
});

// AC-3: in the week of 2026-11-30, a swipe "next" shows the week of 2026-12-07, a swipe
// "previous" the week of 2026-11-30 again, exactly as → and ←.
test("AC-3: swipes step the week view by a week each way", async ({ page }) => {
  await seedTask(page, "Next Tuesday", "2026-12-08");
  await openWeek(page);

  await swipeOnce(page, 1);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await expect.poll(() => cellDays(page)).toEqual(daysBetween("2026-12-07", "2026-12-13"));
  await expect(page.getByRole("option").filter({ hasText: "Next Tuesday" })).toBeVisible();
  await sameAsKeys(page, "ArrowLeft", "ArrowRight");

  await swipeOnce(page, -1);
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await expect.poll(() => cellDays(page)).toEqual(WEEK);
  await sameAsKeys(page, "ArrowRight", "ArrowLeft");
});

// AC-4: in the month view on December 2026, focused on the 31st, a swipe "next" then two
// "previous" show January 2027 (31st), December 2026 (31st), then November 2026 with the focus
// clamped to the 30th: the same months and focused days as → ← ←.
test("AC-4: swipes step the month view and clamp the focused day", async ({ page }) => {
  /** Opens December 2026 focused on the 31st. */
  const start = async () => {
    await openMonth(page);
    for (let i = 0; i < 4; i++) await page.keyboard.press("Shift+ArrowDown");
    for (let i = 0; i < 2; i++) await page.keyboard.press("Shift+ArrowRight");
    await expect(page.locator('[data-day="2026-12-31"]')).toHaveClass(/\bselected\b/);
  };
  const want = [
    [/January\s*2027/, "2027-01-31"],
    [/December\s*2026/, "2026-12-31"],
    [/November\s*2026/, "2026-11-30"],
  ] as const;

  await start();
  const swiped: ViewState[] = [];
  for (const [i, dir] of ([1, -1, -1] as const).entries()) {
    await swipeOnce(page, dir);
    await expect(header(page)).toContainText(want[i][0]);
    await expect(page.locator("[data-day].selected")).toHaveAttribute("data-day", want[i][1]);
    swiped.push(await state(page));
  }

  await start();
  for (const [i, key] of (["ArrowRight", "ArrowLeft", "ArrowLeft"] as const).entries()) {
    await page.keyboard.press(key);
    expect(await state(page)).toEqual(swiped[i]);
  }
});

// AC-5: a positive horizontal delta shows the next page and a negative one the previous page.
test("AC-5: the sign of the horizontal delta picks the direction", async ({ page }) => {
  await openWeek(page);
  const burst = (sign: number) =>
    [6, 14, 24, 30, 24, 14, 6].map((dx): [number, number] => [sign * dx, 0]);

  await swipe(page, burst(1));
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await swipe(page, burst(-1));
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await swipe(page, burst(-1));
  await expect(header(page)).toContainText("Nov 23 – 29, 2026");
});

// AC-6: one long, fast swipe (momentum included, many times the threshold) moves exactly one
// page, in every view, both ways.
test("AC-6: a long fast swipe moves exactly one page", async ({ page }) => {
  await open(page);
  await longSwipe(page, 1);
  await swipeIdle(page);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await longSwipe(page, -1);
  await swipeIdle(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");

  await page.keyboard.press("w");
  await longSwipe(page, 1);
  await swipeIdle(page);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");

  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/December\s*2026/);
  await longSwipe(page, 1);
  await swipeIdle(page);
  await expect(header(page)).toContainText(/January\s*2027/);
  await longSwipe(page, -1);
  await swipeIdle(page);
  await expect(header(page)).toContainText(/December\s*2026/);
});

// AC-7: three swipes "next" in quick succession, each starting while the previous one's momentum
// is still arriving, move three pages; a swipe "previous" during the momentum moves back one.
test("AC-7: consecutive swipes each move one page", async ({ page }) => {
  await open(page);

  // Each burst ends with its momentum still arriving; the next one starts just past the pause.
  await swipeOnce(page, 1);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await swipeOnce(page, 1);
  await expect(heading(page)).toContainText("Dec 3");
  await swipeOnce(page, 1);
  await expect(heading(page)).toContainText("Dec 4");
  await swipeOnce(page, -1);
  await expect(heading(page)).toContainText("Dec 3");

  // And back to back, with no check in between.
  const first = await swipeOnce(page, 1);
  const second = await swipeOnce(page, 1, { t: first.end + SWIPE_GAP });
  await swipeOnce(page, 1, { t: second.end + SWIPE_GAP });
  await expect(heading(page)).toContainText("Dec 6");
});

// AC-8: a horizontal movement under the threshold doesn't change page; the page follows it and
// then settles back to rest, with no neighbouring page left.
test("AC-8: a short sideways movement settles back", async ({ page }) => {
  await seedTask(page, "Stay here", TUE);
  await open(page);
  const before = (await live(page).boundingBox())!;

  const burst = await shortSwipe(page, 1);
  expect(burst.shift).not.toBe(0); // feedback within one frame
  await swipeIdle(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await expect(listRows(page)).toHaveText(["Stay here"]);
  await expect(peek(page)).toHaveCount(0);
  expect((await live(page).boundingBox())!.x).toBe(before.x);

  // The same in the month view, the other way.
  await page.keyboard.press("m");
  const month = (await live(page).boundingBox())!;
  await shortSwipe(page, -1);
  await swipeIdle(page);
  await expect(header(page)).toContainText(/December\s*2026/);
  await expect(peek(page)).toHaveCount(0);
  expect((await live(page).boundingBox())!.x).toBe(month.x);
});

// The neighbouring page of an empty day shows the day's empty message while it slides in, so the
// page looks the same once it settles.
test("an empty day's peek shows its empty message", async ({ page }) => {
  await seedTask(page, "Stay here", TUE);
  await open(page);

  await shortSwipe(page, 1);
  await expect(peek(page)).toHaveText("Nothing planned for tomorrow.");
  await swipeIdle(page);
  await shortSwipe(page, -1);
  await expect(peek(page)).toHaveText("Nothing planned for yesterday.");
  await swipeIdle(page);
  await expect(peek(page)).toHaveCount(0);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
});

/** Scrolls with one trusted wheel event over `scroller` and waits until it moved and stopped. */
async function wheelOver(page: Page, scroller: Locator, dx: number, dy: number): Promise<void> {
  const box = (await scroller.boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.wheel(dx, dy);
  let last = -1;
  await expect
    .poll(async () => {
      const now = await scroller.evaluate((el) => el.scrollTop);
      const still = now > 0 && now === last;
      last = now;
      return still;
    })
    .toBe(true);
}

// AC-9: a mostly vertical gesture with a little sideways drift scrolls the list (and the month)
// as before and never changes page.
test("AC-9: a mostly vertical gesture scrolls and doesn't page", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 560 });
  for (let i = 1; i <= 40; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
  await open(page);
  await expect(listRows(page)).toHaveCount(40);

  await wheelOver(page, region(page), 30, 400);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await expect(peek(page)).toHaveCount(0);

  await page.setViewportSize({ width: 1280, height: 480 });
  for (let i = 1; i <= 6; i++) await seedTask(page, `Late ${i}`, "2026-12-31");
  await page.keyboard.press("m");
  await expect(header(page)).toContainText(/December\s*2026/);
  await wheelOver(page, region(page), -30, 300);
  await expect(header(page)).toContainText(/December\s*2026/);
  await expect(peek(page)).toHaveCount(0);
});

// AC-10: from the top of a list with more tasks than fit, a mostly horizontal swipe with a little
// vertical drift changes page and scrolls nothing.
test("AC-10: a mostly horizontal swipe pages without scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 784, height: 560 });
  for (let i = 1; i <= 40; i++) await seedTask(page, `Task ${String(i).padStart(2, "0")}`, TUE);
  for (let i = 1; i <= 40; i++) await seedTask(page, `Wed ${String(i).padStart(2, "0")}`, WED);
  await open(page);
  await expect(listRows(page)).toHaveCount(40);
  expect(await scrollTops(page)).toEqual([0]);

  const box = (await region(page).boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.wheel(200, 24);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await settled(page);
  await frames(page, 4);
  expect(await scrollTops(page)).toEqual([0]);
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
});

// AC-11: while a task is being dragged (list and week), a swipe doesn't change page and the drag
// goes on to its drop.
test("AC-11: a swipe during a drag in the list is ignored", async ({ page }) => {
  for (const t of ["A", "B", "C"]) await seedTask(page, t, TUE);
  await open(page);
  await expect(listRows(page)).toHaveText(["A", "B", "C"]);

  await press(page, listRows(page).filter({ hasText: "A" }));
  // Checked after each swipe: a there-and-back pair would hide a guard that misses both.
  await swipeOnce(page, 1);
  await swipeIdle(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await longSwipe(page, -1);
  await swipeIdle(page);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await moveTo(
    page,
    await pointOf({ row: listRows(page).filter({ hasText: "C" }), edge: "bottom" }),
  );
  await page.mouse.up();
  await expect(listRows(page)).toHaveText(["B", "C", "A"]);

  // Once the drag is over, a swipe pages again.
  await swipeOnce(page, 1);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
});

// AC-11: the same in the week view: the held task still lands on the day it is dropped on.
test("AC-11: a swipe during a drag in the week is ignored", async ({ page }) => {
  await seedTask(page, "Move me", MON);
  await seedTask(page, "Thursday", THU);
  await openWeek(page);
  const row = page.locator(`[data-day="${MON}"]`).getByRole("option", { name: "Move me" });

  await press(page, row);
  await swipeOnce(page, 1);
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  const thursday = page.locator(`[data-day="${THU}"]`).getByRole("option").first();
  await moveTo(page, await pointOf({ row: thursday, edge: "bottom" }));
  await page.mouse.up();
  await expect(
    page.locator(`[data-day="${THU}"]`).getByRole("option").filter({ hasText: "Move me" }),
  ).toBeVisible();
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
});

/** A text field being edited, opened by `open`, and the text it holds. */
type Field = { name: string; open: (page: Page) => Promise<Locator>; text: string };

const FIELDS: Field[] = [
  {
    name: "a title edit",
    text: "Buy oat milk",
    open: async (page) => {
      await listRows(page).filter({ hasText: "Buy milk" }).getByText("Buy milk").click();
      const title = page.getByRole("textbox", { name: "Title" });
      await title.fill("Buy oat milk");
      return title;
    },
  },
  {
    name: "the notes",
    text: "Oat, not soy",
    open: async (page) => {
      await page.keyboard.press("j");
      await page.keyboard.press("Shift+Enter");
      const notes = page.getByRole("textbox", { name: "Notes" });
      await expect(notes).toBeFocused();
      await notes.fill("Oat, not soy");
      return notes;
    },
  },
  {
    name: "the new-task line",
    text: "Call the bank",
    open: async (page) => {
      await listRows(page).filter({ hasText: "Buy milk" }).getByText("Buy milk").click();
      await page.getByRole("textbox", { name: "Title" }).press("Enter");
      const line = page.getByRole("textbox", { name: "New task" }).last();
      await expect(line).toBeFocused();
      await line.fill("Call the bank");
      return line;
    },
  },
  {
    name: "the command bar",
    text: "A very long task title that scrolls sideways in the bar",
    open: async (page) => {
      const bar = page.getByRole("textbox", { name: "New task" }).first();
      await bar.focus();
      await bar.fill("A very long task title that scrolls sideways in the bar");
      return bar;
    },
  },
];

for (const field of FIELDS) {
  // AC-12: with the pointer over a focused text field, a swipe doesn't change page: the field
  // keeps its text, its focus and its own sideways scrolling (the wheel's default).
  test(`AC-12: a swipe over ${field.name} is the field's`, async ({ page }) => {
    await seedTask(page, "Buy milk", TUE);
    await open(page);
    const input = await field.open(page);
    await expect(input).toBeFocused();

    for (const dir of [1, -1] as const) {
      const burst = await swipeOnce(page, dir, { on: input });
      expect(burst.prevented).toBe(0);
      expect(burst.shift).toBe(0);
    }
    await expect(heading(page)).toHaveText("Tue, Dec 1");
    await expect(input).toBeFocused();
    await expect(input).toHaveValue(field.text);
  });
}

// AC-12: an unfocused text field under the pointer doesn't stop a swipe: it pages.
test("AC-12: a swipe over an unfocused text field pages", async ({ page }) => {
  await open(page);
  const bar = page.getByRole("textbox", { name: "New task" }).first();
  await expect(bar).not.toBeFocused();
  await swipeOnce(page, 1, { on: bar });
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
});

// AC-12 / Behavior: a swipe with a title edit in progress and the pointer elsewhere pages, and
// does to the edit what a click on › does.
test("AC-12: a swipe away from an edit treats it like a › click", async ({ page }) => {
  await seedTask(page, "First", TUE);
  await seedTask(page, "Second", TUE);
  await open(page);
  const title = page.getByRole("textbox", { name: "Title" });
  /** What became of the edit: whether its field is still open, and whether today kept it. */
  const outcome = async (edited: string) => {
    await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
    const field = await title.count();
    await settled(page);
    await page.keyboard.press("t");
    await expect(heading(page)).toHaveText("Tue, Dec 1");
    const rows = await listRows(page).allInnerTexts();
    return { field, kept: rows.some((t) => t.includes(edited)) };
  };

  await listRows(page).filter({ hasText: "First" }).getByText("First").click();
  await title.fill("First edited");
  await page.getByRole("button", { name: "Next day" }).click();
  const clicked = await outcome("First edited");

  await listRows(page).filter({ hasText: "Second" }).getByText("Second").click();
  await title.fill("Second edited");
  await swipeOnce(page, 1, { on: header(page) });
  const swiped = await outcome("Second edited");

  expect(swiped).toEqual(clicked);
});

// AC-13: with the link popover open and the pointer over it, a swipe doesn't change page and the
// popover stays open (the wheel's default is the popover's).
test("AC-13: a swipe over an open popover is the popover's", async ({ page }) => {
  await seedTask(page, "Buy paint", TUE);
  await seedTask(page, "Paint the wall", TUE);
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("l");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();

  for (const dir of [1, -1] as const) {
    const burst = await swipeOnce(page, dir, { on: dialog });
    expect(burst.prevented).toBe(0);
  }
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("combobox")).toBeFocused();
});

// AC-14: in the month view with an expanded week, a swipe "next" leaves the same state as → from
// the same start (expansion, focused day, header).
test("AC-14: a swipe in a month with an expanded week is →", async ({ page }) => {
  for (let i = 1; i <= 6; i++) await seedTask(page, `T${i}`, THU);
  const start = async () => {
    await openMonth(page);
    const thursday = page.locator(`[data-day="${THU}"]`);
    await thursday.getByRole("button", { name: "+2 more" }).click();
    await expect(thursday.getByRole("button", { expanded: true })).toHaveCount(1);
  };

  await start();
  await page.keyboard.press("ArrowRight");
  const keyed = await state(page);

  await start();
  await swipeOnce(page, 1);
  await expect(header(page)).toContainText(/January\s*2027/);
  expect(await state(page)).toEqual(keyed);
});

// AC-14: with a task selected (list and week), a swipe "next" leaves the same state as →.
for (const view of ["list", "week"] as const) {
  test(`AC-14: a swipe with a task selected in the ${view} is →`, async ({ page }) => {
    await seedTask(page, "Selected", TUE);
    await seedTask(page, "Other", TUE);
    await seedTask(page, "Tomorrow", WED);
    const start = async () => {
      await open(page);
      if (view === "week") await page.keyboard.press("w");
      else await page.keyboard.press("Shift+L");
      await page.keyboard.press("j");
      await expect(selectedRow(page)).toHaveCount(1);
    };

    await start();
    await page.keyboard.press("ArrowRight");
    const keyed = await state(page);

    await start();
    await swipeOnce(page, 1);
    expect(await state(page)).toEqual(keyed);
  });
}

test.describe("with reduced motion", () => {
  test.use({ reducedMotion: "reduce" });

  // AC-15: under reduced motion a swipe past the threshold changes page at once: no follow, no
  // neighbouring page, no slide; a short one doesn't move the page at all.
  test("AC-15: a swipe switches the page instantly", async ({ page }) => {
    await seedTask(page, "Tuesday thing", TUE);
    await open(page);
    const read = await watchMotion(page);

    const short = await shortSwipe(page, 1);
    expect(short.shift).toBe(0);
    await swipeIdle(page);

    const burst = await swipeOnce(page, 1);
    expect(burst.shift).toBe(0);
    expect(await pageAnimations(page)).toBe(0);
    await expect(heading(page)).toHaveText("Tomorrow, Dec 2");

    await page.keyboard.press("w");
    await swipeOnce(page, 1);
    await expect(header(page)).toContainText("Dec 7 – 13, 2026");
    await frames(page, 2);
    expect(await read()).toEqual([]);
    await expect(peek(page)).toHaveCount(0);
  });

  // AC-15, AC-17: under reduced motion → and › change page instantly, with no slide.
  test("AC-17: keys and buttons switch the page instantly", async ({ page }) => {
    await open(page);
    const read = await watchMotion(page);

    await page.keyboard.press("ArrowRight");
    await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
    expect(await pageAnimations(page)).toBe(0);
    await page.getByRole("button", { name: "Next day" }).click();
    await expect(heading(page)).toContainText("Dec 3");
    expect(await pageAnimations(page)).toBe(0);

    await page.keyboard.press("m");
    await page.keyboard.press("ArrowRight");
    await expect(header(page)).toContainText(/January\s*2027/);
    await page.getByRole("button", { name: "Previous month" }).click();
    await expect(header(page)).toContainText(/December\s*2026/);

    await frames(page, 2);
    expect(await read()).toEqual([]);
    await expect(peek(page)).toHaveCount(0);
  });
});

// AC-16: with the next pages already loaded and the core slowed down, a swipe shows the
// destination's tasks at once (list and week), with no loading state.
test("AC-16: a swipe shows the prefetched tasks at once", async ({ page }) => {
  const snapshots = inflight(page, "GetSnapshot");
  await seedTask(page, "Wednesday errand", WED);
  await seedTask(page, "Next Tuesday", "2026-12-08");
  await open(page);
  await loaded(page, snapshots);
  await setDelay(page, 3000); // a fetch made at the swipe would show late

  await swipeOnce(page, 1);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await expect(listRows(page)).toHaveText(["Wednesday errand"], { timeout: 1000 });

  await setDelay(page, 0);
  await page.keyboard.press("w");
  await loaded(page, snapshots);
  await setDelay(page, 3000);
  await swipeOnce(page, 1);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await expect(page.getByRole("option").filter({ hasText: "Next Tuesday" })).toBeVisible({
    timeout: 1000,
  });
});

/** Each view's start, its › button, and how to tell the old page in a peek. */
const VIEWS = [
  {
    view: "list",
    key: "Shift+L",
    next: "Next day",
    old: (m: Motion) => expect(m.text).toContain("Tuesday thing"),
  },
  {
    view: "week",
    key: "w",
    next: "Next week",
    old: (m: Motion) => expect(m.days).toEqual(WEEK),
  },
  {
    view: "month",
    key: "m",
    next: "Next month",
    old: (m: Motion) => expect(m.days).toEqual(DECEMBER),
  },
] as const;

for (const v of VIEWS) {
  // AC-17: in the ${view}, → and › play the same slide as a committed swipe "next": the old page
  // as a peek on the left, sliding away over --motion with --ease (transform only), and no peek
  // left once it ends.
  test(`AC-17: keys, buttons and swipes slide the same in the ${v.view}`, async ({ page }) => {
    await seedTask(page, "Tuesday thing", TUE);
    await open(page);
    await page.keyboard.press(v.key);
    const read = await watchMotion(page);
    /** Plays `go` from today's page, returns its motion, and comes back to today. */
    const play = async (go: () => Promise<unknown>): Promise<Motion> => {
      await read();
      await go();
      const [m] = await motions(read, 1);
      await settled(page);
      await expect(peek(page)).toHaveCount(0);
      await page.keyboard.press("t");
      await settled(page);
      await read();
      return m;
    };

    const key = await play(() => page.keyboard.press("ArrowRight"));
    const button = await play(() => page.getByRole("button", { name: v.next }).click());
    const swiped = await play(() => swipeOnce(page, 1));

    for (const m of [key, button, swiped]) {
      v.old(m);
      expect(m.side).toBe(-1);
      expect(m.slides.length).toBeGreaterThan(0);
      for (const s of m.slides) {
        expect(s.duration).toBe(160);
        expect(s.easing).toBe("cubic-bezier(0.2,0,0,1)");
        expect(s.props).toEqual(["transform"]);
      }
    }
    const shape = (m: Motion) => ({ side: m.side, slides: m.slides });
    expect(shape(button)).toEqual(shape(key));
    expect(shape(swiped)).toEqual(shape(key));

    // ← plays it the other way: the old page on the right.
    await page.keyboard.press("ArrowLeft");
    const [back] = await motions(read, 1);
    v.old(back);
    expect(back.side).toBe(1);
  });
}

// Layout regression (PageTrack): a selected row's tint keeps its full width inside the track:
// everything that clips the list leaves the row --space-1 of room on each side for its tint.
test("layout: a selected row keeps its full width in the list", async ({ page }) => {
  await seedTask(page, "Selected", TUE);
  await open(page);
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveCount(1);
  const room = await clipRoom(selectedRow(page));
  // The tint spreads --space-1 past the row on each side.
  const bleed = await space1(page);
  expect(room.left).toBeGreaterThanOrEqual(bleed);
  expect(room.right).toBeGreaterThanOrEqual(bleed);

  // And after a page step there and back.
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowLeft");
  await settled(page);
  await page.keyboard.press("j");
  const after = await clipRoom(selectedRow(page));
  expect(after).toEqual(room);
});

// Layout regression (PageTrack): with Monday focused in the week, its wide column's raised-card
// shadow isn't clipped: at least --space-1 of room on its left inside everything that clips it.
test("layout: the focused Monday column's shadow isn't clipped", async ({ page }) => {
  await seedTask(page, "Monday", MON);
  await openWeek(page);
  await page.keyboard.press("Shift+ArrowLeft");
  const monday = page.locator(`[data-day="${MON}"]`);
  await expect(monday).toHaveClass(/\bselected\b/);
  await settled(page);
  const room = await clipRoom(monday);
  expect(room.left).toBeGreaterThanOrEqual(await space1(page));
});

// Regression (live-only flip target): after a page step, Alt+↓ still slides the rows that change
// place (FLIP, transform only).
test("layout: Alt+↓ still slides the rows after a page step", async ({ page }) => {
  for (const t of ["A", "B", "C"]) await seedTask(page, t, WED);
  await open(page);
  await page.keyboard.press("ArrowRight");
  await expect(listRows(page)).toHaveText(["A", "B", "C"]);
  await settled(page);
  await page.evaluate(() => {
    const w = window as unknown as { rowSlides: string[][] };
    w.rowSlides = [];
    const list = document.querySelector('[role="listbox"]')!;
    new MutationObserver(() => {
      const props: string[] = [];
      for (const row of list.querySelectorAll<HTMLElement>("[data-id]")) {
        for (const a of row.getAnimations()) {
          for (const k of (a.effect as KeyframeEffect).getKeyframes()) {
            props.push(...Object.keys(k).filter((p) => p === "transform"));
          }
        }
      }
      w.rowSlides.push(props);
    }).observe(list, { childList: true });
  });

  await page.keyboard.press("j");
  await page.keyboard.press("Alt+ArrowDown");
  await expect(listRows(page)).toHaveText(["B", "A", "C"]);
  const slides = await page.evaluate(
    () => (window as unknown as { rowSlides: string[][] }).rowSlides,
  );
  expect(slides.at(-1)?.length ?? 0).toBeGreaterThan(0);
});

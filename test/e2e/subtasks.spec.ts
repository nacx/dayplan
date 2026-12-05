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

// AC-22..AC-26 of subtasks: the tree in the day list, the count that collapses it, a parent's
// notes above its subtasks, and Tab / Shift+Tab on a selected row with the nudge where they can't
// act. Subtasks are seeded through the API (fixtures seedSubtask).
//
// Accessible names these specs rely on: rows are options named by title; a parent's count is the
// button "N of M subtasks done" with aria-expanded (expanded = its subtasks show).
import type { Locator, Page } from "@playwright/test";
import { expect, rpc, SEED, seedSubtask, seedTask, settled, test } from "./fixtures";

/** The row of the task titled `title`. */
const row = (page: Page, title: string) => page.getByRole("option", { name: title, exact: true });

/** The left edge of a row's check: a subtask's sits one indent to the right of its parent's. */
async function checkLeft(r: Locator): Promise<number> {
  const box = await r.getByRole("checkbox", { name: "Done" }).boundingBox();
  if (!box) throw new Error("row check not visible");
  return box.x;
}

/** The colour a row's title is drawn in. */
function titleColor(r: Locator, title: string): Promise<string> {
  return r.getByText(title, { exact: true }).evaluate((e) => getComputedStyle(e).color);
}

/** Resolves once the core has answered a SetCollapsed. */
function collapsedSaved(page: Page) {
  return page.waitForResponse((r) => r.url().endsWith("/SetCollapsed") && r.ok());
}

/**
 * Resolves to whether `el` (a row, or a part of it) runs, within the next second, a Web Animation
 * whose keyframes set `prop` to a value matching `value`. Start it before the key press: a nudge
 * lasts 220 ms, so it is looked for on every frame.
 */
function animates(el: Locator, prop: "transform" | "boxShadow", value: RegExp): Promise<boolean> {
  return el.evaluate(
    (e, [prop, source]) =>
      new Promise<boolean>((resolve) => {
        const re = new RegExp(source);
        const until = performance.now() + 1000;
        const look = () => {
          const hit = e
            .getAnimations()
            .some((a) =>
              (a.effect as KeyframeEffect)
                .getKeyframes()
                .some((k) => re.test(String(k[prop] ?? ""))),
            );
          if (hit || performance.now() > until) resolve(hit);
          else requestAnimationFrame(look);
        };
        look();
      }),
    [prop, value.source] as const,
  );
}

/** Resolves to whether `r` shakes sideways (the nudge) within the next second. */
const shakes = (r: Locator) => animates(r, "transform", /translateX\(-4px\)/);

/** P "Pack the car" with S1 and S2, then the top-level Q "Buy snacks", all open. */
async function seedTree(page: Page): Promise<{ p: string; s1: string; s2: string }> {
  const p = await seedTask(page, "Pack the car");
  const s1 = await seedSubtask(page, "Fill the tank", p);
  const s2 = await seedSubtask(page, "Check the oil", p);
  await seedTask(page, "Buy snacks");
  return { p, s1, s2 };
}

// AC-22: an open subtask shows indented right below its parent, a completed one is hidden but counted.
test("subtasks show indented under their parent with a done count", async ({ page }) => {
  const { s1 } = await seedTree(page);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: s1 });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);
  const parent = row(page, "Pack the car");
  const count = parent.getByRole("button", { name: "1 of 2 subtasks done" });
  await expect(count).toHaveText("1/2");
  await expect(count).toHaveAttribute("aria-expanded", "true");
  expect(await checkLeft(row(page, "Check the oil"))).toBeGreaterThan(await checkLeft(parent));
  expect(await checkLeft(row(page, "Buy snacks"))).toBe(await checkLeft(parent));
  // The header counts top-level tasks only.
  await expect(page.locator("header")).toContainText("2 open");
});

// AC-22: with show completed on, the completed subtask shows dimmed in its place.
test("a completed subtask shows dimmed in place with show completed on", async ({ page }) => {
  const { s1 } = await seedTree(page);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: s1 });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);

  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  const done = row(page, "Fill the tank");
  const open = row(page, "Check the oil");
  expect(await checkLeft(done)).toBe(await checkLeft(open));
  expect(await titleColor(done, "Fill the tank")).not.toBe(await titleColor(open, "Check the oil"));
});

// AC-23: c on a subtask hides its parent's subtasks and selects the parent; it survives a restart; c shows them again.
test("c collapses a parent from its subtask and expands it again", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const count = row(page, "Pack the car").getByRole("button", { name: "0 of 2 subtasks done" });
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(row(page, "Fill the tank")).toHaveAttribute("aria-selected", "true");
  let saved = collapsedSaved(page);
  await page.keyboard.press("c");
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  await expect(row(page, "Pack the car")).toBeFocused();
  await expect(count).toHaveAttribute("aria-expanded", "false");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "false");

  await page.keyboard.press("j");
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  saved = collapsedSaved(page);
  await page.keyboard.press("c");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "true");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

// AC-23: the count is also the chevron: a click hides the subtasks and another shows them.
test("clicking the count collapses and expands the subtasks", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const count = row(page, "Pack the car").getByRole("button", { name: "0 of 2 subtasks done" });
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  // A selected subtask that hides hands the selection to its parent.
  await row(page, "Check the oil").click();
  await expect(row(page, "Check the oil")).toHaveAttribute("aria-selected", "true");
  const saved = collapsedSaved(page);
  await count.click();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "false");
  await expect(row(page, "Pack the car")).toHaveAttribute("aria-selected", "true");
  await saved;

  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await count.click();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
  await expect(count).toHaveAttribute("aria-expanded", "true");
});

// AC-24: a parent's expanded notes show right below it, above its subtasks.
test("a parent's notes open between it and its subtasks", async ({ page }) => {
  const { p } = await seedTree(page);
  await rpc(page, "UpdateTask", {
    clientId: SEED,
    task: { id: p, notes: "Jack and spare wheel" },
    updateMask: "notes",
  });
  await page.goto("/");
  const rows = page.getByRole("option");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
  const notes = page.getByRole("textbox", { name: "Notes" });
  await expect(notes).toHaveValue("Jack and spare wheel");
  const parent = await row(page, "Pack the car")
    .getByRole("checkbox", { name: "Done" })
    .boundingBox();
  const box = await notes.boundingBox();
  const first = await row(page, "Fill the tank").boundingBox();
  if (!parent || !box || !first) throw new Error("rows not visible");
  expect(box.y).toBeGreaterThan(parent.y + parent.height);
  expect(box.y + box.height).toBeLessThanOrEqual(first.y);
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

// AC-25: Tab nests the selected task under the task above (expanding it), Shift+Tab moves it out
// right after its parent, and two undos return to the start.
test("Tab nests the selected task and Shift+Tab moves it out", async ({ page }) => {
  const p = await seedTask(page, "Pack the car");
  await seedSubtask(page, "Fill the tank", p);
  await rpc(page, "SetCollapsed", { clientId: SEED, taskId: p, collapsed: true });
  await seedTask(page, "Buy snacks");
  await page.goto("/");
  const rows = page.getByRole("option");
  const parent = row(page, "Pack the car");
  const b = row(page, "Buy snacks");
  await expect(rows).toHaveText([/Pack the car/, "Buy snacks"]);
  await expect(parent.getByRole("button", { name: "0 of 1 subtasks done" })).toHaveAttribute(
    "aria-expanded",
    "false",
  );

  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(b).toHaveAttribute("aria-selected", "true");
  // The row's content slides in to the indent.
  const slid = animates(b.locator(".line"), "transform", /translate\(-?\d/);
  await page.keyboard.press("Tab");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Buy snacks"]);
  const count = parent.getByRole("button", { name: "0 of 2 subtasks done" });
  await expect(count).toHaveAttribute("aria-expanded", "true");
  await expect(b).toHaveAttribute("aria-selected", "true");
  await expect(b).toBeFocused();
  expect(await slid).toBe(true);
  await settled(page);
  expect(await checkLeft(b)).toBe(await checkLeft(row(page, "Fill the tank")));
  expect(await checkLeft(b)).toBeGreaterThan(await checkLeft(parent));

  await page.keyboard.press("Shift+Tab");
  await expect(parent.getByRole("button", { name: "0 of 1 subtasks done" })).toBeVisible();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Buy snacks"]);
  await expect(b).toHaveAttribute("aria-selected", "true");
  await expect(b).toBeFocused();
  await settled(page);
  expect(await checkLeft(b)).toBe(await checkLeft(parent));

  // The first undo nests it again, the second takes it back to the top level after P. P stays
  // expanded: collapsing is view state, which undo keeps (AC-20).
  await page.keyboard.press("Meta+z");
  await expect(parent.getByRole("button", { name: "0 of 2 subtasks done" })).toBeVisible();
  await settled(page);
  expect(await checkLeft(b)).toBeGreaterThan(await checkLeft(parent));
  const undone = page.waitForResponse((r) => r.url().endsWith("/Undo") && r.ok());
  await page.keyboard.press("Meta+z");
  await expect(parent.getByRole("button", { name: "0 of 1 subtasks done" })).toBeVisible();
  await undone;
  await page.reload();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Buy snacks"]);
  await expect(parent.getByRole("button", { name: "0 of 1 subtasks done" })).toBeVisible();
  expect(await checkLeft(b)).toBe(await checkLeft(parent));
});

// AC-26: Tab on the first task, a parent, a subtask or below a done task (and Shift+Tab on a
// top-level task) nudges the row and changes nothing: Cmd+Z still undoes the command before.
test("Tab and Shift+Tab nudge where they can't act, recording no undo step", async ({ page }) => {
  const first = await seedTask(page, "Book the ferry");
  const p = await seedTask(page, "Pack the car");
  await seedSubtask(page, "Fill the tank", p);
  await seedTask(page, "Buy snacks");
  const done = await seedTask(page, "Water the plants");
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: done });
  await seedTask(page, "Call the garage");
  await page.goto("/");
  await page.getByRole("button", { name: "Show completed" }).click();
  const rows = page.getByRole("option");
  const order = [
    "Book the ferry",
    /Pack the car/,
    "Fill the tank",
    "Buy snacks",
    "Water the plants",
    "Call the garage",
  ];
  await expect(rows).toHaveText(order);
  // Not even a rejected attempt: no nest or un-nest is sent at all.
  const sent: string[] = [];
  page.on("request", (r) => {
    if (/\/(Nest|Unnest)Task$/.test(r.url())) sent.push(r.url());
  });

  // The command an undo should still reach: B's priority.
  const snacks = row(page, "Buy snacks");
  await snacks.click();
  await page.keyboard.press("p");
  await expect(snacks.getByRole("button", { name: "Priority: low" })).toBeVisible();
  await settled(page);

  const cases: [string, string][] = [
    ["Book the ferry", "Tab"], // the first task of the day
    ["Pack the car", "Tab"], // a task with subtasks
    ["Fill the tank", "Tab"], // a subtask
    ["Call the garage", "Tab"], // the task above is done
    ["Book the ferry", "Shift+Tab"], // already top-level
  ];
  for (const [title, key] of cases) {
    const r = row(page, title);
    await r.click();
    await expect(r).toHaveAttribute("aria-selected", "true");
    const shook = shakes(r);
    await page.keyboard.press(key);
    expect(await shook, `${key} on ${title} nudges`).toBe(true);
    await expect(rows).toHaveText(order);
    await expect(r).toHaveAttribute("aria-selected", "true");
    await expect(r).toBeFocused();
  }
  expect(sent).toEqual([]);

  await page.keyboard.press("Meta+z");
  await expect(snacks.getByRole("button", { name: "Priority: none" })).toBeAttached();
  await expect(rows).toHaveText(order);
});

// `c` on a task without subtasks nudges it, and nothing changes.
test("c nudges a task without subtasks", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const snacks = row(page, "Buy snacks");
  await snacks.click();
  const shook = shakes(snacks);
  await page.keyboard.press("c");
  expect(await shook).toBe(true);
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

test.describe("with reduced motion", () => {
  test.use({ reducedMotion: "reduce" });

  // AC-26: with reduced motion the nudge is a still focus ring, not a shake.
  test("a nudge shows a ring instead of a shake", async ({ page }) => {
    await seedTask(page, "Book the ferry");
    await page.goto("/");
    const r = row(page, "Book the ferry");
    await r.click();
    const ring = animates(r, "boxShadow", /inset/);
    const shook = shakes(r);
    await page.keyboard.press("Tab");
    expect(await ring).toBe(true);
    expect(await shook).toBe(false);
    await expect(page.getByRole("option")).toHaveText(["Book the ferry"]);
  });
});

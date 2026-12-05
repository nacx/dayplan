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

// AC-22..AC-32 of subtasks: the tree in the day list, the count that collapses it, a parent's
// notes above its subtasks, Tab / Shift+Tab on a selected row with the nudge where they can't act,
// the same keys while typing, with Enter opening the next line at the row's level, completing
// with `x` (a parent's block leaves together after the grace period), Alt+↑/↓ keeping a subtask
// within its parent, drag and drop to nest and un-nest (Playwright's mouse drives WebKit's native
// drag; the real app's drag is a human check), and the `/` filter showing a matching subtask under
// its parent, dimmed as context.
// Subtasks are seeded through the API (fixtures seedSubtask).
//
// Accessible names these specs rely on: rows are options named by title; a parent's count is the
// button "N of M subtasks done" with aria-expanded (expanded = its subtasks show); the title
// editor is the textbox "Title"; the new-task line in the list is the last textbox "New task"
// (the bar is the first), in an option with no text.
import type { Locator, Page } from "@playwright/test";
import {
  cell,
  cellRow,
  cellRows,
  listRows,
  open as openViews,
  selectedRow,
  TUE,
  WED,
} from "./calendar";
import {
  answers,
  expect,
  moveTo,
  pointOf,
  press,
  renderedNotes,
  rpc,
  SEED,
  seedSubtask,
  seedTask,
  settled,
  test,
} from "./fixtures";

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
function animates(
  el: Locator,
  prop: "transform" | "boxShadow" | "opacity",
  value: RegExp,
): Promise<boolean> {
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

/** Resolves to whether `r` starts fading out (a completed task's grace period) within a second. */
const fades = (r: Locator) => animates(r, "opacity", /^0$/);

/** Resolves to whether `r` shakes sideways (the nudge) within the next second. */
const shakes = (r: Locator) => animates(r, "transform", /translateX\(-4px\)/);

/** The new-task line opened in the list (the bar is the first "New task"). */
const line = (page: Page) => page.getByRole("textbox", { name: "New task" }).last();

/** The left edge of a text field (the title editor or a new-task line). */
async function fieldLeft(field: Locator): Promise<number> {
  const box = await field.boundingBox();
  if (!box) throw new Error("field not visible");
  return box.x;
}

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
  // Notes with text show rendered (#39): the group "Notes", not the raw field.
  const notes = renderedNotes(page);
  await expect(notes).toHaveText("Jack and spare wheel");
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

// AC-27: Enter on A's title (the last row: the bar takes the next task), "x", Tab, Enter, "y",
// Enter: x and y are A's subtasks in that order, and a text field has the focus throughout.
test("typing x, Tab, Enter, y, Enter after A builds A's subtasks", async ({ page }) => {
  await seedTask(page, "Book the ferry");
  await page.goto("/");
  const rows = page.getByRole("option");
  const a = row(page, "Book the ferry");
  await a.getByText("Book the ferry").click();
  await expect(page.getByRole("textbox", { name: "Title" })).toBeFocused();
  await page.keyboard.press("Enter");
  const bar = page.getByRole("textbox", { name: "New task" }).first();
  await expect(bar).toBeFocused();

  await page.keyboard.type("Print the tickets");
  await page.keyboard.press("Tab");
  // The line moves under A, at the subtask indent, with what was typed and the caret at its end.
  await expect(rows).toHaveText([/Book the ferry/, ""]);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("Print the tickets");
  await expect(bar).toHaveValue("");
  expect(await fieldLeft(line(page))).toBeGreaterThan(
    await fieldLeft(a.getByText("Book the ferry")),
  );
  const adds = answers(page, "AddTask");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets", ""]);
  await expect(line(page)).toBeFocused();
  await page.keyboard.type("Pack the passports");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets", "Pack the passports", ""]);
  await expect(line(page)).toBeFocused();
  await expect(a.getByRole("button", { name: "0 of 2 subtasks done" })).toBeVisible();
  await expect.poll(adds).toBe(2);

  await page.reload();
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets", "Pack the passports"]);
  const left = await checkLeft(a);
  expect(await checkLeft(row(page, "Print the tickets"))).toBeGreaterThan(left);
  expect(await checkLeft(row(page, "Pack the passports"))).toBeGreaterThan(left);
});

// AC-27: the same flow on a line in the middle of the list; Shift+Tab on the line for y makes it
// a top-level task after A's block, and Tab on a line that already adds a subtask nudges it.
test("Tab and Shift+Tab on the new-task line set its level before it is added", async ({
  page,
}) => {
  await seedTask(page, "Book the ferry");
  await seedTask(page, "Buy snacks");
  await page.goto("/");
  const rows = page.getByRole("option");
  const a = row(page, "Book the ferry");
  await a.getByText("Book the ferry").click();
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText(["Book the ferry", "", "Buy snacks"]);
  await expect(line(page)).toBeFocused();
  const top = await fieldLeft(line(page));

  await page.keyboard.type("Print the tickets");
  await page.keyboard.press("Tab");
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("Print the tickets");
  expect(await fieldLeft(line(page))).toBeGreaterThan(top);
  // Already a subtask: Tab again nudges the line, and nothing changes.
  const lineRow = rows.nth(1);
  const shook = shakes(lineRow);
  await page.keyboard.press("Tab");
  expect(await shook).toBe(true);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("Print the tickets");

  const adds = answers(page, "AddTask");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets", "", "Buy snacks"]);
  await page.keyboard.type("Water the plants");
  await page.keyboard.press("Shift+Tab");
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("Water the plants");
  expect(await fieldLeft(line(page))).toBe(top);
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([
    /Book the ferry/,
    "Print the tickets",
    "Water the plants",
    "",
    "Buy snacks",
  ]);
  await expect.poll(adds).toBe(2);

  await page.reload();
  await expect(rows).toHaveText([
    /Book the ferry/,
    "Print the tickets",
    "Water the plants",
    "Buy snacks",
  ]);
  await expect(a.getByRole("button", { name: "0 of 1 subtasks done" })).toBeVisible();
  expect(await checkLeft(row(page, "Water the plants"))).toBe(await checkLeft(a));
});

// AC-27: Tab and Shift+Tab in a row's title editor nest and un-nest it without ending the edit;
// Enter on a subtask's title opens a line that adds the next subtask right after it.
test("Tab in the title editor nests the row and Enter on a subtask adds a sibling", async ({
  page,
}) => {
  const p = await seedTask(page, "Pack the car");
  await seedSubtask(page, "Fill the tank", p);
  await seedSubtask(page, "Check the oil", p);
  const b = await seedTask(page, "Buy snacks");
  await seedTask(page, "Call the garage");
  await page.goto("/");
  const rows = page.getByRole("option");
  const parent = row(page, "Pack the car");
  // By ID: while edited, the row is named by what is typed.
  const snacks = page.locator(`#task-${b}`);
  await snacks.getByText("Buy snacks").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  const top = await fieldLeft(title);
  await page.keyboard.type(" and water");

  const nested = page.waitForResponse((r) => r.url().endsWith("/NestTask") && r.ok());
  await page.keyboard.press("Tab");
  await expect(parent.getByRole("button", { name: "0 of 3 subtasks done" })).toBeVisible();
  await expect(title).toBeFocused();
  await expect(title).toHaveValue("Buy snacks and water");
  await settled(page);
  expect(await fieldLeft(title)).toBeGreaterThan(top);
  await nested;
  // A subtask: Tab again nudges the row, and the edit goes on.
  const shook = shakes(snacks);
  await page.keyboard.press("Tab");
  expect(await shook).toBe(true);
  await expect(title).toBeFocused();

  await page.keyboard.press("Shift+Tab");
  await expect(parent.getByRole("button", { name: "0 of 2 subtasks done" })).toBeVisible();
  await expect(title).toBeFocused();
  await settled(page);
  expect(await fieldLeft(title)).toBe(top);
  await page.keyboard.press("Tab");
  await expect(parent.getByRole("button", { name: "0 of 3 subtasks done" })).toBeVisible();
  await expect(title).toBeFocused();

  // Enter commits the title; the line below adds the next subtask, after the edited one.
  const adds = answers(page, "AddTask");
  await page.keyboard.press("Enter");
  await expect(line(page)).toBeFocused();
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Buy snacks and water",
    "",
    "Call the garage",
  ]);
  await page.keyboard.type("Pump the tyres");
  await page.keyboard.press("Enter");
  await expect.poll(adds).toBe(1);
  await page.reload();
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Buy snacks and water",
    "Pump the tyres",
    "Call the garage",
  ]);
  await expect(parent.getByRole("button", { name: "0 of 4 subtasks done" })).toBeVisible();
});

// AC-32: Enter on a parent's title opens the line below its whole block; what is typed there is
// a top-level task between the parent's block and the next task.
test("Enter on a parent adds a top-level task after its block", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const parent = row(page, "Pack the car");
  await parent.getByText("Pack the car").click();
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "",
    "Buy snacks",
  ]);
  await expect(line(page)).toBeFocused();
  expect(await fieldLeft(line(page))).toBe(await fieldLeft(parent.getByText("Pack the car")));

  const adds = answers(page, "AddTask");
  await page.keyboard.type("Load the bikes");
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Load the bikes",
    "",
    "Buy snacks",
  ]);
  await expect.poll(adds).toBe(1);
  await page.reload();
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Load the bikes",
    "Buy snacks",
  ]);
  await expect(parent.getByRole("button", { name: "0 of 2 subtasks done" })).toBeVisible();
  expect(await checkLeft(row(page, "Load the bikes"))).toBe(await checkLeft(parent));
});

// AC-32: Tab in the line below a parent's block (collapsed: right below the row) makes what is
// typed the parent's last subtask, and the parent expands.
test("Tab in the line below a collapsed parent nests it as its last subtask", async ({ page }) => {
  const { p } = await seedTree(page);
  await rpc(page, "SetCollapsed", { clientId: SEED, taskId: p, collapsed: true });
  await page.goto("/");
  const rows = page.getByRole("option");
  const parent = row(page, "Pack the car");
  await parent.getByText("Pack the car").click();
  await page.keyboard.press("Enter");
  await expect(rows).toHaveText([/Pack the car/, "", "Buy snacks"]);

  await page.keyboard.type("Load the bikes");
  await page.keyboard.press("Tab");
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "",
    "Buy snacks",
  ]);
  await expect(line(page)).toBeFocused();
  await expect(line(page)).toHaveValue("Load the bikes");
  const adds = answers(page, "AddTask");
  await page.keyboard.press("Enter");
  await expect(parent.getByRole("button", { name: "0 of 3 subtasks done" })).toBeVisible();
  await expect.poll(adds).toBe(1);
  await page.reload();
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Load the bikes",
    "Buy snacks",
  ]);
  expect(await checkLeft(row(page, "Load the bikes"))).toBeGreaterThan(await checkLeft(parent));
});

// AC-29: Alt+↑/↓ on a subtask reorders it among its siblings and nudges at the first and last one;
// on a parent it moves the whole block past the next top-level task. Each run is one undo step.
test("Alt+arrows keep a subtask in its parent and move a parent with its block", async ({
  page,
}) => {
  await seedTree(page);
  await seedTask(page, "Call the garage");
  const moved = answers(page, "MoveTask");
  const undone = answers(page, "Undo");
  await page.goto("/");
  const rows = page.getByRole("option");
  const start = [/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks", "Call the garage"];
  await expect(rows).toHaveText(start);

  const fill = row(page, "Fill the tank");
  await fill.click();
  await expect(fill).toHaveAttribute("aria-selected", "true");
  let shook = shakes(fill);
  await page.keyboard.press("Alt+ArrowUp"); // the first subtask: nothing moves
  expect(await shook).toBe(true);
  await expect(rows).toHaveText(start);

  await page.keyboard.press("Alt+ArrowDown");
  const swapped = [
    /Pack the car/,
    "Check the oil",
    "Fill the tank",
    "Buy snacks",
    "Call the garage",
  ];
  await expect(rows).toHaveText(swapped);
  await expect(fill).toHaveAttribute("aria-selected", "true");
  await expect(fill).toBeFocused();
  shook = shakes(fill);
  await page.keyboard.press("Alt+ArrowDown"); // the last subtask: it doesn't leave its parent
  expect(await shook).toBe(true);
  await expect(rows).toHaveText(swapped);
  await expect.poll(moved).toBe(1);

  // A parent takes its subtasks along, past whole top-level tasks; a run is one step.
  const pack = row(page, "Pack the car");
  await pack.click();
  await page.keyboard.press("Alt+ArrowDown");
  await expect(rows).toHaveText([
    "Buy snacks",
    /Pack the car/,
    "Check the oil",
    "Fill the tank",
    "Call the garage",
  ]);
  await page.keyboard.press("Alt+ArrowDown");
  const last = ["Buy snacks", "Call the garage", /Pack the car/, "Check the oil", "Fill the tank"];
  await expect(rows).toHaveText(last);
  await expect(pack).toHaveAttribute("aria-selected", "true");
  await expect.poll(moved).toBe(3);

  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(swapped);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(start);
  await expect.poll(undone).toBe(2);
  await page.reload();
  await expect(rows).toHaveText(start);
});

/** Where a drag ends over a row: near its top or bottom edge, or on its make-child zone. */
type Spot = "top" | "bottom" | "child";

/**
 * Presses on row `r` and moves the pointer, in steps, to `spot` of row `over`, without dropping:
 * the make-child zone is the right part of the row, vertically centred.
 */
async function dragOver(page: Page, r: Locator, over: Locator, spot: Spot) {
  await settled(page); // rows still sliding after the last move aren't where they'll be
  const from = (await r.boundingBox())!;
  const to = (await over.boundingBox())!;
  await page.mouse.move(from.x + 80, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + 84, from.y + from.height / 2 - 6, { steps: 4 });
  const x = spot === "child" ? to.x + to.width * 0.75 : to.x + 80;
  const y =
    spot === "top" ? to.y + 4 : spot === "bottom" ? to.y + to.height - 4 : to.y + to.height / 2;
  await page.mouse.move(x, y, { steps: 10 });
  // WebKit applies a drag's pointer moves one move late: one more lands the last one.
  await page.mouse.move(x + 1, y);
}

/** Drags row `r` and drops it on `spot` of row `over`. */
async function dropOn(page: Page, r: Locator, over: Locator, spot: Spot) {
  await dragOver(page, r, over, spot);
  await page.mouse.up();
}

// AC-30: B dropped on A's make-child zone becomes A's last subtask; dragged into a top-level gap
// it is top-level there; each drop is one Cmd+Z.
test("dragging onto a row's right part nests a task and into a gap un-nests it", async ({
  page,
}) => {
  await seedTask(page, "Book the ferry");
  await seedTask(page, "Print the tickets");
  const moved = answers(page, "MoveTask");
  const undone = answers(page, "Undo");
  await page.goto("/");
  const rows = page.getByRole("option");
  const [ferry, tickets] = [row(page, "Book the ferry"), row(page, "Print the tickets")];
  await expect(rows).toHaveText(["Book the ferry", "Print the tickets"]);

  // The indicator shows the nest one level in, under the row.
  await dragOver(page, tickets, ferry, "child");
  await expect(ferry).toHaveClass(/drop-child/);
  const line = await ferry.evaluate((e) => {
    const after = getComputedStyle(e, "::after");
    return { left: parseFloat(after.left), indent: parseFloat(getComputedStyle(e).paddingLeft) };
  });
  expect(line.left).toBeGreaterThan(line.indent);
  await page.mouse.up();
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets"]);
  await expect(ferry.getByRole("button", { name: "0 of 1 subtasks done" })).toBeVisible();
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(tickets)).toBeGreaterThan(await checkLeft(ferry));
  await expect(page.locator(".drop-top, .drop-bottom, .drop-child, .dragging")).toHaveCount(0);
  await expect.poll(moved).toBe(1);

  // Into the top-level gap above its parent: top-level there.
  await dropOn(page, tickets, ferry, "top");
  await expect(rows).toHaveText(["Print the tickets", "Book the ferry"]);
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(tickets)).toBe(await checkLeft(ferry));
  await expect(ferry.getByRole("button", { name: /subtasks done/ })).toHaveCount(0);
  await expect.poll(moved).toBe(2);

  await ferry.click();
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText([/Book the ferry/, "Print the tickets"]);
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(tickets)).toBeGreaterThan(await checkLeft(ferry));
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText(["Book the ferry", "Print the tickets"]);
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(tickets)).toBe(await checkLeft(ferry));
  await expect.poll(undone).toBe(2);
  await page.reload();
  await expect(rows).toHaveText(["Book the ferry", "Print the tickets"]);
});

// AC-30: a subtask row's edges are gaps between its siblings, and a parent's bottom edge is the gap
// before its first subtask; a collapsed parent a task nests into opens.
test("dropping between subtasks nests a task at that place", async ({ page }) => {
  const { p } = await seedTree(page);
  const moved = answers(page, "MoveTask");
  await page.goto("/");
  const rows = page.getByRole("option");
  const [pack, fill, oil, snacks] = [
    "Pack the car",
    "Fill the tank",
    "Check the oil",
    "Buy snacks",
  ];

  await dragOver(page, row(page, snacks), row(page, fill), "bottom");
  await expect(row(page, fill)).toHaveClass(/drop-bottom/);
  await page.mouse.up();
  await expect(rows).toHaveText([/Pack the car/, fill, snacks, oil]);
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(row(page, snacks))).toBe(await checkLeft(row(page, fill)));

  // The parent's bottom edge: before its first subtask, drawn there.
  await dragOver(page, row(page, oil), row(page, pack), "bottom");
  await expect(row(page, fill)).toHaveClass(/drop-top/);
  await page.mouse.up();
  await expect(rows).toHaveText([/Pack the car/, oil, fill, snacks]);
  await expect.poll(moved).toBe(2);

  // A collapsed parent opens for a task nested into it.
  await rpc(page, "SetCollapsed", { clientId: SEED, taskId: p, collapsed: true });
  await expect(rows).toHaveText([/Pack the car/]);
  await seedTask(page, "Buy a map");
  await expect(rows).toHaveText([/Pack the car/, "Buy a map"]);
  await dropOn(page, row(page, "Buy a map"), row(page, pack), "child");
  await expect(rows).toHaveText([/Pack the car/, oil, fill, snacks, "Buy a map"]);
  await expect(row(page, pack).getByRole("button", { name: /subtasks done/ })).toHaveAttribute(
    "aria-expanded",
    "true",
  );
});

// AC-30: a parent is dragged with its block, and gets no make-child zone or subtask gap.
test("a dragged parent carries its subtasks and can't nest", async ({ page }) => {
  await seedTree(page);
  const q = await seedTask(page, "Call the garage");
  await seedSubtask(page, "Ask for a quote", q);
  const moved = answers(page, "MoveTask");
  await page.goto("/");
  const rows = page.getByRole("option");
  const [pack, fill, oil] = [
    row(page, "Pack the car"),
    row(page, "Fill the tank"),
    row(page, "Check the oil"),
  ];
  const snacks = row(page, "Buy snacks");

  await dragOver(page, pack, snacks, "child");
  // Its subtasks are faded with it; the right part of a row is only its bottom edge.
  await expect(pack).toHaveClass(/dragging/);
  await expect(fill).toHaveClass(/dragging/);
  await expect(oil).toHaveClass(/dragging/);
  await expect(snacks).toHaveClass(/drop-(top|bottom)/);
  await expect(snacks).not.toHaveClass(/drop-child/);
  // Over a subtask row: no drop at all.
  const quote = row(page, "Ask for a quote");
  const box = (await quote.boundingBox())!;
  await page.mouse.move(box.x + 80, box.y + 4, { steps: 4 });
  await page.mouse.move(box.x + 81, box.y + 4);
  await expect(page.locator(".drop-top, .drop-bottom, .drop-child, .drop-after")).toHaveCount(0);
  // The bottom edge of a shown parent is the end of its block, drawn on its last subtask.
  const garage = (await row(page, "Call the garage").boundingBox())!;
  await page.mouse.move(garage.x + 80, garage.y + garage.height - 4, { steps: 4 });
  await page.mouse.move(garage.x + 81, garage.y + garage.height - 4);
  await expect(quote).toHaveClass(/drop-after/);
  await page.mouse.up();
  await expect(rows).toHaveText([
    "Buy snacks",
    /Call the garage/,
    "Ask for a quote",
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
  ]);
  await settled(page); // the content slides sideways to its level
  expect(await checkLeft(fill)).toBeGreaterThan(await checkLeft(pack));
  await expect(page.locator(".dragging")).toHaveCount(0);
  await expect.poll(moved).toBe(1);
  await page.keyboard.press("Meta+z");
  await expect(rows).toHaveText([
    /Pack the car/,
    "Fill the tank",
    "Check the oil",
    "Buy snacks",
    /Call the garage/,
    "Ask for a quote",
  ]);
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

// AC-28: x on a subtask hides it after the grace period and counts it; x on the parent completes
// its open subtasks, and the whole block fades and hides together.
test("x completes a subtask, then the parent with its block", async ({ page }) => {
  const completed = answers(page, "CompleteTask");
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const selected = page.getByRole("option", { selected: true });
  const parent = row(page, "Pack the car");
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);

  await row(page, "Fill the tank").click();
  await expect(selected).toHaveText("Fill the tank");
  await page.keyboard.press("x");
  await expect(row(page, "Fill the tank").getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(parent.getByRole("button", { name: "1 of 2 subtasks done" })).toHaveText("1/2");
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);
  await expect(selected).toHaveText("Check the oil");

  await page.keyboard.press("k");
  await expect(selected).toHaveText(/Pack the car/);
  const oil = row(page, "Check the oil");
  const parentFades = fades(parent);
  const oilFades = fades(oil);
  const start = Date.now();
  await page.keyboard.press("x");
  await expect(parent.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(oil.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(parent.getByRole("button", { name: "2 of 2 subtasks done" })).toBeVisible();
  // The subtask completed earlier stays hidden; the block fades as one.
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);
  expect(await parentFades).toBe(true);
  expect(await oilFades).toBe(true);

  await expect(rows).toHaveText(["Buy snacks"]);
  expect(Date.now() - start).toBeGreaterThanOrEqual(500);
  await expect(selected).toHaveText("Buy snacks");

  await expect.poll(completed).toBe(2);
  await page.reload();
  await expect(rows).toHaveText(["Buy snacks"]);
  await page.getByRole("button", { name: "Show completed" }).click();
  await expect(rows).toHaveText([/Pack the car/, "Fill the tank", "Check the oil", "Buy snacks"]);
});

// AC-28: reopening a subtask within its parent's grace period reopens the parent, and both stay.
test("x on a subtask in its parent's grace period keeps the block", async ({ page }) => {
  await seedTree(page);
  await page.goto("/");
  const rows = page.getByRole("option");
  const selected = page.getByRole("option", { selected: true });
  const parent = row(page, "Pack the car");

  await row(page, "Fill the tank").click();
  await page.keyboard.press("k");
  await expect(selected).toHaveText(/Pack the car/);
  await page.keyboard.press("x");
  await expect(parent.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await expect(selected).toHaveText("Check the oil");
  await page.keyboard.press("x");
  await expect(
    row(page, "Check the oil").getByRole("checkbox", { name: "Done" }),
  ).not.toBeChecked();
  await expect(parent.getByRole("checkbox", { name: "Done" })).not.toBeChecked();

  await page.clock.runFor(1000); // well past the grace period
  await expect(rows).toHaveText([/Pack the car/, "Check the oil", "Buy snacks"]);
  await expect(parent.getByRole("button", { name: "1 of 2 subtasks done" })).toBeVisible();
  await expect(selected).toHaveText("Check the oil");
  await expect(parent).toHaveCSS("opacity", "1");
});

// AC-31: the filter shows a matching subtask under its parent, dimmed as context; a matching
// parent shows all its subtasks.
test("the filter shows a matching subtask under its dimmed parent", async ({ page }) => {
  const p = await seedTask(page, "Release");
  await seedSubtask(page, "Tag", p);
  await seedSubtask(page, "Notes", p);
  await seedTask(page, "Buy snacks");
  await page.goto("/");
  const rows = page.getByRole("option");
  const bar = page.getByRole("textbox", { name: "New task" });
  const release = row(page, "Release");
  const plain = await titleColor(release, "Release");

  await bar.fill("/release");
  await expect(rows).toHaveText([/Release/, "Tag", "Notes"]);
  await expect(page.getByText("1 matching “release”")).toBeVisible();
  expect(await checkLeft(row(page, "Tag"))).toBeGreaterThan(await checkLeft(release));

  await bar.fill("tag");
  await expect(rows).toHaveText([/Release/, "Tag"]);
  await expect(page.getByText("1 matching “tag”")).toBeVisible();
  await expect.poll(() => titleColor(release, "Release")).not.toBe(plain);
  expect(await checkLeft(row(page, "Tag"))).toBeGreaterThan(await checkLeft(release));
  // Enter goes to the first match, not to its context.
  await bar.press("Enter");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Tag");

  await page.keyboard.press("Escape"); // leaves the row
  await page.keyboard.press("Escape"); // clears the filter
  await expect(rows).toHaveText([/Release/, "Tag", "Notes", "Buy snacks"]);
  expect(await titleColor(release, "Release")).toBe(plain);
});

// AC-9: week cells list top-level tasks only; a parent moved in a cell keeps its subtasks, and
// dragged to another day's cell it carries them there.
test("week cells show parents only, and a parent moved there carries its subtasks", async ({
  page,
}) => {
  const moved = answers(page, "MoveTask");
  await seedTree(page);
  await openViews(page);
  await page.keyboard.press("w");
  await expect(cellRows(page, TUE)).toHaveText(["Pack the car", "Buy snacks"]);
  await expect(selectedRow(page)).toHaveText("Pack the car");

  // Alt+↓ in the cell moves the parent at the top level, past Buy snacks, with its block.
  await page.keyboard.press("Alt+ArrowDown");
  await expect(cellRows(page, TUE)).toHaveText(["Buy snacks", "Pack the car"]);
  await expect.poll(moved).toBe(1);

  // Dropped on Wednesday's empty area, it takes its subtasks to Wednesday.
  await press(page, cellRow(page, TUE, "Pack the car"));
  await moveTo(page, await pointOf({ empty: cell(page, WED) }));
  await page.mouse.up();
  await expect(cellRows(page, WED)).toHaveText(["Pack the car"]);
  await expect(cellRows(page, TUE)).toHaveText(["Buy snacks"]);
  await expect.poll(moved).toBe(2);

  await page.keyboard.press("Shift+L");
  await page.keyboard.press("ArrowRight"); // Wednesday
  await expect(listRows(page)).toHaveText([/Pack the car/, "Fill the tank", "Check the oil"]);

  await page.reload();
  await expect(listRows(page)).toHaveText(["Buy snacks"]); // today, Tuesday
  await page.keyboard.press("ArrowRight");
  await expect(listRows(page)).toHaveText([/Pack the car/, "Fill the tank", "Check the oil"]);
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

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

// AC-16..AC-23 of dependencies: linking tasks from the keyboard, the row glyphs, the links in the
// expanded row and undo. Marked fixme until the link popover and glyphs exist (plan slices 6-7).
//
// Accessible names these specs rely on (the UI slices implement them):
// - the task list is the listbox "Tasks"; its rows are options named by title;
// - row glyphs are images "Blocked" (an unfinished blocker) and "Linked" (any other live link);
// - the link popover is a dialog with a "Blocked by"/"Depends on" radio switch, a combobox
//   filter and a listbox of option candidates; cycle candidates are aria-disabled;
// - the expanded row's links are groups named "Blocked by", "Blocks", "Depends on", "Needed by",
//   each link with an "Unlink" button.
import type { Locator, Page } from "@playwright/test";
import { addTasks, expect, test } from "./fixtures";

/** The Connect procedure prefix of the planner service. */
const API = "/dayplan.v1.PlannerService";

/** The client ID used to seed data through the API, so the UI's own undo history stays empty. */
const SEED = "e2e-seed";

/** Calls a planner RPC with the Connect JSON protocol and returns the decoded response. */
async function rpc<T>(page: Page, method: string, body: object): Promise<T> {
  const res = await page.request.post(`${API}/${method}`, { data: body });
  if (!res.ok()) throw new Error(`${method}: ${res.status()} ${await res.text()}`);
  return (await res.json()) as T;
}

/** Adds a task through the API (on `day`, "YYYY-MM-DD", or today) and returns its ID. */
async function seedTask(page: Page, title: string, day?: string): Promise<string> {
  const body: Record<string, unknown> = { clientId: SEED, title };
  if (day) {
    const [year, month, d] = day.split("-").map(Number);
    body.day = { year, month, day: d };
  }
  const res = await rpc<{ task: { id: string } }>(page, "AddTask", body);
  return res.task.id;
}

/** Links `dependent` to `prereq` through the API: "dependent <kind> prereq". */
async function seedLink(
  page: Page,
  dependent: string,
  prereq: string,
  kind: "LINK_KIND_BLOCKED_BY" | "LINK_KIND_DEPENDS_ON",
): Promise<void> {
  await rpc(page, "LinkTasks", {
    clientId: SEED,
    taskId: dependent,
    prerequisiteTaskId: prereq,
    kind,
  });
}

/** Counts the requests the page sends to `method` (e.g. "LinkTasks"). */
function requests(page: Page, method: string): () => number {
  let n = 0;
  page.on("request", (r) => {
    if (r.url().endsWith(`/${method}`)) n++;
  });
  return () => n;
}

/** The rows of the day list. */
function rows(page: Page): Locator {
  return page.getByRole("listbox", { name: "Tasks" }).getByRole("option");
}

/** The row of the task titled `title`. */
function row(page: Page, title: string): Locator {
  return rows(page).filter({ hasText: title });
}

/** The blocked and link glyphs of a row. */
function glyphs(page: Page, title: string): { blocked: Locator; linked: Locator } {
  const r = row(page, title);
  return {
    blocked: r.getByRole("img", { name: "Blocked" }),
    linked: r.getByRole("img", { name: "Linked" }),
  };
}

/** Moves the selection with j until the row titled `title` is selected. */
async function select(page: Page, title: string): Promise<void> {
  const selected = page.getByRole("listbox", { name: "Tasks" }).getByRole("option", {
    selected: true,
  });
  const n = await rows(page).count();
  for (let i = 0; i <= n; i++) {
    if ((await selected.count()) === 1 && (await selected.textContent())?.includes(title)) return;
    await page.keyboard.press("j");
  }
  await expect(selected).toContainText(title);
}

/** Opens the app on today (with tasks seeded) and frees the keyboard from the new-task line. */
async function open(page: Page): Promise<void> {
  await page.goto("/");
  await expect(rows(page).first()).toBeVisible();
  await page.getByRole("textbox", { name: "New task" }).first().blur();
}

/** The link popover and its parts. */
function popover(page: Page) {
  const dialog = page.getByRole("dialog");
  return {
    dialog,
    filter: dialog.getByRole("combobox"),
    blockedBy: dialog.getByRole("radio", { name: "Blocked by" }),
    dependsOn: dialog.getByRole("radio", { name: "Depends on" }),
    candidate: (title: string) => dialog.getByRole("option").filter({ hasText: title }),
  };
}

// AC-16: select B, `l`, type part of A's title, Enter: B is blocked at once, the popover stays
// open with the filter cleared, and Esc closes it with B still selected.
test.fixme("links from the keyboard and keeps the popover open", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Buy paint", "Paint the wall");
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  const p = popover(page);

  await select(page, "Paint the wall");
  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();
  await expect(p.filter).toBeFocused();
  await expect(p.blockedBy).toBeChecked(); // the default kind
  await page.keyboard.type("paint");
  await expect(p.candidate("Buy paint")).toBeVisible();
  await page.keyboard.press("Enter");

  await expect(glyphs(page, "Paint the wall").blocked).toBeVisible();
  await expect(p.dialog).toBeVisible();
  await expect(p.filter).toHaveValue("");
  await expect(p.filter).toBeFocused();

  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await expect(page.getByRole("option", { selected: true })).toContainText("Paint the wall");

  await page.reload(); // it was saved
  await expect(glyphs(page, "Paint the wall").blocked).toBeVisible();
});

// AC-17: Tab switches to Depends on; a soft link shows the link glyph on both ends and blocks
// nothing. A then blocking C shows the blocked glyph on C only.
test.fixme("a soft link shows the link glyph on both tasks", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Draft the plan", "Review the plan", "Present the plan");
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  const p = popover(page);
  const a = glyphs(page, "Draft the plan");
  const b = glyphs(page, "Review the plan");
  const c = glyphs(page, "Present the plan");

  await select(page, "Review the plan");
  await page.keyboard.press("l");
  await page.keyboard.press("Tab");
  await expect(p.dependsOn).toBeChecked();
  await page.keyboard.type("draft");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);

  await expect(a.linked).toBeVisible();
  await expect(b.linked).toBeVisible();
  await expect(a.blocked).toHaveCount(0);
  await expect(b.blocked).toHaveCount(0);

  // C blocked by A.
  await select(page, "Present the plan");
  await page.keyboard.press("l");
  await expect(p.blockedBy).toBeChecked();
  await page.keyboard.type("draft");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");

  await expect(c.blocked).toBeVisible();
  await expect(c.linked).toHaveCount(0); // at most one glyph: blocked wins
  await expect(a.blocked).toHaveCount(0);
  await expect(a.linked).toBeVisible();
  await expect(b.blocked).toHaveCount(0);
});

// AC-18: a linked task shows as linked with its kind; picking it with the same kind unlinks.
test.fixme("picking a linked task with the same kind removes the link", async ({ page }) => {
  const a = await seedTask(page, "Get keys");
  const b = await seedTask(page, "Open office");
  await seedLink(page, b, a, "LINK_KIND_BLOCKED_BY");
  await open(page);
  const p = popover(page);
  await expect(glyphs(page, "Open office").blocked).toBeVisible();

  await select(page, "Open office");
  await page.keyboard.press("l");
  await expect(p.candidate("Get keys")).toContainText("Blocked by");
  await page.keyboard.type("keys");
  await page.keyboard.press("Enter");

  await expect(glyphs(page, "Open office").blocked).toHaveCount(0);
  await expect(glyphs(page, "Open office").linked).toHaveCount(0);
  await expect(glyphs(page, "Get keys").linked).toHaveCount(0);
  await expect(p.dialog).toBeVisible(); // still open for more links
  await page.keyboard.press("Escape");
});

// AC-19: with A blocks B and B blocks C, C is disabled on A for Blocked by ("would create a
// cycle", Enter does nothing) and can be picked with Depends on.
test.fixme("candidates that would create a cycle are disabled", async ({ page }) => {
  const a = await seedTask(page, "Design");
  const b = await seedTask(page, "Build");
  const c = await seedTask(page, "Release");
  await seedLink(page, b, a, "LINK_KIND_BLOCKED_BY");
  await seedLink(page, c, b, "LINK_KIND_BLOCKED_BY");
  const links = requests(page, "LinkTasks");
  await open(page);
  const p = popover(page);

  await select(page, "Design");
  await page.keyboard.press("l");
  await expect(p.blockedBy).toBeChecked();
  await page.keyboard.type("release");
  const cand = p.candidate("Release");
  await expect(cand).toHaveAttribute("aria-disabled", "true");
  await expect(cand).toContainText("would create a cycle");
  await page.keyboard.press("Enter");
  await expect(p.dialog).toBeVisible();
  await expect(glyphs(page, "Design").blocked).toHaveCount(0);
  expect(links()).toBe(0);

  await page.keyboard.press("Tab");
  await expect(p.dependsOn).toBeChecked();
  await expect(cand).not.toHaveAttribute("aria-disabled", "true");
  await page.keyboard.press("Enter");
  await expect.poll(links).toBe(1);
  await page.keyboard.press("Escape");
  await expect(glyphs(page, "Design").linked).toBeVisible();
  await expect(glyphs(page, "Design").blocked).toHaveCount(0);
});

// AC-20: the expanded row groups its links (with the other task's day when it isn't today), and
// the unlink glyph removes one.
test.fixme("the expanded row lists links and unlinks in place", async ({ page }) => {
  const a = await seedTask(page, "Collect the parcel", "2026-12-03");
  const b = await seedTask(page, "Assemble the shelf");
  const c = await seedTask(page, "Fill the shelf");
  await seedLink(page, b, a, "LINK_KIND_BLOCKED_BY");
  await seedLink(page, c, b, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const r = row(page, "Assemble the shelf");
  await expect(glyphs(page, "Assemble the shelf").blocked).toBeVisible();

  await select(page, "Assemble the shelf");
  await page.keyboard.press("Shift+Enter");
  const blockedBy = r.getByRole("group", { name: "Blocked by" });
  const neededBy = r.getByRole("group", { name: "Needed by" });
  await expect(blockedBy).toContainText("Collect the parcel");
  await expect(blockedBy).toContainText("Dec 3");
  await expect(neededBy).toContainText("Fill the shelf");
  await expect(r.getByRole("group", { name: "Blocks" })).toHaveCount(0); // empty groups omitted
  await expect(r.getByRole("group", { name: "Depends on" })).toHaveCount(0);

  await blockedBy.getByRole("button", { name: /Unlink/ }).click();
  await expect(r.getByText("Collect the parcel")).toHaveCount(0);
  await expect(glyphs(page, "Assemble the shelf").blocked).toHaveCount(0);
  await expect(neededBy).toContainText("Fill the shelf");
});

// AC-21: Cmd+Z removes a link just made, with its glyph; Cmd+Shift+Z brings both back.
test.fixme("Cmd+Z undoes a link and Cmd+Shift+Z redoes it", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Order parts", "Assemble");
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  const p = popover(page);
  const b = glyphs(page, "Assemble");
  const a = glyphs(page, "Order parts");

  await select(page, "Assemble");
  await page.keyboard.press("l");
  await page.keyboard.type("order");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await expect(b.blocked).toBeVisible();

  await page.keyboard.press("Meta+z");
  await expect(b.blocked).toHaveCount(0);
  await expect(a.linked).toHaveCount(0);
  await expect(rows(page)).toHaveText(["Order parts", "Assemble"]); // only the link was undone

  await page.keyboard.press("Meta+Shift+z");
  await expect(b.blocked).toBeVisible();
  await expect(a.linked).toBeVisible();
});

// AC-22: completing the blocker turns the dependent's blocked glyph into the link glyph, live.
test.fixme("completing the blocker updates the dependent's glyph", async ({ page }) => {
  const a = await seedTask(page, "Receive invoice");
  const b = await seedTask(page, "Pay invoice");
  await seedLink(page, b, a, "LINK_KIND_BLOCKED_BY");
  await open(page);
  const glyph = glyphs(page, "Pay invoice");
  await expect(glyph.blocked).toBeVisible();

  await select(page, "Receive invoice");
  await page.keyboard.press("x");
  await expect(glyph.blocked).toHaveCount(0);
  await expect(glyph.linked).toBeVisible();
});

// AC-23: Esc on the popover with a filter typed closes it, links nothing, and list keys work.
test.fixme("Esc closes the popover without changes", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Get approval", "Spend budget");
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  const links = requests(page, "LinkTasks");
  const p = popover(page);

  await select(page, "Spend budget");
  await page.keyboard.press("l");
  await page.keyboard.type("approval");
  await expect(p.candidate("Get approval")).toBeVisible();
  await page.keyboard.press("Escape");

  await expect(p.dialog).toHaveCount(0);
  expect(links()).toBe(0);
  await expect(glyphs(page, "Spend budget").blocked).toHaveCount(0);
  await expect(glyphs(page, "Spend budget").linked).toHaveCount(0);
  await expect(page.getByRole("option", { selected: true })).toContainText("Spend budget");
  await page.keyboard.press("k"); // list keys reach the list again
  await expect(page.getByRole("option", { selected: true })).toContainText("Get approval");
});

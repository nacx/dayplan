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

// Priority: the dot after the title, `p` / Shift+P, a click on the dot, undo and the footer hint.
import type { Locator, Page } from "@playwright/test";
import { addTasks, expect, failNextWrites, setDelay, test } from "./fixtures";

/** The priority dot of the row titled `title`. */
function dot(page: Page, title: string): Locator {
  return page
    .getByRole("option")
    .filter({ hasText: title })
    .getByRole("button", { name: /^Priority: / });
}

/** Counts the SetPriority calls the UI sends. */
function calls(page: Page): () => number {
  let n = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/SetPriority")) n++;
  });
  return () => n;
}

// AC-10: `p` cycles none → low → medium → high → none and Shift+P backwards on the selected task;
// with no selection, or in a text field, `p` changes nothing.
test("p and Shift+P cycle the selected task's priority", async ({ page }) => {
  const sent = calls(page);
  await page.goto("/");
  await addTasks(page, "Write report");
  const input = page.getByRole("textbox", { name: "New task" });
  await input.blur();
  const priority = dot(page, "Write report");
  const selected = page.getByRole("option", { selected: true });

  await page.keyboard.press("j");
  await expect(priority).toHaveAccessibleName("Priority: none");
  for (const level of ["low", "medium", "high", "none"]) {
    await page.keyboard.press("p");
    await expect(priority).toHaveAccessibleName(`Priority: ${level}`);
    await expect(selected).toHaveText("Write report");
  }
  await expect(priority).toHaveClass(/quiet/); // no dot, only the ring of the selected row
  for (const level of ["high", "medium"]) {
    await page.keyboard.press("Shift+P");
    await expect(priority).toHaveAccessibleName(`Priority: ${level}`);
    await expect(selected).toHaveText("Write report");
  }
  await expect.poll(sent).toBe(6);

  // In the title's edit `p` is typed, and the dot hides while editing.
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await expect(priority).toHaveCount(0);
  await page.keyboard.press("p");
  await expect(title).toHaveValue("Write reportp");
  await page.keyboard.press("Escape");
  await expect(priority).toHaveAccessibleName("Priority: medium");

  // With no task selected `p` does nothing; in the bar it is typed. The keys are handled in
  // order, so once the bar shows the "p" the earlier press has been handled too.
  await page.keyboard.press("Escape"); // leaves the row for the bar
  await expect(input).toBeFocused();
  await input.blur();
  await expect(selected).toHaveCount(0);
  await page.keyboard.press("p");
  await input.focus();
  await page.keyboard.press("p");
  await expect(input).toHaveValue("p");
  await expect(priority).toHaveAccessibleName("Priority: medium");
  expect(sent()).toBe(6);
});

// AC-11: a task with no priority shows a faint ring only when hovered or selected; a click on it
// sets low, another sets medium, and the title doesn't enter edit mode.
test("a click on the ring or the dot cycles the priority", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report", "Call mum");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const rows = page.getByRole("option");
  const report = dot(page, "Write report");
  const mum = dot(page, "Call mum");
  const away = () => page.mouse.move(1, 1);

  await away();
  await expect(report).toHaveCSS("opacity", "0");
  await expect(mum).toHaveCSS("opacity", "0");

  await rows.filter({ hasText: "Call mum" }).hover();
  await expect(mum).toHaveCSS("opacity", "1");
  await expect(report).toHaveCSS("opacity", "0");

  await away();
  await page.keyboard.press("j"); // selects "Write report"
  await expect(report).toHaveCSS("opacity", "1");
  await expect(mum).toHaveCSS("opacity", "0");

  await mum.click();
  await expect(mum).toHaveAccessibleName("Priority: low");
  await mum.click();
  await expect(mum).toHaveAccessibleName("Priority: medium");
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
  await expect(page.getByRole("option", { selected: true })).toHaveText("Write report");

  // A dot stays visible on a row that is neither hovered nor selected.
  await away();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("option", { selected: true })).toHaveCount(0);
  await expect(mum).toHaveCSS("opacity", "1");
  await expect(report).toHaveCSS("opacity", "0");

  await page.reload();
  await expect(dot(page, "Call mum")).toHaveAccessibleName("Priority: medium");
});

// AC-12: the dots are named "Priority: low", "Priority: medium" and "Priority: high" and have
// three different colors.
test("each level's dot has its name and its own color", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Low one", "Medium one", "High one");
  await page.getByRole("textbox", { name: "New task" }).blur();

  for (const presses of [1, 2, 3]) {
    await page.keyboard.press("j");
    for (let i = 0; i < presses; i++) await page.keyboard.press("p");
  }
  const levels = ["low", "medium", "high"] as const;
  const titles = { low: "Low one", medium: "Medium one", high: "High one" };
  const fills: string[] = [];
  for (const level of levels) {
    const d = dot(page, titles[level]);
    await expect(d).toHaveAccessibleName(`Priority: ${level}`);
    await expect(page.getByRole("button", { name: `Priority: ${level}` })).toHaveCount(1);
    fills.push(await d.locator("circle").evaluate((c) => getComputedStyle(c).fill));
  }
  expect(new Set(fills).size).toBe(3);
  for (const fill of fills) expect(fill).not.toBe("none");
});

// AC-13: three presses of `p` are one undo step: Cmd+Z goes back to no priority, Cmd+Shift+Z
// to high.
test("Cmd+Z undoes a run of p presses at once and Cmd+Shift+Z redoes it", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const priority = dot(page, "Write report");

  await page.keyboard.press("j");
  for (let i = 0; i < 3; i++) await page.keyboard.press("p");
  await expect(priority).toHaveAccessibleName("Priority: high");

  await page.keyboard.press("Meta+z");
  await expect(priority).toHaveAccessibleName("Priority: none");
  await expect(priority).toHaveClass(/quiet/);

  // Undo history belongs to this page's client, so the core is checked only at the end.
  await page.keyboard.press("Meta+Shift+z");
  await expect(priority).toHaveAccessibleName("Priority: high");
  await page.reload();
  await expect(dot(page, "Write report")).toHaveAccessibleName("Priority: high");
});

// AC-14: a priority change the core rejects shows at once, then reverts with the quiet notice.
test("a failed priority change is rolled back with the quiet notice", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const priority = dot(page, "Write report");

  await setDelay(page, 500);
  await failNextWrites(page, 1);
  await page.keyboard.press("j");
  await page.keyboard.press("p");
  await expect(priority).toHaveAccessibleName("Priority: low"); // before the core answers
  await expect(page.getByRole("status")).toHaveText("Couldn't save — change reverted");
  await expect(priority).toHaveAccessibleName("Priority: none");
});

// AC-15: the key-hints footer lists `p` for priority.
test("the footer lists p for priority", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("footer.hints")).toContainText("p priority");
});

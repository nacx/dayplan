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

// Task statuses: the waiting glyphs, tags and descriptions on rows, and the keys on a waiting task.
import type { Locator, Page } from "@playwright/test";
import { expect, type PhaseName, seedTask, setPhase, test } from "./fixtures";

/** The row titled `title`. */
function row(page: Page, title: string): Locator {
  return page.getByRole("option").filter({ hasText: title });
}

/** The check of the row titled `title`. */
function check(page: Page, title: string): Locator {
  return row(page, title).getByRole("checkbox", { name: "Done" });
}

/** Each status: a task title, its phase, full name, tooltip and tag (none for "In progress"'s span). */
const STATUSES: { title: string; phase: PhaseName; name: string; tip: string; tag?: string }[] = [
  {
    title: "Book flights",
    phase: "PHASE_TODO",
    name: "To do",
    tip: "Click to start · right-click for status",
  },
  {
    title: "Draft roadmap",
    phase: "PHASE_DOING",
    name: "In progress",
    tip: "In progress · click to complete",
  },
  {
    title: "Send proposal",
    phase: "PHASE_WAITING_FOR_FEEDBACK",
    name: "Waiting for feedback",
    tip: "Waiting for feedback · click to start · right-click for status",
    tag: "Feedback",
  },
  {
    title: "Retry budget PR",
    phase: "PHASE_WAITING_FOR_REVIEW",
    name: "Waiting for review",
    tip: "Waiting for review · click to start · right-click for status",
    tag: "Review",
  },
  {
    title: "Chase legal",
    phase: "PHASE_NEEDS_FOLLOW_UP",
    name: "Needs follow-up",
    tip: "Needs follow-up · click to start · right-click for status",
    tag: "Follow-up",
  },
  { title: "Reply to Dana", phase: "PHASE_DONE", name: "Done", tip: "Done · click to reopen" },
];

// AC-17: each check's accessible description and tooltip name its status, the three waiting rows
// show different tags, and none of them shows the blocked glyph.
test("each status has its description, tooltip and tag", async ({ page }) => {
  for (const s of STATUSES) {
    const id = await seedTask(page, s.title);
    if (s.phase !== "PHASE_TODO") await setPhase(page, id, s.phase);
  }
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("h"); // shows the task done today
  await expect(page.getByRole("option")).toHaveCount(STATUSES.length);

  for (const s of STATUSES) {
    const c = check(page, s.title);
    await expect(c).toHaveAccessibleDescription(s.name);
    await expect(c).toHaveAttribute("title", s.tip);
    if (s.phase !== "PHASE_TODO") expect(s.tip).toContain(s.name);
  }
  await expect(check(page, "Book flights")).toHaveAttribute("aria-checked", "false");
  await expect(check(page, "Draft roadmap")).toHaveAttribute("aria-checked", "mixed");
  await expect(check(page, "Reply to Dana")).toBeChecked();

  const waiting = STATUSES.filter((s) => s.tag);
  for (const s of waiting) {
    const r = row(page, s.title);
    await expect(check(page, s.title)).toHaveAttribute("aria-checked", "mixed");
    const tag = r.getByRole("button", { name: s.tag, exact: true });
    await expect(tag).toBeVisible();
    await expect(tag).toHaveAttribute("title", `${s.name} · click to change`);
    for (const other of waiting.filter((o) => o !== s)) {
      await expect(r.getByRole("button", { name: other.tag, exact: true })).toHaveCount(0);
    }
    await expect(r.getByRole("img", { name: "Blocked" })).toHaveCount(0);
    // Its own glyph, in a dashed outline.
    await expect(check(page, s.title)).toHaveCSS("border-top-style", "dashed");
  }
  await expect(check(page, "Book flights")).toHaveCSS("border-top-style", "solid");
  await expect(row(page, "Draft roadmap").getByText("In progress", { exact: true })).toBeVisible();
});

// AC-15: on a task in Needs follow-up, Space and `s` start it, `x` completes it, and `x` again
// reopens it to To do, not to its earlier waiting status.
test("Space, s and x on a waiting task", async ({ page }) => {
  const id = await seedTask(page, "Chase legal");
  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await page.goto("/");
  await page.getByRole("textbox", { name: "New task" }).blur();
  const c = check(page, "Chase legal");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText(/Chase legal/);

  await page.keyboard.press("Space");
  await expect(c).toHaveAccessibleDescription("In progress");

  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("s");
  await expect(c).toHaveAccessibleDescription("In progress");

  await setPhase(page, id, "PHASE_NEEDS_FOLLOW_UP");
  await expect(c).toHaveAccessibleDescription("Needs follow-up");
  await page.keyboard.press("x");
  await expect(c).toHaveAccessibleDescription("Done");
  await expect(c).toBeChecked();
  await page.keyboard.press("x"); // within the grace period: the row is still there
  await expect(c).toHaveAccessibleDescription("To do");
  await expect(c).toHaveAttribute("aria-checked", "false");

  await page.reload();
  await expect(check(page, "Chase legal")).toHaveAccessibleDescription("To do");
});

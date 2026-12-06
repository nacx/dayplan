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

// A click on a delivered notification (AC-14, AC-16): the shell sends the UI a `reveal` event
// {id, day}, and the UI shows the list on the day showing the task, with its row selected and in
// view; a carried-over task shows on today, and a task since completed or deleted shows today
// with nothing selected. The events are sent as the shell would (shellEvent); the clock starts at
// NOW, Tue Dec 1 09:00.
import type { Page } from "@playwright/test";
import {
  bar,
  FRI,
  listRows,
  MON,
  open,
  plusDays,
  selectedRow,
  tab,
  THU,
  TUE,
  WED,
} from "./calendar";
import { expect, rpc, SEED, seedSubtask, seedTask, shellEmits, shellEvent, test } from "./fixtures";

/** Sends the UI the shell's reveal of task `id`, planned for `day`, as a notification click does. */
function reveal(page: Page, id: string, day: string): Promise<void> {
  return shellEvent(page, "reveal", { id, day });
}

/** The list's heading: the day shown. */
function heading(page: Page) {
  return page.getByRole("heading", { level: 1 });
}

/** Asserts the list shows today with nothing selected. */
async function expectTodayNothingSelected(page: Page): Promise<void> {
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await expect(selectedRow(page)).toHaveCount(0);
}

// The shell keeps a reveal that arrives before the UI listens (a click that launched the app)
// until the UI says it is ready.
test("the UI tells the shell it is ready once it listens", async ({ page }) => {
  const emits = await shellEmits(page);
  await open(page);
  await expect.poll(emits).toContain("shell:ready");
});

// AC-14: from the week view, the click shows the list on the task's day with the task selected.
test("a click from the week view shows the task's day in the list, selected", async ({ page }) => {
  await seedTask(page, "Buy milk", WED);
  const id = await seedTask(page, "Call Ann", WED);
  await open(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");

  await reveal(page, id, WED);
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");
  await expect(selectedRow(page)).toBeFocused();
  await expect(selectedRow(page)).toBeInViewport();

  // The keys act on the revealed row.
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann"); // the last row stays
  await page.keyboard.press("k");
  await expect(selectedRow(page)).toHaveAccessibleName("Buy milk");
});

// AC-14: from another day, a task far down a long day is selected and scrolled into view.
test("a click from another day shows the task's day, scrolled to the task", async ({ page }) => {
  for (let i = 1; i <= 40; i++) await seedTask(page, `Errand ${i}`, FRI);
  const id = await seedTask(page, "Call Ann", FRI);
  await open(page);
  await page.keyboard.press("ArrowLeft");
  await expect(heading(page)).toHaveText("Yesterday, Nov 30");

  await reveal(page, id, FRI);
  await expect(heading(page)).toHaveText("Fri, Dec 4");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");
  await expect(selectedRow(page)).toBeInViewport();
  await expect(listRows(page).first()).not.toBeInViewport();
});

// AC-14: the day in the notification is the task's day when it was delivered; a task moved since
// shows on its current day.
test("a click shows the task's current day", async ({ page }) => {
  const id = await seedTask(page, "Call Ann", WED);
  await open(page);

  await reveal(page, id, FRI);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");
});

// AC-14: a subtask is selected on its row; under a collapsed parent, the parent shows its
// subtasks first.
test("a click on a subtask shows it under its parent, selected", async ({ page }) => {
  const parent = await seedTask(page, "Plan the trip", WED);
  await seedSubtask(page, "Pack", parent);
  const id = await seedSubtask(page, "Book the hotel", parent);
  await rpc(page, "SetCollapsed", { clientId: SEED, taskId: parent, collapsed: true });
  await open(page);

  await reveal(page, id, WED);
  await expect(heading(page)).toHaveText("Tomorrow, Dec 2");
  await expect(selectedRow(page)).toHaveAccessibleName("Book the hotel");
  await expect(selectedRow(page)).toBeFocused();
  await expect(listRows(page)).toHaveCount(3);
});

// AC-14: a day outside the loaded range loads, then shows the task.
test("a click on a task months ahead loads its day and selects it", async ({ page }) => {
  const day = plusDays(TUE, 120);
  const id = await seedTask(page, "Renew passport", day);
  await open(page);

  await reveal(page, id, day);
  await expect(heading(page)).toHaveText("Wed, Mar 31");
  await expect(selectedRow(page)).toHaveAccessibleName("Renew passport");
});

// AC-14 edge: an unfinished task from an earlier day is carried over: it shows on today.
test("a click on a carried-over task shows it on today", async ({ page }) => {
  await seedTask(page, "Water plants");
  const id = await seedTask(page, "Call Ann", MON);
  await open(page);
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  await expect(heading(page)).toHaveText("Thu, Dec 3");

  await reveal(page, id, MON);
  await expect(heading(page)).toHaveText("Tue, Dec 1");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");
  await expect(selectedRow(page).getByRole("img", { name: "Carried over" })).toBeVisible();
});

// AC-14: a `/` filter that hides the task is cleared; one that shows it stays.
test("a click clears a filter that hides the task", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await seedTask(page, "Buy milk");
  await open(page);
  await page.keyboard.press("/");
  await page.keyboard.type("milk");
  await expect(listRows(page)).toHaveCount(1);

  await reveal(page, id, TUE);
  await expect(listRows(page)).toHaveCount(2);
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");
  await expect(selectedRow(page)).toBeFocused();
  await expect(bar(page)).toHaveValue("");
});

// AC-16: a task deleted since the notification: today, nothing selected.
test("a click on a deleted task shows today with nothing selected", async ({ page }) => {
  await seedTask(page, "Buy milk");
  const id = await seedTask(page, "Call Ann", THU);
  await rpc(page, "DeleteTask", { clientId: SEED, taskId: id });
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("w");

  await reveal(page, id, THU);
  await expectTodayNothingSelected(page);
});

// AC-16: a task completed since the notification: today, nothing selected, even with completed
// tasks shown.
test("a click on a completed task shows today with nothing selected", async ({ page }) => {
  await seedTask(page, "Buy milk");
  const id = await seedTask(page, "Call Ann", WED);
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: id });
  await open(page);
  await page.getByRole("button", { name: "Show completed" }).click();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("j");
  await expect(selectedRow(page)).toHaveAccessibleName("Call Ann");

  await reveal(page, id, WED);
  await expectTodayNothingSelected(page);
});

// AC-16: an unknown id (a notification from another database): today, nothing selected.
test("a click on an unknown task shows today with nothing selected", async ({ page }) => {
  await seedTask(page, "Buy milk", WED);
  await open(page);
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("j");

  await reveal(page, "6f1c2b9e-0000-4000-8000-000000000000", WED);
  await expectTodayNothingSelected(page);
});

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

// Reminders delivered as notifications (AC-10, AC-11, AC-15, AC-16): the server runs the app's
// notify adapter with a recording notifier, so these specs see what macOS would have shown.
// The real alert, its Options menu and the permission prompt are checked by a human.
import type { Page } from "@playwright/test";
import {
  expect,
  notifications,
  pbDate,
  remindAt,
  respond,
  rpc,
  SEED,
  seedReminder,
  seedTask,
  setNow,
  test,
} from "./fixtures";

/** Waits until `n` notifications were sent and returns them. */
async function sent(page: Page, n: number) {
  await expect.poll(async () => (await notifications(page)).sent.length).toBe(n);
  return (await notifications(page)).sent;
}

/** Delivers a reminder for a new task at 09:30 and returns the task's ID. */
async function delivered(page: Page, title: string): Promise<string> {
  const id = await seedTask(page, title);
  await seedReminder(page, id, "2026-12-01T09:30:00+01:00");
  await page.goto("/");
  await setNow(page, "2026-12-01T09:30:00+01:00");
  await sent(page, 1);
  return id;
}

// AC-10: at its time a reminder shows exactly one notification, titled with the task (no notes), and is consumed.
test("a reminder is shown once at its time and consumed", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await rpc(page, "UpdateTask", {
    clientId: SEED,
    task: { id, notes: "secret notes" },
    updateMask: "notes",
  });
  await seedReminder(page, id, "2026-12-01T09:30:00+01:00");
  // Other tasks' reminders mark the moments before and after: the core delivers in time order.
  const before = await seedTask(page, "Before");
  await seedReminder(page, before, "2026-12-01T09:29:00+01:00");
  const after = await seedTask(page, "After");
  await seedReminder(page, after, "2026-12-01T09:45:00+01:00");
  await page.goto("/");
  await expect(page.getByRole("option").filter({ hasText: "Call Ann" })).toBeVisible();

  await setNow(page, "2026-12-01T09:29:00+01:00");
  expect((await sent(page, 1)).map((n) => n.id)).toEqual([before]);

  await setNow(page, "2026-12-01T09:30:00+01:00");
  expect((await sent(page, 2))[1]).toEqual({ id, title: "Call Ann", body: "", day: "2026-12-01" });
  expect(await remindAt(page, id)).toBeNull();

  await setNow(page, "2026-12-01T09:45:00+01:00");
  expect((await sent(page, 3)).map((n) => n.id)).toEqual([before, id, after]);
});

// AC-11: completing the task in the app withdraws its delivered notification.
test("completing a task withdraws its notification", async ({ page }) => {
  const id = await delivered(page, "Call Ann");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Call Ann");
  await page.keyboard.press("x");
  await expect.poll(async () => (await notifications(page)).withdrawn).toEqual([id]);
});

// AC-11: deleting the task in the app withdraws its delivered notification.
test("deleting a task withdraws its notification", async ({ page }) => {
  const id = await delivered(page, "Call Ann");
  await page.getByRole("textbox", { name: "New task" }).blur();
  await page.keyboard.press("j");
  await expect(page.getByRole("option", { selected: true })).toHaveText("Call Ann");
  await page.keyboard.press("Meta+Backspace");
  await expect.poll(async () => (await notifications(page)).withdrawn).toEqual([id]);
});

// AC-15: Snooze sets the reminder again (10 minutes, 1 hour, tomorrow 09:00), and it is shown again then.
test("snooze sets the reminder again and it is shown again", async ({ page }) => {
  const id = await delivered(page, "Call Ann");

  await respond(page, id, "1h");
  expect(await remindAt(page, id)).toBe("2026-12-01T09:30:00Z");
  await respond(page, id, "tomorrow");
  expect(await remindAt(page, id)).toBe("2026-12-02T08:00:00Z");
  await respond(page, id, "10m");
  expect(await remindAt(page, id)).toBe("2026-12-01T08:40:00Z");

  await setNow(page, "2026-12-01T09:40:00+01:00");
  const shown = await sent(page, 2);
  expect(shown[1]).toEqual({ id, title: "Call Ann", body: "", day: "2026-12-01" });
  expect(await remindAt(page, id)).toBeNull();
});

// AC-16: a snooze on a notification whose task was completed or deleted sets no reminder.
test("snooze on a completed or deleted task sets nothing", async ({ page }) => {
  const done = await delivered(page, "Done task");
  const gone = await seedTask(page, "Gone task");
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: done });
  await rpc(page, "DeleteTask", { clientId: SEED, taskId: gone });

  await respond(page, done, "10m");
  await respond(page, gone, "1h");
  await rpc(page, "UncompleteTask", { clientId: SEED, taskId: done });
  expect(await remindAt(page, done)).toBeNull();

  // A later reminder marks the moment: nothing else was shown before it.
  const later = await seedTask(page, "Later");
  await seedReminder(page, later, "2026-12-01T11:00:00+01:00");
  await setNow(page, "2026-12-01T11:00:00+01:00");
  expect((await sent(page, 2)).map((n) => n.id)).toEqual([done, later]);
});

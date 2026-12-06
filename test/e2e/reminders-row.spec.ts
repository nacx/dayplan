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

// The reminder chip on rows (AC-20): seeded through the API, since the picker comes later. The
// server runs the notify adapter, so a reminder whose time passes is consumed like in the app.
import type { Page } from "@playwright/test";
import { cellRow, chip, listRow, open, TUE, WED } from "./calendar";
import { expect, pbDate, rpc, SEED, seedReminder, seedTask, setNow, test } from "./fixtures";

/** Adds a task (on `day`, or today) with a reminder at `at` (RFC 3339); returns its ID. */
async function seedWithReminder(
  page: Page,
  title: string,
  at: string,
  day?: string,
): Promise<string> {
  const id = await seedTask(page, title, day);
  await seedReminder(page, id, at);
  return id;
}

// AC-20: a pending reminder shows on its row with the time (and the day when not today), in the
// accent within the hour; once consumed it disappears without a reload.
test("a reminder shows as a chip on its list row until it is consumed", async ({ page }) => {
  await seedWithReminder(page, "Call Ann", "2026-12-01T09:30:00+01:00");
  await seedWithReminder(page, "Book flights", "2026-12-08T09:00:00+01:00");
  await seedWithReminder(page, "Check build", "2026-12-02T09:00:00+01:00");
  await seedTask(page, "Water plants");
  await open(page);

  await expect(chip(listRow(page, "Call Ann"))).toHaveText("09:30");
  await expect(chip(listRow(page, "Call Ann"))).toHaveAccessibleName(
    "Reminder Tue, Dec 1 at 09:30",
  );
  await expect(chip(listRow(page, "Call Ann"))).toHaveClass(/\bsoon\b/);
  await expect(chip(listRow(page, "Check build"))).toHaveText("Wed 09:00");
  await expect(chip(listRow(page, "Book flights"))).toHaveText("Dec 8, 09:00");
  await expect(chip(listRow(page, "Book flights"))).not.toHaveClass(/\bsoon\b/);
  await expect(chip(listRow(page, "Water plants"))).toHaveCount(0);

  await setNow(page, "2026-12-01T09:30:00+01:00");
  await expect(chip(listRow(page, "Call Ann"))).toHaveCount(0);
  await expect(chip(listRow(page, "Check build"))).toHaveText("Wed 09:00");
});

// AC-20: the chip shows in the week (full and compact rows) and the month; a reminder cleared
// elsewhere disappears without a reload.
test("a reminder shows in the week and the month", async ({ page }) => {
  await seedWithReminder(page, "Call Ann", "2026-12-01T09:30:00+01:00");
  const build = await seedWithReminder(page, "Check build", "2026-12-02T09:00:00+01:00", WED);
  await open(page);

  await page.keyboard.press("w");
  await expect(chip(cellRow(page, TUE, "Call Ann"))).toHaveText("09:30");
  await expect(chip(cellRow(page, WED, "Check build"))).toHaveText("Wed 09:00");

  await page.keyboard.press("m");
  await expect(chip(cellRow(page, TUE, "Call Ann"))).toHaveText("09:30");
  await expect(chip(cellRow(page, WED, "Check build"))).toHaveText("Wed 09:00");

  await rpc(page, "ClearReminder", { clientId: SEED, taskId: build });
  await expect(chip(cellRow(page, WED, "Check build"))).toHaveCount(0);
  await expect(chip(cellRow(page, TUE, "Call Ann"))).toHaveText("09:30");
});

// AC-20: the expanded row shows the full date and time; Remove clears it, and completing a task
// cancels its reminder: both chips disappear.
test("the expanded row shows the reminder, and removing or completing hides it", async ({
  page,
}) => {
  const ann = await seedWithReminder(page, "Call Ann", "2026-12-01T11:00:00+01:00");
  await seedWithReminder(page, "Pay rent", "2026-12-01T12:00:00+01:00");
  await open(page);
  await page.getByRole("button", { name: "Show completed" }).click();

  const row = listRow(page, "Call Ann");
  await row.getByRole("button", { name: "Notes", exact: true }).click();
  await expect(row).toContainText("Reminder");
  await expect(row).toContainText("Tue, Dec 1 at 11:00");
  await row.getByRole("button", { name: "Remove" }).click();
  await expect(chip(row)).toHaveCount(0);
  await expect(row.getByRole("button", { name: "Add reminder" })).toBeVisible();
  const day = pbDate(TUE);
  await expect
    .poll(async () => {
      const res = await rpc<{ tasks?: { id: string; remindAt?: string }[] }>(page, "GetSnapshot", {
        from: day,
        to: day,
      });
      return res.tasks?.find((t) => t.id === ann)?.remindAt ?? null;
    })
    .toBeNull();

  const rent = listRow(page, "Pay rent");
  await rent.getByRole("checkbox", { name: "Done" }).click(); // in progress
  await expect(chip(rent)).toHaveText("12:00");
  await rent.getByRole("checkbox", { name: "Done" }).click(); // done
  await expect(rent.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(chip(rent)).toHaveCount(0);
});

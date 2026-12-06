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

// The reminder picker (AC-17, AC-18, AC-19, AC-22, and AC-6 from the UI): `r` or a click on a
// row's reminder opens it; quick choices, a custom date and time, Remove, and the hint shown
// when the shell reports notifications off. The clock starts at NOW, Tue Dec 1 09:00.
import type { Locator, Page } from "@playwright/test";
import { cellRow, chip, listRow, listRows, open, TUE, WED } from "./calendar";
import {
  expect,
  remindAt,
  rpc,
  SEED,
  seedTask,
  setNow,
  shellEmits,
  shellEvent,
  test,
} from "./fixtures";

/** A row's left edge: a click there selects it (a click on the title edits). */
const EDGE = { x: 4, y: 6 };

/** The reminder picker. */
function picker(page: Page): Locator {
  return page.getByRole("dialog", { name: /^Reminder for / });
}

/** The picker's quick choices, in order. */
function choices(page: Page): Locator {
  return picker(page).getByRole("listbox", { name: "Quick choices" }).getByRole("option");
}

/** Asserts the quick choices' names: each label with its date and time. */
async function expectChoices(page: Page, names: string[]): Promise<void> {
  await expect(choices(page)).toHaveCount(names.length);
  for (const [i, name] of names.entries()) {
    await expect(choices(page).nth(i)).toHaveAccessibleName(name);
  }
}

// AC-17: `r` on the selected task lists the quick choices with their resulting times: now+1h,
// today 18:00, tomorrow 09:00 and next Monday 09:00; no Remove without a reminder.
test("r opens the picker with the quick choices and their times", async ({ page }) => {
  await seedTask(page, "Call Ann");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("r");

  await expect(picker(page)).toBeVisible();
  await expect(picker(page)).toContainText("Remind me");
  await expectChoices(page, [
    "In 1 hour, Tue, Dec 1 at 10:00",
    "Later today, Tue, Dec 1 at 18:00",
    "Tomorrow, Wed, Dec 2 at 09:00",
    "Next week, Mon, Dec 7 at 09:00",
  ]);
  await expect(choices(page).nth(0)).toContainText("10:00");
  await expect(choices(page).nth(3)).toContainText("Mon 09:00");
  await expect(picker(page).getByRole("button", { name: /Remove reminder/ })).toHaveCount(0);

  // From 17:00 "Later today" isn't offered.
  await page.keyboard.press("Escape");
  await setNow(page, "2026-12-01T17:00:00+01:00");
  await page.keyboard.press("r");
  await expectChoices(page, [
    "In 1 hour, Tue, Dec 1 at 18:00",
    "Tomorrow, Wed, Dec 2 at 09:00",
    "Next week, Mon, Dec 7 at 09:00",
  ]);
});

// AC-17: on a Monday, Next week is the Monday a week later.
test("on a Monday, next week is a week later", async ({ page }) => {
  await setNow(page, "2026-11-30T09:00:00+01:00");
  await seedTask(page, "Plan the week", "2026-11-30");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("r");
  await expect(choices(page).nth(3)).toHaveAccessibleName("Next week, Mon, Dec 7 at 09:00");
  await expect(choices(page).nth(2)).toHaveAccessibleName("Tomorrow, Tue, Dec 1 at 09:00");
});

// AC-18: arrows and Enter pick, the picker closes and the row keeps the focus; 1–4 pick directly;
// Backspace removes; Esc closes without changes.
test("keys pick, remove and close in the list", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await open(page);
  const row = listRow(page, "Call Ann");
  await page.keyboard.press("j");

  await page.keyboard.press("r");
  await expect(choices(page).nth(0)).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowRight");
  await expect(choices(page).nth(3)).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Enter");
  await expect(picker(page)).toHaveCount(0);
  await expect(row).toBeFocused();
  await expect(chip(row)).toHaveText("Mon 09:00");
  await expect.poll(() => remindAt(page, id)).toBe("2026-12-07T08:00:00Z");

  await page.keyboard.press("r");
  await expect(picker(page)).toContainText("Remind me · Mon, Dec 7 at 09:00");
  await page.keyboard.press("3");
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(row)).toHaveText("Wed 09:00");

  await page.keyboard.press("r");
  await page.keyboard.press("Escape");
  await expect(picker(page)).toHaveCount(0);
  await expect(row).toBeFocused();
  await expect(chip(row)).toHaveText("Wed 09:00");

  await page.keyboard.press("r");
  await page.keyboard.press("Backspace");
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(row)).toHaveCount(0);
  await expect(row).toBeFocused();
  await expect.poll(() => remindAt(page, id)).toBeNull();
  // The task is still there: Backspace in the picker never reaches the row.
  await expect(listRows(page)).toHaveCount(1);
});

// AC-18: a click on a choice sets it; the row's bell, its chip, and the expanded row's Add
// reminder and Change open the picker.
test("clicks open the picker and pick", async ({ page }) => {
  await seedTask(page, "Call Ann");
  await seedTask(page, "Pay rent");
  await open(page);
  const ann = listRow(page, "Call Ann");

  await ann.getByRole("button", { name: "Set reminder" }).click();
  await expect(picker(page)).toBeVisible();
  await expect(ann).toHaveAttribute("aria-selected", "true");
  await choices(page).nth(1).click();
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(ann)).toHaveText("18:00");

  await chip(ann).click();
  await expect(picker(page)).toContainText("Remind me · Tue, Dec 1 at 18:00");
  await choices(page).nth(0).click();
  await expect(chip(ann)).toHaveText("10:00");

  const rent = listRow(page, "Pay rent");
  await rent.getByRole("button", { name: "Notes", exact: true }).click();
  await rent.getByRole("button", { name: "Add reminder" }).click();
  await expect(picker(page)).toBeVisible();
  await choices(page).nth(2).click();
  await expect(chip(rent)).toHaveText("Wed 09:00");
  await rent.getByRole("button", { name: "Change" }).click();
  await expect(picker(page)).toContainText("Remind me · Wed, Dec 2 at 09:00");
  await picker(page)
    .getByRole("button", { name: /Remove reminder/ })
    .click();
  await expect(chip(rent)).toHaveCount(0);
});

// AC-18: the picker works in the week (key) and the month (chip click).
test("the picker works in the week and the month", async ({ page }) => {
  await seedTask(page, "Call Ann");
  await seedTask(page, "Check build", WED);
  await open(page);

  await page.keyboard.press("w");
  await cellRow(page, TUE, "Call Ann").click({ position: EDGE });
  await page.keyboard.press("r");
  await expect(picker(page)).toBeVisible();
  await page.keyboard.press("1");
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(cellRow(page, TUE, "Call Ann"))).toHaveText("10:00");

  await page.keyboard.press("m");
  await chip(cellRow(page, TUE, "Call Ann")).click();
  await expect(picker(page)).toContainText("Remind me · Tue, Dec 1 at 10:00");
  await page.keyboard.press("Backspace");
  await expect(chip(cellRow(page, TUE, "Call Ann"))).toHaveCount(0);

  // Another day's row: the picker opens on it, and its day becomes the focused one.
  await cellRow(page, WED, "Check build").click({ position: EDGE });
  await page.keyboard.press("r");
  await page.keyboard.press("2");
  await expect(chip(cellRow(page, WED, "Check build"))).toHaveText("18:00");
});

// AC-19: a day from the calendar and a time set a custom reminder; a past date and time can't
// be confirmed, and days before today are disabled.
test("a custom date and time sets the reminder, never in the past", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("r");
  const set = picker(page).getByRole("button", { name: "Set", exact: true });
  const time = picker(page).getByLabel("Time");

  await expect(set).toBeDisabled();
  await expect(picker(page).getByRole("button", { name: "Previous month" })).toBeDisabled();
  await picker(page).getByRole("button", { name: "Tuesday, December 1", exact: true }).click();
  await time.fill("08:30");
  await expect(set).toBeDisabled();
  await time.press("Enter");
  await expect(picker(page)).toBeVisible();

  await picker(page).getByRole("button", { name: "Next month" }).click();
  await picker(page).getByRole("button", { name: "Monday, January 4", exact: true }).click();
  await time.fill("14:30");
  await picker(page).getByRole("button", { name: "15 minutes later" }).click();
  await expect(time).toHaveValue("14:45");
  await set.click();
  await expect(picker(page)).toHaveCount(0);
  await expect(chip(listRow(page, "Call Ann"))).toHaveText("Jan 4, 14:45");
  await expect.poll(() => remindAt(page, id)).toBe("2027-01-04T13:45:00Z");
});

// AC-22: when the shell reports notifications off, the picker shows a one-line hint whose link
// asks the shell to open System Settings; reminders are still set.
test("notifications off shows a hint with a settings link", async ({ page }) => {
  const emits = await shellEmits(page);
  await seedTask(page, "Call Ann");
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("r");
  await expect.poll(emits).toContain("notifications:check");
  await expect(picker(page)).not.toContainText("Notifications are off");

  await shellEvent(page, "notifications:status", { allowed: false });
  await expect(picker(page)).toContainText(
    "Notifications are off for dayplan, so reminders won't show.",
  );
  await picker(page).getByRole("button", { name: "Open Notifications settings" }).click();
  await expect.poll(emits).toContain("notifications:settings");

  await choices(page).nth(0).click();
  await expect(chip(listRow(page, "Call Ann"))).toHaveText("10:00");

  await page.keyboard.press("r");
  await shellEvent(page, "notifications:status", { allowed: true });
  await expect(picker(page)).toBeVisible();
  await expect(picker(page)).not.toContainText("Notifications are off");
});

// AC-6: a reminder set or removed in the picker undoes with ⌘Z and redoes with ⌘⇧Z.
test("undo and redo a reminder picked in the picker", async ({ page }) => {
  const id = await seedTask(page, "Call Ann");
  await rpc(page, "SetReminder", {
    clientId: SEED,
    taskId: id,
    remindAt: "2026-12-02T08:00:00Z",
  });
  await open(page);
  const row = listRow(page, "Call Ann");
  await expect(chip(row)).toHaveText("Wed 09:00");
  await page.keyboard.press("j");

  await page.keyboard.press("r");
  await page.keyboard.press("1");
  await expect(chip(row)).toHaveText("10:00");
  await page.keyboard.press("Meta+z");
  await expect(chip(row)).toHaveText("Wed 09:00");
  await page.keyboard.press("Meta+Shift+z");
  await expect(chip(row)).toHaveText("10:00");

  await page.keyboard.press("r");
  await page.keyboard.press("Backspace");
  await expect(chip(row)).toHaveCount(0);
  await page.keyboard.press("Meta+z");
  await expect(chip(row)).toHaveText("10:00");
  await expect.poll(() => remindAt(page, id)).toBe("2026-12-01T09:00:00Z");
});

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

// AC-24: past midnight the open app rolls over to the new day, keeping an edit in progress.
import { addTasks, expect, setNow, test } from "./fixtures";

// AC-24: open at 23:59 with unfinished tasks, within a minute of midnight the heading shows the new date, the tasks are carried over and the title being edited is kept.
test("the list rolls over to the new day at midnight and keeps an edit", async ({ page }) => {
  await page.goto("/");
  await addTasks(page, "Write report", "Plan sprint");
  const heading = page.getByRole("heading");
  const rows = page.getByRole("option");

  await setNow(page, "2026-12-01T23:59:30+01:00");
  await expect(heading).toHaveText("Tuesday, December 1");
  await rows.filter({ hasText: "Plan sprint" }).getByText("Plan sprint").click();
  const title = page.getByRole("textbox", { name: "Title" });
  await title.fill("Plan sprint and retro");

  // A minute passes, midnight included, with the timers running as they would.
  await page.clock.runFor(60_000);
  await setNow(page, "2026-12-02T00:00:30+01:00");
  await expect(heading).toHaveText("Wednesday, December 2");
  await expect(rows).toHaveCount(3);
  await expect(rows.first()).toHaveText("Write report");
  await expect(title).toBeFocused();
  await expect(title).toHaveValue("Plan sprint and retro");

  const update = page.waitForResponse((r) => r.url().endsWith("/UpdateTask") && r.ok());
  await title.press("Enter");
  await update;
  await expect(rows).toHaveText(["Write report", "Plan sprint and retro", ""]);

  // A task added now is the new day's, after the carried-over ones, also after a restart.
  await addTasks(page, "Review PRs");
  await expect(rows).toHaveText(["Write report", "Plan sprint and retro", "Review PRs", ""]);
  await page.reload();
  await expect(heading).toHaveText("Wednesday, December 2");
  await expect(rows).toHaveText(["Write report", "Plan sprint and retro", "Review PRs", ""]);
});

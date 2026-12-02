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

// Launch: what a user sees the first time they open the app, on an empty database, through
// the app's own routing and the webview's response semantics (test/e2e/server).
import { expect, reports, test } from "./fixtures";

test("an empty day opens ready to type, with no errors", async ({ page }) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "New task" });
  await expect(input).toBeFocused();
  await expect(
    page.getByText("Nothing here yet. Type above to add your first task."),
  ).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect.poll(async () => (await reports(page)).map((r) => r.kind)).toContain("ready");
});

test("a failed load is shown with the log's path, never a blank screen", async ({ page }) => {
  await page.route("**/GetSnapshot", (route) => route.fulfill({ status: 501, body: "" }));
  await page.goto("/");
  const alert = page.getByRole("alert", { name: "Something went wrong" });
  await expect(alert).toBeVisible();
  await expect(alert).toContainText("Couldn't load your tasks");
  await expect(alert).toContainText("Details are in e2e");
  await expect
    .poll(async () => (await reports(page)).filter((r) => r.kind === "error").length)
    .toBe(1);
  await page.unrouteAll();
  // This test expects the error; clear it so the shared guard checks only the unexpected.
  await page.request.post("/__e2e/reset?now=2026-12-01T09:00:00%2B01:00");
});

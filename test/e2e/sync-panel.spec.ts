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

// The sync panel (mac-hub-pairing, ADR 0036, option A): a Sync button in the corner strip opens
// a popover that turns sync on (this Mac as the hub, or joining another), pairs devices with a QR
// code and link, lists and removes devices, and edits the hub. The Go side is covered by
// test/acceptance/mac-hub-pairing; these specs drive the UI flows against the e2e server, whose
// /__e2e/sync/* knobs stand up another hub, advertise one, and pair a device.
//
// What these specs rely on in the UI:
// - the corner button is the button "Sync: <status line>", with a `.mark` while sync needs
//   attention; the popover is the dialog "Sync";
// - views are reached by the buttons "Pair a device", "Devices", "Hub settings" and "Back";
// - the pairing link is the code "Pairing link", the QR code the img "Pairing QR code".
import type { Locator, Page } from "@playwright/test";
import { expect, NOW, setNow, test } from "./fixtures";

const syncButton = (page: Page): Locator => page.getByRole("button", { name: /^Sync:/ });
const panel = (page: Page): Locator => page.getByRole("dialog", { name: "Sync" });

async function knob<T>(
  page: Page,
  endpoint: string,
  params: Record<string, string> = {},
): Promise<T> {
  const res = await page.request.post(`/__e2e/sync/${endpoint}?${new URLSearchParams(params)}`);
  if (!res.ok()) throw new Error(`/__e2e/sync/${endpoint}: ${res.status()} ${await res.text()}`);
  return (res.status() === 204 ? undefined : await res.json()) as T;
}

/** A pairing link from the e2e server's other hub (consumed: its code already used). */
async function otherHubLink(page: Page, consumed = false): Promise<string> {
  return (await knob<{ link: string }>(page, "hub", consumed ? { consumed: "1" } : {})).link;
}

async function openPanel(page: Page): Promise<Locator> {
  await syncButton(page).click();
  await expect(panel(page)).toBeVisible();
  return panel(page);
}

/** Makes this Mac the hub from a closed panel and leaves the panel open on the main view. */
async function becomeHub(page: Page): Promise<Locator> {
  const p = await openPanel(page);
  await p.getByRole("button", { name: /Make this Mac the hub/ }).click();
  await expect(p.getByRole("button", { name: /Hub settings/ })).toBeVisible();
  return p;
}

test.describe("sync panel", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
    await expect(syncButton(page)).toBeVisible();
  });

  // AC-1, AC-22: a Mac with sync off becomes the hub from the panel and shows that it synced.
  test("makes this Mac the hub", async ({ page }) => {
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Sync is off");
    const p = await openPanel(page);
    await expect(p.getByText("Sync is off")).toHaveCount(0); // the off view offers choices instead
    await expect(p.getByRole("button", { name: /Join an existing hub/ })).toBeVisible();
    await p.getByRole("button", { name: /Make this Mac the hub/ }).click();
    await expect(p.getByRole("button", { name: /Hub settings.*Port \d+/ })).toBeVisible();
    await expect(p.getByRole("status")).toContainText("Synced just now");
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Synced just now");
    await expect(syncButton(page).locator(".mark")).toHaveCount(0);
  });

  // AC-5, AC-7: Pair a device shows a QR code and the same link to copy; an expired code is
  // replaced on demand.
  test("shows a pairing code that expires", async ({ page }) => {
    const p = await becomeHub(page);
    await page.evaluate(() => {
      const w = window as unknown as { copied: string[] };
      w.copied = [];
      Object.defineProperty(navigator, "clipboard", {
        configurable: true,
        value: { writeText: async (t: string) => void w.copied.push(t) },
      });
    });
    await p.getByRole("button", { name: /Pair a device/ }).click();
    await expect(p.getByRole("img", { name: "Pairing QR code" })).toBeVisible();
    const code = p.getByLabel("Pairing link");
    await expect(code).toHaveText(/^dayplan:\/\/pair\?v=1&/);
    const link = (await code.textContent()) ?? "";
    await expect(p.getByText(/expires in 10:00|expires in 9:5\d/i)).toBeVisible();
    await p.getByRole("button", { name: "Copy" }).click();
    await expect(p.getByRole("button", { name: "Copied" })).toBeVisible();
    expect(await page.evaluate(() => (window as unknown as { copied: string[] }).copied)).toEqual([
      link,
    ]);

    // Both clocks move: the server issues the next code at its own time.
    await setNow(page, new Date(new Date(NOW).getTime() + 10 * 60_000 + 1_000).toISOString());
    await expect(p.getByText("Code expired")).toBeVisible();
    await p.getByRole("button", { name: "New code" }).click();
    await expect(p.getByText("Code expired")).toHaveCount(0);
    await expect(code).toHaveText(/^dayplan:\/\/pair\?/);
    expect(await code.textContent()).not.toBe(link);
  });

  // AC-12, AC-13, AC-10: Join names the hubs found on the network, explains each refusal in
  // place keeping the text, and joins with a valid link.
  test("joins another hub with a pasted link", async ({ page }) => {
    await knob(page, "advertise", { name: "Studio Mac" });
    const p = await openPanel(page);
    await p.getByRole("button", { name: /Join an existing hub/ }).click();
    await expect(p.getByText(/Found on this network:\s*Studio Mac/)).toBeVisible();
    const field = p.getByLabel("Pairing link");
    const join = p.getByRole("button", { name: "Join" });

    await field.fill("abc");
    await join.click();
    await expect(p.getByRole("alert")).toHaveText("This isn't a dayplan pairing link.");
    await expect(field).toHaveValue("abc");

    await field.fill(await otherHubLink(page, true));
    await join.click();
    await expect(p.getByRole("alert")).toHaveText(
      "This link has expired or was already used. Ask for a new one.",
    );

    await field.fill(`  ${await otherHubLink(page)}\n`);
    await join.click();
    await expect(p.getByRole("button", { name: "Reset sync…" })).toBeVisible();
    await expect(syncButton(page)).toHaveAccessibleName(/^Sync: (Synced|Waiting)/);
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Synced just now");
  });

  // AC-23, AC-24: a joined Mac stays quiet while its hub is away, and draws attention after a day.
  test("draws attention after a day without sync", async ({ page }) => {
    const p = await openPanel(page);
    await p.getByRole("button", { name: /Join an existing hub/ }).click();
    await p.getByLabel("Pairing link").fill(await otherHubLink(page));
    await p.getByRole("button", { name: "Join" }).click();
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Synced just now");
    await knob(page, "hub/state", { serving: "0" });
    await expect(syncButton(page)).toHaveAccessibleName(/^Sync: Offline/);
    await expect(syncButton(page).locator(".mark")).toHaveCount(0);

    await setNow(page, new Date(new Date(NOW).getTime() + 25 * 3_600_000).toISOString());
    await expect(syncButton(page).locator(".mark")).toBeVisible();
    await expect(syncButton(page)).toHaveAccessibleName(/^Sync: Not synced since /);

    await knob(page, "hub/state", { serving: "1" });
    await expect(syncButton(page).locator(".mark")).toHaveCount(0);
  });

  // AC-16, AC-14, AC-15: the devices list starts with this Mac alone, lists a paired device, and
  // removes it after an in-place confirmation.
  test("lists and removes devices", async ({ page }) => {
    const p = await becomeHub(page);
    await p.getByRole("button", { name: /Devices/ }).click();
    const list = p.getByRole("list", { name: "Devices" });
    await expect(list.getByRole("listitem")).toHaveCount(1);
    await expect(list).toContainText("this Mac");
    await expect(p.getByText("No other devices yet.")).toBeVisible();

    await knob(page, "peer", { name: "Pixel 9" });
    await p.getByRole("button", { name: "Back" }).click();
    await p.getByRole("button", { name: /Devices/ }).click();
    const phone = list.getByRole("listitem").filter({ hasText: "Pixel 9" });
    await expect(phone).toContainText("Not seen yet");
    await phone.hover();
    await phone.getByRole("button", { name: "Remove" }).click();
    await expect(p.getByRole("group", { name: "Remove Pixel 9?" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(p.getByRole("group", { name: "Remove Pixel 9?" })).toHaveCount(0);
    await expect(panel(page)).toBeVisible();
    await phone.hover();
    await phone.getByRole("button", { name: "Remove" }).click();
    await p
      .getByRole("group", { name: "Remove Pixel 9?" })
      .getByRole("button", { name: "Remove" })
      .click();
    await expect(list.getByRole("listitem")).toHaveCount(1);
  });

  // AC-19, AC-20, AC-21: hub settings refuse bad input in place, stop and start the hub, and
  // reset sync back to off.
  test("edits the hub and resets sync", async ({ page }) => {
    const p = await becomeHub(page);
    await p.getByRole("button", { name: /Hub settings/ }).click();
    const port = p.getByLabel("Port");
    await port.fill("80");
    await port.press("Enter");
    await expect(p.getByRole("alert")).toHaveText("Use a port from 1024 to 65535.");

    const address = p.getByLabel("Extra addresses for links");
    await address.fill("two words");
    await address.press("Enter");
    await expect(
      p.getByText("Use a host name, host:port or an https URL, each once."),
    ).toBeVisible();
    await address.fill("studio.tail1234.ts.net");
    await address.press("Enter");
    await expect(p.getByRole("list", { name: "Extra addresses" })).toContainText(
      "studio.tail1234.ts.net",
    );
    await expect(address).toHaveValue("");

    await p.getByRole("button", { name: "Stop hub" }).click();
    await expect(p.getByRole("button", { name: "Start hub" })).toBeVisible();
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Hub stopped");
    await p.getByRole("button", { name: "Start hub" }).click();
    await expect(p.getByRole("button", { name: "Stop hub" })).toBeVisible();

    await p.getByRole("button", { name: "Reset sync…" }).click();
    await p
      .getByRole("group", { name: "Reset sync?" })
      .getByRole("button", { name: "Reset sync" })
      .click();
    await expect(syncButton(page)).toHaveAccessibleName("Sync: Sync is off");
    await expect(p.getByRole("button", { name: /Make this Mac the hub/ })).toBeVisible();
  });
});

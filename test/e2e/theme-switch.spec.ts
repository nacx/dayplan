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

// Choose the light or dark theme from the app (theme-switch AC-1..AC-14): a round Appearance
// button in the window's corner, beside the ?, opens a small menu with System, Light and Dark.
// The choice applies at once, is remembered across launches, and System follows the macOS
// appearance live. macOS is emulated with page.emulateMedia({ colorScheme }). The native window
// (AC-11) has no browser equivalent and is checked on the installed app.
//
// What these specs rely on in the UI (plan.md, "UI contract for tests"):
// - the corner button is the button "Appearance: <System|Light|Dark>", with
//   `aria-haspopup="menu"` and `aria-expanded`;
// - the menu is the menu "Appearance"; its items are the menuitemradio "System", "Light" and
//   "Dark" (exactly), with `aria-checked`;
// - `<html data-theme="light|dark">` is the effective theme; the pref key is `dayplan.theme`;
// - the notice is the existing status, text "Theme: System", gone after 4 s.
import type { Locator, Page } from "@playwright/test";
import { bar, open, tab, TUE } from "./calendar";
import { expect, seedTask, test } from "./fixtures";

type Effective = "light" | "dark";
type Name = "System" | "Light" | "Dark";

/** The pref the choice is stored under. */
const PREF = "dayplan.theme";

/** The window background (--bg) of each theme, as computed (tokens.css; unchanged by spec). */
const BG: Record<Effective, string> = {
  light: "rgb(244, 244, 245)",
  dark: "rgb(20, 20, 22)",
};

/** The corner button that opens the Appearance menu, whatever the current choice. */
function appearanceButton(page: Page): Locator {
  return page.getByRole("button", { name: /^Appearance: / });
}

/** The open Appearance menu. */
function appearanceMenu(page: Page): Locator {
  return page.getByRole("menu", { name: "Appearance", exact: true });
}

/** The menu's item for `name`. */
function themeItem(page: Page, name: Name): Locator {
  return appearanceMenu(page).getByRole("menuitemradio", { name, exact: true });
}

/** The notice line (a rolled-back change, "Theme: System"). */
function notice(page: Page): Locator {
  return page.getByRole("status");
}

/** Emulates the macOS appearance. */
async function macOS(page: Page, scheme: Effective): Promise<void> {
  await page.emulateMedia({ colorScheme: scheme });
}

/** Picks `name` in the Appearance menu with the pointer. */
async function pick(page: Page, name: Name): Promise<void> {
  await appearanceButton(page).click();
  await expect(appearanceMenu(page)).toBeVisible();
  await themeItem(page, name).click();
}

/** Frees the keyboard (the focus goes back to the corner button after a pick). */
async function blur(page: Page): Promise<void> {
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
}

/** The window background as the page resolves var(--bg) right now. */
function bg(page: Page): Promise<string> {
  return page.evaluate(() => {
    const probe = document.createElement("div");
    probe.style.backgroundColor = "var(--bg)";
    document.body.append(probe);
    const v = getComputedStyle(probe).backgroundColor;
    probe.remove();
    return v;
  });
}

/** Asserts the app renders `t`: the effective theme on <html> and the theme's palette. */
async function expectTheme(page: Page, t: Effective): Promise<void> {
  await expect(page.locator("html")).toHaveAttribute("data-theme", t);
  await expect.poll(() => bg(page)).toBe(BG[t]);
}

/**
 * Asserts the control shows `name`: the button's name, and, in the opened menu, `name` checked
 * and the other two not. The menu is closed again with Esc.
 */
async function expectChoice(page: Page, name: Name): Promise<void> {
  await expect(appearanceButton(page)).toHaveAccessibleName(`Appearance: ${name}`);
  await appearanceButton(page).click();
  await expect(appearanceMenu(page)).toBeVisible();
  await expect(appearanceMenu(page).getByRole("menuitemradio")).toHaveCount(3);
  for (const n of ["System", "Light", "Dark"] as Name[]) {
    await expect(themeItem(page, n)).toHaveAttribute("aria-checked", n === name ? "true" : "false");
  }
  await page.keyboard.press("Escape");
  await expect(appearanceMenu(page)).toHaveCount(0);
}

/** Marks the current document, so a reload (a new document) can be told apart. */
async function markDocument(page: Page): Promise<void> {
  await page.evaluate(() => ((window as unknown as { __kept: boolean }).__kept = true));
}

/** Asserts the document marked by markDocument is still the one shown (no reload). */
async function expectNoReload(page: Page): Promise<void> {
  expect(
    await page.evaluate(() => (window as unknown as { __kept?: boolean }).__kept === true),
    "the page wasn't reloaded",
  ).toBe(true);
}

/** Saves `value` as the theme pref before every document of the page loads. */
async function seedPref(page: Page, value: string): Promise<void> {
  await page.addInitScript(
    ([key, value]) => {
      try {
        localStorage.setItem(key, value);
      } catch {
        // about:blank has no storage.
      }
    },
    [PREF, value] as const,
  );
}

/** Switches to `view` with its key and waits for it. */
async function switchView(page: Page, view: "list" | "week" | "month"): Promise<void> {
  const key = { list: "L", week: "w", month: "m" }[view];
  const name = { list: "List view", week: "Week view", month: "Month view" }[view] as
    "List view" | "Week view" | "Month view";
  await blur(page);
  await page.keyboard.press(key);
  await expect(tab(page, name)).toHaveAttribute("aria-selected", "true");
}

const VIEWS = ["list", "week", "month"] as const;

// AC-1: with no saved choice, the control shows System and the app renders in the macOS
// appearance: light when macOS is light, dark when it is dark.
test("AC-1: the default is System, in the macOS appearance", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  await expectTheme(page, "light");
  await expectChoice(page, "System");

  await macOS(page, "dark");
  await open(page); // a new launch, still with nothing saved
  await expectTheme(page, "dark");
  await expectChoice(page, "System");
});

// AC-2: with macOS light and System chosen, picking Dark renders dark at once, without a reload,
// and the control shows Dark as selected; in the list, the week and the month.
test("AC-2: choosing Dark while macOS is light, in every view", async ({ page }) => {
  await macOS(page, "light");
  for (const view of VIEWS) {
    await page.evaluate((key) => localStorage.removeItem(key), PREF).catch(() => {});
    await open(page);
    if (view !== "list") await switchView(page, view);
    await expectTheme(page, "light");
    await expect(appearanceButton(page)).toHaveAccessibleName("Appearance: System");

    await markDocument(page);
    await pick(page, "Dark");
    await expectTheme(page, "dark");
    await expectNoReload(page);
    await expectChoice(page, "Dark");
    await switchView(page, "list"); // every round starts in the list, after a fresh open
  }
});

// AC-3: with macOS dark and System chosen, picking Light renders light at once and the control
// shows Light as selected.
test("AC-3: choosing Light while macOS is dark", async ({ page }) => {
  await macOS(page, "dark");
  await open(page);
  await expectTheme(page, "dark");

  await markDocument(page);
  await pick(page, "Light");
  await expectTheme(page, "light");
  await expectNoReload(page);
  await expectChoice(page, "Light");
});

// AC-4: with Light (or Dark) chosen, the app keeps the chosen theme whatever macOS switches to.
test("AC-4: a forced theme ignores macOS changes", async ({ page }) => {
  await macOS(page, "dark");
  await open(page);
  await pick(page, "Light");
  await expectTheme(page, "light");
  await macOS(page, "light");
  await expectTheme(page, "light");
  await macOS(page, "dark");
  await expectTheme(page, "light");
  await expectChoice(page, "Light");

  await macOS(page, "light");
  await pick(page, "Dark");
  await expectTheme(page, "dark");
  await macOS(page, "dark");
  await expectTheme(page, "dark");
  await macOS(page, "light");
  await expectTheme(page, "dark");
  await expectChoice(page, "Dark");
});

// AC-5: with System chosen, the app follows macOS from light to dark and back each time, without
// a reload.
test("AC-5: System follows macOS live", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  await expectTheme(page, "light");
  await markDocument(page);

  await macOS(page, "dark");
  await expectTheme(page, "dark");
  await macOS(page, "light");
  await expectTheme(page, "light");
  await macOS(page, "dark");
  await expectTheme(page, "dark");
  await expectNoReload(page);
  await expectChoice(page, "System");
});

// AC-5 (edge case): when a theme was forced and System is chosen again, System follows macOS
// live as before.
test("AC-5: System follows macOS again after coming back from a forced theme", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  await pick(page, "Dark");
  await expectTheme(page, "dark");
  await pick(page, "System");
  await expectTheme(page, "light");

  await macOS(page, "dark");
  await expectTheme(page, "dark");
  await macOS(page, "light");
  await expectTheme(page, "light");
});

// AC-5 (edge case): a popover open while System is chosen and macOS flips stays open, repainted
// in the new theme.
test("AC-5: an open popover stays open while the theme follows macOS", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  const help = page.getByRole("button", { name: "Keyboard shortcuts", exact: true });
  const panel = page.getByRole("dialog", { name: "Keyboard shortcuts", exact: true });
  await help.click();
  await expect(panel).toBeVisible();

  await macOS(page, "dark");
  await expectTheme(page, "dark");
  await expect(panel).toBeVisible();
});

// AC-6: with Dark chosen and macOS light, picking System renders light, the control shows System,
// and "Theme: System" shows in the notice line, without the focus, and goes away by itself.
test("AC-6: back to System shows a transient Theme: System label", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  await pick(page, "Dark");
  await expectTheme(page, "dark");
  await expect(notice(page)).not.toContainText("Theme:");

  await pick(page, "System");
  await expectTheme(page, "light");
  await expect(appearanceButton(page)).toHaveAccessibleName("Appearance: System");
  await expect(notice(page)).toHaveText("Theme: System");
  expect(
    await notice(page).evaluate((n) => n.contains(document.activeElement)),
    "the label doesn't take the focus",
  ).toBe(false);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("alertdialog")).toHaveCount(0);

  await page.clock.fastForward(5000);
  await expect(notice(page)).toHaveText("");
  await expectChoice(page, "System");
});

// AC-6 (edge case): picking System when System is already the choice changes nothing and shows
// no label.
test("AC-6: picking System again shows no label", async ({ page }) => {
  await macOS(page, "light");
  await open(page);
  await expectChoice(page, "System");

  await pick(page, "System");
  await expect(appearanceMenu(page)).toHaveCount(0);
  await expectTheme(page, "light");
  await expect(appearanceButton(page)).toHaveAccessibleName("Appearance: System");
  await page.clock.runFor(100);
  await expect(notice(page)).not.toContainText("Theme:");
});

// AC-7: from any choice, picking Light or Dark shows no "Theme:" label.
test("AC-7: no label for Light or Dark", async ({ page }) => {
  await macOS(page, "light");
  await open(page);

  // System → Dark, Dark → Light, Light → Dark, and Dark → Dark (no change).
  for (const [name, t] of [
    ["Dark", "dark"],
    ["Light", "light"],
    ["Dark", "dark"],
    ["Dark", "dark"],
  ] as [Name, Effective][]) {
    await pick(page, name);
    await expectTheme(page, t);
    await expect(appearanceButton(page)).toHaveAccessibleName(`Appearance: ${name}`);
    await page.clock.runFor(100);
    await expect(notice(page)).not.toContainText("Theme:");
  }

  // System → Light too.
  await pick(page, "System");
  await page.clock.fastForward(5000);
  await expect(notice(page)).toHaveText("");
  await pick(page, "Light");
  await expectTheme(page, "light");
  await page.clock.runFor(100);
  await expect(notice(page)).not.toContainText("Theme:");
});

// AC-8: Dark, Light and System each survive a reload (a new launch), in effect and shown.
test("AC-8: the choice survives a restart", async ({ page }) => {
  await macOS(page, "light");
  await open(page);

  for (const [name, t] of [
    ["Dark", "dark"],
    ["Light", "light"],
    ["System", "light"],
  ] as [Name, Effective][]) {
    // Light → System under a light macOS looks the same, so go through Dark first.
    if (name === "System") await pick(page, "Dark");
    await pick(page, name);
    await expectTheme(page, t);

    await open(page);
    await expectTheme(page, t);
    await expectChoice(page, name);
  }

  // System is still System, not the light it rendered: it follows macOS after the restart.
  await macOS(page, "dark");
  await expectTheme(page, "dark");
});

// AC-9: with a saved choice that differs from the macOS appearance, the app is in the saved theme
// from the first frame: the effective theme on <html> never takes another value, and it is set
// when the document has loaded.
test("AC-9: no flash of the wrong theme at startup", async ({ page }) => {
  // Records every value <html data-theme> takes, and its value at DOMContentLoaded.
  await page.addInitScript(() => {
    const w = window as unknown as { __themes: (string | null)[]; __atLoad?: string | null };
    w.__themes = [];
    new MutationObserver(() => {
      const v = document.documentElement?.getAttribute("data-theme") ?? null;
      if (w.__themes[w.__themes.length - 1] !== v) w.__themes.push(v);
    }).observe(document, { subtree: true, attributes: true, attributeFilter: ["data-theme"] });
    document.addEventListener("DOMContentLoaded", () => {
      w.__atLoad = document.documentElement.getAttribute("data-theme");
    });
  });
  const recorded = () =>
    page.evaluate(() => {
      const w = window as unknown as { __themes: (string | null)[]; __atLoad?: string | null };
      return { themes: w.__themes, atLoad: w.__atLoad };
    });

  for (const [saved, mac] of [
    ["dark", "light"],
    ["light", "dark"],
  ] as [Effective, Effective][]) {
    await macOS(page, mac);
    await page.goto("/");
    await page.evaluate(([key, v]) => localStorage.setItem(key, v), [PREF, saved] as const);

    await open(page); // the launch with the choice saved
    const { themes, atLoad } = await recorded();
    expect(atLoad, `data-theme at DOMContentLoaded (saved ${saved}, macOS ${mac})`).toBe(saved);
    expect(themes, `every data-theme value (saved ${saved}, macOS ${mac})`).toEqual([saved]);
    await expectTheme(page, saved);
  }
});

// AC-10: a missing, unreadable or unknown saved value means System, in the macOS appearance.
test("AC-10: an unknown saved value falls back to System", async ({ page }) => {
  await seedPref(page, "sepia");
  await macOS(page, "dark");
  await open(page);
  await expectTheme(page, "dark");
  await expectChoice(page, "System");
  await macOS(page, "light");
  await expectTheme(page, "light");
});

test("AC-10: a saved value in the wrong case falls back to System", async ({ page }) => {
  await seedPref(page, "Dark");
  await macOS(page, "light");
  await open(page);
  await expectTheme(page, "light");
  await expectChoice(page, "System");
});

test("AC-10: an unreadable saved value falls back to System", async ({ page }) => {
  // The stored value can't be read: reading the theme pref throws.
  await page.addInitScript((key) => {
    const get = Storage.prototype.getItem;
    Storage.prototype.getItem = function (this: Storage, k: string) {
      if (k === key) throw new Error("storage unavailable");
      return get.call(this, k);
    };
  }, PREF);
  await macOS(page, "dark");
  await open(page);
  await expectTheme(page, "dark");
  await expectChoice(page, "System");
});

// Edge case (Behavior, AC-10): when saving fails, the theme still changes for the session, and
// the next launch falls back to System.
test("AC-10: a choice that can't be saved still applies for the session", async ({ page }) => {
  await page.addInitScript((key) => {
    const set = Storage.prototype.setItem;
    Storage.prototype.setItem = function (this: Storage, k: string, v: string) {
      if (k === key) throw new Error("storage full");
      return set.call(this, k, v);
    };
  }, PREF);
  await macOS(page, "light");
  await open(page);

  await pick(page, "Dark");
  await expectTheme(page, "dark");
  await expectChoice(page, "Dark");

  await open(page);
  await expectTheme(page, "light");
  await expectChoice(page, "System");
});

// AC-12: native web controls (scrollbars, text fields, the reminder time picker) follow the
// effective theme: dark with Dark while macOS is light, light with Light while macOS is dark.
test("AC-12: native controls follow the effective theme", async ({ page }) => {
  await seedTask(page, "Call Ann", TUE);
  const picker = page.getByRole("dialog", { name: /^Reminder for / });
  const scheme = (el: Locator) => el.evaluate((e) => getComputedStyle(e).colorScheme);
  const root = page.locator("html");

  for (const [mac, name, t] of [
    ["light", "Dark", "dark"],
    ["dark", "Light", "light"],
  ] as [Effective, Name, Effective][]) {
    await macOS(page, mac);
    await open(page);
    await pick(page, name);
    await expectTheme(page, t);

    // The page (its scrollbars) and a text field.
    await expect.poll(() => scheme(root)).toBe(t);
    await expect.poll(() => scheme(bar(page))).toBe(t);

    // The reminder picker's time field.
    await blur(page);
    await page.keyboard.press("j");
    await page.keyboard.press("r");
    await expect(picker).toBeVisible();
    await expect.poll(() => scheme(picker.getByLabel("Time"))).toBe(t);
    await page.keyboard.press("Escape");
    await expect(picker).toHaveCount(0);
  }
});

// AC-13: in the list, the week and the month the control is there, named, a menu button that
// exposes the current choice as checked, and works with the pointer.
test("AC-13: the control is available and accessible in every view", async ({ page }) => {
  await macOS(page, "light");
  await open(page);

  for (const [view, name, t] of [
    ["list", "Dark", "dark"],
    ["week", "Light", "light"],
    ["month", "Dark", "dark"],
  ] as [(typeof VIEWS)[number], Name, Effective][]) {
    await switchView(page, view);
    const button = appearanceButton(page);
    await expect(button).toHaveCount(1);
    await expect(button).toBeVisible();
    await expect(button).toHaveAttribute("aria-haspopup", "menu");
    await expect(button).toHaveAttribute("aria-expanded", "false");

    await button.click();
    await expect(button).toHaveAttribute("aria-expanded", "true");
    await expect(appearanceMenu(page)).toBeVisible();
    await expect(appearanceMenu(page).getByRole("menuitemradio")).toHaveCount(3);
    await expect(appearanceMenu(page).getByRole("menuitemradio", { checked: true })).toHaveCount(1);

    await themeItem(page, name).click();
    await expect(appearanceMenu(page)).toHaveCount(0);
    await expect(button).toHaveAttribute("aria-expanded", "false");
    await expectTheme(page, t);
    await expectChoice(page, name);
  }
});

// AC-14 is covered by the existing light and dark checks, which must pass unchanged with System
// chosen: link-click.spec.ts (AC-17), markdown-notes.spec.ts (AC-19) and priority-marker.spec.ts.

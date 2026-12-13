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

import { afterEach, describe, expect, it, vi } from "vitest";
import { fakeShell } from "./shell";
import { effectiveTheme, type Effective, type Theme } from "./theme";
import { THEME_PREF, ThemeState, type SystemScheme } from "./theme.svelte";

/** A media query whose "dark" match is driven by hand, as macOS flipping its appearance. */
function fakeScheme(dark: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>();
  const scheme = {
    matches: dark,
    addEventListener: (_: string, cb: (e: { matches: boolean }) => void) => listeners.add(cb),
    removeEventListener: (_: string, cb: (e: { matches: boolean }) => void) => listeners.delete(cb),
    flip(d: boolean) {
      scheme.matches = d;
      for (const cb of listeners) cb({ matches: d });
    },
    get listening() {
      return listeners.size;
    },
  };
  return scheme;
}

function themeWith(opts: { dark?: boolean; stored?: string } = {}) {
  if (opts.stored !== undefined) localStorage.setItem(THEME_PREF, opts.stored);
  const root = document.createElement("html");
  const scheme = fakeScheme(opts.dark ?? false);
  const shell = fakeShell();
  const theme = new ThemeState({ root, scheme: scheme as unknown as SystemScheme, shell });
  return { theme, root, scheme, shell };
}

describe("effectiveTheme", () => {
  it.each<[Theme, Effective, Effective]>([
    ["system", "light", "light"],
    ["system", "dark", "dark"],
    ["light", "dark", "light"],
    ["light", "light", "light"],
    ["dark", "light", "dark"],
    ["dark", "dark", "dark"],
  ])("%s over a %s system shows %s", (choice, system, want) => {
    expect(effectiveTheme(choice, system)).toBe(want);
  });
});

describe("ThemeState", () => {
  afterEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it("defaults to System, in the system's appearance, and tells the shell", () => {
    for (const dark of [false, true]) {
      const { theme, root, shell } = themeWith({ dark });
      expect(theme.choice).toBe("system");
      expect(theme.effective).toBe(dark ? "dark" : "light");
      expect(root.dataset.theme).toBe(dark ? "dark" : "light");
      expect(shell.theme).toBe("system");
    }
  });

  it("starts with a stored choice applied", () => {
    const { theme, root, shell } = themeWith({ dark: false, stored: "dark" });
    expect(theme.choice).toBe("dark");
    expect(root.dataset.theme).toBe("dark");
    expect(shell.theme).toBe("dark");
  });

  it.each(["sepia", "Dark", ""])("falls back to System for a stored %j", (stored) => {
    const { theme, root } = themeWith({ dark: true, stored });
    expect(theme.choice).toBe("system");
    expect(root.dataset.theme).toBe("dark");
  });

  it("falls back to System when storage can't be read", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("denied");
    });
    const { theme } = themeWith({ dark: false });
    expect(theme.choice).toBe("system");
  });

  it("choose applies, saves and tells the shell at once", () => {
    const { theme, root, shell } = themeWith({ dark: false });
    expect(theme.choose("dark")).toBe(true);
    expect(theme.choice).toBe("dark");
    expect(root.dataset.theme).toBe("dark");
    expect(localStorage.getItem(THEME_PREF)).toBe("dark");
    expect(shell.theme).toBe("dark");
    expect(theme.choose("system")).toBe(true);
    expect(root.dataset.theme).toBe("light");
    expect(localStorage.getItem(THEME_PREF)).toBe("system");
    expect(shell.theme).toBe("system");
  });

  it("choose of the current choice changes nothing", () => {
    const { theme, shell } = themeWith({ dark: false, stored: "light" });
    shell.theme = undefined;
    const save = vi.spyOn(Storage.prototype, "setItem");
    expect(theme.choose("light")).toBe(false);
    expect(save).not.toHaveBeenCalled();
    expect(shell.theme).toBeUndefined();
  });

  it("still applies a choice that can't be saved", () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("full");
    });
    const { theme, root } = themeWith({ dark: false });
    expect(theme.choose("dark")).toBe(true);
    expect(root.dataset.theme).toBe("dark");
  });

  it("follows the system live under System, and not under a forced theme", () => {
    const { theme, root, scheme } = themeWith({ dark: false });
    scheme.flip(true);
    expect(theme.system).toBe("dark");
    expect(root.dataset.theme).toBe("dark");
    theme.choose("light");
    scheme.flip(false);
    scheme.flip(true);
    expect(root.dataset.theme).toBe("light");
    theme.choose("system");
    expect(root.dataset.theme).toBe("dark");
  });

  it("trusts the shell over the webview once the shell has spoken", () => {
    const { theme, root, scheme, shell } = themeWith({ dark: false });
    shell.systemTheme(true);
    expect(theme.system).toBe("dark");
    expect(root.dataset.theme).toBe("dark");
    // A forced window makes the webview's query report the forced value: ignored now.
    theme.choose("light");
    scheme.flip(false);
    theme.choose("system");
    expect(root.dataset.theme).toBe("dark");
    shell.systemTheme(false);
    expect(root.dataset.theme).toBe("light");
  });

  it("destroy stops listening to both sources", () => {
    const { theme, root, scheme, shell } = themeWith({ dark: false });
    theme.destroy();
    expect(scheme.listening).toBe(0);
    shell.systemTheme(true);
    expect(root.dataset.theme).toBe("light");
  });
});

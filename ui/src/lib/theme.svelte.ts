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

// The theme state (ADR 0027): the choice, kept as a local pref, and the system appearance, from
// the shell once it has sent one (in the app, a forced window makes the webview's media query
// report the forced value) and from the webview's media query until then (and in the browser).
// It writes the effective theme to the root's data-theme, which the tokens key on, and tells the
// shell the choice so the native window follows.

import { loadPrefChoice, savePrefChoice } from "./prefs";
import type { ShellBridge } from "./shell";
import { effectiveTheme, THEMES, type Effective, type Theme } from "./theme";

/** The pref the choice is kept under. */
export const THEME_PREF = "dayplan.theme";
/** The notice shown when the user goes back to System (the change may not be visible). */
export const THEME_SYSTEM_NOTICE = "Theme: System";

/** The webview's system appearance query (`matchMedia("(prefers-color-scheme: dark)")`). */
export type SystemScheme = Pick<
  MediaQueryList,
  "matches" | "addEventListener" | "removeEventListener"
>;

const appearanceOf = (dark: boolean): Effective => (dark ? "dark" : "light");

export class ThemeState {
  /** The user's choice. */
  choice = $state<Theme>("system");
  /** The macOS appearance: the shell's once it has sent one, else the scheme's. */
  system = $state<Effective>("light");
  /** What the window shows. */
  readonly effective = $derived(effectiveTheme(this.choice, this.system));

  readonly #root: HTMLElement;
  readonly #scheme: SystemScheme;
  readonly #shell: Pick<ShellBridge, "setTheme" | "onSystemTheme">;
  /** Whether the shell has sent the macOS appearance: from then on the scheme is ignored. */
  #fromShell = false;
  readonly #stopShell: () => void;
  readonly #onScheme = (e: { matches: boolean }) => {
    if (!this.#fromShell) this.#setSystem(appearanceOf(e.matches));
  };

  constructor(opts: {
    root: HTMLElement;
    scheme: SystemScheme;
    shell: Pick<ShellBridge, "setTheme" | "onSystemTheme">;
  }) {
    this.#root = opts.root;
    this.#scheme = opts.scheme;
    this.#shell = opts.shell;
    this.choice = loadPrefChoice(THEME_PREF, "system", THEMES);
    this.system = appearanceOf(this.#scheme.matches);
    // Written here, before the app mounts, so the first frame is already in the theme.
    this.#apply();
    this.#shell.setTheme(this.choice);
    this.#scheme.addEventListener("change", this.#onScheme);
    this.#stopShell = this.#shell.onSystemTheme((dark) => {
      this.#fromShell = true;
      this.#setSystem(appearanceOf(dark));
    });
  }

  /** Sets, applies, saves and tells the shell; false (and nothing happens) when t is already the choice. */
  choose(t: Theme): boolean {
    if (t === this.choice) return false;
    this.choice = t;
    this.#apply();
    savePrefChoice(THEME_PREF, t);
    this.#shell.setTheme(t);
    return true;
  }

  /** Removes the scheme listener and the shell subscription. */
  destroy(): void {
    this.#scheme.removeEventListener("change", this.#onScheme);
    this.#stopShell();
  }

  #setSystem(system: Effective) {
    this.system = system;
    this.#apply();
  }

  /** Writes the effective theme to the root synchronously (not in an effect: before mount, and
   * before anything reads the tokens after a change). */
  #apply() {
    const theme = effectiveTheme(this.choice, this.system);
    if (this.#root.dataset.theme !== theme) this.#root.dataset.theme = theme;
  }
}

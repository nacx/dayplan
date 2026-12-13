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

import type { ShellBridge } from "./shell";
import type { Effective, Theme } from "./theme";

/** The pref the choice is kept under. */
export const THEME_PREF = "dayplan.theme";
/** The notice shown when the user goes back to System (the change may not be visible). */
export const THEME_SYSTEM_NOTICE = "Theme: System";

/** The webview's system appearance query (`matchMedia("(prefers-color-scheme: dark)")`). */
export type SystemScheme = Pick<
  MediaQueryList,
  "matches" | "addEventListener" | "removeEventListener"
>;

export class ThemeState {
  /** The user's choice. */
  choice = $state<Theme>("system");
  /** The macOS appearance: the shell's once it has sent one, else the scheme's. */
  system = $state<Effective>("light");
  /** What the window shows. */
  readonly effective: Effective = "light";

  constructor(opts: {
    root: HTMLElement;
    scheme: SystemScheme;
    shell: Pick<ShellBridge, "setTheme" | "onSystemTheme">;
  }) {
    this.system = opts.scheme.matches ? "dark" : "light";
  }

  /** Sets, applies, saves and tells the shell; false (and nothing happens) when t is already the choice. */
  choose(_t: Theme): boolean {
    return false;
  }

  /** Removes the scheme listener and the shell subscription. */
  destroy(): void {}
}

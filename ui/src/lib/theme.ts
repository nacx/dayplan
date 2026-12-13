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

// The app's theme choice (ADR 0027): plain types and the pure rule, shared by the shell seam and
// the theme state.

/** What the user picked: follow macOS, or force light or dark. */
export type Theme = "system" | "light" | "dark";
/** What the window shows. */
export type Effective = "light" | "dark";

/** The choices, in menu order. */
export const THEMES: readonly Theme[] = ["system", "light", "dark"];
/** Each choice's name, as the menu shows it. */
export const THEME_NAMES: Record<Theme, string> = {
  system: "System",
  light: "Light",
  dark: "Dark",
};

/** The theme the window shows: the choice, or the system's for "system". */
export function effectiveTheme(choice: Theme, system: Effective): Effective {
  return choice === "system" ? system : choice;
}

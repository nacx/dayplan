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

// The keyboard shortcuts each view lists in the shortcuts panel (the ? in the window's corner),
// grouped by purpose. docs/design.md's Keys tables are the full reference; a new key updates both.

import type { ViewMode } from "./view.svelte";

/** One shortcut: its key caps (pressed together, or alternatives like ↑ ↓), then what it does. */
export type Shortcut = { keys: string[]; label: string };

/** A group of shortcuts under a heading, in the order the panel shows them. */
export type ShortcutGroup = { name: "Move" | "Edit" | "Status" | "View"; items: Shortcut[] };

/** The shortcuts of view `mode`, grouped by purpose. */
export function shortcutsFor(mode: ViewMode): ShortcutGroup[] {
  void mode;
  return [];
}

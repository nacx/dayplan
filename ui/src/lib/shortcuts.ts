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

/** The keys every view shares, last in the panel. */
const VIEW: ShortcutGroup = {
  name: "View",
  items: [
    { keys: ["L", "w", "m"], label: "view" },
    { keys: ["/"], label: "filter" },
    { keys: ["3", "2", "1", "0"], label: "filter priority" },
    { keys: ["h"], label: "completed" },
    { keys: ["esc"], label: "back, clear filters" },
    { keys: ["?"], label: "shortcuts" },
  ],
};

/** The selection keys every view shares, first in Move. */
const SELECT: Shortcut[] = [
  { keys: ["↑", "↓"], label: "select" },
  { keys: ["j", "k"], label: "select" },
];

/** The Edit keys every view shares after ↵: notes, new, link, reminder, repeat, delete, undo. */
const EDIT: Shortcut[] = [
  { keys: ["⇧", "↵"], label: "notes" },
  { keys: ["n"], label: "new" },
  { keys: ["l"], label: "link" },
  { keys: ["r"], label: "reminder" },
  { keys: ["⇧", "R"], label: "repeat" },
  { keys: ["⌘", "⌫"], label: "delete" },
  { keys: ["⌘", "Z"], label: "undo" },
  { keys: ["⌘", "⇧", "Z"], label: "redo" },
];

/** The Status group every view shares. */
const STATUS: ShortcutGroup = {
  name: "Status",
  items: [
    { keys: ["␣"], label: "next status" },
    { keys: ["x"], label: "done" },
    { keys: ["s"], label: "start" },
    { keys: ["⇧", "S"], label: "pick status" },
    { keys: ["p", "⇧P"], label: "priority" },
  ],
};

/** The day list's shortcuts. */
const LIST: ShortcutGroup[] = [
  {
    name: "Move",
    items: [
      ...SELECT,
      { keys: ["←", "→"], label: "day" },
      { keys: ["t"], label: "today" },
      { keys: ["⌥", "↑", "↓"], label: "move" },
      { keys: ["⇥", "⇧⇥"], label: "nest" },
      { keys: ["c"], label: "subtasks" },
    ],
  },
  { name: "Edit", items: [{ keys: ["↵"], label: "edit" }, ...EDIT] },
  STATUS,
  VIEW,
];

/**
 * The week's or the month's shortcuts: the month also steps a week with Shift+↑/↓, and ↵ on a
 * week's "+N more" stop expands or collapses the week.
 */
function grid(mode: "week" | "month"): ShortcutGroup[] {
  return [
    {
      name: "Move",
      items: [
        ...SELECT,
        { keys: ["⇧", "←", "→"], label: "day" },
        ...(mode === "month" ? [{ keys: ["⇧", "↑", "↓"], label: "week" }] : []),
        { keys: ["←", "→"], label: mode },
        { keys: ["t"], label: "today" },
        { keys: ["⌥", "↑", "↓"], label: "move" },
      ],
    },
    { name: "Edit", items: [{ keys: ["↵"], label: "edit, +N more" }, ...EDIT] },
    STATUS,
    VIEW,
  ];
}

/** The shortcuts of view `mode`, grouped by purpose. */
export function shortcutsFor(mode: ViewMode): ShortcutGroup[] {
  return mode === "list" ? LIST : grid(mode);
}

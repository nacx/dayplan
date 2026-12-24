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

import { describe, expect, it } from "vitest";
import { shortcutsFor, type ShortcutGroup } from "./shortcuts";

/** Each shortcut as "keys label", e.g. "⇧S pick status", per group. */
const flat = (groups: ShortcutGroup[]) =>
  Object.fromEntries(
    groups.map((g) => [g.name, g.items.map((s) => `${s.keys.join("")} ${s.label}`)]),
  );

describe("shortcutsFor", () => {
  it("groups every view's keys as Move, Edit, Status, View", () => {
    for (const mode of ["list", "week", "month"] as const) {
      expect(shortcutsFor(mode).map((g) => g.name)).toEqual(["Move", "Edit", "Status", "View"]);
    }
  });

  const EDIT = [
    "⇧↵ notes",
    "n new",
    "l link",
    "r reminder",
    "⇧R repeat",
    "⌘⌫ delete",
    "⌘Z undo",
    "⌘⇧Z redo",
  ];
  const STATUS = ["␣ next status", "x done", "s start", "⇧S pick status", "p⇧P priority"];
  const VIEW = [
    "Lwm view",
    "/ filter",
    "3210 filter priority",
    "h completed",
    "esc back, clear filters",
    "? shortcuts",
  ];

  it("lists the day list's keys", () => {
    expect(flat(shortcutsFor("list"))).toEqual({
      Move: ["↑↓ select", "jk select", "←→ day", "t today", "⌥↑↓ move", "⇥⇧⇥ nest", "c subtasks"],
      Edit: ["↵ edit", ...EDIT],
      Status: STATUS,
      View: VIEW,
    });
  });

  it("lists the week's keys, ← → stepping a week", () => {
    expect(flat(shortcutsFor("week"))).toEqual({
      Move: ["↑↓ select", "jk select", "⇧←→ day", "←→ week", "t today", "⌥↑↓ move"],
      Edit: ["↵ edit, +N more", ...EDIT],
      Status: STATUS,
      View: VIEW,
    });
  });

  it("adds Shift+↑/↓ to the month, and ← → steps a month", () => {
    const move = flat(shortcutsFor("month")).Move;
    expect(move).toEqual([
      "↑↓ select",
      "jk select",
      "⇧←→ day",
      "⇧↑↓ week",
      "←→ month",
      "t today",
      "⌥↑↓ move",
    ]);
  });
});

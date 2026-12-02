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

// The calendar views' shared state (ADR 0020): which view shows (list, week or month,
// remembered in prefs), the focused day as an offset from today (so a rollover keeps it, like the
// list's), the task selected in every view, and the period shown around the focused day.
// App owns one ViewState and mounts exactly one view over it.

import type { Today } from "./today.svelte";

/** The views: one day's list, a week of seven columns, a month of weeks. */
export type ViewMode = "list" | "week" | "month";

/** The preference key of the last view shown. */
export const VIEW_PREF = "dayplan.view";

/** The days a view shows around the focused day, and how its header reads. */
export interface Period {
  mode: ViewMode;
  /** The first day shown. */
  from: Date;
  /** The last day shown. */
  to: Date;
  /** Every day shown, in order: one (list), seven (week), or 28–42 full weeks (month). */
  days: Date[];
  /** The header's period label: "Nov 30 – Dec 6, 2026", "December 2026". */
  label: string;
}

export class ViewState {
  /** The view shown. */
  mode = $state<ViewMode>("list");
  /** The focused day, in days from today. */
  offset = $state(0);
  /** The selected task, shared by every view; null when none. */
  selectedId = $state<string | null>(null);

  constructor(_: Today) {}

  /** The focused day: today plus offset. */
  get focused(): Date {
    throw new Error("not implemented");
  }

  /** The days shown around the focused day: the day (list), its week, or its month's grid. */
  get period(): Period {
    throw new Error("not implemented");
  }

  /** Shows view `mode`, keeping the focused day and the selection, and remembers it. */
  switchTo(_: ViewMode): void {
    throw new Error("not implemented");
  }

  /** Moves the focused day one period: a day, a week, or a month (clamped to its last day). */
  step(_: -1 | 1): void {
    throw new Error("not implemented");
  }

  /** Focuses `day` (Shift+arrows, a click on a day's header or cell). */
  focusDay(_: Date): void {
    throw new Error("not implemented");
  }

  /** Focuses today. */
  home(): void {
    throw new Error("not implemented");
  }
}

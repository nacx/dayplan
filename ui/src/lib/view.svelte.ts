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

import type { Task } from "../gen/dayplan/v1/planner_pb";
import { addDays, addMonths, dayKey, monthGrid, monthLabel, weekDays, weekLabel } from "./day";
import { loadPrefChoice, savePrefChoice } from "./prefs";
import type { Today } from "./today.svelte";

/** The views: one day's list, a week of seven columns, a month of weeks. */
export type ViewMode = "list" | "week" | "month";

/** Every view, in the selector's order. */
export const MODES: readonly ViewMode[] = ["list", "week", "month"];

/** A page turn's direction: -1 = previous page, 1 = next page. */
export type PageDir = -1 | 1;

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

const short = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString(undefined, o);

/** How view `mode` names the period around `d`: "Tue, Dec 1", "Nov 30 – Dec 6, 2026", "December 2026". */
export function periodLabel(mode: ViewMode, d: Date): string {
  if (mode === "week") return weekLabel(d);
  if (mode === "month") return monthLabel(d);
  return short(d, { weekday: "short", month: "short", day: "numeric" });
}

/** The days a view shows around `day`: the day (list), its week, or its month's grid. #period uses it. */
export function periodOf(mode: ViewMode, day: Date): Period {
  const days = mode === "week" ? weekDays(day) : mode === "month" ? monthGrid(day) : [day];
  return { mode, from: days[0], to: days[days.length - 1], days, label: periodLabel(mode, day) };
}

/** How day `d`, `offset` days from today, reads in a sentence: "today", "tomorrow", "Fri, Dec 4". */
export function dayName(d: Date, offset: number): string {
  if (offset === 0) return "today";
  if (offset === -1) return "yesterday";
  if (offset === 1) return "tomorrow";
  return periodLabel("list", d);
}

/** One cell of a grid: its day (a dayKey) and the rows it shows. */
export interface CellRows {
  day: string;
  rows: readonly Task[];
}

/**
 * The renderings of a grid that are echoes, as "<dayKey>|<id>" (ADR 0020, twin renderings). A task
 * shows in two cells when it is carried over (its own day and today) or completed on a later day
 * than its own (its own day and the completion day). The canonical rendering is the one in the
 * cell of the task's own day or, when that cell doesn't show it, the first in grid order; every
 * other rendering is an echo.
 */
export function echoes(cells: readonly CellRows[]): Set<string> {
  const seen = new Map<string, { own: string; at: string[] }>();
  for (const c of cells) {
    for (const t of c.rows) {
      const s = seen.get(t.id);
      if (s) s.at.push(c.day);
      else seen.set(t.id, { own: dayKey(t.day), at: [c.day] });
    }
  }
  const out = new Set<string>();
  for (const [id, { own, at }] of seen) {
    if (at.length < 2) continue;
    const canonical = at.includes(own) ? own : at[0];
    for (const day of at) if (day !== canonical) out.add(`${day}|${id}`);
  }
  return out;
}

/** The most rows a month cell shows before "+N more" (week columns are never capped). */
export const MONTH_CAP = 4;

/**
 * A cell's rows under a cap: the first `cap` rows shown and the number left for "+N more". The
 * rows are the cell's as shown (after show completed and the filter), so N counts only rows the
 * user would see. No cap (null) shows them all.
 */
export function capRows<T>(rows: readonly T[], cap: number | null): { shown: T[]; hidden: number } {
  if (cap === null || rows.length <= cap) return { shown: [...rows], hidden: 0 };
  return { shown: rows.slice(0, cap), hidden: rows.length - cap };
}

/**
 * The grid's j/k (↓/↑) step within the focused cell: from row `at` (-1 when none is selected) to
 * the next row in direction `dir`, stopping at the ends. `rows` is the number of rows shown; with
 * `more` (a capped cell's "+N more"), index `rows` is one more stop after the last row. Nothing
 * selected starts at the first row going down and at the last stop going up; no stops gives -1.
 */
export function rowStep(at: number, dir: 1 | -1, rows: number, more: boolean): number {
  const last = more ? rows : rows - 1;
  if (last < 0) return -1;
  if (at < 0) return dir > 0 ? 0 : last;
  return Math.min(Math.max(at + dir, 0), last);
}

/**
 * The day Shift+arrow `key` selects from `focused` in view `mode`: ←/→ the previous or next day,
 * ↑/↓ a week back or ahead in the month view only. Null when the key doesn't move the day.
 * The period follows the focused day, so Shift+→ on a Sunday shows the next week.
 */
export function dayStep(mode: ViewMode, focused: Date, key: string): Date | null {
  if (key === "ArrowLeft") return addDays(focused, -1);
  if (key === "ArrowRight") return addDays(focused, 1);
  if (mode !== "month") return null;
  if (key === "ArrowUp") return addDays(focused, -7);
  if (key === "ArrowDown") return addDays(focused, 7);
  return null;
}

/** The whole days from `a` to `b` (calendar days, so a 23- or 25-hour day still counts one). */
function daysFrom(a: Date, b: Date): number {
  const ua = Date.UTC(a.getFullYear(), a.getMonth(), a.getDate());
  const ub = Date.UTC(b.getFullYear(), b.getMonth(), b.getDate());
  return Math.round((ub - ua) / 86_400_000);
}

export class ViewState {
  /** The view shown. */
  mode = $state<ViewMode>("list");
  /** The focused day, in days from today. */
  offset = $state(0);
  /** The selected task, shared by every view; null when none. */
  selectedId = $state<string | null>(null);
  /**
   * The task to reveal (a notification click), until the list shows it selected or finds it
   * gone; null when none. The list honours it: see `reveal`.
   */
  pendingReveal = $state<string | null>(null);

  #today: Today;
  #focused = $derived.by(() => addDays(this.#today.date, this.offset));
  #period = $derived.by((): Period => periodOf(this.mode, this.#focused));

  constructor(today: Today) {
    this.#today = today;
    this.mode = loadPrefChoice(VIEW_PREF, "list", MODES);
  }

  /** The focused day: today plus offset. */
  get focused(): Date {
    return this.#focused;
  }

  /** The days shown around the focused day: the day (list), its week, or its month's grid. */
  get period(): Period {
    return this.#period;
  }

  /** Shows view `mode`, keeping the focused day and the selection, and remembers it. */
  switchTo(mode: ViewMode): void {
    if (mode === this.mode) return;
    this.mode = mode;
    savePrefChoice(VIEW_PREF, mode);
  }

  /**
   * The focused day one page away: ±1 day, ±7 days, or the same day of the next/previous month,
   * clamped. step(dir) is focusDay(neighbour(dir)).
   */
  neighbour(dir: PageDir): Date {
    if (this.mode === "month") return addMonths(this.#focused, dir);
    return addDays(this.#focused, this.mode === "week" ? 7 * dir : dir);
  }

  /** Moves the focused day one period: a day, a week, or a month (clamped to its last day). */
  step(dir: PageDir): void {
    this.focusDay(this.neighbour(dir));
  }

  /** Focuses `day` (Shift+arrows, a click on a day's header or cell). */
  focusDay(day: Date): void {
    this.offset = daysFrom(this.#today.date, day);
  }

  /** Focuses today. */
  home(): void {
    this.offset = 0;
  }

  /**
   * Shows task `id`, planned for `day` (a notification click): the list, on that day or on today
   * when the day is past (an unfinished task is carried over), with nothing selected until the
   * list finds the task in the store and selects it (`pendingReveal`).
   */
  reveal(id: string, day: Date): void {
    this.switchTo("list");
    this.offset = Math.max(0, daysFrom(this.#today.date, day));
    this.selectedId = null;
    this.pendingReveal = id;
  }
}

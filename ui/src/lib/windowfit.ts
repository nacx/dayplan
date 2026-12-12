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

// The window fits the view (calendar-views AC-28): the list about as wide as its 720 px column,
// the week wide enough for readable titles in its narrow columns, the month big enough for its
// whole grid. A switch of view resizes the window around its centre, inside the screen's work
// area (never under the menu bar or the Dock). A manual resize lasts until the next switch.
//
// Sizes come from the layout's constants, not from the DOM, so they are known before the view
// renders and the resize never delays the switch. All the coordinates are Wails' global logical
// points: Y down from the top-left of the primary screen, the space of both Screen.WorkArea and
// Window.Position/SetPosition.

import type { Screens } from "@wailsio/runtime";
import type { ViewMode } from "./view.svelte";

/** A rectangle in logical points, as the runtime reports a screen's work area. */
export type Rect = Screens.Rect;

/** A window size in logical points, as the runtime's `Window.Size` answers. */
export interface Size {
  width: number;
  height: number;
}

/** The list's window: its 720 px column plus the page gutters, as tall as the app's default. */
export const LIST_SIZE: Size = { width: 784, height: 720 };
/** The week's window: six narrow columns with readable compact titles beside the wide one. */
export const WEEK_SIZE: Size = { width: 1520, height: 860 };
/**
 * The month's width: the week-number column, five weekday and two narrower weekend cards, wide
 * enough that a selected row in a weekend card still shows its title beside its controls.
 */
export const MONTH_WIDTH = 1600;
/**
 * The month's height around its weeks: the title bar strip, the bar, the header, the weekday
 * names, and main's bottom padding (where the shortcuts ? sits).
 */
export const MONTH_CHROME = 192;
/** One busy week of month cards: a heading, MONTH_CAP 22 px rows, "+N more", and the gap. */
export const MONTH_WEEK = 150;

/** The window size view `mode` fits in, its month grid `weeks` tall, capped to `area`. */
export function fittedSize(mode: ViewMode, weeks: number, area: Rect): Size {
  const size =
    mode === "list"
      ? LIST_SIZE
      : mode === "week"
        ? WEEK_SIZE
        : { width: MONTH_WIDTH, height: MONTH_CHROME + weeks * MONTH_WEEK };
  return {
    width: Math.min(size.width, area.Width),
    height: Math.min(size.height, area.Height),
  };
}

/**
 * Where a window of `size` goes: centred where `frame` is centred, moved back inside `area` when
 * that puts any of it outside. `size` must fit in `area` (fittedSize caps it).
 */
export function placed(frame: Rect, size: Size, area: Rect): Rect {
  const clamp = (v: number, min: number, max: number) => Math.max(min, Math.min(v, max));
  const x = Math.round(frame.X + (frame.Width - size.width) / 2);
  const y = Math.round(frame.Y + (frame.Height - size.height) / 2);
  return {
    X: clamp(x, area.X, area.X + area.Width - size.width),
    Y: clamp(y, area.Y, area.Y + area.Height - size.height),
    Width: size.width,
    Height: size.height,
  };
}

/** The runtime's window calls the fit uses (`Window` from `@wailsio/runtime` in the app). */
export interface FitWindow {
  GetScreen(): Promise<{ WorkArea: Rect }>;
  IsFullscreen(): Promise<boolean>;
  Position(): Promise<{ x: number; y: number }>;
  Size(): Promise<Size>;
  SetPosition(x: number, y: number): Promise<void>;
  SetSize(width: number, height: number): Promise<void>;
}

/** Fits the window to the view shown. */
export class WindowFit {
  #win: FitWindow;
  /** The view last fitted, as "mode|weeks": the same one again doesn't resize. */
  #last = "";

  constructor(win: FitWindow) {
    this.#win = win;
  }

  /**
   * Resizes the window to view `mode` (a month `weeks` tall), keeping its centre, inside the
   * screen's work area. Does nothing for the view already fitted or a full-screen window, and
   * never fails: outside the desktop app (e2e, a browser) there is no window to fit.
   */
  async fit(mode: ViewMode, weeks: number): Promise<void> {
    const key = `${mode}|${mode === "month" ? weeks : 0}`;
    if (key === this.#last) return;
    this.#last = key;
    try {
      const win = this.#win;
      if (await win.IsFullscreen()) return;
      const [screen, at, now] = await Promise.all([win.GetScreen(), win.Position(), win.Size()]);
      const area = screen.WorkArea;
      if (!(area.Width > 0 && area.Height > 0)) return;
      const frame = { X: at.x, Y: at.y, Width: now.width, Height: now.height };
      const to = placed(frame, fittedSize(mode, weeks, area), area);
      if (to.Width === now.width && to.Height === now.height && to.X === at.x && to.Y === at.y)
        return;
      // macOS keeps the bottom-left corner on a resize, so the size goes first and the position,
      // given by the top-left corner, after it.
      await win.SetSize(to.Width, to.Height);
      await win.SetPosition(to.X, to.Y);
    } catch {
      // No window to fit.
    }
  }
}

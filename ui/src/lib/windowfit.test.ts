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
import {
  fittedSize,
  LIST_SIZE,
  MONTH_CHROME,
  MONTH_WEEK,
  MONTH_WIDTH,
  placed,
  WEEK_SIZE,
  WindowFit,
  type FitWindow,
  type Rect,
} from "./windowfit";

/** A big screen's work area, below a 38 pt menu bar: every view fits. */
const screen: Rect = { X: 0, Y: 38, Width: 2560, Height: 1400 };

/** A window over `area` at `frame`, recording the calls that change it. */
function fakeWindow(frame: Rect, area: Rect = screen, fullscreen = false) {
  const calls: string[] = [];
  const win: FitWindow = {
    GetScreen: async () => ({ WorkArea: area }),
    IsFullscreen: async () => fullscreen,
    Position: async () => ({ x: frame.X, y: frame.Y }),
    Size: async () => ({ width: frame.Width, height: frame.Height }),
    SetSize: async (w, h) => {
      calls.push(`size ${w}x${h}`);
      frame = { ...frame, Width: w, Height: h };
    },
    SetPosition: async (x, y) => {
      calls.push(`at ${x},${y}`);
      frame = { ...frame, X: x, Y: y };
    },
  };
  return { win, calls, frame: () => frame };
}

describe("fittedSize", () => {
  it("gives each view its size", () => {
    // AC-28: each view has its fitted size.
    expect(fittedSize("list", 1, screen)).toEqual(LIST_SIZE);
    expect(fittedSize("week", 1, screen)).toEqual(WEEK_SIZE);
    expect(fittedSize("month", 5, screen)).toEqual({
      width: MONTH_WIDTH,
      height: MONTH_CHROME + 5 * MONTH_WEEK,
    });
  });

  it("makes a six-week month taller than a five-week one, as wide", () => {
    // AC-28: the month is tall enough for every week of its grid.
    const five = fittedSize("month", 5, screen);
    const six = fittedSize("month", 6, screen);
    expect(six.height - five.height).toBe(MONTH_WEEK);
    expect(six.width).toBe(five.width);
  });

  it("is capped to a small work area", () => {
    // AC-28: the size is capped to the screen's visible area.
    const small: Rect = { X: 0, Y: 25, Width: 1000, Height: 700 };
    expect(fittedSize("week", 1, small)).toEqual({ width: 1000, height: 700 });
    expect(fittedSize("list", 1, small)).toEqual({ width: LIST_SIZE.width, height: 700 });
  });
});

describe("placed", () => {
  it("keeps the window's centre", () => {
    // AC-28: the resize keeps the window's centre.
    const frame: Rect = { X: 400, Y: 200, Width: 800, Height: 600 };
    expect(placed(frame, { width: 1000, height: 700 }, screen)).toEqual({
      X: 300,
      Y: 150,
      Width: 1000,
      Height: 700,
    });
  });

  it("moves the window back inside the work area", () => {
    // AC-28: it stays inside the visible area, never under the menu bar or Dock.
    // Near the bottom-right corner: growing around the centre would cross both edges.
    const corner: Rect = { X: 2100, Y: 1250, Width: 400, Height: 170 };
    expect(placed(corner, { width: 1000, height: 800 }, screen)).toEqual({
      X: 1560,
      Y: 638,
      Width: 1000,
      Height: 800,
    });
    // Off the top-left (under the menu bar): it comes back to the work area's corner.
    const off: Rect = { X: -300, Y: 0, Width: 600, Height: 400 };
    expect(placed(off, { width: 800, height: 600 }, screen)).toMatchObject({ X: 0, Y: 38 });
  });

  it("works on a screen away from the origin", () => {
    // AC-28: the visible area of any screen, not only the primary one.
    // A second screen to the left of and above the primary one.
    const left: Rect = { X: -1920, Y: -200, Width: 1920, Height: 1050 };
    const frame: Rect = { X: -1900, Y: -190, Width: 600, Height: 400 };
    expect(placed(frame, { width: 1000, height: 800 }, left)).toEqual({
      X: -1920,
      Y: -200,
      Width: 1000,
      Height: 800,
    });
  });
});

describe("WindowFit", () => {
  it("resizes around the centre, size first", async () => {
    // AC-28: a switch resizes the window to the view's size, around its centre.
    const w = fakeWindow({ X: 500, Y: 200, Width: 780, Height: 680 });
    await new WindowFit(w.win).fit("week", 1);
    const x = Math.round(500 + (780 - WEEK_SIZE.width) / 2);
    const y = Math.round(200 + (680 - WEEK_SIZE.height) / 2);
    expect(w.calls).toEqual([`size ${WEEK_SIZE.width}x${WEEK_SIZE.height}`, `at ${x},${y}`]);
  });

  it("doesn't refit the view already fitted, even after a manual resize", async () => {
    // AC-28: the view already shown isn't refitted; a manual resize lasts until the next switch.
    const w = fakeWindow({ X: 500, Y: 200, Width: 780, Height: 680 });
    const fit = new WindowFit(w.win);
    await fit.fit("list", 1);
    w.calls.length = 0;
    await fit.fit("list", 1);
    expect(w.calls).toEqual([]);
    // The week's period, or another month of the same height, is the same view.
    await fit.fit("week", 1);
    await fit.fit("month", 5);
    w.calls.length = 0;
    await fit.fit("month", 5);
    expect(w.calls).toEqual([]);
    // A taller month refits, and so does a switch back.
    await fit.fit("month", 6);
    expect(w.calls[0]).toBe(`size ${MONTH_WIDTH}x${MONTH_CHROME + 6 * MONTH_WEEK}`);
    await fit.fit("list", 1);
    expect(w.frame()).toMatchObject({ Width: LIST_SIZE.width, Height: LIST_SIZE.height });
  });

  it("leaves a window that already fits alone", async () => {
    // AC-28: a window already at the fitted size isn't touched.
    const w = fakeWindow({
      X: 100,
      Y: 100,
      ...{ Width: LIST_SIZE.width, Height: LIST_SIZE.height },
    });
    await new WindowFit(w.win).fit("list", 1);
    expect(w.calls).toEqual([]);
  });

  it("leaves a full-screen window alone", async () => {
    // AC-28: a full-screen window keeps its size.
    const w = fakeWindow({ X: 0, Y: 0, Width: 2560, Height: 1440 }, screen, true);
    await new WindowFit(w.win).fit("week", 1);
    expect(w.calls).toEqual([]);
  });

  it("does nothing without a work area", async () => {
    // AC-28: no visible area known: no resize.
    const w = fakeWindow(
      { X: 0, Y: 0, Width: 780, Height: 680 },
      { X: 0, Y: 0, Width: 0, Height: 0 },
    );
    await new WindowFit(w.win).fit("week", 1);
    expect(w.calls).toEqual([]);
  });

  it("never fails without a runtime", async () => {
    // AC-28: outside the app (no Wails runtime), resizing is a quiet no-op.
    const fail = () => Promise.reject(new Error("no runtime"));
    const win: FitWindow = {
      GetScreen: fail,
      IsFullscreen: fail,
      Position: fail,
      Size: fail,
      SetSize: fail,
      SetPosition: fail,
    };
    await expect(new WindowFit(win).fit("month", 6)).resolves.toBeUndefined();
  });
});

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
import { placePopover, POPOVER_GAP as G } from "./popover";

const viewport = { width: 800, height: 600 };
const size = { width: 300, height: 200 };

describe("placePopover", () => {
  it("goes below the anchor, aligned with its left edge", () => {
    expect(placePopover({ top: 100, bottom: 130, left: 40, right: 60 }, size, viewport)).toEqual({
      top: 130 + G,
      left: 40,
    });
  });

  it("flips above the anchor when there is no room below", () => {
    expect(placePopover({ top: 450, bottom: 480, left: 40, right: 60 }, size, viewport)).toEqual({
      top: 450 - G - 200,
      left: 40,
    });
  });

  it("moves up to fit when there is no room above either", () => {
    const tall = { width: 300, height: 500 };
    expect(placePopover({ top: 100, bottom: 130, left: 40, right: 60 }, tall, viewport).top).toBe(
      600 - G - 500,
    );
  });

  it("moves up to fit near the bottom when the anchor is too tall to flip over", () => {
    // An expanded row near the bottom: no room below its bottom nor above its top.
    const p = placePopover({ top: 150, bottom: 560, left: 40, right: 60 }, size, viewport);
    expect(p.top).toBe(600 - G - 200);
    expect(p.top + size.height).toBeLessThanOrEqual(600 - G);
  });

  it("pins a popover taller than the window to its top", () => {
    const huge = { width: 300, height: 900 };
    expect(placePopover({ top: 300, bottom: 330, left: 40, right: 60 }, huge, viewport).top).toBe(
      G,
    );
  });

  it("never leaves the window, for any anchor", () => {
    for (let y = -50; y <= 650; y += 25) {
      const { top } = placePopover({ top: y, bottom: y + 30, left: 40, right: 60 }, size, viewport);
      expect(top).toBeGreaterThanOrEqual(G);
      expect(top + size.height).toBeLessThanOrEqual(600 - G);
    }
  });

  it("keeps inside the window horizontally", () => {
    expect(
      placePopover({ top: 100, bottom: 130, left: 700, right: 720 }, size, viewport).left,
    ).toBe(800 - G - 300);
    expect(placePopover({ top: 100, bottom: 130, left: -20, right: 0 }, size, viewport).left).toBe(
      G,
    );
  });

  it("lines up with the anchor's right edge when aligned to its end", () => {
    // The shortcuts ? in the window's bottom-right corner: the panel above it, right edges flush.
    const corner = { top: 556, bottom: 580, left: 764, right: 788 };
    expect(placePopover(corner, size, viewport, "end")).toEqual({
      top: 556 - G - 200,
      left: 788 - 300,
    });
  });

  it("keeps an end-aligned popover inside the window", () => {
    expect(
      placePopover({ top: 100, bottom: 130, left: 0, right: 10 }, size, viewport, "end").left,
    ).toBe(G);
  });
});

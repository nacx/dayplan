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
    expect(placePopover({ top: 100, bottom: 130, left: 40 }, size, viewport)).toEqual({
      top: 130 + G,
      left: 40,
    });
  });

  it("flips above the anchor when there is no room below", () => {
    expect(placePopover({ top: 450, bottom: 480, left: 40 }, size, viewport)).toEqual({
      top: 450 - G - 200,
      left: 40,
    });
  });

  it("stays below when there is no room above either", () => {
    const tall = { width: 300, height: 500 };
    expect(placePopover({ top: 100, bottom: 130, left: 40 }, tall, viewport).top).toBe(130 + G);
  });

  it("keeps inside the window horizontally", () => {
    expect(placePopover({ top: 100, bottom: 130, left: 700 }, size, viewport).left).toBe(
      800 - G - 300,
    );
    expect(placePopover({ top: 100, bottom: 130, left: -20 }, size, viewport).left).toBe(G);
  });
});

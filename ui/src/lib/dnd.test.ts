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
import { inChildZone } from "./dnd";

describe("inChildZone", () => {
  const rect = { left: 100, top: 50, width: 400, height: 40 };

  it.each<[string, number, number, boolean]>([
    ["the right part, centred", 400, 70, true],
    ["just past the left part", 281, 70, true],
    ["the left part (the title)", 279, 70, false],
    ["the top edge", 400, 57, false],
    ["the bottom edge", 400, 83, false],
    ["just inside the edges", 400, 59, true],
  ])("%s", (_, x, y, want) => {
    expect(inChildZone(rect, x, y)).toBe(want);
  });
});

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

import { afterEach, describe, expect, it } from "vitest";
import { cssMs, cssVar } from "./motion";

describe("motion", () => {
  const root = document.documentElement;

  afterEach(() => {
    root.style.removeProperty("--t");
  });

  it.each([
    ["600ms", 600],
    [" 250ms ", 250],
    ["0.6s", 600],
    ["0s", 0],
    ["0ms", 0],
  ])("reads %j as %d ms", (value, ms) => {
    root.style.setProperty("--t", value);
    expect(cssMs("--t", 42)).toBe(ms);
  });

  it.each([[""], ["none"]])("falls back for %j", (value) => {
    if (value) root.style.setProperty("--t", value);
    expect(cssMs("--t", 42)).toBe(42);
  });

  it("reads a token trimmed, or the fallback when unset", () => {
    expect(cssVar("--t", "ease")).toBe("ease");
    root.style.setProperty("--t", "  cubic-bezier(0.2, 0, 0, 1) ");
    expect(cssVar("--t", "ease")).toBe("cubic-bezier(0.2, 0, 0, 1)");
  });
});

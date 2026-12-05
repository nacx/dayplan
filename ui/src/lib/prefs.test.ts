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

import { afterEach, describe, expect, it, vi } from "vitest";
import { loadPref, loadPrefChoice, savePref, savePrefChoice } from "./prefs";

describe("prefs", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it("returns the fallback until a value is saved, then the saved value", () => {
    expect(loadPref("p", false)).toBe(false);
    expect(loadPref("p", true)).toBe(true);
    savePref("p", true);
    expect(loadPref("p", false)).toBe(true);
    savePref("p", false);
    expect(loadPref("p", true)).toBe(false);
  });

  it("falls back when storage throws", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new DOMException("denied", "SecurityError");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("full", "QuotaExceededError");
    });
    expect(() => savePref("p", true)).not.toThrow();
    expect(loadPref("p", false)).toBe(false);
    expect(loadPref("p", true)).toBe(true);
  });

  it("returns a saved choice only when it is one of the allowed values", () => {
    const modes = ["list", "week", "month"] as const;
    expect(loadPrefChoice("view", "list", modes)).toBe("list");
    savePrefChoice("view", "month");
    expect(loadPrefChoice("view", "list", modes)).toBe("month");
    savePrefChoice("view", "year");
    expect(loadPrefChoice("view", "list", modes)).toBe("list");
    expect(loadPrefChoice("view", "week", modes)).toBe("week");
  });

  it("falls back to the default choice when storage throws", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new DOMException("denied", "SecurityError");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("full", "QuotaExceededError");
    });
    expect(() => savePrefChoice("view", "week")).not.toThrow();
    expect(loadPrefChoice("view", "list", ["list", "week"])).toBe("list");
  });
});

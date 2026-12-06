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

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Grace } from "./grace.svelte";

describe("Grace", () => {
  const root = document.documentElement;

  beforeEach(() => vi.useFakeTimers());
  afterEach(() => {
    vi.useRealTimers();
    root.style.removeProperty("--grace");
  });

  it.each([
    ["600ms", 600],
    ["0.3s", 300],
    ["", 600], // unset: the fallback
  ])("hides after --grace %j (%d ms)", (token, ms) => {
    if (token) root.style.setProperty("--grace", token);
    const grace = new Grace();
    const onhide = vi.fn();
    grace.start("a", onhide);
    expect(grace.leaving.has("a")).toBe(true);
    vi.advanceTimersByTime(ms - 1);
    expect(grace.leaving.has("a")).toBe(true);
    expect(onhide).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(grace.leaving.has("a")).toBe(false);
    expect(onhide).toHaveBeenCalledExactlyOnceWith("a");
  });

  it("runs onhide while the task is still leaving", () => {
    const grace = new Grace();
    let seen: boolean | undefined;
    grace.start("a", (id) => (seen = grace.leaving.has(id)));
    vi.advanceTimersByTime(600);
    expect(seen).toBe(true);
  });

  it("keeps each task's grace period apart", () => {
    const grace = new Grace();
    grace.start("a");
    vi.advanceTimersByTime(300);
    grace.start("b");
    vi.advanceTimersByTime(300);
    expect([...grace.leaving]).toEqual(["b"]);
    vi.advanceTimersByTime(300);
    expect(grace.leaving.size).toBe(0);
  });

  it("restarts a grace period started again", () => {
    const grace = new Grace();
    const first = vi.fn();
    grace.start("a", first);
    vi.advanceTimersByTime(400);
    grace.start("a");
    vi.advanceTimersByTime(400);
    expect(grace.leaving.has("a")).toBe(true);
    expect(first).not.toHaveBeenCalled();
    vi.advanceTimersByTime(200);
    expect(grace.leaving.has("a")).toBe(false);
  });

  it("cancel keeps the task from hiding", () => {
    const grace = new Grace();
    const onhide = vi.fn();
    grace.start("a", onhide);
    grace.cancel("a");
    expect(grace.leaving.has("a")).toBe(false);
    vi.advanceTimersByTime(1_000);
    expect(onhide).not.toHaveBeenCalled();
    grace.cancel("unknown"); // a no-op
  });

  it("clear ends every grace period without hiding", () => {
    const grace = new Grace();
    const onhide = vi.fn();
    grace.start("a", onhide);
    grace.start("b", onhide);
    grace.clear();
    expect(grace.leaving.size).toBe(0);
    expect(vi.getTimerCount()).toBe(0);
    vi.advanceTimersByTime(1_000);
    expect(onhide).not.toHaveBeenCalled();
  });

  it("dispose clears every timer", () => {
    const grace = new Grace();
    const onhide = vi.fn();
    grace.start("a", onhide);
    grace.start("b", onhide);
    grace.dispose();
    vi.advanceTimersByTime(1_000);
    expect(onhide).not.toHaveBeenCalled();
    expect(vi.getTimerCount()).toBe(0);
  });
});

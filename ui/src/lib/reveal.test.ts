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
import { FIRST_ROWS, Reveal } from "./reveal.svelte";

describe("Reveal", () => {
  /** The animation frame callbacks requested and not yet run, by ID. */
  let frames: Map<number, FrameRequestCallback>;
  let next: number;

  /** Runs the callbacks requested before this frame, as the browser does. */
  function frame() {
    const due = [...frames];
    frames.clear();
    due.forEach(([, cb]) => cb(performance.now()));
  }

  beforeEach(() => {
    frames = new Map();
    next = 1;
    vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => {
      frames.set(next, cb);
      return next++;
    });
    vi.stubGlobal("cancelAnimationFrame", (id: number) => frames.delete(id));
  });
  afterEach(() => vi.unstubAllGlobals());

  const rows = Array.from({ length: FIRST_ROWS + 40 }, (_, i) => i);

  it("renders the first rows until the first frame is painted, then all", () => {
    const reveal = new Reveal();
    reveal.start();
    expect(reveal.rows(rows)).toEqual(rows.slice(0, FIRST_ROWS));
    frame(); // the first frame: it paints the first rows
    expect(reveal.rows(rows)).toHaveLength(FIRST_ROWS);
    frame();
    expect(reveal.rows(rows)).toBe(rows);
  });

  it("renders the first rows again when it starts over", () => {
    const reveal = new Reveal();
    reveal.start();
    frame();
    frame();
    expect(reveal.rows(rows)).toBe(rows);
    reveal.start(); // another day
    expect(reveal.rows(rows)).toEqual(rows.slice(0, FIRST_ROWS));
    frame();
    frame();
    expect(reveal.rows(rows)).toBe(rows);
  });

  it("renders a short list whole at once", () => {
    const reveal = new Reveal();
    const few = rows.slice(0, FIRST_ROWS);
    expect(reveal.rows(few)).toBe(few);
  });

  it("stays capped when cancelled", () => {
    const reveal = new Reveal();
    const cancel = reveal.start();
    frame();
    cancel();
    frame();
    expect(reveal.rows(rows)).toHaveLength(FIRST_ROWS);
    expect(frames.size).toBe(0);
  });
});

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
import { Pager } from "./pager.svelte";

describe("Pager", () => {
  it.each([-1, 1] as const)("go(%d) with no bound track steps the view", (dir) => {
    const view = { step: vi.fn() };
    new Pager(view).go(dir);
    expect(view.step).toHaveBeenCalledExactlyOnceWith(dir);
  });

  it("go steps the view with a bound track too", () => {
    const view = { step: vi.fn() };
    const pager = new Pager(view);
    pager.bind(track().el);
    pager.go(1);
    expect(view.step).toHaveBeenCalledExactlyOnceWith(1);
  });

  it("unbind puts the page back at rest", () => {
    const pager = new Pager({ step: vi.fn() });
    const unbind = pager.bind(document.createElement("div"));
    pager.offset = -40;
    pager.peek = 1;
    unbind();
    expect(pager.offset).toBe(0);
    expect(pager.peek).toBeNull();
  });
});

/** A slide wrapper 300px wide with `animate` stubbed: each call is recorded with its animation. */
function track() {
  const el = document.createElement("div");
  document.body.append(el);
  Object.defineProperty(el, "offsetWidth", { value: 300 });
  const slides: { keyframes: Keyframe[]; options: KeyframeAnimationOptions; a: Animation }[] = [];
  el.animate = (keyframes, options) => {
    const a = { cancel: vi.fn(), onfinish: null } as unknown as Animation;
    slides.push({
      keyframes: keyframes as Keyframe[],
      options: options as KeyframeAnimationOptions,
      a,
    });
    return a;
  };
  /** Ends slide `i` as the browser would. */
  const finish = (i: number) => slides[i].a.onfinish?.call(slides[i].a, {} as never);
  return { el, slides, finish };
}

describe("Pager slides", () => {
  const root = document.documentElement;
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
    root.style.setProperty("--motion", "160ms");
    root.style.setProperty("--motion-fast", "120ms");
    root.style.setProperty("--ease", "cubic-bezier(0.2, 0, 0, 1)");
    root.style.setProperty("--space-1", "4px");
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    for (const t of ["--motion", "--motion-fast", "--ease", "--space-1"])
      root.style.removeProperty(t);
    document.body.replaceChildren();
  });

  it.each([
    { dir: 1, travel: 0, from: 308 },
    { dir: -1, travel: 0, from: -308 },
    { dir: 1, travel: 80, from: 228 },
    { dir: -1, travel: -80, from: -228 },
  ] as const)(
    "go($dir, $travel) steps, then slides the old page away from where it was",
    ({ dir, travel, from }) => {
      const order: string[] = [];
      const pager = new Pager({ step: () => order.push("step") });
      const t = track();
      const animate = t.el.animate;
      t.el.animate = (k, o) => (order.push("slide"), animate.call(t.el, k, o));
      pager.bind(t.el);
      pager.follow(travel);

      pager.go(dir, travel);

      expect(order).toEqual(["step", "slide"]);
      expect(pager.peek).toBe(-dir);
      expect(pager.offset).toBe(0);
      expect(t.slides).toHaveLength(1);
      expect(t.slides[0].keyframes).toEqual([
        { transform: `translateX(${from}px)` },
        { transform: "translateX(0px)" },
      ]);
      expect(t.slides[0].options).toEqual({ duration: 160, easing: "cubic-bezier(0.2, 0, 0, 1)" });

      t.finish(0);
      expect(pager.peek).toBeNull();
      expect(pager.offset).toBe(0);
    },
  );

  it("a second go mid-slide finishes the first at once", () => {
    const view = { step: vi.fn() };
    const pager = new Pager(view);
    const t = track();
    pager.bind(t.el);
    pager.go(1);
    pager.go(1);

    expect(view.step).toHaveBeenCalledTimes(2);
    expect(t.slides[0].a.cancel).toHaveBeenCalled();
    expect(t.slides).toHaveLength(2);
    expect(pager.peek).toBe(-1);
    // The first slide ending late doesn't clear the second's peek.
    t.finish(0);
    expect(pager.peek).toBe(-1);
    t.finish(1);
    expect(pager.peek).toBeNull();
  });

  it("with --motion 0 a go only steps: no peek, no slide", () => {
    root.style.setProperty("--motion", "0ms");
    const view = { step: vi.fn() };
    const pager = new Pager(view);
    const t = track();
    pager.bind(t.el);

    pager.follow(40);
    expect(pager.offset).toBe(0);
    expect(pager.peek).toBeNull();

    pager.go(1, 80);
    expect(view.step).toHaveBeenCalledExactlyOnceWith(1);
    expect(pager.peek).toBeNull();
    expect(t.slides).toHaveLength(0);
  });

  it("unbind mid-slide ends the slide and puts the page at rest", () => {
    const pager = new Pager({ step: vi.fn() });
    const t = track();
    const unbind = pager.bind(t.el);
    pager.go(1);
    unbind();
    expect(t.slides[0].a.cancel).toHaveBeenCalled();
    expect(pager.peek).toBeNull();
    expect(pager.offset).toBe(0);
    // With no track, a go only steps.
    pager.go(1);
    expect(t.slides).toHaveLength(1);
  });

  it.each([
    { travel: 34, peek: 1 },
    { travel: -34, peek: -1 },
  ] as const)("follow($travel) moves the page with the fingers", ({ travel, peek }) => {
    const pager = new Pager({ step: vi.fn() });
    pager.bind(track().el);
    pager.follow(travel);
    expect(pager.offset).toBe(-travel);
    // The first frame only moves the page; its neighbour shows from the next one.
    expect(pager.peek).toBeNull();
    frame();
    expect(pager.peek).toBe(peek);
    pager.follow(travel * 2);
    expect(pager.offset).toBe(-travel * 2);
    expect(pager.peek).toBe(peek);
    expect(frames.size).toBe(0);
  });

  it("follow turning back drops the peek and shows the other side from the next frame", () => {
    const pager = new Pager({ step: vi.fn() });
    pager.bind(track().el);
    pager.follow(20);
    frame();
    pager.follow(-6);
    expect(pager.offset).toBe(6);
    expect(pager.peek).toBeNull();
    frame();
    expect(pager.peek).toBe(-1);
    pager.follow(0);
    expect(pager.peek).toBeNull();
    expect(frames.size).toBe(0);
  });

  it("a page change or an unbind before the peek shows cancels it", () => {
    const pager = new Pager({ step: vi.fn() });
    const t = track();
    const unbind = pager.bind(t.el);
    pager.follow(90);
    pager.go(1, 90);
    expect(pager.peek).toBe(-1);
    expect(frames.size).toBe(0);
    pager.follow(30); // the next swipe takes the page from the slide
    unbind();
    frame();
    expect(pager.peek).toBeNull();
    expect(pager.offset).toBe(0);
  });

  it("follow and settle do nothing with no bound track", () => {
    const pager = new Pager({ step: vi.fn() });
    pager.follow(34);
    pager.settle();
    expect(pager.offset).toBe(0);
    expect(pager.peek).toBeNull();
  });

  it("settle springs the page back over --motion-fast, then drops the peek", () => {
    const view = { step: vi.fn() };
    const pager = new Pager(view);
    const t = track();
    pager.bind(t.el);
    pager.follow(34);
    frame();

    pager.settle();

    expect(view.step).not.toHaveBeenCalled();
    expect(pager.offset).toBe(0);
    expect(pager.peek).toBe(1);
    expect(t.slides[0].keyframes).toEqual([
      { transform: "translateX(-34px)" },
      { transform: "translateX(0px)" },
    ]);
    expect(t.slides[0].options).toEqual({ duration: 120, easing: "cubic-bezier(0.2, 0, 0, 1)" });
    t.finish(0);
    expect(pager.peek).toBeNull();
  });

  it("settle at rest, or while a page change slides, does nothing", () => {
    const pager = new Pager({ step: vi.fn() });
    const t = track();
    pager.bind(t.el);
    pager.settle();
    expect(t.slides).toHaveLength(0);
    pager.go(1);
    pager.settle();
    expect(t.slides).toHaveLength(1);
    expect(pager.peek).toBe(-1);
  });

  it("follow during a slide ends it and takes the page from the fingers", () => {
    const pager = new Pager({ step: vi.fn() });
    const t = track();
    pager.bind(t.el);
    pager.go(1);
    pager.follow(20);
    expect(t.slides[0].a.cancel).toHaveBeenCalled();
    expect(pager.offset).toBe(-20);
    frame();
    expect(pager.peek).toBe(1);
  });
});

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
import { SWIPE, SwipeGesture, swipeable, type SwipeSignal } from "./swipe";

/** One wheel event: dx, dy and its timestamp. */
type Ev = [number, number, number];

/** A burst of horizontal deltas, one every `step` ms from `t`. */
function burst(dxs: number[], t = 0, step = 8, dy = 0): Ev[] {
  return dxs.map((dx, i) => [dx, dy, t + i * step]);
}

/** The signals a fresh gesture gives for `evs`. */
function run(evs: Ev[], g = new SwipeGesture()): SwipeSignal[] {
  return evs.map(([dx, dy, t]) => g.wheel(dx, dy, t));
}

/** The kinds of `signals`, for compact expectations. */
const kinds = (signals: SwipeSignal[]) => signals.map((s) => s.kind);
/** The commits among `signals`. */
const commits = (signals: SwipeSignal[]) => signals.filter((s) => s.kind === "commit");

/** One deliberate swipe (173 px, momentum still arriving), as the e2e helpers send. */
const SWIPE_DXS = [4, 10, 18, 26, 30, 26, 20, 14, 10, 7, 5, 3];

describe("SwipeGesture", () => {
  it.each([
    { name: "positive delta: next", sign: 1, dir: 1 },
    { name: "negative delta: previous", sign: -1, dir: -1 },
  ])("$name", ({ sign, dir }) => {
    const got = commits(run(burst(SWIPE_DXS.map((dx) => sign * dx))));
    expect(got).toEqual([{ kind: "commit", dir, travel: sign * 88 }]);
  });

  it("tracks the travel, commits once at the threshold, then swallows the rest", () => {
    expect(run(burst([4, 10, 30, 40, 20, 5]))).toEqual([
      { kind: "pending", horizontal: true },
      { kind: "track", travel: 14 },
      { kind: "track", travel: 44 },
      { kind: "commit", dir: 1, travel: 84 },
      { kind: "consumed" },
      { kind: "consumed" },
    ]);
  });

  it("commits on the event that locks the axis when it is past the threshold", () => {
    expect(run([[200, 24, 0]])).toEqual([{ kind: "commit", dir: 1, travel: 200 }]);
  });

  it("below the threshold: no commit, and idle cancels", () => {
    const g = new SwipeGesture();
    const got = run(burst([4, 8, 12, 12, 8, 5, 3]), g);
    expect(commits(got)).toEqual([]);
    expect(got.at(-1)).toEqual({ kind: "track", travel: 52 });
    expect(g.idle()).toEqual({ kind: "cancel" });
  });

  it.each([
    { name: "nothing yet", evs: [] as Ev[] },
    { name: "a pending start", evs: [[2, 0, 0]] as Ev[] },
    { name: "a vertical scroll", evs: burst([0, 0, 0], 0, 8, 20) },
    { name: "a committed swipe", evs: burst(SWIPE_DXS) },
  ])("idle with $name has nothing to settle", ({ evs }) => {
    const g = new SwipeGesture();
    run(evs, g);
    expect(g.idle()).toEqual({ kind: "none" });
  });

  it.each([
    { name: "vertical", ev: [0, 20, 0] as Ev },
    { name: "still pending", ev: [2, 0, 0] as Ev },
  ])("idle still cancels a short swipe left for a new $name gesture", ({ ev: [dx, dy] }) => {
    const g = new SwipeGesture();
    run(burst([10, 30]), g); // tracking at 40 px, last stamp 8
    g.wheel(dx, dy, 8 + 35);
    expect(g.idle()).toEqual({ kind: "cancel" });
    expect(g.idle()).toEqual({ kind: "none" });
  });

  it("a short swipe left for one that commits owes no settle", () => {
    const g = new SwipeGesture();
    run(burst([10, 30]), g);
    expect(commits(run(burst(SWIPE_DXS, 8 + 35), g))).toHaveLength(1);
    expect(g.idle()).toEqual({ kind: "none" });
  });

  it("idle doesn't end the gesture: its next events go on tracking", () => {
    const g = new SwipeGesture();
    run(burst([10, 20]), g);
    expect(g.idle()).toEqual({ kind: "cancel" });
    expect(g.wheel(60, 0, 20)).toEqual({ kind: "commit", dir: 1, travel: 90 });
  });

  it("a long momentum tail commits once, then is consumed", () => {
    const dxs = [20, 60, 110, 140];
    for (let dx = 140; dx >= 1; dx = Math.floor(dx * 0.93)) dxs.push(dx);
    const got = run(burst(dxs, 0, 12));
    expect(commits(got)).toHaveLength(1);
    const after = got.slice(got.findIndex((s) => s.kind === "commit") + 1);
    expect(after.length).toBeGreaterThan(20);
    expect(new Set(kinds(after))).toEqual(new Set(["consumed"]));
  });

  it("a call that comes late but whose timestamp shows a short gap continues the gesture", () => {
    // The main thread was busy (a commit mounting a page): the next call runs 60 ms later, but
    // the event happened 16 ms after the previous one.
    const g = new SwipeGesture();
    run(burst([10, 40, 40]), g);
    expect(g.wheel(30, 0, 16 + 16)).toEqual({ kind: "consumed" });
  });

  it.each([
    { gap: 31, want: 3 },
    { gap: 29, want: 1 },
    { gap: SWIPE.pause, want: 1 },
  ])("3 swipes with $gap ms gaps commit $want time(s)", ({ gap, want }) => {
    const evs: Ev[] = [];
    let t = 0;
    for (let i = 0; i < 3; i++) {
      const b = burst(SWIPE_DXS, t);
      evs.push(...b);
      t = b.at(-1)![2] + gap;
    }
    expect(commits(run(evs))).toHaveLength(want);
  });

  it("a swipe the other way during the momentum is a new gesture", () => {
    const evs = [
      ...burst(SWIPE_DXS),
      ...burst(
        SWIPE_DXS.map((dx) => -dx),
        88 + 31,
      ),
    ];
    expect(commits(run(evs)).map((s) => s.kind === "commit" && s.dir)).toEqual([1, -1]);
  });

  it.each([
    {
      name: "mostly vertical, drifting sideways: scrolls for the whole gesture",
      evs: [[1, 2, 0], ...burst([3, 30, 40, 40], 8, 8, 10)] as Ev[],
      want: ["pending", "scroll", "scroll", "scroll", "scroll"],
    },
    {
      name: "mostly horizontal, drifting vertically: tracks and commits",
      evs: burst([10, 30, 30, 30], 0, 8, 3),
      want: ["track", "track", "track", "commit"],
    },
    {
      name: "vertical later in a horizontal gesture: still tracks",
      evs: [
        [10, 0, 0],
        [0, 40, 8],
        [0, 40, 16],
        [80, 0, 24],
      ] as Ev[],
      want: ["track", "track", "track", "commit"],
    },
    {
      name: "a tie locks vertical",
      evs: [[5, 5, 0]] as Ev[],
      want: ["scroll"],
    },
  ])("axis lock: $name", ({ evs, want }) => {
    expect(kinds(run(evs))).toEqual(want);
  });

  it.each([
    { dx: 3, dy: 1, horizontal: true },
    { dx: 1, dy: 3, horizontal: false },
    { dx: -3, dy: 1, horizontal: true },
    { dx: 2, dy: 2, horizontal: false },
  ])("pending ($dx, $dy) is horizontal: $horizontal", ({ dx, dy, horizontal }) => {
    expect(new SwipeGesture().wheel(dx, dy, 0)).toEqual({ kind: "pending", horizontal });
  });

  it("takes its options", () => {
    const got = run(burst([10, 10, 10]), new SwipeGesture({ threshold: 20 }));
    expect(kinds(got)).toEqual(["track", "commit", "consumed"]);
  });
});

describe("swipeable", () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
  afterEach(() => {
    vi.useRealTimers();
    document.body.replaceChildren();
  });

  /** A <main> with swipeable attached to a pager spy, and `drag` to report a task drag. */
  function setup() {
    const main = document.createElement("main");
    document.body.append(main);
    Object.defineProperty(main, "clientWidth", { value: 400 });
    const pager = { follow: vi.fn(), go: vi.fn(), settle: vi.fn() };
    let drag: (dragging: boolean) => void = () => {};
    const unwatch = vi.fn();
    const drags = (on: (dragging: boolean) => void) => ((drag = on), unwatch);
    const detach = swipeable({ pager, drags })(main) as () => void;
    /** Dispatches a stamped wheel event on `on`; returns whether its default was prevented. */
    const wheel = (dx: number, dy: number, t: number, deltaMode = 0, on: Element = main) => {
      const ev = new WheelEvent("wheel", {
        deltaX: dx,
        deltaY: dy,
        deltaMode,
        bubbles: true,
        cancelable: true,
      });
      Object.defineProperty(ev, "timeStamp", { value: t });
      return !on.dispatchEvent(ev);
    };
    return { main, pager, detach, wheel, drag: (d: boolean) => drag(d), unwatch };
  }

  /** Plays SWIPE_DXS on `on` from `t`; returns how many events had their default prevented. */
  function swipe(w: ReturnType<typeof setup>["wheel"], on?: Element, t = 0) {
    return burst(SWIPE_DXS, t).filter(([dx, dy, t]) => w(dx, dy, t, 0, on)).length;
  }

  it("prevents the default of a horizontal swipe and drives the pager", () => {
    const { pager, wheel } = setup();
    const prevented = burst([4, 10, 30, 40, 20]).map(([dx, dy, t]) => wheel(dx, dy, t));
    expect(prevented).toEqual([true, true, true, true, true]);
    expect(pager.follow.mock.calls).toEqual([[14], [44]]);
    expect(pager.go).toHaveBeenCalledExactlyOnceWith(1, 84);
    expect(pager.settle).not.toHaveBeenCalled();
  });

  it("leaves a vertical gesture alone, its vertical start included", () => {
    const { pager, wheel } = setup();
    const prevented = burst([1, 2, 10, 10], 0, 8, 4).map(([dx, dy, t]) => wheel(dx, dy, t));
    expect(prevented).toEqual([false, false, false, false]);
    expect(pager.follow).not.toHaveBeenCalled();
    expect(pager.go).not.toHaveBeenCalled();
  });

  it("settles a swipe that stops short once the pause has passed", async () => {
    const { pager, wheel } = setup();
    for (const [dx, dy, t] of burst([4, 8, 12, 12])) wheel(dx, dy, t);
    await vi.advanceTimersByTimeAsync(SWIPE.pause - 1);
    expect(pager.settle).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(pager.settle).toHaveBeenCalledOnce();
  });

  it.each([
    { name: "vertical", dx: 0, dy: 20 },
    { name: "still pending", dx: 2, dy: 0 },
  ])(
    "settles a short swipe when a new $name gesture starts before the timer runs",
    async ({ dx, dy }) => {
      const { pager, wheel } = setup();
      for (const [x, y, t] of burst([10, 30])) wheel(x, y, t); // 40 px, last stamp 8
      wheel(dx, dy, 8 + 35);
      expect(pager.settle).not.toHaveBeenCalled();
      await vi.advanceTimersByTimeAsync(SWIPE.pause);
      expect(pager.settle).toHaveBeenCalledOnce();
    },
  );

  it("doesn't settle after a commit", async () => {
    const { pager, wheel } = setup();
    for (const [dx, dy, t] of burst(SWIPE_DXS)) wheel(dx, dy, t);
    await vi.advanceTimersByTimeAsync(100);
    expect(pager.go).toHaveBeenCalledOnce();
    expect(pager.settle).not.toHaveBeenCalled();
  });

  it.each([
    { name: "lines", deltaMode: 1, dx: 1, travel: 16 },
    { name: "pages", deltaMode: 2, dx: 0.1, travel: 40 },
  ])("converts $name to px", ({ deltaMode, dx, travel }) => {
    const { pager, wheel } = setup();
    wheel(dx, 0, 0, deltaMode);
    expect(pager.follow).toHaveBeenCalledExactlyOnceWith(travel);
  });

  it("ignores a swipe during a task drag, and pages again after the drop", () => {
    const { pager, wheel, drag } = setup();
    drag(true);
    expect(swipe(wheel)).toBe(0);
    expect(pager.follow).not.toHaveBeenCalled();
    expect(pager.go).not.toHaveBeenCalled();
    drag(false);
    swipe(wheel, undefined, 1000);
    expect(pager.go).toHaveBeenCalledOnce();
  });

  it("ignores a swipe over a popover", () => {
    const { main, pager, wheel } = setup();
    const dialog = main.appendChild(document.createElement("div"));
    dialog.setAttribute("role", "dialog");
    const inner = dialog.appendChild(document.createElement("button"));
    expect(swipe(wheel, inner)).toBe(0);
    expect(pager.go).not.toHaveBeenCalled();
  });

  it.each([
    { name: "an input", make: () => document.createElement("input") },
    { name: "a textarea", make: () => document.createElement("textarea") },
  ])("ignores a swipe over $name only while it has the focus", ({ make }) => {
    const { main, pager, wheel } = setup();
    const field = main.appendChild(make());
    field.focus();
    expect(swipe(wheel, field)).toBe(0);
    expect(pager.go).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(field);

    field.blur();
    swipe(wheel, field, 1000);
    expect(pager.go).toHaveBeenCalledOnce();
  });

  it("blurs a focused text field elsewhere before it pages", () => {
    const { main, pager, wheel } = setup();
    const field = main.appendChild(document.createElement("input"));
    const header = main.appendChild(document.createElement("header"));
    field.focus();
    const blurred = vi.fn();
    field.addEventListener("blur", () => blurred(pager.go.mock.calls.length));
    swipe(wheel, header);
    expect(blurred).toHaveBeenCalledExactlyOnceWith(0);
    expect(pager.go).toHaveBeenCalledOnce();
    expect(document.activeElement).not.toBe(field);
  });

  it("leaves a focused button alone when it pages", () => {
    const { main, pager, wheel } = setup();
    const button = main.appendChild(document.createElement("button"));
    button.focus();
    swipe(wheel);
    expect(pager.go).toHaveBeenCalledOnce();
    expect(document.activeElement).toBe(button);
  });

  it("stops listening when detached", async () => {
    const { pager, wheel, detach, unwatch } = setup();
    wheel(20, 0, 0);
    detach();
    expect(unwatch).toHaveBeenCalledOnce();
    expect(wheel(100, 0, 8)).toBe(false);
    await vi.advanceTimersByTimeAsync(100);
    expect(pager.go).not.toHaveBeenCalled();
    expect(pager.settle).not.toHaveBeenCalled();
  });
});

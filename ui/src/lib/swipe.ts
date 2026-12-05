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

// Two-finger swipe paging (ADR 0021): a horizontal wheel gesture on App's <main> moves one page
// (a day, a week or a month), the page following the fingers until the threshold. SwipeGesture is
// the pure state machine over wheel deltas and timestamps; swipeable is the attachment that feeds
// it and drives the Pager.

import type { Attachment } from "svelte/attachments";
import { watchDrags } from "./dnd";
import { isTextField } from "./keys";
import type { Pager } from "./pager.svelte";
import type { PageDir } from "./view.svelte";

/** Tuned on a real trackpad in the prototype. */
export const SWIPE = {
  /** Total horizontal travel, in px, that commits a page change. */
  threshold: 80,
  /** Travel, in px, after which the gesture locks to its dominant axis. */
  axisLock: 6,
  /**
   * A gap, in ms between event timestamps, that starts a new gesture (touching the trackpad stops
   * momentum).
   */
  pause: 30,
} as const;

/** A wheel line (deltaMode 1), in px. */
const LINE_PX = 16;

/** A gesture's tuning: SWIPE, or a test's. */
export type SwipeOptions = { threshold: number; axisLock: number; pause: number };

/** What a wheel event (or the idle timer) means to the gesture. */
export type SwipeSignal =
  /** idle() with nothing to settle. */
  | { kind: "none" }
  /** Before the axis locks; horizontal = this event is mostly horizontal. */
  | { kind: "pending"; horizontal: boolean }
  /** A vertical gesture: leave the event alone. */
  | { kind: "scroll" }
  /** Live Σdx (sign = direction; > 0 = next). */
  | { kind: "track"; travel: number }
  /** Crossed the threshold now. */
  | { kind: "commit"; dir: PageDir; travel: number }
  /** The rest of a committed gesture: swallow it. */
  | { kind: "consumed" }
  /** idle() while tracking below the threshold, or after such a swipe was left for a new one. */
  | { kind: "cancel" };

/** A gesture so far: axis not locked yet, vertical, or a swipe below or past the threshold. */
type Phase = "undecided" | "vertical" | "tracking" | "committed";

/** One swipe at a time: undecided, then vertical or tracking, then committed (one page). */
export class SwipeGesture {
  #o: SwipeOptions;
  #phase: Phase = "undecided";
  /** The gesture's travel so far, in px. */
  #dx = 0;
  #dy = 0;
  /** The previous event's timestamp: the first event always starts a gesture. */
  #last = -Infinity;
  /** A swipe was left below the threshold for a new gesture: idle() still owes its settle. */
  #abandoned = false;

  constructor(o?: Partial<SwipeOptions>) {
    this.#o = { ...SWIPE, ...o };
  }

  /**
   * dx, dy in px (dx > 0 = towards the next page; WebKit's deltaX already follows the system
   * scroll direction). t = WheelEvent.timeStamp: a gap > pause since the previous call starts a
   * new gesture.
   */
  wheel(dx: number, dy: number, t: number): SwipeSignal {
    if (t - this.#last > this.#o.pause) {
      // A short swipe whose idle timer hasn't run yet still has to spring back.
      if (this.#phase === "tracking") this.#abandoned = true;
      this.#phase = "undecided";
      this.#dx = 0;
      this.#dy = 0;
    }
    this.#last = t;
    if (this.#phase === "vertical") return { kind: "scroll" };
    if (this.#phase === "committed") return { kind: "consumed" };
    this.#dx += dx;
    this.#dy += dy;
    if (this.#phase === "undecided") {
      const [x, y] = [Math.abs(this.#dx), Math.abs(this.#dy)];
      if (x + y < this.#o.axisLock) {
        return { kind: "pending", horizontal: Math.abs(dx) > Math.abs(dy) };
      }
      this.#phase = x > y ? "tracking" : "vertical";
      if (this.#phase === "vertical") return { kind: "scroll" };
    }
    if (Math.abs(this.#dx) < this.#o.threshold) return { kind: "track", travel: this.#dx };
    this.#phase = "committed";
    this.#abandoned = false; // the page change takes the page to rest
    return { kind: "commit", dir: this.#dx > 0 ? 1 : -1, travel: this.#dx };
  }

  /**
   * Called by the attachment's timer ≥ pause ms after the last tracked event. "cancel" while
   * tracking below the threshold, or when such a swipe was left for a new gesture (vertical or
   * still pending) before the timer ran; else "none". It does not end the gesture: the next
   * wheel() decides by its timestamp, so a late timer (main thread busy) can't split a swipe.
   */
  idle(): SwipeSignal {
    const owed = this.#abandoned || this.#phase === "tracking";
    this.#abandoned = false;
    return owed ? { kind: "cancel" } : { kind: "none" };
  }
}

/** What swipeable drives, and its test seams. */
export type SwipeTarget = {
  pager: Pick<Pager, "follow" | "go" | "settle">;
  /** Test seam; defaults to SWIPE. */
  options?: Partial<SwipeOptions>;
  /** Test seam; defaults to watchDrags (dnd.ts). */
  drags?: (on: (dragging: boolean) => void) => () => void;
};

/**
 * On App's <main>. A wheel event is ignored (default kept, not passed to the gesture) when its
 * target is inside [role="dialog"], or is a text field that is document.activeElement, or while
 * watchDrags reports a drag. preventDefault() for "track" | "commit" | "consumed" and for
 * "pending" when horizontal (AC-10). On "commit", blurs document.activeElement when it is a text
 * field (a ‹ › press does this natively), then calls pager.go(dir, travel). deltaMode 1 (lines)
 * × 16 px; 2 (pages) × the target's width.
 */
export function swipeable(o: SwipeTarget): Attachment<HTMLElement> {
  return (element) => {
    const gesture = new SwipeGesture(o.options);
    const pause = o.options?.pause ?? SWIPE.pause;
    let timer: ReturnType<typeof setTimeout> | undefined;
    /** A swipe that stopped short of the threshold springs back. */
    const idle = () => {
      timer = undefined;
      if (gesture.idle().kind === "cancel") o.pager.settle();
    };
    let dragging = false;
    const unwatch = (o.drags ?? watchDrags)((d) => (dragging = d));
    /** A drag, a popover or a focused field under the pointer keeps the wheel (AC-11–13). */
    const ignored = (target: EventTarget | null) =>
      dragging ||
      (target instanceof Element && target.closest('[role="dialog"]') !== null) ||
      (isTextField(target) && target === document.activeElement);
    const onwheel = (e: WheelEvent) => {
      if (ignored(e.target)) return;
      const scale = e.deltaMode === 1 ? LINE_PX : e.deltaMode === 2 ? element.clientWidth : 1;
      const signal = gesture.wheel(e.deltaX * scale, e.deltaY * scale, e.timeStamp);
      switch (signal.kind) {
        case "pending":
          // A sideways start must not scroll the content before the axis locks (AC-10).
          if (signal.horizontal) e.preventDefault();
          return;
        case "track":
          e.preventDefault();
          o.pager.follow(signal.travel);
          clearTimeout(timer);
          timer = setTimeout(idle, pause);
          return;
        case "commit": {
          e.preventDefault();
          clearTimeout(timer);
          timer = undefined;
          // Ends an edit the way a click on › does: its blur commits it.
          const active = document.activeElement;
          if (active instanceof HTMLElement && isTextField(active)) active.blur();
          o.pager.go(signal.dir, signal.travel);
          return;
        }
        case "consumed":
          e.preventDefault();
          return;
      }
    };
    element.addEventListener("wheel", onwheel, { passive: false });
    return () => {
      clearTimeout(timer);
      unwatch();
      element.removeEventListener("wheel", onwheel);
    };
  };
}

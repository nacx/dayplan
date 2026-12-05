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
  /** idle() while tracking below the threshold. */
  | { kind: "cancel" };

/** One swipe at a time: undecided, then vertical or tracking, then committed (one page). */
export class SwipeGesture {
  #o: SwipeOptions;

  constructor(o?: Partial<SwipeOptions>) {
    this.#o = { ...SWIPE, ...o };
  }

  /**
   * dx, dy in px (dx > 0 = towards the next page; WebKit's deltaX already follows the system
   * scroll direction). t = WheelEvent.timeStamp: a gap > pause since the previous call starts a
   * new gesture.
   */
  wheel(_dx: number, _dy: number, _t: number): SwipeSignal {
    return { kind: "none" };
  }

  /**
   * Called by the attachment's timer ≥ pause ms after the last event. "cancel" while tracking
   * below the threshold, else "none". It does not end the gesture: the next wheel() decides by its
   * timestamp, so a late timer (main thread busy) can't split a swipe.
   */
  idle(): SwipeSignal {
    return { kind: "none" };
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
export function swipeable(_o: SwipeTarget): Attachment<HTMLElement> {
  return () => {};
}

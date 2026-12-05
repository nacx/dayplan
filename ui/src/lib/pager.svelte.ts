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

// Swipe paging (ADR 0021): the page turn shared by a swipe, ←/→ and the ‹ › buttons. A Pager
// steps its view and slides the shown page from where the fingers left it to rest, with the
// neighbouring page beside it (the peek) while it moves. PageTrack renders the peek and binds
// its slide wrapper; swipe.ts drives follow/go/settle from wheel events.

import { cssMs, cssVar } from "./motion";
import type { PageDir } from "./view.svelte";

/** The `--motion` token if it can't be read (it is the token's value): a page change's slide. */
const MOTION_FALLBACK_MS = 160;
/** The `--motion-fast` token if it can't be read (it is the token's value): a swipe springing back. */
const MOTION_FAST_FALLBACK_MS = 120;
/** The `--ease` token if it can't be read (it is the token's value). */
const EASE_FALLBACK = "cubic-bezier(0.2, 0, 0, 1)";

/** What a pager steps. ViewState satisfies it. */
export interface PagerView {
  step(dir: PageDir): void;
}

export class Pager {
  /** The slide wrapper's translateX, in px (negative = moved towards the next page); 0 at rest. */
  offset = $state(0);
  /**
   * Which neighbouring page is rendered beside the live one; null at rest and always under
   * reduced motion.
   */
  peek = $state<PageDir | null>(null);

  #view: PagerView;
  /** The bound track's slide wrapper, if a view with a track is mounted. */
  #track: HTMLElement | null = null;
  /** The slide running on the track, if any. */
  #slide: Animation | null = null;
  /** The frame that will show a followed peek, if one is pending, and its side. */
  #peekFrame = 0;
  #peekSide: PageDir | null = null;

  constructor(view: PagerView) {
    this.#view = view;
  }

  /**
   * PageTrack calls this on mount with its slide wrapper (the WAAPI target; the slide distance is
   * the wrapper's width plus the 2 × --space-1 bleed). Returns the unbind function, which finishes
   * any running slide and resets offset = 0 and peek = null (a view switch mid-slide never leaves a
   * stale peek). With no bound track (before the first mount, between views), go() only steps and
   * follow()/settle() do nothing.
   */
  bind(track: HTMLElement): () => void {
    this.#track = track;
    return () => {
      // A newer track (the next view's) may have bound already; it stays bound.
      if (this.#track === track) this.#track = null;
      this.#rest();
    };
  }

  /**
   * The page follows the fingers: offset = -travel now, and peek = sign(travel) from the next
   * frame. A no-op when cssMs("--motion") is 0.
   */
  follow(travel: number): void {
    if (!this.#track || cssMs("--motion", MOTION_FALLBACK_MS) <= 0) return;
    // The fingers take the page from wherever a slide has it: the slide ends at once.
    if (this.#slide) this.#rest();
    this.offset = -travel;
    this.#peekTo(travel > 0 ? 1 : travel < 0 ? -1 : null);
  }

  /**
   * Changes page now: view.step(dir), then slides from where the page is (travel px, default 0)
   * to rest over --motion/--ease, with the old page as peek = -dir; at the end peek = null. A
   * slide still running finishes at once first (never wait). When --motion is 0: step only (no
   * peek, no animation).
   */
  go(dir: PageDir, travel = 0): void {
    this.#rest();
    this.#view.step(dir);
    const track = this.#track;
    const duration = cssMs("--motion", MOTION_FALLBACK_MS);
    if (!track || duration <= 0) return;
    // The old page is now the peek, one slide distance on the side it leaves towards. The wrapper
    // starts that far the other way, less the travel the fingers already moved it, so the old
    // page stays where it was on screen, and slides to rest.
    this.peek = -dir as PageDir;
    this.#play(track, dir * (distance(track) - Math.abs(travel)), duration);
  }

  /** A swipe stopped before the threshold: slides back to 0 over --motion-fast, then peek = null. */
  settle(): void {
    // Nothing followed the fingers, or a page change's slide already takes the page to rest.
    const track = this.#track;
    if (!track || this.#slide || (this.offset === 0 && this.peek === null)) return;
    const duration = cssMs("--motion-fast", MOTION_FAST_FALLBACK_MS);
    if (duration <= 0) this.#rest();
    else this.#play(track, this.offset, duration);
  }

  /**
   * Slides the track from translateX(`from`) px to rest over `duration` ms (transform only), then
   * clears the peek. The offset is at rest from the start: the animation holds the page until it
   * ends.
   */
  #play(track: HTMLElement, from: number, duration: number): void {
    this.offset = 0;
    const slide = track.animate(
      [{ transform: `translateX(${from}px)` }, { transform: "translateX(0px)" }],
      { duration, easing: cssVar("--ease", EASE_FALLBACK) },
    );
    this.#slide = slide;
    slide.onfinish = () => {
      if (this.#slide === slide) this.#rest();
    };
  }

  /**
   * Shows the peek on `side` from the next frame (null drops it now). The first frame of a swipe
   * only moves the page, so it stays within one frame; a busy neighbouring page (a full month)
   * mounts in the frame after, while it is still only a few px into view (swipe-perf budget).
   */
  #peekTo(side: PageDir | null): void {
    if (side === (this.#peekFrame ? this.#peekSide : this.peek)) return;
    this.#unpeek();
    if (side === null) return;
    this.#peekSide = side;
    this.#peekFrame = requestAnimationFrame(() => {
      this.#peekFrame = 0;
      this.peek = side;
    });
  }

  /** Drops the peek now, and any that a frame was going to show. */
  #unpeek(): void {
    if (this.#peekFrame) cancelAnimationFrame(this.#peekFrame);
    this.#peekFrame = 0;
    this.peek = null;
  }

  /** Ends a running slide at once and puts the page at rest: no offset, no peek. */
  #rest(): void {
    const slide = this.#slide;
    this.#slide = null;
    slide?.cancel();
    this.offset = 0;
    this.#unpeek();
  }
}

/** How far a page slides: the track's width plus its --space-1 bleed on each side. */
function distance(track: HTMLElement): number {
  const bleed = parseFloat(getComputedStyle(track).getPropertyValue("--space-1")) || 0;
  return track.offsetWidth + 2 * bleed;
}

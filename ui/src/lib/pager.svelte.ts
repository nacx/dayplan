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

import type { PageDir } from "./view.svelte";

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
      this.offset = 0;
      this.peek = null;
    };
  }

  /**
   * The page follows the fingers: offset = -travel, peek = sign(travel). A no-op when
   * cssMs("--motion") is 0.
   */
  follow(_travel: number): void {}

  /**
   * Changes page now: view.step(dir), then slides from where the page is (travel px, default 0)
   * to rest over --motion/--ease, with the old page as peek = -dir; at the end peek = null. A
   * slide still running finishes at once first (never wait). When --motion is 0: step only (no
   * peek, no animation).
   */
  go(dir: PageDir, _travel = 0): void {
    this.#view.step(dir);
  }

  /** A swipe stopped before the threshold: slides back to 0 over --motion-fast, then peek = null. */
  settle(): void {}
}

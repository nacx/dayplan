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

// FLIP for keyed rows: record where each row is (First), let the DOM update (Last), then slide
// each row that moved from its old place to its new one (Invert, Play). The slide is a Web
// Animation on `transform` only, timed by the `--motion` and `--ease` tokens; under reduced
// motion `--motion` is 0 and rows jump. Web Animations, not Svelte's `animate:`, because the rows
// are components (with an optional line between them) and the order also changes on undo and
// remote moves; they also run on the document timeline, which the e2e fake clock leaves alone.

import { cssMs, cssVar } from "./motion";

/** The `--motion` token if it can't be read (it is the token's value). */
const MOTION_FALLBACK_MS = 160;
/** The `--ease` token if it can't be read (it is the token's value). */
const EASE_FALLBACK = "cubic-bezier(0.2, 0, 0, 1)";

/** The rows of `list`: its elements with a `data-id`, by ID. */
function rows(list: HTMLElement): Map<string, HTMLElement> {
  const byId = new Map<string, HTMLElement>();
  for (const el of list.querySelectorAll<HTMLElement>("[data-id]")) {
    if (el.dataset.id) byId.set(el.dataset.id, el);
  }
  return byId;
}

/**
 * Records row rects (by [data-id]) before a DOM update and animates rows whose order changed.
 * Call `before()` while the DOM still shows the old order and `play()` once it shows the new one;
 * a row whose ID is `still` is left where it lands (it was dropped there: its drag preview
 * already showed the way). A slide that is still running when the order changes again starts
 * the next one from where the row is on screen.
 */
export function createFlip(list: () => HTMLElement | undefined): {
  before(): void;
  play(still?: string | null): void;
} {
  /** Where each row was on screen at `before()`, by ID. */
  let first = new Map<string, DOMRect>();
  /** The running slides, so a new order starts from where the rows are now. */
  const running = new Map<HTMLElement, Animation>();

  return {
    before() {
      first = new Map();
      const el = list();
      if (!el || cssMs("--motion", MOTION_FALLBACK_MS) <= 0) return;
      for (const [id, row] of rows(el)) first.set(id, row.getBoundingClientRect());
    },

    play(still = null) {
      const was = first;
      first = new Map();
      const el = list();
      if (!el || was.size === 0) return;
      const duration = cssMs("--motion", MOTION_FALLBACK_MS);
      if (duration <= 0) return;
      const easing = cssVar("--ease", EASE_FALLBACK);
      // Stop every slide first, then measure, so the rows' places are their layout ones.
      for (const a of running.values()) a.cancel();
      running.clear();
      const moves: [HTMLElement, number, number][] = [];
      for (const [id, row] of rows(el)) {
        const from = was.get(id);
        if (!from || id === still) continue;
        const to = row.getBoundingClientRect();
        const dx = from.left - to.left;
        const dy = from.top - to.top;
        if (dx !== 0 || dy !== 0) moves.push([row, dx, dy]);
      }
      for (const [row, dx, dy] of moves) {
        const a = row.animate(
          [{ transform: `translate(${dx}px, ${dy}px)` }, { transform: "none" }],
          { duration, easing },
        );
        running.set(row, a);
        a.onfinish = a.oncancel = () => {
          if (running.get(row) === a) running.delete(row);
        };
      }
    },
  };
}

/**
 * Whether the rows kept from `prev` to `next` (by ID) are in another order: a reorder, as opposed
 * to rows only coming or going.
 */
export function reordered(prev: readonly string[], next: readonly string[]): boolean {
  const kept = new Set(next);
  const was = prev.filter((id) => kept.has(id));
  const old = new Set(prev);
  const now = next.filter((id) => old.has(id));
  return was.some((id, i) => id !== now[i]);
}

/**
 * Whether a row kept from `prev` to `next` moved: `prev` and `next` are "<dayKey>|<id>" in grid
 * order. True when a kept ID changed day, or the kept IDs changed order.
 */
export function relocated(prev: readonly string[], next: readonly string[]): boolean {
  /** "<dayKey>|<id>" as [id, dayKey]. */
  const split = (k: string): [string, string] => {
    const i = k.indexOf("|");
    return [k.slice(i + 1), k.slice(0, i)];
  };
  const was = new Map(prev.map(split));
  const now = next.map(split);
  if (now.some(([id, day]) => was.has(id) && was.get(id) !== day)) return true;
  return reordered(
    [...was.keys()],
    now.map(([id]) => id),
  );
}

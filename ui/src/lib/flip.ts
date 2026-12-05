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

/** Where a row was on screen: its rect, and how far its content (if any) was from its left edge. */
type Place = { rect: DOMRect; inset: number | null };

/**
 * Records row rects (by [data-id]) before a DOM update and animates rows whose order changed.
 * Call `before()` while the DOM still shows the old order and `play()` once it shows the new one;
 * rows whose IDs are in `still` are left where they land (they were dropped there: their drag
 * preview already showed the way). A slide that is still running when the order changes again starts
 * the next one from where the row is on screen. With `content`, a selector for a row's content,
 * content that moved sideways within its row (an indent or outdent in place) also slides there.
 */
export function createFlip(
  list: () => HTMLElement | undefined,
  content?: string,
): {
  before(): void;
  play(still?: readonly string[]): void;
} {
  /** Where each row was on screen at `before()`, by ID. */
  let first = new Map<string, Place>();
  /** The running slides, so a new order starts from where the rows are now. */
  const running = new Map<HTMLElement, Animation>();

  return {
    before() {
      first = new Map();
      const el = list();
      if (!el || cssMs("--motion", MOTION_FALLBACK_MS) <= 0) return;
      for (const [id, row] of rows(el)) first.set(id, place(row));
    },

    play(still = []) {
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
        if (!from || still.includes(id)) continue;
        const to = place(row);
        const dx = from.rect.left - to.rect.left;
        const dy = from.rect.top - to.rect.top;
        if (dx !== 0 || dy !== 0) moves.push([row, dx, dy]);
        // The content slides sideways within the row from where it was (the row's own slide
        // carries it along).
        const inner = content ? row.querySelector<HTMLElement>(content) : null;
        if (inner && from.inset !== null && to.inset !== null && from.inset !== to.inset) {
          moves.push([inner, from.inset - to.inset, 0]);
        }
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

  /** Where `row` is now, and its content's offset from its left edge. */
  function place(row: HTMLElement): Place {
    const rect = row.getBoundingClientRect();
    const inner = content ? row.querySelector<HTMLElement>(content) : null;
    return { rect, inset: inner ? inner.getBoundingClientRect().left - rect.left : null };
  }
}

/** A row as last shown: its ID, or its ID and its depth in a tree of rows (0 = top level). */
export type Shown = string | { id: string; depth: number };

/**
 * Whether the rows kept from `prev` to `next` (by ID) are in another order, or a kept row changed
 * depth (indented or outdented in place): a reorder, as opposed to rows only coming or going.
 */
export function reordered(prev: readonly Shown[], next: readonly Shown[]): boolean {
  const depths = new Map(next.map((s) => [idOf(s), depthOf(s)]));
  const was = prev.filter((s) => depths.has(idOf(s)));
  const old = new Set(prev.map(idOf));
  const now = next.filter((s) => old.has(idOf(s)));
  return was.some((s, i) => idOf(s) !== idOf(now[i]) || depthOf(s) !== depths.get(idOf(s)));
}

function idOf(s: Shown): string {
  return typeof s === "string" ? s : s.id;
}

function depthOf(s: Shown): number {
  return typeof s === "string" ? 0 : s.depth;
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

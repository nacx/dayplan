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

// Where an anchored popover goes: below its anchor, flipped above it when there isn't room below
// (and there is above), and otherwise moved up until it fits, so it is never out of reach. It
// lines up with the anchor's left edge, or its right edge for an anchor at the window's right
// (the shortcuts ? in the corner). It is always inside the viewport: a popover taller than the window is capped at its height (and
// scrolls; see Popover), at the top.

/** The space between the anchor and the popover, and between the popover and the window edge. */
export const POPOVER_GAP = 6;

/** A rectangle in viewport coordinates (a DOMRect fits). */
export type Rect = { top: number; bottom: number; left: number; right: number };

/** Which of the anchor's edges the popover lines up with: its left (start) or its right (end). */
export type Align = "start" | "end";

/** The popover's top-left corner, in viewport coordinates, for `position: fixed`. */
export function placePopover(
  anchor: Rect,
  size: { width: number; height: number },
  viewport: { width: number; height: number },
  align: Align = "start",
): { top: number; left: number } {
  const below = anchor.bottom + POPOVER_GAP;
  const above = anchor.top - POPOVER_GAP - size.height;
  const maxTop = viewport.height - POPOVER_GAP - size.height;
  const side = below <= maxTop || above < POPOVER_GAP ? below : above;
  // Room on neither side (or the anchor scrolled out): as close as fits, over the anchor if it
  // must, and never above the window's top.
  const top = Math.max(POPOVER_GAP, Math.min(side, maxTop));
  const maxLeft = viewport.width - POPOVER_GAP - size.width;
  const want = align === "end" ? anchor.right - size.width : anchor.left;
  const left = Math.max(POPOVER_GAP, Math.min(want, maxLeft));
  return { top, left };
}

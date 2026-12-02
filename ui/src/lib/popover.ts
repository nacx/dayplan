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
// (and there is above), and kept inside the viewport.

/** The space between the anchor and the popover, and between the popover and the window edge. */
export const POPOVER_GAP = 6;

/** A rectangle in viewport coordinates (a DOMRect fits). */
export type Rect = { top: number; bottom: number; left: number };

/** The popover's top-left corner, in viewport coordinates, for `position: fixed`. */
export function placePopover(
  anchor: Rect,
  size: { width: number; height: number },
  viewport: { width: number; height: number },
): { top: number; left: number } {
  const below = anchor.bottom + POPOVER_GAP;
  const above = anchor.top - POPOVER_GAP - size.height;
  const fitsBelow = below + size.height <= viewport.height - POPOVER_GAP;
  const top = fitsBelow || above < POPOVER_GAP ? below : above;
  const maxLeft = viewport.width - POPOVER_GAP - size.width;
  const left = Math.max(POPOVER_GAP, Math.min(anchor.left, maxLeft));
  return { top, left };
}

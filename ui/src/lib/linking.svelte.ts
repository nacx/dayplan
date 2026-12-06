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

// The link popover's open state (spec link-ui): which task a view's popover is on and the row it
// hangs from. Each view (TaskList, CalendarGrid) owns one; `l` opens it, the row's link glyph
// toggles it.

/** The task a view's link popover is open on, and the row it's anchored to. */
export interface LinkTarget {
  id: string;
  anchor: HTMLElement;
}

/** The attribute that marks a row's link glyph (TaskRow sets it, `isLinkToggle` matches it). */
export const LINK_TOGGLE = "data-link-toggle";

/** Whether `target` is the link glyph inside `anchor` (that row's own toggle). */
export function isLinkToggle(target: Node, anchor: HTMLElement): boolean {
  if (!(target instanceof Element)) return false;
  const toggle = target.closest(`[${LINK_TOGGLE}]`);
  return !!toggle && anchor.contains(toggle);
}

/** One per view (TaskList, CalendarGrid). Holds no store and no task data. */
export class Linking {
  /** The popover's task and anchor; null while it's closed. */
  current = $state<LinkTarget | null>(null);

  /** Opens (or moves) the popover onto task `id`, anchored to `anchor`. */
  open(id: string, anchor: HTMLElement): void {
    this.current = { id, anchor };
  }

  /** The glyph's click: closes the popover if it's open on `id`, else opens it there. */
  toggle(id: string, anchor: HTMLElement): void {
    if (this.current?.id === id) this.close();
    else this.open(id, anchor);
  }

  /** Closes the popover. */
  close(): void {
    this.current = null;
  }
}

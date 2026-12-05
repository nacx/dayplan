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

// The first frame of a long list (calendar-views AC-6): a view switch must be on screen within
// 50 ms with 1,000 tasks, and today's carried-over pile can be hundreds of rows, each a handful
// of buttons and glyphs. A list (or a calendar cell) mounts with its first FIRST_ROWS rows, more
// than a tall window shows, and renders the rest once that first frame is painted: the switch
// costs a screenful, not the whole day. The list starts over when it turns to another day, so a
// page turn onto the pile costs the same (swipe-navigation, ADR 0021).

/** Rows a list renders in its first frame: more than fit in a tall window. */
export const FIRST_ROWS = 60;

export class Reveal {
  /** The first frame is painted: every row renders. */
  #all = $state(false);

  /**
   * Renders the first rows now, and every row from the frame after the next one (the next one
   * paints the first rows). Call it when the list mounts or shows another day; it returns the
   * cleanup that cancels it.
   */
  start(): () => void {
    this.#all = false;
    let frame = requestAnimationFrame(() => {
      frame = requestAnimationFrame(() => (this.#all = true));
    });
    return () => cancelAnimationFrame(frame);
  }

  /** The rows to render now: the first FIRST_ROWS of `rows` until the first frame is painted. */
  rows = <T>(rows: T[]): T[] =>
    this.#all || rows.length <= FIRST_ROWS ? rows : rows.slice(0, FIRST_ROWS);
}

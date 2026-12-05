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

// A guard for a WebKit drag bug that breaks pragmatic-drag-and-drop (ADR 0007). Imported first in
// main.ts: it has to listen before pragmatic does.
//
// When a drag ends with no accepted drop (cancelled, released outside any target, or refused by
// canDrop), WebKit never sends the last entered element its "dragleave". It sends it at the start
// of the *next* drag instead, to an element that drag never entered. Safari's "dragleave" always
// has a null relatedTarget, so pragmatic counts enters and leaves to tell when a drag leaves the
// window (@atlaskit/pragmatic-drag-and-drop/dist/esm/util/changing-window/count-events-for-safari.js).
// The stale leave puts that count one behind, so every later enter/leave pair of the drag reads as
// "leaving the window": the drop targets are cleared and the drop does nothing.
//
// The guard keeps the elements a drag started in this window has entered, and stops any
// "dragleave" for an element it hasn't, before any other listener sees it. A spec-compliant browser
// never sends one, so the guard is safe everywhere.

/**
 * Stops stale "dragleave" events on `root` (the window): during a drag that started under `root`,
 * a leave for an element the drag never entered. Listens in the capture phase, so it runs before
 * the listeners added after it. Returns the cleanup.
 */
export function guardStaleDragLeave(root: EventTarget): () => void {
  /** The elements entered since the drag started; null when no drag started here is on. */
  let entered: WeakSet<EventTarget> | null = null;
  const on: [string, (e: Event) => void][] = [
    ["dragstart", () => (entered = new WeakSet())],
    ["dragenter", (e) => e.target && entered?.add(e.target)],
    [
      "dragleave",
      (e) => {
        if (entered && e.target && !entered.has(e.target)) e.stopImmediatePropagation();
      },
    ],
    ["drop", () => (entered = null)],
    ["dragend", () => (entered = null)],
  ];
  for (const [type, listener] of on) root.addEventListener(type, listener, true);
  return () => {
    for (const [type, listener] of on) root.removeEventListener(type, listener, true);
  };
}

if (typeof window !== "undefined") guardStaleDragLeave(window);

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

import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { guardStaleDragLeave } from "./dragfix";

describe("guardStaleDragLeave", () => {
  // A detached tree stands in for the window, so the guard installed on the real one stays out.
  let root: HTMLElement;
  let a: HTMLElement;
  let b: HTMLElement;
  let leaves: EventTarget[];
  let cleanup: () => void;

  const fire = (el: HTMLElement, type: string) =>
    el.dispatchEvent(new Event(type, { bubbles: true }));

  beforeEach(() => {
    root = document.createElement("div");
    a = root.appendChild(document.createElement("div"));
    b = root.appendChild(document.createElement("div"));
    cleanup = guardStaleDragLeave(root);
    leaves = [];
    // Added after the guard, as pragmatic's listeners are.
    root.addEventListener("dragleave", (e) => leaves.push(e.target!), true);
  });
  afterEach(() => cleanup());

  it("passes the leaves of elements the drag entered", () => {
    fire(a, "dragstart");
    fire(a, "dragenter");
    fire(b, "dragenter");
    fire(a, "dragleave");
    fire(b, "dragleave");
    expect(leaves).toEqual([a, b]);
  });

  it("stops a leave left over from a drag that ended with no drop", () => {
    // The first drag ends over b with no "dragleave" for it (cancelled or refused).
    fire(a, "dragstart");
    fire(a, "dragenter");
    fire(b, "dragenter");
    fire(a, "dragleave");
    fire(a, "dragend");
    // The next drag starts with WebKit's stale leave for b.
    fire(a, "dragstart");
    fire(a, "dragenter");
    fire(b, "dragleave");
    expect(leaves).toEqual([a]);
    fire(b, "dragenter");
    fire(a, "dragleave");
    fire(b, "dragleave");
    expect(leaves).toEqual([a, a, b]);
  });

  it("leaves drags that didn't start here alone", () => {
    // An external drag (a file) has no "dragstart" in this window.
    fire(b, "dragleave");
    fire(a, "dragstart");
    fire(a, "drop");
    fire(b, "dragleave");
    expect(leaves).toEqual([b, b]);
  });

  it("stops listening after the cleanup", () => {
    cleanup();
    fire(a, "dragstart");
    fire(b, "dragleave");
    expect(leaves).toEqual([b]);
  });
});

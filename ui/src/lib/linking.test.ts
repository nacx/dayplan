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

import { describe, expect, it } from "vitest";
import { isLinkToggle, LINK_TOGGLE, Linking, type LinkTarget } from "./linking.svelte";

describe("Linking", () => {
  const a = document.createElement("li");
  const b = document.createElement("li");

  it.each<[string, (l: Linking) => void, LinkTarget | null]>([
    ["open sets the current task", (l) => l.open("x", a), { id: "x", anchor: a }],
    [
      "open moves it to another task",
      (l) => (l.open("x", a), l.open("y", b)),
      { id: "y", anchor: b },
    ],
    ["toggle opens it when closed", (l) => l.toggle("x", a), { id: "x", anchor: a }],
    ["toggle on the open task closes it", (l) => (l.open("x", a), l.toggle("x", a)), null],
    [
      "toggle on another task moves it",
      (l) => (l.open("x", a), l.toggle("y", b)),
      { id: "y", anchor: b },
    ],
    ["close clears it", (l) => (l.open("x", a), l.close()), null],
  ])("%s", (_, act, want) => {
    const linking = new Linking();
    expect(linking.current).toBeNull();
    act(linking);
    expect(linking.current).toEqual(want);
  });
});

describe("isLinkToggle", () => {
  /** A row with a title and a link glyph (an SVG in a button marked LINK_TOGGLE), like TaskRow. */
  function row(): HTMLElement {
    const li = document.createElement("li");
    li.innerHTML = `<span class="title">Task</span><button ${LINK_TOGGLE}><svg><path /></svg></button>`;
    return li;
  }
  const anchor = row();
  const other = row();

  it.each<[string, Node, boolean]>([
    ["the anchor's glyph", anchor.querySelector("button")!, true],
    ["the glyph's SVG", anchor.querySelector("svg")!, true],
    ["the glyph's SVG path", anchor.querySelector("path")!, true],
    ["the anchor's title", anchor.querySelector(".title")!, false],
    ["the anchor itself", anchor, false],
    ["the glyph of another row", other.querySelector("button")!, false],
    ["a non-Element node", anchor.querySelector(".title")!.firstChild!, false],
  ])("%s → %s", (_, target, want) => {
    expect(isLinkToggle(target, anchor)).toBe(want);
  });
});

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

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createFlip, relocated, reordered } from "./flip";

/** A list of rows whose rects follow their DOM order (each row 30px high), with `animate` stubbed. */
function setup(...ids: string[]) {
  const list = document.createElement("ul");
  const animate = vi.fn();
  for (const id of ids) {
    const li = document.createElement("li");
    li.dataset.id = id;
    li.getBoundingClientRect = () => {
      const top = [...list.children].indexOf(li) * 30;
      return { left: 0, top, right: 300, bottom: top + 30, width: 300, height: 30 } as DOMRect;
    };
    li.animate = (keyframes, options) => {
      const a = { cancel: vi.fn(), onfinish: null, oncancel: null } as unknown as Animation;
      animate(li.dataset.id, keyframes, options, a);
      return a;
    };
    list.append(li);
  }
  /** Puts the rows in the order `order`. */
  const show = (...order: string[]) =>
    list.append(...order.map((id) => list.querySelector(`[data-id="${id}"]`)!));
  return { list, animate, show, flip: createFlip(() => list) };
}

describe("createFlip", () => {
  const root = document.documentElement;
  beforeEach(() => {
    root.style.setProperty("--motion", "160ms");
    root.style.setProperty("--ease", "cubic-bezier(0.2, 0, 0, 1)");
  });
  afterEach(() => {
    root.style.removeProperty("--motion");
    root.style.removeProperty("--ease");
  });

  it("slides the rows that moved from their old places, on transform only", () => {
    const { animate, show, flip } = setup("a", "b", "c");
    flip.before();
    show("b", "a", "c");
    flip.play();
    expect(animate).toHaveBeenCalledTimes(2);
    expect(animate).toHaveBeenCalledWith(
      "b",
      [{ transform: "translate(0px, 30px)" }, { transform: "none" }],
      { duration: 160, easing: "cubic-bezier(0.2, 0, 0, 1)" },
      expect.anything(),
    );
    expect(animate).toHaveBeenCalledWith(
      "a",
      [{ transform: "translate(0px, -30px)" }, { transform: "none" }],
      expect.anything(),
      expect.anything(),
    );
  });

  it("leaves the dropped row where it lands", () => {
    const { animate, show, flip } = setup("a", "b", "c");
    flip.before();
    show("c", "a", "b");
    flip.play(["c"]);
    expect(animate.mock.calls.map((c) => c[0])).toEqual(["a", "b"]);
  });

  it("doesn't animate new rows or without a recorded order", () => {
    const { list, animate, show, flip } = setup("a", "b");
    flip.play();
    const c = document.createElement("li");
    c.dataset.id = "c";
    c.getBoundingClientRect = () => ({ left: 0, top: 0 }) as DOMRect;
    c.animate = vi.fn();
    flip.before();
    list.prepend(c);
    show("c", "a", "b");
    flip.play();
    expect(c.animate).not.toHaveBeenCalled();
    expect(animate.mock.calls.map((x) => x[0])).toEqual(["a", "b"]);
  });

  it("cancels running slides before the next order", () => {
    const { animate, show, flip } = setup("a", "b");
    flip.before();
    show("b", "a");
    flip.play();
    const first = animate.mock.calls.map((c) => c[3] as Animation);
    flip.before();
    show("a", "b");
    flip.play();
    for (const a of first) expect(a.cancel).toHaveBeenCalled();
  });

  it("slides a row's content sideways when it moved within the row", () => {
    const { list, animate, show } = setup("a", "b");
    const flip = createFlip(() => list, ".line");
    // b's content starts at its left edge, then indents by 27px (a nest in place).
    let inset = 0;
    const line = document.createElement("div");
    line.className = "line";
    line.getBoundingClientRect = () => ({ left: inset }) as DOMRect;
    line.animate = (keyframes, options) => {
      animate("b .line", keyframes, options);
      return { cancel: vi.fn() } as unknown as Animation;
    };
    list.querySelector('[data-id="b"]')!.append(line);
    flip.before();
    inset = 27;
    show("a", "b");
    flip.play();
    expect(animate).toHaveBeenCalledTimes(1);
    expect(animate).toHaveBeenCalledWith(
      "b .line",
      [{ transform: "translate(-27px, 0px)" }, { transform: "none" }],
      { duration: 160, easing: "cubic-bezier(0.2, 0, 0, 1)" },
    );
  });

  it("leaves content alone without a content selector", () => {
    const { list, animate, show, flip } = setup("a", "b");
    let inset = 0;
    const line = document.createElement("div");
    line.className = "line";
    line.getBoundingClientRect = () => ({ left: inset }) as DOMRect;
    line.animate = vi.fn();
    list.querySelector('[data-id="b"]')!.append(line);
    flip.before();
    inset = 27;
    show("a", "b");
    flip.play();
    expect(line.animate).not.toHaveBeenCalled();
    expect(animate).not.toHaveBeenCalled();
  });

  it("jumps under reduced motion (--motion is 0)", () => {
    root.style.setProperty("--motion", "0ms");
    const { animate, show, flip } = setup("a", "b");
    flip.before();
    show("b", "a");
    flip.play();
    expect(animate).not.toHaveBeenCalled();
  });
});

describe("reordered", () => {
  it.each([
    [["a", "b", "c"], ["a", "b", "c"], false],
    [["a", "b", "c"], ["b", "a", "c"], true],
    [["a", "b"], ["a", "x", "b"], false],
    [["a", "x", "b"], ["a", "b"], false],
    [["a", "b", "c"], ["c", "a"], true],
    [[], ["a", "b"], false],
  ])("%j → %j: %s", (prev, next, want) => {
    expect(reordered(prev, next)).toBe(want);
  });

  it.each([
    [[r("a", 0), r("b", 0)], [r("a", 0), r("b", 1)], true],
    [[r("a", 0), r("b", 1)], [r("a", 0), r("b", 0)], true],
    [[r("a", 0), r("b", 1)], [r("a", 0), r("b", 1), r("c", 1)], false],
    [[r("a", 0), r("b", 1)], [r("b", 1)], false],
    [[r("a", 0), r("b", 1)], [r("b", 1), r("a", 0)], true],
  ])("%j → %j (with depths): %s", (prev, next, want) => {
    expect(reordered(prev, next)).toBe(want);
  });
});

describe("relocated", () => {
  it.each([
    [["d1|a", "d1|b", "d2|c"], ["d1|a", "d1|b", "d2|c"], false],
    [["d1|a", "d1|b", "d2|c"], ["d1|a", "d2|b", "d2|c"], true],
    [["d1|a", "d1|b", "d2|c"], ["d1|a", "d2|c", "d2|b"], true],
    [["d1|a", "d1|b"], ["d1|b", "d1|a"], true],
    [["d1|a", "d1|b"], ["d1|a", "d1|x", "d1|b"], false],
    [["d1|a", "d1|b"], ["d1|a"], false],
    [["d1|a"], ["d9|z"], false],
    [[], ["d1|a"], false],
  ])("%j → %j: %s", (prev, next, want) => {
    expect(relocated(prev, next)).toBe(want);
  });
});

/** A shown row with a depth. */
function r(id: string, depth: number) {
  return { id, depth };
}

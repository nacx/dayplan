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

import { afterEach, describe, expect, it } from "vitest";
import { focusEnd, focusOnMount } from "./focus";

describe("focusEnd", () => {
  afterEach(() => document.body.replaceChildren());

  function field(value: string): HTMLInputElement {
    const el = document.createElement("input");
    el.value = value;
    document.body.append(el);
    return el;
  }

  it("focuses the field with the caret after what is typed", () => {
    const el = field("draft");
    el.setSelectionRange(0, 0);
    focusEnd(el);
    expect(document.activeElement).toBe(el);
    expect([el.selectionStart, el.selectionEnd]).toEqual([5, 5]);
  });

  it("focuses an empty field", () => {
    const el = field("");
    focusEnd(el);
    expect(document.activeElement).toBe(el);
    expect(el.selectionStart).toBe(0);
  });

  it("is what focusOnMount does", () => {
    const el = field("abc");
    focusOnMount(el);
    expect(document.activeElement).toBe(el);
    expect(el.selectionStart).toBe(3);
  });
});

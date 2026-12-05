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

import { describe, expect, it, vi } from "vitest";
import { Pager } from "./pager.svelte";

describe("Pager", () => {
  it.each([-1, 1] as const)("go(%d) with no bound track steps the view", (dir) => {
    const view = { step: vi.fn() };
    new Pager(view).go(dir);
    expect(view.step).toHaveBeenCalledExactlyOnceWith(dir);
  });

  it("go steps the view with a bound track too", () => {
    const view = { step: vi.fn() };
    const pager = new Pager(view);
    pager.bind(document.createElement("div"));
    pager.go(1);
    expect(view.step).toHaveBeenCalledExactlyOnceWith(1);
  });

  it("unbind puts the page back at rest", () => {
    const pager = new Pager({ step: vi.fn() });
    const unbind = pager.bind(document.createElement("div"));
    pager.offset = -40;
    pager.peek = 1;
    unbind();
    expect(pager.offset).toBe(0);
    expect(pager.peek).toBeNull();
  });
});

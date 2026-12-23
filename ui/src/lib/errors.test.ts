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
import { catchUncaught, errors } from "./errors.svelte";

describe("catchUncaught", () => {
  const target = new EventTarget() as unknown as Window;
  catchUncaught(target);

  beforeEach(() => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.reject(new Error("offline"))),
    );
    errors.clear();
  });
  afterEach(() => vi.unstubAllGlobals());

  const fire = (init: ErrorEventInit): ErrorEvent => {
    const e = new ErrorEvent("error", { cancelable: true, ...init });
    target.dispatchEvent(e);
    return e;
  };

  it("reports an uncaught error", () => {
    const e = fire({ message: "boom", error: new Error("boom") });
    expect(errors.list.map((x) => x.message)).toEqual(["boom"]);
    expect(e.defaultPrevented).toBe(false);
  });

  it("keeps WebKit's resize observer loop notice out of the errors", () => {
    const e = fire({ message: "ResizeObserver loop completed with undelivered notifications." });
    expect(errors.list).toEqual([]);
    expect(e.defaultPrevented).toBe(true);
    expect(fetch).not.toHaveBeenCalled();
  });

  it("still reports a thrown error whose message mentions a resize observer", () => {
    fire({ message: "ResizeObserver loop", error: new Error("ResizeObserver loop") });
    expect(errors.list.map((x) => x.message)).toEqual(["ResizeObserver loop"]);
  });
});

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

import { cleanup, render } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import { STATUSES } from "../status";
import StatusCheck from "./StatusCheck.svelte";

afterEach(cleanup);

describe("StatusCheck", () => {
  it.each(STATUSES.map((s) => s.key))("draws %s's check, decorative", (key) => {
    const { container } = render(StatusCheck, { status: key });
    const check = container.querySelector(".check");
    expect(check?.getAttribute("data-status")).toBe(key);
    expect(check?.getAttribute("aria-hidden")).toBe("true");
    expect(check?.classList.contains("small")).toBe(false);
    expect(check?.querySelector("svg")).not.toBeNull();
  });

  it("draws the filter strip's small size", () => {
    const { container } = render(StatusCheck, { status: "blocked", size: "small" });
    expect(container.querySelector(".check")?.classList.contains("small")).toBe(true);
  });
});

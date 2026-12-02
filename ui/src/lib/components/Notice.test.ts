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

import { cleanup, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Notice from "./Notice.svelte";

describe("Notice", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("gives a repeated message its full time and shows it anew", async () => {
    vi.useFakeTimers();
    const ondismiss = vi.fn();
    const { rerender } = render(Notice, { notice: { text: "Failed", id: 1 }, ondismiss });
    const first = screen.getByText("Failed");

    await vi.advanceTimersByTimeAsync(3000);
    await rerender({ notice: { text: "Failed", id: 2 }, ondismiss });
    const second = screen.getByText("Failed");
    expect(second).not.toBe(first); // a new node, so the live region announces it again

    await vi.advanceTimersByTimeAsync(3999);
    expect(ondismiss).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(ondismiss).toHaveBeenCalledOnce();
  });
});

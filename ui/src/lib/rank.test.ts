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
import { rankBetween } from "./rank";

describe("rankBetween", () => {
  it("matches domain.RankBetween", () => {
    // Expected values computed with the Go implementation.
    const cases: [string, string, string][] = [
      ["", "", "V"],
      ["V", "", "l"],
      ["", "V", "G"],
      ["V", "l", "d"],
      ["V", "W", "VV"],
      ["V", "V1", "V0V"],
      ["Vz", "W", "VzV"],
      ["z", "", "zV"],
      ["1", "2", "1V"],
      ["", "1", "0V"],
      ["V", "W1", "W"],
      ["Vzz", "", "l"],
    ];
    for (const [a, b, want] of cases) expect(rankBetween(a, b), `${a}..${b}`).toBe(want);
  });

  it("always sorts strictly between its neighbours", () => {
    const ranks = [rankBetween("", "")];
    for (let i = 0; i < 500; i++) {
      const at = Math.floor(Math.random() * (ranks.length + 1));
      const r = rankBetween(ranks[at - 1] ?? "", ranks[at] ?? "");
      if (at > 0) expect(r > ranks[at - 1]).toBe(true);
      if (at < ranks.length) expect(r < ranks[at]).toBe(true);
      expect(r.endsWith("0")).toBe(false);
      ranks.splice(at, 0, r);
    }
  });
});

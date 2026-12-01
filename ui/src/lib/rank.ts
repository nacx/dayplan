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

// Fractional ranks, as domain.RankBetween (internal/domain/rank.go, ADR 0006): strings over a
// base-62 alphabet, compared as plain strings, never ending in the zero digit. The UI uses them
// only to predict where the core will place a task until its answer arrives.

const DIGITS = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz";

/**
 * A rank strictly between `a` and `b` ("" = open end), the same one the core computes. Assumes
 * valid ranks with `a < b` when `b` is set.
 */
export function rankBetween(a: string, b: string): string {
  if (b !== "") {
    // Keep the longest common prefix, treating a as padded with zero digits.
    let n = 0;
    while (n < b.length && (a[n] ?? DIGITS[0]) === b[n]) n++;
    if (n > 0) return b.slice(0, n) + rankBetween(a.slice(n), b.slice(n));
  }
  const digitA = a === "" ? 0 : DIGITS.indexOf(a[0]);
  const digitB = b === "" ? DIGITS.length : DIGITS.indexOf(b[0]);
  if (digitB - digitA > 1) return DIGITS[Math.floor((digitA + digitB + 1) / 2)];
  // Consecutive digits: keep a's digit and go one level deeper.
  if (b.length > 1) return b[0];
  return DIGITS[digitA] + rankBetween(a.slice(1), "");
}

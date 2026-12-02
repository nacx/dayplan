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

// Readers for the motion tokens (`--grace`, `--motion`, `--ease`, …) on the document root, for
// timers and animations started from script. The tokens stay the single source of truth; the
// fallbacks only apply when a token can't be read.

/** The CSS custom property `name`, trimmed, or `fallback` when it is unset or empty. */
export function cssVar(name: string, fallback: string): string {
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return v === "" ? fallback : v;
}

/**
 * The time token `name` in milliseconds (the CSS build may write it in `ms` or `s`), or
 * `fallback` when it is unset or not a number.
 */
export function cssMs(name: string, fallback: number): number {
  const v = cssVar(name, "");
  const n = parseFloat(v);
  if (!Number.isFinite(n)) return fallback;
  return v.endsWith("ms") ? n : n * 1000;
}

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

/** The `--nudge` token if it can't be read (it is the token's value). */
const NUDGE_FALLBACK_MS = 220;
/** The nudge: a short sideways shake, left, right and back. */
const SHAKE: Keyframe[] = [
  { transform: "none" },
  { transform: "translateX(-4px)", offset: 0.2 },
  { transform: "translateX(3px)", offset: 0.5 },
  { transform: "translateX(-1.5px)", offset: 0.8 },
  { transform: "none" },
];

/**
 * Nudges `el` once, to show a key had nothing to act on there: a short shake (`--nudge`,
 * `--ease`); at reduced motion, a still inset `--focus` ring for as long instead. Returns the
 * animation, so the next nudge can cancel it.
 */
export function shake(el: HTMLElement): Animation {
  const duration = cssMs("--nudge", NUDGE_FALLBACK_MS);
  if (cssMs("--motion", 0) > 0) {
    return el.animate(SHAKE, { duration, easing: cssVar("--ease", "ease-out") });
  }
  const ring = { boxShadow: `inset 0 0 0 1px ${cssVar("--focus", "currentColor")}` };
  return el.animate([ring, ring], { duration });
}

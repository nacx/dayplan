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

// Local UI preferences (e.g. show completed), kept in localStorage. They are not part of the
// core or the API. Storage can be unavailable or full: reads then fall back to the default and
// writes are dropped, so a preference never breaks the UI.

/** The stored boolean preference `key`, or `fallback` when unset or unreadable. */
export function loadPref(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(key);
    return v === null ? fallback : v === "true";
  } catch {
    return fallback;
  }
}

/** Stores the boolean preference `key`; does nothing if storage is unavailable. */
export function savePref(key: string, value: boolean): void {
  try {
    localStorage.setItem(key, String(value));
  } catch {
    // Not persisted: the preference still holds for this session.
  }
}

/**
 * The stored preference `key` when it is one of `allowed`, or `fallback` when unset, unknown or
 * unreadable.
 */
export function loadPrefChoice<T extends string>(
  key: string,
  fallback: T,
  allowed: readonly T[],
): T {
  try {
    const v = localStorage.getItem(key);
    return allowed.find((a) => a === v) ?? fallback;
  } catch {
    return fallback;
  }
}

/** Stores the string preference `key`; does nothing if storage is unavailable. */
export function savePrefChoice(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Not persisted: the preference still holds for this session.
  }
}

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

// Task notes are Markdown (ADR 0023): rendered when an expanded row shows them, edited as raw text.
// The renderer builds DOM nodes from markdown-it's tokens, never parsing HTML, so the rendered
// notes hold only the NOTES_TAGS elements with fixed attributes, and links go through the
// openurl.ts policy.

/** Elements renderNotes may create (AC-14). */
export const NOTES_TAGS: ReadonlySet<string> = new Set([
  "p",
  "h1",
  "h2",
  "h3",
  "h4",
  "h5",
  "h6",
  "blockquote",
  "ul",
  "ol",
  "li",
  "hr",
  "table",
  "thead",
  "tbody",
  "tr",
  "th",
  "td",
  "pre",
  "code",
  "strong",
  "em",
  "s",
  "br",
  "a",
  "span",
  "input",
]);

/** True when the notes have something to render (not empty or whitespace only). */
export function hasNotes(src: string): boolean {
  return src.trim() !== "";
}

/** Renders notes as sanitized DOM nodes (no HTML parsing). Task checkboxes carry data-line. */
export function renderNotes(_: string, __?: Document): DocumentFragment {
  throw new Error("not implemented");
}

/** Flips the task-list checkbox on source line `line` (0-based); src unchanged if none. */
export function toggleTask(_: string, __: number): string {
  throw new Error("not implemented");
}

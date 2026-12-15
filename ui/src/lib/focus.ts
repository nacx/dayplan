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

import type { Attachment } from "svelte/attachments";

/**
 * Focuses a text field with the caret after what is typed: a field that shows up again (the
 * new-task line moving below another row) or is focused again (a second click below the list)
 * carries on where the typing was.
 */
export function focusEnd(el: HTMLInputElement | HTMLTextAreaElement): void {
  el.focus();
  el.setSelectionRange(el.value.length, el.value.length);
}

/** Focuses a text field when it mounts, the caret at the end (focusEnd). */
export const focusOnMount: Attachment<HTMLInputElement | HTMLTextAreaElement> = (el) => {
  focusEnd(el);
};

<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

<!--
  The rendered notes of an expanded row (ADR 0023): the task's Markdown as sanitized elements, in
  place of the notes field. A click or Enter edits them, Esc or Shift+Enter closes the row, links
  open outside the app, and task-list checkboxes toggle their line of the notes.
-->
<script lang="ts">
  interface Props {
    /** The task's notes, as stored (Markdown). */
    notes: string;
    /** Take keyboard focus (now, or as soon as mounted); call onfocused once done. */
    focus: boolean;
    /** Keyboard focus was taken after `focus` asked for it. */
    onfocused: () => void;
    /** A click on the text or Enter: edit the raw notes. */
    onstartedit: () => void;
    /** Esc or Shift+Enter: collapse the row. */
    onclose: () => void;
    /** The task-list checkbox of source line `line` (0-based) was clicked. */
    ontick: (line: number) => void;
    /** A link to `url` was activated: open it outside the app. */
    onopen: (url: string) => void;
    /** The pointer went down (true) or up (false) inside the notes. */
    onpointer: (down: boolean) => void;
  }

  // Contract only for now: nothing is rendered and no prop is used yet.
  let { notes, focus, onfocused, onstartedit, onclose, ontick, onopen, onpointer }: Props =
    $props();
</script>

<div class="notes-view" role="group" aria-label="Notes" tabindex="-1"></div>

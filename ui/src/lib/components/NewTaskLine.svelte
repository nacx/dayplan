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
  The in-place new-task line: below a row in the list, at the end of a day cell in the grid. It
  takes the focus when shown; Enter adds the task and keeps the line open for the next one; a
  blur with nothing typed closes it.
-->
<script lang="ts">
  import type { Attachment } from "svelte/attachments";
  import { MAX_TITLE_LEN } from "../stores/tasks.svelte";

  let {
    onsubmit,
    onkeydown,
    onclose,
  }: {
    /** Enter with a non-blank `title`. */
    onsubmit: (title: string) => void;
    /** Keys the line doesn't handle itself (↑, ↓, Esc go back to the rows). */
    onkeydown: (e: KeyboardEvent) => void;
    /** The line was left empty. */
    onclose: () => void;
  } = $props();

  let draft = $state("");

  function submit(e: SubmitEvent) {
    e.preventDefault();
    const title = draft;
    draft = "";
    if (title.trim()) onsubmit(title);
  }

  const focusOnMount: Attachment<HTMLInputElement> = (el) => el.focus();
</script>

<li class="row new" role="option" aria-selected="true">
  <form onsubmit={submit}>
    <span class="plus" aria-hidden="true">
      <svg viewBox="0 0 14 14"><path d="M7 2.5v9M2.5 7h9" /></svg>
    </span>
    <input
      bind:value={draft}
      maxlength={MAX_TITLE_LEN}
      placeholder="Add a task"
      aria-label="New task"
      {onkeydown}
      onblur={() => {
        if (!draft.trim()) onclose();
      }}
      {@attach focusOnMount}
    />
  </form>
</li>

<style>
  svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.6px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .row {
    padding: 8px var(--space-3);
    border-radius: var(--radius-row);
    line-height: var(--line);
  }
  .new {
    background: var(--surface-selected);
  }
  .new form {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .plus {
    display: flex;
    flex: none;
    width: 17px;
    height: var(--glyph);
    color: var(--accent);
  }
  .new input {
    all: unset;
    flex: 1;
    min-width: 0;
    color: var(--text);
  }
  .new input::placeholder {
    color: var(--text-muted);
  }
</style>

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
  takes the focus when shown, with the caret after what is typed; Enter adds the task and keeps
  the line open for the next one; a blur with nothing typed closes it, unless the focus went to
  another new-task line (the line shows up below another row). A line that adds a subtask is
  indented on its parent's hairline, like a subtask's row (TaskRow, ADR 0019). A key it can't act
  on nudges it (`nudge`).
-->
<script lang="ts">
  import { tick } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { shake } from "../motion";
  import { focusEnd } from "../focus";
  import { MAX_TITLE_LEN } from "../stores/tasks.svelte";

  let {
    draft = $bindable(""),
    nested = false,
    onsubmit,
    onkeydown,
    onclose,
  }: {
    /** What is typed; bound by a host that moves the line, so the text goes with it. */
    draft?: string;
    /** The line adds a subtask: indented, on the parent's hairline. */
    nested?: boolean;
    /** Enter with a non-blank `title`. */
    onsubmit: (title: string) => void;
    /** Keys the line doesn't handle itself (↑, ↓, Esc go back to the rows; Tab nests). */
    onkeydown: (e: KeyboardEvent) => void;
    /** The line was left empty. */
    onclose: () => void;
  } = $props();

  let row: HTMLLIElement;
  let input: HTMLInputElement;
  /** The last nudge, so the next one can cancel it. */
  let shaking: Animation | undefined;

  /** Focuses the line's field, the caret after what is typed (a second click below the list). */
  export function focus() {
    focusEnd(input);
  }

  /** Shakes the line: a key had nothing to act on there. */
  export function nudge() {
    shaking?.cancel();
    shaking = shake(row);
  }

  function submit(e: SubmitEvent) {
    e.preventDefault();
    const title = draft;
    draft = "";
    if (title.trim()) onsubmit(title);
  }

  // The line can show up again below another row (Tab, Shift+Tab): the caret goes back to the end
  // of what was typed.
  const focusOnMount: Attachment<HTMLInputElement> = (el) => {
    el.focus();
    el.setSelectionRange(el.value.length, el.value.length);
  };
</script>

<li bind:this={row} class="row new" class:d1={nested} role="option" aria-selected="true">
  {#if nested}
    <span class="guide" aria-hidden="true"></span>
  {/if}
  <form onsubmit={submit}>
    <span class="plus" aria-hidden="true">
      <svg viewBox="0 0 14 14"><path d="M7 2.5v9M2.5 7h9" /></svg>
    </span>
    <input
      bind:this={input}
      bind:value={draft}
      maxlength={MAX_TITLE_LEN}
      placeholder="Add a task"
      aria-label="New task"
      {onkeydown}
      onblur={() => {
        // The line moving below another row (Tab, Shift+Tab) is not leaving it.
        void tick().then(() => {
          if (!draft.trim() && !document.activeElement?.closest(".new")) onclose();
        });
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
    position: relative;
    background: var(--surface-selected);
  }
  /* A line that adds a subtask: indented and on the hairline, like a subtask's row (TaskRow). */
  .new.d1 {
    padding-left: calc(var(--space-3) + var(--indent));
  }
  .guide {
    position: absolute;
    left: calc(var(--space-3) + 8px);
    top: 0;
    bottom: 0;
    width: 1px;
    background: var(--separator);
  }
  .new form {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  /* The plus sits under the rows' check, and the field starts where their titles do, after the
     priority dot's column (TaskRow). */
  .plus {
    display: flex;
    flex: none;
    width: 17px;
    height: var(--glyph);
    margin-right: calc(var(--glyph) + var(--space-3));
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

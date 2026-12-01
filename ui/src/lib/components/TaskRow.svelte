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
  One task in a list: the check glyph and the title, edited in place. It is an option of the
  parent listbox and takes focus while selected (roving focus), so keys reach the list and
  screen readers follow the selection. The parent owns selection and edit state, by task ID.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { isDone, MAX_TITLE_LEN } from "../stores/tasks.svelte";

  let {
    task,
    selected,
    editing,
    onselect,
    onedit,
    oncommit,
    oncancel,
  }: {
    task: Task;
    selected: boolean;
    editing: boolean;
    /** The row was clicked outside its title. */
    onselect: () => void;
    /** The title was clicked. */
    onedit: () => void;
    /** The edit ended with `title`; `next` is set when it ended with Enter. */
    oncommit: (title: string, next: boolean) => void;
    /** The edit was cancelled with Esc. */
    oncancel: () => void;
  } = $props();

  let row: HTMLLIElement;
  let titleEl: HTMLSpanElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();
  let draft = $state("");
  /** Set once the current edit has been committed or cancelled, so a later blur is ignored. */
  let ended = false;

  // Roving focus: the selected row holds the focus while it is not being edited, unless the
  // user has just moved into a text field elsewhere (e.g. clicked the new-task line).
  $effect(() => {
    if (!selected || editing) return;
    const active = document.activeElement;
    if (active instanceof HTMLInputElement || active instanceof HTMLTextAreaElement) return;
    row.focus();
  });

  // Each edit starts from the title at that moment, with the caret at the end. Later changes
  // to the task (e.g. from another client) don't touch the draft.
  $effect(() => {
    if (!editing || !input) return;
    const el = input;
    untrack(() => {
      ended = false;
      draft = task.title;
      el.value = draft;
      el.focus();
      el.setSelectionRange(draft.length, draft.length);
    });
  });

  function click(e: MouseEvent) {
    if (editing) return;
    if (titleEl?.contains(e.target as Node)) onedit();
    else onselect();
  }

  function end(next: boolean) {
    if (ended) return;
    ended = true;
    oncommit(draft, next);
  }

  function keydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      end(true);
    } else if (e.key === "Escape") {
      e.preventDefault();
      ended = true;
      oncancel();
    }
  }
</script>

<!-- The keyboard equivalents of a click (select, Enter to edit) are TaskList's keys. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<li
  bind:this={row}
  id="task-{task.id}"
  class="row"
  class:selected
  class:editing
  role="option"
  aria-selected={selected}
  tabindex={selected ? 0 : -1}
  onclick={click}
>
  <span class="check" class:done={isDone(task)} aria-hidden="true"></span>
  {#if editing}
    <input
      bind:this={input}
      bind:value={draft}
      class="title"
      maxlength={MAX_TITLE_LEN}
      aria-label="Title"
      onkeydown={keydown}
      onblur={() => end(false)}
    />
  {:else}
    <span bind:this={titleEl} class="title">{task.title}</span>
  {/if}
</li>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius);
    line-height: var(--line);
    outline: none;
  }
  .row:hover {
    background: var(--surface-hover);
  }
  .row.selected {
    background: var(--surface-selected);
  }
  .row.editing {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .check {
    flex: none;
    width: var(--glyph);
    height: var(--glyph);
    box-sizing: border-box;
    border: 1px solid var(--text-faint);
    border-radius: 50%;
  }
  .check.done {
    background: var(--accent);
    border-color: var(--accent);
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
    cursor: text;
  }
  input.title {
    all: unset;
    flex: 1;
    color: var(--text);
  }
</style>

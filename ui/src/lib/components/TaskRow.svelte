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
  One task in a list: the check glyph, the title (edited in place), a notes glyph when it has
  notes, and a disclosure that expands the notes field below the title. It is an option of the
  parent listbox and takes focus while selected (roving focus), so keys reach the list and
  screen readers follow the selection. The parent owns selection, edit and expanded state, by
  task ID. Notes save as the user types; each focus of the notes field is one editing session.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { isDone, MAX_NOTES_LEN, MAX_TITLE_LEN } from "../stores/tasks.svelte";

  /** How long typing in the notes pauses before they are saved, in milliseconds. */
  const NOTES_SAVE_MS = 300;

  let {
    task,
    selected,
    editing,
    expanded,
    leaving,
    onselect,
    onedit,
    oncommit,
    oncancel,
    ontoggle,
    onnotes,
    onexpand,
  }: {
    task: Task;
    selected: boolean;
    editing: boolean;
    /** The notes field is shown. */
    expanded: boolean;
    /** Completed in its grace period: about to hide. */
    leaving: boolean;
    /** The row was clicked outside its title and controls. */
    onselect: () => void;
    /** The title was clicked. */
    onedit: () => void;
    /** The edit ended with `title`; `next` is set when it ended with Enter. */
    oncommit: (title: string, next: boolean) => void;
    /** The edit was cancelled with Esc. */
    oncancel: () => void;
    /** The check glyph was clicked: complete or uncomplete. */
    ontoggle: () => void;
    /** The notes changed to `text` in the editing session `session`. */
    onnotes: (text: string, session: string) => void;
    /** The disclosure was clicked, or Esc left the notes field: expand or collapse. */
    onexpand: () => void;
  } = $props();

  const done = $derived(isDone(task));

  let row: HTMLLIElement;
  let titleEl: HTMLSpanElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();
  let notesEl: HTMLTextAreaElement | undefined = $state();
  let draft = $state("");
  /** Set once the current edit has been committed or cancelled, so a later blur is ignored. */
  let ended = false;
  let notes = $state("");
  /** The notes editing session, from focusing the field to leaving it; null when not editing. */
  let session: string | null = null;
  let saveTimer: ReturnType<typeof setTimeout> | undefined;

  // Roving focus: the selected row holds the focus while it is not being edited, unless the
  // user has just moved into a text field elsewhere (e.g. clicked the new-task line).
  $effect(() => {
    if (!selected || editing) return;
    const active = document.activeElement;
    if (active instanceof HTMLInputElement || active instanceof HTMLTextAreaElement) return;
    row.focus();
  });

  // Expanding moves the focus into the notes, so the user can type at once. Declared after the
  // roving focus, so it wins when both run.
  $effect(() => {
    const el = notesEl;
    if (el) untrack(() => el.focus());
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

  // Outside an editing session the field shows the task's notes, including other clients'
  // changes; during one it keeps what the user types.
  $effect(() => {
    const current = task.notes;
    if (session === null) notes = current;
  });

  // The field grows with its text.
  $effect(() => {
    if (!notesEl) return;
    void notes;
    notesEl.style.height = "auto";
    notesEl.style.height = `${notesEl.scrollHeight}px`;
  });

  /** Saves the notes now if they changed in this session. */
  function saveNotes() {
    clearTimeout(saveTimer);
    saveTimer = undefined;
    if (session !== null && notes !== task.notes) onnotes(notes, session);
  }

  // A field removed while being edited (e.g. the row collapsed or hid) still saves what was typed.
  const notesField: Attachment<HTMLTextAreaElement> = () => () => {
    saveNotes();
    session = null;
  };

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

  function notesKeydown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.isComposing) return;
    e.preventDefault();
    row.focus(); // leaves the field, which saves the notes
    onexpand();
  }
</script>

<!-- The keyboard equivalents of a click (select, Enter to edit, x, Space) are TaskList's keys. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<li
  bind:this={row}
  id="task-{task.id}"
  class="row"
  class:selected
  class:editing
  class:done
  class:leaving
  role="option"
  aria-selected={selected}
  aria-labelledby="title-{task.id}"
  tabindex={selected ? 0 : -1}
  onclick={click}
>
  <div class="line">
    <button
      type="button"
      class="check"
      role="checkbox"
      aria-checked={done}
      aria-label="Done"
      tabindex="-1"
      onclick={(e) => {
        e.stopPropagation();
        ontoggle();
      }}
    ></button>
    {#if editing}
      <input
        bind:this={input}
        bind:value={draft}
        id="title-{task.id}"
        class="title"
        maxlength={MAX_TITLE_LEN}
        aria-label="Title"
        onkeydown={keydown}
        onblur={() => end(false)}
      />
    {:else}
      <span bind:this={titleEl} id="title-{task.id}" class="title">{task.title}</span>
    {/if}
    {#if task.notes}
      <span class="glyph" role="img" aria-label="Has notes">
        <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3 4.5h8M3 7h8M3 9.5h5" /></svg>
      </span>
    {/if}
    <button
      type="button"
      class="glyph disclosure"
      aria-label="Notes"
      aria-expanded={expanded}
      tabindex="-1"
      onclick={(e) => {
        e.stopPropagation();
        onexpand();
      }}
    >
      <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M5 3.5 8.5 7 5 10.5" /></svg>
    </button>
  </div>
  {#if expanded}
    <textarea
      bind:this={notesEl}
      bind:value={notes}
      class="notes"
      rows="1"
      maxlength={MAX_NOTES_LEN}
      placeholder="Notes"
      aria-label="Notes"
      onfocus={() => (session = crypto.randomUUID())}
      oninput={() => {
        clearTimeout(saveTimer);
        saveTimer = setTimeout(saveNotes, NOTES_SAVE_MS);
      }}
      onblur={() => {
        saveNotes();
        session = null;
      }}
      onkeydown={notesKeydown}
      {@attach notesField}></textarea>
  {/if}
</li>

<style>
  .row {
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
  /* Completed tasks are dimmed, not struck through. */
  .row > * {
    transition: opacity var(--motion-fast) var(--ease);
  }
  .row.done > * {
    opacity: var(--dim);
  }
  /* A completed task fades out at the end of its grace period, then hides. */
  .row.leaving {
    animation: leave var(--motion) var(--ease) calc(var(--grace) - var(--motion)) forwards;
  }
  @keyframes leave {
    to {
      opacity: 0;
    }
  }
  .line {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  button {
    all: unset;
    flex: none;
    cursor: default;
  }
  .check {
    width: var(--glyph);
    height: var(--glyph);
    box-sizing: border-box;
    border: 1px solid var(--text-faint);
    border-radius: 50%;
  }
  .check[aria-checked="true"] {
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
  .glyph {
    display: flex;
    width: var(--glyph);
    height: var(--glyph);
    color: var(--text-faint);
  }
  .glyph svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* The disclosure is quiet: shown on the row the user is on, or while open. */
  .disclosure {
    opacity: 0;
    transition:
      opacity var(--motion-fast) var(--ease),
      transform var(--motion-fast) var(--ease);
  }
  .row:hover .disclosure,
  .row.selected .disclosure,
  .disclosure[aria-expanded="true"] {
    opacity: 1;
  }
  .disclosure[aria-expanded="true"] {
    transform: rotate(90deg);
  }
  .notes {
    all: unset;
    display: block;
    box-sizing: border-box;
    width: 100%;
    margin-top: var(--space-1);
    padding-left: calc(var(--glyph) + var(--space-3));
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: var(--text-sm);
    line-height: var(--line);
    color: var(--text);
  }
  .notes::placeholder {
    color: var(--text-faint);
  }
</style>

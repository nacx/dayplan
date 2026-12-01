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
  One day's tasks as a listbox, ending with the new-task line. Selection and editing are kept by
  task ID, so they survive changes to the list. Keys (spec "Selection and keys"): ↑/↓ and k/j
  move, ↓ past the last row and `n` go to the new-task line, Enter edits, Esc leaves and
  Cmd+Backspace deletes.
-->
<script lang="ts">
  import type { Attachment } from "svelte/attachments";
  import { MAX_TITLE_LEN, type TaskStore } from "../stores/tasks.svelte";
  import TaskRow from "./TaskRow.svelte";

  let { store, day }: { store: TaskStore; day: Date } = $props();

  const tasks = $derived(store.forDay(day));
  /** The selected task, if any. */
  let selectedId = $state<string | null>(null);
  /** The task whose title is being edited, if any. */
  let editingId = $state<string | null>(null);
  /** The task a new-task line was opened below (Enter on an edit), if any. */
  let openAfter = $state<string | null>(null);
  let draft = $state("");
  let belowDraft = $state("");
  /** Whether the new-task line at the end has the focus (it is then the selected option). */
  let atNew = $state(false);
  let newInput: HTMLInputElement;

  const selected = $derived(tasks.findIndex((t) => t.id === selectedId));
  // A line opened below the last row is the new-task line at the end.
  const below = $derived(
    openAfter && tasks.findIndex((t) => t.id === openAfter) < tasks.length - 1 ? openAfter : null,
  );

  function select(i: number) {
    if (i >= tasks.length) {
      focusNew();
      return;
    }
    closeBelow();
    selectedId = tasks[Math.max(i, 0)]?.id ?? null;
  }

  function focusNew() {
    selectedId = null;
    closeBelow();
    newInput.focus();
  }

  function edit(id: string) {
    closeBelow();
    selectedId = id;
    editingId = id;
  }

  function commit(id: string, title: string, next: boolean) {
    editingId = null;
    const task = store.tasks.get(id);
    if (!task) return;
    const trimmed = title.trim();
    if (!trimmed) {
      remove(id);
      return;
    }
    if (trimmed !== task.title) store.update(id, { title: trimmed });
    if (!next) return;
    selectedId = null;
    if (tasks.at(-1)?.id === id) newInput.focus();
    else openAfter = id;
  }

  function cancel() {
    editingId = null;
  }

  /** Deletes the task, moving the selection to the next row (or the previous one). */
  function remove(id: string) {
    const i = tasks.findIndex((t) => t.id === id);
    if (selectedId === id) selectedId = (tasks[i + 1] ?? tasks[i - 1])?.id ?? null;
    if (editingId === id) editingId = null;
    store.remove(id);
  }

  /** Adds a task to the day, after task `after` (else at the end); returns its ID, if added. */
  function add(title: string, after?: string): string | undefined {
    const trimmed = title.trim();
    if (trimmed) return store.add(trimmed, day, after);
  }

  // Optimistic: the task shows at once and the line stays focused for the next one.
  function submit(e: SubmitEvent) {
    e.preventDefault();
    add(draft);
    draft = "";
  }

  // The task goes right below the row the line was opened after, and the line moves below it
  // for the next one, so tasks typed in a row keep their order.
  function submitBelow(e: SubmitEvent) {
    e.preventDefault();
    const id = add(belowDraft, openAfter ?? undefined);
    belowDraft = "";
    if (id) openAfter = id;
  }

  function closeBelow() {
    openAfter = null;
    belowDraft = "";
  }

  /**
   * Keys on a new-task line opened below row `anchor` (the last row for the line at the end):
   * ↑ goes back to that row, ↓ to the next one, and Esc leaves the line.
   */
  function lineKeydown(e: KeyboardEvent, anchor: number) {
    if (e.isComposing) return;
    const last = anchor === tasks.length - 1;
    let to: number | null;
    if (e.key === "ArrowUp") to = anchor;
    else if (e.key === "ArrowDown" && !last) to = anchor + 1;
    else if (e.key === "Escape") to = last ? null : anchor;
    else return;
    e.preventDefault();
    // Leave the field first: a selected row only takes the focus from outside a text field.
    (e.currentTarget as HTMLInputElement).blur();
    if (to !== null) select(to);
  }

  const focusOnMount: Attachment<HTMLInputElement> = (el) => el.focus();

  function isTextField(el: EventTarget | null): boolean {
    return (
      el instanceof HTMLInputElement ||
      el instanceof HTMLTextAreaElement ||
      (el instanceof HTMLElement && el.isContentEditable)
    );
  }

  function keydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.metaKey && e.key === "Backspace") {
      if (selectedId && selected >= 0) {
        e.preventDefault();
        remove(selectedId);
      }
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    switch (e.key) {
      case "ArrowDown":
      case "j":
        select(selected < 0 ? 0 : selected + 1);
        break;
      case "ArrowUp":
      case "k":
        select(selected < 0 ? tasks.length - 1 : selected - 1);
        break;
      case "n":
        focusNew();
        break;
      case "Enter":
        if (selected < 0) return;
        edit(tasks[selected].id);
        break;
      case "Escape":
        if (selected < 0) return;
        selectedId = null;
        (document.activeElement as HTMLElement | null)?.blur();
        break;
      default:
        return;
    }
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={keydown} />

<ul class="list" role="listbox" aria-label="Tasks">
  {#each tasks as task, i (task.id)}
    <TaskRow
      {task}
      selected={task.id === selectedId}
      editing={task.id === editingId}
      onselect={() => select(i)}
      onedit={() => edit(task.id)}
      oncommit={(title, next) => commit(task.id, title, next)}
      oncancel={cancel}
    />
    {#if task.id === below}
      <li class="row new" role="option" aria-selected="true">
        <form onsubmit={submitBelow}>
          <input
            bind:value={belowDraft}
            maxlength={MAX_TITLE_LEN}
            placeholder="Add a task"
            aria-label="New task"
            onkeydown={(e) => lineKeydown(e, i)}
            onblur={() => {
              if (!belowDraft.trim()) closeBelow();
            }}
            {@attach focusOnMount}
          />
        </form>
      </li>
    {/if}
  {/each}
  <li class="row new" role="option" aria-selected={atNew}>
    <form onsubmit={submit}>
      <input
        bind:this={newInput}
        bind:value={draft}
        maxlength={MAX_TITLE_LEN}
        placeholder="Add a task"
        aria-label="New task"
        onfocus={() => {
          atNew = true;
          selectedId = null;
          closeBelow();
        }}
        onblur={() => (atNew = false)}
        onkeydown={(e) => lineKeydown(e, tasks.length - 1)}
      />
    </form>
  </li>
</ul>

<style>
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .row {
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius);
    line-height: var(--line);
  }
  .new {
    padding-left: calc(var(--space-3) + var(--glyph) + var(--space-3));
  }
  .new:hover {
    background: var(--surface-hover);
  }
  .new input {
    all: unset;
    width: 100%;
    color: var(--text);
  }
  .new input::placeholder {
    color: var(--text-faint);
  }
</style>

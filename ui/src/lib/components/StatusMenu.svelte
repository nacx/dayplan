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
  The status picker: a menu of the seven statuses, hung from a task's check, with a note line
  below them. Each item shows its number key, the status's check and name, and a tick on the
  task's current status. The focus roves over the items, starting on the current one, and the
  focused item is the highlighted one. 1–7 choose at once; ↑/↓ (no wrap), Home and End move; Enter
  or a click chooses; Tab goes to the note line; Esc or a press outside closes it (Popover). While
  it is open, no key but Esc reaches the rest of the app, not even a modified one (⌘⌫ must not
  delete the task behind it); only the keys it uses are prevented. Choosing the current status only
  closes it; any other is handed to the owner, which applies it and removes the menu (the focus
  then goes back to `restore`). Blocked is the exception: choosing it stages it and focuses the
  note line (prefilled with the note when the task is already Blocked); Enter there hands Blocked
  and the note over together, and closing the menu (Esc, a press outside) hands Blocked over with
  no note: the pick was made. Reached with Tab, the note line edits the current status's note,
  and Enter hands it over (`onnote`); opened from the row's note, the menu starts there. The note
  line keeps every key it gets from the app; Esc closes, Enter commits and Tab goes back to the
  items.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { Phase, type Task } from "../../gen/dayplan/v1/planner_pb";
  import { STATUSES, statusInfo } from "../status";
  import { MAX_STATUS_NOTE_LEN } from "../stores/tasks.svelte";
  import Popover from "./Popover.svelte";
  import StatusGlyph from "./StatusGlyph.svelte";

  let {
    task,
    anchor,
    restore,
    note = false,
    onchoose,
    onnote,
    onclose,
  }: {
    /** The task whose status is picked. */
    task: Task;
    /** The element the menu hangs from (the task's check). */
    anchor: HTMLElement;
    /** Where the focus goes back to when the menu is removed (the task's row). */
    restore: HTMLElement;
    /** Opened from the row's note: the note line takes the focus instead of the current status. */
    note?: boolean;
    /**
     * A status other than the current one was chosen, or Blocked was: the owner applies it, with
     * `note` (set only from the note line, untrimmed) as its note, and removes the menu.
     */
    onchoose: (phase: Phase, note?: string) => void;
    /**
     * Enter on the note line of the current status (reached with Tab): the owner saves `note`
     * (untrimmed) as the status's note and removes the menu.
     */
    onnote: (note: string) => void;
    /** Esc, a press outside or the current status: the owner removes the menu. */
    onclose: () => void;
  } = $props();

  /** The index of the task's current status in the menu. */
  const current = $derived(STATUSES.indexOf(statusInfo(task.phase)));
  /** The highlighted (and focused) item. */
  let hi = $state(0);
  let items: HTMLDivElement[] = $state([]);
  let line: HTMLInputElement;
  /** Blocked was chosen: the note line is its note, and closing applies it. */
  let staged = $state(false);
  /** The note line's text: the current status's note until Blocked is staged on another status. */
  let draft = $state("");
  const blocked = $derived(staged || task.phase === Phase.BLOCKED);
  const placeholder = $derived(
    blocked ? "What is it blocked on?" : `Note for ${statusInfo(task.phase).name}`,
  );

  onMount(() => {
    hi = current;
    draft = task.statusNote;
    if (note) toLine();
    else items[hi]?.focus();
  });

  /** Highlights item `i` (clamped to the menu) and moves the focus to it. */
  function highlight(i: number) {
    hi = Math.max(0, Math.min(STATUSES.length - 1, i));
    items[hi]?.focus();
  }

  /** Moves the focus to the note line, with the caret at the end. */
  function toLine() {
    line.focus();
    line.setSelectionRange(draft.length, draft.length);
  }

  function choose(i: number) {
    const phase = STATUSES[i].phase;
    if (phase === Phase.BLOCKED) {
      if (!staged) draft = task.phase === Phase.BLOCKED ? task.statusNote : "";
      staged = true;
      hi = i;
      toLine();
    } else if (i === current) onclose();
    else onchoose(phase);
  }

  /** Esc or a press outside: a staged Blocked is applied with no note, otherwise nothing is. */
  function close() {
    if (staged) onchoose(Phase.BLOCKED);
    else onclose();
  }

  /** Enter on the note line: Blocked with the note when staged, else the current status's note. */
  function commit() {
    if (staged) onchoose(Phase.BLOCKED, draft);
    else onnote(draft);
  }

  function keydown(e: KeyboardEvent) {
    // Esc goes on to Popover's root, which closes the menu; every other key stops here, so the
    // views' window keys never act on the task behind the menu.
    if (e.key === "Escape") return;
    e.stopPropagation();
    if (e.isComposing || e.metaKey || e.ctrlKey || e.altKey) return;
    const n = Number(e.key);
    if (Number.isInteger(n) && n >= 1 && n <= STATUSES.length) choose(n - 1);
    else if (e.key === "ArrowDown") highlight(hi + 1);
    else if (e.key === "ArrowUp") highlight(hi - 1);
    else if (e.key === "Home") highlight(0);
    else if (e.key === "End") highlight(STATUSES.length - 1);
    else if (e.key === "Enter") choose(hi);
    else if (e.key === "Tab") toLine();
    else return;
    e.preventDefault();
  }

  function linekey(e: KeyboardEvent) {
    // The line's keys are its own: typing never reaches the items or the app, and Esc is handled
    // here so Popover doesn't close the menu without the staged Blocked.
    e.stopPropagation();
    if (e.isComposing) return;
    if (e.key === "Enter") commit();
    else if (e.key === "Escape") close();
    else if (e.key === "Tab") items[hi]?.focus();
    else return;
    e.preventDefault();
  }
</script>

<Popover {anchor} {restore} onclose={close} role="menu" label="Status of {task.title}">
  <!-- The keys bubble up from the focused item; the menu (Popover's root) owns the items. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="items" onkeydown={keydown} onmousedown={(e) => e.preventDefault()}>
    {#each STATUSES as s, i (s.key)}
      <!-- The keyboard equivalents of a click are the menu's keys (Enter, 1–7). -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div
        bind:this={items[i]}
        class="item"
        class:staged={staged && i === hi}
        role="menuitemradio"
        aria-checked={i === current}
        tabindex="-1"
        onmousemove={() => {
          if (hi !== i) highlight(i);
        }}
        onclick={() => choose(i)}
      >
        <span class="num" aria-hidden="true">{i + 1}</span>
        <span class="check" data-status={s.key} aria-hidden="true">
          <StatusGlyph status={s.key} />
        </span>
        <span class="name">{s.name}</span>
        <span class="mark" aria-hidden="true">{i === current ? "✓" : ""}</span>
      </div>
    {/each}
  </div>
  <!-- Outside the items, so their keys and their mouse-down guard leave the typing alone. -->
  <div class="sep" role="separator"></div>
  <label class="line">
    <span class="lab" aria-hidden="true">Note</span>
    <!-- maxlength counts UTF-16 units: stricter than the core's code points (MAX_STATUS_NOTE_LEN). -->
    <input
      bind:this={line}
      bind:value={draft}
      aria-label="Status note"
      maxlength={MAX_STATUS_NOTE_LEN}
      {placeholder}
      spellcheck="false"
      autocomplete="off"
      onkeydown={linekey}
    />
  </label>
  <div class="foot" aria-hidden="true">
    <span><kbd>1</kbd>–<kbd>7</kbd> pick</span>
    <span><kbd>⇥</kbd> note</span>
    <span><kbd>↩</kbd> save</span>
    <span><kbd>esc</kbd> close</span>
  </div>
</Popover>

<style>
  .items {
    padding: var(--space-1);
  }
  .item {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: 5px var(--space-3) 5px 8px;
    border-radius: var(--radius);
    font-size: var(--text-sm);
    white-space: nowrap;
    outline: none;
    cursor: default;
  }
  /* The highlight is the focus (roving focus); a staged Blocked keeps it while the note has it. */
  .item:focus,
  .item.staged {
    background: var(--surface-selected);
  }
  .num {
    min-width: 1ch;
    font-family: var(--font-mono);
    color: var(--text-muted);
    text-align: right;
  }
  /*
    The row check's looks, inert: To do, In progress, waiting (dashed, its glyph), Blocked (dashed
    rose, the circle-slash) and Done. A copy
    of TaskRow's `.check` rules (the row's button keeps its own border, which AC-17 reads): change
    both together.
  */
  .check {
    display: grid;
    place-items: center;
    width: 17px;
    height: 17px;
    box-sizing: border-box;
    border: var(--glyph-stroke) solid var(--text-faint);
    border-radius: 5px;
    color: transparent;
  }
  .check[data-status="done"] {
    background: var(--done-check);
    border-color: var(--done-check);
    color: var(--surface);
  }
  .check[data-status="doing"] {
    border-color: var(--accent);
    border-width: 1.75px;
  }
  .check[data-status="doing"] :global(svg) {
    display: none;
  }
  .check[data-status="doing"]::after {
    content: "";
    width: 7px;
    height: 7px;
    border-radius: 2px;
    background: var(--accent);
  }
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"]) {
    border-style: dashed;
    border-color: var(--text-muted);
    color: var(--text-muted);
  }
  .check[data-status="blocked"] {
    border-style: dashed;
    border-color: var(--link-blocked);
    color: var(--link-blocked);
  }
  .name {
    flex: 1;
  }
  .mark {
    min-width: 1ch;
    margin-left: var(--space-2);
    color: var(--accent);
    text-align: center;
  }
  .sep {
    height: 1px;
    margin: 0 var(--space-2);
    background: var(--separator);
  }
  .line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-1);
    padding: 5px var(--space-3) 5px 8px;
    border-radius: var(--radius);
    font-size: var(--text-sm);
  }
  .line:focus-within {
    background: var(--surface-hover);
  }
  .lab {
    flex: none;
    color: var(--text-muted);
  }
  /* No focus ring: the caret and the line's tint are the cue, as in the link popover. */
  input {
    all: unset;
    flex: 1;
    min-width: 0;
    color: var(--text);
  }
  input::placeholder {
    color: var(--text-faint);
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    padding: 0 var(--space-3) var(--space-2);
    color: var(--text-faint);
    font-size: var(--text-2xs);
  }
</style>

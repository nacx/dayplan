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
  The status picker: a menu of the seven statuses, hung from a task's check. Each item shows its
  number key, the status's check and name, and a tick on the task's current status. The focus
  roves over the items, starting on the current one, and the focused item is the highlighted one.
  1–7 choose at once; ↑/↓ (no wrap), Home and End move; Enter or a click chooses; Esc or a press
  outside closes it (Popover). While it is open, no key but Esc reaches the rest of the app, not
  even a modified one (⌘⌫ must not delete the task behind it); only the keys it uses are
  prevented. Choosing the current status only closes it; any other is handed to the owner, which
  applies it and removes the menu (the focus then goes back to `restore`).
-->
<script lang="ts">
  import { onMount } from "svelte";
  import type { Phase, Task } from "../../gen/dayplan/v1/planner_pb";
  import { STATUSES, statusInfo } from "../status";
  import Popover from "./Popover.svelte";
  import StatusGlyph from "./StatusGlyph.svelte";

  let {
    task,
    anchor,
    restore,
    onchoose,
    onclose,
  }: {
    /** The task whose status is picked. */
    task: Task;
    /** The element the menu hangs from (the task's check). */
    anchor: HTMLElement;
    /** Where the focus goes back to when the menu is removed (the task's row). */
    restore: HTMLElement;
    /**
     * A status other than the current one was chosen: the owner applies it and removes the menu.
     */
    onchoose: (phase: Phase) => void;
    /** Esc, a press outside or the current status: the owner removes the menu. */
    onclose: () => void;
  } = $props();

  /** The index of the task's current status in the menu. */
  const current = $derived(STATUSES.indexOf(statusInfo(task.phase)));
  /** The highlighted (and focused) item. */
  let hi = $state(0);
  let items: HTMLDivElement[] = $state([]);

  onMount(() => {
    hi = current;
    items[hi]?.focus();
  });

  /** Highlights item `i` (clamped to the menu) and moves the focus to it. */
  function highlight(i: number) {
    hi = Math.max(0, Math.min(STATUSES.length - 1, i));
    items[hi]?.focus();
  }

  function choose(i: number) {
    if (i === current) onclose();
    else onchoose(STATUSES[i].phase);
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
    else if (e.key !== "Tab") return; // Tab is swallowed: the focus stays in the menu.
    e.preventDefault();
  }
</script>

<Popover {anchor} {restore} {onclose} role="menu" label="Status of {task.title}">
  <!-- The keys bubble up from the focused item; the menu (Popover's root) owns the items. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="items" onkeydown={keydown} onmousedown={(e) => e.preventDefault()}>
    {#each STATUSES as s, i (s.key)}
      <!-- The keyboard equivalents of a click are the menu's keys (Enter, 1–7). -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div
        bind:this={items[i]}
        class="item"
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
  /* The highlight is the focus (roving focus). */
  .item:focus {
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
</style>

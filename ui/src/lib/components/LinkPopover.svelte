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
  The link popover (`l`): links the task to another one, as Blocked by (hard, the default) or
  Depends on (soft), with Tab or a click switching the kind. The filter searches unfinished tasks
  of any day by title (the viewed day's tasks when empty), closest days first; results replace
  the list as they arrive, and until then the previous list stays. ↑/↓ move the highlight and
  Enter or a click applies it: a task already linked with the chosen kind is unlinked (toggle),
  any other is linked, replacing an existing link. Tasks that would close a cycle of blocked-by
  links are shown disabled. It stays open for more links, with the filter cleared; Esc closes it.
-->
<script lang="ts">
  import type { Attachment } from "svelte/attachments";
  import { untrack } from "svelte";
  import {
    LinkKind,
    LinkRole,
    type LinkCandidate,
    type Task,
  } from "../../gen/dayplan/v1/planner_pb";
  import { otherDayLabel } from "../day";
  import { isLinkToggle } from "../linking.svelte";
  import { roleLabel } from "../links";
  import type { TaskStore } from "../stores/tasks.svelte";
  import Popover from "./Popover.svelte";

  /** The kinds of the switch, in order, with the role the link takes on the task. */
  const KINDS = [
    { kind: LinkKind.BLOCKED_BY, role: LinkRole.BLOCKED_BY, label: "Blocked by" },
    { kind: LinkKind.DEPENDS_ON, role: LinkRole.DEPENDS_ON, label: "Depends on" },
  ] as const;

  /** Longest filter, as the API's (characters). */
  const MAX_QUERY_LEN = 1000;

  let {
    store,
    task,
    anchor,
    day,
    onclose,
  }: {
    store: TaskStore;
    /** The task being linked: the dependent of the links made here. */
    task: Task;
    /** The task's row. */
    anchor: HTMLElement;
    /** The day shown: candidates on it show no day, and an empty filter lists its tasks. */
    day: Date;
    onclose: () => void;
  } = $props();

  let kind = $state.raw<(typeof KINDS)[number]>(KINDS[0]);
  let query = $state("");
  let candidates = $state.raw<LinkCandidate[]>([]);
  /** Whether any search has answered (no "No matching tasks" before the first answer). */
  let answered = $state(false);
  /** The highlighted candidate's task ID; the first candidate when null or gone. */
  let activeId = $state<string | null>(null);

  // The search keys on the task's content, not on the object: predicted task objects are
  // rebuilt on every render, and a derived value only changes when its value does.
  const taskId = $derived(task.id);
  const dayTime = $derived(day.getTime());
  const linksKey = $derived(task.links.map((l) => `${l.role}:${l.taskId}`).join(","));
  const active = $derived(
    Math.max(
      0,
      candidates.findIndex((c) => c.task?.id === activeId),
    ),
  );
  const listId = $derived(`link-candidates-${task.id}`);
  const optionId = (id: string) => `link-option-${id}`;

  // Search as the user types, and again when the task's links change (a link made here changes
  // which candidates would close a cycle). The latest search wins; a superseded or failed one
  // (null) keeps the list shown. Closing the popover aborts the search in flight.
  $effect(() => {
    const id = taskId;
    const q = query.trim();
    const near = new Date(dayTime);
    void linksKey;
    const search = new AbortController();
    untrack(() => store.searchCandidates(id, q, near, search.signal)).then((found) => {
      if (!found) return;
      candidates = found;
      answered = true;
    });
    return () => search.abort();
  });

  // Keep the highlighted candidate in sight.
  $effect(() => {
    const c = candidates[active];
    if (c?.task)
      document.getElementById(optionId(c.task.id))?.scrollIntoView?.({ block: "nearest" });
  });

  /** How the task is linked to `id` now (the role read from the task), if it is. */
  function roleOf(id: string): LinkRole | undefined {
    return store.linksOf(task.id).find((l) => l.taskId === id)?.role;
  }

  /** Linking to `c` with the chosen kind would close a cycle (an unlink never does). */
  function disabled(c: LinkCandidate): boolean {
    return kind.kind === LinkKind.BLOCKED_BY && c.createsCycle && roleOf(c.task!.id) !== kind.role;
  }

  /** Links to `c` with the chosen kind, or unlinks it when it's already linked that way. */
  function choose(c: LinkCandidate | undefined) {
    if (!c?.task || disabled(c)) return;
    if (roleOf(c.task.id) === kind.role) store.unlink(task.id, c.task.id);
    else store.link(task.id, c.task.id, kind.kind);
    query = "";
    activeId = null;
  }

  function toggleKind() {
    kind = kind === KINDS[0] ? KINDS[1] : KINDS[0];
  }

  function move(by: number) {
    if (candidates.length === 0) return;
    const i = Math.min(Math.max(active + by, 0), candidates.length - 1);
    activeId = candidates[i].task?.id ?? null;
  }

  // Keys stay in the popover: the list's and the app's keys don't see them.
  function keydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    switch (e.key) {
      case "Tab":
        toggleKind();
        break;
      case "ArrowDown":
        move(1);
        break;
      case "ArrowUp":
        move(-1);
        break;
      case "Enter":
        choose(candidates[active]);
        break;
      default:
        return;
    }
    e.preventDefault();
    e.stopPropagation();
  }

  const focusOnMount: Attachment<HTMLInputElement> = (el) => el.focus();
  /** Pressing a control keeps the focus in the filter. */
  const keepFocus = (e: MouseEvent) => e.preventDefault();
</script>

<!-- A press on the row's own link glyph isn't outside: its click toggles the popover closed. -->
<Popover {anchor} {onclose} label="Link {task.title}" inside={(t) => isLinkToggle(t, anchor)}>
  <div class="link">
    <div class="head">
      <div class="kinds" role="radiogroup" aria-label="Link kind">
        {#each KINDS as k (k.kind)}
          <button
            type="button"
            role="radio"
            aria-checked={kind === k}
            tabindex="-1"
            onmousedown={keepFocus}
            onclick={() => (kind = k)}
          >
            {k.label}
          </button>
        {/each}
      </div>
      <kbd aria-hidden="true" title="Tab switches the kind">⇥</kbd>
    </div>
    <input
      bind:value={query}
      role="combobox"
      aria-label="Find a task"
      aria-expanded="true"
      aria-controls={listId}
      aria-autocomplete="list"
      aria-activedescendant={candidates[active]?.task
        ? optionId(candidates[active].task.id)
        : undefined}
      placeholder="Find a task"
      maxlength={MAX_QUERY_LEN}
      autocomplete="off"
      spellcheck="false"
      oninput={() => (activeId = null)}
      onkeydown={keydown}
      {@attach focusOnMount}
    />
    <ul id={listId} role="listbox" aria-label="Candidates">
      {#each candidates as c, i (c.task?.id)}
        {#if c.task}
          {@const t = c.task}
          {@const role = roleOf(t.id)}
          {@const off = disabled(c)}
          {@const other = otherDayLabel(t.day, day)}
          <!-- The keyboard equivalents (↑/↓, Enter) are the filter's keys. -->
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <li
            id={optionId(t.id)}
            role="option"
            aria-selected={i === active}
            aria-disabled={off ? "true" : undefined}
            tabindex="-1"
            class:active={i === active}
            class:off
            onmousedown={keepFocus}
            onmousemove={() => (activeId = t.id)}
            onclick={() => choose(c)}
          >
            <span class="title">{t.title}</span>
            {#if other}
              <span class="day">{other}</span>
            {/if}
            {#if off}
              <span class="note">would create a cycle</span>
            {:else if role !== undefined}
              <span class="note linked">{roleLabel(role)}</span>
            {/if}
          </li>
        {/if}
      {/each}
    </ul>
    {#if answered && candidates.length === 0}
      <p class="none">No matching tasks</p>
    {/if}
  </div>
</Popover>

<style>
  .link {
    display: flex;
    flex-direction: column;
    width: 340px;
    max-width: 100%;
    padding: var(--space-2);
    box-sizing: border-box;
    font-size: var(--text-sm);
    line-height: var(--line);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  /* A two-way switch: the chosen kind is the one on a surface. */
  .kinds {
    display: flex;
    gap: 2px;
    padding: 2px;
    border-radius: var(--radius);
    background: var(--surface-hover);
  }
  .kinds button {
    all: unset;
    padding: 2px var(--space-2);
    border-radius: var(--radius);
    color: var(--text-muted);
    transition:
      background var(--motion-fast) var(--ease),
      color var(--motion-fast) var(--ease);
  }
  .kinds button[aria-checked="true"] {
    background: var(--surface);
    color: var(--text);
    box-shadow: 0 0 0 1px var(--separator);
  }
  /* The key cap (global style), pushed right, slimmer and fainter. */
  kbd {
    margin: 0 0 0 auto;
    padding: 1px 5px;
    color: var(--text-faint);
  }
  /* No focus ring: the caret is the cue, as in the command bar. */
  input {
    all: unset;
    margin: var(--space-2) var(--space-1) var(--space-1);
    color: var(--text);
    font-size: var(--text-md);
  }
  input::placeholder {
    color: var(--text-faint);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    max-height: 280px;
    overflow-y: auto;
  }
  li {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    padding: 5px var(--space-2);
    border-radius: var(--radius);
    color: var(--text);
    cursor: default;
  }
  li.active {
    background: var(--surface-selected);
  }
  li.off {
    color: var(--text-faint);
  }
  li.off.active {
    background: var(--surface-hover);
  }
  .title {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .day,
  .note {
    flex: none;
    color: var(--text-faint);
    white-space: nowrap;
  }
  .note {
    margin-left: auto;
    font-size: 11.5px;
  }
  .linked {
    color: var(--accent);
  }
  .none {
    margin: var(--space-1) var(--space-2);
    color: var(--text-muted);
  }
</style>

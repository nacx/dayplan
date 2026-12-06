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
  The command bar on top of every view: type to add a task to the view's day, or start with `/`
  to filter every view in place (Filter). Esc clears it; ↓ and ↑ leave it for the rows. A view
  that nests (the list, ADR 0019) hears Tab and Shift+Tab while adding (`onindent`); a key the
  bar can't act on nudges it (`nudge`).
-->
<script lang="ts">
  import type { Filter } from "../filter.svelte";
  import { shake } from "../motion";
  import { MAX_TITLE_LEN } from "../stores/tasks.svelte";

  let {
    filter,
    dayName,
    matches,
    reachable = matches,
    onsubmit,
    onindent,
    onfocus,
    onleave,
    onclear,
  }: {
    filter: Filter;
    /** How the day reads in a sentence: "today", "Fri, Dec 4". */
    dayName: string;
    /** How many tasks match the filter (the preview's count). */
    matches: number;
    /** How many rows ↓/Enter can reach (default `matches`; a grid's are the focused day's). */
    reachable?: number;
    /** Enter with `title` (not filtering). */
    onsubmit: (title: string) => void;
    /** Tab (`outdent` false) or Shift+Tab while adding; unset, Tab keeps its browser meaning. */
    onindent?: (outdent: boolean) => void;
    /** The bar took the focus. */
    onfocus: () => void;
    /** ↓/Enter (to the first row) or ↑ (to the last) left the bar. */
    onleave: (to: "first" | "last") => void;
    /**
     * Esc cleared a filter or an empty bar (not a new task's text): the view's other filters
     * (the priority filter) clear too.
     */
    onclear?: () => void;
  } = $props();

  let input: HTMLInputElement;
  let form: HTMLFormElement;
  /** The last nudge, so the next one can cancel it. */
  let shaking: Animation | undefined;

  /** Puts the caret in the bar. */
  export function focus() {
    input.focus();
  }

  /** Shakes the bar: a key had nothing to act on there. */
  export function nudge() {
    shaking?.cancel();
    shaking = shake(form);
  }

  // Optimistic: the task shows at once and the bar stays focused for the next one. With a
  // filter, Enter goes to the first match instead.
  function submit(e: SubmitEvent) {
    e.preventDefault();
    if (filter.filtering) {
      if (reachable === 0) return;
      input.blur();
      onleave("first");
      return;
    }
    onsubmit(filter.draft);
    filter.draft = "";
  }

  /**
   * Keys on the bar: ↓ goes to the first row (also while filtering), ↑ on an empty bar to the
   * last one, and Esc clears the bar (text and filter) but keeps it focused: the bar, empty and
   * ready to type, is where a run of Esc presses always ends. Esc on a filter or an empty bar
   * also runs `onclear` (the priority filter); Esc on a new task's text only clears the text.
   */
  function keydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    if (e.key === "Tab" && onindent && !filter.filtering) {
      e.preventDefault();
      onindent(e.shiftKey);
      return;
    }
    if (e.key === "Escape") {
      e.preventDefault();
      const typing = !filter.filtering && filter.draft !== "";
      filter.clear();
      if (!typing) onclear?.();
      return;
    }
    if (e.key === "Backspace" && filter.filtering && !filter.draft) {
      e.preventDefault();
      filter.clear();
      return;
    }
    let to: "first" | "last";
    if (e.key === "ArrowDown" && (!filter.draft || filter.filtering)) to = "first";
    else if (e.key === "ArrowUp" && !filter.draft) to = "last";
    else return;
    e.preventDefault();
    input.blur();
    if (reachable > 0) onleave(to);
  }
</script>

<div class="cmd">
  <form bind:this={form} class="bar" onsubmit={submit}>
    <span class="icon" aria-hidden="true">
      {#if filter.filtering}
        <svg viewBox="0 0 16 16"><circle cx="7" cy="7" r="4.2" /><path d="M10.2 10.2l3 3" /></svg>
      {:else}
        <svg viewBox="0 0 16 16"><path d="M8 3.2v9.6M3.2 8h9.6" /></svg>
      {/if}
    </span>
    <input
      bind:this={input}
      bind:value={filter.draft}
      maxlength={MAX_TITLE_LEN}
      placeholder={filter.filtering ? "Filter tasks" : "Add a task, or / to filter"}
      oninput={() => {
        // A leading `/` is the filter command, not text.
        if (!filter.filtering && filter.draft.startsWith("/")) {
          filter.filtering = true;
          filter.draft = filter.draft.slice(1);
        }
      }}
      aria-label="New task"
      {onfocus}
      onkeydown={keydown}
    />
    <kbd aria-hidden="true">↵</kbd>
  </form>
  {#if filter.filtering}
    <p class="preview">
      <span>
        {filter.query ? `${matches} matching “${filter.query}”` : "Filter: type to narrow the list"}
      </span>
      <span class="hint"><kbd>Esc</kbd> clear</span>
    </p>
  {:else if filter.draft.trim()}
    <p class="preview add">
      <span>Add <b>{filter.draft.trim()}</b> to {dayName}</span>
      <span class="hint"><kbd>↵</kbd></span>
    </p>
  {/if}
</div>

<style>
  /* Above the view's content region, so it stays in reach while the content scrolls (AC-29). */
  .cmd {
    position: relative;
    z-index: 2;
    padding-top: var(--space-2);
    margin-bottom: 22px;
  }
  /* No focus ring: the caret is the cue. */
  .bar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px var(--space-4);
    border-radius: var(--radius-bar);
    background: var(--surface);
    box-shadow: var(--bar-shadow);
    font-size: var(--text-lg);
  }
  .bar input {
    all: unset;
    flex: 1;
    min-width: 0;
    color: var(--text);
  }
  .bar input::placeholder {
    color: var(--text-faint);
  }
  .icon {
    display: flex;
    flex: none;
    width: 20px;
    height: 20px;
    color: var(--accent);
  }
  svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.6px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .preview {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-2) var(--space-2) 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .preview b {
    color: var(--text);
    font-weight: 550;
    overflow-wrap: anywhere;
  }
  .hint {
    margin-left: auto;
    flex: none;
  }
</style>

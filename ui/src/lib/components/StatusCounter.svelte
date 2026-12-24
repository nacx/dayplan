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
  The status filter's control (spec unified-filters): the seven statuses in picker order, each as
  its check glyph with its count of tasks (open ones; completed ones for Done). Each status is a
  button that toggles it in or out of the filter (multi-select); the selected ones are quiet pills
  and, while any is selected, the others fade. Always shown, 0 counts included, so each keeps its
  place. Its look follows PriorityCounter's.
-->
<script lang="ts">
  import { STATUSES, type StatusKey } from "../status";
  import StatusCheck from "./StatusCheck.svelte";

  let {
    counts,
    active,
    ontoggle,
  }: {
    counts: Record<StatusKey, number>;
    /** The selected statuses; empty when the filter is off. */
    active: ReadonlySet<StatusKey>;
    /** A status was clicked (or activated from the keyboard): toggle it. */
    ontoggle: (s: StatusKey) => void;
  } = $props();

  /** "Filter by Needs follow-up: 2 tasks", singular for 1. */
  function name(key: StatusKey, status: string): string {
    const n = counts[key];
    return `Filter by ${status}: ${n} task${n === 1 ? "" : "s"}`;
  }
</script>

<span class="statuses" class:active={active.size > 0} role="group" aria-label="Filter by status">
  {#each STATUSES as s (s.key)}
    <button
      type="button"
      class="status"
      data-status={s.key}
      aria-pressed={active.has(s.key)}
      aria-label={name(s.key, s.name)}
      title={s.name}
      onclick={() => ontoggle(s.key)}
    >
      <StatusCheck status={s.key} size="small" />
      {counts[s.key]}
    </button>
  {/each}
</span>

<style>
  .statuses {
    display: inline-flex;
    align-items: center;
    gap: 1px;
    font-size: var(--text-sm);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  /* PriorityCounter's level idiom. */
  .status {
    all: unset;
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 5px;
    border-radius: var(--radius);
    cursor: default;
    transition:
      background var(--motion-fast) var(--ease),
      color var(--motion-fast) var(--ease),
      opacity var(--motion-fast) var(--ease);
  }
  .status:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .status:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .active .status:not([aria-pressed="true"]) {
    opacity: 0.4;
  }
  .active .status:not([aria-pressed="true"]):hover {
    opacity: 0.8;
  }
  .status[aria-pressed="true"] {
    background: var(--surface-selected);
    color: var(--text);
    font-weight: 600;
  }
</style>

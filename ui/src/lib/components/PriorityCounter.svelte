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
  The header's per-priority counter, and the priority filter's control (spec priority-filter): the
  open tasks the view shows, high, medium, low and none, as dots with numbers. All four levels show
  (0 included) so they keep their places; nothing shows when all are 0, unless a level is active.
  Each level is a button that toggles its level in or out of the filter (multi-select,
  unified-filters); the active levels are quiet pills and the others fade.
-->
<script lang="ts">
  import { Priority } from "../../gen/dayplan/v1/planner_pb";
  import type { PriorityCounts } from "../priority";

  let {
    counts,
    active,
    ontoggle,
  }: {
    counts: PriorityCounts;
    /** The active levels; empty when the filter is off. */
    active: ReadonlySet<Priority>;
    /** A level was clicked (or activated from the keyboard): toggle it. */
    ontoggle: (p: Priority) => void;
  } = $props();

  const LEVELS = [
    { level: "high", priority: Priority.HIGH, label: "high", title: "High", key: "3" },
    { level: "medium", priority: Priority.MEDIUM, label: "medium", title: "Medium", key: "2" },
    { level: "low", priority: Priority.LOW, label: "low", title: "Low", key: "1" },
    { level: "none", priority: Priority.UNSPECIFIED, label: "no", title: "No", key: "0" },
  ] as const;
  const total = $derived(counts.high + counts.medium + counts.low + counts.none);

  /** "Filter by high priority: 2 open tasks", singular for 1. */
  function name(l: (typeof LEVELS)[number]): string {
    const n = counts[l.level];
    return `Filter by ${l.label} priority: ${n} open task${n === 1 ? "" : "s"}`;
  }
</script>

{#if total > 0 || active.size > 0}
  <span
    class="priorities"
    class:active={active.size > 0}
    role="group"
    aria-label="Filter by priority"
  >
    {#each LEVELS as l (l.level)}
      <button
        type="button"
        class="level"
        data-priority={l.level}
        aria-pressed={active.has(l.priority)}
        aria-label={name(l)}
        title={`${l.title} priority (${l.key})`}
        onclick={() => ontoggle(l.priority)}
      >
        <!-- None is the rows' empty ring: a stroke inside the same 7px as the dots. -->
        <svg viewBox="0 0 8 8" aria-hidden="true">
          <circle cx="4" cy="4" r={l.level === "none" ? 2.75 : 3.5} />
        </svg>
        {counts[l.level]}
      </button>
    {/each}
  </span>
{/if}

<style>
  /* Pulled back by a level's padding, so the first dot stays where the display-only one was. */
  .priorities {
    display: inline-flex;
    align-items: center;
    gap: 1px;
    margin-left: -5px;
    font-size: var(--text-sm);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  /* The App header-button idiom. */
  .level {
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
  .level:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .level:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  /* A level is active: it is a quiet pill and the others fade, but stay clickable. */
  .active .level:not([aria-pressed="true"]) {
    opacity: 0.4;
  }
  .active .level:not([aria-pressed="true"]):hover {
    opacity: 0.8;
  }
  .level[aria-pressed="true"] {
    background: var(--surface-selected);
    color: var(--text);
    font-weight: 600;
  }
  svg {
    width: 7px;
    height: 7px;
  }
  /* The same colours as the rows' dots. */
  [data-priority="high"] circle {
    fill: var(--priority-high);
  }
  [data-priority="medium"] circle {
    fill: var(--priority-med);
  }
  [data-priority="low"] circle {
    fill: var(--priority-low);
  }
  [data-priority="none"] circle {
    fill: none;
    stroke: var(--text-faint);
    stroke-width: 1.5px;
  }
</style>

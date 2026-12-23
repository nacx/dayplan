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
  The filter strip under the header (spec unified-filters, design option M-B drawn as M-A's glyph
  counter): the priority filter (PriorityCounter), a hairline, the status filter (StatusCounter),
  and Clear (disabled while nothing is selected). App shows it only when its filter icon is on. One click per value; Esc on the rows clears it too.
-->
<script lang="ts">
  import type { FilterCounts } from "../filter-rules";
  import type { TaskFilters } from "../task-filters.svelte";
  import PriorityCounter from "./PriorityCounter.svelte";
  import StatusCounter from "./StatusCounter.svelte";

  let {
    counts,
    filters,
    onclear,
  }: {
    /** Each option's count. */
    counts: FilterCounts;
    /** The priority and status filters. */
    filters: TaskFilters;
    /** Clear was clicked. */
    onclear: () => void;
  } = $props();
</script>

<div class="strip">
  <PriorityCounter
    counts={counts.priority}
    active={filters.priorities}
    ontoggle={(p) => filters.togglePriority(p)}
  />
  <span class="sep" aria-hidden="true"></span>
  <StatusCounter
    counts={counts.status}
    active={filters.statuses}
    ontoggle={(s) => filters.toggleStatus(s)}
  />
  <button
    type="button"
    class="clear"
    title="Clear filters (Esc)"
    disabled={!filters.active}
    onclick={onclear}
  >
    Clear
    <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M4 4l6 6M10 4l-6 6" /></svg>
  </button>
</div>

<style>
  .strip {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 2px 4px;
    padding: var(--space-1) var(--space-3);
    margin-bottom: var(--space-1);
    border-bottom: 1px solid var(--separator);
  }
  .sep {
    width: 1px;
    height: 14px;
    margin: 0 4px;
    background: var(--separator);
  }
  .clear {
    all: unset;
    display: inline-flex;
    align-items: center;
    gap: 3px;
    margin-left: auto;
    padding: 2px 6px;
    border-radius: var(--radius);
    font-size: var(--text-xs);
    color: var(--text-muted);
    cursor: default;
  }
  .clear:disabled {
    opacity: 0.4;
  }
  .clear:not(:disabled):hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .clear:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  svg {
    width: 10px;
    height: 10px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.5;
    stroke-linecap: round;
  }
</style>

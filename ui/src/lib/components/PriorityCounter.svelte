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
  The header's per-priority counter: the open tasks the view shows, high, medium and low, as dots
  with numbers. All three levels show (0 included) so they keep their places; nothing shows when
  all are 0. Display only: no focus, no handlers.
-->
<script lang="ts">
  import type { PriorityCounts } from "../priority";

  let { counts }: { counts: PriorityCounts } = $props();

  const LEVELS = ["high", "medium", "low"] as const;
  const total = $derived(counts.high + counts.medium + counts.low);

  /** "2 high priority open tasks", singular for 1. */
  function name(level: (typeof LEVELS)[number]): string {
    const n = counts[level];
    return `${n} ${level} priority open task${n === 1 ? "" : "s"}`;
  }
</script>

{#if total > 0}
  <span class="priorities" role="group" aria-label="Open tasks by priority">
    {#each LEVELS as level (level)}
      <!-- An image with its name, like the rows' glyphs: a bare span can't carry one. -->
      <span
        class="level"
        role="img"
        data-priority={level}
        aria-label={name(level)}
        title={name(level)}
      >
        <svg viewBox="0 0 8 8" aria-hidden="true"><circle cx="4" cy="4" r="3.5" /></svg>
        {counts[level]}
      </span>
    {/each}
  </span>
{/if}

<style>
  .priorities {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    font-size: var(--text-sm);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
    cursor: default;
  }
  .level {
    display: inline-flex;
    align-items: center;
    gap: 4px;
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
</style>

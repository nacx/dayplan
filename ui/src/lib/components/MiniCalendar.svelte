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
  A small month calendar to pick a day (the reminder picker's custom date): the month's days on a
  Monday-first grid (monthGrid), ‹ › stepping a month, days before `min` disabled, `min` itself
  marked as today and the picked day filled.
-->
<script lang="ts">
  import { addMonths, isSameDay, longDay, monthGrid, monthLabel } from "../day";

  let {
    month = $bindable(),
    selected,
    min,
    onpick,
  }: {
    /** A day of the month shown; ‹ › move it. */
    month: Date;
    /** The picked day, if any. */
    selected: Date | null;
    /** The first day that can be picked (today): earlier ones are disabled. */
    min: Date;
    onpick: (day: Date) => void;
  } = $props();

  /** The grid's days; those of the neighbouring months are blanks. */
  const days = $derived(monthGrid(month));
  /** The weekday initials over the columns, Monday first. */
  const weekdays = $derived(
    days.slice(0, 7).map((d) => d.toLocaleDateString(undefined, { weekday: "narrow" })),
  );
  const first = (d: Date) => new Date(d.getFullYear(), d.getMonth(), 1);
  /** The month shown is min's (or earlier): there's nothing to pick before it. */
  const atMin = $derived(first(month) <= first(min));
  const before = (d: Date) => d < new Date(min.getFullYear(), min.getMonth(), min.getDate());
</script>

<div class="mini">
  <div class="head">
    <button
      type="button"
      class="step"
      aria-label="Previous month"
      disabled={atMin}
      onclick={() => (month = addMonths(month, -1))}
    >
      <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M8.5 3.5 5 7l3.5 3.5" /></svg>
    </button>
    <span class="label" aria-live="polite">{monthLabel(month)}</span>
    <button
      type="button"
      class="step"
      aria-label="Next month"
      onclick={() => (month = addMonths(month, 1))}
    >
      <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M5.5 3.5 9 7l-3.5 3.5" /></svg>
    </button>
  </div>
  <div class="grid">
    {#each weekdays as w, i (i)}
      <span class="weekday" aria-hidden="true">{w}</span>
    {/each}
    {#each days as d (d.getTime())}
      {#if d.getMonth() !== month.getMonth()}
        <span></span>
      {:else}
        <button
          type="button"
          class:today={isSameDay(d, min)}
          aria-label={longDay(d)}
          aria-pressed={selected !== null && isSameDay(d, selected)}
          disabled={before(d)}
          onclick={() => onpick(d)}
        >
          {d.getDate()}
        </button>
      {/if}
    {/each}
  </div>
</div>

<style>
  .mini {
    padding: var(--space-1) var(--space-1) 2px;
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-1) var(--space-1);
  }
  .label {
    flex: 1;
    text-align: center;
    font-size: 12px;
    font-weight: 600;
    color: var(--text);
  }
  button {
    all: unset;
    border-radius: 5px;
    text-align: center;
    font-variant-numeric: tabular-nums;
    transition: background var(--motion-fast) var(--ease);
  }
  button:not(:disabled):hover {
    background: var(--surface-hover);
  }
  button:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .step {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    color: var(--text-muted);
  }
  .step:disabled {
    opacity: 0.35;
  }
  .step svg {
    width: 12px;
    height: 12px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(7, 26px);
    justify-content: center;
    gap: 2px;
  }
  .weekday {
    font-size: 10px;
    color: var(--text-faint);
    text-align: center;
  }
  .grid button {
    height: 24px;
    font-size: 11.5px;
    color: var(--text);
  }
  .grid button:disabled {
    color: var(--text-faint);
    opacity: 0.5;
  }
  .grid button.today {
    color: var(--accent);
    font-weight: 600;
  }
  .grid button[aria-pressed="true"] {
    background: var(--accent);
    color: var(--surface);
  }
</style>

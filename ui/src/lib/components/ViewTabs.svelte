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
  The view selector (ADR 0020): a "View" tab list of three glyph toggles, list, week and month,
  at the right of the header. The current view's tab is marked; each tooltip names its key.
-->
<script lang="ts">
  import type { ViewMode, ViewState } from "../view.svelte";

  let { view }: { view: ViewState } = $props();

  /** The tabs, in order: the view, its name and its key. */
  const TABS: { mode: ViewMode; name: string; key: string }[] = [
    { mode: "list", name: "List view", key: "L" },
    { mode: "week", name: "Week view", key: "W" },
    { mode: "month", name: "Month view", key: "M" },
  ];
</script>

<div class="tabs" role="tablist" aria-label="View">
  {#each TABS as t (t.mode)}
    <button
      type="button"
      role="tab"
      aria-label={t.name}
      aria-selected={view.mode === t.mode}
      title={`${t.name} (${t.key})`}
      onclick={() => view.switchTo(t.mode)}
    >
      <svg viewBox="0 0 16 16" aria-hidden="true">
        {#if t.mode === "list"}
          <path d="M3 4.5h10M3 8h10M3 11.5h10" />
        {:else if t.mode === "week"}
          <rect x="2.5" y="3" width="11" height="10" rx="1.5" />
          <path d="M6.2 3v10M9.8 3v10" />
        {:else}
          <rect x="2.5" y="3" width="11" height="10" rx="1.5" />
          <path d="M2.5 6.5h11M2.5 9.8h11M6.2 3v10M9.8 3v10" />
        {/if}
      </svg>
    </button>
  {/each}
</div>

<style>
  .tabs {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }
  button {
    all: unset;
    display: grid;
    place-items: center;
    width: 26px;
    height: 24px;
    border-radius: var(--radius);
    color: var(--text-muted);
    cursor: default;
    transition:
      background var(--motion-fast) var(--ease),
      color var(--motion-fast) var(--ease);
  }
  button:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  button:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  button[aria-selected="true"] {
    background: var(--surface-selected);
    color: var(--accent);
  }
  svg {
    width: 15px;
    height: 15px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
</style>

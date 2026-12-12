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
  The shortcuts help: a round ? fixed in the window's bottom-right corner, in the strip main's
  bottom padding keeps free in every view, and, while open, the shared popover above it listing
  the view's keyboard shortcuts by group, keys right-aligned in one column and labels in the next.
  App owns whether it is open (? and Esc are App keys; a view switch closes it). The popover takes
  no focus, so every key keeps acting on the view: it holds no controls, so it stops none (ADR 0026).
-->
<script lang="ts">
  import { shortcutsFor } from "../shortcuts";
  import type { ViewMode } from "../view.svelte";
  import Popover from "./Popover.svelte";

  let {
    mode,
    open,
    ontoggle,
    onclose,
  }: {
    /** The view whose shortcuts the panel lists. */
    mode: ViewMode;
    /** Whether the panel is shown. */
    open: boolean;
    /** The ? button was pressed. */
    ontoggle: () => void;
    /** Esc inside the panel, or a press outside it and the button. */
    onclose: () => void;
  } = $props();

  let button = $state<HTMLButtonElement>();
  const groups = $derived(shortcutsFor(mode));
  const NAMES: Record<ViewMode, string> = { list: "Day list", week: "Week", month: "Month" };
</script>

<button
  bind:this={button}
  type="button"
  class="help"
  aria-label="Keyboard shortcuts"
  aria-haspopup="dialog"
  aria-expanded={open}
  title="Keyboard shortcuts (?)"
  onclick={ontoggle}
>
  ?
</button>

{#if open && button}
  <!-- A press on the ? itself isn't outside: its click toggles the panel closed. -->
  <Popover
    anchor={button}
    {onclose}
    label="Keyboard shortcuts"
    align="end"
    inside={(t) => !!button?.contains(t)}
  >
    <div class="shortcuts">
      <div class="title">Keyboard shortcuts <span>{NAMES[mode]}</span></div>
      <div class="groups">
        {#each groups as g (g.name)}
          <section>
            <h2>{g.name}</h2>
            <dl>
              {#each g.items as s (s.keys.join() + s.label)}
                <dt>
                  {#each s.keys as k, i (i)}<kbd>{k}</kbd>{/each}
                </dt>
                <dd>{s.label}</dd>
              {/each}
            </dl>
          </section>
        {/each}
      </div>
    </div>
  </Popover>
{/if}

<style>
  /*
    Fixed to the window's corner (not to main, a centred column in the list), the same inset from
    the right and the bottom edge, inside the strip main's bottom padding keeps free
    (--corner-strip: 24px plus the inset). Below every popover.
  */
  .help {
    all: unset;
    position: fixed;
    right: var(--space-corner);
    bottom: var(--space-corner);
    z-index: calc(var(--z-popover) - 1);
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: var(--bar-shadow);
    font: 600 var(--text-sm) / 1 var(--font);
    color: var(--text-muted);
    cursor: default;
    transition: color var(--motion-fast) var(--ease);
  }
  .help:hover {
    color: var(--text);
  }
  .help:focus-visible {
    box-shadow:
      var(--bar-shadow),
      inset 0 0 0 1px var(--focus);
  }
  .help[aria-expanded="true"] {
    color: var(--accent);
  }
  .shortcuts {
    padding: var(--space-panel) var(--space-4) calc(2 * var(--space-2));
  }
  .title {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--space-4);
    margin-bottom: var(--space-3);
    font-size: var(--text-popover-title);
    font-weight: 600;
  }
  .title span {
    font-size: var(--text-2xs);
    font-weight: 400;
    color: var(--text-faint);
  }
  /*
    Two columns of groups. Each column is a key track and a label track that every group in it
    shares (subgrid), so keys right-align and labels start on one edge down the whole column.
  */
  .groups {
    display: grid;
    grid-template-columns: repeat(4, max-content);
    gap: var(--space-panel) var(--space-3);
  }
  section {
    grid-column: span 2;
    display: grid;
    grid-template-columns: subgrid;
    align-content: start;
  }
  /* The gap between the two columns of groups. */
  section:nth-child(even) {
    padding-left: calc(2 * var(--space-2));
  }
  h2 {
    grid-column: 1 / -1;
    margin: 0 0 var(--space-2);
    font-size: var(--text-3xs);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--text-faint);
  }
  dl {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: subgrid;
    row-gap: var(--space-1);
    align-items: center;
    margin: 0;
  }
  dt {
    justify-self: end;
    white-space: nowrap;
  }
  dd {
    margin: 0;
    font-size: var(--text-popover);
    white-space: nowrap;
  }
</style>

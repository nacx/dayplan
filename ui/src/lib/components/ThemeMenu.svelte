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
  The appearance menu (ADR 0027): a round button fixed in the window's bottom-right corner, beside
  the shortcuts ?, showing the current theme's glyph, and, while open, the shared popover above it
  with the three choices (System, Light, Dark), a tick on the current one. System's row also says
  what macOS shows now, quietly. The focus roves over the items, starting on the current one; ↑/↓
  (no wrap), Home and End move; Enter, Space or a click chooses; Esc or a press outside closes it
  (Popover). While it is open no key but Esc reaches the rest of the app, not even a modified one.
  Choosing hands the theme to the owner and closes the menu; the focus goes back to the button.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { THEME_NAMES, THEMES, type Effective, type Theme } from "../theme";
  import Popover from "./Popover.svelte";

  let {
    choice,
    system,
    open,
    ontoggle,
    onclose,
    onchoose,
  }: {
    /** The current choice. */
    choice: Theme;
    /** The macOS appearance, for System's hint. */
    system: Effective;
    /** Whether the menu is open (App owns it). */
    open: boolean;
    /** A click on the button. */
    ontoggle: () => void;
    /** Esc inside the menu, or a press outside it and the button. */
    onclose: () => void;
    /** A choice other than the current one was picked: the owner applies it. */
    onchoose: (t: Theme) => void;
  } = $props();

  let button = $state<HTMLButtonElement>();
  let items: HTMLDivElement[] = $state([]);
  /** The highlighted (and focused) item. */
  let hi = $state(0);
  const name = $derived(`Appearance: ${THEME_NAMES[choice]}`);

  /**
   * On open, the current choice takes the highlight and the focus. Untracked: an attachment
   * re-runs when what it reads changes, and the highlight moves on from here.
   */
  const start: Attachment = () => {
    untrack(() => highlight(THEMES.indexOf(choice)));
  };

  /** Highlights item `i` (clamped to the menu) and moves the focus to it. */
  function highlight(i: number) {
    hi = Math.max(0, Math.min(THEMES.length - 1, i));
    items[hi]?.focus();
  }

  function choose(i: number) {
    const t = THEMES[i];
    if (t !== choice) onchoose(t);
    onclose();
  }

  function keydown(e: KeyboardEvent) {
    // Esc goes on to Popover's root, which closes the menu; every other key stops here, so the
    // app's window keys never act behind the menu.
    if (e.key === "Escape") return;
    e.stopPropagation();
    if (e.isComposing || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "ArrowDown") highlight(hi + 1);
    else if (e.key === "ArrowUp") highlight(hi - 1);
    else if (e.key === "Home") highlight(0);
    else if (e.key === "End") highlight(THEMES.length - 1);
    else if (e.key === "Enter" || e.key === " ") choose(hi);
    else return;
    e.preventDefault();
  }
</script>

{#snippet glyph(t: Theme)}
  <svg viewBox="0 0 16 16" aria-hidden="true">
    {#if t === "system"}
      <circle cx="8" cy="8" r="5.5" />
      <path class="fill" d="M8 2.5a5.5 5.5 0 0 1 0 11z" />
    {:else if t === "light"}
      <circle cx="8" cy="8" r="2.6" />
      <path
        d="M8 1.8v1.4M8 12.8v1.4M1.8 8h1.4M12.8 8h1.4M3.6 3.6l1 1M11.4 11.4l1 1M3.6 12.4l1-1M11.4 4.6l1-1"
      />
    {:else}
      <path d="M12.8 9.7A5.2 5.2 0 0 1 6.3 3.2a5.2 5.2 0 1 0 6.5 6.5z" />
    {/if}
  </svg>
{/snippet}

<button
  bind:this={button}
  type="button"
  class="appearance"
  aria-label={name}
  aria-haspopup="menu"
  aria-expanded={open}
  title={name}
  onclick={ontoggle}
>
  {@render glyph(choice)}
</button>

{#if open && button}
  <!-- A press on the button itself isn't outside: its click toggles the menu closed. -->
  <Popover
    anchor={button}
    {onclose}
    role="menu"
    label="Appearance"
    align="end"
    inside={(t) => !!button?.contains(t)}
  >
    <div class="title" aria-hidden="true">Appearance</div>
    <!-- The keys bubble up from the focused item; the menu (Popover's root) owns the items. -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="items" onkeydown={keydown} onmousedown={(e) => e.preventDefault()} {@attach start}>
      {#each THEMES as t, i (t)}
        <!-- The keyboard equivalents of a click are the menu's keys (Enter, Space). -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          bind:this={items[i]}
          class="item"
          role="menuitemradio"
          aria-checked={t === choice}
          aria-label={THEME_NAMES[t]}
          tabindex="-1"
          onmousemove={() => {
            if (hi !== i) highlight(i);
          }}
          onclick={() => choose(i)}
        >
          <span class="glyph">{@render glyph(t)}</span>
          <span class="name">
            {THEME_NAMES[t]}
            {#if t === "system"}<span class="now">{THEME_NAMES[system]} now</span>{/if}
          </span>
          <span class="mark" aria-hidden="true">{t === choice ? "✓" : ""}</span>
        </div>
      {/each}
    </div>
  </Popover>
{/if}

<style>
  /*
    The shortcuts ?'s twin (ShortcutHelp's .help), fixed one button and a gap to its left, in the
    same corner strip. Below every popover.
  */
  .appearance {
    all: unset;
    position: fixed;
    right: calc(var(--space-corner) + 24px + var(--space-2));
    bottom: var(--space-corner);
    z-index: calc(var(--z-popover) - 1);
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: var(--bar-shadow);
    color: var(--text-muted);
    cursor: default;
    transition: color var(--motion-fast) var(--ease);
  }
  .appearance:hover {
    color: var(--text);
  }
  .appearance:focus-visible {
    box-shadow:
      var(--bar-shadow),
      inset 0 0 0 1px var(--focus);
  }
  .appearance[aria-expanded="true"] {
    color: var(--accent);
  }
  .appearance svg {
    width: var(--glyph);
    height: var(--glyph);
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
  svg .fill {
    fill: currentColor;
    stroke: none;
  }
  .title {
    padding: var(--space-3) var(--space-3) 0;
    font-size: var(--text-2xs);
    font-weight: 600;
    font-variant: all-small-caps;
    letter-spacing: 0.04em;
    color: var(--text-muted);
  }
  .items {
    padding: var(--space-1);
  }
  .item {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 150px;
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
  .glyph {
    display: grid;
    color: var(--text-muted);
  }
  .item[aria-checked="true"] .glyph {
    color: var(--accent);
  }
  .name {
    flex: 1;
  }
  .now {
    margin-left: var(--space-2);
    font-size: var(--text-2xs);
    color: var(--text-faint);
  }
  .mark {
    min-width: 1ch;
    margin-left: var(--space-2);
    color: var(--accent);
    text-align: center;
  }
</style>

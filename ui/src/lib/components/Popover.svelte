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
  The shared anchored popover (one look for every overlay: links, and later the date popover). It
  floats below its anchor, or above it when there's no room below, and follows it on scroll and
  resize. Esc or a press outside closes it (`onclose`); the focus goes back to the anchor if it
  was inside. It knows nothing about its content.
-->
<script lang="ts">
  import { onMount, type Snippet } from "svelte";
  import { placePopover } from "../popover";

  let {
    anchor,
    onclose,
    label,
    children,
  }: {
    /** The element the popover hangs from; it gets the focus back on close. */
    anchor: HTMLElement;
    /** Esc was pressed or the user pressed outside: the owner removes the popover. */
    onclose: () => void;
    /** The dialog's accessible name. */
    label: string;
    children: Snippet;
  } = $props();

  let el: HTMLDivElement;
  /** Whether the focus is inside: the DOM is gone by the time the popover is torn down. */
  let focused = false;
  let top = $state(0);
  let left = $state(0);

  function place() {
    const p = placePopover(
      anchor.getBoundingClientRect(),
      { width: el.offsetWidth, height: el.offsetHeight },
      { width: window.innerWidth, height: window.innerHeight },
    );
    top = p.top;
    left = p.left;
  }

  function keydown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.isComposing) return;
    e.preventDefault();
    e.stopPropagation();
    onclose();
  }

  function pointerdown(e: PointerEvent) {
    if (!el.contains(e.target as Node)) onclose();
  }

  onMount(() => {
    place();
    // The content may change size (a list narrowing as the user types): place it again.
    const resized = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(place);
    resized?.observe(el);
    return () => {
      resized?.disconnect();
      // Removed with the focus inside: give it back to where it came from, unless it has
      // already moved on.
      const lost = !document.activeElement || document.activeElement === document.body;
      if (focused && lost && anchor.isConnected) anchor.focus();
    };
  });
</script>

<svelte:window onresize={place} onscrollcapture={place} onpointerdowncapture={pointerdown} />

<div
  bind:this={el}
  class="popover"
  role="dialog"
  aria-label={label}
  tabindex="-1"
  style:top="{top}px"
  style:left="{left}px"
  onkeydown={keydown}
  onfocusin={() => (focused = true)}
  onfocusout={(e) => {
    // Without a new target the focus went nowhere (e.g. the popover is being removed).
    if (e.relatedTarget) focused = el.contains(e.relatedTarget as Node);
  }}
>
  {@render children()}
</div>

<style>
  .popover {
    position: fixed;
    z-index: var(--z-popover);
    max-width: calc(100vw - 2 * var(--space-2));
    border-radius: var(--radius-row);
    background: var(--surface);
    box-shadow: var(--popover-shadow);
    outline: none;
    animation: appear var(--motion-fast) var(--ease);
  }
  @keyframes appear {
    from {
      opacity: 0;
    }
  }
</style>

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
  The shared anchored popover (one look for every overlay: links, the status menu, and later the
  date popover). It floats below its anchor, or above it when there's no room below, and moves up
  to stay in the window when there's room on neither side (placePopover); it follows the anchor
  on scroll, on resize and while a box around it changes size (a week column widening). Esc or a
  press outside closes it (`onclose`), unless `inside` claims the press (the anchor's own toggle,
  whose click closes it instead); the focus goes back to `restore` (the anchor by default) if it was
  inside. It is a dialog, or a menu whose items its content renders; it knows nothing else about its
  content.
-->
<script lang="ts">
  import { onMount, type Snippet } from "svelte";
  import { placePopover, type Align } from "../popover";

  let {
    anchor,
    onclose,
    label,
    role = "dialog",
    restore,
    inside,
    align = "start",
    children,
  }: {
    /**
     * The element the popover hangs from; it gets the focus back on close unless `restore` is
     * set.
     */
    anchor: HTMLElement;
    /** Esc was pressed or the user pressed outside: the owner removes the popover. */
    onclose: () => void;
    /** The popover's accessible name. */
    label: string;
    /** A dialog, or a menu (a scale-in, rounder look) whose items are the content's. */
    role?: "dialog" | "menu";
    /** Where the focus goes back to on close, when it isn't the anchor (e.g. the anchor's row). */
    restore?: HTMLElement;
    /** A press on a target for which this is true isn't an outside press (the anchor's own toggle). */
    inside?: (target: Node) => boolean;
    /** Line up with the anchor's left edge (start) or its right edge (end: an anchor at the right). */
    align?: Align;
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
      align,
    );
    top = p.top;
    left = p.left;
  }

  /**
   * The transitions running on the anchor's ancestors (a week column widening as its day takes
   * the focus): the anchor moves with them, so the popover follows it frame by frame until they
   * end. A transition elsewhere (a hover, the popover's own items) doesn't move the anchor.
   */
  const moving = new Map<EventTarget, Set<string>>(); // element → its running properties
  let frame = 0;
  const moves = (e: TransitionEvent) => e.target instanceof Node && e.target.contains(anchor);

  function start(target: EventTarget, property: string) {
    const props = moving.get(target) ?? new Set<string>();
    props.add(property);
    moving.set(target, props);
    if (!frame) frame = requestAnimationFrame(follow);
  }

  function follow() {
    place();
    frame = moving.size > 0 ? requestAnimationFrame(follow) : 0;
  }

  /**
   * The anchor-moving transitions already running when the popover mounts: the gesture that
   * opened it may also have started them (a right-click focusing another week column), and their
   * transitionrun can come before the popover listens, most often on a busy machine.
   */
  function running() {
    if (typeof CSSTransition === "undefined" || !document.getAnimations) return;
    for (const a of document.getAnimations()) {
      const target = (a.effect as KeyframeEffect | null)?.target;
      if (a instanceof CSSTransition && a.playState === "running" && target?.contains(anchor)) {
        start(target, a.transitionProperty);
      }
    }
  }

  /**
   * A size change places the popover on the next frame: placing it inside the observer's
   * callback can resize it again in the same pass, which WebKit reports as an uncaught
   * "ResizeObserver loop completed with undelivered notifications" error. Two content updates
   * landing in one frame (a view switching as a status arrives) still raise that notice; it is
   * harmless and catchUncaught (errors.svelte.ts) leaves it out.
   */
  let resizeFrame = 0;
  function resized() {
    if (resizeFrame) return;
    resizeFrame = requestAnimationFrame(() => {
      resizeFrame = 0;
      place();
    });
  }

  function transitionrun(e: TransitionEvent) {
    if (moves(e) && e.target) start(e.target, e.propertyName);
  }

  function transitionend(e: TransitionEvent) {
    if (!moves(e) || !e.target) return;
    const props = moving.get(e.target);
    props?.delete(e.propertyName);
    if (props?.size === 0) moving.delete(e.target);
  }

  function keydown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.isComposing) return;
    e.preventDefault();
    e.stopPropagation();
    onclose();
  }

  function pointerdown(e: PointerEvent) {
    const target = e.target as Node;
    if (!el.contains(target) && !inside?.(target)) onclose();
  }

  onMount(() => {
    place();
    running();
    // The content may change size (a list narrowing as the user types): place it again.
    const observer = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(resized);
    observer?.observe(el);
    return () => {
      observer?.disconnect();
      cancelAnimationFrame(frame);
      cancelAnimationFrame(resizeFrame);
      // Removed with the focus inside: give it back to where it came from, unless it has
      // already moved on.
      const lost = !document.activeElement || document.activeElement === document.body;
      const back = restore ?? anchor;
      if (focused && lost && back.isConnected) back.focus();
    };
  });
</script>

<svelte:window
  onresize={place}
  onscrollcapture={place}
  onpointerdowncapture={pointerdown}
  ontransitionruncapture={transitionrun}
  ontransitionendcapture={transitionend}
  ontransitioncancelcapture={transitionend}
/>

<div
  bind:this={el}
  class="popover"
  {role}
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
    /* Never taller than the window (placePopover keeps it inside): the rest scrolls. */
    max-height: calc(100vh - 2 * var(--space-2));
    overflow-y: auto;
    overscroll-behavior: contain;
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
  /* A menu scales in from its corner (no motion at reduced motion: --motion-fast is 0). */
  .popover[role="menu"] {
    border-radius: 10px;
    transform-origin: top left;
    animation-name: menu-in;
  }
  @keyframes menu-in {
    from {
      opacity: 0;
      transform: scale(0.97) translateY(-2px);
    }
  }
</style>

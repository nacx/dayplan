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
  The rendered notes of an expanded row (ADR 0023): the task's Markdown as sanitized elements, in
  place of the notes field. A click or Enter edits them, Esc or Shift+Enter closes the row, links
  open outside the app, and task-list checkboxes toggle their line of the notes.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { renderNotes } from "../markdown";

  interface Props {
    /** The task's notes, as stored (Markdown). */
    notes: string;
    /** Take keyboard focus (now, or as soon as mounted); call onfocused once done. */
    focus: boolean;
    /** Keyboard focus was taken after `focus` asked for it. */
    onfocused: () => void;
    /** A click on the text or Enter: edit the raw notes. */
    onstartedit: () => void;
    /** Esc or Shift+Enter: collapse the row. */
    onclose: () => void;
    /** The task-list checkbox of source line `line` (0-based) was clicked. */
    ontick: (line: number) => void;
    /** A link to `url` was activated: open it outside the app. */
    onopen: (url: string) => void;
    /** The pointer went down (true) or up (false) inside the notes. */
    onpointer: (down: boolean) => void;
  }

  let { notes, focus, onfocused, onstartedit, onclose, ontick, onopen, onpointer }: Props =
    $props();

  let root: HTMLDivElement;

  // The notes render again whenever they change (an edit, another client, an undo, a toggle). A
  // focused link or checkbox goes away with the old nodes, so the focus stays on the notes.
  const render: Attachment<HTMLDivElement> = (node) => {
    const nodes = renderNotes(notes);
    untrack(() => {
      const inside = node.contains(document.activeElement);
      node.replaceChildren(nodes);
      if (inside && !node.contains(document.activeElement)) node.focus();
    });
  };

  // Asked to, the notes take the keyboard focus, now or once mounted.
  $effect(() => {
    if (!focus) return;
    untrack(() => {
      root.focus();
      onfocused();
    });
  });

  /** Whether some text inside the notes is selected (a drag selected it: not a click to edit). */
  function selecting(): boolean {
    const sel = getSelection();
    return !!sel && !sel.isCollapsed && root.contains(sel.anchorNode);
  }

  /** The link the event happened in, if any. */
  function linkOf(e: Event): HTMLAnchorElement | null {
    const link = e.target instanceof Element ? e.target.closest("a") : null;
    return link && root.contains(link) ? link : null;
  }

  function click(e: MouseEvent) {
    const target = e.target instanceof Element ? e.target : null;
    const link = linkOf(e);
    if (link) {
      // The app's own window never navigates (a modifier click neither): links open outside it.
      e.preventDefault();
      onopen(link.href);
    } else if (target instanceof HTMLInputElement && target.classList.contains("tick")) {
      // The notes render the new state from the toggled source.
      e.preventDefault();
      ontick(Number(target.dataset.line));
    } else if (!selecting()) {
      onstartedit();
    }
  }

  // A middle click opens a link outside too, rather than in a new window of the app.
  function auxclick(e: MouseEvent) {
    const link = linkOf(e);
    if (!link) return;
    e.preventDefault();
    if (e.button === 1) onopen(link.href);
  }

  // No native menu over a link: its "Open Link" would navigate the app's own window, past the
  // click handlers. Selected text elsewhere keeps the menu, so copying still works.
  function contextmenu(e: MouseEvent) {
    if (linkOf(e)) e.preventDefault();
  }

  function keydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    const plain = !e.metaKey && !e.ctrlKey && !e.altKey;
    if (e.key === "Escape" || (e.key === "Enter" && e.shiftKey && plain)) {
      e.preventDefault();
      onclose();
    } else if (e.key === "Enter" && !e.shiftKey && plain && e.target === root) {
      e.preventDefault();
      onstartedit();
    } else if (
      (e.key === "Enter" || e.key === " ") &&
      e.target instanceof Element &&
      e.target.closest("a")
    ) {
      // On a focused link only Enter activates natively (a click); Space would scroll, so it does
      // nothing. The list's Enter and Space don't run.
      if (e.key === " ") e.preventDefault();
      e.stopPropagation();
    }
  }

  // The row stays draggable from its title; pressing inside the notes selects text instead.
  function pointerdown() {
    onpointer(true);
    const done = new AbortController();
    const up = () => {
      done.abort();
      onpointer(false);
    };
    window.addEventListener("pointerup", up, { once: true, signal: done.signal });
    window.addEventListener("pointercancel", up, { once: true, signal: done.signal });
  }
</script>

<!-- A focusable group: Enter edits like a click, Esc and Shift+Enter close (keydown). -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
  bind:this={root}
  class="notes-view"
  role="group"
  aria-label="Notes"
  tabindex="-1"
  onclick={click}
  onauxclick={auxclick}
  oncontextmenu={contextmenu}
  onkeydown={keydown}
  onpointerdown={pointerdown}
  {@attach render}
></div>

<style>
  /*
    Option C, the margin rule (docs/design.md): quiet prose in the row's type, headings in the
    header's label style, underlined links, and code and wide tables that scroll inside the notes
    so they never widen the row. The elements come from renderNotes, so the rules are :global
    under the notes root.
  */
  .notes-view {
    min-width: 0;
    overflow-wrap: anywhere;
    outline: none;
    cursor: text;
    /* Text inside the draggable row: a press and drag selects it rather than dragging the row. */
    -webkit-user-select: text;
    user-select: text;
    -webkit-user-drag: none;
    /* Rendering and editing swap in place with a short fade (none under reduced motion). */
    animation: notes-in var(--motion-fast) var(--ease);
  }
  @keyframes notes-in {
    from {
      opacity: 0.4;
    }
  }
  /*
    Never wait (AC-20): the browser styles and lays out only the blocks near the viewport, so long
    notes render within the budget. Each top-level block then contains its paint and its children's
    margins, so top-level lists start 3px further left (their task boxes sit 3px outside the
    indent), and margins at a quote's or list's edge are dropped rather than collapsing through.
  */
  .notes-view > :global(*) {
    content-visibility: auto;
    contain-intrinsic-size: auto 20px;
  }
  .notes-view > :global(:first-child) {
    margin-top: 0;
  }
  .notes-view > :global(:last-child) {
    margin-bottom: 0;
  }
  .notes-view :global(:is(p, ul, ol, blockquote, pre, table, hr)) {
    margin: 0 0 var(--space-2);
  }
  .notes-view :global(:is(ul, ol)) {
    padding-left: 18px;
  }
  .notes-view :global(li > :is(ul, ol)) {
    margin: 0;
  }
  /* The contained blocks (above) keep their look. */
  .notes-view > :global(:is(ul, ol)) {
    margin-left: -3px;
    padding-left: 21px;
  }
  .notes-view :global(blockquote > :first-child) {
    margin-top: 0;
  }
  .notes-view :global(blockquote > :last-child),
  .notes-view > :global(:is(ul, ol) > li:last-child > :last-child) {
    margin-bottom: 0;
  }
  /* Headings, every level: the date header's label. */
  .notes-view :global(:is(h1, h2, h3, h4, h5, h6)) {
    margin: var(--space-3) 0 var(--space-1);
    font-size: var(--text-sm);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-muted);
  }
  .notes-view :global(a) {
    color: var(--text);
    text-decoration: underline;
    text-decoration-color: var(--text-faint);
    text-underline-offset: 2px;
    cursor: default;
  }
  .notes-view :global(a:hover) {
    color: var(--accent);
    text-decoration-color: var(--accent);
  }
  /* A link whose target isn't allowed: its text, not clickable. */
  .notes-view :global(.dead) {
    color: var(--text-muted);
  }
  .notes-view :global(code) {
    padding: 1px var(--space-1);
    border-radius: 4px;
    background: var(--surface-hover);
    font-family: var(--font-mono);
    font-size: 0.92em;
  }
  .notes-view :global(pre) {
    overflow-x: auto;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius);
    background: var(--surface-hover);
    font-family: var(--font-mono);
  }
  .notes-view :global(pre code) {
    padding: 0;
    background: none;
    font-size: 0.92em;
    white-space: pre;
    overflow-wrap: normal;
  }
  /* The table scrolls itself, so a wide one stays inside the notes. */
  .notes-view :global(table) {
    display: block;
    max-width: 100%;
    overflow-x: auto;
    border-collapse: collapse;
    overflow-wrap: normal;
  }
  .notes-view :global(:is(th, td)) {
    padding: 3px var(--space-3) 3px 0;
    border-bottom: 1px solid var(--separator);
    text-align: left;
    white-space: nowrap;
  }
  .notes-view :global(th) {
    font-weight: 600;
  }
  .notes-view :global(.align-center) {
    text-align: center;
  }
  .notes-view :global(.align-right) {
    text-align: right;
  }
  .notes-view :global(blockquote) {
    padding-left: var(--space-3);
    border-left: 2px solid var(--separator);
    color: var(--text-muted);
  }
  .notes-view :global(hr) {
    border: none;
    border-top: 1px solid var(--separator);
  }
  /* Task items: the row's check, smaller, in the list's indent. */
  .notes-view :global(li.task) {
    position: relative;
    list-style: none;
  }
  .notes-view :global(.tick) {
    position: absolute;
    left: -21px;
    top: 2px;
    display: grid;
    place-items: center;
    width: var(--glyph);
    height: var(--glyph);
    box-sizing: border-box;
    margin: 0;
    border: var(--glyph-stroke) solid var(--text-faint);
    border-radius: 4.5px;
    background: transparent;
    -webkit-appearance: none;
    appearance: none;
    cursor: default;
    transition:
      background var(--motion-fast) var(--ease),
      border-color var(--motion-fast) var(--ease);
  }
  .notes-view :global(.tick:hover) {
    border-color: var(--accent);
  }
  .notes-view :global(.tick:checked) {
    border-color: var(--done-check);
    background: var(--done-check);
  }
  .notes-view :global(.tick:checked::after) {
    content: "";
    width: 6px;
    height: 3.5px;
    border: solid var(--surface);
    border-width: 0 0 1.6px 1.6px;
    transform: translateY(-1px) rotate(-45deg);
  }
  .notes-view :global(li.task.done > span) {
    color: var(--text-muted);
    text-decoration: line-through;
    text-decoration-color: var(--text-faint);
  }
</style>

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

  function click(e: MouseEvent) {
    const target = e.target instanceof Element ? e.target : null;
    const link = target?.closest("a");
    if (link && root.contains(link)) {
      // The app's own window never navigates: links open outside it.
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
      // A focused link activates natively (a click); the list's Enter and Space don't run.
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
  onkeydown={keydown}
  onpointerdown={pointerdown}
  {@attach render}
></div>

<style>
  .notes-view {
    min-width: 0;
    overflow-wrap: anywhere;
    outline: none;
    cursor: text;
    /* Text inside the draggable row: a press and drag selects it rather than dragging the row. */
    -webkit-user-select: text;
    user-select: text;
    -webkit-user-drag: none;
  }
</style>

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
  The empty area below a day's rows (the list, a week column, a month card): a click opens the
  day's new-task line at the end of the day (`n` is the keyboard equivalent), and a task dropped on
  it goes to the end of the day (`drop`). It fills its column, so the whole space below the rows is
  the target. With `hint`, hovering it shows a faint "+ Add a task" row where the line will open, in
  the line's own shape (NewTaskLine); `fit` hides that hint where the area is too short to hold it.
-->
<script lang="ts">
  import type { Snippet } from "svelte";
  import type { Attachment } from "svelte/attachments";

  let {
    open,
    hint = true,
    min = "row",
    fit = false,
    drop,
    children,
  }: {
    /** A click on the area; null: the area does nothing (the list's `/` filter). */
    open: (() => void) | null;
    /** Shows the hover hint (not while the day's line is open). */
    hint?: boolean;
    /**
     * The area's least height: one row (the list: a long list still has room for the hint after
     * its last row), a gap (a week column) or a tight gap (a month card).
     */
    min?: "row" | "gap" | "tight";
    /** Hides the hint where the area is shorter than it (the grid's cells). */
    fit?: boolean;
    /** A drop target on the area (the grid's: a task dropped there goes to the end of the day). */
    drop?: Attachment<HTMLElement>;
    /** What the area shows above the hint (the list's empty-day message). */
    children?: Snippet;
  } = $props();
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
  class="area {min}"
  class:hint={hint && !!open}
  class:fit
  data-add-area
  onclick={() => open?.()}
  {@attach drop}
>
  {@render children?.()}
  <div class="ghost" aria-hidden="true">
    <span class="plus">
      <svg viewBox="0 0 14 14"><path d="M7 2.5v9M2.5 7h9" /></svg>
    </span>
    <span>Add a task</span>
  </div>
</div>

<style>
  .area {
    display: flex;
    flex-direction: column;
    flex: 1;
  }
  /* One line row (NewTaskLine's padding and line height): the hint always fits below a long list. */
  .row {
    min-height: calc(16px + var(--line) * 1em);
  }
  .gap {
    min-height: var(--space-3);
  }
  .tight {
    min-height: var(--space-2);
  }
  /*
    The hint: the new-task line's shape (NewTaskLine's row, form and plus), so a click turns it
    into the line in the same place. Faint text, the plus in the accent; it fades in, and goes at
    once when the pointer leaves.
  */
  .ghost {
    display: none;
    align-items: center;
    gap: var(--space-3);
    padding: 8px var(--space-3);
    line-height: var(--line);
    color: var(--text-faint);
  }
  .plus {
    display: flex;
    flex: none;
    width: 17px;
    height: var(--glyph);
    margin-right: calc(var(--glyph) + var(--space-3));
    color: var(--accent);
  }
  svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.6px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  @media (hover: hover) {
    .area.hint:not(.fit):hover .ghost {
      display: flex;
      animation: show var(--motion-fast) var(--ease);
    }
    /*
      A cell's area is a size container: the hint shows only where it fits (its own height: the
      padding and one line, in the cell's font). Container conditions can't read var(): 16px is
      NewTaskLine's vertical padding and 1.45 is --line (tokens.css); keep them in step.
    */
    .fit {
      container-type: size;
    }
    @container (min-height: calc(16px + 1.45em)) {
      .area.hint:hover .ghost {
        display: flex;
        animation: show var(--motion-fast) var(--ease);
      }
    }
  }
  @keyframes show {
    from {
      opacity: 0;
    }
  }
</style>

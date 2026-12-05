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
  A view's content region (calendar-views AC-29): the one part of the window that scrolls. The
  bar and the header above it and the key hints below it stay put: the app's layout is a
  window-high column, and the region takes what is left, no more than its content needs, so a
  short list has its hints right below its last row. A region with a sticky header inside it
  is given the header's height as `--sticky-top` (`<ScrollRegion --sticky-top="17px">`), so a row
  focused or scrolled into view stops below the header, not under it. A week column is a region of its own
  (`fill`), so the busy focus column scrolls without moving the other days. A task dragged near
  a region's top or bottom edge scrolls it (dnd.ts scrollOnDrag).
-->
<script lang="ts" module>
  /** Finds the shown view's regions (one, or a week's seven), to scroll them (App's reset). */
  export const REGION = "[data-region]";
</script>

<script lang="ts">
  import type { Snippet } from "svelte";
  import { scrollOnDrag } from "../dnd";

  let {
    fill = false,
    children,
  }: {
    /** Fills its column's height, its content a column too (a week day: its empty area grows). */
    fill?: boolean;
    children: Snippet;
  } = $props();
</script>

<div class="region" class:fill data-region {@attach scrollOnDrag}>
  {@render children()}
</div>

<style>
  /*
    Shrinks to the window's height left over (min-height 0 lets a flex item go below its
    content's height), and scrolls. The side and bottom padding keep the rows' tints, drop lines
    and the week's raised card clear of the clipping edge; the negative margins keep the content
    where it was.
  */
  .region {
    flex: 0 1 auto;
    min-height: 0;
    overflow: auto;
    padding: 0 var(--space-1) var(--space-2);
    margin: 0 calc(-1 * var(--space-1));
    overscroll-behavior: contain;
    scroll-padding-top: var(--sticky-top, 0px);
  }
  /* A week day's: the cell's padding is its edge, so its empty area reaches the bottom. */
  .region.fill {
    flex: 1 1 auto;
    display: flex;
    flex-direction: column;
    padding-bottom: 0;
  }
</style>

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
  A view's paged content (swipe paging, ADR 0021): the live page, and while a page turns, its
  neighbour (the peek) beside it, both moving with the pager's offset. page(0) is the live page;
  page(±1) the peek. fill: grow to the height left over (week columns); otherwise shrink to
  content (list, month), as the wrapped region did.
-->
<script lang="ts">
  import type { Snippet } from "svelte";
  import type { Pager } from "../pager.svelte";
  import type { PageDir } from "../view.svelte";

  let {
    pager,
    fill = false,
    live = $bindable(),
    page,
  }: {
    /** The page turn this track shows. */
    pager: Pager;
    /** Fills its column's height (the week's columns); otherwise shrinks to its content. */
    fill?: boolean;
    /** The live page's pane, for the view's flip and focus lookups. */
    live?: HTMLElement;
    /** A page's content: 0 the live page, ±1 the peek. */
    page: Snippet<[PageDir | 0]>;
  } = $props();
</script>

<div class="track" class:fill>
  <div
    class="slide"
    style:transform={pager.offset ? `translateX(${pager.offset}px)` : undefined}
    {@attach (el) => pager.bind(el)}
  >
    <div class="pane" data-page="live" bind:this={live}>
      {@render page(0)}
    </div>
    {#if pager.peek}
      <!--
        The neighbour, one slide distance away (past the clip edge): content only, inert and out
        of flow, so the track's height stays the live page's.
      -->
      <div
        class="pane peek"
        data-page="peek"
        inert
        aria-hidden="true"
        style:left="calc({pager.peek} * (100% + 2 * var(--space-1)))"
      >
        {@render page(pager.peek)}
      </div>
    {/if}
  </div>
</div>

<style>
  /*
    The track takes the flex role of the region it wraps (AC-29): it shrinks to its content
    (list, month), or with fill grows to the height left over (the week's columns). Every level is
    a column that can shrink below its content (min-height 0), so the region inside still scrolls
    and the week still fills the window.
  */
  .track,
  .slide,
  .pane {
    display: flex;
    flex-direction: column;
    flex: 0 1 auto;
    min-height: 0;
  }
  .fill,
  .fill .slide,
  .fill .pane {
    flex: 1 1 auto;
  }
  /*
    A moving page never adds a horizontal scroll: the track clips its sides. Like ScrollRegion, it
    bleeds --space-1 past its parent on each side, so the rows' tints, drop lines and the week's
    raised card keep their room and aren't cut at the clip edge. Only the sides clip: the wide
    week card's shadow still falls below the track.
  */
  .track {
    overflow-x: clip;
    margin-inline: calc(-1 * var(--space-1));
    padding-inline: var(--space-1);
  }
  /* The slide wrapper: it moves the live page and its neighbour together. */
  .slide {
    position: relative;
  }
  /* The peek: beside the live page, as tall as it, cut at its height. */
  .peek {
    position: absolute;
    top: 0;
    width: 100%;
    height: 100%;
    overflow: hidden;
  }
</style>

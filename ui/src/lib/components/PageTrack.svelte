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
    pager: _pager,
    fill: _fill = false,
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

<div bind:this={live}>
  {@render page(0)}
</div>

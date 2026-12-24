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
  A status's check, inert (decorative): the row check's looks for To do, In progress (an accent
  square), the waiting statuses (dashed, their glyph), Blocked (dashed rose, the circle-slash) and
  Done (filled, the tick). Used by the status picker's items and the status filter (unified-filters).
  TaskRow's interactive check keeps its own copy of these rules (its button carries hover, focus and
  aria-checked): change both together.
-->
<script lang="ts">
  import type { StatusKey } from "../status";
  import StatusGlyph from "./StatusGlyph.svelte";

  let {
    status,
    size = "row",
  }: {
    /** The status whose check to draw. */
    status: StatusKey;
    /** "row" is the row check's 17px; "small" is 13px, for the filter strip. */
    size?: "row" | "small";
  } = $props();
</script>

<span class="check" class:small={size === "small"} data-status={status} aria-hidden="true">
  <StatusGlyph {status} />
</span>

<style>
  .check {
    display: grid;
    place-items: center;
    width: 17px;
    height: 17px;
    box-sizing: border-box;
    border: var(--glyph-stroke) solid var(--text-faint);
    border-radius: 5px;
    color: transparent;
    flex: none;
  }
  .check[data-status="done"] {
    background: var(--done-check);
    border-color: var(--done-check);
    color: var(--surface);
  }
  .check[data-status="doing"] {
    border-color: var(--accent);
    border-width: 1.75px;
  }
  .check[data-status="doing"] :global(svg) {
    display: none;
  }
  .check[data-status="doing"]::after {
    content: "";
    width: 7px;
    height: 7px;
    border-radius: 2px;
    background: var(--accent);
  }
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"]) {
    border-style: dashed;
    border-color: var(--text-muted);
    color: var(--text-muted);
  }
  .check[data-status="blocked"] {
    border-style: dashed;
    border-color: var(--link-blocked);
    color: var(--link-blocked);
  }
  /* The filter strip's size: the same looks, scaled to 13px with a 9px glyph. */
  .small {
    width: 13px;
    height: 13px;
    border-radius: 4px;
  }
  .small :global(svg) {
    width: 9px;
    height: 9px;
  }
  .small[data-status="doing"]::after {
    width: 5px;
    height: 5px;
    border-radius: 1.5px;
  }
</style>

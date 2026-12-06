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
  The glyph inside a status check, shared by the task row and the status picker: a waiting
  status draws its own (a speech bubble, an eye, a return arrow), Blocked the circle-slash of the
  link blocker, every other status the tick.
  It is decorative and takes the check's color; the check around it decides whether it shows.
-->
<script lang="ts">
  import type { StatusInfo } from "../status";

  let { status }: { /** The status whose glyph to draw. */ status: StatusInfo["key"] } = $props();
</script>

{#if status === "feedback"}
  <svg class="waiting" viewBox="0 0 14 14" aria-hidden="true">
    <path d="M2.5 3.5h9v6h-5l-2.5 2v-2h-1.5z" />
  </svg>
{:else if status === "review"}
  <svg class="waiting" viewBox="0 0 14 14" aria-hidden="true">
    <path d="M1.5 7s2-3.5 5.5-3.5S12.5 7 12.5 7 10.5 10.5 7 10.5 1.5 7 1.5 7z" />
    <circle cx="7" cy="7" r="1.4" />
  </svg>
{:else if status === "followup"}
  <svg class="waiting" viewBox="0 0 14 14" aria-hidden="true">
    <path d="M5 3.5 2.5 6 5 8.5" /><path d="M2.5 6H9a2.5 2.5 0 0 1 0 5H7" />
  </svg>
{:else if status === "blocked"}
  <svg class="blocked" viewBox="0 0 14 14" aria-hidden="true">
    <circle cx="7" cy="7" r="4.75" /><path d="M3.65 10.35l6.7-6.7" />
  </svg>
{:else}
  <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3.5 7.2 6 9.5l4.5-5" /></svg>
{/if}

<style>
  svg {
    width: 11px;
    height: 11px;
    fill: none;
    stroke: currentColor;
    stroke-width: 2px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* The waiting and Blocked glyphs are finer than the tick. */
  svg.waiting,
  svg.blocked {
    stroke-width: 1.6px;
  }
</style>

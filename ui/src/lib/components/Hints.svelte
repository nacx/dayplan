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
  The key hints below a view: one item per action, its key caps then a short label. Decorative
  (the keys are in docs/design.md and the controls' titles), so hidden from screen readers.
-->
<script lang="ts" module>
  /** One hint: its key caps (pressed together, or alternatives like ↑ ↓), then what it does. */
  export type Hint = { keys: string[]; label: string };
</script>

<script lang="ts">
  let { items }: { items: Hint[] } = $props();
</script>

<footer class="hints" aria-hidden="true">
  {#each items as h, i (i)}
    <span>
      {#each h.keys as k, j (j)}<kbd>{k}</kbd>{/each}
      {h.label}
    </span>
  {/each}
</footer>

<style>
  .hints {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: var(--space-1) 12px;
    margin-top: 20px;
    font-size: 12px;
    color: var(--text-muted);
  }
  .hints span {
    white-space: nowrap;
  }
</style>

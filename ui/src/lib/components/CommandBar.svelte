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
  The command bar on top of every view: type to add a task to the view's day, or start with `/`
  to filter every view in place (Filter). Esc clears it; ↓ and ↑ leave it for the rows.
-->
<script lang="ts">
  import type { Filter } from "../filter.svelte";

  let props: {
    filter: Filter;
    /** How the day reads in a sentence: "today", "Fri, Dec 4". */
    dayName: string;
    /** How many rows match the filter. */
    matches: number;
    /** Enter with `title` (not filtering). */
    onsubmit: (title: string) => void;
    /** The bar took the focus. */
    onfocus: () => void;
    /** ↓/Enter (to the first row) or ↑ (to the last) left the bar. */
    onleave: (to: "first" | "last") => void;
  } = $props();
</script>

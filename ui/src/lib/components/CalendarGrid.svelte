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
  The week or month view (ADR 0020): the command bar, the header (passed in), then a grid of day
  cells. Week: seven columns, the focused day's wide with full rows, the others compact. Month:
  a week-number column and 4–6 rows of day cards, capped at MONTH_CAP rows with "+N more". It owns
  the grid's selection and keys, the one drag monitor and the cell new-task line.
-->
<script lang="ts">
  import type { Snippet } from "svelte";
  import { dayName } from "../view.svelte";
  import CommandBar from "./CommandBar.svelte";
  import type { Filter } from "../filter.svelte";
  import type { Grace } from "../grace.svelte";
  import type { TaskStore } from "../stores/tasks.svelte";
  import type { ViewState } from "../view.svelte";

  let {
    store,
    view,
    grace,
    filter,
    today,
    header,
  }: {
    store: TaskStore;
    view: ViewState;
    grace: Grace;
    filter: Filter;
    /** The current day. */
    today: Date;
    /** The view's header, shown below the bar. */
    header: Snippet;
  } = $props();

  /** Adds a task to the end of the focused day. */
  function add(title: string) {
    const trimmed = title.trim();
    if (trimmed) store.add(trimmed, view.focused);
  }
</script>

<CommandBar
  {filter}
  dayName={dayName(view.focused, view.offset)}
  matches={0}
  onsubmit={add}
  onfocus={() => (view.selectedId = null)}
  onleave={() => {}}
/>

{@render header()}

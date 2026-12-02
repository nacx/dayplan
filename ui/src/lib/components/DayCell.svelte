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
  One day of a calendar grid: a heading button (weekday and date, or the day number), the day's
  rows as a listbox named by the long date, the month cap with "+N more", the empty area (a drop
  target that appends to the day, a click adds a task) and, when adding, a new-task line.
-->
<script lang="ts">
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import type { RowActions } from "../actions";
  import type { DropTarget } from "../dnd";

  let props: {
    day: Date;
    /** The current day: its cell holds the carried-over tasks. */
    today: Date;
    /** The day's rows: forDay, filtered. */
    rows: Task[];
    /** The most rows shown before "+N more"; null for no cap (week, or an expanded week). */
    cap: number | null;
    /** Full TaskRows (the week's focused column) rather than compact ones. */
    wide: boolean;
    /** Outside the month shown: quieter. */
    dimmed: boolean;
    selectedId: string | null;
    editingId: string | null;
    expandedId: string | null;
    /** Where a dragged task would land, if over this grid. */
    dropAt: DropTarget | null;
    /** The cell's new-task line is open. */
    adding: boolean;
    actions: RowActions;
    /** The filter, lower-cased. */
    query: string;
    /** The heading or the empty area was clicked. */
    onselectday: () => void;
    onselect: (id: string) => void;
    onedit: (id: string) => void;
    onexpand: (id: string) => void;
    /** "+N more" was clicked: expand or collapse the cell's week. */
    onexpandweek: () => void;
    /** The new-task line submitted `title`. */
    onadd: (title: string) => void;
    onaddclose: () => void;
  } = $props();
</script>

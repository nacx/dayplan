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
  import { untrack, type Snippet } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { rowActions } from "../actions";
  import { dayKey, isoWeek, toPbDate } from "../day";
  import { isTextField } from "../keys";
  import { dayName, echoes, MONTH_CAP } from "../view.svelte";
  import CommandBar from "./CommandBar.svelte";
  import DayCell from "./DayCell.svelte";
  import type { Filter } from "../filter.svelte";
  import type { Grace } from "../grace.svelte";
  import { isDone, type TaskStore } from "../stores/tasks.svelte";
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

  /** The cells shown, in grid order: each day, its key and its rows (forDay, filtered). */
  const cells = $derived(
    view.period.days.map((date) => ({
      date,
      day: dayKey(toPbDate(date)),
      rows: store.forDay(date, grace.leaving, today).filter(filter.matches),
    })),
  );
  /** The renderings that are a second one of a task shown in two cells. */
  const echoed = $derived(echoes(cells));
  /** The focused day, as a key: its cell holds the selection. */
  const focusedKey = $derived(dayKey(toPbDate(view.focused)));
  /** The focused day's rows. */
  const focusedRows = $derived(cells.find((c) => c.day === focusedKey)?.rows ?? []);
  /** The weeks of the grid, seven cells each, in order (one for the week view). */
  const weeks = $derived(
    Array.from({ length: cells.length / 7 }, (_, i) => cells.slice(i * 7, i * 7 + 7)),
  );
  /** The weekday names over the month's columns, Monday first. */
  const weekdays = $derived(
    cells.slice(0, 7).map((c) => c.date.toLocaleDateString(undefined, { weekday: "short" })),
  );
  /** The month shown (the focused day's): other days are a neighbouring month's. */
  const month = $derived(view.focused.getMonth());
  /** The month week whose cells show every row ("+N more" expanded), by its Monday; null if none. */
  let expandedWeek = $state<string | null>(null);
  // A step to another period (or a switch of view) collapses the expanded week.
  let shownPeriod: string | undefined;
  $effect.pre(() => {
    const key = `${view.mode}|${dayKey(toPbDate(view.period.from))}`;
    if (key === shownPeriod) return;
    shownPeriod = key;
    expandedWeek = null;
  });

  /** Expands the week starting `monday`, or collapses it if it is the expanded one. */
  function toggleWeek(monday: string) {
    expandedWeek = expandedWeek === monday ? null : monday;
  }

  // Esc collapses an expanded week, before anything else it would do (slice 6's key table).
  function keydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.key === "Escape" && expandedWeek !== null) {
      expandedWeek = null;
      e.preventDefault();
    }
  }

  /** The task whose title is being edited, if any (always in the focused day's cell). */
  let editingId = $state<string | null>(null);
  /** The task whose notes are shown, if any (always in the focused day's cell). */
  let expandedId = $state<string | null>(null);

  // Focusing another day (a switch of view, a step, a click on a day) selects in its cell: the
  // selected task if it shows there, else the day's first row. An edit or open notes stay behind.
  let shownFocus: string | undefined;
  $effect.pre(() => {
    const key = focusedKey;
    if (key === shownFocus) return;
    shownFocus = key;
    untrack(() => {
      if (!focusedRows.some((t) => t.id === view.selectedId)) {
        view.selectedId = focusedRows[0]?.id ?? null;
      }
      editingId = null;
      expandedId = null;
    });
  });

  /** Focuses `day`: its cell takes the selection. */
  function selectDay(day: Date) {
    view.focusDay(day);
  }

  /** Selects task `id` in `day`'s cell, focusing the day. */
  function select(day: Date, id: string) {
    view.focusDay(day);
    view.selectedId = id;
  }

  function edit(day: Date, id: string) {
    select(day, id);
    editingId = id;
  }

  function expand(day: Date, id: string) {
    select(day, id);
    expandedId = expandedId === id ? null : id;
  }

  function commit(task: Task, title: string, then: "none" | "next" | "notes") {
    editingId = null;
    if (!store.tasks.has(task.id)) return;
    // A blank title deletes the task: the selection moves off it first.
    if (!title.trim()) leave(task.id);
    actions.commit(task, title);
    if (then === "notes" && title.trim()) expandedId = task.id;
  }

  /** The task is going away: the selection moves to the next row of the focused day (or the previous one). */
  function leave(id: string) {
    const i = focusedRows.findIndex((t) => t.id === id);
    if (view.selectedId === id) {
      view.selectedId = (focusedRows[i + 1] ?? focusedRows[i - 1])?.id ?? null;
    }
    if (editingId === id) editingId = null;
  }

  /** Deletes the task, moving the selection off it. */
  function remove(task: Task) {
    leave(task.id);
    actions.remove(task);
  }

  /** A task's grace period ends; if it hides, the selection moves to the next row. */
  function hide(id: string) {
    const task = focusedRows.find((t) => t.id === id);
    if (task && isDone(task) && !store.showCompleted) leave(id);
  }

  const actions = $derived(rowActions(store, grace, hide));

  /** Adds a task to the end of the focused day. */
  function add(title: string) {
    const trimmed = title.trim();
    if (trimmed) store.add(trimmed, view.focused);
  }
</script>

<CommandBar
  {filter}
  dayName={dayName(view.focused, view.offset)}
  matches={focusedRows.length}
  onsubmit={add}
  onfocus={() => (view.selectedId = null)}
  onleave={() => {}}
/>

<svelte:window onkeydown={keydown} />

{@render header()}

{#snippet dayCell(c: (typeof cells)[number], week: string)}
  {@const isMonth = view.mode === "month"}
  <DayCell
    {store}
    day={c.date}
    {today}
    rows={c.rows}
    cap={isMonth ? MONTH_CAP : null}
    month={isMonth}
    expanded={isMonth && expandedWeek === week}
    wide={!isMonth && c.day === focusedKey}
    focused={c.day === focusedKey}
    dimmed={isMonth && c.date.getMonth() !== month}
    echoes={echoed}
    selectedId={view.selectedId}
    {editingId}
    {expandedId}
    leaving={(id) => grace.leaving.has(id) && !store.showCompleted}
    dropAt={null}
    adding={false}
    {actions}
    query={filter.query}
    onselectday={() => selectDay(c.date)}
    onselect={(id) => select(c.date, id)}
    onedit={(id) => edit(c.date, id)}
    oncommit={commit}
    oncancel={() => (editingId = null)}
    onexpand={(id) => expand(c.date, id)}
    ondelete={remove}
    onexpandweek={() => toggleWeek(week)}
    onadd={() => {}}
    onaddclose={() => {}}
  />
{/snippet}

{#if view.mode === "month"}
  <div class="grid month">
    <span class="wk"></span>
    {#each weekdays as name, i (i)}
      <span class="weekday" aria-hidden="true">{name}</span>
    {/each}
    {#each weeks as week (week[0].day)}
      <span class="wk" title="Week {isoWeek(week[0].date)}">W{isoWeek(week[0].date)}</span>
      {#each week as c (c.day)}
        {@render dayCell(c, week[0].day)}
      {/each}
    {/each}
  </div>
{:else}
  <div class="grid week">
    {#each cells as c (c.day)}
      {@render dayCell(c, cells[0].day)}
    {/each}
  </div>
{/if}

<style>
  .grid {
    margin-top: var(--space-2);
  }
  /*
    The week: seven columns, the focused one wide. Its width follows the focus with a flex-grow
    transition: a layout change the user triggers, the one exception to transform/opacity-only
    motion (design.md); --motion is 0 under reduced motion, so it snaps.
  */
  .grid.week {
    display: flex;
    align-items: stretch;
    gap: var(--space-1);
    min-height: 320px;
  }
  .grid.week > :global(.cell) {
    flex: 1 1 0;
    transition: flex-grow var(--motion) var(--ease);
  }
  .grid.week > :global(.cell.wide) {
    flex-grow: 3.2;
  }
  /*
    The month: a narrow column of ISO week numbers, then a week of day cards per row, the
    weekend's narrower.
  */
  .grid.month {
    display: grid;
    grid-template-columns: 30px repeat(5, minmax(0, 1fr)) repeat(2, minmax(0, 0.7fr));
    grid-auto-rows: auto;
    gap: var(--grid-gap);
  }
  .grid.month > :global(.cell) {
    min-height: 92px;
  }
  .weekday,
  .wk {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-faint);
    font-variant-numeric: tabular-nums;
  }
  .weekday {
    padding: 0 8px;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }
  .wk {
    padding-top: 7px;
    text-align: right;
  }
</style>

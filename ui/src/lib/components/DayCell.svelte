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
  import { onMount } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import type { RowActions } from "../actions";
  import { dayKey, isSameDay, longDay, toPbDate } from "../day";
  import { dayDropTarget, type DropTarget } from "../dnd";
  import { Reveal } from "../reveal.svelte";
  import { isDone, type TaskStore } from "../stores/tasks.svelte";
  import { capRows } from "../view.svelte";
  import AddArea from "./AddArea.svelte";
  import NewTaskLine from "./NewTaskLine.svelte";
  import ScrollRegion from "./ScrollRegion.svelte";
  import TaskRow from "./TaskRow.svelte";

  let {
    store,
    day,
    today,
    now,
    rows,
    cap,
    limit = null,
    month,
    expanded,
    wide,
    focused,
    dimmed,
    echoes,
    selectedId,
    editingId,
    expandedId,
    leaving,
    dropAt,
    adding,
    addAfter,
    more,
    actions,
    query,
    onselectday,
    onselect,
    onedit,
    oncommit,
    oncancel,
    onexpand,
    onreminder,
    ondelete,
    onstatus,
    onlink,
    onexpandweek,
    onaddopen,
    onadd,
    onaddkeydown,
    onaddclose,
    onrepeat,
  }: {
    /** The store, read for the rows' links and series. */
    store: TaskStore;
    day: Date;
    /** The current day: its cell holds the carried-over tasks. */
    today: Date;
    /** The current minute: reminder chips read it. */
    now: Date;
    /** The day's rows: forDay, filtered. */
    rows: Task[];
    /** The most rows shown before "+N more"; null for no cap (week). */
    cap: number | null;
    /**
     * The most rows rendered, with no "+N more" (a peek's week column, which shows for a slide
     * only); the heading still counts every row. Null (the default) renders them all.
     */
    limit?: number | null;
    /** A month card (the day number, "Today", the cap) rather than a week column. */
    month: boolean;
    /** The cell's week is expanded: the cap is lifted, and "+N more" collapses it. */
    expanded: boolean;
    /** Full TaskRows (the week's focused column) rather than compact ones. */
    wide: boolean;
    /** The focused (selected) day: the cell its selection and edit show in. */
    focused: boolean;
    /** Outside the month shown: quieter. */
    dimmed: boolean;
    /** The grid's echo renderings, as "<dayKey>|<id>" (view.svelte.ts echoes). */
    echoes: ReadonlySet<string>;
    selectedId: string | null;
    editingId: string | null;
    expandedId: string | null;
    /** The tasks in their grace period while completed ones are hidden. */
    leaving: (id: string) => boolean;
    /** Where a dragged task would land, if over this grid. */
    dropAt: DropTarget | null;
    /** The cell's new-task line is open. */
    adding: boolean;
    /** The row the new-task line shows below; null (or a row not shown) for the end of the cell. */
    addAfter: string | null;
    /** The keyboard selection is on "+N more" (the stop after the last shown row). */
    more: boolean;
    actions: RowActions;
    /** The filter, lower-cased. */
    query: string;
    /** The heading or the empty area was clicked. */
    onselectday: () => void;
    onselect: (id: string) => void;
    onedit: (id: string) => void;
    /** The edit of task `t` ended with `title`. */
    oncommit: (t: Task, title: string, then: "none" | "next" | "notes") => void;
    oncancel: () => void;
    onexpand: (id: string) => void;
    /** The row's reminder chip or bell, or the expanded row's reminder control, was clicked. */
    onreminder: (id: string) => void;
    /** The row's delete button was clicked. */
    ondelete: (t: Task) => void;
    /**
     * A right-click on task `id`'s check or a click on its waiting or Blocked tag: open the status
     * picker at `anchor`; a click on its note: open it with the note line focused (`note`). None
     * in an inert peek.
     */
    onstatus?: (id: string, anchor: HTMLElement, note?: boolean) => void;
    /** The row's link glyph was clicked: open or close the link popover on task `id`. */
    onlink: (id: string, anchor: HTMLElement) => void;
    /** "+N more" was clicked: expand or collapse the cell's week. */
    onexpandweek: () => void;
    /** The cell's empty area was clicked: open its new-task line. */
    onaddopen: () => void;
    /** The new-task line submitted `title`. */
    onadd: (title: string) => void;
    /** Keys the new-task line doesn't handle itself (↑, ↓, Esc). */
    onaddkeydown: (e: KeyboardEvent) => void;
    /** The new-task line was left empty. */
    onaddclose: () => void;
    /** A row's cadence or repeat glyph button was clicked: open the repeat popover on it. */
    onrepeat: (id: string) => void;
  } = $props();

  /** The cell's day, as a key: rows from an earlier day are carried over. */
  const key = $derived(dayKey(toPbDate(day)));
  /** The open tasks, shown in a narrow column's heading. */
  const open = $derived(rows.filter((t) => !isDone(t)).length);
  const weekday = $derived(day.toLocaleDateString(undefined, { weekday: "short" }));
  const isToday = $derived(isSameDay(day, today));
  /** The rows shown and the number past the cap ("+N more"), after show completed and the filter. */
  const capped = $derived(
    capRows(limit === null ? rows : rows.slice(0, limit), expanded ? null : cap),
  );
  /** A long day renders its first rows in the first frame, so a view switch shows at once. */
  const reveal = new Reveal();
  onMount(() => reveal.start());
  /** Rows past the cap, expanded or not: the cell has a "+N more" toggle. */
  const over = $derived(cap !== null && rows.length > cap);
  /** The "+N more" toggle, when the cell has one. */
  let moreEl = $state<HTMLButtonElement>();
  // The keyboard stop on "+N more" isn't a focus, so it comes into view itself, and again once
  // Enter expands the week: the toggle, now below every row, brings the rows above it along.
  $effect(() => {
    void expanded;
    if (more) moreEl?.scrollIntoView?.({ block: "nearest" });
  });
  /** The row the new-task line follows, when it shows in the cell; null puts it at the end. */
  const lineAfter = $derived(
    adding && addAfter !== null && capped.shown.some((t) => t.id === addAfter) ? addAfter : null,
  );
</script>

<section
  class="cell"
  data-day={key}
  class:wide
  class:month
  class:weekend={day.getDay() % 6 === 0}
  class:today={isToday}
  class:selected={focused}
  class:outside={dimmed}
  class:drop={dropAt?.type === "day" && dropAt.day === key}
>
  <button
    type="button"
    class="day"
    aria-label={longDay(day)}
    title={open > 0 ? `${longDay(day)} · ${open} open` : longDay(day)}
    onclick={onselectday}
  >
    {#if month}
      <!-- The 1st names its month, so a neighbouring month's days read as such. -->
      <span class="date">
        {day.getDate() === 1
          ? day.toLocaleDateString(undefined, { month: "short", day: "numeric" })
          : day.getDate()}
      </span>
      {#if isToday}<span class="now">Today</span>{/if}
    {:else}
      <span class="weekday">{weekday}</span>
      <span class="date">{day.getDate()}</span>
    {/if}
    {#if !wide && open > 0}
      <span class="open">{open}</span>
    {/if}
  </button>
  <!--
    A week column scrolls on its own under its heading (AC-29); a month card is part of the
    month's one region.
  -->
  {#if month}
    {@render content()}
  {:else}
    <ScrollRegion fill>
      {@render content()}
    </ScrollRegion>
  {/if}
</section>

{#snippet content()}
  <ul class="rows" role="listbox" aria-label={longDay(day)}>
    {#each reveal.rows(capped.shown) as task (task.id)}
      <TaskRow
        {task}
        {query}
        compact={!wide}
        slot={key}
        echo={echoes.has(`${key}|${task.id}`)}
        carried={!isDone(task) && dayKey(task.day) < key}
        drop={dropAt?.type === "row" && dropAt.id === task.id && dropAt.day === key
          ? dropAt.edge
          : null}
        selected={focused && task.id === selectedId}
        editing={focused && task.id === editingId}
        expanded={focused && task.id === expandedId}
        leaving={leaving(task.id)}
        blocked={store.blocked(task.id)}
        linked={store.linksOf(task.id).length > 0}
        links={store.linksOf(task.id)}
        resolve={(id) => store.tasks.get(id)}
        {day}
        reminder={store.reminderOf(task.id)}
        {now}
        onselect={() => onselect(task.id)}
        onedit={() => onedit(task.id)}
        oncommit={(title, then) => oncommit(task, title, then)}
        {oncancel}
        ontoggle={() => actions.cycle(task)}
        onnotes={(notes, session) => actions.saveNotes(task, notes, session)}
        onexpand={() => onexpand(task.id)}
        ondelete={() => ondelete(task)}
        onunlink={(other) => store.unlink(task.id, other)}
        onlink={(el) => onlink(task.id, el)}
        onpriority={() => actions.cyclePriority(task, 1)}
        onreminder={() => onreminder(task.id)}
        onclearreminder={() => store.clearReminder(task.id)}
        onstatus={onstatus && ((anchor, note) => onstatus(task.id, anchor, note))}
        onnote={(note) => actions.saveStatusNote(task, note)}
        repeat={store.ruleOf(task)}
        onrepeat={store.mayRepeat(task) ? () => onrepeat(task.id) : undefined}
      />
      {#if adding && task.id === lineAfter}
        {@render line()}
      {/if}
    {/each}
    {#if adding && lineAfter === null}
      {@render line()}
    {/if}
  </ul>
  {#if over}
    <button
      type="button"
      class="more"
      class:selected={more}
      bind:this={moreEl}
      aria-expanded={expanded}
      onclick={onexpandweek}
      {@attach dayDropTarget({ day: () => key })}
    >
      {expanded ? "Show less" : `+${capped.hidden} more`}
    </button>
  {/if}
  <!--
    The empty area below the rows adds a task to the day (`n` is the keyboard equivalent); a task
    dropped on it, or on "+N more", goes to the end of the day. Hovering it hints where the line
    opens, but not on a card with "+N more": the line opens above that button, the area is below.
  -->
  <AddArea
    open={onaddopen}
    hint={!adding && !over}
    min={month ? "tight" : "gap"}
    fit
    drop={dayDropTarget({ day: () => key })}
  />
{/snippet}

{#snippet line()}
  <NewTaskLine onsubmit={onadd} onkeydown={onaddkeydown} onclose={onaddclose} />
{/snippet}

<style>
  .cell {
    display: flex;
    flex-direction: column;
    min-width: 0;
    padding: var(--space-2) 6px;
    border-radius: var(--radius-row);
  }
  /* The week's focused column: a raised card that renders full rows. */
  .cell.wide {
    padding: var(--space-2) var(--space-1);
    background: var(--surface);
    box-shadow: var(--bar-shadow);
  }
  .day {
    all: unset;
    display: flex;
    align-items: baseline;
    gap: 5px;
    padding: 2px 6px;
    margin-bottom: var(--space-1);
    border-radius: var(--radius);
    font-size: var(--text-sm);
    color: var(--text-muted);
    white-space: nowrap;
    transition: background var(--motion-fast) var(--ease);
  }
  .day:hover {
    background: var(--surface-hover);
  }
  .day:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .weekday {
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }
  .date {
    font-weight: 600;
    color: var(--text);
    font-variant-numeric: tabular-nums;
  }
  .today .weekday,
  .today .date {
    color: var(--accent);
  }
  .open {
    margin-left: auto;
    font-size: 11px;
    color: var(--text-faint);
    font-variant-numeric: tabular-nums;
  }
  .outside .date {
    color: var(--text-muted);
  }
  .rows {
    list-style: none;
    margin: 0;
    padding: 0;
    min-width: 0;
  }

  /*
    The month's soft cards: rounded days on the grey ground, a hairline lift, quieter weekends,
    neighbouring-month days outlined with no fill, today outlined in the accent.
  */
  .cell.month {
    padding: var(--space-1) 3px;
    background: var(--surface);
    box-shadow: var(--card-shadow);
  }
  .cell.month.weekend {
    background: var(--surface-weekend);
  }
  .cell.month.outside {
    background: none;
    box-shadow: inset 0 0 0 1px var(--separator);
  }
  .cell.month.today {
    box-shadow: inset 0 0 0 1.5px var(--accent);
  }
  .month .day {
    gap: 6px;
    padding: 1px 5px;
    line-height: 18px;
  }
  /*
    The month's rows are denser than the week's, so a busy month fits a laptop screen (AC-28):
    a 22 px row, its 17 px check and one 18 px line of text, still a comfortable target.
  */
  .month :global(.row.compact) {
    padding: 2px 6px;
    line-height: 18px;
  }
  .month :global(.row.compact.selected::before) {
    top: 5px;
    bottom: 5px;
  }
  .month.selected .day {
    background: var(--surface-selected);
  }
  .month .date {
    font-size: var(--text-sm);
  }
  .month.outside .date {
    color: var(--text-faint);
  }
  .month.today .date {
    color: var(--accent);
  }
  .now {
    font-size: 10px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--accent);
  }
  .more {
    all: unset;
    align-self: flex-start;
    margin: 1px 0 0 3px;
    padding: 1px 6px;
    border-radius: var(--radius);
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
    transition:
      background var(--motion-fast) var(--ease),
      color var(--motion-fast) var(--ease);
  }
  .more.selected {
    background: var(--surface-selected);
    color: var(--text);
  }
  .more:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .more:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  /* A dragged task would land at the end of this day: the hover tint over the cell's ground. */
  .cell.drop,
  .cell.month.drop {
    background-image: linear-gradient(var(--surface-hover), var(--surface-hover));
  }
</style>

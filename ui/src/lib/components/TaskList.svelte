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
  One day's tasks: the command bar on top (type to add, start with `/` to filter the list in
  place), the day's header (passed in), then the tasks as a listbox. Selection and editing are
  kept by task ID, so they survive changes to the list. Keys (spec "Selection and keys"): ↑/↓
  and k/j move, `n` goes to the bar and `/` starts a filter, Enter edits (Shift+Enter in an edit
  saves and opens the notes), Shift+Enter expands or collapses the notes, Space (like a click on
  the check) moves the status open → in progress → done → open, `x` completes or reopens, `s`
  starts or stops, `p` (like a click on the dot) cycles the priority none → low → medium → high →
  none and Shift+P backwards, `l` opens the link popover on the row, Esc steps back (closes the
  notes, then leaves the row for the bar, then clears the bar) so a few presses always end at the
  empty bar, Cmd+Backspace deletes, and Alt+↑/↓ move the selected task up or down past the next
  visible row (presses in a row are one undo step). The day's own keys (←/→,
  `t`) are the app's. A task completed while completed tasks are hidden stays, dimmed, for a grace period
  (`--grace`), so a mis-click is easy to take back. Rows are dragged to a new place (dnd.ts): the
  drop reads the visible rows around it and the landing rule (order.ts) turns it into a move.
  Whenever the order changes, the rows slide to their new places (flip.ts).
-->
<script lang="ts" module>
  import type { Hint } from "./Hints.svelte";

  /** The list has shown once: a later mount is a switch back from another view. */
  let shown = false;

  /** The key hints below the list. */
  const HINTS: Hint[] = [
    { keys: ["↑", "↓"], label: "select" },
    { keys: ["↵"], label: "edit" },
    { keys: ["␣"], label: "status" },
    { keys: ["x"], label: "done" },
    { keys: ["s"], label: "start" },
    { keys: ["p"], label: "priority" },
    { keys: ["⇧", "↵"], label: "notes" },
    { keys: ["⌥", "↑", "↓"], label: "move" },
    { keys: ["l"], label: "link" },
    { keys: ["←", "→"], label: "day" },
    { keys: ["L", "w", "m"], label: "view" },
    { keys: ["/"], label: "filter" },
  ];
</script>

<script lang="ts">
  import { onMount, tick, type Snippet } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { rowActions } from "../actions";
  import { dayKey, toPbDate } from "../day";
  import { monitorTasks, type DragData, type DropTarget } from "../dnd";
  import { createFlip, reordered } from "../flip";
  import { isTextField } from "../keys";
  import { keyboardDrop, planMove, type DayTasks, type Drop } from "../order";
  import type { Filter } from "../filter.svelte";
  import type { Grace } from "../grace.svelte";
  import type { Pager } from "../pager.svelte";
  import { FIRST_ROWS, Reveal } from "../reveal.svelte";
  import { dayName as nameOfDay, type PageDir, type ViewState } from "../view.svelte";
  import { isDoing, isDone, type TaskStore } from "../stores/tasks.svelte";
  import CommandBar from "./CommandBar.svelte";
  import Hints from "./Hints.svelte";
  import LinkPopover from "./LinkPopover.svelte";
  import NewTaskLine from "./NewTaskLine.svelte";
  import PageTrack from "./PageTrack.svelte";
  import ScrollRegion from "./ScrollRegion.svelte";
  import TaskRow from "./TaskRow.svelte";

  let {
    store,
    view,
    pager,
    today,
    dayName,
    grace,
    filter,
    header,
  }: {
    store: TaskStore;
    /** The shown day (its focused day and offset from today) and the selection, shared by every view. */
    view: ViewState;
    /** The page turn of ←/→ and ‹ ›, shared by every view. */
    pager: Pager;
    /** The current day: only its view carries over unfinished tasks from earlier days. */
    today: Date;
    /** How the day reads in a sentence: "today", "tomorrow", "Fri, Dec 4". */
    dayName: string;
    /** The grace periods of completions, shared by every view. */
    grace: Grace;
    /** The bar's `/` filter, shared by every view. */
    filter: Filter;
    /** The day's header, shown below the bar; given the counts of open and in-progress tasks. */
    header: Snippet<[{ open: number; doing: number }]>;
  } = $props();

  /** The day shown. */
  const day = $derived(view.focused);
  const all = $derived(store.forDay(day, grace.leaving, today));
  const doing = $derived(all.filter(isDoing).length);
  const open = $derived(all.filter((t) => !isDone(t)).length - doing);
  const tasks = $derived(filter.query ? all.filter(filter.matches) : all);
  /** A peek row's callbacks: the peek is inert, its rows only show. */
  const NOOP = () => {};
  /**
   * While a page turns, the neighbouring day beside the shown one (the peek) and its first rows:
   * no more than can show in the slide.
   */
  const peekDay = $derived(pager.peek === null ? null : view.neighbour(pager.peek));
  /** The peek's day as in a sentence, for its empty message. */
  const peekName = $derived(
    peekDay && pager.peek !== null ? nameOfDay(peekDay, view.offset + pager.peek) : "",
  );
  const peekTasks = $derived.by(() => {
    if (!peekDay) return [];
    const rows = store.forDay(peekDay, grace.leaving, today);
    return (filter.query ? rows.filter(filter.matches) : rows).slice(0, FIRST_ROWS);
  });
  /**
   * A long day renders its first rows in the first frame, so a view switch or a page turn shows at
   * once: the reveal starts over with each day shown.
   */
  const reveal = new Reveal();
  $effect.pre(() => {
    void day;
    return reveal.start();
  });
  /** The task whose title is being edited, if any. */
  let editingId = $state<string | null>(null);
  /** The task whose notes are shown, if any. */
  let expandedId = $state<string | null>(null);
  /** The task a new-task line was opened below (Enter on an edit), if any. */
  let openAfter = $state<string | null>(null);
  /** The task the link popover is open on, if any, and its row. */
  let linking = $state<{ id: string; anchor: HTMLElement } | null>(null);
  let bar: CommandBar;
  /** Where a dragged task would land, shown as the drop indicator; null when not over a row. */
  let dropAt = $state<DropTarget | null>(null);
  /**
   * The keyboard moves of one task in a row (Alt+↑/↓) share a session, so they undo as one step.
   * Any other key, a pointer press or a change of selection ends the run.
   */
  let run: { id: string; session: string } | null = null;
  /** The live page's pane: its list is the one whose rows slide. */
  let live = $state<HTMLElement>();
  /**
   * Rows slide to their new places when the order changes, whatever changed it: a drop, a
   * keyboard move, undo or redo, or another client.
   */
  const flip = createFlip(() => live?.querySelector<HTMLElement>(".list") ?? undefined);
  /** The rows' order, by ID, as last shown. */
  let shownIds: string[] = [];
  /** Whether the order changed and the rows' old places are recorded, to slide from. */
  let sliding = false;
  /** The task just dropped: it lands where its drag preview was let go, without a slide. */
  let landed: string | null = null;

  const selected = $derived(tasks.findIndex((t) => t.id === view.selectedId));
  /** The task the link popover is on, while it is the selected row. */
  const linkTask = $derived(
    linking && linking.id === view.selectedId ? tasks.find((t) => t.id === linking?.id) : undefined,
  );
  // A line opened below the last row is the new-task line at the end.
  const below = $derived(
    openAfter && tasks.findIndex((t) => t.id === openAfter) < tasks.length - 1 ? openAfter : null,
  );

  /** Selects row `i`, kept within the list. */
  function select(i: number) {
    closeBelow();
    view.selectedId = tasks[Math.min(Math.max(i, 0), tasks.length - 1)]?.id ?? null;
  }

  function focusNew() {
    view.selectedId = null;
    closeBelow();
    bar.focus();
  }

  function edit(id: string) {
    closeBelow();
    view.selectedId = id;
    editingId = id;
  }

  function commit(task: Task, title: string, then: "none" | "next" | "notes") {
    editingId = null;
    if (!store.tasks.has(task.id)) return;
    // A blank title deletes the task: the selection moves off it first.
    const blank = !title.trim();
    if (blank) leave(task.id);
    actions.commit(task, title);
    if (blank) return;
    if (then === "notes") {
      view.selectedId = task.id;
      expandedId = task.id;
      return;
    }
    if (then !== "next") return;
    view.selectedId = null;
    if (tasks.at(-1)?.id === task.id) bar.focus();
    else openAfter = task.id;
  }

  function cancel() {
    editingId = null;
  }

  /** The task is going away: the selection moves to the next row (or the previous one). */
  function leave(id: string) {
    const i = tasks.findIndex((t) => t.id === id);
    if (view.selectedId === id) view.selectedId = (tasks[i + 1] ?? tasks[i - 1])?.id ?? null;
    if (editingId === id) editingId = null;
  }

  /** Deletes the task, moving the selection off it. */
  function remove(task: Task) {
    leave(task.id);
    actions.remove(task);
  }

  /** A task's grace period ends; if it hides, the selection moves to the next row. */
  function hide(id: string) {
    const i = tasks.findIndex((t) => t.id === id);
    const task = tasks[i];
    if (view.selectedId === id && task && isDone(task) && !store.showCompleted) {
      view.selectedId = (tasks[i + 1] ?? tasks[i - 1])?.id ?? null;
    }
  }

  const actions = $derived(rowActions(store, grace, hide));

  /** A day's full order, for planMove: another day's block shows only part of it. */
  const dayTasks: DayTasks = (d) => store.dayTasks(d);

  /**
   * Drops the dragged task on a row's edge: the drop point is between that row and the visible
   * row on the other side of the edge (the dragged task left out), and the landing rule places it
   * in the day's full order. A drop outside the rows (`target` null) is cancelled.
   */
  function dropTask(source: DragData, target: DropTarget | null) {
    run = null;
    if (target?.type !== "row") return;
    const rows = tasks.filter((t) => t.id !== source.id);
    const i = rows.findIndex((t) => t.id === target.id);
    if (i < 0) return;
    const drop: Drop =
      target.edge === "top"
        ? { above: rows[i - 1]?.id, below: target.id }
        : { above: target.id, below: rows[i + 1]?.id };
    const move = planMove(store.dayOrder(day, today), source.id, drop, toPbDate(day), dayTasks);
    if (!move) return;
    landed = source.id;
    store.move(source.id, move);
    void tick().then(() => (landed = null));
  }

  /**
   * Alt+↑/↓: moves the selected task past the visible row above or below it, by the landing rule;
   * at an end of the list, or where it would not change the order, it does nothing.
   */
  function moveSelected(dir: "up" | "down") {
    const id = tasks[selected]?.id;
    if (!id) return;
    const drop = keyboardDrop(tasks, id, dir, toPbDate(day));
    const move = drop && planMove(store.dayOrder(day, today), id, drop, toPbDate(day), dayTasks);
    if (!move) return;
    if (run?.id !== id) run = { id, session: crypto.randomUUID() };
    store.move(id, move, run.session);
  }

  // Before the rows change order, record where they are; once they show the new order, slide them.
  $effect.pre(() => {
    const ids = tasks.map((t) => t.id);
    if (reordered(shownIds, ids)) {
      flip.before();
      sliding = true;
    }
    shownIds = ids;
  });
  $effect(() => {
    void tasks;
    if (!sliding) return;
    sliding = false;
    flip.play(landed);
  });

  // A change of selection ends a keyboard run.
  $effect(() => {
    if (run && run.id !== view.selectedId) run = null;
  });

  onMount(() =>
    monitorTasks({
      onHover: (target) => (dropAt = target),
      onDrop: dropTask,
    }),
  );

  // Going to another day starts it fresh: no selection, edit or open notes carried along. A
  // rollover at midnight keeps them: the offset from today stays the same. Coming from another
  // view keeps the selection: the list mounts with the offset it shows.
  let shownOffset: number | undefined;
  $effect.pre(() => {
    const prev = shownOffset;
    if (view.offset === prev) return;
    shownOffset = view.offset;
    if (prev === undefined) return;
    view.selectedId = null;
    editingId = null;
    expandedId = null;
    linking = null;
    closeBelow();
  });

  // The popover belongs to its row: selecting another one, or the row going away, closes it.
  $effect.pre(() => {
    if (linking && !linkTask) linking = null;
  });

  /** `l`: opens the link popover on the task's row. */
  function openLink(id: string) {
    const anchor = document.getElementById(`task-${id}`);
    if (anchor) linking = { id, anchor };
  }

  // An empty day opens ready to type: the caret on the new-task line is the invitation. A switch
  // back from another view leaves the focus alone, so the app's keys (←/→, t) keep working.
  onMount(() => {
    if (!shown && tasks.length === 0) bar.focus();
    shown = true;
  });

  /** Expands or collapses the task's notes; the task becomes the selected one. */
  function expand(id: string) {
    closeBelow();
    view.selectedId = id;
    expandedId = expandedId === id ? null : id;
  }

  /** Adds a task to the day, after task `after` (else at the end); returns its ID, if added. */
  function add(title: string, after?: string): string | undefined {
    const trimmed = title.trim();
    if (trimmed) return store.add(trimmed, day, after);
  }

  // The task goes right below the row the line was opened after, and the line moves below it
  // for the next one, so tasks typed in a row keep their order.
  function submitBelow(title: string) {
    const id = add(title, openAfter ?? undefined);
    if (id) openAfter = id;
  }

  function closeBelow() {
    openAfter = null;
  }

  /**
   * Keys on a new-task line opened below row `anchor` (the last row for the line at the end):
   * ↑ and Esc go back to that row, ↓ to the next one.
   */
  function lineKeydown(e: KeyboardEvent, anchor: number) {
    if (e.isComposing) return;
    const last = anchor === tasks.length - 1;
    let to: number | null;
    if (e.key === "ArrowUp") to = anchor;
    else if (e.key === "ArrowDown" && !last) to = anchor + 1;
    else if (e.key === "Escape") to = anchor;
    else return;
    e.preventDefault();
    // Leave the field first: a selected row only takes the focus from outside a text field.
    (e.currentTarget as HTMLInputElement).blur();
    if (to !== null) select(to);
  }

  /** Keys that only modify others (e.g. Alt pressed again between moves) don't end a run. */
  const MODIFIERS = new Set(["Alt", "Shift", "Meta", "Control"]);

  function keydown(e: KeyboardEvent) {
    const moveKey = e.altKey && (e.key === "ArrowUp" || e.key === "ArrowDown");
    if (!moveKey && !MODIFIERS.has(e.key)) run = null;
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.metaKey && e.key === "Backspace") {
      if (view.selectedId && selected >= 0) {
        e.preventDefault();
        remove(tasks[selected]);
      }
      return;
    }
    if (moveKey && !e.metaKey && !e.ctrlKey && !e.shiftKey) {
      e.preventDefault();
      moveSelected(e.key === "ArrowUp" ? "up" : "down");
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    switch (e.key) {
      case "ArrowDown":
      case "j":
        select(selected < 0 ? 0 : selected + 1);
        break;
      case "ArrowUp":
      case "k":
        select(selected < 0 ? tasks.length - 1 : selected - 1);
        break;
      case "n":
        focusNew();
        break;
      case "/":
        filter.open();
        focusNew();
        break;
      case "Enter":
        if (selected < 0) return;
        if (e.shiftKey) expand(tasks[selected].id);
        else edit(tasks[selected].id);
        break;
      case "x":
        if (selected < 0) return;
        actions.toggleDone(tasks[selected]);
        break;
      case "s":
        if (selected < 0) return;
        actions.toggleDoing(tasks[selected]);
        break;
      case "p":
        if (selected < 0) return;
        actions.cyclePriority(tasks[selected], 1);
        break;
      case "P":
        if (selected < 0 || !e.shiftKey) return;
        actions.cyclePriority(tasks[selected], -1);
        break;
      case " ":
        if (selected < 0) return;
        actions.cycle(tasks[selected]);
        break;
      case "l":
        if (selected < 0) return;
        openLink(tasks[selected].id);
        break;
      case "Escape":
        if (expandedId && expandedId === view.selectedId) {
          expandedId = null;
          break;
        }
        // Leaving the rows (or nothing at all) goes back to the bar, ready to type. The filter
        // stays while a row is selected, so Esc from a match returns to the filter.
        if (selected < 0) filter.clear();
        focusNew();
        break;
      default:
        return;
    }
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={keydown} onpointerdown={() => (run = null)} />

<CommandBar
  bind:this={bar}
  {filter}
  {dayName}
  matches={tasks.length}
  onsubmit={(title) => add(title)}
  onfocus={() => {
    view.selectedId = null;
    closeBelow();
  }}
  onleave={(to) => select(to === "first" ? 0 : tasks.length - 1)}
/>

{@render header({ open, doing })}

<!--
  The live page scrolls in its region and holds the selection, the edit, the open notes, the drop
  indicator and the new-task lines; the peek (dir ±1) shows its first rows only, inert.
-->
{#snippet page(dir: PageDir | 0)}
  {#if dir === 0}
    <ScrollRegion>
      {@render rows(reveal.rows(tasks), day, true)}
      {#if tasks.length === 0}
        {@render empty(dayName)}
      {/if}
    </ScrollRegion>
  {:else if peekDay}
    <div class="peek">
      {@render rows(peekTasks, peekDay, false)}
      {#if peekTasks.length === 0}
        <!-- The empty day slides in as it will settle. -->
        {@render empty(peekName)}
      {/if}
    </div>
  {/if}
{/snippet}

<!-- An empty day's message, `name` the day as in a sentence ("today", "Fri, Dec 4"). -->
{#snippet empty(name: string)}
  <p class="empty">
    {#if filter.filtering}No matches.{:else if name === "today"}Nothing here yet. Type above to add
      your first task.{:else}Nothing planned for {name}.{/if}
  </p>
{/snippet}

{#snippet rows(list: Task[], shown: Date, isLive: boolean)}
  {@const shownKey = dayKey(toPbDate(shown))}
  <ul class="list" role="listbox" aria-label="Tasks">
    {#each list as task, i (task.id)}
      <TaskRow
        {task}
        query={filter.query}
        carried={dayKey(task.day) < shownKey}
        drop={isLive && dropAt?.type === "row" && dropAt.id === task.id ? dropAt.edge : null}
        selected={isLive && task.id === view.selectedId}
        editing={isLive && task.id === editingId}
        expanded={isLive && task.id === expandedId}
        leaving={grace.leaving.has(task.id) && !store.showCompleted}
        blocked={store.blocked(task.id)}
        linked={store.linksOf(task.id).length > 0}
        links={store.linksOf(task.id)}
        resolve={(id) => store.tasks.get(id)}
        day={shown}
        onselect={isLive ? () => select(i) : NOOP}
        onedit={isLive ? () => edit(task.id) : NOOP}
        oncommit={isLive ? (title, then) => commit(task, title, then) : NOOP}
        oncancel={isLive ? cancel : NOOP}
        ontoggle={isLive ? () => actions.cycle(task) : NOOP}
        onnotes={isLive ? (notes, session) => actions.saveNotes(task, notes, session) : NOOP}
        onexpand={isLive ? () => expand(task.id) : NOOP}
        ondelete={isLive ? () => remove(task) : NOOP}
        onunlink={isLive ? (other) => store.unlink(task.id, other) : NOOP}
        onpriority={isLive ? () => actions.cyclePriority(task, 1) : NOOP}
      />
      {#if isLive && task.id === below}
        <NewTaskLine
          onsubmit={submitBelow}
          onkeydown={(e) => lineKeydown(e, i)}
          onclose={closeBelow}
        />
      {/if}
    {/each}
  </ul>
{/snippet}

<PageTrack {pager} bind:live {page} />
{#if linking && linkTask}
  <LinkPopover
    {store}
    task={linkTask}
    anchor={linking.anchor}
    {day}
    onclose={() => (linking = null)}
  />
{/if}

<Hints items={HINTS} />

<style>
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  /* The peek's rows: cut at the live page's height, like a region scrolled to its top. */
  .peek {
    min-height: 0;
    overflow: hidden;
  }
  .empty {
    margin: var(--space-4) 0;
    text-align: center;
    color: var(--text-muted);
  }
</style>

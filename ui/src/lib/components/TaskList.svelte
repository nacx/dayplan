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
  the check) moves the status open → in progress → done, and from done back to the status it was
  completed from, `x` completes or reopens (restoring that status and its note), `s`
  starts or stops, `p` (like a click on the dot) cycles the priority none → low → medium → high →
  none and Shift+P backwards, `l` (like a click on the link glyph, which a second time closes it)
  opens the link popover on the row, `r` opens the reminder picker on the row (not on a completed
  task), Shift+R the repeat popover (on a top-level task, not a completed one outside a repeating
  series), Shift+S (like a right-click on the check, or a click on a waiting or Blocked tag; a
  click on the status note opens it on its note line) opens the status picker on the row, Esc
  steps back (closes the notes, then leaves the row for the bar, then clears
  the bar) so a few presses always end at the empty bar, Cmd+Backspace deletes, and Alt+↑/↓ move the
  selected task up or down past the next visible row (presses in a row are one undo step), `c` hides
  or shows a parent's subtasks (on a subtask, its parent's, selecting the parent), Tab nests the
  selected task as the last subtask of the top-level task above it and Shift+Tab moves a subtask
  out, right after its parent. Where a key has nothing to act on (Tab on a subtask, a parent, the
  first task or under a done one; Shift+Tab on a top-level task; `c` on a task without subtasks) the
  row nudges: a short shake, nothing changes. Enter in a title editor opens a new-task line below
  the row, at its level: a subtask's line adds the next subtask, a top-level task's line (below its
  whole block) the next top-level task. Tab and Shift+Tab work the same while typing, in a title or
  on a new-task line (on the line, they change where the task will go; the bar's Tab moves the line
  under the last task). Subtasks show indented below their parent (tree.ts); the header counts only
  top-level tasks. The filter shows a matching subtask under its parent, dimmed as context when the
  parent itself doesn't match. The day's own keys (←/→, `t`) are the app's. A task completed while
  completed tasks are hidden stays, dimmed, for a grace period (`--grace`), so a mis-click is easy
  to take back. Rows are dragged to a new place (dnd.ts): the drop reads the visible rows around it
  and the landing rule (order.ts) turns it into a move. Whenever the order changes, the rows slide
  to their new places, and a row nested or moved out in place slides
  sideways (flip.ts).
-->
<script lang="ts" module>
  /** The list has shown once: a later mount is a switch back from another view. */
  let shown = false;
</script>

<script lang="ts">
  import { onMount, tick, type Snippet } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { rowActions } from "../actions";
  import { dayKey, fromDayKey, toPbDate } from "../day";
  import { monitorTasks, type DragData, type DropTarget } from "../dnd";
  import { createFlip, reordered, type Shown } from "../flip";
  import { isTextField } from "../keys";
  import { Linking } from "../linking.svelte";
  import { dragDrop, keyboardDrop, planMove, type DayTasks, type Drop } from "../order";
  import { filterCounts, type FilterCounts } from "../filter-rules";
  import type { Filter } from "../filter.svelte";
  import type { Grace } from "../grace.svelte";
  import type { TaskFilters } from "../task-filters.svelte";
  import type { Pager } from "../pager.svelte";
  import { FIRST_ROWS, Reveal } from "../reveal.svelte";
  import type { ShellBridge } from "../shell";
  import { dayName as nameOfDay, type PageDir, type ViewState } from "../view.svelte";
  import { statusCounts, type StatusCounts } from "../phase";
  import { isDone, type TaskStore } from "../stores/tasks.svelte";
  import {
    blockEnd,
    lineNestTarget,
    matches,
    mayNest,
    nestTarget,
    progress,
    type Row,
  } from "../tree";
  import CommandBar from "./CommandBar.svelte";
  import LinkPopover from "./LinkPopover.svelte";
  import AddArea from "./AddArea.svelte";
  import NewTaskLine from "./NewTaskLine.svelte";
  import PageTrack from "./PageTrack.svelte";
  import ReminderPopover from "./ReminderPopover.svelte";
  import RepeatPopover from "./RepeatPopover.svelte";
  import ScrollRegion from "./ScrollRegion.svelte";
  import StatusMenu from "./StatusMenu.svelte";
  import TaskRow from "./TaskRow.svelte";

  let {
    store,
    view,
    pager,
    today,
    now,
    dayName,
    grace,
    filter,
    filters,
    shell,
    header,
  }: {
    store: TaskStore;
    /** The shown day (its focused day and offset from today) and the selection, shared by every view. */
    view: ViewState;
    /** The page turn of ←/→ and ‹ ›, shared by every view. */
    pager: Pager;
    /** The current day: only its view carries over unfinished tasks from earlier days. */
    today: Date;
    /** The current minute: reminder chips read it. */
    now: Date;
    /** How the day reads in a sentence: "today", "tomorrow", "Fri, Dec 4". */
    dayName: string;
    /** The grace periods of completions, shared by every view. */
    grace: Grace;
    /** The bar's `/` filter, shared by every view. */
    filter: Filter;
    /** The priority and status filters (with their grace), shared by every view. */
    filters: TaskFilters;
    /** The desktop shell: the reminder picker asks it whether notifications are on. */
    shell: ShellBridge;
    /**
     * The day's header, shown below the bar; given the day's tasks by status (completed ones
     * included, whatever show completed is), and the open tasks shown per priority.
     */
    header: Snippet<[StatusCounts, FilterCounts]>;
  } = $props();

  /** The day shown. */
  const day = $derived(view.focused);
  /**
   * The day's top-level tasks by status, without a filter and with completed ones whatever show
   * completed is: the header counts them.
   */
  const counts = $derived(statusCounts(store.dayOrder(day, today)));
  /** Whether an unfinished prerequisite blocks a task (the Blocked status filter reads it). */
  const blocked = (t: Task) => store.blocked(t.id);
  /**
   * Whether a task passes the priority and status filters, or is kept by their grace (it stopped
   * matching a moment ago) or was added while filtered.
   */
  const prioHit = (t: Task) => filters.shows(t, blocked);
  /** The day's tasks, subtasks included, whatever is shown: the filters' match diff reads them. */
  const dayAll = $derived(
    store.dayOrder(day, today).flatMap((t) => [t, ...store.childrenOf(t.id)]),
  );
  const presentIds = $derived(new Set(dayAll.map((t) => t.id)));
  const matchedIds = $derived(
    new Set(dayAll.filter((t) => filters.matches(t, blocked)).map((t) => t.id)),
  );
  // The match diff, before the DOM updates: a row that stops matching (by any route: an edit, a
  // cascade, a sync) keeps its node and gets the filter grace; it is declared above the rows that
  // read it, so the first render after the change already keeps the row.
  $effect.pre(() => {
    filters.track(
      `list|${dayKey(toPbDate(day))}|${filters.selectionKey}`,
      presentIds,
      matchedIds,
      hideFiltered,
    );
  });
  /**
   * The visible rows: each top-level task followed by its visible subtasks, filtered by `/` and
   * by priority.
   */
  const rows = $derived(
    store.rows(
      toPbDate(day),
      grace.leaving,
      toPbDate(today),
      filter.query,
      prioHit,
      filters.showsDone,
    ),
  );
  const tasks = $derived(rows.map((r) => r.task));
  /**
   * Each filter option's count over the day's top-level tasks after the `/` filter, completed ones
   * included (Done counts them): no subtasks, nor a parent shown only as context. Each dimension
   * applies only the other's selection, so an option counts what selecting it would add.
   */
  const optionCounts = $derived(
    filterCounts(store.dayOrder(day, today).filter(filter.matches), filters, blocked),
  );
  /** Whether a shown task matches both filters (a context row, or a match's subtask, doesn't). */
  const hit = (t: Task) => matches(t, filter.query) && prioHit(t);
  /** How many shown tasks the filters matched (not their context, nor a match's subtasks). */
  const matching = $derived(tasks.filter(hit).length);
  /** A peek row's callbacks: the peek is inert, its rows only show. */
  const NOOP = () => {};
  /** A peek row takes no subtask. */
  const NO = () => false;
  /**
   * While a page turns, the neighbouring day beside the shown one (the peek) and its first rows:
   * no more than can show in the slide.
   */
  const peekDay = $derived(pager.peek === null ? null : view.neighbour(pager.peek));
  /** The peek's day as in a sentence, for its empty message. */
  const peekName = $derived(
    peekDay && pager.peek !== null ? nameOfDay(peekDay, view.offset + pager.peek) : "",
  );
  const peekRows = $derived(
    peekDay
      ? store
          .rows(
            toPbDate(peekDay),
            grace.leaving,
            toPbDate(today),
            filter.query,
            prioHit,
            filters.showsDone,
          )
          .slice(0, FIRST_ROWS)
      : [],
  );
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
  /**
   * The new-task line opened in the list (Enter on an edit), if any: a task typed there is added
   * right after task `after` (as the last subtask when unset) under `parent` (top-level when
   * null). With neither (a click below the rows), it adds at the end of the day, and shows after
   * the last row. Tab and Shift+Tab on the line change where it goes before anything is added.
   */
  let line = $state<{ after?: string; parent: string | null } | null>(null);
  /** The new-task line adds at the end of the day: it shows after the last row. */
  const lineAtEnd = $derived(!!line && !line.after && !line.parent);
  /** What is typed on the new-task line: it stays when the line moves below another row. */
  let lineDraft = $state("");
  /** The new-task line, while it is open. */
  let lineEl: NewTaskLine | undefined = $state();
  /** The task the link popover is open on, if any, and its row. */
  const linking = new Linking();
  /** The task the reminder picker is open on, if any, and its row. */
  let reminding = $state<{ id: string; anchor: HTMLElement } | null>(null);
  /**
   * The task the status picker is open on, if any, its check and its row, and whether it opened
   * from the row's note (its note line focused).
   */
  let statusing = $state<{
    id: string;
    anchor: HTMLElement;
    restore: HTMLElement;
    note?: boolean;
  } | null>(null);
  /**
   * The task the picker was open on when the pointer last went down: that press closes the menu
   * (Popover), so its click on the same task's tag or check must not open it again.
   */
  let pressedOn: string | null = null;
  /** The task the repeat popover is open on, if any, and its row. */
  let repeating = $state<{ id: string; anchor: HTMLElement } | null>(null);
  let bar: CommandBar;
  /** The task being dragged, if any. */
  let dragId = $state<string | null>(null);
  /** The drag's target under the pointer; null when not over a row. */
  let dropAt = $state<DropTarget | null>(null);
  /** Where the dragged task would land, and where the drop indicator shows it. */
  const landing = $derived(
    dragId && dropAt?.type === "row" ? dragDrop(rows, dragId, dropAt, nestable(dragId)) : null,
  );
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
  const flip = createFlip(() => live?.querySelector<HTMLElement>(".list") ?? undefined, ".line");
  /** The rows' order, by ID and depth, as last shown. */
  let shownIds: Shown[] = [];
  /** Whether the order changed and the rows' old places are recorded, to slide from. */
  let sliding = false;
  /**
   * The task just dropped, with the subtasks it carried: they land where the drag preview was
   * let go, without a slide.
   */
  let landed: string[] = [];
  /** The last nudge: its row and a count of nudges, so a repeat on the same row plays again. */
  let nudged = $state({ id: "", n: 0 });

  const selected = $derived(tasks.findIndex((t) => t.id === view.selectedId));
  /** The task the link popover is on, while it is the selected row. */
  const linkTask = $derived(
    linking.current && linking.current.id === view.selectedId
      ? tasks.find((t) => t.id === linking.current?.id)
      : undefined,
  );
  /** The task the status picker is on, while it is the selected row. */
  const statusTask = $derived(
    statusing && statusing.id === view.selectedId
      ? tasks.find((t) => t.id === statusing?.id)
      : undefined,
  );
  /** The task the repeat popover is on, while it is the selected row. */
  const repeatTask = $derived(
    repeating && repeating.id === view.selectedId
      ? tasks.find((t) => t.id === repeating?.id)
      : undefined,
  );
  /**
   * The row the new-task line shows below: the row it adds after, or below the whole block of a
   * top-level task (a task added after a parent goes after its subtasks), or below the parent's
   * block when it adds a last subtask.
   */
  const lineAt = $derived(line && blockEnd(rows, line.after ?? line.parent ?? ""));
  /** The task the reminder picker is on, while it is the selected row. */
  const remindTask = $derived(
    reminding && reminding.id === view.selectedId
      ? tasks.find((t) => t.id === reminding?.id)
      : undefined,
  );

  /**
   * Whether task `id` is still in the store. The ID-based row entry points ignore one that isn't:
   * a blank title committed by the same click deleted it.
   */
  function known(id: string): boolean {
    return store.tasks.has(id);
  }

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

  /** Edits the task's title, selecting it; a task gone from the store is left alone. */
  function edit(id: string) {
    if (!known(id)) return;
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
    // The next task goes at the same level: a sibling subtask after a subtask, a top-level task
    // after a top-level one's whole block. At the end of the list, that's the bar's job.
    const parent = task.parentId || null;
    if (!parent && blockEnd(rows, task.id) === tasks.at(-1)?.id) bar.focus();
    else line = { after: task.id, parent };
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

  /**
   * A task's grace period ends; if the selected row hides with it (the task, or a subtask in its
   * block), the selection moves to the next row still shown, else the previous one.
   */
  function hide(id: string) {
    const keep = new Set(grace.leaving);
    keep.delete(id);
    moveOff(() =>
      store.rows(toPbDate(day), keep, toPbDate(today), filter.query, prioHit, filters.showsDone),
    );
  }

  /**
   * A row's filter grace ends (it stopped matching the priority or status filter): if it still
   * doesn't show (matching again, or added while filtered, keeps it), the selection moves off it,
   * as hide does. The filter grace is never forDay's keep, which un-hides done tasks.
   */
  function hideFiltered(id: string) {
    const task = store.tasks.get(id);
    if (task && (filters.matches(task, blocked) || filters.wasAdded(id))) return;
    const keep = new Set(filters.grace.leaving);
    keep.delete(id);
    const also = (t: Task) =>
      filters.matches(t, blocked) || keep.has(t.id) || filters.wasAdded(t.id);
    moveOff(() =>
      store.rows(
        toPbDate(day),
        grace.leaving,
        toPbDate(today),
        filter.query,
        also,
        filters.showsDone,
      ),
    );
  }

  /**
   * If the selected row is not in `after()` (the rows once a grace period ends), the selection
   * moves to the next row still shown, else the previous one. With no row selected the rows are
   * never built.
   */
  function moveOff(after: () => Row[]) {
    const selectedId = view.selectedId;
    if (!selectedId) return;
    const still = new Set(after().map((r) => r.task.id));
    if (still.has(selectedId)) return;
    const i = tasks.findIndex((t) => t.id === selectedId);
    if (i < 0) return;
    const next = tasks.slice(i + 1).find((t) => still.has(t.id));
    view.selectedId = (next ?? tasks.slice(0, i).findLast((t) => still.has(t.id)))?.id ?? null;
  }

  /**
   * Whether row `task` fades out: it is done and in its grace period, or completed with a parent
   * in its grace period (the block leaves together).
   */
  function fading(task: Task): boolean {
    if (store.showCompleted || !isDone(task)) return false;
    const { leaving } = grace;
    return leaving.has(task.id) || (task.completedWithParent && leaving.has(task.parentId));
  }

  const actions = $derived(
    rowActions(store, grace, hide, { filters, blocked, onhide: hideFiltered }),
  );

  /** A day's full order, for planMove: another day's block shows only part of it. */
  const dayTasks: DayTasks = (d) => store.dayTasks(d);

  /**
   * Drops the dragged task on a row: the drop point is between that row and the visible row on
   * the other side of the edge (the dragged task left out), among top-level tasks or a parent's
   * subtasks, or the row's last subtask on its make-child zone (dragDrop). The landing rule places
   * it in the day's full order; a collapsed parent it nests into expands. A drop outside the rows
   * (`target` null) is cancelled.
   */
  function dropTask(source: DragData, target: DropTarget | null) {
    run = null;
    dragId = null;
    if (target?.type !== "row") return;
    const point = dragDrop(rows, source.id, target, nestable(source.id));
    const move = point && plan(source.id, point.drop);
    if (!move) return;
    if (move.parent) expandFor(move.parent);
    landed = [source.id, ...store.childrenOf(source.id).map((t) => t.id)];
    store.move(source.id, move);
    void tick().then(() => (landed = []));
  }

  /**
   * Whether dragged task `source` may land under `parent` (tree.ts mayNest): a reorder among its
   * siblings, or a new parent that is not done while it isn't pinned to the top level.
   */
  function nestable(source: string) {
    return (parent: string) => {
      const s = store.tasks.get(source);
      return !!s && mayNest(s, store.tasks.get(parent), pinned(source));
    };
  }

  /**
   * Whether task `id` must stay top-level (tree.ts mayNest): it has subtasks (hidden ones count)
   * or it repeats.
   */
  function pinned(id: string): boolean {
    const t = store.tasks.get(id);
    return store.childrenOf(id).length > 0 || (!!t && !!store.seriesOf(t));
  }

  /** The landing of a drop in this view (planMove over the day's full order and subtasks). */
  function plan(id: string, drop: Drop) {
    const order = store.dayOrder(day, today);
    return planMove(order, id, drop, toPbDate(day), dayTasks, (p) => store.childrenOf(p));
  }

  /**
   * Alt+↑/↓: moves the selected task past the visible row above or below it, by the landing rule:
   * a parent with its subtasks past the next top-level block, a subtask past its next visible
   * sibling (AC-29). At an end of the list, or where it would not change the order, it does
   * nothing; a subtask at its first or last sibling gets the nudge.
   */
  function moveSelected(dir: "up" | "down") {
    const row = rows[selected];
    if (!row) return;
    const id = row.task.id;
    const drop = keyboardDrop(rows, id, dir, toPbDate(day));
    const move = drop && plan(id, drop);
    if (!move) {
      if (row.depth === 1) nudge(id);
      return;
    }
    if (run?.id !== id) run = { id, session: crypto.randomUUID() };
    store.move(id, move, run.session);
  }

  // Before the rows change order, record where they are; once they show the new order, slide them.
  $effect.pre(() => {
    const ids = rows.map((r) => ({ id: r.task.id, depth: r.depth }));
    if (reordered(shownIds, ids)) {
      flip.before();
      sliding = true;
    }
    shownIds = ids;
  });
  $effect(() => {
    void rows;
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
      onStart: (source) => (dragId = source.id),
      onHover: (target) => (dropAt = target),
      onDrop: dropTask,
    }),
  );

  // Going to another day starts it fresh: no selection, edit or open notes carried along. A
  // rollover at midnight keeps them: the offset from today stays the same. Coming from another
  // view keeps the selection: the list mounts with the offset it shows. A task to reveal is
  // selected after that, once its day shows.
  let shownOffset: number | undefined;
  $effect.pre(() => {
    const prev = shownOffset;
    if (view.offset !== prev) {
      shownOffset = view.offset;
      if (prev !== undefined) {
        view.selectedId = null;
        editingId = null;
        expandedId = null;
        linking.close();
        reminding = null;
        statusing = null;
        repeating = null;
        closeBelow();
      }
    }
    if (view.pendingReveal) revealTask(view.pendingReveal);
  });

  /**
   * Reveals task `id` (ViewState.reveal, a notification click) once the store has it: shows the
   * day that shows it (its own day, or today when it is carried over) and selects its row in
   * view, clearing a `/` filter or a priority filter that hides it and showing the subtasks of a
   * collapsed parent. A task that is done, or still missing once the loads are in (deleted),
   * shows today with nothing selected.
   */
  function revealTask(id: string) {
    const task = store.tasks.get(id);
    if (!task) {
      // The day may be outside the loaded range: load it now, then look again.
      store.cover(day);
      void store.loaded().then(() => {
        if (view.pendingReveal === id && !store.tasks.has(id)) revealNothing();
      });
      return;
    }
    if (isDone(task)) {
      revealNothing();
      return;
    }
    const own = dayKey(task.day);
    const shows = own < dayKey(toPbDate(today)) ? today : (fromDayKey(own) ?? today);
    if (dayKey(toPbDate(shows)) !== dayKey(toPbDate(day))) {
      view.focusDay(shows); // this runs again once that day shows
      return;
    }
    view.pendingReveal = null;
    // A subtask under a collapsed parent: the parent shows its subtasks, so the row is there.
    const parent = task.parentId ? store.tasks.get(task.parentId) : undefined;
    if (parent?.collapsed) store.setCollapsed(parent.id, false);
    if (!filter.matches(task)) filter.clear();
    // The priority filter clears only when it hides the row: a subtask shown under a matching
    // parent keeps it (AC-18).
    const rows = store.rows(
      toPbDate(day),
      grace.leaving,
      toPbDate(today),
      filter.query,
      prioHit,
      filters.showsDone,
    );
    if (!rows.some((r) => r.task.id === id)) filters.clear();
    const active = document.activeElement;
    if (isTextField(active)) (active as HTMLElement).blur();
    view.selectedId = id;
    // The row may render a frame later (Reveal): its focus brings it into view then.
    void tick().then(() =>
      document.getElementById(`task-${id}`)?.scrollIntoView?.({ block: "nearest" }),
    );
  }

  /** Nothing to reveal: today, nothing selected. */
  function revealNothing() {
    view.pendingReveal = null;
    view.home();
    view.selectedId = null;
  }

  // The popovers belong to their row: selecting another one, or the row going away, closes them.
  $effect.pre(() => {
    if (linking.current && !linkTask) linking.close();
    if (reminding && !remindTask) reminding = null;
    if (repeating && !repeatTask) repeating = null;
  });
  $effect.pre(() => {
    if (statusing && !statusTask) statusing = null;
  });

  /** `l`: opens the link popover on the task's row. */
  function openLink(id: string) {
    if (!known(id)) return;
    const anchor = document.getElementById(`task-${id}`);
    if (!anchor) return;
    repeating = null;
    reminding = null;
    statusing = null;
    linking.open(id, anchor);
  }

  /**
   * Shift+R, or a click on the row's cadence or repeat glyph: selects the task and opens the repeat
   * popover on its row. Nothing happens on a subtask, nor on a completed task that doesn't
   * repeat (it can't start a series).
   */
  async function openRepeat(id: string) {
    const task = store.tasks.get(id);
    if (!task || !store.mayRepeat(task)) return;
    const anchor = document.getElementById(`task-${id}`);
    if (!anchor) return;
    linking.close();
    reminding = null;
    statusing = null;
    if (view.selectedId !== id) {
      // The row takes the focus as it becomes selected: let it, so the popover takes it next.
      closeBelow();
      view.selectedId = id;
      await tick();
    }
    repeating = { id, anchor };
  }

  /**
   * `r`, or a click on the row's reminder: selects the task and opens the reminder picker on its
   * row. A completed task has no reminder to set.
   */
  function openReminder(id: string) {
    const task = tasks.find((t) => t.id === id);
    if (!task || isDone(task)) return;
    closeBelow();
    view.selectedId = id;
    const anchor = document.getElementById(`task-${id}`);
    if (!anchor) return;
    repeating = null;
    statusing = null;
    linking.close();
    reminding = { id, anchor };
  }

  /**
   * Shift+S: opens the status picker on the task's check, closing the link, repeat and reminder
   * popovers; the focus goes back to its row.
   */
  function openStatus(id: string) {
    const restore = document.getElementById(`task-${id}`);
    const anchor = restore?.querySelector<HTMLElement>(".check");
    if (!restore || !anchor) return;
    repeating = null;
    reminding = null;
    linking.close();
    statusing = { id, anchor, restore };
  }

  /**
   * A right-click on row `i`'s check or a click on its tag or its note (`note`: the note line
   * focused): selects the task and opens the picker at `anchor`, unless the same press just
   * closed the picker on it (a second click closes).
   */
  function statusAt(i: number, anchor: HTMLElement, note = false) {
    const id = tasks[i]?.id;
    if (!id || pressedOn === id) return;
    select(i);
    const restore = document.getElementById(`task-${id}`);
    if (!restore) return;
    repeating = null;
    reminding = null;
    linking.close();
    statusing = { id, anchor, restore, note };
  }

  /** The row's link glyph: selects the task and opens the link popover on it, or closes it. */
  function linkFromRow(id: string, anchor: HTMLElement) {
    if (!known(id)) return;
    closeBelow();
    view.selectedId = id;
    repeating = null;
    reminding = null;
    statusing = null;
    linking.toggle(id, anchor);
  }

  // An empty day opens ready to type: the caret on the new-task line is the invitation. A switch
  // back from another view leaves the focus alone, so the app's keys (←/→, t) keep working.
  onMount(() => {
    if (!shown && tasks.length === 0) bar.focus();
    shown = true;
  });

  /** Shakes the task's row: a key had nothing to act on there. Nothing changes. */
  function nudge(id: string) {
    nudged = { id, n: nudged.n + 1 };
  }

  /**
   * Tab: nests the task as the last subtask of the visible top-level task above it (which
   * expands); nudges when there is none, it is done, or the task is a subtask, has subtasks or
   * repeats.
   */
  function indent(id: string) {
    const parent = nestTarget(rows, id, pinned);
    if (parent) store.nest(id, parent);
    else nudge(id);
  }

  /** Shift+Tab: moves a subtask out, right after its parent; nudges a top-level task. */
  function outdent(id: string) {
    if (store.tasks.get(id)?.parentId) store.unnest(id);
    else nudge(id);
  }

  /**
   * `c` and a click on a parent's count: hides or shows the task's subtasks; on a subtask, hides
   * its parent's; nudges a task without subtasks. A selection on a subtask that hides moves to
   * its parent. Not an undo step.
   */
  function collapse(id: string) {
    const task = store.tasks.get(id);
    const parent = task?.parentId ? store.tasks.get(task.parentId) : task;
    if (!parent) return;
    if (store.childrenOf(parent.id).length === 0) {
      nudge(id);
      return;
    }
    const hide = !parent.collapsed;
    store.setCollapsed(parent.id, hide);
    const selectedId = view.selectedId;
    if (hide && selectedId && store.tasks.get(selectedId)?.parentId === parent.id) {
      view.selectedId = parent.id;
    }
  }

  /**
   * Expands or collapses the task's notes; the task becomes the selected one. A task gone from
   * the store (just deleted) is left alone.
   */
  function expand(id: string) {
    if (!known(id)) return;
    closeBelow();
    view.selectedId = id;
    expandedId = expandedId === id ? null : id;
  }

  /**
   * Adds a task to the day, after task `after` (else at the end), as a subtask of `parent` if
   * given; returns its ID, if added. It never takes the filters' values: added while filtered, it
   * stays shown until the day changes or the filters do.
   */
  function add(title: string, after?: string, parent?: string): string | undefined {
    const trimmed = title.trim();
    if (!trimmed) return;
    const id = store.add(trimmed, day, after, parent);
    filters.noteAdded(id);
    return id;
  }

  /**
   * Tab on the bar (the new-task line at the end): the task typed there will be the last subtask
   * of the last top-level task. The bar can't show that, so the line moves into the list, at the
   * subtask indent below that task's block, with the text typed so far. Shift+Tab, or Tab with
   * nothing to nest under (no task, or it is done), nudges the bar.
   */
  function indentBar(outdent: boolean) {
    const parent = outdent ? null : lineNestTarget(rows, tasks.at(-1)?.id);
    if (!parent) {
      bar.nudge();
      return;
    }
    expandFor(parent);
    lineDraft = filter.draft;
    filter.draft = "";
    line = { parent };
  }

  /**
   * Tab on the new-task line shown below row `at`: what it adds will be the last subtask of the
   * top-level task at or above it (which expands); nudges when it already adds a subtask, or
   * there is nothing to nest under. Shift+Tab: it adds a top-level task right after the parent's
   * block; nudges when it already adds a top-level task. Nothing changes until it is committed.
   */
  function indentLine(at: string, outdent: boolean) {
    if (!line) return;
    const parent = line.parent;
    const to = outdent ? parent : !parent && lineNestTarget(rows, at);
    if (!to) {
      lineEl?.nudge();
      return;
    }
    if (outdent) {
      // Out of the last block it goes back to the end of the day, after any task not shown.
      line =
        blockEnd(rows, to) === tasks.at(-1)?.id ? { parent: null } : { after: to, parent: null };
      return;
    }
    expandFor(to);
    line = { parent: to };
  }

  /** Shows a collapsed parent's subtasks, for a subtask about to be added under it. */
  function expandFor(parent: string) {
    if (store.tasks.get(parent)?.collapsed) store.setCollapsed(parent, false);
  }

  // The task goes right below the row the line was opened after, at the line's level, and the
  // line moves below it for the next one, so tasks typed in a row keep their order.
  function submitBelow(title: string) {
    if (!line) return;
    const { after, parent } = line;
    const id = add(title, after, parent ?? undefined);
    if (id) line = { after: id, parent };
  }

  /**
   * A click below the rows: the new-task line at the end of the day, with what was typed on the
   * line if it was open elsewhere; a line already there takes the focus back. Nothing is selected.
   */
  function openEnd() {
    view.selectedId = null;
    if (lineAtEnd) {
      lineEl?.focus();
      return;
    }
    line = { parent: null };
  }

  /**
   * Keys on the new-task line at the end of the day: as on a line below the last row; with no
   * rows, Esc leaves it (it closes, empty), Tab nudges and ↑/↓ have nowhere to go.
   */
  function endKeydown(e: KeyboardEvent) {
    if (tasks.length > 0) {
      lineKeydown(e, tasks.length - 1);
      return;
    }
    if (e.isComposing) return;
    if (e.key === "Tab") {
      e.preventDefault();
      lineEl?.nudge();
    } else if (e.key === "Escape") {
      e.preventDefault();
      (e.currentTarget as HTMLInputElement).blur();
    }
  }

  function closeBelow() {
    line = null;
    lineDraft = "";
  }

  /**
   * Keys on a new-task line opened below row `anchor`: ↑ and Esc go back to that row, ↓ to the
   * next one, Tab and Shift+Tab nest and un-nest what it will add.
   */
  function lineKeydown(e: KeyboardEvent, anchor: number) {
    if (e.isComposing) return;
    if (e.key === "Tab") {
      e.preventDefault();
      indentLine(tasks[anchor].id, e.shiftKey);
      return;
    }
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

  /** The first row the filters matched (a context row is not a match); the first row otherwise. */
  function firstMatch(): number {
    return Math.max(tasks.findIndex(hit), 0);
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
      case "S":
        if (selected < 0 || !e.shiftKey) return;
        openStatus(tasks[selected].id);
        break;
      case "l":
        if (selected < 0) return;
        openLink(tasks[selected].id);
        break;
      case "r":
        if (selected < 0) return;
        openReminder(tasks[selected].id);
        break;
      case "R":
        if (selected < 0 || !e.shiftKey) return;
        void openRepeat(tasks[selected].id);
        break;
      case "c":
        if (selected < 0) return;
        collapse(tasks[selected].id);
        break;
      case "Tab":
        if (selected < 0) return;
        if (e.shiftKey) outdent(tasks[selected].id);
        else indent(tasks[selected].id);
        break;
      case "Escape":
        if (expandedId && expandedId === view.selectedId) {
          expandedId = null;
          break;
        }
        // Leaving the rows (or nothing at all) goes back to the bar, ready to type. The filters
        // stay while a row is selected, so Esc from a match returns to the filter; with no row
        // selected Esc clears both the `/` and the priority filter.
        if (selected < 0) {
          filter.clear();
          filters.clear();
        }
        focusNew();
        break;
      default:
        return;
    }
    e.preventDefault();
  }
</script>

<!-- The capture runs before the picker's own (it mounts later), while the picker is still open. -->
<svelte:window
  onkeydown={keydown}
  onpointerdown={() => (run = null)}
  onpointerdowncapture={() => (pressedOn = statusing?.id ?? null)}
/>

<CommandBar
  bind:this={bar}
  {filter}
  {dayName}
  matches={matching}
  reachable={tasks.length}
  onsubmit={(title) => add(title)}
  onindent={indentBar}
  onfocus={() => {
    view.selectedId = null;
    closeBelow();
  }}
  onleave={(to) => select(to === "first" ? firstMatch() : tasks.length - 1)}
  onclear={() => filters.clear()}
/>

{@render header(counts, optionCounts)}

<!--
  The live page scrolls in its region and holds the selection, the edit, the open notes, the drop
  indicator and the new-task lines; the peek (dir ±1) shows its first rows only, inert.
-->
{#snippet page(dir: PageDir | 0)}
  {#if dir === 0}
    <ScrollRegion fill>
      {@render list(reveal.rows(rows), day, true)}
      <!-- The space below the rows opens the line at the end of the day; not while filtering. -->
      <AddArea open={filter.filtering ? null : openEnd} hint={!filter.filtering && !line}>
        {#if tasks.length === 0 && !line}
          {@render empty(dayName)}
        {/if}
      </AddArea>
    </ScrollRegion>
  {:else if peekDay}
    <div class="peek">
      {@render list(peekRows, peekDay, false)}
      {#if peekRows.length === 0}
        <!-- The empty day slides in as it will settle. -->
        {@render empty(peekName)}
      {/if}
    </div>
  {/if}
{/snippet}

<!-- An empty day's message, `name` the day as in a sentence ("today", "Fri, Dec 4"). -->
{#snippet empty(name: string)}
  <p class="empty">
    {#if filter.filtering || filters.active}No matches.{:else if name === "today"}Nothing here yet.
      Type above to add your first task.{:else}Nothing planned for {name}.{/if}
  </p>
{/snippet}

{#snippet list(shownRows: Row[], shown: Date, isLive: boolean)}
  {@const shownKey = dayKey(toPbDate(shown))}
  <ul class="list" role="listbox" aria-label="Tasks">
    {#each shownRows as { task, depth, context }, i (task.id)}
      <TaskRow
        {task}
        query={filter.query}
        {depth}
        {context}
        progress={depth === 0 ? progress(store.childrenOf(task.id)) : null}
        collapsed={task.collapsed}
        carried={dayKey(task.day) < shownKey}
        drop={isLive && landing?.line.id === task.id ? landing.line.edge : null}
        accepts={isLive ? (source) => nestable(source)(depth === 0 ? task.id : task.parentId) : NO}
        following={isLive && !!dragId && task.parentId === dragId}
        selected={isLive && task.id === view.selectedId}
        editing={isLive && task.id === editingId}
        expanded={isLive && task.id === expandedId}
        leaving={fading(task)}
        blocked={store.blocked(task.id)}
        linked={store.linksOf(task.id).length > 0}
        links={store.linksOf(task.id)}
        resolve={(id) => store.tasks.get(id)}
        day={shown}
        reminder={store.reminderOf(task.id)}
        {now}
        onselect={isLive ? () => select(i) : NOOP}
        onedit={isLive ? () => edit(task.id) : NOOP}
        oncommit={isLive ? (title, then) => commit(task, title, then) : NOOP}
        oncancel={isLive ? cancel : NOOP}
        ontoggle={isLive ? () => actions.cycle(task) : NOOP}
        onnotes={isLive ? (notes, session) => actions.saveNotes(task, notes, session) : NOOP}
        onexpand={isLive ? () => expand(task.id) : NOOP}
        ondelete={isLive ? () => remove(task) : NOOP}
        onunlink={isLive ? (other) => store.unlink(task.id, other) : NOOP}
        onlink={isLive ? (el) => linkFromRow(task.id, el) : NOOP}
        onpriority={isLive ? () => actions.cyclePriority(task, 1) : NOOP}
        onreminder={isLive ? () => openReminder(task.id) : NOOP}
        onclearreminder={isLive ? () => store.clearReminder(task.id) : NOOP}
        onstatus={isLive ? (anchor, note) => statusAt(i, anchor, note) : NOOP}
        onnote={isLive ? (note) => actions.saveStatusNote(task, note) : NOOP}
        oncollapse={isLive ? () => collapse(task.id) : NOOP}
        nudging={isLive && nudged.id === task.id ? nudged.n : 0}
        onindent={isLive ? () => indent(task.id) : NOOP}
        onoutdent={isLive ? () => outdent(task.id) : NOOP}
        repeat={store.ruleOf(task)}
        onrepeat={store.mayRepeat(task)
          ? isLive
            ? () => void openRepeat(task.id)
            : NOOP
          : undefined}
      />
      {#if isLive && task.id === lineAt}
        <NewTaskLine
          bind:this={lineEl}
          bind:draft={lineDraft}
          nested={!!line?.parent}
          onsubmit={submitBelow}
          onkeydown={(e) => lineKeydown(e, i)}
          onclose={closeBelow}
        />
      {/if}
    {/each}
    {#if isLive && lineAtEnd}
      <NewTaskLine
        bind:this={lineEl}
        bind:draft={lineDraft}
        onsubmit={submitBelow}
        onkeydown={endKeydown}
        onclose={closeBelow}
      />
    {/if}
  </ul>
{/snippet}

<PageTrack {pager} fill bind:live {page} />
{#if linking.current && linkTask}
  <LinkPopover
    {store}
    task={linkTask}
    anchor={linking.current.anchor}
    {day}
    onclose={() => linking.close()}
  />
{/if}
{#if reminding && remindTask}
  <ReminderPopover
    {store}
    task={remindTask}
    anchor={reminding.anchor}
    {shell}
    {now}
    onclose={() => (reminding = null)}
  />
{/if}
{#if repeating && repeatTask}
  <RepeatPopover
    {store}
    task={repeatTask}
    anchor={repeating.anchor}
    onclose={() => (repeating = null)}
  />
{/if}

{#if statusing && statusTask}
  <StatusMenu
    task={statusTask}
    anchor={statusing.anchor}
    restore={statusing.restore}
    note={statusing.note}
    onchoose={(phase, note) => {
      actions.setPhase(statusTask, phase, note);
      statusing = null;
    }}
    onnote={(note) => {
      actions.saveStatusNote(statusTask, note);
      statusing = null;
    }}
    onclose={() => (statusing = null)}
  />
{/if}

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

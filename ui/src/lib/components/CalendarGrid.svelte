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
  the grid's selection and keys, the one drag monitor and the cell new-task line. Keys (spec
  "Grid keys"): j/k and ↓/↑ move within the focused day's rows and stop at the ends ("+N more" is
  the stop after a capped cell's last row), Shift+←/→ select the previous or next day and
  Shift+↑/↓ a week back or ahead (month only), `n` opens a new-task line at the end of the day
  (as a click on the cell's empty area does) and `/` starts a filter; every row key works as in
  the list (Enter, Shift+Enter, Space, x, s, Shift+S, p/P, r, l, Cmd+Backspace, Alt+↑/↓), and
  Shift+R opens the repeat popover on the selected row (as its cadence or repeat glyph button
  does), closed when the selection or the focused day changes. The status picker is the list's,
  with its note line (a selected row's status note opens it there). Esc collapses an expanded week
  first, then steps back as in the list. ←/→ and `t` are the app's. Rows are dragged within a day
  or to another one (dnd.ts): a drop between rows lands there by the cell's landing rule, a drop on
  a cell's empty area at the end of the day (order.ts). Whenever a row changes place or day, the
  rows slide to their new places (flip.ts).
-->
<script lang="ts">
  import { onMount, tick, untrack, type Snippet } from "svelte";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { rowActions } from "../actions";
  import { dayKey, isoWeek, startOfWeek, toPbDate } from "../day";
  import { monitorTasks, type DragData, type DropTarget } from "../dnd";
  import { createFlip, relocated } from "../flip";
  import { isTextField } from "../keys";
  import { Linking } from "../linking.svelte";
  import {
    keyboardDrop,
    planAppend,
    planCellDrop,
    planMove,
    type DayTasks,
    type Drop,
    type MoveTarget,
  } from "../order";
  import { filterCounts, type FilterCounts } from "../filter-rules";
  import { FIRST_ROWS } from "../reveal.svelte";
  import { capRows, dayName, dayStep, echoes, MONTH_CAP, periodOf, rowStep } from "../view.svelte";
  import CommandBar from "./CommandBar.svelte";
  import DayCell from "./DayCell.svelte";
  import LinkPopover from "./LinkPopover.svelte";
  import ReminderPopover from "./ReminderPopover.svelte";
  import PageTrack from "./PageTrack.svelte";
  import RepeatPopover from "./RepeatPopover.svelte";
  import ScrollRegion from "./ScrollRegion.svelte";
  import StatusMenu from "./StatusMenu.svelte";
  import type { Filter } from "../filter.svelte";
  import type { Grace } from "../grace.svelte";
  import type { TaskFilters } from "../task-filters.svelte";
  import type { ShellBridge } from "../shell";
  import { statusCounts, type StatusCounts } from "../phase";
  import { isDone, type TaskStore } from "../stores/tasks.svelte";
  import type { Pager } from "../pager.svelte";
  import type { PageDir, ViewState } from "../view.svelte";

  let {
    store,
    view,
    pager,
    grace,
    filter,
    filters,
    today,
    now,
    shell,
    header,
  }: {
    store: TaskStore;
    view: ViewState;
    /** The page turn of ←/→ and ‹ ›, shared by every view. */
    pager: Pager;
    grace: Grace;
    filter: Filter;
    /** The priority and status filters (with their grace), shared by every view. */
    filters: TaskFilters;
    /** The current day. */
    today: Date;
    /** The current minute: reminder chips read it. */
    now: Date;
    /** The desktop shell: the reminder picker asks it whether notifications are on. */
    shell: ShellBridge;
    /**
     * The view's header, shown below the bar; given the period's tasks by status (completed ones
     * included, whatever show completed is) and its open tasks shown per priority.
     */
    header: Snippet<[StatusCounts, FilterCounts]>;
  } = $props();

  /** Whether an unfinished prerequisite blocks a task (the Blocked status filter reads it). */
  const blocked = (t: Task) => store.blocked(t.id);
  /**
   * Whether a task passes the priority and status filters, or is kept by their grace or was added
   * while filtered.
   */
  const prioHit = (t: Task) => filters.shows(t, blocked);
  /** The period's tasks, subtasks included, whatever is shown: the filters' match diff reads them. */
  const periodAll = $derived(
    view.period.days.flatMap((d) =>
      store.dayOrder(d, today).flatMap((t) => [t, ...store.childrenOf(t.id)]),
    ),
  );
  const presentIds = $derived(new Set(periodAll.map((t) => t.id)));
  const matchedIds = $derived(
    new Set(periodAll.filter((t) => filters.matches(t, blocked)).map((t) => t.id)),
  );
  // The match diff, before the DOM updates (see TaskList): a row that stops matching keeps its
  // place for the filter grace, by any route.
  $effect.pre(() => {
    const days = view.period.days;
    filters.track(
      `${view.mode}|${dayKey(toPbDate(days[0]))}|${days.length}|${filters.selectionKey}`,
      presentIds,
      matchedIds,
      hideFiltered,
    );
  });
  /**
   * The cells of `days`, in grid order: each day, its key, its rows after the `/` filter
   * (`textRows`: the counts read these) and the rows shown (`rows`: the priority filter too).
   */
  const cellsOf = (days: Date[]) =>
    days.map((date) => {
      const textRows = store
        .forDay(date, grace.leaving, today, filters.showsDone)
        .filter(filter.matches);
      return { date, day: dayKey(toPbDate(date)), textRows, rows: textRows.filter(prioHit) };
    });
  /** The cells shown, in grid order. */
  const cells = $derived(cellsOf(view.period.days));
  /** The renderings that are a second one of a task shown in two cells. */
  const echoed = $derived(echoes(cells));
  /** The focused day, as a key: its cell holds the selection. */
  const focusedKey = $derived(dayKey(toPbDate(view.focused)));
  /** The focused day's rows. */
  const focusedRows = $derived(cells.find((c) => c.day === focusedKey)?.rows ?? []);
  /** The weeks of a grid's cells, seven cells each, in order (one for the week view). */
  const weeksOf = <T,>(cells: T[]) =>
    Array.from({ length: cells.length / 7 }, (_, i) => cells.slice(i * 7, i * 7 + 7));
  /** The weeks of the grid. */
  const weeks = $derived(weeksOf(cells));
  /**
   * While a page turns, the neighbouring period beside the shown one (the peek): its focused day
   * and cells, with the same rule as a step and the same rows as its live page.
   */
  const peekFocus = $derived(pager.peek === null ? null : view.neighbour(pager.peek));
  const peekCells = $derived(peekFocus ? cellsOf(periodOf(view.mode, peekFocus).days) : []);
  const peekEchoed = $derived(echoes(peekCells));
  /** A peek cell's callbacks: the peek is inert, its cells only show. */
  const NOOP = () => {};
  /** The weekday names over the month's columns, Monday first. */
  const weekdays = $derived(
    cells.slice(0, 7).map((c) => c.date.toLocaleDateString(undefined, { weekday: "short" })),
  );
  /** The month shown (the focused day's): other days are a neighbouring month's. */
  const month = $derived(view.focused.getMonth());
  /** The month week whose cells show every row ("+N more" expanded), by its Monday; null if none. */
  let expandedWeek = $state<string | null>(null);
  /**
   * The task the reminder picker is open on, if any: on the row in the cell of `day` (a dayKey,
   * always the focused day's).
   */
  let reminding = $state<{ id: string; day: string; anchor: HTMLElement } | null>(null);
  /**
   * The task the status picker is open on, if any: its day's key (always the focused day's), its
   * check and its row, and whether it opened from the row's note (its note line focused).
   */
  let statusing = $state<{
    id: string;
    day: string;
    anchor: HTMLElement;
    restore: HTMLElement;
    note?: boolean;
  } | null>(null);
  /**
   * The task the picker was open on when the pointer last went down: that press closes the menu
   * (Popover), so its click on the same task's tag or check must not open it again.
   */
  let pressedOn: string | null = null;
  /** The task the link popover is open on, if any, and its row. */
  const linking = new Linking();
  // A step to another period (or a switch of view) collapses the expanded week and closes the
  // pickers and the link popover.
  let shownPeriod: string | undefined;
  $effect.pre(() => {
    const key = `${view.mode}|${dayKey(toPbDate(view.period.from))}`;
    if (key === shownPeriod) return;
    shownPeriod = key;
    expandedWeek = null;
    reminding = null;
    statusing = null;
    linking.close();
  });
  /** The week of `day`, by its Monday (the key of its month row). */
  const weekOf = (day: Date) => dayKey(toPbDate(startOfWeek(day)));
  /** The focused day's week. */
  const focusedWeek = $derived(weekOf(view.focused));
  /** The focused cell has more rows than its cap: its "+N more" is a keyboard stop. */
  const hasMore = $derived(view.mode === "month" && focusedRows.length > MONTH_CAP);
  /** A day's rows on screen: all of them, or the month's first MONTH_CAP unless its week is expanded. */
  const onScreen = (rows: Task[], day: Date) =>
    capRows(rows, view.mode === "month" && expandedWeek !== weekOf(day) ? MONTH_CAP : null).shown;
  /** The focused day's rows on screen. */
  const shownRows = $derived(onScreen(focusedRows, view.focused));
  /**
   * The tasks the period's cells show before the priority filter, each once (an echo or a row
   * under the cap counts): the counter's counts ignore the active level.
   */
  const periodUnique = $derived(
    new Map(cells.flatMap((c) => c.textRows.map((t) => [t.id, t] as const))),
  );
  /** How many tasks the period's cells show (both filters). */
  const periodTasks = $derived([...periodUnique.values()].filter(prioHit).length);
  /**
   * Each filter option's count over the period's top-level tasks after `/`, each once, completed
   * ones included whatever show completed is (Done counts them).
   */
  const optionCounts = $derived(
    filterCounts(
      new Map(
        view.period.days.flatMap((d) =>
          store
            .dayOrder(d, today)
            .filter(filter.matches)
            .map((t) => [t.id, t] as const),
        ),
      ).values(),
      filters,
      blocked,
    ),
  );
  /**
   * The period's top-level tasks by status, each once, for the header's counts: like the list's,
   * without the filter and with completed ones whatever show completed is.
   */
  const counts = $derived(
    statusCounts(
      new Map(
        view.period.days.flatMap((d) => store.dayOrder(d, today).map((t) => [t.id, t] as const)),
      ).values(),
    ),
  );

  /** Expands the week starting `monday`, or collapses it if it is the expanded one. */
  function toggleWeek(monday: string) {
    expandedWeek = expandedWeek === monday ? null : monday;
  }

  /** The task whose title is being edited, if any (always in the focused day's cell). */
  let editingId = $state<string | null>(null);
  /** The task whose notes are shown, if any (always in the focused day's cell). */
  let expandedId = $state<string | null>(null);
  /**
   * The new-task line, if open: always in the focused day's cell, below row `after` (null for
   * the end of the day). Each task added moves it below that task, so adds in a row keep order.
   */
  let adding = $state<{ day: string; after: string | null } | null>(null);
  /** The keyboard selection is on the focused cell's "+N more" (no row is selected then). */
  let onMore = $state(false);
  const moreStop = $derived(onMore && hasMore && view.selectedId === null);
  /** The selected row's place among the focused day's rows on screen ("+N more" is the one after). */
  const selected = $derived(
    moreStop ? shownRows.length : shownRows.findIndex((t) => t.id === view.selectedId),
  );
  /** The selected task, if it is a row on screen. */
  const selectedTask = $derived<Task | undefined>(shownRows[selected]);
  /** The task the reminder picker is on, while it is the selected row of the focused day. */
  const remindTask = $derived(
    reminding && reminding.id === view.selectedId && reminding.day === focusedKey
      ? shownRows.find((t) => t.id === reminding?.id)
      : undefined,
  );
  /** The task the status picker is on, while it is the selected row on screen. */
  const statusTask = $derived(
    statusing && statusing.id === view.selectedId
      ? shownRows.find((t) => t.id === statusing?.id)
      : undefined,
  );
  /** The task the link popover is on, while it is the selected row. */
  const linkTask = $derived(
    linking.current && selectedTask?.id === linking.current.id ? selectedTask : undefined,
  );
  /** The task the repeat popover is open on, if any, and its row. */
  let repeating = $state<{ id: string; anchor: HTMLElement } | null>(null);
  /** The task the repeat popover is on, while it is the selected row on screen. */
  const repeatTask = $derived(
    repeating && repeating.id === selectedTask?.id ? selectedTask : undefined,
  );
  let bar: CommandBar;
  /**
   * The keyboard moves of one task in a row (Alt+↑/↓) share a session, so they undo as one step.
   * Any other key, a pointer press or a change of selection ends the run.
   */
  let run: { id: string; session: string } | null = null;

  // The popover belongs to its row: selecting another one, or the row going away, closes it.
  $effect.pre(() => {
    if (linking.current && !linkTask) linking.close();
  });

  // Selecting a row leaves "+N more"; a change of selection ends a keyboard run.
  $effect.pre(() => {
    if (view.selectedId !== null) onMore = false;
  });
  $effect(() => {
    if (run && run.id !== view.selectedId) run = null;
  });

  // Focusing another day (a switch of view, a step, a click on a day) selects in its cell: the
  // selected task if it shows there, else the day's first row. An edit, open notes or a new-task
  // line stay behind (a line opened on the day just focused, by a click on its cell, stays).
  let shownFocus: string | undefined;
  $effect.pre(() => {
    const key = focusedKey;
    if (key === shownFocus) return;
    shownFocus = key;
    untrack(() => {
      onMore = false;
      if (adding?.day !== key) adding = null;
      if (statusing?.day !== key) statusing = null;
      if (adding) view.selectedId = null;
      else if (!focusedRows.some((t) => t.id === view.selectedId)) {
        view.selectedId = focusedRows[0]?.id ?? null;
      }
      editingId = null;
      expandedId = null;
      if (reminding?.day !== key) reminding = null;
      repeating = null;
    });
  });
  // The popover belongs to its row: selecting another one, or the row going away, closes it.
  $effect.pre(() => {
    if (repeating && !repeatTask) repeating = null;
  });

  // The picker belongs to its row: selecting another one, or the row going away, closes it.
  $effect.pre(() => {
    if (reminding && !remindTask) reminding = null;
    if (statusing && !statusTask) statusing = null;
  });

  /** Focuses `day`: its cell takes the selection. */
  function selectDay(day: Date) {
    view.focusDay(day);
  }

  /**
   * Whether task `id` is still in the store. The ID-based row entry points ignore one that isn't:
   * a blank title committed by the same click deleted it.
   */
  function known(id: string): boolean {
    return store.tasks.has(id);
  }

  /** Selects task `id` in `day`'s cell, focusing the day; an unknown task is ignored. */
  function select(day: Date, id: string) {
    if (!known(id)) return;
    view.focusDay(day);
    view.selectedId = id;
  }

  /** Task `id`'s row in the cell of `day` (a key): its echo there, else its canonical row. */
  function rowIn(id: string, day: string) {
    return document.getElementById(`task-${id}-${day}`) ?? document.getElementById(`task-${id}`);
  }

  /**
   * Shift+S: opens the status picker on the task's check, closing the link, repeat and reminder
   * popovers; the focus goes back to its row.
   */
  function openStatus(id: string) {
    const restore = rowIn(id, focusedKey);
    const anchor = restore?.querySelector<HTMLElement>(".check");
    if (!restore || !anchor) return;
    repeating = null;
    reminding = null;
    linking.close();
    statusing = { id, day: focusedKey, anchor, restore };
  }

  /**
   * A right-click on task `id`'s check in `day`'s cell or a click on its tag or its note (`note`:
   * the note line focused): selects the task and opens the picker at `anchor`, unless the same
   * press just closed the picker on it (a second click closes).
   */
  function statusAt(day: Date, id: string, anchor: HTMLElement, note = false) {
    if (pressedOn === id) return;
    select(day, id);
    const key = dayKey(toPbDate(day));
    const restore = rowIn(id, key);
    if (!restore) return;
    repeating = null;
    reminding = null;
    linking.close();
    statusing = { id, day: key, anchor, restore, note };
  }

  function edit(day: Date, id: string) {
    if (!known(id)) return;
    select(day, id);
    editingId = id;
  }

  /**
   * `r`, or a click on a row's reminder: selects task `id` in `day`'s cell and opens the reminder
   * picker on that row (its echo when the cell shows the task a second time), closing the repeat
   * popover. A completed task has no reminder to set.
   */
  function openReminder(day: Date, id: string) {
    const task = store.tasks.get(id);
    if (!task || isDone(task)) return;
    select(day, id);
    const key = dayKey(toPbDate(day));
    const echo = echoed.has(`${key}|${id}`);
    const anchor = document.getElementById(echo ? `task-${id}-${key}` : `task-${id}`);
    if (!anchor) return;
    repeating = null;
    statusing = null;
    linking.close();
    reminding = { id, day: key, anchor };
  }

  function expand(day: Date, id: string) {
    if (!known(id)) return;
    select(day, id);
    expandedId = expandedId === id ? null : id;
  }

  /**
   * `l`: opens the link popover on the selected row. The anchor is the selected rendering in the
   * live page (an echo row's element has no task-based id); with none ("+N more"), nothing opens.
   */
  function openLink(id: string) {
    if (!known(id)) return;
    const anchor = live?.querySelector<HTMLElement>('li[aria-selected="true"]');
    if (!anchor) return;
    repeating = null;
    reminding = null;
    statusing = null;
    linking.open(id, anchor);
  }

  /** A row's link glyph: selects the task in `day`'s cell and opens the link popover on it, or closes it. */
  function linkFromRow(day: Date, id: string, anchor: HTMLElement) {
    if (!known(id)) return;
    select(day, id);
    repeating = null;
    reminding = null;
    statusing = null;
    linking.toggle(id, anchor);
  }

  /**
   * Shift+R, or a click on a row's cadence or repeat glyph: selects the task in `day`'s cell and
   * opens the repeat popover on its row there (an echo's rendering when the cell shows one), closing
   * the other popovers. Nothing happens on a subtask, nor on a completed task that doesn't repeat
   * (it can't start a series).
   */
  async function openRepeat(day: Date, id: string) {
    const task = store.tasks.get(id);
    if (!task || !store.mayRepeat(task)) return;
    if (view.selectedId !== id || dayKey(toPbDate(day)) !== focusedKey) {
      // The row takes the focus as it becomes selected: let it, so the popover takes it next.
      adding = null;
      select(day, id);
      await tick();
    }
    const key = dayKey(toPbDate(day));
    const suffix = echoed.has(`${key}|${id}`) ? `-${key}` : "";
    const anchor = live?.querySelector<HTMLElement>(`[id="task-${id}${suffix}"]`);
    if (!anchor) return;
    linking.close();
    reminding = null;
    statusing = null;
    repeating = { id, anchor };
  }
  /** j/k: selects the next row of the focused day in direction `dir`, or its "+N more". */
  function step(dir: 1 | -1) {
    const i = rowStep(selected, dir, shownRows.length, hasMore);
    if (i < 0) return;
    if (i < shownRows.length) {
      view.selectedId = shownRows[i].id;
      return;
    }
    view.selectedId = null;
    onMore = true;
  }

  /** Puts the caret in the bar, leaving the rows. */
  function focusBar() {
    view.selectedId = null;
    onMore = false;
    adding = null;
    bar.focus();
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
    } else if (then === "next") openLine(task.id);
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

  /**
   * A row's filter grace ends (it stopped matching): if it still doesn't show (matching again, or
   * added while filtered, keeps it), the selection and any edit move off it.
   */
  function hideFiltered(id: string) {
    const task = focusedRows.find((t) => t.id === id);
    if (task && !filters.matches(task, blocked) && !filters.wasAdded(id)) leave(id);
  }

  const actions = $derived(
    rowActions(store, grace, hide, { filters, blocked, onhide: hideFiltered }),
  );

  /** A day's full order, for planMove: another day's block shows only part of it. */
  const dayTasks: DayTasks = (d) => store.dayTasks(d);

  /**
   * Alt+↑/↓: moves the selected task past the row above or below it in the focused cell, by the
   * landing rule; at an end of the cell, or where it would not change the order, it does nothing.
   */
  function moveSelected(dir: "up" | "down") {
    const id = selectedTask?.id;
    if (!id) return;
    const day = toPbDate(view.focused);
    // Cells show top-level tasks only (ADR 0019): a parent moves with its subtasks, by the core.
    const top = shownRows.map((task) => ({ task, depth: 0 as const, context: false }));
    const drop = keyboardDrop(top, id, dir, day);
    const order = store.dayOrder(view.focused, today);
    const move = drop && planMove(order, id, drop, day, dayTasks, () => []);
    if (!move) return;
    if (run?.id !== id) run = { id, session: crypto.randomUUID() };
    store.move(id, move, run.session);
  }

  /** Where a dragged task would land: a row's edge (the indicator) or a day's empty area. */
  let dropAt = $state<DropTarget | null>(null);
  /** The live page's pane: its grid is the one whose rows slide to their new places. */
  let live = $state<HTMLElement>();
  /**
   * Rows slide to their new places when one changes place or day, whatever moved it: a drop, a
   * keyboard move, undo or redo, or another client. Echo renderings don't take part: each task
   * slides from and to its canonical rendering.
   */
  const flip = createFlip(() => live?.querySelector<HTMLElement>(".grid") ?? undefined);
  /** The canonical renderings, as "<dayKey>|<id>" in grid order, as last shown. */
  let shownKeys: string[] = [];
  /** The view and period (as `mode|first day`) those renderings were shown in. */
  let keysPeriod: string | undefined;
  /** Whether a row moved and the rows' old places are recorded, to slide from. */
  let sliding = false;
  /** The task just dropped: it lands where its drag preview was let go, without a slide. */
  let landed: string | null = null;

  // Before a row changes place or day, record where the rows are; once they show it, slide them.
  // A switch of view or a step to another period moves no row: the cells are new, so nothing
  // slides, and the rows aren't measured (that would lay out the old and the new view in the
  // switch's first frame, calendar-views AC-6).
  $effect.pre(() => {
    const keys = cells.flatMap((c) =>
      c.rows.map((t) => `${c.day}|${t.id}`).filter((k) => !echoed.has(k)),
    );
    const period = `${view.mode}|${dayKey(toPbDate(view.period.from))}`;
    const samePeriod = period === keysPeriod;
    keysPeriod = period;
    if (samePeriod && relocated(shownKeys, keys)) {
      flip.before();
      sliding = true;
    }
    shownKeys = keys;
  });
  $effect(() => {
    void cells;
    if (!sliding) return;
    sliding = false;
    flip.play(landed ? [landed] : []);
  });

  /**
   * Drops the dragged task. On a row's edge, the drop point is between that row and the row shown
   * on the other side of it in the cell (the dragged task left out), and the cell's landing rule
   * places it, always on the cell's day; below the last shown row of a capped cell, or on a cell's
   * empty area, it goes to the end of the day. A cancelled drop (`target` null) does nothing.
   */
  function dropTask(source: DragData, target: DropTarget | null) {
    run = null;
    const c = target && cells.find((c) => c.day === target.day);
    const task = store.tasks.get(source.id);
    if (!target || !c || !task) return;
    const day = toPbDate(c.date);
    let move: MoveTarget | null;
    if (target.type === "day") move = planAppend(source.id, day, dayTasks);
    else {
      const shown = onScreen(c.rows, c.date);
      const rows = shown.filter((t) => t.id !== source.id);
      const i = rows.findIndex((t) => t.id === target.id);
      if (i < 0) return;
      if (target.edge === "bottom" && i === rows.length - 1 && shown.length < c.rows.length) {
        move = planAppend(source.id, day, dayTasks);
      } else {
        const drop: Drop =
          target.edge === "top"
            ? { above: rows[i - 1]?.id, below: target.id }
            : { above: target.id, below: rows[i + 1]?.id };
        move = planCellDrop(task, drop, day, store.dayOrder(c.date, today), dayTasks);
      }
    }
    if (!move) return;
    landed = source.id;
    store.move(source.id, move);
    void tick().then(() => (landed = null));
  }

  onMount(() =>
    monitorTasks({
      onHover: (target) => (dropAt = target),
      onDrop: dropTask,
    }),
  );

  /** Adds a task to the end of the focused day (the bar). */
  function add(title: string) {
    const trimmed = title.trim();
    // Never takes the filters' values: added while filtered, it stays shown for the period.
    if (trimmed) filters.noteAdded(store.add(trimmed, view.focused));
  }

  /** Opens the focused day's new-task line, below row `after` (null: at the end of the day). */
  function openLine(after: string | null) {
    adding = { day: focusedKey, after };
    view.selectedId = null;
    onMore = false;
  }

  /** A click on `day`'s empty area: focuses the day and opens its new-task line at the end. */
  function openLineIn(day: Date) {
    view.focusDay(day);
    adding = { day: dayKey(toPbDate(day)), after: null };
    view.selectedId = null;
    onMore = false;
  }

  /** Adds the line's task to `day`, below the line's row (else at the end); the line moves below it. */
  function submitLine(day: Date, title: string) {
    const trimmed = title.trim();
    if (!trimmed || !adding) return;
    const after = adding.after ?? undefined;
    const id = store.add(trimmed, day, after);
    filters.noteAdded(id);
    adding = { ...adding, after: id };
  }

  /**
   * Keys on the new-task line: ↑ and Esc go back to the row it is below (the last row for the
   * line at the end), ↓ to the next one.
   */
  function lineKeydown(e: KeyboardEvent) {
    if (e.isComposing || !adding) return;
    const after = adding.after;
    const at = after === null ? -1 : shownRows.findIndex((t) => t.id === after);
    const anchor = at >= 0 ? at : shownRows.length - 1;
    let to: number;
    if (e.key === "ArrowUp" || e.key === "Escape") to = anchor;
    else if (e.key === "ArrowDown" && anchor < shownRows.length - 1) to = anchor + 1;
    else return;
    e.preventDefault();
    const rows = shownRows;
    // Leave the field first: a selected row only takes the focus from outside a text field.
    (e.currentTarget as HTMLInputElement).blur();
    view.selectedId = rows[to]?.id ?? null;
  }

  /** Keys that only modify others (e.g. Alt pressed again between moves) don't end a run. */
  const MODIFIERS = new Set(["Alt", "Shift", "Meta", "Control"]);

  function keydown(e: KeyboardEvent) {
    const moveKey = e.altKey && (e.key === "ArrowUp" || e.key === "ArrowDown");
    if (!moveKey && !MODIFIERS.has(e.key)) run = null;
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    const task = selectedTask;
    if (e.metaKey && e.key === "Backspace") {
      if (task) {
        e.preventDefault();
        remove(task);
      }
      return;
    }
    if (moveKey && !e.metaKey && !e.ctrlKey && !e.shiftKey) {
      e.preventDefault();
      moveSelected(e.key === "ArrowUp" ? "up" : "down");
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.shiftKey && e.key.startsWith("Arrow")) {
      const day = dayStep(view.mode, view.focused, e.key);
      if (!day) return;
      e.preventDefault();
      selectDay(day);
      return;
    }
    switch (e.key) {
      case "ArrowDown":
      case "j":
        step(1);
        break;
      case "ArrowUp":
      case "k":
        step(-1);
        break;
      case "n":
        openLine(null);
        break;
      case "/":
        filter.open();
        focusBar();
        break;
      case "Enter":
        if (moreStop && !e.shiftKey) {
          toggleWeek(focusedWeek);
          break;
        }
        if (!task) return;
        if (e.shiftKey) expand(view.focused, task.id);
        else edit(view.focused, task.id);
        break;
      case "x":
        if (!task) return;
        actions.toggleDone(task);
        break;
      case "s":
        if (!task) return;
        actions.toggleDoing(task);
        break;
      case "p":
        if (!task) return;
        actions.cyclePriority(task, 1);
        break;
      case "r":
        if (!task) return;
        openReminder(view.focused, task.id);
        break;
      case "P":
        if (!task || !e.shiftKey) return;
        actions.cyclePriority(task, -1);
        break;
      case " ":
        if (!task) return;
        actions.cycle(task);
        break;
      case "S":
        if (!task || !e.shiftKey) return;
        openStatus(task.id);
        break;
      case "l":
        if (!task) return;
        openLink(task.id);
        break;
      case "R":
        if (!task || !e.shiftKey) return;
        void openRepeat(view.focused, task.id);
        break;
      case "Escape":
        // An expanded week collapses first.
        if (expandedWeek !== null) {
          expandedWeek = null;
          break;
        }
        if (expandedId && expandedId === view.selectedId) {
          expandedId = null;
          break;
        }
        // Leaving the rows (or nothing at all) goes back to the bar, ready to type. The filters
        // stay while a row is selected, so Esc from a match returns to the filter; with no row
        // selected Esc clears the `/`, priority and status filters.
        if (!task) {
          filter.clear();
          filters.clear();
        }
        focusBar();
        break;
      default:
        return;
    }
    e.preventDefault();
  }
</script>

<CommandBar
  bind:this={bar}
  {filter}
  dayName={dayName(view.focused, view.offset)}
  matches={periodTasks}
  reachable={shownRows.length}
  onsubmit={add}
  onfocus={() => {
    view.selectedId = null;
    onMore = false;
  }}
  onleave={(to) =>
    (view.selectedId = (to === "first" ? shownRows[0] : shownRows.at(-1))?.id ?? null)}
  onclear={() => filters.clear()}
/>

<!-- The capture runs before the picker's own (it mounts later), while the picker is still open. -->
<svelte:window
  onkeydown={keydown}
  onpointerdown={() => (run = null)}
  onpointerdowncapture={() => (pressedOn = statusing?.id ?? null)}
/>

{@render header(counts, optionCounts)}

{#snippet dayCell(c: (typeof cells)[number], week: string)}
  {@const isMonth = view.mode === "month"}
  <DayCell
    {store}
    day={c.date}
    {today}
    {now}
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
    {dropAt}
    adding={adding?.day === c.day}
    addAfter={adding?.after ?? null}
    more={moreStop && c.day === focusedKey}
    {actions}
    query={filter.query}
    onselectday={() => selectDay(c.date)}
    onselect={(id) => select(c.date, id)}
    onedit={(id) => edit(c.date, id)}
    oncommit={commit}
    oncancel={() => (editingId = null)}
    onexpand={(id) => expand(c.date, id)}
    onreminder={(id) => openReminder(c.date, id)}
    ondelete={remove}
    onstatus={(id, anchor, note) => statusAt(c.date, id, anchor, note)}
    onlink={(id, el) => linkFromRow(c.date, id, el)}
    onexpandweek={() => toggleWeek(week)}
    onaddopen={() => openLineIn(c.date)}
    onadd={(title) => submitLine(c.date, title)}
    onaddkeydown={lineKeydown}
    onaddclose={() => (adding = null)}
    onrepeat={(id) => void openRepeat(c.date, id)}
  />
{/snippet}

<!--
  Only the cells scroll (AC-29): the month's weeks in one region under the fixed weekday row, and
  each week column on its own under its heading (DayCell), the columns as tall as the window
  allows. The live page holds the selection, the edits, the new-task line and the expanded week; the peek
  (dir ±1) shows its cells only, inert: the month's in a plain clipped box, the week's columns
  each with its first rows.
-->
{#snippet page(dir: PageDir | 0)}
  {#if view.mode === "month"}
    {#if dir === 0}
      <!-- The weekday row's height: it sizes the row and keeps scrolled-to rows below it. -->
      <ScrollRegion --sticky-top="17px">
        {@render monthGrid(weeks, month, dir)}
      </ScrollRegion>
    {:else if peekFocus}
      <div class="peek" style:--sticky-top="17px">
        {@render monthGrid(weeksOf(peekCells), peekFocus.getMonth(), dir)}
      </div>
    {/if}
  {:else}
    <div class="grid week">
      {#each dir === 0 ? cells : peekCells as c (c.day)}
        {@render cell(c, cells[0].day, dir)}
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet monthGrid(weeks: (typeof cells)[], month: number, dir: PageDir | 0)}
  <div class="grid month">
    <span class="wk corner"></span>
    {#each weekdays as name, i (i)}
      <span class="weekday" aria-hidden="true">{name}</span>
    {/each}
    {#each weeks as week (week[0].day)}
      <span class="wk" title="Week {isoWeek(week[0].date)}">W{isoWeek(week[0].date)}</span>
      {#each week as c (c.day)}
        {#if dir === 0}
          {@render dayCell(c, week[0].day)}
        {:else}
          {@render peekCell(c, month)}
        {/if}
      {/each}
    {/each}
  </div>
{/snippet}

{#snippet cell(c: (typeof cells)[number], week: string, dir: PageDir | 0)}
  {#if dir === 0}
    {@render dayCell(c, week)}
  {:else}
    {@render peekCell(c, month)}
  {/if}
{/snippet}

<!--
  A peek's cell: its rows as on its live page (a month card's first MONTH_CAP, a week column's
  first FIRST_ROWS), with no selection, edit, drop indicator or new-task line.
-->
{#snippet peekCell(c: (typeof cells)[number], month: number)}
  {@const isMonth = view.mode === "month"}
  <DayCell
    {store}
    day={c.date}
    {today}
    {now}
    rows={c.rows}
    cap={isMonth ? MONTH_CAP : null}
    limit={isMonth ? null : FIRST_ROWS}
    month={isMonth}
    expanded={false}
    wide={!isMonth && peekFocus !== null && c.day === dayKey(toPbDate(peekFocus))}
    focused={false}
    dimmed={isMonth && c.date.getMonth() !== month}
    echoes={peekEchoed}
    selectedId={null}
    editingId={null}
    expandedId={null}
    leaving={(id) => grace.leaving.has(id) && !store.showCompleted}
    dropAt={null}
    adding={false}
    addAfter={null}
    more={false}
    {actions}
    query={filter.query}
    onselectday={NOOP}
    onselect={NOOP}
    onedit={NOOP}
    oncommit={NOOP}
    oncancel={NOOP}
    onexpand={NOOP}
    ondelete={NOOP}
    onlink={NOOP}
    onexpandweek={NOOP}
    onaddopen={NOOP}
    onadd={NOOP}
    onaddkeydown={NOOP}
    onaddclose={NOOP}
    onreminder={NOOP}
    onrepeat={NOOP}
  />
{/snippet}

<PageTrack {pager} fill={view.mode === "week"} bind:live {page} />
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
{#if repeating && repeatTask}
  <RepeatPopover
    {store}
    task={repeatTask}
    anchor={repeating.anchor}
    onclose={() => (repeating = null)}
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

{#if linking.current && linkTask}
  <LinkPopover
    {store}
    task={linkTask}
    anchor={linking.current.anchor}
    day={view.focused}
    onclose={() => linking.close()}
  />
{/if}

<style>
  /*
    The week: seven columns, the focused one wide. Its width follows the focus with a flex-grow
    transition: a layout change the user triggers, the one exception to transform/opacity-only
    motion (design.md); --motion is 0 under reduced motion, so it snaps. The columns fill the
    window's height left over, each scrolling on its own (AC-29).
  */
  .grid.week {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    align-items: stretch;
    gap: var(--space-1);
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
  /* The month peek: cut at the live page's height, like the region scrolled to its top. */
  .peek {
    min-height: 0;
    overflow: hidden;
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
  /*
    The weekday row stays on top of the region while the weeks scroll under it (AC-29), as tall
    as the region's --sticky-top, its scroll padding.
  */
  .weekday,
  .corner {
    position: sticky;
    top: 0;
    z-index: 1;
    box-sizing: border-box;
    height: var(--sticky-top);
    padding-bottom: var(--space-1);
    background: var(--bg);
  }
  .corner {
    padding-top: 0;
  }
  .wk {
    padding-top: 7px;
    text-align: right;
  }
</style>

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
  visible row (presses in a row are one undo step), `c` hides or shows a parent's subtasks
  (on a subtask, its parent's, selecting the parent), Tab nests the selected task as the last
  subtask of the top-level task above it and Shift+Tab moves a subtask out, right after its
  parent. Where a key has nothing to act on (Tab on a subtask, a parent, the first task or under
  a done one; Shift+Tab on a top-level task; `c` on a task without subtasks) the row nudges: a
  short shake, nothing changes. Enter in a title editor opens a new-task line below the row, at
  its level: a subtask's line adds the next subtask, a top-level task's line (below its whole
  block) the next top-level task. Tab and Shift+Tab work the same while typing, in a title or on
  a new-task line (on the line, they change where the task will go; the bar's Tab moves the line
  under the last task). Subtasks show indented below their parent (tree.ts); the header counts
  only top-level tasks. The filter shows a matching subtask under its parent, dimmed as context
  when the parent itself doesn't match. The day's own keys (←/→,
  `t`) are the app's. A task completed while completed tasks are hidden stays, dimmed, for a grace period
  (`--grace`), so a mis-click is easy to take back. Rows are dragged to a new place (dnd.ts): the
  drop reads the visible rows around it and the landing rule (order.ts) turns it into a move.
  Whenever the order changes, the rows slide to their new places, and a row nested or moved out
  in place slides sideways (flip.ts).
-->
<script lang="ts">
  import { onDestroy, onMount, tick, type Snippet } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { SvelteSet } from "svelte/reactivity";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { dayKey, toPbDate } from "../day";
  import { monitorTasks, type DragData, type DropTarget } from "../dnd";
  import { createFlip, reordered, type Shown } from "../flip";
  import { isTextField } from "../keys";
  import { cssMs, shake } from "../motion";
  import { dragDrop, keyboardDrop, planMove, type DayTasks, type Drop } from "../order";
  import { nextPriority, type Direction } from "../priority";
  import { isDoing, isDone, MAX_TITLE_LEN, type TaskStore } from "../stores/tasks.svelte";
  import { blockEnd, lineNestTarget, matches, nestTarget, progress } from "../tree";
  import LinkPopover from "./LinkPopover.svelte";
  import TaskRow from "./TaskRow.svelte";

  /** The grace period if the `--grace` token can't be read (it is the token's value). */
  const GRACE_FALLBACK_MS = 600;

  let {
    store,
    day,
    today,
    offset,
    dayName,
    header,
  }: {
    store: TaskStore;
    /** The day shown. */
    day: Date;
    /** The current day: only its view carries over unfinished tasks from earlier days. */
    today: Date;
    /** The day shown, in days from today; changes when the user moves to another day. */
    offset: number;
    /** How the day reads in a sentence: "today", "tomorrow", "Fri, Dec 4". */
    dayName: string;
    /** The day's header, shown below the bar; given the counts of open and in-progress tasks. */
    header: Snippet<[{ open: number; doing: number }]>;
  } = $props();

  /** Tasks completed in their grace period, still shown while completed tasks are hidden. */
  const leaving = new SvelteSet<string>();
  /** The timers that end each grace period. */
  const graceTimers = new Map<string, ReturnType<typeof setTimeout>>();
  /** The bar's text: a new task, or the filter while filtering. */
  let draft = $state("");
  /**
   * Whether the bar filters the list. `/` turns it on as a command: the bar's icon changes and
   * the `/` itself is not kept in the text. Backspace on an empty filter or Esc turns it off.
   */
  let filtering = $state(false);
  /** The filter, lower-cased; empty when not filtering. */
  const query = $derived(filtering ? draft.trim().toLowerCase() : "");
  /** The day's top-level tasks as shown without a filter: the header counts them. */
  const all = $derived(store.forDay(day, leaving, today));
  /** The day shown, as a key: rows from an earlier day are carried over. */
  const dayShown = $derived(dayKey(toPbDate(day)));
  const doing = $derived(all.filter(isDoing).length);
  const open = $derived(all.filter((t) => !isDone(t)).length - doing);
  /** The visible rows: each top-level task followed by its visible subtasks, filtered by `query`. */
  const rows = $derived(store.rows(toPbDate(day), leaving, toPbDate(today), query));
  const tasks = $derived(rows.map((r) => r.task));
  /** How many shown tasks the filter matched (not their context, nor a match's subtasks). */
  const matching = $derived(tasks.filter((t) => matches(t, query)).length);
  /** The selected task, if any. */
  let selectedId = $state<string | null>(null);
  /** The task whose title is being edited, if any. */
  let editingId = $state<string | null>(null);
  /** The task whose notes are shown, if any. */
  let expandedId = $state<string | null>(null);
  /**
   * The new-task line opened in the list (Enter on an edit), if any: a task typed there is added
   * right after task `after` (as the last subtask when unset) under `parent` (top-level when
   * null). Tab and Shift+Tab on the line change where it goes before anything is added.
   */
  let line = $state<{ after?: string; parent: string | null } | null>(null);
  /** The task the link popover is open on, if any, and its row. */
  let linking = $state<{ id: string; anchor: HTMLElement } | null>(null);
  let belowDraft = $state("");
  let newInput: HTMLInputElement;
  let bar: HTMLFormElement;
  /** The new-task line's row, while it is open. */
  let lineRow: HTMLLIElement | undefined = $state();
  /** The last nudge of the bar or the new-task line, so the next one can cancel it. */
  let lineShake: Animation | undefined;
  /** The task being dragged, if any. */
  let dragId = $state<string | null>(null);
  /** The drag's target under the pointer; null when not over a row. */
  let dropAt = $state<DropTarget | null>(null);
  /** Where the dragged task would land, and where the drop indicator shows it. */
  const landing = $derived(
    dragId && dropAt ? dragDrop(rows, dragId, dropAt, nestable(dragId)) : null,
  );
  /**
   * The keyboard moves of one task in a row (Alt+↑/↓) share a session, so they undo as one step.
   * Any other key, a pointer press or a change of selection ends the run.
   */
  let run: { id: string; session: string } | null = null;
  let list: HTMLUListElement;
  /**
   * Rows slide to their new places when the order changes, whatever changed it: a drop, a
   * keyboard move, undo or redo, or another client.
   */
  const flip = createFlip(() => list, ".line");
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

  const selected = $derived(tasks.findIndex((t) => t.id === selectedId));
  /** The task the link popover is on, while it is the selected row. */
  const linkTask = $derived(
    linking && linking.id === selectedId ? tasks.find((t) => t.id === linking?.id) : undefined,
  );
  /**
   * The row the new-task line shows below: the row it adds after, or below the whole block of a
   * top-level task (a task added after a parent goes after its subtasks), or below the parent's
   * block when it adds a last subtask.
   */
  const lineAt = $derived(line && blockEnd(rows, line.after ?? line.parent ?? ""));

  /** Selects row `i`, kept within the list. */
  function select(i: number) {
    closeBelow();
    selectedId = tasks[Math.min(Math.max(i, 0), tasks.length - 1)]?.id ?? null;
  }

  function focusNew() {
    selectedId = null;
    closeBelow();
    newInput.focus();
  }

  function edit(id: string) {
    closeBelow();
    selectedId = id;
    editingId = id;
  }

  function commit(id: string, title: string, then: "none" | "next" | "notes") {
    editingId = null;
    const task = store.tasks.get(id);
    if (!task) return;
    const trimmed = title.trim();
    if (!trimmed) {
      remove(id);
      return;
    }
    if (trimmed !== task.title) store.update(id, { title: trimmed });
    if (then === "notes") {
      selectedId = id;
      expandedId = id;
      return;
    }
    if (then !== "next") return;
    selectedId = null;
    // The next task goes at the same level: a sibling subtask after a subtask, a top-level task
    // after a top-level one's whole block. At the end of the list, that's the bar's job.
    const parent = task.parentId || null;
    if (!parent && blockEnd(rows, id) === tasks.at(-1)?.id) newInput.focus();
    else line = { after: id, parent };
  }

  function cancel() {
    editingId = null;
  }

  /** Deletes the task, moving the selection to the next row (or the previous one). */
  function remove(id: string) {
    const i = tasks.findIndex((t) => t.id === id);
    if (selectedId === id) selectedId = (tasks[i + 1] ?? tasks[i - 1])?.id ?? null;
    if (editingId === id) editingId = null;
    store.remove(id);
  }

  type Status = "open" | "doing" | "done";
  const statusOf = (t: { phase: number }): Status =>
    isDone(t as never) ? "done" : isDoing(t as never) ? "doing" : "open";
  /** A click on the check and Space: open → in progress → done → open. */
  const NEXT: Record<Status, Status> = { open: "doing", doing: "done", done: "open" };

  /**
   * Moves the task to `to`. With completed tasks hidden, a task that reaches done stays for the
   * grace period, then hides; changing it again meanwhile keeps it. A parent's grace period keeps
   * the subtasks completed with it, so its block leaves together; reopening a subtask reopens its
   * done parent (ADR 0019), which then stays.
   */
  function setStatus(id: string, to: Status) {
    const task = store.tasks.get(id);
    if (!task) return;
    const from = statusOf(task);
    if (from === to) return;
    release(id);
    if (to === "done") store.complete(id);
    else if (to === "doing") store.startTask(id);
    else if (from === "done") store.uncomplete(id);
    else store.stopTask(id);
    const parent = task.parentId && store.tasks.get(task.parentId);
    if (parent && !isDone(parent)) release(parent.id);
    if (to !== "done" || store.showCompleted) return;
    leaving.add(id);
    graceTimers.set(
      id,
      setTimeout(() => hide(id), cssMs("--grace", GRACE_FALLBACK_MS)),
    );
  }

  function cycle(id: string) {
    const task = store.tasks.get(id);
    if (task) setStatus(id, NEXT[statusOf(task)]);
  }

  /** `x`: complete, or reopen a completed task. */
  function toggleDone(id: string) {
    const task = store.tasks.get(id);
    if (task) setStatus(id, isDone(task) ? "open" : "done");
  }

  /** `s`: start, or stop a task in progress. */
  function toggleDoing(id: string) {
    const task = store.tasks.get(id);
    if (task) setStatus(id, isDoing(task) ? "open" : "doing");
  }

  /** `p` and a click on the dot: the next priority (`dir` 1), or the previous one (Shift+P). */
  function cyclePriority(id: string, dir: Direction) {
    const task = store.tasks.get(id);
    if (task) store.setPriority(id, nextPriority(task.priority, dir));
  }

  /** Ends a task's grace period early (its status changed again): it stays. */
  function release(id: string) {
    clearTimeout(graceTimers.get(id));
    graceTimers.delete(id);
    leaving.delete(id);
  }

  /**
   * Ends a task's grace period; if the selected row hides with it (the task, or a subtask in its
   * block), the selection moves to the next row still shown, else the previous one.
   */
  function hide(id: string) {
    const before = tasks;
    graceTimers.delete(id);
    leaving.delete(id);
    if (!selectedId) return;
    const still = new Set(tasks.map((t) => t.id));
    if (still.has(selectedId)) return;
    const i = before.findIndex((t) => t.id === selectedId);
    if (i < 0) return;
    const next = before.slice(i + 1).find((t) => still.has(t.id));
    selectedId = (next ?? before.slice(0, i).findLast((t) => still.has(t.id)))?.id ?? null;
  }

  /**
   * Whether row `task` fades out: it is done and in its grace period, or completed with a parent
   * in its grace period (the block leaves together).
   */
  function fading(task: Task): boolean {
    if (store.showCompleted || !isDone(task)) return false;
    return leaving.has(task.id) || (task.completedWithParent && leaving.has(task.parentId));
  }

  onDestroy(() => graceTimers.forEach((timer) => clearTimeout(timer)));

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
    if (!target) return;
    const point = dragDrop(rows, source.id, target, nestable(source.id));
    const move = point && plan(source.id, point.drop);
    if (!move) return;
    if (move.parent) expandFor(move.parent);
    landed = [source.id, ...store.childrenOf(source.id).map((t) => t.id)];
    store.move(source.id, move);
    void tick().then(() => (landed = []));
  }

  /**
   * Whether dragged task `source` may become a subtask of `parent`: it has no subtasks of its own
   * (hidden ones count) and `parent` is not done (ADR 0019).
   */
  function nestable(source: string) {
    return (parent: string) => {
      const p = store.tasks.get(parent);
      return !!p && parent !== source && !isDone(p) && store.childrenOf(source).length === 0;
    };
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
    void tasks;
    if (!sliding) return;
    sliding = false;
    flip.play(landed);
  });

  // A change of selection ends a keyboard run.
  $effect(() => {
    if (run && run.id !== selectedId) run = null;
  });

  onMount(() =>
    monitorTasks({
      onStart: (source) => (dragId = source.id),
      onHover: (target) => (dropAt = target),
      onDrop: dropTask,
    }),
  );

  // Going to another day starts it fresh: no selection, edit or open notes carried along. A
  // rollover at midnight keeps them: the offset from today stays the same.
  let shownOffset: number | undefined;
  $effect.pre(() => {
    const prev = shownOffset;
    if (offset === prev) return;
    shownOffset = offset;
    if (prev === undefined) return;
    selectedId = null;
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

  // An empty day opens ready to type: the caret on the new-task line is the invitation.
  onMount(() => {
    if (tasks.length === 0) newInput.focus();
  });

  /** Shakes the task's row: a key had nothing to act on there. Nothing changes. */
  function nudge(id: string) {
    nudged = { id, n: nudged.n + 1 };
  }

  /**
   * Tab: nests the task as the last subtask of the visible top-level task above it (which
   * expands); nudges when there is none, it is done, or the task is a subtask or has subtasks.
   */
  function indent(id: string) {
    const parent = nestTarget(rows, id, (t) => store.childrenOf(t).length > 0);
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
    if (hide && selectedId && store.tasks.get(selectedId)?.parentId === parent.id) {
      selectedId = parent.id;
    }
  }

  /** Expands or collapses the task's notes; the task becomes the selected one. */
  function expand(id: string) {
    closeBelow();
    selectedId = id;
    expandedId = expandedId === id ? null : id;
  }

  function saveNotes(id: string, notes: string, session: string) {
    if (store.tasks.has(id)) store.update(id, { notes }, session);
  }

  /**
   * Adds a task to the day, after task `after` (else at the end), as a subtask of `parent` if
   * given; returns its ID, if added.
   */
  function add(title: string, after?: string, parent?: string): string | undefined {
    const trimmed = title.trim();
    if (trimmed) return store.add(trimmed, day, after, parent);
  }

  // Optimistic: the task shows at once and the bar stays focused for the next one. With a
  // filter, Enter goes to the first match instead (a context row is not a match).
  function submit(e: SubmitEvent) {
    e.preventDefault();
    if (filtering) {
      if (tasks.length === 0) return;
      newInput.blur();
      select(tasks.findIndex((t) => matches(t, query)));
      return;
    }
    add(draft);
    draft = "";
  }

  /**
   * Keys on the bar: ↓ goes to the first row (also while filtering), ↑ on an empty bar to the
   * last one, and Esc clears the bar (text and filter) but keeps it focused: the bar, empty and
   * ready to type, is where a run of Esc presses always ends.
   */
  function barKeydown(e: KeyboardEvent) {
    if (e.isComposing) return;
    if (e.key === "Tab" && !filtering) {
      e.preventDefault();
      indentBar(e.shiftKey);
      return;
    }
    if (e.key === "Escape") {
      e.preventDefault();
      draft = "";
      filtering = false;
      return;
    }
    let to: number | null;
    if (e.key === "Backspace" && filtering && !draft) {
      e.preventDefault();
      filtering = false;
      return;
    }
    if (e.key === "ArrowDown" && (!draft || filtering)) to = 0;
    else if (e.key === "ArrowUp" && !draft) to = tasks.length - 1;
    else return;
    e.preventDefault();
    newInput.blur();
    if (to !== null && tasks.length > 0) select(to);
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
      nudgeLine(bar);
      return;
    }
    expandFor(parent);
    belowDraft = draft;
    draft = "";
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
      if (lineRow) nudgeLine(lineRow);
      return;
    }
    if (outdent) {
      line = { after: to, parent: null };
      return;
    }
    expandFor(to);
    line = { parent: to };
  }

  /** Shows a collapsed parent's subtasks, for a subtask about to be added under it. */
  function expandFor(parent: string) {
    if (store.tasks.get(parent)?.collapsed) store.setCollapsed(parent, false);
  }

  /** Shakes the bar or the new-task line: a key had nothing to act on there. */
  function nudgeLine(el: HTMLElement) {
    lineShake?.cancel();
    lineShake = shake(el);
  }

  // The task goes right below the row the line was opened after, at the line's level, and the
  // line moves below it for the next one, so tasks typed in a row keep their order.
  function submitBelow(e: SubmitEvent) {
    e.preventDefault();
    if (!line) return;
    const { after, parent } = line;
    const id = add(belowDraft, after, parent ?? undefined);
    belowDraft = "";
    if (id) line = { after: id, parent };
  }

  function closeBelow() {
    line = null;
    belowDraft = "";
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

  // The line can show up again below another row (Tab, Shift+Tab): the caret goes back to the end
  // of what was typed.
  const focusOnMount: Attachment<HTMLInputElement> = (el) => {
    el.focus();
    el.setSelectionRange(el.value.length, el.value.length);
  };

  /** Keys that only modify others (e.g. Alt pressed again between moves) don't end a run. */
  const MODIFIERS = new Set(["Alt", "Shift", "Meta", "Control"]);

  function keydown(e: KeyboardEvent) {
    const moveKey = e.altKey && (e.key === "ArrowUp" || e.key === "ArrowDown");
    if (!moveKey && !MODIFIERS.has(e.key)) run = null;
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.metaKey && e.key === "Backspace") {
      if (selectedId && selected >= 0) {
        e.preventDefault();
        remove(selectedId);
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
        draft = "";
        filtering = true;
        focusNew();
        break;
      case "Enter":
        if (selected < 0) return;
        if (e.shiftKey) expand(tasks[selected].id);
        else edit(tasks[selected].id);
        break;
      case "x":
        if (selected < 0) return;
        toggleDone(tasks[selected].id);
        break;
      case "s":
        if (selected < 0) return;
        toggleDoing(tasks[selected].id);
        break;
      case "p":
        if (selected < 0) return;
        cyclePriority(tasks[selected].id, 1);
        break;
      case "P":
        if (selected < 0 || !e.shiftKey) return;
        cyclePriority(tasks[selected].id, -1);
        break;
      case " ":
        if (selected < 0) return;
        cycle(tasks[selected].id);
        break;
      case "l":
        if (selected < 0) return;
        openLink(tasks[selected].id);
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
        if (expandedId && expandedId === selectedId) {
          expandedId = null;
          break;
        }
        // Leaving the rows (or nothing at all) goes back to the bar, ready to type. The filter
        // stays while a row is selected, so Esc from a match returns to the filter.
        if (selected < 0) {
          draft = "";
          filtering = false;
        }
        focusNew();
        break;
      default:
        return;
    }
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={keydown} onpointerdown={() => (run = null)} />

<div class="cmd">
  <form bind:this={bar} class="bar" onsubmit={submit}>
    <span class="icon" aria-hidden="true">
      {#if filtering}
        <svg viewBox="0 0 16 16"><circle cx="7" cy="7" r="4.2" /><path d="M10.2 10.2l3 3" /></svg>
      {:else}
        <svg viewBox="0 0 16 16"><path d="M8 3.2v9.6M3.2 8h9.6" /></svg>
      {/if}
    </span>
    <input
      bind:this={newInput}
      bind:value={draft}
      maxlength={MAX_TITLE_LEN}
      placeholder={filtering ? "Filter tasks" : "Add a task, or / to filter"}
      oninput={() => {
        // A leading `/` is the filter command, not text.
        if (!filtering && draft.startsWith("/")) {
          filtering = true;
          draft = draft.slice(1);
        }
      }}
      aria-label="New task"
      onfocus={() => {
        selectedId = null;
        closeBelow();
      }}
      onkeydown={barKeydown}
    />
    <kbd aria-hidden="true">↵</kbd>
  </form>
  {#if filtering}
    <p class="preview">
      <span>
        {query ? `${matching} matching “${query}”` : "Filter: type to narrow the list"}
      </span>
      <span class="hint"><kbd>Esc</kbd> clear</span>
    </p>
  {:else if draft.trim()}
    <p class="preview add">
      <span>Add <b>{draft.trim()}</b> to {dayName}</span>
      <span class="hint"><kbd>↵</kbd></span>
    </p>
  {/if}
</div>

{@render header({ open, doing })}

<ul bind:this={list} class="list" role="listbox" aria-label="Tasks">
  {#each rows as { task, depth, context }, i (task.id)}
    <TaskRow
      {task}
      {query}
      {depth}
      {context}
      progress={depth === 0 ? progress(store.childrenOf(task.id)) : null}
      collapsed={task.collapsed}
      carried={dayKey(task.day) < dayShown}
      drop={landing?.line.id === task.id ? landing.line.edge : null}
      accepts={(source) => nestable(source)(depth === 0 ? task.id : task.parentId)}
      following={!!dragId && task.parentId === dragId}
      selected={task.id === selectedId}
      editing={task.id === editingId}
      expanded={task.id === expandedId}
      leaving={fading(task)}
      blocked={store.blocked(task.id)}
      linked={store.linksOf(task.id).length > 0}
      links={store.linksOf(task.id)}
      resolve={(id) => store.tasks.get(id)}
      {day}
      onselect={() => select(i)}
      onedit={() => edit(task.id)}
      oncommit={(title, then) => commit(task.id, title, then)}
      oncancel={cancel}
      ontoggle={() => cycle(task.id)}
      onnotes={(notes, session) => saveNotes(task.id, notes, session)}
      onexpand={() => expand(task.id)}
      ondelete={() => remove(task.id)}
      onunlink={(other) => store.unlink(task.id, other)}
      onpriority={() => cyclePriority(task.id, 1)}
      oncollapse={() => collapse(task.id)}
      nudging={nudged.id === task.id ? nudged.n : 0}
      onindent={() => indent(task.id)}
      onoutdent={() => outdent(task.id)}
    />
    {#if task.id === lineAt}
      <li
        bind:this={lineRow}
        class="row new"
        class:d1={!!line?.parent}
        role="option"
        aria-selected="true"
      >
        {#if line?.parent}
          <span class="guide" aria-hidden="true"></span>
        {/if}
        <form onsubmit={submitBelow}>
          <span class="plus" aria-hidden="true">
            <svg viewBox="0 0 14 14"><path d="M7 2.5v9M2.5 7h9" /></svg>
          </span>
          <input
            bind:value={belowDraft}
            maxlength={MAX_TITLE_LEN}
            placeholder="Add a task"
            aria-label="New task"
            onkeydown={(e) => lineKeydown(e, i)}
            onblur={() => {
              // The line moving below another row (Tab, Shift+Tab) is not leaving it.
              void tick().then(() => {
                if (!belowDraft.trim() && !document.activeElement?.closest(".new")) closeBelow();
              });
            }}
            {@attach focusOnMount}
          />
        </form>
      </li>
    {/if}
  {/each}
</ul>
{#if linking && linkTask}
  <LinkPopover
    {store}
    task={linkTask}
    anchor={linking.anchor}
    {day}
    onclose={() => (linking = null)}
  />
{/if}
{#if tasks.length === 0}
  <p class="empty">
    {#if filtering}No matches.{:else if dayName === "today"}Nothing here yet. Type above to add your
      first task.{:else}Nothing planned for {dayName}.{/if}
  </p>
{/if}

<footer class="hints" aria-hidden="true">
  <span><kbd>↑</kbd><kbd>↓</kbd> select</span>
  <span><kbd>↵</kbd> edit</span>
  <span><kbd>␣</kbd> status</span>
  <span><kbd>x</kbd> done</span>
  <span><kbd>s</kbd> start</span>
  <span><kbd>p</kbd> priority</span>
  <span><kbd>⇧</kbd><kbd>↵</kbd> notes</span>
  <span><kbd>⌥</kbd><kbd>↑</kbd><kbd>↓</kbd> move</span>
  <span><kbd>l</kbd> link</span>
  <span><kbd>⇥</kbd> nest</span>
  <span><kbd>c</kbd> subtasks</span>
  <span><kbd>←</kbd><kbd>→</kbd> day</span>
  <span><kbd>/</kbd> filter</span>
</footer>

<style>
  /* The bar stays in reach while the list scrolls. */
  .cmd {
    position: sticky;
    top: 0;
    z-index: 2;
    padding-top: var(--space-2);
    margin-bottom: 22px;
  }
  /* No focus ring: the caret is the cue. */
  .bar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px var(--space-4);
    border-radius: var(--radius-bar);
    background: var(--surface);
    box-shadow: var(--bar-shadow);
    font-size: var(--text-lg);
  }
  .bar input {
    all: unset;
    flex: 1;
    min-width: 0;
    color: var(--text);
  }
  .bar input::placeholder {
    color: var(--text-faint);
  }
  .icon {
    display: flex;
    flex: none;
    width: 20px;
    height: 20px;
    color: var(--accent);
  }
  svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.6px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  kbd {
    display: inline-block;
    min-width: 18px;
    padding: 2px 5px;
    margin: 0 1px;
    border: 1px solid var(--separator);
    border-radius: 4px;
    font:
      500 11px/1.2 ui-monospace,
      "SF Mono",
      Menlo,
      monospace;
    text-align: center;
    color: var(--text-muted);
  }
  .preview {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-2) var(--space-2) 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .preview b {
    color: var(--text);
    font-weight: 550;
    overflow-wrap: anywhere;
  }
  .hint {
    margin-left: auto;
    flex: none;
  }
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .row {
    padding: 8px var(--space-3);
    border-radius: var(--radius-row);
    line-height: var(--line);
  }
  .new {
    position: relative;
    background: var(--surface-selected);
  }
  /* A line that adds a subtask: indented and on the hairline, like a subtask's row (TaskRow). */
  .new.d1 {
    padding-left: calc(var(--space-3) + var(--indent));
  }
  .guide {
    position: absolute;
    left: calc(var(--space-3) + 8px);
    top: 0;
    bottom: 0;
    width: 1px;
    background: var(--separator);
  }
  .new form {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .plus {
    display: flex;
    flex: none;
    width: 17px;
    height: var(--glyph);
    color: var(--accent);
  }
  .new input {
    all: unset;
    flex: 1;
    min-width: 0;
    color: var(--text);
  }
  .new input::placeholder {
    color: var(--text-muted);
  }
  .empty {
    margin: var(--space-4) 0;
    text-align: center;
    color: var(--text-muted);
  }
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

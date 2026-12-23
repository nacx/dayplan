/**
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// The row intents shared by the list and the calendar cells, so every row action works the same
// in every view (ADR 0008): status and its note, priority, delete, title and notes.

import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";
import type { Grace } from "./grace.svelte";
import { nextPriority } from "./priority";
import type { Blocked } from "./filter-rules";
import type { TaskFilters } from "./task-filters.svelte";
import { isDoing, isDone, type TaskStore } from "./stores/tasks.svelte";

/** What a row can do to its task. */
export interface RowActions {
  /** `x`: completes (keeping the status note) or reopens (restoring the earlier status). */
  toggleDone(t: Task): void;
  /** `s`: starts or stops. */
  toggleDoing(t: Task): void;
  /** Space or a click on the check: open → in progress → done → reopened. */
  cycle(t: Task): void;
  /**
   * The status picker: sets any status, with `note` as its status note when given (one undo
   * step); the current status with no note changes nothing.
   */
  setPhase(t: Task, phase: Phase, note?: string): void;
  /** The status note changed to `note` (empty clears it); the status stays. */
  saveStatusNote(t: Task, note: string): void;
  /** `p` / Shift+P or a click on the dot: the next or previous priority. */
  cyclePriority(t: Task, dir: 1 | -1): void;
  /** Cmd+Backspace or the delete button. */
  remove(t: Task): void;
  /** An edit of the title ended with `title` (a blank title deletes the task). */
  commit(t: Task, title: string): void;
  /**
   * The notes changed to `text` in the editing session `session` (edits of one session undo
   * together); no session = its own undo step.
   */
  saveNotes(t: Task, text: string, session?: string): void;
}

/** How the keys read a status: waiting and Blocked are "open", like To do. */
type Status = "open" | "doing" | "done";
const statusOf = (t: Task): Status => (isDone(t) ? "done" : isDoing(t) ? "doing" : "open");
/** A click on the check and Space: open → in progress → done → open (reopen restores). */
const NEXT: Record<Status, Status> = { open: "doing", doing: "done", done: "open" };

/**
 * onhide runs when a completed row's grace ends, so the view can move its selection. `prio` is
 * the priority and status filters (their grace is the re-prioritise grace), the view's blocked
 * test, and the hide that ends a re-prioritise grace. Each action reads
 * the task's current state from the store, and does nothing if it is gone.
 */
export function rowActions(
  store: TaskStore,
  grace: Grace,
  onhide: (id: string) => void,
  prio: { filters: TaskFilters; blocked: Blocked; onhide: (id: string) => void },
): RowActions {
  /**
   * Sends one status change of `task` (`send`), `nextIsDone` when it leaves the task done. With
   * completed tasks hidden, a task that reaches done stays for the grace period, then hides;
   * changing it again meanwhile keeps it. A parent's grace period keeps the subtasks completed
   * with it, so its block leaves together; reopening a subtask reopens its done parent (ADR 0019),
   * which then stays.
   */
  function transition(task: Task, send: () => void, nextIsDone: boolean) {
    grace.cancel(task.id);
    send();
    const parent = task.parentId && store.tasks.get(task.parentId);
    if (parent && !isDone(parent)) grace.cancel(parent.id);
    if (!nextIsDone || store.showCompleted) return;
    grace.start(task.id, onhide);
  }

  /**
   * Moves the task to `to`, from the status it reads as (a waiting or Blocked task reads as open).
   * Reopening restores the status the task was completed from.
   */
  function setStatus(id: string, to: (from: Status) => Status) {
    const task = store.tasks.get(id);
    if (!task) return;
    const from = statusOf(task);
    const next = to(from);
    if (from === next) return;
    transition(
      task,
      () => {
        if (next === "done") store.complete(id);
        else if (next === "doing") store.startTask(id);
        else if (from === "done") store.uncomplete(id);
        else store.stopTask(id);
      },
      next === "done",
    );
  }

  function remove(t: Task) {
    store.remove(t.id);
  }

  return {
    toggleDone: (t) => setStatus(t.id, (from) => (from === "done" ? "open" : "done")),
    toggleDoing: (t) => setStatus(t.id, (from) => (from === "doing" ? "open" : "doing")),
    cycle: (t) => setStatus(t.id, (from) => NEXT[from]),
    setPhase(t, phase, note) {
      const task = store.tasks.get(t.id);
      if (!task) return;
      // The current status with a note edits only the note: no transition, no grace period.
      if (task.phase === phase) {
        if (note !== undefined) store.setPhase(t.id, phase, note);
        return;
      }
      transition(task, () => store.setPhase(t.id, phase, note), phase === Phase.DONE);
    },
    saveStatusNote(t, note) {
      if (store.tasks.has(t.id)) store.setStatusNote(t.id, note);
    },
    cyclePriority(t, dir) {
      const task = store.tasks.get(t.id);
      if (!task) return;
      const next = nextPriority(task.priority, dir);
      store.setPriority(t.id, next);
      // Only a row shown as a match keeps showing for the grace: a context parent (its priority
      // never matched) would otherwise briefly show its non-matching subtasks.
      const { filters, blocked } = prio;
      const shown = filters.matches(task, blocked) || filters.grace.leaving.has(t.id);
      const after = filters.matches({ ...task, priority: next }, blocked);
      if (shown && filters.active && !after) filters.grace.start(t.id, prio.onhide);
      else filters.grace.cancel(t.id);
    },
    remove,
    commit(t, title) {
      const task = store.tasks.get(t.id);
      if (!task) return;
      const trimmed = title.trim();
      if (!trimmed) remove(task);
      else if (trimmed !== task.title) store.update(t.id, { title: trimmed });
    },
    saveNotes(t, text, session) {
      if (store.tasks.has(t.id)) store.update(t.id, { notes: text }, session);
    },
  };
}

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

// The UI's single source of truth: the task graph for the loaded range, kept in sync with the
// core through WatchChanges. Views are projections of this store.
//
// Mutations are optimistic (ADR 0014): each one becomes a pending op on top of the
// server-confirmed base, so the view changes at once. Ops are sent one at a time, in order. A
// confirmed op shows the server's result until the base catches up with its revision; a failed
// one is dropped (later ops are reapplied) and a quiet notice is set.
import { create } from "@bufbuild/protobuf";
import { timestampDate, timestampNow } from "@bufbuild/protobuf/wkt";
import type { Date as PbDate } from "../../gen/google/type/date_pb";
import {
  Phase,
  TaskSchema,
  type Task,
  type WatchChangesResponse,
} from "../../gen/dayplan/v1/planner_pb";
import { clientId, type PlannerClient } from "../api/client";
import { addDays, dayKey, toPbDate } from "../day";
import { loadPref, savePref } from "../prefs";
import { rankBetween } from "../rank";

/** Days loaded around today at startup (tenet: never make the user wait). */
const RANGE_DAYS = 42;

/** Shown when a change is rolled back. */
export const ROLLBACK_NOTICE = "Couldn't save — change reverted";

/** The longest title the core accepts (domain.MaxTitleLen); inputs stop at it. */
export const MAX_TITLE_LEN = 1000;

/** The longest notes the core accepts (domain.MaxNotesLen); inputs stop at it. */
export const MAX_NOTES_LEN = 100_000;

/** The local preference key of `showCompleted`. */
const SHOW_COMPLETED_PREF = "dayplan.showCompleted";

type ChangeEvent = Pick<WatchChangesResponse, "revision" | "upserted" | "removedIds">;

/** A user intent, applied to the view at once and then sent to the core. */
type Op =
  | { kind: "add"; task: Task; after?: string } // client-chosen id: crypto.randomUUID()
  | { kind: "update"; id: string; title?: string; notes?: string; session?: string }
  | { kind: "complete" | "uncomplete" | "delete"; id: string };

/** An op in the overlay: predicted until the core answers, then the core's confirmed change. */
type Pending = { op: Op; confirmed?: ChangeEvent };

export class TaskStore {
  /** The view: the confirmed base with the pending ops applied, in order. */
  tasks = $state<Map<string, Task>>(new Map());
  /** The revision of the confirmed base. */
  revision = 0n;
  ready = $state(false);
  /** A quiet message for the user (a rolled-back change), or null. */
  notice = $state<string | null>(null);
  #showCompleted = $state(loadPref(SHOW_COMPLETED_PREF, false));

  #client: PlannerClient;
  #abort = new AbortController();
  /** Change events received while the snapshot pages load; null once they are replayed. */
  #buffered: ChangeEvent[] | null = null;
  /** The server-confirmed tasks, at `revision`. */
  #base = new Map<string, Task>();
  /** Ops not yet in the base, oldest first. */
  #pending: Pending[] = [];
  /** The send queue: each op is sent once the previous one is answered. */
  #tail: Promise<void> = Promise.resolve();

  constructor(client: PlannerClient) {
    this.#client = client;
  }

  /** Whether views include completed tasks: a local preference that persists, off by default. */
  get showCompleted(): boolean {
    return this.#showCompleted;
  }

  set showCompleted(on: boolean) {
    this.#showCompleted = on;
    savePref(SHOW_COMPLETED_PREF, on);
  }

  /**
   * Tasks in the view of the given day, in order: as domain.Task.InRange, the day's tasks,
   * unfinished ones carried over from earlier days and ones completed that day. Completed tasks
   * are left out unless `showCompleted` is set or their ID is in `keep` (e.g. ones in their
   * grace period).
   */
  forDay(day: Date, keep?: ReadonlySet<string>): Task[] {
    const key = dayKey(toPbDate(day));
    const shown = (t: Task) => this.showCompleted || !isDone(t) || !!keep?.has(t.id);
    return [...this.tasks.values()]
      .filter((t) => !t.parentId && inDay(t, key) && shown(t))
      .sort(
        (a, b) =>
          dayKey(a.day).localeCompare(dayKey(b.day)) || cmp(a.rank, b.rank) || cmp(a.id, b.id),
      );
  }

  /**
   * Watches first, then snapshots, so no change can be missed in between. Resolves once the
   * first page is in (`ready`); the remaining pages load in the background, in order, while
   * change events are buffered and then replayed if newer than the first page.
   */
  async start(): Promise<void> {
    const stream = this.#client.watchChanges({}, { signal: this.#abort.signal });
    const it = stream[Symbol.asyncIterator]();
    await it.next(); // baseline: the subscription is live
    const today = new Date();
    const range = {
      from: toPbDate(addDays(today, -RANGE_DAYS)),
      to: toPbDate(addDays(today, RANGE_DAYS)),
    };
    const first = await this.#client.getSnapshot(range, { signal: this.#abort.signal });
    this.#base = new Map(first.tasks.map((t) => [t.id, t]));
    this.revision = first.revision;
    this.#render();
    this.ready = true;
    this.#buffered = [];
    void this.#consume(it);
    void this.#loadRest(range, first.nextPageToken);
  }

  /** Fetches the pages after the first one, then replays the events buffered meanwhile. */
  async #loadRest(range: { from: PbDate; to: PbDate }, token: string): Promise<void> {
    try {
      while (token) {
        const page = await this.#client.getSnapshot(
          { ...range, pageToken: token },
          { signal: this.#abort.signal },
        );
        this.#base = this.#applyChange(this.#base, page.tasks, []);
        this.#render();
        token = page.nextPageToken;
      }
    } catch (err) {
      if (!this.#abort.signal.aborted) console.error("dayplan: failed to load", err);
    } finally {
      const buffered = this.#buffered ?? [];
      this.#buffered = null;
      for (const ev of buffered) this.#applyEvent(ev);
    }
  }

  async #consume(it: AsyncIterator<ChangeEvent>) {
    try {
      for (let r = await it.next(); !r.done; r = await it.next()) {
        if (this.#buffered) this.#buffered.push(r.value);
        else this.#applyEvent(r.value);
      }
    } catch (err) {
      if (!this.#abort.signal.aborted) console.error("dayplan: change stream failed", err);
    }
  }

  /** Applies a change event newer than the current revision; older ones are already in. */
  #applyEvent(ev: ChangeEvent): void {
    if (ev.revision <= this.revision) return;
    this.revision = ev.revision;
    this.#base = this.#applyChange(this.#base, ev.upserted, ev.removedIds);
    this.#settle();
  }

  /**
   * Adds a task with the given title to `day` (default today), right after task `after` or, when
   * not given, at the end; returns its ID.
   */
  add(title: string, day: Date = new Date(), after?: string): string {
    const pbDay = toPbDate(day);
    const task = create(TaskSchema, {
      id: crypto.randomUUID(),
      title,
      day: pbDay,
      rank: after ? this.#rankAfter(pbDay, after) : this.#rankAfterLast(pbDay),
      phase: Phase.TODO,
    });
    this.#push({ kind: "add", task, after });
    return task.id;
  }

  /** Changes a task's title and/or notes; `session` makes one undo step of a notes session. */
  update(id: string, patch: { title?: string; notes?: string }, session?: string): void {
    this.#push({ kind: "update", id, ...patch, session });
  }

  complete(id: string): void {
    this.#push({ kind: "complete", id });
  }

  uncomplete(id: string): void {
    this.#push({ kind: "uncomplete", id });
  }

  remove(id: string): void {
    this.#push({ kind: "delete", id });
  }

  /** Applies the op to the view at once and queues it to be sent after the previous ones. */
  #push(op: Op): void {
    const p: Pending = { op };
    this.#pending.push(p);
    this.#render();
    this.#tail = this.#tail.then(() => this.#send(p));
  }

  /** Sends one op. On success it keeps the core's result; on failure it rolls back. */
  async #send(p: Pending): Promise<void> {
    try {
      p.confirmed = await this.#call(p.op);
    } catch (err) {
      if (this.#abort.signal.aborted) return;
      console.error("dayplan: change failed", err);
      this.#pending = this.#pending.filter((q) => q !== p);
      this.notice = ROLLBACK_NOTICE;
    }
    this.#settle();
  }

  /** Calls the core for one op and returns its outcome as a change. */
  async #call(op: Op): Promise<ChangeEvent> {
    const opts = { signal: this.#abort.signal };
    const changed = (res: { task?: Task; revision: bigint }): ChangeEvent => ({
      revision: res.revision,
      upserted: res.task ? [res.task] : [],
      removedIds: [],
    });
    switch (op.kind) {
      case "add": {
        const { id, title, day } = op.task;
        const req = { clientId, taskId: id, title, day, afterTaskId: op.after };
        return changed(await this.#client.addTask(req, opts));
      }
      case "update": {
        const paths = [];
        if (op.title !== undefined) paths.push("title");
        if (op.notes !== undefined) paths.push("notes");
        const req = {
          clientId,
          task: { id: op.id, title: op.title, notes: op.notes },
          updateMask: { paths },
          editSession: op.session,
        };
        return changed(await this.#client.updateTask(req, opts));
      }
      case "complete":
        return changed(await this.#client.completeTask({ clientId, taskId: op.id }, opts));
      case "uncomplete":
        return changed(await this.#client.uncompleteTask({ clientId, taskId: op.id }, opts));
      case "delete": {
        const res = await this.#client.deleteTask({ clientId, taskId: op.id }, opts);
        return { revision: res.revision, upserted: [], removedIds: [op.id] };
      }
    }
  }

  /** Drops the confirmed ops the base has caught up with, then recomputes the view. */
  #settle(): void {
    this.#pending = this.#pending.filter(
      (p) => !p.confirmed || p.confirmed.revision > this.revision,
    );
    this.#render();
  }

  /** Recomputes the view: the base with every pending op applied, in order. */
  #render(): void {
    let view = this.#base;
    for (const { op, confirmed } of this.#pending) {
      view = confirmed
        ? this.#applyChange(view, confirmed.upserted, confirmed.removedIds)
        : this.#predict(view, op);
    }
    this.tasks = view;
  }

  /** The view after an op, as the core is expected to apply it. Ops on absent tasks are no-ops. */
  #predict(view: Map<string, Task>, op: Op): Map<string, Task> {
    if (op.kind === "add") {
      return view.has(op.task.id) ? view : this.#applyChange(view, [op.task], []);
    }
    if (op.kind === "delete") return this.#applyChange(view, [], [op.id]);
    const t = view.get(op.id);
    if (!t) return view;
    let next: Task;
    switch (op.kind) {
      case "update":
        next = { ...t, title: op.title ?? t.title, notes: op.notes ?? t.notes };
        break;
      case "complete":
        next = { ...t, phase: Phase.DONE, completedAt: timestampNow() };
        break;
      case "uncomplete":
        next = { ...t, phase: Phase.TODO, completedAt: undefined };
        break;
    }
    return this.#applyChange(view, [next], []);
  }

  /** Returns a copy of `base` with `upserted` set and `removed` deleted. */
  #applyChange(base: Map<string, Task>, upserted: Task[], removed: string[]): Map<string, Task> {
    const next = new Map(base);
    for (const t of upserted) next.set(t.id, t);
    for (const id of removed) next.delete(id);
    return next;
  }

  /**
   * A rank after every top-level task of the day in the view, so an added task shows last until
   * the core assigns its real rank (also last). Ranks compare as strings, so any extension of
   * the highest one sorts after it.
   */
  #rankAfterLast(day: PbDate): string {
    const key = dayKey(day);
    let last = "";
    for (const t of this.tasks.values()) {
      if (!t.parentId && dayKey(t.day) === key && t.rank > last) last = t.rank;
    }
    return last + "z";
  }

  /**
   * The rank the core gives a task added to `day` after task `after` (AddTaskRequest
   * after_task_id): right after it among the day's top-level tasks; first in the day when it is
   * carried over from an earlier day, last when it is on a later one or not in the view.
   */
  #rankAfter(day: PbDate, after: string): string {
    const a = this.tasks.get(after);
    const key = dayKey(day);
    const afterKey = a && dayKey(a.day);
    if (!a || !afterKey || afterKey > key) return this.#rankAfterLast(day);
    const prev = afterKey < key ? "" : a.rank;
    let next = "";
    for (const t of this.tasks.values()) {
      if (!t.parentId && dayKey(t.day) === key && t.rank > prev && (!next || t.rank < next)) {
        next = t.rank;
      }
    }
    return rankBetween(prev, next);
  }

  stop(): void {
    this.#abort.abort();
  }
}

/** Whether the task is completed. */
export function isDone(t: Task): boolean {
  return t.phase === Phase.DONE;
}

/** domain.Task.InRange for the one-day range [key, key]. */
function inDay(t: Task, key: string): boolean {
  if (isDone(t) && t.completedAt && dayKey(toPbDate(timestampDate(t.completedAt))) === key) {
    return true;
  }
  const day = dayKey(t.day);
  if (day > key) return false;
  return day === key || !isDone(t);
}

function cmp(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

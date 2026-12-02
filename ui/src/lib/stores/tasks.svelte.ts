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
//
// Undo and redo are ops too. The core keeps this client's undo history (ADR 0013); the store
// mirrors it (`UndoMirror`) only to predict what an undo or redo will show. The core's answer
// is the authority.
import { create } from "@bufbuild/protobuf";
import { timestampDate, timestampNow } from "@bufbuild/protobuf/wkt";
import type { Date as PbDate } from "../../gen/google/type/date_pb";
import {
  Phase,
  type Priority,
  TaskSchema,
  type LinkCandidate,
  type LinkKind,
  type Task,
  type TaskLink,
  type WatchChangesResponse,
} from "../../gen/dayplan/v1/planner_pb";
import { clientId, type PlannerClient } from "../api/client";
import { addDays, dayKey, toPbDate } from "../day";
import { loadPref, savePref } from "../prefs";
import { errors } from "../errors.svelte";
import { isBlocked, predictLink, predictUnlink } from "../links";
import type { MoveTarget } from "../order";
import { rankBetween } from "../rank";

/** Days loaded around today at startup (tenet: never make the user wait). */
const RANGE_DAYS = 42;

/** Shown when a change is rolled back. */
export const ROLLBACK_NOTICE = "Couldn't save — change reverted";

/**
 * A quiet message for the user. Each one is a distinct value (`id`), so a repeated message
 * restarts its visible period and is announced again.
 */
export type Notice = { text: string; id: number };

/** The delay before resubscribing after the change stream ends, doubled on each retry. */
const RESYNC_MIN_MS = 500;

/** The longest delay between resubscribe attempts. */
const RESYNC_MAX_MS = 30_000;

/** The longest title the core accepts (domain.MaxTitleLen); inputs stop at it. */
export const MAX_TITLE_LEN = 1000;

/** The longest notes the core accepts (domain.MaxNotesLen); inputs stop at it. */
export const MAX_NOTES_LEN = 100_000;

/** Steps the undo mirror keeps, as the core's history (core.historyLimit). */
const HISTORY_LIMIT = 100;

/** The local preference key of `showCompleted`. */
const SHOW_COMPLETED_PREF = "dayplan.showCompleted";

type ChangeEvent = Pick<WatchChangesResponse, "revision" | "upserted" | "removedIds">;

/** A user intent, applied to the view at once and then sent to the core. */
type Op =
  | { kind: "add"; task: Task; after?: string } // client-chosen id: crypto.randomUUID()
  | { kind: "update"; id: string; title?: string; notes?: string; session?: string }
  | { kind: "complete" | "uncomplete" | "start" | "stop" | "delete"; id: string }
  | { kind: "setPriority"; id: string; priority: Priority }
  | {
      kind: "move";
      id: string;
      day: PbDate;
      rank: string; // predicted, as order.ts planMove
      after?: string;
      before?: string;
      session?: string;
    }
  | { kind: "link"; dependent: string; prereq: string; linkKind: LinkKind }
  | { kind: "unlink"; a: string; b: string }
  | { kind: "undo" | "redo"; changes: Task[]; removed: string[] }; // predicted from the mirror

/**
 * An op in the overlay: predicted until the core answers, then the core's confirmed change.
 * `recorded` is what the op did to the undo mirror.
 */
type Pending = { op: Op; confirmed?: ChangeEvent; recorded?: Recorded };

export class TaskStore {
  /** The view: the confirmed base with the pending ops applied, in order. */
  tasks = $state<Map<string, Task>>(new Map());
  /** The revision of the confirmed base. */
  revision = 0n;
  ready = $state(false);
  /** A quiet message for the user (a rolled-back change), or null. */
  notice = $state<Notice | null>(null);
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
  /** This client's undo history, as the core is expected to hold it. */
  #mirror = new UndoMirror();
  /** The last day of the loaded range, once started; events keep every loaded task current. */
  #loadedTo: Date | undefined;
  /** The first day of the loaded range, once started. */
  #loadedFrom: Date | undefined;
  /** The days before the loaded range loaded for their carried-over tasks (#coverEarlierDays). */
  #earlierDays = new Set<string>();
  /**
   * The snapshot loads, one after another: the pages after the first, range extensions and the
   * reloads after the change stream ends.
   */
  #loading: Promise<void> = Promise.resolve();
  /** Resubscribe attempts since the change stream last delivered a change; sets the backoff. */
  #retries = 0;
  /** The ID of the last notice. */
  #noticeId = 0;
  /** The candidate search in flight, aborted when a newer one starts. */
  #search: AbortController | undefined;
  /** The per-day index of `tasks` (#indexed); not state, it follows `tasks`. */
  #index: DayIndex | undefined;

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
   * Unfinished tasks are carried over into `today` only (it defaults to `day`).
   */
  forDay(day: Date, keep?: ReadonlySet<string>, today: Date = day): Task[] {
    const shown = (t: Task) => this.showCompleted || !isDone(t) || !!keep?.has(t.id);
    return this.dayOrder(day, today).filter(shown);
  }

  /** Top-level tasks of `day` in display order, completed ones included (forDay filters this). */
  dayOrder(day: Date, today: Date = day): Task[] {
    const key = dayKey(toPbDate(day));
    const index = this.#indexed();
    const own = index.byDay.get(key) ?? [];
    // As domain.Task.InRange for [day, day]: the day's own tasks, done ones completed that day
    // from other days and, on today only, unfinished ones from earlier days. The carry cut is
    // made here, so the index doesn't depend on today.
    const done = (index.byCompletion.get(key) ?? []).filter((t) => dayKey(t.day) !== key);
    const carried = key === dayKey(toPbDate(today)) ? before(index.unfinished, key) : [];
    if (!done.length && !carried.length) return [...own];
    return [...carried, ...own, ...done].sort(compareTasks);
  }

  /**
   * Every loaded top-level task planned for `day`, done or not, in order: the day's full order,
   * as the core checks a move's neighbours (planMove's DayTasks). A view of another day holds only
   * part of it (dayOrder). Tasks of a day before the loaded range that were completed before it
   * are not loaded.
   */
  dayTasks(day: PbDate): Task[] {
    return [...(this.#indexed().byDay.get(dayKey(day)) ?? [])];
  }

  /** The day index of `tasks`, rebuilt on the first read after `tasks` is replaced. */
  #indexed(): DayIndex {
    const tasks = this.tasks;
    if (this.#index?.of !== tasks) this.#index = indexDays(tasks);
    return this.#index;
  }

  /**
   * Watches first, then snapshots, so no change can be missed in between. Resolves once the
   * first page is in (`ready`); the remaining pages load in the background, in order, while
   * change events are buffered and then replayed if newer than the first page.
   */
  async start(): Promise<void> {
    const it = await this.#subscribe(this.#abort.signal);
    const today = new Date();
    const range = {
      from: toPbDate(addDays(today, -RANGE_DAYS)),
      to: toPbDate(addDays(today, RANGE_DAYS)),
    };
    const next = await this.#loadRange(range, { fresh: true, limit: 1 });
    this.#render();
    this.ready = true;
    this.#loadedFrom = addDays(today, -RANGE_DAYS);
    this.#loadedTo = addDays(today, RANGE_DAYS);
    this.#buffer(it, this.#abort.signal);
    this.#loading = this.#loadRest(range, next).then(() => this.#coverEarlierDays());
  }

  /**
   * Extends the loaded range to RANGE_DAYS around `day` (the new today after a rollover), loading
   * the days not loaded yet in the background. Earlier days stay loaded.
   */
  cover(day: Date): void {
    this.coverRange(addDays(day, -RANGE_DAYS), addDays(day, RANGE_DAYS));
  }

  /**
   * Extends the loaded range to cover `from`..`to` (a calendar view's period and its
   * neighbours), loading only the days not loaded yet, in the background. The range stays one
   * span: the days between it and `from`..`to` load too.
   */
  coverRange(from: Date, to: Date): void {
    const loadedTo = this.#loadedTo;
    const loadedFrom = this.#loadedFrom;
    if (!loadedTo || !loadedFrom) return;
    if (dayKey(toPbDate(to)) > dayKey(toPbDate(loadedTo))) {
      this.#loadedTo = to;
      this.#queueLoad({ from: toPbDate(addDays(loadedTo, 1)), to: toPbDate(to) });
    }
    // Days before the range (the user went back in time) load the same way.
    if (dayKey(toPbDate(from)) < dayKey(toPbDate(loadedFrom))) {
      this.#loadedFrom = from;
      this.#queueLoad({ from: toPbDate(from), to: toPbDate(addDays(loadedFrom, -1)) });
    }
  }

  /** Loads a range in the background, after the loads already queued. */
  #queueLoad(range: { from: PbDate; to: PbDate }): void {
    this.#loading = this.#loading.then(() => {
      this.#buffered = [];
      return this.#loadRest(range);
    });
  }

  /**
   * Fetches a range's pages from `token` (from the first page when undefined), then replays the
   * events buffered meanwhile.
   */
  async #loadRest(range: { from: PbDate; to: PbDate }, token?: string): Promise<void> {
    try {
      await this.#loadRange(range, { token });
    } catch (err) {
      if (!this.#abort.signal.aborted) errors.report(err, "Couldn't load all your tasks");
    } finally {
      this.#replay();
    }
  }

  /**
   * Loads, once each, the days before the loaded range that a loaded task belongs to (a task
   * carried over from them): the range holds only their unfinished tasks, while a move within
   * their block is checked against their full order (dayTasks). A one-day snapshot holds every
   * task of the day.
   */
  #coverEarlierDays(): void {
    if (!this.#loadedFrom || this.#abort.signal.aborted) return;
    const from = dayKey(toPbDate(this.#loadedFrom));
    for (const t of this.#base.values()) {
      const key = dayKey(t.day);
      if (!t.day || key >= from || this.#earlierDays.has(key)) continue;
      this.#earlierDays.add(key);
      this.#queueLoad({ from: t.day, to: t.day });
    }
  }

  /**
   * Pages a range's snapshot into the confirmed base, from `token` (the first page when undefined)
   * to the last page, or `limit` pages. Each page brings its tasks and their related tasks (the
   * other ends of their links). Each page is merged in and rendered as it arrives, unless the load
   * is `fresh`: then the pages build a new base that replaces the current one, at the first page's
   * revision, once they are all in (the caller renders it). Returns the next page token: "" after
   * the last page.
   */
  async #loadRange(
    range: { from: PbDate; to: PbDate },
    { token, fresh = false, limit = Infinity }: { token?: string; fresh?: boolean; limit?: number },
  ): Promise<string> {
    const base = fresh ? new Map<string, Task>() : undefined;
    let revision: bigint | undefined;
    for (let n = 0; token !== "" && n < limit; n++) {
      const page = await this.#client.getSnapshot(
        { ...range, pageToken: token },
        { signal: this.#abort.signal },
      );
      revision ??= page.revision;
      const tasks = [...page.tasks, ...page.related];
      if (base) {
        for (const t of tasks) base.set(t.id, t);
      } else {
        this.#base = this.#applyChange(this.#base, tasks, []);
        this.#render();
      }
      token = page.nextPageToken;
    }
    if (base) {
      this.#base = base;
      this.revision = revision ?? this.revision;
    }
    return token ?? "";
  }

  /** Watches the change stream; resolves once its baseline is in, so the subscription is live. */
  async #subscribe(signal: AbortSignal): Promise<AsyncIterator<ChangeEvent>> {
    const it = this.#client.watchChanges({}, { signal })[Symbol.asyncIterator]();
    await it.next(); // baseline: the subscription is live
    return it;
  }

  /** Consumes a subscribed stream, buffering its events until the loads in progress replay them. */
  #buffer(it: AsyncIterator<ChangeEvent>, signal: AbortSignal): void {
    this.#buffered = [];
    void this.#consume(it, signal);
  }

  /** Applies the events buffered while the snapshot pages loaded, and stops buffering. */
  #replay(): void {
    const buffered = this.#buffered ?? [];
    this.#buffered = null;
    for (const ev of buffered) this.#applyEvent(ev);
  }

  /**
   * Applies (or buffers) the events of a change stream until it ends. A stream that ends without
   * being aborted (e.g. ABORTED after falling behind) is replaced: see #resync.
   */
  async #consume(it: AsyncIterator<ChangeEvent>, signal: AbortSignal) {
    try {
      for (let r = await it.next(); !r.done; r = await it.next()) {
        this.#retries = 0;
        if (this.#buffered) this.#buffered.push(r.value);
        else this.#applyEvent(r.value);
      }
    } catch (err) {
      if (!signal.aborted) errors.warn(err, "Change stream ended; reconnecting");
    }
    if (signal.aborted) return;
    this.#loading = this.#loading.then(() => this.#resync());
  }

  /**
   * Starts over after the change stream ends, in the order of `start`: watches again, then
   * reloads the whole loaded range into a fresh base. Pending ops are kept; the confirmed ones the
   * reload covers are retired. Attempts back off, so a stream that keeps failing doesn't spin.
   */
  async #resync(): Promise<void> {
    const from = this.#loadedFrom;
    const to = this.#loadedTo;
    if (!from || !to) return;
    while (!this.#abort.signal.aborted) {
      const delay = Math.min(RESYNC_MAX_MS, RESYNC_MIN_MS * 2 ** this.#retries);
      this.#retries++;
      await sleep(delay, this.#abort.signal);
      // Each attempt has its own stream, aborted if the attempt fails or the store stops.
      const watch = new AbortController();
      const stop = () => watch.abort();
      this.#abort.signal.addEventListener("abort", stop, { once: true });
      try {
        const it = await this.#subscribe(watch.signal);
        this.#buffer(it, watch.signal);
        await this.#loadRange({ from: toPbDate(from), to: toPbDate(to) }, { fresh: true });
        this.#replay();
        this.#settle();
        // The reload holds only the range: the earlier days load again.
        this.#earlierDays.clear();
        this.#coverEarlierDays();
        return;
      } catch (err) {
        this.#buffered = null;
        watch.abort();
        this.#abort.signal.removeEventListener("abort", stop);
        if (!this.#abort.signal.aborted) errors.warn(err, "Couldn't reconnect; retrying");
      }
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
    this.#intent(task.id, { kind: "add", task, after });
    return task.id;
  }

  /** Changes a task's title and/or notes; `session` makes one undo step of a notes session. */
  update(id: string, patch: { title?: string; notes?: string }, session?: string): void {
    this.#intent(id, { kind: "update", id, ...patch, session }, session);
  }

  complete(id: string): void {
    this.#intent(id, { kind: "complete", id });
  }

  uncomplete(id: string): void {
    this.#intent(id, { kind: "uncomplete", id });
  }

  /** Marks a task in progress (a done one is reopened). */
  startTask(id: string): void {
    this.#intent(id, { kind: "start", id });
  }

  /** Marks a task in progress as not started. */
  stopTask(id: string): void {
    this.#intent(id, { kind: "stop", id });
  }

  /**
   * Optimistically moves a task to `target` (from planMove). `session` groups a keyboard run.
   * A move to another day takes the task's subtasks with it, in the same undo step (ADR 0020).
   * Neighbours whose ranks tie can't have a task between them (until ranks are rebalanced, ADR
   * 0006): nothing moves and the quiet notice is set.
   */
  move(id: string, target: MoveTarget, session?: string): void {
    const { day, after, before, rank } = target;
    if (after && before && after.rank >= before.rank) {
      this.notice = { text: ROLLBACK_NOTICE, id: ++this.#noticeId };
      return;
    }
    const op: Op = { kind: "move", id, day, rank, after: after?.id, before: before?.id, session };
    const carried = carriedBy(this.tasks, id, day).map((t) => t.id);
    this.#intentMany([id, ...carried], op, session);
  }

  remove(id: string): void {
    this.#intent(id, { kind: "delete", id });
  }

  /**
   * Sets a task's priority (UNSPECIFIED clears it). Consecutive changes to the same task are one
   * undo step.
   */
  setPriority(id: string, priority: Priority): void {
    this.#intent(id, { kind: "setPriority", id, priority });
  }

  /**
   * Links task `dependent` to `prereq` with `kind` (blocked by or depends on), replacing any link
   * between the two. One undo step.
   */
  link(dependent: string, prereq: string, kind: LinkKind): void {
    this.#intentMany([dependent, prereq], { kind: "link", dependent, prereq, linkKind: kind });
  }

  /** Removes the link between tasks `a` and `b`, whatever its kind or direction. One undo step. */
  unlink(a: string, b: string): void {
    this.#intentMany([a, b], { kind: "unlink", a, b });
  }

  /** Whether the task is blocked in the view: an unfinished task blocks it (links.ts). */
  blocked(id: string): boolean {
    const t = this.tasks.get(id);
    return !!t && isBlocked(t, this.tasks);
  }

  /** The task's live links in the view, by role then the other task's ID. */
  linksOf(id: string): TaskLink[] {
    return this.tasks.get(id)?.links ?? [];
  }

  /**
   * The tasks `forId` can be linked to whose title matches `query` (the tasks of `near` when
   * empty), closest to `near` first. The latest search wins: a search superseded by a newer one,
   * or one that fails, resolves to null, so the caller keeps showing what it has. Aborting
   * `signal` (the caller went away) cancels the request and resolves to null too.
   */
  async searchCandidates(
    forId: string,
    query: string,
    near: Date,
    signal?: AbortSignal,
  ): Promise<LinkCandidate[] | null> {
    this.#search?.abort();
    const search = new AbortController();
    this.#search = search;
    if (signal?.aborted) search.abort();
    signal?.addEventListener("abort", () => search.abort(), { once: true, signal: search.signal });
    try {
      const req = { taskId: forId, query, day: toPbDate(near) };
      const res = await this.#client.searchLinkCandidates(req, { signal: search.signal });
      return search.signal.aborted ? null : res.candidates;
    } catch (err) {
      if (!search.signal.aborted) errors.warn(err, "Couldn't search tasks to link");
      return null;
    } finally {
      if (this.#search === search) this.#search = undefined;
    }
  }

  /** Reverts this client's most recent step. With nothing to undo nothing changes. */
  undo(): void {
    const r = this.#mirror.undo();
    this.#push({ kind: "undo", ...restore(r?.step, "before") }, r?.recorded);
  }

  /** Re-applies this client's most recently undone step. With nothing to redo nothing changes. */
  redo(): void {
    const r = this.#mirror.redo();
    this.#push({ kind: "redo", ...restore(r?.step, "after") }, r?.recorded);
  }

  /** Pushes the op of a user intent on task `id` and records it as a step in the undo mirror. */
  #intent(id: string, op: Op, session?: string): void {
    const before = this.tasks.get(id);
    const p = this.#push(op);
    p.recorded = this.#mirror.record({
      id,
      kind: op.kind,
      before,
      after: this.tasks.get(id),
      session,
    });
  }

  /**
   * Pushes the op of a user intent that changes several tasks (`ids`, the first one the step's
   * own) and records it as one step in the undo mirror.
   */
  #intentMany(ids: string[], op: Op, session?: string): void {
    const before = ids.map((id) => this.tasks.get(id));
    const p = this.#push(op);
    const [first, ...also] = ids.map((id, i) => ({
      id,
      before: before[i],
      after: this.tasks.get(id),
    }));
    p.recorded = this.#mirror.record({ ...first, kind: op.kind, also, session });
  }

  /** Applies the op to the view at once and queues it to be sent after the previous ones. */
  #push(op: Op, recorded?: Recorded): Pending {
    const p: Pending = { op, recorded };
    this.#pending.push(p);
    this.#render();
    this.#tail = this.#tail.then(() => this.#send(p));
    return p;
  }

  /**
   * Sends one op. On success it keeps the core's result; on failure it rolls back. An answer
   * without a new revision means the core recorded nothing (an idempotent complete, an empty
   * undo), so the mirror takes the op's step back.
   */
  async #send(p: Pending): Promise<void> {
    const prev = this.#latestRevision();
    try {
      p.confirmed = await this.#call(p.op);
      if (p.confirmed.revision > prev) p.recorded?.confirmed(p.confirmed);
      else p.recorded?.unchanged();
    } catch (err) {
      if (this.#abort.signal.aborted) return;
      errors.warn(err, "A change couldn't be saved and was reverted");
      this.#pending = this.#pending.filter((q) => q !== p);
      p.recorded?.failed();
      this.notice = { text: ROLLBACK_NOTICE, id: ++this.#noticeId };
    }
    this.#settle();
  }

  /** The newest revision this client knows of: the base's or a confirmed op's. */
  #latestRevision(): bigint {
    let r = this.revision;
    for (const { confirmed } of this.#pending) {
      if (confirmed && confirmed.revision > r) r = confirmed.revision;
    }
    return r;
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
      case "start":
        return changed(await this.#client.startTask({ clientId, taskId: op.id }, opts));
      case "stop":
        return changed(await this.#client.stopTask({ clientId, taskId: op.id }, opts));
      case "setPriority": {
        const req = { clientId, taskId: op.id, priority: op.priority };
        return changed(await this.#client.setPriority(req, opts));
      }
      case "delete": {
        const res = await this.#client.deleteTask({ clientId, taskId: op.id }, opts);
        return { revision: res.revision, upserted: [], removedIds: [op.id] };
      }
      case "link": {
        const req = {
          clientId,
          taskId: op.dependent,
          prerequisiteTaskId: op.prereq,
          kind: op.linkKind,
        };
        const res = await this.#client.linkTasks(req, opts);
        return { revision: res.revision, upserted: res.upserted, removedIds: [] };
      }
      case "unlink": {
        const req = { clientId, taskId: op.a, otherTaskId: op.b };
        const res = await this.#client.unlinkTasks(req, opts);
        return { revision: res.revision, upserted: res.upserted, removedIds: [] };
      }
      case "undo":
        return await this.#client.undo({ clientId }, opts);
      case "redo":
        return await this.#client.redo({ clientId }, opts);
      case "move": {
        const req = {
          clientId,
          taskId: op.id,
          day: op.day,
          afterTaskId: op.after,
          beforeTaskId: op.before,
          moveSession: op.session,
        };
        return changed(await this.#client.moveTask(req, opts));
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

  /**
   * Recomputes the view: the base with every pending op applied, in order. A confirmed move
   * answers with the task alone, so the subtasks it carried to another day keep their predicted
   * day until the change event brings them.
   */
  #render(): void {
    let view = this.#base;
    for (const { op, confirmed } of this.#pending) {
      if (!confirmed) {
        view = this.#predict(view, op);
        continue;
      }
      const day = op.kind === "move" ? movedDay(view, confirmed, op.id) : undefined;
      view = this.#applyChange(view, confirmed.upserted, confirmed.removedIds);
      if (op.kind === "move" && day) view = this.#carry(view, op.id, day);
    }
    this.tasks = view;
  }

  /** The view after an op, as the core is expected to apply it. Ops on absent tasks are no-ops. */
  #predict(view: Map<string, Task>, op: Op): Map<string, Task> {
    switch (op.kind) {
      case "add":
        return view.has(op.task.id) ? view : this.#applyChange(view, [op.task], []);
      case "delete":
        return this.#applyChange(view, [], [op.id]);
      case "undo":
      case "redo":
        return this.#applyChange(view, op.changes, op.removed);
      case "link":
        return predictLink(view, op.dependent, op.prereq, op.linkKind);
      case "unlink":
        return predictUnlink(view, op.a, op.b);
    }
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
        if (!isDone(t)) return view;
        next = { ...t, phase: Phase.TODO, completedAt: undefined };
        break;
      case "start":
        next = { ...t, phase: Phase.DOING, completedAt: undefined };
        break;
      case "stop":
        if (!isDoing(t)) return view;
        next = { ...t, phase: Phase.TODO };
        break;
      case "setPriority":
        if (t.priority === op.priority) return view;
        next = { ...t, priority: op.priority };
        break;
      case "move": {
        const moved = this.#applyChange(view, [{ ...t, day: op.day, rank: op.rank }], []);
        return dayKey(t.day) === dayKey(op.day) ? moved : this.#carry(moved, op.id, op.day);
      }
    }
    return this.#applyChange(view, [next], []);
  }

  /** The view with every subtask under task `id` set on `day`, as a move to `day` carries them. */
  #carry(view: Map<string, Task>, id: string, day: PbDate): Map<string, Task> {
    const carried = descendants(view, id).filter((d) => dayKey(d.day) !== dayKey(day));
    return this.#applyChange(
      view,
      carried.map((d) => ({ ...d, day })),
      [],
    );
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
    this.#search?.abort();
  }
}

/** The live tasks whose parent chain reaches task `id` in `view`, on any day (core descendants). */
function descendants(view: Map<string, Task>, id: string): Task[] {
  const out: Task[] = [];
  const parents = new Set([id]);
  for (let found = true; found;) {
    found = false;
    for (const t of view.values()) {
      if (t.parentId && parents.has(t.parentId) && !parents.has(t.id)) {
        out.push(t);
        parents.add(t.id);
        found = true;
      }
    }
  }
  return out;
}

/**
 * The subtasks a move of task `id` to `day` takes with it: none when the task stays on its day,
 * otherwise every one under it on another day (core MoveTask, ADR 0020).
 */
function carriedBy(view: Map<string, Task>, id: string, day: PbDate): Task[] {
  const t = view.get(id);
  if (!t || dayKey(t.day) === dayKey(day)) return [];
  return descendants(view, id).filter((d) => dayKey(d.day) !== dayKey(day));
}

/** The day a confirmed change moves task `id` to, when it is another one than in `view`. */
function movedDay(view: Map<string, Task>, c: ChangeEvent, id: string): PbDate | undefined {
  const before = view.get(id);
  const after = c.upserted.find((u) => u.id === id);
  if (!before || !after?.day || dayKey(before.day) === dayKey(after.day)) return undefined;
  return after.day;
}

/** A task's state before and after an intent. */
type TaskChange = {
  id: string;
  /** The task before the intent; undefined when it was absent (an add). */
  before?: Task;
  /** The task after the intent; undefined when it is absent (a delete). */
  after?: Task;
};

/**
 * One step of this client's undo history: the states of the task an intent changed and, for an
 * intent on several tasks (a link), of the others (`also`).
 */
type Step = TaskChange & {
  /** The intent's op kind: only steps of the same kind may merge. */
  kind: Op["kind"];
  /** The other tasks the intent changed. */
  also?: TaskChange[];
  /** The edit session of an update or the move session of a keyboard run: one session is one step. */
  session?: string;
};

/** What an op did to the undo mirror, settled by the core's answer. */
type Recorded = {
  /** The core applied the op: the step takes the core's states. */
  confirmed(change: ChangeEvent): void;
  /** The core answered without a new revision: it recorded, undid or redid nothing. */
  unchanged(): void;
  /** The core failed: its history is as it was before the op. */
  failed(): void;
};

/**
 * A mirror of this client's undo and redo stacks in the core (internal/core/undo.go), with the
 * same rules: a new step clears redo, and a step that `merges` with the newest one is merged
 * into it. A successful undo or redo seals the history, so the next step starts a new one. It
 * only predicts: when the core answers otherwise, the core's change is shown.
 */
class UndoMirror {
  #undo: Step[] = [];
  #redo: Step[] = [];
  /** Whether the next step starts a new one (core history.sealed). */
  #sealed = false;
  /** Counts the changes to the stacks, so a settled record knows whether one came after it. */
  #version = 0;

  /** Records the step of a new intent. */
  record(s: Step): Recorded {
    const top = this.#undo.at(-1);
    const merge = !!top && this.#merges(top, s);
    // The core clears the seal only when it records a step, so an op that records nothing
    // (unchanged or failed) puts it back, unless the mirror changed since.
    const sealed = this.#sealed;
    this.#sealed = false;
    const version = ++this.#version;
    const unseal = () => {
      if (this.#version === version) this.#sealed = sealed;
    };
    if (top && merge) {
      // The union of both steps' tasks (core history.push): a task already in top takes the
      // newer after state, a new one joins with both of s's states.
      const merged = changesOf(s).map((c) => {
        const known = changesOf(top).find((t) => t.id === c.id);
        if (known) {
          const prev = known.after;
          known.after = c.after;
          return { into: known, prev, ours: c.after, added: false };
        }
        const into: TaskChange = { id: c.id, before: c.before, after: c.after };
        top.also = [...(top.also ?? []), into];
        return { into, prev: c.before, ours: c.after, added: true };
      });
      // Only while no later step of the run has replaced the after state.
      const back = () => {
        unseal();
        for (const { into, prev, ours, added } of merged) {
          if (into.after !== ours) continue;
          if (added) top.also = top.also?.filter((t) => t !== into);
          else into.after = prev;
        }
      };
      return {
        confirmed: (c) => {
          for (const { into, ours } of merged) {
            if (into.after === ours) into.after = stateIn(c, into.id, into.after);
          }
        },
        unchanged: back,
        failed: back,
      };
    }
    const redo = this.#redo;
    this.#redo = [];
    this.#undo.push(s);
    if (this.#undo.length > HISTORY_LIMIT) this.#undo.shift();
    // The core recorded nothing, so it kept its redo stack too, unless a later step cleared it.
    const back = () => {
      unseal();
      if (this.#undo.at(-1) === s && !this.#redo.length) this.#redo = redo;
      drop(this.#undo, s);
      drop(this.#redo, s);
    };
    // The core's states replace the predicted ones a later step of the run hasn't merged over.
    const ours = changesOf(s).map((t) => ({ into: t, after: t.after }));
    return {
      confirmed: (c) => {
        for (const { into, after } of ours) {
          if (into.after === after) into.after = stateIn(c, into.id, into.after);
        }
      },
      unchanged: back,
      failed: back,
    };
  }

  /**
   * The TS twin of the core's history.merges: s merges into top when both have the same kind and
   * task, there is nothing to redo and the history is not sealed. Updates and moves also need the
   * same non-empty session; a run of priority changes needs nothing more; other kinds never merge.
   */
  #merges(top: Step, s: Step): boolean {
    if (this.#sealed || this.#redo.length || top.kind !== s.kind || top.id !== s.id) return false;
    switch (s.kind) {
      case "update":
      case "move":
        return !!s.session && top.session === s.session;
      case "setPriority":
        return true;
      default:
        return false;
    }
  }

  /** Moves the newest step to the redo stack; undefined when there is nothing to undo. */
  undo(): { step: Step; recorded: Recorded } | undefined {
    const step = this.#undo.pop();
    if (!step) return undefined;
    this.#sealed = true;
    this.#version++;
    this.#redo.push(step);
    return {
      step,
      recorded: {
        confirmed: (c) => {
          for (const t of changesOf(step)) t.before = stateIn(c, t.id, t.before);
        },
        // The core had nothing to undo: the step was never in its history.
        unchanged: () => {
          drop(this.#undo, step);
          drop(this.#redo, step);
        },
        // A failed undo keeps its step, so Cmd+Z retries it.
        failed: () => {
          if (drop(this.#redo, step)) this.#undo.push(step);
        },
      },
    };
  }

  /** Moves the newest undone step back to the undo stack; undefined when there is none. */
  redo(): { step: Step; recorded: Recorded } | undefined {
    const step = this.#redo.pop();
    if (!step) return undefined;
    this.#sealed = true;
    this.#version++;
    this.#undo.push(step);
    return {
      step,
      recorded: {
        confirmed: (c) => {
          for (const t of changesOf(step)) t.after = stateIn(c, t.id, t.after);
        },
        unchanged: () => {
          drop(this.#undo, step);
          drop(this.#redo, step);
        },
        failed: () => {
          if (drop(this.#undo, step)) this.#redo.push(step);
        },
      },
    };
  }
}

/** The change that puts each task of `step` in its `state` (undefined = absent). */
function restore(step: Step | undefined, state: "before" | "after") {
  const changes: Task[] = [];
  const removed: string[] = [];
  for (const t of step ? changesOf(step) : []) {
    const s = t[state];
    if (s) changes.push(s);
    else removed.push(t.id);
  }
  return { changes, removed };
}

/** Every task change of a step: its own and the others'. */
function changesOf(step: Step): TaskChange[] {
  return [step, ...(step.also ?? [])];
}

/** Task `id`'s state after a change: upserted, removed (undefined) or untouched (`fallback`). */
function stateIn(c: ChangeEvent, id: string, fallback: Task | undefined): Task | undefined {
  const t = c.upserted.find((u) => u.id === id);
  if (t) return t;
  return c.removedIds.includes(id) ? undefined : fallback;
}

/** Removes `s` from `steps`; returns whether it was there. */
function drop(steps: Step[], s: Step): boolean {
  const i = steps.indexOf(s);
  if (i >= 0) steps.splice(i, 1);
  return i >= 0;
}

/** Resolves after `ms` milliseconds, or at once when `signal` is aborted. */
function sleep(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(done, ms);
    signal.addEventListener("abort", done, { once: true });
    function done() {
      clearTimeout(timer);
      signal.removeEventListener("abort", done);
      resolve();
    }
  });
}

/** Whether the task is in progress. */
export function isDoing(t: Task): boolean {
  return t.phase === Phase.DOING;
}

/** Whether the task is completed. */
export function isDone(t: Task): boolean {
  return t.phase === Phase.DONE;
}

/**
 * The view's top-level tasks grouped for the day projections, each group in the core's order:
 * by own day, done ones by completion day, and every unfinished one. Nothing in it depends on
 * today (dayOrder cuts the carried block when it reads), so a midnight rollover keeps it valid.
 */
type DayIndex = {
  of: Map<string, Task>;
  byDay: Map<string, Task[]>;
  byCompletion: Map<string, Task[]>;
  unfinished: Task[];
};

/** Indexes `tasks` in one pass (DayIndex). */
function indexDays(tasks: Map<string, Task>): DayIndex {
  const index: DayIndex = { of: tasks, byDay: new Map(), byCompletion: new Map(), unfinished: [] };
  const add = (groups: Map<string, Task[]>, key: string, t: Task) => {
    const group = groups.get(key);
    if (group) group.push(t);
    else groups.set(key, [t]);
  };
  for (const t of tasks.values()) {
    if (t.parentId) continue;
    add(index.byDay, dayKey(t.day), t);
    if (!isDone(t)) index.unfinished.push(t);
    else if (t.completedAt)
      add(index.byCompletion, dayKey(toPbDate(timestampDate(t.completedAt))), t);
  }
  for (const group of index.byDay.values()) group.sort(compareTasks);
  for (const group of index.byCompletion.values()) group.sort(compareTasks);
  index.unfinished.sort(compareTasks);
  return index;
}

/** The leading tasks of `sorted` (in the core's order) whose day is before `key`. */
function before(sorted: Task[], key: string): Task[] {
  let lo = 0;
  let hi = sorted.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (dayKey(sorted[mid].day) < key) lo = mid + 1;
    else hi = mid;
  }
  return sorted.slice(0, lo);
}

/** The core's task order (core.compareTasks): by day, rank, then ID. */
function compareTasks(a: Task, b: Task): number {
  return dayKey(a.day).localeCompare(dayKey(b.day)) || cmp(a.rank, b.rank) || cmp(a.id, b.id);
}

function cmp(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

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
//
// Repeating series (ADR 0022) are kept by ID beside the tasks: a task repeats while its series is
// in `series`. Every change that carries tasks carries their series too (`series` upserts,
// `removedSeriesIds` deletes), so the store folds both the same way it folds tasks.
import { create } from "@bufbuild/protobuf";
import {
  timestampDate,
  timestampFromDate,
  timestampNow,
  type Timestamp,
} from "@bufbuild/protobuf/wkt";
import type { Date as PbDate } from "../../gen/google/type/date_pb";
import {
  Phase,
  Priority,
  SeriesSchema,
  TaskSchema,
  type LinkCandidate,
  type LinkKind,
  type Series,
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
import { completed, isDoing, isDone, reopened, withPhase, withStatusNote } from "../phase";
import { rankBetween } from "../rank";
import { ruleFromProto, ruleToProto, type Rule } from "../recurrence";
import { cascade } from "../subtasks";
import { rows, type Row } from "../tree";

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

/**
 * The longest status note the core accepts (domain.MaxStatusNoteLen), in code points. Inputs stop
 * at it with `maxlength`, which counts UTF-16 units: stricter for astral characters.
 */
export const MAX_STATUS_NOTE_LEN = 200;

/** Steps the undo mirror keeps, as the core's history (core.historyLimit). */
const HISTORY_LIMIT = 100;

/**
 * The origin prefix of changes merged from another replica (core.SyncClient, ADR 0029). Change
 * both together.
 */
const SYNC_ORIGIN_PREFIX = "sync:";

/** The local preference key of `showCompleted`. */
const SHOW_COMPLETED_PREF = "dayplan.showCompleted";

type ChangeEvent = Pick<
  WatchChangesResponse,
  "revision" | "upserted" | "removedIds" | "series" | "removedSeriesIds"
>;

/** A change from the stream: a change and the client whose command made it. */
type StreamEvent = ChangeEvent & Pick<WatchChangesResponse, "originClientId">;

/** The tasks (and series) an op is expected to upsert and remove in the view. */
type Expected = {
  upserted: Task[];
  removed: string[];
  series?: Series[];
  removedSeries?: string[];
};

/** An op expected to change nothing. */
const NONE: Expected = { upserted: [], removed: [] };

/** A user intent, applied to the view at once and then sent to the core. */
type Op =
  | { kind: "add"; task: Task; after?: string; parent?: string } // id: crypto.randomUUID()
  | { kind: "update"; id: string; title?: string; notes?: string; session?: string }
  | { kind: "complete" | "uncomplete" | "start" | "stop" | "delete"; id: string }
  | { kind: "setPriority"; id: string; priority: Priority }
  | { kind: "setReminder"; id: string; at: Date }
  | { kind: "clearReminder"; id: string }
  | { kind: "setPhase"; id: string; phase: Phase; note?: string }
  | { kind: "setStatusNote"; id: string; note: string }
  | {
      kind: "move";
      id: string;
      day: PbDate;
      rank: string; // predicted, as order.ts planMove
      after?: string;
      before?: string;
      session?: string;
      parent?: string; // undefined keeps the task's parent, "" = top level (ADR 0019)
    }
  | { kind: "link"; dependent: string; prereq: string; linkKind: LinkKind }
  | { kind: "unlink"; a: string; b: string }
  | { kind: "nest"; id: string; parent: string }
  | { kind: "unnest"; id: string }
  | { kind: "setCollapsed"; id: string; collapsed: boolean } // never enters UndoMirror
  | { kind: "setRecurrence"; id: string; rule: Rule; seriesId: string } // used by a new series
  | { kind: "stopRecurrence"; id: string }
  | {
      kind: "undo" | "redo";
      changes: Task[];
      removed: string[];
      series: Series[];
      removedSeries: string[];
    }; // predicted from the mirror

/**
 * An op in the overlay: predicted until the core answers, then the core's confirmed change.
 * `recorded` is what the op did to the undo mirror.
 */
type Pending = { op: Op; confirmed?: ChangeEvent; recorded?: Recorded };

export class TaskStore {
  /** The view: the confirmed base with the pending ops applied, in order. */
  tasks = $state<Map<string, Task>>(new Map());
  /**
   * The view's subtasks by parent ID, in order: one pass over the view each time it changes, so
   * rendering a day reads each parent's subtasks without scanning every task.
   */
  #children = $derived(childIndex(this.tasks));
  /**
   * The view's active repeating series by ID: the confirmed base's with the pending ops applied.
   * A task whose series is not here doesn't repeat (seriesOf).
   */
  series = $state<Map<string, Series>>(new Map());
  /** The revision of the confirmed base. */
  revision = 0n;
  ready = $state(false);
  /** A quiet message for the user (a rolled-back change), or null. */
  notice = $state<Notice | null>(null);
  #showCompleted = $state(loadPref(SHOW_COMPLETED_PREF, false));

  #client: PlannerClient;
  #abort = new AbortController();
  /** Change events received while the snapshot pages load; null once they are replayed. */
  #buffered: StreamEvent[] | null = null;
  /** The server-confirmed tasks, at `revision`. */
  #base = new Map<string, Task>();
  /** The server-confirmed active series, at `revision`. */
  #baseSeries = new Map<string, Series>();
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

  /** Shows a quiet notice (a distinct value each time, so a repeat restarts its timer). */
  notify(text: string): void {
    this.notice = { text, id: ++this.#noticeId };
  }

  /**
   * Tasks in the view of the given day, in order: as domain.Task.InRange, the day's tasks,
   * unfinished ones carried over from earlier days and ones completed that day. Completed tasks
   * are left out unless `showCompleted` is set or their ID is in `keep` (e.g. ones in their
   * grace period).
   * Unfinished tasks are carried over into `today` only (it defaults to `day`).
   */
  forDay(day: Date, keep?: ReadonlySet<string>, today: Date = day, showDone = false): Task[] {
    const shown = (t: Task) => this.showCompleted || showDone || !isDone(t) || !!keep?.has(t.id);
    return this.dayOrder(day, today).filter(shown);
  }

  /** Top-level tasks of `day` in display order, completed ones included (forDay filters this). */
  dayOrder(day: Date, today: Date = day): Task[] {
    return this.#topOf(dayKey(toPbDate(day)), dayKey(toPbDate(today)));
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

  /**
   * The top-level tasks in the view of the day `key`, in order, completed ones included (as
   * domain.Task.InRange for [key, key]); unfinished ones carry over only into `today`.
   */
  #topOf(key: string, today: string): Task[] {
    const index = this.#indexed();
    const own = index.byDay.get(key) ?? [];
    // The day's own tasks, done ones completed that day from other days and, on today only,
    // unfinished ones from earlier days. The carry cut is made here, so the index doesn't depend
    // on today.
    const done = (index.byCompletion.get(key) ?? []).filter((t) => dayKey(t.day) !== key);
    const carried = key === today ? before(index.unfinished, key) : [];
    if (!done.length && !carried.length) return [...own];
    return [...carried, ...own, ...done].sort(compareTasks);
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

  /**
   * Resolves once the loads queued so far are in (the snapshot's pages, the ranges covered, a
   * reload after the change stream ended): a task not in `tasks` then is not in the loaded range.
   */
  loaded(): Promise<void> {
    return this.#loading;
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
   * to the last page, or `limit` pages. Each page brings its tasks, their related tasks (the
   * other ends of their links) and the series of both. Each page is merged in and rendered as it
   * arrives, unless the load is `fresh`: then the pages build a new base that replaces the current
   * one, at the first page's revision, once they are all in (the caller renders it). Returns the
   * next page token: "" after the last page.
   */
  async #loadRange(
    range: { from: PbDate; to: PbDate },
    { token, fresh = false, limit = Infinity }: { token?: string; fresh?: boolean; limit?: number },
  ): Promise<string> {
    const base = fresh ? new Map<string, Task>() : undefined;
    const baseSeries = fresh ? new Map<string, Series>() : undefined;
    let revision: bigint | undefined;
    for (let n = 0; token !== "" && n < limit; n++) {
      const page = await this.#client.getSnapshot(
        { ...range, pageToken: token },
        { signal: this.#abort.signal },
      );
      revision ??= page.revision;
      const tasks = [...page.tasks, ...page.related];
      if (base && baseSeries) {
        for (const t of tasks) base.set(t.id, t);
        for (const s of page.series) baseSeries.set(s.id, s);
      } else {
        this.#base = this.#applyChange(this.#base, tasks, []);
        this.#baseSeries = applySeries(this.#baseSeries, page.series, []);
        this.#render();
      }
      token = page.nextPageToken;
    }
    if (base && baseSeries) {
      this.#base = base;
      this.#baseSeries = baseSeries;
      this.revision = revision ?? this.revision;
    }
    return token ?? "";
  }

  /** Watches the change stream; resolves once its baseline is in, so the subscription is live. */
  async #subscribe(signal: AbortSignal): Promise<AsyncIterator<StreamEvent>> {
    const it = this.#client.watchChanges({}, { signal })[Symbol.asyncIterator]();
    await it.next(); // baseline: the subscription is live
    return it;
  }

  /** Consumes a subscribed stream, buffering its events until the loads in progress replay them. */
  #buffer(it: AsyncIterator<StreamEvent>, signal: AbortSignal): void {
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
  async #consume(it: AsyncIterator<StreamEvent>, signal: AbortSignal) {
    try {
      for (let r = await it.next(); !r.done; r = await it.next()) {
        this.#retries = 0;
        this.#dropSynced(r.value);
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

  /**
   * Drops the undo mirror's steps a change merged from another replica touched, as the core did
   * when it merged it (ADR 0029). On receipt, buffered or not, and whatever its revision: the
   * core's history no longer holds them either way.
   */
  #dropSynced(ev: StreamEvent): void {
    if (!ev.originClientId.startsWith(SYNC_ORIGIN_PREFIX)) return;
    this.#mirror.dropSynced(
      [...ev.upserted.map((t) => t.id), ...ev.removedIds],
      [...ev.series.map((s) => s.id), ...ev.removedSeriesIds],
    );
  }

  /** Applies a change event newer than the current revision; older ones are already in. */
  #applyEvent(ev: ChangeEvent): void {
    if (ev.revision <= this.revision) return;
    this.revision = ev.revision;
    this.#base = this.#applyChange(this.#base, ev.upserted, ev.removedIds);
    this.#baseSeries = applySeries(this.#baseSeries, ev.series, ev.removedSeriesIds);
    this.#settle();
  }

  /**
   * Adds a task with the given title to `day` (default today), right after task `after` or, when
   * not given, at the end; returns its ID. With `parent`, it is that task's subtask (ADR 0019).
   * `priority` is the new task's priority (default none).
   */
  add(
    title: string,
    day: Date = new Date(),
    after?: string,
    parent?: string,
    priority: Priority = Priority.UNSPECIFIED,
  ): string {
    // A subtask is on its parent's day (the core rejects any other).
    const pbDay = (parent && this.tasks.get(parent)?.day) || toPbDate(day);
    const task = create(TaskSchema, {
      id: crypto.randomUUID(),
      title,
      day: pbDay,
      parentId: parent,
      rank: after
        ? rankAfter(this.tasks, pbDay, after, parent)
        : rankAfterLast(this.tasks, pbDay, parent),
      phase: Phase.TODO,
      priority,
    });
    this.#intent(task.id, { kind: "add", task, after, parent });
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
      this.notify(ROLLBACK_NOTICE);
      return;
    }
    // A reorder among siblings leaves the parent unset (kept), as MoveTaskRequest allows; the
    // core then checks the neighbours against the task's current parent.
    const parent =
      target.parent === (this.tasks.get(id)?.parentId ?? "") ? undefined : target.parent;
    const op: Op = {
      kind: "move",
      id,
      day,
      rank,
      after: after?.id,
      before: before?.id,
      session,
      parent,
    };
    this.#intent(id, op, session);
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
   * Sets the task's reminder to `at`, replacing any it has. One undo step; the core rejects a
   * time not after the current minute or a completed task (rolled back).
   */
  setReminder(id: string, at: Date): void {
    this.#intent(id, { kind: "setReminder", id, at });
  }

  /** Clears the task's reminder. One undo step. */
  clearReminder(id: string): void {
    this.#intent(id, { kind: "clearReminder", id });
  }

  /**
   * The task's active reminder in the view: undefined when it has none or is done (the core's
   * active rule, reminderOf: a completed task's reminder is cancelled until it is reopened).
   */
  reminderOf(id: string): Date | undefined {
    const t = this.tasks.get(id);
    return t?.remindAt && !isDone(t) ? timestampDate(t.remindAt) : undefined;
  }

  /**
   * Sets a task's phase (status) to any value, with the subtask cascade. Done completes it and
   * keeps its status note; any other phase reopens it and clears the note. `note`, when given,
   * becomes the note after the change (trimmed; empty clears it), in the same undo step. Setting
   * the phase and note it already has is a no-op. One undo step.
   */
  setPhase(id: string, phase: Phase, note?: string): void {
    this.#intent(id, { kind: "setPhase", id, phase, note: note?.trim() });
  }

  /**
   * Sets the task's status note (trimmed; empty clears it) without changing its status. Setting
   * the note it already has is a no-op. One undo step.
   */
  setStatusNote(id: string, note: string): void {
    this.#intent(id, { kind: "setStatusNote", id, note: note.trim() });
  }

  /**
   * Links task `dependent` to `prereq` with `kind` (blocked by or depends on), replacing any link
   * between the two. One undo step.
   */
  link(dependent: string, prereq: string, kind: LinkKind): void {
    this.#record(dependent, [dependent, prereq], {
      kind: "link",
      dependent,
      prereq,
      linkKind: kind,
    });
  }

  /** Removes the link between tasks `a` and `b`, whatever its kind or direction. One undo step. */
  unlink(a: string, b: string): void {
    this.#record(a, [a, b], { kind: "unlink", a, b });
  }

  /** The task's subtasks in the view, in order (rank, then ID). */
  childrenOf(id: string): Task[] {
    return [...(this.#children.get(id) ?? [])];
  }

  /**
   * The visible rows of `day` (tree.ts rows): its top-level tasks as forDay, each followed by its
   * visible subtasks, filtered by `query` and by `also` (another filter, e.g. the priority one).
   */
  rows(
    day: PbDate,
    keep: ReadonlySet<string>,
    today: PbDate,
    query: string,
    also?: (t: Task) => boolean,
    showDone = false,
  ): Row[] {
    const top = this.#topOf(dayKey(day), dayKey(today));
    const children = this.#children;
    return rows(top, (id) => children.get(id) ?? [], {
      showCompleted: this.showCompleted,
      keep,
      query,
      also,
      showDone,
    });
  }

  /** Makes a top-level task the last subtask of `parent` (expanding it). One undo step. */
  nest(id: string, parent: string): void {
    this.#intent(id, { kind: "nest", id, parent });
  }

  /** Makes a subtask top-level, right after its parent. One undo step. */
  unnest(id: string): void {
    this.#intent(id, { kind: "unnest", id });
  }

  /**
   * Shows or hides a task's subtasks; a view preference that never enters the undo mirror, so
   * it neither ends a move or edit run nor clears what there is to redo (core SetCollapsed).
   */
  setCollapsed(id: string, collapsed: boolean): void {
    this.#push({ kind: "setCollapsed", id, collapsed });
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
   * The repeating series of a task in the view, or undefined when the task doesn't repeat: it
   * never did, its series was stopped (the task keeps its `seriesId`) or it is a subtask (only
   * top-level tasks repeat; a former member nested while its series was stopped keeps its
   * `seriesId`, and the core refuses to bring that series back while it is nested).
   */
  seriesOf(t: Task): Series | undefined {
    if (!t.seriesId || t.parentId) return undefined;
    return this.series.get(t.seriesId);
  }

  /** The cadence of the task's series (seriesOf), or undefined when it doesn't repeat. */
  ruleOf(t: Task): Rule | undefined {
    return ruleFromProto(this.seriesOf(t)?.recurrence);
  }

  /**
   * Whether the task may repeat by a rule set on it now, as core SetRecurrence allows: it is
   * top-level, and not completed unless its series is active (a rule change). The repeat
   * popover, the `r` key and the row's repeat controls are offered only then.
   */
  mayRepeat(t: Task): boolean {
    return mayRepeatIn(t, this.series);
  }

  /**
   * Makes a top-level task repeat by `rule`, or changes the rule of the series it repeats in
   * (the task's day never changes). A new series gets its ID here, so it shows at once under
   * the ID the core keeps; when the core answers with another series (the task's series was
   * already active there), its answer replaces the prediction. One undo step.
   */
  setRecurrence(id: string, rule: Rule): void {
    this.#intent(id, { kind: "setRecurrence", id, rule, seriesId: crypto.randomUUID() });
  }

  /** Stops the series the task repeats in: its tasks become plain tasks. One undo step. */
  stopRecurrence(id: string): void {
    this.#intent(id, { kind: "stopRecurrence", id });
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
    this.#push({ kind: "undo", ...restore(r?.step, "before", this.tasks) }, r?.recorded);
  }

  /** Re-applies this client's most recently undone step. With nothing to redo nothing changes. */
  redo(): void {
    const r = this.#mirror.redo();
    this.#push({ kind: "redo", ...restore(r?.step, "after", this.tasks) }, r?.recorded);
  }

  /**
   * Pushes the op of a user intent on task `id` and records it as a step in the undo mirror,
   * with every task it is expected to change (its subtask cascade included) and every series.
   */
  #intent(id: string, op: Op, session?: string): void {
    const e = this.#expected(this.tasks, this.series, op);
    const ids = [id, ...e.upserted.map((t) => t.id), ...e.removed];
    const series = [...(e.series ?? []).map((s) => s.id), ...(e.removedSeries ?? [])];
    this.#record(id, ids, op, session, series);
  }

  /**
   * Pushes the op of a user intent that changes the tasks `ids` (`id`, the step's own task, among
   * them) and the series `seriesIds`, and records it as one step in the undo mirror. The tasks
   * and series the core's answer changes beyond these (a generated occurrence) join the step
   * then.
   */
  #record(id: string, ids: string[], op: Op, session?: string, seriesIds: string[] = []): void {
    const all = [...new Set(ids)];
    const allSeries = [...new Set(seriesIds)];
    const prior: View = { tasks: this.tasks, series: this.series };
    const before = new Map(all.map((i) => [i, this.tasks.get(i)]));
    const seriesBefore = new Map(allSeries.map((i) => [i, this.series.get(i)]));
    const p = this.#push(op);
    const after = new Map(all.map((i) => [i, this.tasks.get(i)]));
    const seriesAfter = new Map(allSeries.map((i) => [i, this.series.get(i)]));
    const step = { id, kind: op.kind, before, after, seriesBefore, seriesAfter, session };
    p.recorded = this.#mirror.record(step, prior);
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
      this.notify(ROLLBACK_NOTICE);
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
    // The tasks the command changed: `upserted` when the response has it (the task and the
    // subtasks or parent it changed with it, a generated next occurrence), else the task; and
    // their series.
    const changed = (res: {
      task?: Task;
      revision: bigint;
      upserted?: Task[];
      series?: Series[];
    }): ChangeEvent => ({
      revision: res.revision,
      upserted: res.upserted?.length ? res.upserted : res.task ? [res.task] : [],
      removedIds: [],
      series: res.series ?? [],
      removedSeriesIds: [],
    });
    switch (op.kind) {
      case "add": {
        const { id, title, day, priority } = op.task;
        const req = {
          clientId,
          taskId: id,
          title,
          day,
          afterTaskId: op.after,
          parentTaskId: op.parent,
          priority,
        };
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
      case "setReminder": {
        const req = { clientId, taskId: op.id, remindAt: timestampFromDate(op.at) };
        return changed(await this.#client.setReminder(req, opts));
      }
      case "clearReminder":
        return changed(await this.#client.clearReminder({ clientId, taskId: op.id }, opts));
      case "setPhase": {
        const req = { clientId, taskId: op.id, phase: op.phase, note: op.note };
        return changed(await this.#client.setPhase(req, opts));
      }
      case "setStatusNote": {
        const req = { clientId, taskId: op.id, note: op.note };
        return changed(await this.#client.setStatusNote(req, opts));
      }
      case "delete": {
        const res = await this.#client.deleteTask({ clientId, taskId: op.id }, opts);
        const removedIds = res.removedIds.length ? res.removedIds : [op.id];
        // `upserted`: the next occurrence when the task was a series' open one.
        return { ...changed(res), removedIds };
      }
      case "link": {
        const req = {
          clientId,
          taskId: op.dependent,
          prerequisiteTaskId: op.prereq,
          kind: op.linkKind,
        };
        return changed(await this.#client.linkTasks(req, opts));
      }
      case "unlink": {
        const req = { clientId, taskId: op.a, otherTaskId: op.b };
        return changed(await this.#client.unlinkTasks(req, opts));
      }
      case "undo":
        return await this.#client.undo({ clientId }, opts);
      case "redo":
        return await this.#client.redo({ clientId }, opts);
      case "nest": {
        const req = { clientId, taskId: op.id, parentTaskId: op.parent };
        return changed(await this.#client.nestTask(req, opts));
      }
      case "unnest":
        return changed(await this.#client.unnestTask({ clientId, taskId: op.id }, opts));
      case "setCollapsed": {
        const req = { clientId, taskId: op.id, collapsed: op.collapsed };
        return changed(await this.#client.setCollapsed(req, opts));
      }
      case "setRecurrence": {
        const req = {
          clientId,
          taskId: op.id,
          recurrence: ruleToProto(op.rule),
          seriesId: op.seriesId,
        };
        return changed(await this.#client.setRecurrence(req, opts));
      }
      case "stopRecurrence": {
        const res = await this.#client.stopRecurrence({ clientId, taskId: op.id }, opts);
        return { ...changed(res), removedSeriesIds: res.removedSeriesIds };
      }
      case "move": {
        const req = {
          clientId,
          taskId: op.id,
          day: op.day,
          afterTaskId: op.after,
          beforeTaskId: op.before,
          moveSession: op.session,
          parentTaskId: op.parent,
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

  /** Recomputes the view: the base with every pending op applied, in order. */
  #render(): void {
    let view = this.#base;
    let series = this.#baseSeries;
    for (const { op, confirmed } of this.#pending) {
      if (confirmed) {
        view = this.#applyChange(view, confirmed.upserted, confirmed.removedIds);
        series = applySeries(series, confirmed.series, confirmed.removedSeriesIds);
      } else ({ tasks: view, series } = this.#predict(view, series, op));
    }
    this.tasks = view;
    if (series !== this.series) this.series = series;
  }

  /**
   * The view (tasks and series) after an op, as the core is expected to apply it. Ops on absent
   * tasks are no-ops.
   */
  #predict(view: Map<string, Task>, series: Map<string, Series>, op: Op): View {
    switch (op.kind) {
      case "link":
        return { tasks: predictLink(view, op.dependent, op.prereq, op.linkKind), series };
      case "unlink":
        return { tasks: predictUnlink(view, op.a, op.b), series };
    }
    const e = this.#expected(view, series, op);
    return {
      tasks:
        e.upserted.length || e.removed.length
          ? this.#applyChange(view, e.upserted, e.removed)
          : view,
      series: applySeries(series, e.series ?? [], e.removedSeries ?? []),
    };
  }

  /**
   * What an op is expected to change in `view` and its `series`, as the core applies it: the
   * task's own change widened by the subtask cascade (subtasks.ts, the mirror of Service.tree).
   * Links are predicted by links.ts (#predict). The next occurrence a completion or deletion
   * generates is not predicted: it shows with the core's answer.
   */
  #expected(view: Map<string, Task>, series: Map<string, Series>, op: Op): Expected {
    switch (op.kind) {
      case "add":
        return view.has(op.task.id) ? NONE : { upserted: [op.task], removed: [] };
      case "undo":
      case "redo":
        return {
          upserted: op.changes,
          removed: op.removed,
          series: op.series,
          removedSeries: op.removedSeries,
        };
      case "link":
      case "unlink":
        return NONE;
      case "setRecurrence": {
        // core SetRecurrence: a change of the active series' rule, else a new series anchored on
        // the task's day. Its anchor on a change (the open occurrence's day) comes with the answer.
        const t = view.get(op.id);
        if (!t || !mayRepeatIn(t, series)) return NONE;
        const recurrence = ruleToProto(op.rule);
        const cur = t.seriesId ? series.get(t.seriesId) : undefined;
        if (cur) return { upserted: [], removed: [], series: [{ ...cur, recurrence }] };
        const s = create(SeriesSchema, { id: op.seriesId, recurrence, anchor: t.day });
        return { upserted: [{ ...t, seriesId: s.id }], removed: [], series: [s] };
      }
      case "stopRecurrence": {
        // core StopRecurrence: the series row goes; its tasks keep their seriesId.
        const id = view.get(op.id)?.seriesId;
        if (!id || !series.has(id)) return NONE;
        return { upserted: [], removed: [], removedSeries: [id] };
      }
    }
    const t = view.get(op.id);
    if (!t) return NONE;
    const now = timestampNow();
    const also: Task[] = []; // tasks the op changes directly besides t
    let next: Task | undefined;
    switch (op.kind) {
      case "delete":
        next = undefined;
        break;
      case "update":
        next = { ...t, title: op.title ?? t.title, notes: op.notes ?? t.notes };
        break;
      case "complete":
        next = completed(t, now);
        break;
      case "uncomplete":
        if (!isDone(t)) return NONE;
        next = reopened(t);
        break;
      case "start":
        next = withPhase(t, Phase.DOING, now);
        break;
      case "stop":
        if (!isDoing(t)) return NONE;
        next = withPhase(t, Phase.TODO, now);
        break;
      case "setPriority":
        if (t.priority === op.priority) return NONE;
        next = { ...t, priority: op.priority };
        break;
      case "setReminder": {
        const remindAt = timestampFromDate(op.at);
        if (isDone(t) || sameInstant(t.remindAt, remindAt)) return NONE;
        next = { ...t, remindAt };
        break;
      }
      case "clearReminder":
        if (!t.remindAt) return NONE;
        next = { ...t, remindAt: undefined };
        break;
      case "setPhase": {
        // core SetPhase: domain.Task.WithPhase (withPhase) when the phase changes (Done completes
        // it and keeps the note; any other phase reopens it and clears the note), then the note
        // when one is sent. The phase and note it already has are a no-op.
        const newNote = op.note !== undefined && op.note !== t.statusNote;
        if (t.phase === op.phase && !newNote) return NONE;
        next = t.phase === op.phase ? t : withPhase(t, op.phase, now);
        if (op.note !== undefined) next = withStatusNote(next, op.note);
        break;
      }
      case "setStatusNote":
        if (t.statusNote === op.note) return NONE;
        next = withStatusNote(t, op.note);
        break;
      case "move":
        next = { ...t, day: op.day, rank: op.rank };
        if (op.parent !== undefined && op.parent !== t.parentId) {
          next = { ...next, parentId: op.parent, completedWithParent: false };
        }
        // core checkSeries: a task of an active series is never a subtask.
        if (next.parentId && inSeries(t, series)) return NONE;
        break;
      case "nest": {
        // core NestTask: the last subtask of the parent, on its day; a collapsed parent expands.
        // A task of an active series can't be nested (core checkSeries).
        const p = view.get(op.parent);
        if (!p?.day || inSeries(t, series)) return NONE;
        const rank = rankBetween(lastRank(view, p.day, p.id), "");
        next = { ...t, parentId: p.id, day: p.day, rank, completedWithParent: false };
        if (p.collapsed) also.push({ ...p, collapsed: false });
        break;
      }
      case "unnest": {
        // core UnnestTask: top-level right after its former parent, on its day.
        const p = view.get(t.parentId);
        if (!p?.day) return NONE;
        const rank = rankAfter(view, p.day, p.id);
        next = { ...t, parentId: "", rank, completedWithParent: false };
        break;
      }
      case "setCollapsed":
        if (t.collapsed === op.collapsed) return NONE;
        next = { ...t, collapsed: op.collapsed };
        break;
    }
    const more = cascade(
      t,
      next,
      (id) => childrenIn(view, id),
      (id) => view.get(id),
      now,
    );
    if (!next) return { upserted: [], removed: [t.id, ...more.map((c) => c.id)] };
    return { upserted: [next, ...also, ...more], removed: [] };
  }

  /** Returns a copy of `base` with `upserted` set and `removed` deleted. */
  #applyChange(base: Map<string, Task>, upserted: Task[], removed: string[]): Map<string, Task> {
    const next = new Map(base);
    for (const t of upserted) next.set(t.id, t);
    for (const id of removed) next.delete(id);
    return next;
  }

  stop(): void {
    this.#abort.abort();
    this.#search?.abort();
  }
}

/** Each task's state at one end of a step; undefined when it is absent (not yet added, or deleted). */
type States = Map<string, Task | undefined>;

/** Each series' state at one end of a step; undefined when absent (not yet set, or stopped). */
type SeriesStates = Map<string, Series | undefined>;

/** The store's view: its tasks and active series. */
type View = { tasks: Map<string, Task>; series: Map<string, Series> };

/**
 * One step of this client's undo history (core step): the state of every task an intent changed
 * (the task it is on, and the subtasks, parent or linked task it changed with it, and a next
 * occurrence it generated) and of every series it changed, before and after it.
 */
type Step = {
  /** The intent's op kind: only steps of the same kind may merge. */
  kind: Op["kind"];
  /** The task the intent is on (core step.taskID): only steps on the same task may merge. */
  id: string;
  before: States;
  after: States;
  seriesBefore: SeriesStates;
  seriesAfter: SeriesStates;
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
 * into it as the union of both (each task and series from its oldest before to its newest
 * after). A successful undo or redo seals the history, so the next step starts a new one. The
 * tasks and series the core's answer to an intent changed beyond the prediction (a generated
 * next occurrence, its subtask copies, the prerequisites its copied links join) join the step,
 * so an undo takes them back too. It only predicts: when the core answers otherwise, the core's
 * change is shown.
 */
class UndoMirror {
  #undo: Step[] = [];
  #redo: Step[] = [];
  /** Whether the next step starts a new one (core history.sealed). */
  #sealed = false;
  /** Counts the changes to the stacks, so a settled record knows whether one came after it. */
  #version = 0;
  /** The redo stacks in-flight records saved to restore, so dropSynced drops from them too. */
  #saved = new Set<Step[]>();

  /** Records the step of a new intent, made on the view `prior`. */
  record(s: Step, prior: View): Recorded {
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
      // The union of both steps (core history.push): each task from its oldest before to its
      // newest after, in new maps, so the step's maps before the merge can be put back.
      const prev = {
        before: top.before,
        after: top.after,
        seriesBefore: top.seriesBefore,
        seriesAfter: top.seriesAfter,
      };
      top.before = union(top.before, s.before);
      top.seriesBefore = union(top.seriesBefore, s.seriesBefore);
      const after = new Map([...top.after, ...s.after]);
      top.after = after;
      top.seriesAfter = new Map([...top.seriesAfter, ...s.seriesAfter]);
      // Only while no later step of the run has replaced the maps.
      const back = () => {
        unseal();
        if (top.after === after) Object.assign(top, prev);
      };
      return {
        confirmed: (c) => confirmIntent(top, s, c, prior),
        unchanged: back,
        failed: back,
      };
    }
    const redo = this.#redo;
    this.#saved.add(redo);
    this.#redo = [];
    this.#undo.push(s);
    if (this.#undo.length > HISTORY_LIMIT) this.#undo.shift();
    // The core recorded nothing, so it kept its redo stack too, unless a later step cleared it.
    const back = () => {
      unseal();
      this.#saved.delete(redo);
      if (this.#undo.at(-1) === s && !this.#redo.length) this.#redo = redo;
      drop(this.#undo, s);
      drop(this.#redo, s);
    };
    // A later step of the run merges into s, replacing s.after: its states stay its own.
    const predicted = { ...s, after: new Map(s.after), seriesAfter: new Map(s.seriesAfter) };
    return {
      confirmed: (c) => {
        this.#saved.delete(redo);
        confirmIntent(s, predicted, c, prior);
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

  /**
   * Drops every undo and redo step holding one of the tasks or series a sync change listed, then
   * every step sharing a task or series with a dropped one, until none is left (core
   * histories.drop). Seals the history when it dropped anything. A redo stack that an in-flight
   * record saved for its `back` never brings a dropped step back.
   */
  dropSynced(tasks: Iterable<string>, series: Iterable<string>): void {
    const ids = new Set(tasks);
    const seriesIds = new Set(series);
    if (!ids.size && !seriesIds.size) return;
    const holds = (s: Step) =>
      [...s.before.keys(), ...s.after.keys()].some((id) => ids.has(id)) ||
      [...s.seriesBefore.keys(), ...s.seriesAfter.keys()].some((id) => seriesIds.has(id));
    let dropped = false;
    for (let again = true; again;) {
      again = false;
      const keep = (s: Step) => {
        if (!holds(s)) return true;
        for (const id of [...s.before.keys(), ...s.after.keys()]) ids.add(id);
        for (const id of [...s.seriesBefore.keys(), ...s.seriesAfter.keys()]) seriesIds.add(id);
        again = true;
        return false;
      };
      this.#undo = this.#undo.filter(keep);
      this.#redo = this.#redo.filter(keep);
      // A saved stack is restored by reference: drop from it in place.
      for (const saved of this.#saved) saved.splice(0, saved.length, ...saved.filter(keep));
      dropped ||= again;
    }
    if (!dropped) return;
    this.#sealed = true;
    this.#version++;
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
          confirm(step.before, step.before, c);
          confirmSeries(step.seriesBefore, step.seriesBefore, c, step.seriesBefore);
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
          confirm(step.after, step.after, c);
          confirmSeries(step.seriesAfter, step.seriesAfter, c, step.seriesAfter);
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

/**
 * The change that puts each task and series of `step` in its `state` (undefined = absent), as
 * seen from `view`. A task in `view` keeps its current `collapsed`, as the core's undo and redo
 * keep the view state (keepView). Reminders aren't part of the core's task steps: a reminder step
 * restores only the reminder of each task still in the view, and any other step keeps the task's
 * current reminder.
 */
function restore(step: Step | undefined, state: "before" | "after", view: Map<string, Task>) {
  const changes: Task[] = [];
  const removed: string[] = [];
  const reminder = step?.kind === "setReminder" || step?.kind === "clearReminder";
  for (const [id, s] of step?.[state] ?? []) {
    const cur = view.get(id);
    if (reminder) {
      if (cur) changes.push({ ...cur, remindAt: s?.remindAt });
    } else if (s) {
      changes.push({
        ...s,
        collapsed: cur ? cur.collapsed : s.collapsed,
        remindAt: cur?.remindAt,
      });
    } else removed.push(id);
  }
  const series: Series[] = [];
  const removedSeries: string[] = [];
  const seriesStates = state === "before" ? step?.seriesBefore : step?.seriesAfter;
  for (const [id, s] of seriesStates ?? []) {
    if (s) series.push(s);
    else removedSeries.push(id);
  }
  return { changes, removed, series, removedSeries };
}

/** `older` with the entries of `newer` it lacks, in a new map: each key's oldest state. */
function union<T>(older: Map<string, T>, newer: Map<string, T>): Map<string, T> {
  const out = new Map(older);
  for (const [id, v] of newer) if (!out.has(id)) out.set(id, v);
  return out;
}

/**
 * Settles the step `s` of an intent with the core's change `c`: the states the op `predicted`
 * take the core's (confirm, confirmSeries), and the tasks and series `c` upserted that the step
 * doesn't hold (a generated next occurrence and its subtask copies, the prerequisites its copied
 * links join, their series) join it, from their state in the view `prior` the intent was made on:
 * absent for a new task, so an undo removes it and a redo brings it back.
 */
function confirmIntent(s: Step, predicted: Step, c: ChangeEvent, prior: View): void {
  confirm(s.after, predicted.after, c);
  confirmSeries(s.seriesAfter, predicted.seriesAfter, c, s.seriesBefore);
  for (const t of c.upserted) {
    if (s.after.has(t.id)) continue;
    s.before.set(t.id, prior.tasks.get(t.id));
    s.after.set(t.id, t);
  }
  for (const r of c.series) {
    if (s.seriesAfter.has(r.id)) continue;
    s.seriesBefore.set(r.id, prior.series.get(r.id));
    s.seriesAfter.set(r.id, r);
  }
}

/** Whether two reminder instants are the same (both unset counts). */
function sameInstant(a: Timestamp | undefined, b: Timestamp | undefined): boolean {
  return a?.seconds === b?.seconds && a?.nanos === b?.nanos;
}

/**
 * Gives each task whose state in `states` is still the one an op `predicted` its state after the
 * core's change `c`: a later op of a merged run that replaced a state keeps its own.
 */
function confirm(states: States, predicted: States, c: ChangeEvent): void {
  for (const [id, t] of predicted) if (states.get(id) === t) states.set(id, stateIn(c, id, t));
}

/**
 * confirm for series. The core lists every series a change set, changed or stopped, so a
 * predicted series `c` doesn't list was left as it was: it takes its state in `untouched` (a new
 * series predicted under the client's ID when the core changed the task's existing series
 * instead, which `c` lists and confirmIntent adds).
 */
function confirmSeries(
  states: SeriesStates,
  predicted: SeriesStates,
  c: ChangeEvent,
  untouched: SeriesStates,
): void {
  for (const [id, s] of predicted) {
    if (states.get(id) !== s) continue;
    const listed = c.series.find((r) => r.id === id);
    states.set(id, listed ?? (c.removedSeriesIds.includes(id) ? undefined : untouched.get(id)));
  }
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

/** `base` with `upserted` set and `removed` deleted: a copy, or `base` when both are empty. */
function applySeries(
  base: Map<string, Series>,
  upserted: Series[],
  removed: string[],
): Map<string, Series> {
  if (!upserted.length && !removed.length) return base;
  const next = new Map(base);
  for (const s of upserted) next.set(s.id, s);
  for (const id of removed) next.delete(id);
  return next;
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

/** The subtasks in `view` by parent ID, each list in order (rank, then ID). */
function childIndex(view: Map<string, Task>): Map<string, Task[]> {
  const index = new Map<string, Task[]>();
  for (const t of view.values()) {
    if (!t.parentId) continue;
    const list = index.get(t.parentId);
    if (list) list.push(t);
    else index.set(t.parentId, [t]);
  }
  for (const list of index.values()) list.sort(compareTasks);
  return index;
}

/** The subtasks of `parent` in `view`, in order (rank, then ID). */
function childrenIn(view: Map<string, Task>, parent: string): Task[] {
  return [...view.values()].filter((t) => t.parentId === parent).sort(compareTasks);
}

/** The highest rank among the tasks of `day` under `parent` ("" = top level) in `view`. */
function lastRank(view: Map<string, Task>, day: PbDate, parent = ""): string {
  const key = dayKey(day);
  let last = "";
  for (const t of view.values()) {
    if (t.parentId === parent && dayKey(t.day) === key && t.rank > last) last = t.rank;
  }
  return last;
}

/**
 * A rank after every task of the day under `parent` ("" = top level) in the view, so an added
 * task shows last until the core assigns its real rank (also last). Ranks compare as strings,
 * so any extension of the highest one sorts after it.
 */
function rankAfterLast(view: Map<string, Task>, day: PbDate, parent = ""): string {
  return lastRank(view, day, parent) + "z";
}

/**
 * The rank the core gives a task placed on `day` right after task `after` among its siblings
 * under `parent` ("" = top level), as AddTaskRequest after_task_id (and UnnestTask, after the
 * former parent): first in the day when `after` is carried over from an earlier day, last when
 * it is on a later one or not in the view.
 */
function rankAfter(view: Map<string, Task>, day: PbDate, after: string, parent = ""): string {
  const a = view.get(after);
  const key = dayKey(day);
  const afterKey = a && dayKey(a.day);
  if (!a || !afterKey || afterKey > key) return rankAfterLast(view, day, parent);
  const prev = afterKey < key ? "" : a.rank;
  let next = "";
  for (const t of view.values()) {
    if (
      t.parentId === parent &&
      dayKey(t.day) === key &&
      t.rank > prev &&
      (!next || t.rank < next)
    ) {
      next = t.rank;
    }
  }
  return rankBetween(prev, next);
}

// The phase predicates live in phase.ts (pure helpers use them without the store); re-exported
// so the store stays their entry point for components and actions.
export { isBlockedStatus, isDone, isDoing } from "../phase";

/**
 * Whether the task's series is in `series` (active), wherever the task sits: the core's test for
 * a task it won't nest (checkSeries).
 */
function inSeries(t: Task, series: Map<string, Series>): boolean {
  return !!t.seriesId && series.has(t.seriesId);
}

/** TaskStore.mayRepeat over `series`: a top-level task, not completed unless it is in a series. */
function mayRepeatIn(t: Task, series: Map<string, Series>): boolean {
  return !t.parentId && (!isDone(t) || inSeries(t, series));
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

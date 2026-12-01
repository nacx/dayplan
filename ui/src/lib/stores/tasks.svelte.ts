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
import type { Date as PbDate } from "../../gen/google/type/date_pb";
import type { Task, WatchChangesResponse } from "../../gen/dayplan/v1/planner_pb";
import { clientId, type PlannerClient } from "../api/client";
import { addDays, dayKey, toPbDate } from "../day";

/** Days loaded around today at startup (tenet: never make the user wait). */
const RANGE_DAYS = 42;

type ChangeEvent = Pick<WatchChangesResponse, "revision" | "upserted" | "removedIds">;

export class TaskStore {
  tasks = $state<Map<string, Task>>(new Map());
  revision = 0n;
  ready = $state(false);

  #client: PlannerClient;
  #abort = new AbortController();
  /** Change events received while the snapshot pages load; null once they are replayed. */
  #buffered: ChangeEvent[] | null = null;

  constructor(client: PlannerClient) {
    this.#client = client;
  }

  /** Tasks planned for (or carried over to) the given day, in rank order. */
  forDay(day: Date): Task[] {
    const key = dayKey(toPbDate(day));
    const isToday = key === dayKey(toPbDate(new Date()));
    return [...this.tasks.values()]
      .filter((t) => !t.parentId)
      .filter((t) => {
        const k = dayKey(t.day);
        return k === key || (isToday && k < key && !t.completedAt);
      })
      .sort((a, b) => dayKey(a.day).localeCompare(dayKey(b.day)) || cmp(a.rank, b.rank));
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
    this.tasks = new Map(first.tasks.map((t) => [t.id, t]));
    this.revision = first.revision;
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
        this.#applyChange(page.tasks, []);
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
    this.#applyChange(ev.upserted, ev.removedIds);
  }

  async add(title: string, day?: Date): Promise<void> {
    const res = await this.#client.addTask({
      clientId,
      title,
      day: day ? toPbDate(day) : undefined,
    });
    if (res.task) this.#applyChange([res.task], []);
  }

  /** Replaces the task map with a copy that has `upserted` set and `removed` deleted. */
  #applyChange(upserted: Task[], removed: string[]): void {
    const next = new Map(this.tasks);
    for (const t of upserted) next.set(t.id, t);
    for (const id of removed) next.delete(id);
    this.tasks = next;
  }

  stop(): void {
    this.#abort.abort();
  }
}

function cmp(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

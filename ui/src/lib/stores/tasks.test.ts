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

import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import {
  Code,
  ConnectError,
  createClient,
  createRouterTransport,
  type ServiceImpl,
} from "@connectrpc/connect";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  Phase,
  PlannerService,
  TaskSchema,
  WatchChangesResponseSchema,
  type GetSnapshotRequest,
  type Task,
} from "../../gen/dayplan/v1/planner_pb";
import { addDays, toPbDate } from "../day";
import { ROLLBACK_NOTICE, TaskStore } from "./tasks.svelte";

const today = toPbDate(new Date());
const task = (id: string, rank: string, title = id) =>
  create(TaskSchema, { id, rank, title, day: today });

/** A promise with its resolve function, to hold a fake RPC until the test releases it. */
function deferred<T = void>() {
  let resolve!: (v: T) => void;
  const promise = new Promise<T>((r) => (resolve = r));
  return { promise, resolve };
}

type WatchEvent = MessageInitShape<typeof WatchChangesResponseSchema>;

/** An async queue of change events served as the WatchChanges stream. */
function eventQueue() {
  const items: WatchEvent[] = [];
  let wake = deferred();
  return {
    push(ev: WatchEvent) {
      items.push(ev);
      wake.resolve();
    },
    async *stream(signal: AbortSignal) {
      yield { revision: 0n };
      while (!signal.aborted) {
        while (items.length) yield items.shift()!;
        await wake.promise;
        wake = deferred();
      }
    },
  };
}

describe("TaskStore.start", () => {
  it("is ready after page 1, loads every page in order and replays newer events", async () => {
    const events = eventQueue();
    const page2 = deferred();
    const requests: GetSnapshotRequest[] = [];
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        async getSnapshot(req) {
          requests.push(req);
          switch (req.pageToken) {
            case "":
              return { tasks: [task("a", "1"), task("b", "2")], revision: 5n, nextPageToken: "p2" };
            case "p2":
              await page2.promise;
              return { tasks: [task("c", "3"), task("d", "4")], revision: 7n, nextPageToken: "p3" };
            default:
              return { tasks: [task("e", "5")], revision: 7n };
          }
        },
        watchChanges(_req, ctx) {
          return events.stream(ctx.signal);
        },
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));

    await store.start();
    expect(store.ready).toBe(true);
    expect([...store.tasks.keys()]).toEqual(["a", "b"]);
    expect(store.revision).toBe(5n);

    // While the next pages load, events are buffered: an old one (already in page 1) and
    // newer ones, which must win over the later pages.
    events.push({ revision: 4n, removedIds: ["a"] });
    events.push({ revision: 6n, upserted: [task("c", "3", "c renamed")] });
    events.push({ revision: 7n, removedIds: ["e"] });
    await vi.waitFor(() => expect(requests).toHaveLength(2));
    expect([...store.tasks.keys()]).toEqual(["a", "b"]);
    page2.resolve();

    await vi.waitFor(() => expect(store.revision).toBe(7n));
    expect(requests.map((r) => r.pageToken)).toEqual(["", "p2", "p3"]);
    expect(requests.every((r) => r.from?.day === requests[0].from?.day)).toBe(true);
    expect([...store.tasks.keys()].sort()).toEqual(["a", "b", "c", "d"]);
    expect(store.tasks.get("c")?.title).toBe("c renamed");

    // Once paging is done, events apply directly.
    events.push({ revision: 8n, upserted: [task("f", "6")] });
    await vi.waitFor(() => expect(store.tasks.has("f")).toBe(true));
    store.stop();
  });
});

/** A started store over a fake core holding `initial` at revision 1, with the given handlers. */
async function startedStore(
  initial: Task[],
  handlers: Partial<ServiceImpl<typeof PlannerService>>,
) {
  const events = eventQueue();
  const transport = createRouterTransport(({ service }) => {
    service(PlannerService, {
      getSnapshot: () => ({ tasks: initial, revision: 1n }),
      watchChanges: (_req, ctx) => events.stream(ctx.signal),
      ...handlers,
    });
  });
  const store = new TaskStore(createClient(PlannerService, transport));
  await store.start();
  return { store, events };
}

const titles = (store: TaskStore) => store.forDay(new Date()).map((t) => t.title);

describe("TaskStore mutations", () => {
  it("show in the view at once and keep the core's result once confirmed", async () => {
    const answer = deferred();
    const { store, events } = await startedStore([task("a", "1")], {
      async addTask(req) {
        await answer.promise;
        return { task: task(req.taskId, "2", req.title), revision: 2n };
      },
    });

    const id = store.add("Buy milk");
    expect(titles(store)).toEqual(["a", "Buy milk"]); // synchronously, before any answer
    expect(store.tasks.get(id)!.rank > "1").toBe(true);

    answer.resolve();
    await vi.waitFor(() => expect(store.tasks.get(id)?.rank).toBe("2"));
    events.push({ revision: 2n, upserted: [task(id, "2", "Buy milk")] });
    await vi.waitFor(() => expect(store.revision).toBe(2n));
    expect(titles(store)).toEqual(["a", "Buy milk"]);
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("are sent one at a time, in order", async () => {
    const calls: string[] = [];
    const completed = deferred();
    const { store } = await startedStore([task("a", "1")], {
      async completeTask(req) {
        calls.push(`complete ${req.taskId}`);
        await completed.promise;
        return { task: { ...task("a", "1"), phase: Phase.DONE }, revision: 2n };
      },
      deleteTask(req) {
        calls.push(`delete ${req.taskId}`);
        return { revision: 3n };
      },
    });

    store.complete("a");
    store.remove("a");
    expect(store.tasks.has("a")).toBe(false);
    await vi.waitFor(() => expect(calls).toEqual(["complete a"]));
    completed.resolve();
    await vi.waitFor(() => expect(calls).toEqual(["complete a", "delete a"]));
    await vi.waitFor(() => expect(store.tasks.has("a")).toBe(false));
    store.stop();
  });

  it("roll back a failed op, reapply the later ones and set a notice", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const updated = deferred();
    const { store } = await startedStore([task("a", "1"), task("b", "2")], {
      async updateTask() {
        await updated.promise;
        throw new ConnectError("disk full", Code.Internal);
      },
      completeTask: (req) => ({
        task: { ...task(req.taskId, "2"), phase: Phase.DONE },
        revision: 2n,
      }),
    });

    store.update("a", { title: "renamed" });
    store.complete("b");
    expect(titles(store)).toEqual(["renamed"]);

    updated.resolve();
    await vi.waitFor(() => expect(store.notice).toBe(ROLLBACK_NOTICE));
    expect(titles(store)).toEqual(["a"]);
    expect(store.tasks.get("b")?.phase).toBe(Phase.DONE);
    vi.restoreAllMocks();
    store.stop();
  });

  it("keep an in-flight edit when another client's change arrives", async () => {
    const updated = deferred();
    const { store, events } = await startedStore([task("a", "1")], {
      async updateTask(req) {
        await updated.promise;
        const t = { ...task("a", "1", req.task?.title), notes: "theirs" };
        return { task: t, revision: 3n };
      },
    });

    store.update("a", { title: "mine" });
    events.push({
      revision: 2n,
      originClientId: "other",
      upserted: [{ ...task("a", "1", "theirs"), notes: "theirs" }],
    });
    await vi.waitFor(() => expect(store.revision).toBe(2n));
    expect(store.tasks.get("a")?.title).toBe("mine");
    expect(store.tasks.get("a")?.notes).toBe("theirs");

    updated.resolve();
    events.push({ revision: 3n, upserted: [{ ...task("a", "1", "mine"), notes: "theirs" }] });
    await vi.waitFor(() => expect(store.revision).toBe(3n));
    expect(store.tasks.get("a")?.title).toBe("mine");
    store.stop();
  });

  it("predict an add after a task where the core places it", async () => {
    const pending = deferred();
    const sent: (string | undefined)[] = [];
    const carried = create(TaskSchema, {
      id: "x",
      rank: "z",
      title: "x",
      day: toPbDate(addDays(new Date(), -2)),
    });
    const { store } = await startedStore([task("a", "1"), task("b", "2"), carried], {
      async addTask(req) {
        sent.push(req.afterTaskId);
        await pending.promise;
        throw new ConnectError("slow", Code.Unavailable);
      },
    });
    vi.spyOn(console, "error").mockImplementation(() => {});

    store.add("after a", new Date(), "a");
    expect(titles(store)).toEqual(["x", "a", "after a", "b"]);
    store.add("after b", new Date(), "b");
    expect(titles(store)).toEqual(["x", "a", "after a", "b", "after b"]);
    store.add("after x", new Date(), "x");
    expect(titles(store)).toEqual(["x", "after x", "a", "after a", "b", "after b"]);
    store.add("after unknown", new Date(), "gone");
    expect(titles(store).at(-1)).toBe("after unknown");
    await vi.waitFor(() => expect(sent).toEqual(["a"]));

    pending.resolve();
    await vi.waitFor(() => expect(sent).toEqual(["a", "b", "x", "gone"]));
    vi.restoreAllMocks();
    store.stop();
  });
});

describe("TaskStore.forDay", () => {
  afterEach(() => localStorage.clear());

  it("matches domain InRange and hides completed tasks unless showCompleted", async () => {
    const now = new Date();
    const yesterday = new Date(now);
    yesterday.setDate(now.getDate() - 1);
    const old = (id: string, rank: string) => ({ ...task(id, rank), day: toPbDate(yesterday) });
    const done = (t: Task, at: Date) => ({
      ...t,
      phase: Phase.DONE,
      completedAt: timestampFromDate(at),
    });
    const { store } = await startedStore(
      [
        task("today", "2"),
        old("carried", "1"),
        done(old("done-before", "2"), yesterday),
        done(old("done-today", "3"), now),
      ],
      {},
    );

    expect(titles(store)).toEqual(["carried", "today"]);
    expect(store.forDay(now, new Set(["done-today"])).map((t) => t.title)).toEqual([
      "carried",
      "done-today",
      "today",
    ]);
    store.showCompleted = true;
    expect(titles(store)).toEqual(["carried", "done-today", "today"]);
    store.stop();
  });

  it("keeps showCompleted as a local preference, off by default", () => {
    const client = createClient(
      PlannerService,
      createRouterTransport(() => {}),
    );
    expect(new TaskStore(client).showCompleted).toBe(false);
    new TaskStore(client).showCompleted = true;
    expect(new TaskStore(client).showCompleted).toBe(true);
    new TaskStore(client).showCompleted = false;
    expect(new TaskStore(client).showCompleted).toBe(false);
  });
});

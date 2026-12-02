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
  Priority,
  TaskSchema,
  WatchChangesResponseSchema,
  type GetSnapshotRequest,
  type Task,
} from "../../gen/dayplan/v1/planner_pb";
import { addDays, dayKey, toPbDate } from "../day";
import { keyboardDrop, planMove, type Drop } from "../order";
import { rankBetween } from "../rank";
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

describe("TaskStore.cover", () => {
  it("loads the days a rollover brings into range, once, and replays the events meanwhile", async () => {
    const events = eventQueue();
    const extension = deferred();
    const requests: GetSnapshotRequest[] = [];
    const later = (id: string) =>
      create(TaskSchema, { id, rank: "1", title: id, day: toPbDate(addDays(new Date(), 43)) });
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        async getSnapshot(req) {
          requests.push(req);
          if (requests.length === 1) return { tasks: [task("a", "1")], revision: 1n };
          await extension.promise;
          return { tasks: [task("a", "1"), later("x"), later("y")], revision: 3n };
        },
        watchChanges: (_req, ctx) => events.stream(ctx.signal),
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();

    store.cover(new Date()); // the loaded range already covers today
    store.cover(addDays(new Date(), 1));
    store.cover(addDays(new Date(), 1)); // and now tomorrow
    await vi.waitFor(() => expect(requests).toHaveLength(2));
    expect(requests[1].from).toEqual(toPbDate(addDays(new Date(), 43)));
    expect(requests[1].to).toEqual(toPbDate(addDays(new Date(), 43)));

    // Events while the extension loads wait for it, then apply over it.
    events.push({ revision: 2n, upserted: [later("x")] });
    events.push({ revision: 3n, removedIds: ["y"] });
    events.push({ revision: 4n, upserted: [task("a", "1", "a renamed")] });
    extension.resolve();
    await vi.waitFor(() => expect(store.revision).toBe(4n));
    expect([...store.tasks.keys()].sort()).toEqual(["a", "x"]);
    expect(store.tasks.get("a")?.title).toBe("a renamed");
    expect(requests).toHaveLength(2);
    store.stop();
  });
});

describe("TaskStore earlier days", () => {
  it("loads each day before the range a carried-over task comes from, once, in full", async () => {
    const old = toPbDate(addDays(new Date(), -50));
    const at = (id: string, rank: string, done = false) =>
      create(TaskSchema, {
        id,
        rank,
        title: id,
        day: old,
        phase: done ? Phase.DONE : Phase.TODO,
      });
    const requests: GetSnapshotRequest[] = [];
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        getSnapshot(req) {
          requests.push(req);
          // The range holds only the old day's unfinished tasks; the day itself, all of them.
          if (dayKey(req.from) === dayKey(old))
            return { tasks: [at("x1", "1"), at("y", "2", true), at("x2", "3")], revision: 1n };
          return { tasks: [at("x1", "1"), at("x2", "3"), task("a", "1")], revision: 1n };
        },
        watchChanges: (_req, ctx) => eventQueue().stream(ctx.signal),
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();

    await vi.waitFor(() => expect(store.dayTasks(old).map((t) => t.id)).toEqual(["x1", "y", "x2"]));
    expect(requests).toHaveLength(2);
    expect([requests[1].from, requests[1].to]).toEqual([old, old]);
    expect(store.forDay(new Date()).map((t) => t.id)).toEqual(["x1", "x2", "a"]);
    store.stop();
  });
});

describe("TaskStore after the change stream ends", () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("watches again, reloads the range and retires the confirmed ops it covers", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    vi.spyOn(console, "error").mockImplementation(() => {});
    const drop = deferred();
    const events = eventQueue();
    const order: string[] = [];
    const core = { tasks: [task("a", "1")], revision: 1n };
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        getSnapshot: (req) => {
          order.push(`snapshot ${req.pageToken}`);
          return { tasks: core.tasks, revision: core.revision };
        },
        async *watchChanges(_req, ctx) {
          order.push("watch");
          if (order.filter((o) => o === "watch").length > 1) {
            yield* events.stream(ctx.signal);
            return;
          }
          yield { revision: 0n };
          await drop.promise;
          throw new ConnectError("fell behind", Code.Aborted);
        },
        completeTask: () => {
          // Another client added b first; this client's change is revision 3.
          const done = { ...task("a", "1"), phase: Phase.DONE };
          core.tasks = [done, task("b", "2")];
          core.revision = 3n;
          return { task: done, revision: 3n };
        },
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();

    drop.resolve(); // the stream ends: no event will confirm the complete
    store.complete("a");
    await vi.waitFor(() => expect(store.tasks.get("a")?.phase).toBe(Phase.DONE));
    expect(store.revision).toBe(1n);

    await vi.advanceTimersByTimeAsync(500);
    await vi.waitFor(() => expect(store.revision).toBe(3n));
    expect(order).toEqual(["watch", "snapshot ", "watch", "snapshot "]);
    expect([...store.tasks.keys()].sort()).toEqual(["a", "b"]);

    // Changes arrive again. Had the confirmed complete stayed pending, it would bring a back.
    events.push({ revision: 4n, removedIds: ["a"] });
    await vi.waitFor(() => expect(store.revision).toBe(4n));
    expect([...store.tasks.keys()]).toEqual(["b"]);
    store.stop();
  });

  it("backs off while the stream keeps failing", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    vi.spyOn(console, "error").mockImplementation(() => {});
    let watches = 0;
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        getSnapshot: () => ({ tasks: [], revision: 1n }),
        async *watchChanges() {
          watches++;
          if (watches === 1) yield { revision: 0n };
          throw new ConnectError("unavailable", Code.Unavailable);
        },
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();
    // vi.waitFor would advance the fake clock, so only explicit advances move it here.
    const after = async (ms: number) => {
      await vi.advanceTimersByTimeAsync(ms);
      return watches;
    };

    expect(await after(499)).toBe(1);
    expect(await after(1)).toBe(2);
    expect(await after(999)).toBe(2);
    expect(await after(1)).toBe(3);
    expect(await after(1999)).toBe(3);
    expect(await after(1)).toBe(4);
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
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(titles(store)).toEqual(["a"]);
    expect(store.tasks.get("b")?.phase).toBe(Phase.DONE);
    vi.restoreAllMocks();
    store.stop();
  });

  it("give each failure a distinct notice, so a repeated one shows again", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { store } = await startedStore([task("a", "1")], {
      completeTask: () => {
        throw new ConnectError("disk full", Code.Internal);
      },
    });

    store.complete("a");
    await vi.waitFor(() => expect(store.notice).not.toBeNull());
    const first = store.notice;
    store.complete("a");
    await vi.waitFor(() => expect(store.notice).not.toBe(first));
    expect(store.notice?.text).toBe(first?.text);
    expect(store.notice?.id).not.toBe(first?.id);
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

/**
 * The kind of a fake core step (internal/core stepKind): only "update", "priority" and "move"
 * merge.
 */
type FakeKind = "other" | "update" | "priority" | "move";

/** One step of the fake core's undo history. */
type FakeStep = { id: string; kind: FakeKind; before?: Task; after?: Task; session?: string };

/**
 * A fake core with an undo history, following internal/core: each command is one step, a step
 * merges into the newest one as history.merges says (same kind and task, nothing to redo, not
 * sealed; updates or moves in the same session, any run of priority changes), a new step clears
 * redo and the seal, a successful undo or redo seals, and an empty undo or redo, completing a done
 * task, setting the priority a task has or a move to where the task is keeps the revision. Moves
 * place the task with domain.RankBetween of its neighbours. `failNext` fails the next undo, redo,
 * priority change or move.
 */
function fakeCore(initial: Task[]) {
  const tasks = new Map(initial.map((t) => [t.id, t]));
  const core = {
    tasks,
    revision: 1n,
    failNext: false,
    sealed: false,
    undo: [] as FakeStep[],
    redo: [] as FakeStep[],
  };
  const fail = () => {
    if (!core.failNext) return;
    core.failNext = false;
    throw new ConnectError("disk full", Code.Internal);
  };
  const set = (id: string, t?: Task) => (t ? tasks.set(id, t) : tasks.delete(id));
  const merges = (top: FakeStep, s: FakeStep) => {
    if (core.sealed || core.redo.length || top.kind !== s.kind || top.id !== s.id) return false;
    if (s.kind === "update" || s.kind === "move") return !!s.session && top.session === s.session;
    return s.kind === "priority";
  };
  const record = (id: string, after: Task | undefined, kind: FakeKind = "other", session = "") => {
    const s = { id, kind, before: tasks.get(id), after, session };
    set(id, after);
    core.revision++;
    const top = core.undo.at(-1);
    const merge = !!top && merges(top, s);
    core.sealed = false;
    if (top && merge) {
      top.after = after;
    } else {
      core.redo = [];
      core.undo.push(s);
    }
    return { task: after, revision: core.revision };
  };
  const move = (from: FakeStep[], to: FakeStep[], state: (s: FakeStep) => Task | undefined) => {
    fail();
    const s = from.pop();
    if (!s) return { revision: core.revision };
    to.push(s);
    const t = state(s);
    set(s.id, t);
    core.revision++;
    core.sealed = true;
    return { upserted: t ? [t] : [], removedIds: t ? [] : [s.id], revision: core.revision };
  };
  const handlers: Partial<ServiceImpl<typeof PlannerService>> = {
    addTask: (req) => record(req.taskId, task(req.taskId, "9", req.title)),
    updateTask: (req) => {
      const t = { ...tasks.get(req.task!.id)! };
      const paths = req.updateMask?.paths ?? [];
      if (paths.includes("title")) t.title = req.task!.title;
      if (paths.includes("notes")) t.notes = req.task!.notes;
      return record(t.id, t, "update", req.editSession);
    },
    moveTask: (req) => {
      if (core.failNext) {
        core.failNext = false;
        throw new ConnectError("stale neighbour", Code.FailedPrecondition);
      }
      const t = tasks.get(req.taskId)!;
      const day = req.day ?? t.day;
      const sibs = [...tasks.values()]
        .filter((s) => s.id !== t.id && dayKey(s.day) === dayKey(day))
        .sort((p, q) => (p.rank < q.rank ? -1 : 1));
      const after = sibs.find((s) => s.id === req.afterTaskId);
      const before = sibs.find((s) => s.id === req.beforeTaskId);
      const next = sibs.find((s) => s.rank > t.rank);
      if (dayKey(day) === dayKey(t.day) && before === next)
        return { task: t, revision: core.revision };
      const rank = rankBetween(after?.rank ?? "", before?.rank ?? "");
      return record(t.id, { ...t, day, rank }, "move", req.moveSession);
    },
    completeTask: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.phase === Phase.DONE) return { task: t, revision: core.revision };
      return record(t.id, { ...t, phase: Phase.DONE });
    },
    setPriority: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      if (t.priority === req.priority) return { task: t, revision: core.revision };
      return record(t.id, { ...t, priority: req.priority! }, "priority");
    },
    deleteTask: (req) => ({ revision: record(req.taskId, undefined).revision }),
    undo: () => move(core.undo, core.redo, (s) => s.before),
    redo: () => move(core.redo, core.undo, (s) => s.after),
  };
  return { core, handlers };
}

/**
 * The tasks as `title/phase/notes/priority`, sorted by ID: what the user sees, without ranks or
 * times.
 */
const summary = (tasks: Map<string, Task>) =>
  [...tasks.values()]
    .sort((a, b) => (a.id < b.id ? -1 : 1))
    .map(
      (t) =>
        `${t.title}/${t.phase === Phase.DONE ? "done" : "todo"}/${t.notes}/${Priority[t.priority]}`,
    );

describe("TaskStore undo and redo", () => {
  it("predict each step the core reverts and re-applies, newest first", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const matchesCore = () =>
      vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));

    const states = [summary(store.tasks)];
    const id = store.add("b");
    states.push(summary(store.tasks));
    store.update("a", { title: "A" });
    states.push(summary(store.tasks));
    store.complete("a");
    states.push(summary(store.tasks));
    store.remove(id);
    states.push(summary(store.tasks));
    await matchesCore();

    for (let i = states.length - 2; i >= 0; i--) {
      store.undo();
      expect(summary(store.tasks)).toEqual(states[i]); // predicted at once
      await matchesCore();
    }
    const revision = core.revision;
    store.undo(); // nothing to undo
    expect(summary(store.tasks)).toEqual(states[0]);
    await vi.waitFor(() => expect(core.undo).toHaveLength(0));
    expect(core.revision).toBe(revision);

    // Redo many at once: each is predicted on top of the previous one.
    for (let i = 1; i < states.length; i++) {
      store.redo();
      expect(summary(store.tasks)).toEqual(states[i]);
    }
    await vi.waitFor(() => expect(core.redo).toHaveLength(0));
    await matchesCore();
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("drop the step of a command whose revision did not change", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const id = store.add("b");
    // Another client completes a; this client doesn't know yet, so its complete is a no-op.
    core.tasks.set("a", { ...task("a", "1", "theirs"), phase: Phase.DONE });
    store.complete("a");
    await vi.waitFor(() => expect(store.tasks.get("a")?.title).toBe("theirs"));

    store.undo(); // reverts the add, the core's newest step
    expect(store.tasks.has(id)).toBe(false);
    expect(store.tasks.get("a")?.phase).toBe(Phase.DONE);
    await vi.waitFor(() => expect(core.tasks.has(id)).toBe(false));
    expect(summary(store.tasks)).toEqual(summary(core.tasks));
    store.stop();
  });

  it("have nothing to redo after a new command", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const id = store.add("b");
    store.undo();
    store.complete("a");
    const before = summary(store.tasks);
    store.redo();
    expect(summary(store.tasks)).toEqual(before);
    expect(store.tasks.has(id)).toBe(false);
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    store.stop();
  });

  it("make one step of a notes session", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.update("a", { notes: "n" }, "s1");
    store.update("a", { notes: "no" }, "s1");
    store.update("a", { notes: "notes" }, "s1");
    store.undo();
    expect(store.tasks.get("a")?.notes).toBe("");
    store.redo();
    expect(store.tasks.get("a")?.notes).toBe("notes");
    await vi.waitFor(() => expect(core.revision).toBe(6n)); // 3 updates, undo, redo
    expect(core.undo).toHaveLength(1);
    expect(core.redo).toHaveLength(0);
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    store.stop();
  });

  it("make one step of consecutive priority changes to a task", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.setPriority("a", Priority.LOW);
    store.setPriority("a", Priority.MEDIUM);
    store.setPriority("a", Priority.HIGH);
    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.UNSPECIFIED);
    await vi.waitFor(() => expect(core.revision).toBe(5n)); // 3 sets, undo
    expect(core.undo).toHaveLength(0);
    expect(core.redo).toHaveLength(1);
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    store.stop();
  });

  it("split a priority run when another task's priority changes in between", async () => {
    const { core, handlers } = fakeCore([task("a", "1"), task("b", "2")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.setPriority("a", Priority.LOW);
    store.setPriority("b", Priority.LOW);
    store.setPriority("a", Priority.HIGH);
    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.LOW);
    expect(store.tasks.get("b")?.priority).toBe(Priority.LOW);
    await vi.waitFor(() => expect(core.redo).toHaveLength(1));
    expect(core.undo).toHaveLength(2);
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    store.stop();
  });

  it("start a new step after a redo", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.setPriority("a", Priority.LOW);
    store.undo();
    store.redo();
    store.setPriority("a", Priority.MEDIUM);
    await vi.waitFor(() => expect(core.revision).toBe(5n)); // set, undo, redo, set
    expect(core.undo).toHaveLength(2);

    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.LOW);
    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.UNSPECIFIED);
    await vi.waitFor(() => expect(core.redo).toHaveLength(2));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    store.stop();
  });

  it("stay sealed after a set the core doesn't record", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.setPriority("a", Priority.LOW);
    store.undo();
    store.redo();
    await vi.waitFor(() => expect(core.revision).toBe(4n)); // set, undo, redo

    // A no-op: the core keeps its revision and records nothing, so it stays sealed.
    const before = store.tasks.get("a");
    store.setPriority("a", Priority.LOW);
    await vi.waitFor(() => expect(store.tasks.get("a")).not.toBe(before)); // answered
    // A failure: the core records nothing either.
    core.failNext = true;
    store.setPriority("a", Priority.HIGH);
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(core.revision).toBe(4n);

    store.setPriority("a", Priority.MEDIUM); // a new step, not merged into the redone one
    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.LOW);
    await vi.waitFor(() => expect(core.revision).toBe(6n));
    expect(core.undo).toHaveLength(1);
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    vi.restoreAllMocks();
    store.stop();
  });

  it("keep the step of a failed undo, so undo retries it", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const id = store.add("b");
    core.failNext = true;
    store.undo();
    expect(store.tasks.has(id)).toBe(false);
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(store.tasks.has(id)).toBe(true); // rolled back

    store.undo();
    expect(store.tasks.has(id)).toBe(false);
    await vi.waitFor(() => expect(core.tasks.has(id)).toBe(false));
    expect(summary(store.tasks)).toEqual(summary(core.tasks));
    vi.restoreAllMocks();
    store.stop();
  });
});

describe("TaskStore.setPriority", () => {
  afterEach(() => vi.restoreAllMocks());

  it("shows at once and rolls back with a notice when the core fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const answer = deferred();
    const { store } = await startedStore([task("a", "1")], {
      async setPriority() {
        await answer.promise;
        throw new ConnectError("disk full", Code.Internal);
      },
    });

    store.setPriority("a", Priority.HIGH);
    expect(store.tasks.get("a")?.priority).toBe(Priority.HIGH); // before any answer

    answer.resolve();
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(store.tasks.get("a")?.priority).toBe(Priority.UNSPECIFIED);
    store.stop();
  });

  it("predicts no change when the task already has that priority", async () => {
    const answer = deferred<{ task: Task; revision: bigint }>();
    const a = { ...task("a", "1"), priority: Priority.LOW };
    const { store } = await startedStore([a], { setPriority: () => answer.promise });

    const before = store.tasks.get("a");
    store.setPriority("a", Priority.LOW);
    expect(store.tasks.get("a")).toBe(before);
    answer.resolve({ task: a, revision: 1n });
    store.stop();
  });
});

describe("TaskStore.move", () => {
  // UUIDs, as the core requires of neighbours.
  const [A, B, C, D, H, X] = ["a", "b", "c", "d", "e", "f"].map(
    (c) => c.repeat(8) + "-0000-4000-8000-000000000000",
  );
  const ids = (tasks: Task[]) => tasks.map((t) => t.title);
  const order = (store: TaskStore) => ids(store.dayOrder(new Date()));

  /** Moves `id` by `drop` the way TaskList does: planMove over the full day order. */
  const moveBy = (store: TaskStore, id: string, drop: Drop, session?: string) => {
    const target = planMove(store.dayOrder(new Date()), id, drop, today, (d) => store.dayTasks(d));
    if (target) store.move(id, target, session);
    return target;
  };
  /** One Alt+Arrow step over the visible rows. */
  const step = (store: TaskStore, id: string, dir: "up" | "down", session?: string) => {
    const drop = keyboardDrop(store.forDay(new Date()), id, dir, today);
    return drop && moveBy(store, id, drop, session);
  };
  const abcd = () => [task(A, "1", "A"), task(B, "2", "B"), task(C, "3", "C"), task(D, "4", "D")];

  it("shows the move at once with the rank the core computes, then the core's result", async () => {
    // AC-17
    const { core, handlers } = fakeCore(abcd());
    const answer = deferred();
    const { store } = await startedStore([...core.tasks.values()], {
      ...handlers,
      async moveTask(req, ctx) {
        await answer.promise;
        return handlers.moveTask!(req, ctx);
      },
    });

    moveBy(store, C, { above: A, below: B });
    expect(order(store)).toEqual(["A", "C", "B", "D"]); // synchronously, before any answer
    const predicted = store.tasks.get(C)!.rank;

    answer.resolve();
    await vi.waitFor(() => expect(core.tasks.get(C)?.rank).toBe(predicted));
    await vi.waitFor(() => expect(core.revision).toBe(2n));
    expect(order(store)).toEqual(["A", "C", "B", "D"]);
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("predicts a carried-over task adopting the viewed day", async () => {
    const carried = { ...task(X, "9", "X"), day: toPbDate(addDays(new Date(), -1)) };
    const { core, handlers } = fakeCore([...abcd(), carried]);
    const { store } = await startedStore([...core.tasks.values()], handlers);

    expect(order(store)).toEqual(["X", "A", "B", "C", "D"]);
    moveBy(store, X, { above: A, below: B });
    expect(order(store)).toEqual(["A", "X", "B", "C", "D"]);
    expect(store.tasks.get(X)?.day).toEqual(today);
    await vi.waitFor(() => expect(core.tasks.get(X)?.day).toEqual(today));
    expect(core.tasks.get(X)?.rank).toBe(store.tasks.get(X)?.rank);
    store.stop();
  });

  it("rolls back a rejected move and sets the notice", async () => {
    // AC-17
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, handlers } = fakeCore(abcd());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    core.failNext = true;

    moveBy(store, D, { below: A });
    expect(order(store)).toEqual(["D", "A", "B", "C"]);
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(order(store)).toEqual(["A", "B", "C", "D"]);
    store.undo(); // the failed move left no step
    expect(order(store)).toEqual(["A", "B", "C", "D"]);
    vi.restoreAllMocks();
    store.stop();
  });

  it("places a move between the visible rows, keeping hidden rows together", async () => {
    // AC-18: the filter shows only A and D; Alt+Up on D.
    const { core, handlers } = fakeCore(abcd());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const visible = store.forDay(new Date()).filter((t) => t.id === A || t.id === D);
    const drop = keyboardDrop(visible, D, "up", today)!;
    moveBy(store, D, drop);
    expect(order(store)).toEqual(["D", "A", "B", "C"]);
    await vi.waitFor(() => expect(core.revision).toBe(2n));
    expect(order(store)).toEqual(["D", "A", "B", "C"]);

    // AC-18: hidden completed H between A and B; Alt+Up on B.
    const done = {
      ...task(H, "15", "H"),
      phase: Phase.DONE,
      completedAt: timestampFromDate(new Date()),
    };
    const other = fakeCore([task(A, "1", "A"), done, task(B, "2", "B")]);
    const second = await startedStore([...other.core.tasks.values()], other.handlers);
    expect(ids(second.store.forDay(new Date()))).toEqual(["A", "B"]);
    step(second.store, B, "up");
    expect(ids(second.store.forDay(new Date()))).toEqual(["B", "A"]);
    second.store.showCompleted = true;
    expect(ids(second.store.forDay(new Date()))).toEqual(["B", "A", "H"]);
    await vi.waitFor(() =>
      expect(other.core.tasks.get(B)?.rank).toBe(second.store.tasks.get(B)?.rank),
    );
    localStorage.clear();
    store.stop();
    second.store.stop();
  });

  it("makes one undo step of a keyboard run, and a separate one of a drag", async () => {
    // AC-16
    const { core, handlers } = fakeCore(abcd());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    step(store, A, "down", "run");
    step(store, A, "down", "run");
    step(store, A, "down", "run");
    expect(order(store)).toEqual(["B", "C", "D", "A"]);
    store.undo();
    expect(order(store)).toEqual(["A", "B", "C", "D"]);
    await vi.waitFor(() => expect(core.revision).toBe(5n)); // 3 moves, undo
    expect(core.undo).toHaveLength(0);
    await vi.waitFor(() => expect(order(store)).toEqual(["A", "B", "C", "D"]));

    // A drag (no session), then a keyboard move: undo reverts the keyboard move only.
    moveBy(store, C, { below: A });
    step(store, B, "up", "run2");
    expect(order(store)).toEqual(["C", "B", "A", "D"]);
    store.undo();
    expect(order(store)).toEqual(["C", "A", "B", "D"]);
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    await vi.waitFor(() => expect(core.tasks.get(B)?.rank).toBe(store.tasks.get(B)?.rank));
    store.stop();
  });

  it("keeps an edit and a move with the same session two steps", async () => {
    const { core, handlers } = fakeCore(abcd());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.update(A, { notes: "n" }, "s");
    step(store, A, "down", "s");
    store.undo();
    expect(order(store)).toEqual(["A", "B", "C", "D"]);
    expect(store.tasks.get(A)?.notes).toBe("n");
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    expect(core.tasks.get(A)?.notes).toBe("n");
    store.stop();
  });

  it("moves within a carried-over block against the earlier day's full order", async () => {
    // AC-6: X1, X2, Y (completed on its own day, not in today's view), X3, all yesterday.
    const yesterday = toPbDate(addDays(new Date(), -1));
    const old = (id: string, rank: string, title: string) => ({
      ...task(id, rank, title),
      day: yesterday,
    });
    const y = {
      ...old(H, "3", "Y"),
      phase: Phase.DONE,
      completedAt: timestampFromDate(addDays(new Date(), -1)),
    };
    const { core, handlers } = fakeCore([
      old(A, "1", "X1"),
      old(B, "2", "X2"),
      y,
      old(C, "4", "X3"),
    ]);
    const sent: [string, string][] = [];
    const { store } = await startedStore([...core.tasks.values()], {
      ...handlers,
      moveTask: (req, ctx) => {
        sent.push([req.afterTaskId, req.beforeTaskId]);
        return handlers.moveTask!(req, ctx);
      },
    });
    expect(ids(store.dayOrder(new Date()))).toEqual(["X1", "X2", "X3"]);
    expect(ids(store.dayTasks(yesterday))).toEqual(["X1", "X2", "Y", "X3"]);

    step(store, A, "down");
    expect(ids(store.dayTasks(yesterday))).toEqual(["X2", "X1", "Y", "X3"]);
    step(store, A, "down");
    expect(ids(store.dayTasks(yesterday))).toEqual(["X2", "Y", "X3", "X1"]);
    await vi.waitFor(() => expect(sent).toHaveLength(2));
    expect(sent).toEqual([
      [B, H],
      [C, ""],
    ]);
    await vi.waitFor(() => expect(core.tasks.get(A)?.rank).toBe(store.tasks.get(A)?.rank));
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("sets the notice instead of moving between tied neighbours", async () => {
    const tied = [task(A, "1", "A"), task(B, "1", "B"), task(C, "3", "C")];
    const calls: string[] = [];
    const { store } = await startedStore(tied, {
      moveTask: (req) => {
        calls.push(req.taskId);
        return { revision: 2n };
      },
    });
    const target = planMove(store.dayOrder(new Date()), C, { above: A, below: B }, today, (d) =>
      store.dayTasks(d),
    );
    expect(target).not.toBeNull();

    store.move(C, target!);
    expect(store.notice?.text).toBe(ROLLBACK_NOTICE);
    expect(order(store)).toEqual(["A", "B", "C"]);
    await new Promise((r) => setTimeout(r));
    expect(calls).toEqual([]); // nothing was sent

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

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
import { timestampFromDate, type Timestamp } from "@bufbuild/protobuf/wkt";
import {
  Code,
  ConnectError,
  createClient,
  createRouterTransport,
  type ServiceImpl,
} from "@connectrpc/connect";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  LinkKind,
  LinkRole,
  Phase,
  PlannerService,
  Priority,
  SeriesSchema,
  TaskLinkSchema,
  TaskSchema,
  WatchChangesResponseSchema,
  type GetSnapshotRequest,
  type SearchLinkCandidatesRequest,
  type Series,
  type Task,
} from "../../gen/dayplan/v1/planner_pb";
import { addDays, dayKey, toPbDate } from "../day";
import { keyboardDrop, planMove, type Drop } from "../order";
import { DayOfWeek } from "../../gen/google/type/dayofweek_pb";
import { rankBetween } from "../rank";
import { cadenceText, ruleFromProto, ruleToProto } from "../recurrence";
import { statusInfo } from "../status";
import { isBlockedStatus, ROLLBACK_NOTICE, TaskStore } from "./tasks.svelte";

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

describe("TaskStore.coverRange", () => {
  it("loads only the days of a span that aren't loaded yet", async () => {
    const requests: GetSnapshotRequest[] = [];
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        getSnapshot(req) {
          requests.push(req);
          return { tasks: [], revision: 1n };
        },
        watchChanges: (_req, ctx) => eventQueue().stream(ctx.signal),
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    store.coverRange(addDays(new Date(), -100), addDays(new Date(), 100)); // not started: ignored
    await store.start();
    const at = (n: number) => toPbDate(addDays(new Date(), n));
    const slices = () => requests.slice(1).map((r) => [dayKey(r.from), dayKey(r.to)]);

    store.coverRange(addDays(new Date(), -7), addDays(new Date(), 7)); // inside the range
    store.coverRange(addDays(new Date(), -50), addDays(new Date(), 10)); // earlier days only
    await vi.waitFor(() => expect(requests).toHaveLength(2));
    store.coverRange(addDays(new Date(), -45), addDays(new Date(), 50)); // later days only
    await vi.waitFor(() => expect(requests).toHaveLength(3));
    store.coverRange(addDays(new Date(), -60), addDays(new Date(), 60)); // both sides
    await vi.waitFor(() => expect(requests).toHaveLength(5));
    store.coverRange(addDays(new Date(), -60), addDays(new Date(), 60)); // already loaded
    await new Promise((r) => setTimeout(r, 10));

    expect(slices()).toEqual([
      [dayKey(at(-50)), dayKey(at(-43))],
      [dayKey(at(43)), dayKey(at(50))],
      [dayKey(at(51)), dayKey(at(60))],
      [dayKey(at(-60)), dayKey(at(-51))],
    ]);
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

  it("notify shows a distinct notice each time, so a repeat restarts", () => {
    const store = new TaskStore(
      createClient(
        PlannerService,
        createRouterTransport(() => {}),
      ),
    );
    store.notify("Theme: System");
    const first = store.notice!;
    store.notify("Theme: System");
    expect(store.notice!.text).toBe("Theme: System");
    expect(store.notice!.id).not.toBe(first.id);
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

/** A task's state before and after a step of the fake core. */
type FakeChange = { id: string; before?: Task; after?: Task };

/** A link of the fake core, as domain.Link: `prereq` blocks (or is depended on by) `dependent`. */
type FakeLink = { prereq: string; dependent: string; kind: LinkKind };

/**
 * The kind of a fake core step (internal/core stepKind): only "update", "priority" and "move"
 * merge.
 */
type FakeKind = "other" | "update" | "priority" | "move";

/** One step of the fake core's undo history: the tasks, link pairs and reminders it changed. */
type FakeStep = {
  tasks: FakeChange[];
  links: { pair: string; before?: FakeLink; after?: FakeLink }[];
  reminders?: { id: string; before?: Timestamp; after?: Timestamp }[];
  kind: FakeKind;
  session?: string;
};

/** The key of the unordered pair of tasks `a` and `b`: one link at most per pair. */
const pairOf = (a: string, b: string) => (a < b ? `${a}|${b}` : `${b}|${a}`);

/**
 * A fake core with an undo history, following internal/core: each command is one step, a step
 * merges into the newest one as history.merges says (same kind and task, nothing to redo, not
 * sealed; updates or moves in the same session, any run of priority changes) as the union of
 * both (each task and link from its oldest before to its newest after), a new step clears redo
 * and the seal, a successful undo or redo seals, and an empty undo or redo, completing a done task,
 * setting the priority a task has or a move to where the task is keeps the revision. Moves place
 * the task with domain.RankBetween of its neighbours under the target parent. `failNext` fails
 * the next undo, redo, priority or phase change or move. Links are kept by pair like the core's: a link is
 * live while both its tasks are, tasks are read with their live links and blocked state, a
 * BLOCKED_BY link that would close a cycle fails with FailedPrecondition, and a link step changes
 * both its tasks and their linked neighbours. Subtasks follow ADR 0019: each command's step is
 * widened with its cascade (Service.tree: completing a parent closes its open subtasks, reopening
 * it reopens those, reopening a subtask reopens a done parent, deleting a parent deletes its
 * subtasks, a parent's day carries them), answers carry `upserted`/`removedIds`, nesting under a
 * done parent fails with FailedPrecondition, SetCollapsed records nothing and undo and redo keep
 * the current collapsed state. Reminders are kept by task beside the tasks, like the core's: a task
 * reads with its reminder while it is unfinished, a reminder step holds only reminders (never
 * merging), and setting a reminder on a completed task fails with FailedPrecondition. Statuses
 * follow domain.Task's transitions: completing records the phase it leaves (reopenPhase) and keeps
 * the status note, reopening (UncompleteTask and the cascades) restores both, an explicit status
 * (SetPhase, StartTask, StopTask) clears the note, SetPhase's note and SetStatusNote set it
 * trimmed (the phase and note a task has are a no-op), and a Blocked task reads as blocked.
 */
function fakeCore(initial: Task[]) {
  const tasks = new Map(initial.map((t) => [t.id, t]));
  const links = new Map<string, FakeLink>();
  const reminders = new Map<string, Timestamp>();
  const core = {
    tasks,
    links,
    reminders,
    revision: 1n,
    failNext: false,
    sealed: false,
    undo: [] as FakeStep[],
    redo: [] as FakeStep[],
    /** Adds a link outside any command (the starting state). */
    link(dependent: string, prereq: string, kind: LinkKind) {
      links.set(pairOf(dependent, prereq), { prereq, dependent, kind });
    },
    /** Sets task `id`'s reminder outside this client's history (another client); its event. */
    remind(id: string, at: Date): WatchEvent {
      reminders.set(id, timestampFromDate(at));
      return { revision: ++core.revision, upserted: [read(id)!] };
    },
    /** The live tasks as reads return them, with their links, blocked state and reminder. */
    read: () => [...tasks.keys()].map((id) => read(id)!),
    /**
     * Merges task `t` from another replica, like ApplyRemote: drops every undo and redo step
     * holding it, then every step sharing a task with a dropped one (histories.drop), sealing
     * when it dropped any; its event, with the sync origin.
     */
    merge(t: Task): WatchEvent {
      tasks.set(t.id, t);
      const ids = new Set([t.id]);
      let dropped = false;
      for (let again = true; again;) {
        again = false;
        for (const stack of [core.undo, core.redo]) {
          for (let i = stack.length - 1; i >= 0; i--) {
            if (!stack[i].tasks.some((c) => ids.has(c.id))) continue;
            for (const c of stack[i].tasks) ids.add(c.id);
            stack.splice(i, 1);
            again = dropped = true;
          }
        }
      }
      if (dropped) core.sealed = true;
      return { revision: ++core.revision, originClientId: "sync:r2", upserted: [read(t.id)!] };
    },
  };
  const fail = () => {
    if (!core.failNext) return;
    core.failNext = false;
    throw new ConnectError("disk full", Code.Internal);
  };
  const read = (id: string): Task | undefined => {
    const t = tasks.get(id);
    if (!t) return undefined;
    const own = [];
    for (const l of links.values()) {
      const other = l.dependent === id ? l.prereq : l.prereq === id ? l.dependent : undefined;
      if (!other || !tasks.has(other)) continue;
      const hard = l.kind === LinkKind.BLOCKED_BY;
      const role =
        l.dependent === id
          ? hard
            ? LinkRole.BLOCKED_BY
            : LinkRole.DEPENDS_ON
          : hard
            ? LinkRole.BLOCKS
            : LinkRole.NEEDED_BY;
      own.push(create(TaskLinkSchema, { taskId: other, role }));
    }
    own.sort((a, b) => a.role - b.role || (a.taskId < b.taskId ? -1 : 1));
    const blocked =
      t.phase === Phase.BLOCKED ||
      own.some((l) => l.role === LinkRole.BLOCKED_BY && tasks.get(l.taskId)!.phase !== Phase.DONE);
    const remindAt = t.phase === Phase.DONE ? undefined : reminders.get(id);
    return { ...t, links: own, blocked, remindAt };
  };
  /** The live tasks among `ids` and their linked neighbours, as reads return them. */
  const affected = (ids: string[]) => {
    const out = new Set(ids);
    for (const l of links.values()) {
      if (ids.includes(l.prereq) || ids.includes(l.dependent)) {
        out.add(l.prereq).add(l.dependent);
      }
    }
    return [...out].flatMap((id) => read(id) ?? []);
  };
  /** Whether `to` is reachable from `from` over live BLOCKED_BY links, skipping pair `skip`. */
  const reaches = (from: string, to: string, skip: string) => {
    const seen = new Set<string>();
    const stack = [from];
    while (stack.length) {
      const id = stack.pop()!;
      if (id === to) return true;
      if (seen.has(id)) continue;
      seen.add(id);
      for (const [pair, l] of links) {
        const live = tasks.has(l.prereq) && tasks.has(l.dependent);
        if (pair !== skip && live && l.kind === LinkKind.BLOCKED_BY && l.prereq === id) {
          stack.push(l.dependent);
        }
      }
    }
    return false;
  };
  /** Applies one end of a step; `keepView` keeps each live task's collapsed (undo and redo). */
  const apply = (step: FakeStep, state: "before" | "after", keepView = false) => {
    for (const t of step.tasks) {
      let v = t[state];
      const cur = tasks.get(t.id);
      if (v && cur && keepView) v = { ...v, collapsed: cur.collapsed };
      if (v) tasks.set(t.id, v);
      else tasks.delete(t.id);
    }
    for (const l of step.links) {
      const v = l[state];
      if (v) links.set(l.pair, v);
      else links.delete(l.pair);
    }
    for (const r of step.reminders ?? []) {
      const v = r[state];
      if (v) reminders.set(r.id, v);
      else reminders.delete(r.id);
    }
  };
  /** The subtasks of `parent`. */
  const children = (parent: string) => [...tasks.values()].filter((t) => t.parentId === parent);
  /**
   * The direct change of task `id` to `after` widened with its cascade (core Service.tree), the
   * task's own change first.
   */
  const widen = (id: string, after: Task | undefined): FakeChange[] => {
    const before = tasks.get(id);
    const out: FakeChange[] = [{ id, before, after }];
    const done = (t?: Task) => t?.phase === Phase.DONE;
    if (before && !before.parentId) {
      for (const c of children(id)) {
        let t: Task | undefined = c;
        if (!after) t = undefined;
        else {
          if (dayKey(after.day) !== dayKey(c.day)) t = { ...t, day: after.day };
          if (!done(before) && done(after) && !done(c)) {
            t = { ...complete(t), completedWithParent: true };
          } else if (done(before) && !done(after) && c.completedWithParent) t = reopen(t);
        }
        if (t !== c) out.push({ id: c.id, before: c, after: t });
      }
    }
    const parent = after?.parentId ? tasks.get(after.parentId) : undefined;
    if (done(before) && after && !done(after) && parent && done(parent)) {
      out.push({ id: parent.id, before: parent, after: reopen(parent) });
    }
    return out;
  };
  /** domain.Task.Complete: done, the phase it leaves recorded (unless done), the note kept. */
  const complete = (t: Task): Task => ({
    ...t,
    phase: Phase.DONE,
    reopenPhase: t.phase === Phase.DONE ? t.reopenPhase : t.phase,
    completedWithParent: false,
  });
  /** domain.Task.Reopen: the recorded phase (To do when none), the note kept. */
  const reopen = (t: Task): Task => ({
    ...t,
    phase: t.reopenPhase || Phase.TODO,
    reopenPhase: Phase.UNSPECIFIED,
    completedWithParent: false,
  });
  /** domain.Task.WithPhase: Done completes; any other phase reopens and clears the note. */
  const explicit = (t: Task, phase: Phase): Task =>
    phase === Phase.DONE
      ? complete(t)
      : {
          ...t,
          phase,
          statusNote: "",
          reopenPhase: Phase.UNSPECIFIED,
          completedWithParent: false,
        };
  /** The task a step changes, for merging: its first task ("" for a link step). */
  const taskOf = (s: FakeStep) => s.tasks[0]?.id ?? "";
  const merges = (top: FakeStep, s: FakeStep) => {
    if (core.sealed || core.redo.length || top.kind !== s.kind || taskOf(top) !== taskOf(s)) {
      return false;
    }
    if (s.kind === "update" || s.kind === "move") return !!s.session && top.session === s.session;
    return s.kind === "priority";
  };
  const record = (step: FakeStep) => {
    apply(step, "after");
    core.revision++;
    const top = core.undo.at(-1);
    const merge = !!top && merges(top, step);
    core.sealed = false;
    if (top && merge) {
      for (const t of step.tasks) {
        const known = top.tasks.find((k) => k.id === t.id);
        if (known) known.after = t.after;
        else top.tasks.push(t);
      }
      for (const l of step.links) {
        const known = top.links.find((k) => k.pair === l.pair);
        if (known) known.after = l.after;
        else top.links.push(l);
      }
      return;
    }
    core.redo = [];
    core.undo.push(step);
  };
  /** Records the step of task `id` changing to `after` and returns the command's answer. */
  const change = (id: string, after: Task | undefined, kind: FakeKind = "other", session = "") => {
    const changes = widen(id, after);
    record({ tasks: changes, links: [], kind, session });
    const ids = changes.map((c) => c.id);
    return { task: read(id), revision: core.revision, upserted: affected(ids) };
  };
  /** The answer of a command that changes nothing. */
  const same = (id: string) => ({ task: read(id), revision: core.revision });
  const precondition = (msg: string) => new ConnectError(msg, Code.FailedPrecondition);
  const relink = (a: string, b: string, after?: FakeLink) => {
    const pair = pairOf(a, b);
    const before = links.get(pair);
    if (!tasks.has(a) || !tasks.has(b)) throw new ConnectError("no task", Code.NotFound);
    const same = before?.prereq === after?.prereq && before?.kind === after?.kind;
    if (same) return { upserted: [], revision: core.revision };
    if (after?.kind === LinkKind.BLOCKED_BY && reaches(after.dependent, after.prereq, pair)) {
      throw new ConnectError("link would create a cycle", Code.FailedPrecondition);
    }
    record({ tasks: [], links: [{ pair, before, after }], kind: "other" });
    return { upserted: affected([a, b]), revision: core.revision };
  };
  const remind = (id: string, after: Timestamp | undefined) => {
    const before = reminders.get(id);
    if (before?.seconds === after?.seconds) return { task: read(id), revision: core.revision };
    record({ tasks: [], links: [], reminders: [{ id, before, after }], kind: "other" });
    return { task: read(id), revision: core.revision };
  };
  const move = (from: FakeStep[], to: FakeStep[], state: "before" | "after") => {
    fail();
    const s = from.pop();
    if (!s) return { revision: core.revision };
    to.push(s);
    apply(s, state, true);
    core.revision++;
    core.sealed = true;
    const ids = [
      ...s.tasks.map((t) => t.id),
      ...s.links.flatMap((l) => l.pair.split("|")),
      ...(s.reminders ?? []).map((r) => r.id),
    ];
    const removedIds = s.tasks.filter((t) => !t[state]).map((t) => t.id);
    return { upserted: affected(ids), removedIds, revision: core.revision };
  };
  const handlers: Partial<ServiceImpl<typeof PlannerService>> = {
    addTask: (req) => {
      const t = { ...task(req.taskId, "9", req.title), priority: req.priority };
      const parent = tasks.get(req.parentTaskId);
      if (req.parentTaskId && (!parent || parent.phase === Phase.DONE))
        throw precondition("parent");
      return change(t.id, parent ? { ...t, parentId: parent.id, day: parent.day } : t);
    },
    updateTask: (req) => {
      const t = { ...tasks.get(req.task!.id)! };
      const paths = req.updateMask?.paths ?? [];
      if (paths.includes("title")) t.title = req.task!.title;
      if (paths.includes("notes")) t.notes = req.task!.notes;
      return change(t.id, t, "update", req.editSession);
    },
    moveTask: (req) => {
      if (core.failNext) {
        core.failNext = false;
        throw new ConnectError("stale neighbour", Code.FailedPrecondition);
      }
      const t = tasks.get(req.taskId)!;
      const parentId = req.parentTaskId ?? t.parentId;
      const parent = tasks.get(parentId);
      if (parentId !== t.parentId && parent?.phase === Phase.DONE) throw precondition("done");
      const day = parent?.day ?? req.day ?? t.day;
      const sibs = [...tasks.values()]
        .filter((s) => s.id !== t.id && s.parentId === parentId && dayKey(s.day) === dayKey(day))
        .sort((p, q) => (p.rank < q.rank ? -1 : 1));
      const after = sibs.find((s) => s.id === req.afterTaskId);
      const before = sibs.find((s) => s.id === req.beforeTaskId);
      const next = sibs.find((s) => s.rank > t.rank);
      if (dayKey(day) === dayKey(t.day) && parentId === t.parentId && before === next)
        return same(t.id);
      const rank = rankBetween(after?.rank ?? "", before?.rank ?? "");
      const moved = { ...t, day, rank, parentId };
      if (parentId !== t.parentId) moved.completedWithParent = false;
      return change(t.id, moved, "move", req.moveSession);
    },
    completeTask: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.phase === Phase.DONE) return same(t.id);
      return change(t.id, complete(t));
    },
    uncompleteTask: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.phase !== Phase.DONE) return same(t.id);
      return change(t.id, reopen(t));
    },
    startTask: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.phase === Phase.DOING) return same(t.id);
      return change(t.id, explicit(t, Phase.DOING));
    },
    stopTask: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.phase !== Phase.DOING) return same(t.id);
      return change(t.id, explicit(t, Phase.TODO));
    },
    nestTask: (req) => {
      const t = tasks.get(req.taskId)!;
      const p = tasks.get(req.parentTaskId);
      if (!p || p.parentId || p.phase === Phase.DONE || t.parentId || children(t.id).length) {
        throw precondition("can't nest");
      }
      const last = children(p.id).reduce((r, c) => (c.rank > r ? c.rank : r), "");
      const nested = { ...t, parentId: p.id, day: p.day, rank: rankBetween(last, "") };
      record({
        tasks: [
          { id: t.id, before: t, after: { ...nested, completedWithParent: false } },
          ...(p.collapsed ? [{ id: p.id, before: p, after: { ...p, collapsed: false } }] : []),
        ],
        links: [],
        kind: "other",
      });
      const upserted = [read(t.id)!, ...(p.collapsed ? [read(p.id)!] : [])];
      return { task: read(t.id), revision: core.revision, upserted };
    },
    unnestTask: (req) => {
      const t = tasks.get(req.taskId)!;
      const p = tasks.get(t.parentId);
      if (!p) throw precondition("top-level");
      const next = [...tasks.values()]
        .filter((s) => !s.parentId && dayKey(s.day) === dayKey(p.day) && s.rank > p.rank)
        .reduce((r, s) => (!r || s.rank < r ? s.rank : r), "");
      const rank = rankBetween(p.rank, next);
      return change(t.id, { ...t, parentId: "", rank, completedWithParent: false });
    },
    setCollapsed: (req) => {
      const t = tasks.get(req.taskId)!;
      if (t.collapsed === req.collapsed) return same(t.id);
      tasks.set(t.id, { ...t, collapsed: !!req.collapsed });
      core.revision++; // no step, and the seal is kept
      return { task: read(t.id), revision: core.revision };
    },
    setPriority: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      if (t.priority === req.priority) return { task: read(t.id), revision: core.revision };
      return change(t.id, { ...t, priority: req.priority! }, "priority");
    },
    setPhase: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      const note = req.note?.trim();
      if (t.phase === req.phase && (note === undefined || note === t.statusNote)) {
        return same(t.id);
      }
      const next = t.phase === req.phase ? t : explicit(t, req.phase);
      return change(t.id, note === undefined ? next : { ...next, statusNote: note });
    },
    setStatusNote: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      const note = req.note!.trim();
      if (note === t.statusNote) return same(t.id);
      return change(t.id, { ...t, statusNote: note });
    },
    deleteTask: (req) => {
      const removedIds = widen(req.taskId, undefined).map((c) => c.id);
      return { revision: change(req.taskId, undefined).revision, removedIds };
    },
    setReminder: (req) => {
      fail();
      if (tasks.get(req.taskId)!.phase === Phase.DONE) {
        throw new ConnectError("task is completed", Code.FailedPrecondition);
      }
      return remind(req.taskId, req.remindAt);
    },
    clearReminder: (req) => remind(req.taskId, undefined),
    linkTasks: (req) =>
      relink(req.taskId, req.prerequisiteTaskId, {
        prereq: req.prerequisiteTaskId,
        dependent: req.taskId,
        kind: req.kind,
      }),
    unlinkTasks: (req) => relink(req.taskId, req.otherTaskId),
    undo: () => move(core.undo, core.redo, "before"),
    redo: () => move(core.redo, core.undo, "after"),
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

  it("keep a run's newest state when an earlier op of the run is answered", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const answer = deferred();
    let calls = 0;
    const { store } = await startedStore([...core.tasks.values()], {
      ...handlers,
      async setPriority(req, ctx) {
        if (++calls === 2) await answer.promise;
        return handlers.setPriority!(req, ctx);
      },
    });
    store.setPriority("a", Priority.LOW);
    store.setPriority("a", Priority.HIGH); // merged into the first step, answered later
    await vi.waitFor(() => expect(calls).toBe(2)); // the first one is answered
    store.undo();
    store.redo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.HIGH);
    answer.resolve();
    await vi.waitFor(() => expect(core.revision).toBe(5n)); // 2 sets, undo, redo
    expect(store.tasks.get("a")?.priority).toBe(Priority.HIGH);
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

describe("TaskStore undo after another device's changes (AC-12)", () => {
  /**
   * A store over a fake core; `caughtUp` streams the core's state at its revision, as the core's
   * own change events would have (the fake streams only what a test pushes), and `sync` streams a
   * change merged from another replica.
   */
  async function setup(
    initial: Task[],
    handlers?: (
      h: Partial<ServiceImpl<typeof PlannerService>>,
    ) => Partial<ServiceImpl<typeof PlannerService>>,
  ) {
    const fake = fakeCore(initial);
    const { core } = fake;
    const { store, events } = await startedStore(
      [...core.tasks.values()],
      handlers ? handlers(fake.handlers) : fake.handlers,
    );
    const caughtUp = async () => {
      events.push({ revision: core.revision, originClientId: "self", upserted: core.read() });
      await vi.waitFor(() => expect(store.revision).toBe(core.revision));
    };
    const sync = async (t: Task) => {
      events.push(core.merge(t));
      await vi.waitFor(() => expect(store.revision).toBe(core.revision));
    };
    return { store, core, events, caughtUp, sync };
  }

  it("drop the steps of the tasks a sync change lists, predicting the rest", async () => {
    const { store, core, caughtUp, sync } = await setup([task("a", "1"), task("b", "2")]);
    store.update("a", { title: "A" });
    store.update("b", { title: "B" });
    await vi.waitFor(() => expect(core.undo).toHaveLength(2));
    await caughtUp();

    await sync({ ...core.tasks.get("a")!, phase: Phase.DONE });
    expect(store.tasks.get("a")?.phase).toBe(Phase.DONE);
    expect(core.undo).toHaveLength(1);

    store.undo(); // b's rename: a's step is gone
    expect(store.tasks.get("b")?.title).toBe("b");
    expect(store.tasks.get("a")?.title).toBe("A");
    await vi.waitFor(() => expect(core.undo).toHaveLength(0));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    const before = summary(store.tasks);
    store.undo(); // nothing left: no flash of a's old title
    expect(summary(store.tasks)).toEqual(before);
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    expect(store.tasks.get("a")?.title).toBe("A");
    store.stop();
  });

  it("drop nothing for a change another client of this device made", async () => {
    const { store, core, events, caughtUp } = await setup([task("a", "1")]);
    store.update("a", { title: "A" });
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    await caughtUp();
    core.tasks.set("a", { ...core.tasks.get("a")!, notes: "theirs" });
    events.push({ revision: ++core.revision, originClientId: "other", upserted: core.read() });
    await vi.waitFor(() => expect(store.tasks.get("a")?.notes).toBe("theirs"));

    store.undo();
    expect(store.tasks.get("a")?.title).toBe("a"); // still predicted
    await vi.waitFor(() => expect(core.undo).toHaveLength(0));
    store.stop();
  });

  it("drop steps sharing a task with a dropped one, until none is left", async () => {
    const sub = { ...task("s", "1"), parentId: "p" };
    const { store, core, caughtUp, sync } = await setup([task("p", "1"), sub, task("c", "2")]);
    store.update("c", { title: "C" }); // unrelated: kept
    store.update("s", { title: "S" }); // shares s with the completion
    store.complete("p"); // holds p and its subtask s
    await vi.waitFor(() => expect(core.undo).toHaveLength(3));
    await caughtUp();

    await sync({ ...core.tasks.get("p")!, title: "theirs" });
    expect(core.undo).toHaveLength(1);

    store.undo(); // c's rename, the only step left
    expect(store.tasks.get("c")?.title).toBe("c");
    expect(store.tasks.get("s")?.title).toBe("S");
    expect(store.tasks.get("p")?.phase).toBe(Phase.DONE);
    await vi.waitFor(() => expect(core.undo).toHaveLength(0));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    const before = summary(store.tasks);
    store.undo();
    expect(summary(store.tasks)).toEqual(before);
    store.stop();
  });

  it("drop a redo step even while a command saved it to restore", async () => {
    const gate = deferred();
    const answered = deferred();
    const { store, core, caughtUp, sync } = await setup([task("a", "1"), task("b", "2")], (h) => ({
      ...h,
      // Completing a done task: the core records nothing and answers with the revision it has,
      // before the merge below, but the answer arrives after the merge's event.
      completeTask: async (req, ctx) => {
        const answer = await h.completeTask!(req, ctx);
        answered.resolve();
        await gate.promise;
        return answer;
      },
    }));
    store.update("a", { title: "A" });
    store.undo(); // a's rename is on the redo stack
    await vi.waitFor(() => expect(core.redo).toHaveLength(1));
    await caughtUp();
    core.tasks.set("b", { ...core.tasks.get("b")!, phase: Phase.DONE });
    store.complete("b"); // in flight: the mirror saved its redo stack
    await answered.promise;
    await sync({ ...core.tasks.get("a")!, notes: "theirs" });
    expect(core.redo).toHaveLength(0);
    gate.resolve(); // unchanged: the mirror restores what it saved, minus the dropped step
    // A marker sent after it (view state: never in the undo history): once the core has it, the
    // answer to the complete was handled.
    store.setCollapsed("b", true);
    await vi.waitFor(() => expect(core.tasks.get("b")?.collapsed).toBe(true));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));

    const before = summary(store.tasks);
    store.redo(); // nothing to redo: no flash of a's rename
    expect(summary(store.tasks)).toEqual(before);
    expect(store.tasks.get("a")?.title).toBe("a");
    store.stop();
  });

  it("drop the steps of a sync change older than the revision it has", async () => {
    const { store, core, events, caughtUp } = await setup([task("a", "1")]);
    store.update("a", { title: "A" });
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    const ev = core.merge({ ...core.tasks.get("a")!, notes: "theirs" });
    await caughtUp(); // the store is past the sync change before it arrives
    events.push(ev);
    // A marker change after it: once it shows, the sync change was handled.
    core.tasks.set("b", task("b", "2"));
    events.push({ revision: ++core.revision, originClientId: "other", upserted: core.read() });
    await vi.waitFor(() => expect(store.tasks.has("b")).toBe(true));

    const before = summary(store.tasks);
    store.undo(); // nothing: the rename was dropped
    expect(summary(store.tasks)).toEqual(before);
    expect(store.tasks.get("a")?.title).toBe("A");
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

describe("TaskStore reminders", () => {
  afterEach(() => vi.restoreAllMocks());

  const at = new Date(2099, 0, 5, 9, 30);
  const later = new Date(2099, 0, 6, 18, 0);

  it("show a set or cleared reminder at once and keep the core's", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore(core.read(), handlers);

    store.setReminder("a", at);
    expect(store.reminderOf("a")).toEqual(at); // before any answer
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(true));
    expect(store.reminderOf("a")).toEqual(at);

    store.clearReminder("a");
    expect(store.reminderOf("a")).toBeUndefined();
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(false));
    expect(store.reminderOf("a")).toBeUndefined();
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("roll back a reminder the core rejects, with a notice", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore(core.read(), handlers);
    store.setReminder("a", at);
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(true));

    core.failNext = true;
    store.setReminder("a", later);
    expect(store.reminderOf("a")).toEqual(later);
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(store.reminderOf("a")).toEqual(at);
    store.stop();
  });

  it("hide a completed task's reminder and show it again when it is reopened", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore(core.read(), handlers);
    store.setReminder("a", at);

    store.complete("a");
    expect(store.reminderOf("a")).toBeUndefined(); // predicted
    await vi.waitFor(() => expect(core.tasks.get("a")?.phase).toBe(Phase.DONE));
    await vi.waitFor(() => expect(store.tasks.get("a")?.remindAt).toBeUndefined()); // the core's
    expect(store.reminderOf("a")).toBeUndefined();

    store.undo();
    await vi.waitFor(() => expect(store.reminderOf("a")).toEqual(at));
    store.stop();
  });

  it("predict no change for a done task or the same time", async () => {
    const answer = deferred<{ task: Task; revision: bigint }>();
    const done = { ...task("d", "1"), phase: Phase.DONE };
    const a = { ...task("a", "2"), remindAt: timestampFromDate(at) };
    const { store } = await startedStore([done, a], { setReminder: () => answer.promise });

    const before = store.tasks;
    store.setReminder("d", at);
    store.setReminder("a", at);
    expect(store.tasks).toBe(before);
    answer.resolve({ task: a, revision: 1n });
    store.stop();
  });

  it("undo and redo a reminder step by its reminder alone", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store, events } = await startedStore(core.read(), handlers);
    store.setReminder("a", at);
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(true));
    // Another client renames the task: the reminder step doesn't hold the title.
    core.tasks.set("a", task("a", "1", "theirs"));
    events.push({ revision: ++core.revision, upserted: [core.read()[0]] });
    await vi.waitFor(() => expect(store.tasks.get("a")?.title).toBe("theirs"));

    store.undo();
    expect(store.reminderOf("a")).toBeUndefined();
    expect(store.tasks.get("a")?.title).toBe("theirs");
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(false));

    store.redo();
    expect(store.reminderOf("a")).toEqual(at);
    expect(store.tasks.get("a")?.title).toBe("theirs");
    await vi.waitFor(() => expect(core.reminders.has("a")).toBe(true));
    await vi.waitFor(() => expect(store.reminderOf("a")).toEqual(at));
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("keep the current reminder when undoing or redoing another step", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store, events } = await startedStore(core.read(), handlers);
    store.setPriority("a", Priority.HIGH);
    await vi.waitFor(() => expect(core.tasks.get("a")?.priority).toBe(Priority.HIGH));
    // Another client (e.g. a snooze) sets a reminder: not in this client's history.
    events.push(core.remind("a", at));
    await vi.waitFor(() => expect(store.reminderOf("a")).toEqual(at));

    store.undo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.UNSPECIFIED);
    expect(store.reminderOf("a")).toEqual(at); // not restored from the step
    store.redo();
    expect(store.tasks.get("a")?.priority).toBe(Priority.HIGH);
    expect(store.reminderOf("a")).toEqual(at);
    await vi.waitFor(() => expect(core.redo).toHaveLength(0));
    await vi.waitFor(() => expect(summary(store.tasks)).toEqual(summary(core.tasks)));
    expect(store.reminderOf("a")).toEqual(at);
    store.stop();
  });
});

describe("TaskStore.setPhase", () => {
  afterEach(() => vi.restoreAllMocks());

  it("shows at once and rolls back with a notice when the core fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, handlers } = fakeCore([{ ...task("a", "1"), phase: Phase.DOING }]);
    const answer = deferred();
    const { store } = await startedStore([...core.tasks.values()], {
      ...handlers,
      async setPhase(req, ctx) {
        await answer.promise;
        return handlers.setPhase!(req, ctx);
      },
    });

    core.failNext = true;
    store.setPhase("a", Phase.WAITING_FOR_FEEDBACK);
    expect(store.tasks.get("a")?.phase).toBe(Phase.WAITING_FOR_FEEDBACK); // before any answer

    answer.resolve();
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(store.tasks.get("a")?.phase).toBe(Phase.DOING);
    store.stop();
  });

  it("completes and reopens like the core, and lands on the core's answer", async () => {
    const { core, handlers } = fakeCore([task("a", "1")]);
    const { store } = await startedStore([...core.tasks.values()], handlers);

    store.setPhase("a", Phase.DONE);
    expect(store.tasks.get("a")?.completedAt).toBeDefined();
    store.setPhase("a", Phase.NEEDS_FOLLOW_UP);
    expect(store.tasks.get("a")?.phase).toBe(Phase.NEEDS_FOLLOW_UP);
    expect(store.tasks.get("a")?.completedAt).toBeUndefined();
    await vi.waitFor(() => expect(core.tasks.get("a")?.phase).toBe(Phase.NEEDS_FOLLOW_UP));
    await vi.waitFor(() => expect(store.tasks.get("a")).toEqual(core.read()[0]));
    store.stop();
  });

  it("predicts no change when the task already has that phase", async () => {
    const answer = deferred<{ task: Task; revision: bigint }>();
    const a = { ...task("a", "1"), phase: Phase.WAITING_FOR_REVIEW };
    const { store } = await startedStore([a], { setPhase: () => answer.promise });

    const before = store.tasks.get("a");
    store.setPhase("a", Phase.WAITING_FOR_REVIEW);
    expect(store.tasks.get("a")).toBe(before);
    answer.resolve({ task: a, revision: 1n });
    store.stop();
  });

  it("makes each change its own undo step", async () => {
    const { core, handlers } = fakeCore([{ ...task("a", "1"), phase: Phase.TODO }]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    store.setPhase("a", Phase.WAITING_FOR_FEEDBACK);
    store.setPhase("a", Phase.WAITING_FOR_REVIEW);
    store.undo();
    expect(store.tasks.get("a")?.phase).toBe(Phase.WAITING_FOR_FEEDBACK);
    await vi.waitFor(() => expect(core.revision).toBe(4n)); // 2 sets, undo
    expect(core.undo).toHaveLength(1);
    store.undo();
    expect(store.tasks.get("a")?.phase).toBe(Phase.TODO);
    await vi.waitFor(() => expect(core.tasks.get("a")?.phase).toBe(Phase.TODO));
    store.stop();
  });
});

describe("TaskStore status notes", () => {
  afterEach(() => vi.restoreAllMocks());
  const status = (t?: Task) => t && `${statusInfo(t.phase).key}:${t.statusNote}`;

  it("set a status with its note in one step, and undo and redo it exactly", async () => {
    const init = { ...task("a", "1"), phase: Phase.WAITING_FOR_REVIEW, statusNote: "Ana's review" };
    const { core, handlers } = fakeCore([init]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const matchesCore = () =>
      vi.waitFor(() => expect(status(store.tasks.get("a"))).toBe(status(core.tasks.get("a"))));

    store.setPhase("a", Phase.BLOCKED, "  Legal sign-off ");
    expect(status(store.tasks.get("a"))).toBe("blocked:Legal sign-off"); // at once, trimmed
    await matchesCore();
    expect(core.undo).toHaveLength(1);

    store.undo();
    expect(status(store.tasks.get("a"))).toBe("review:Ana's review");
    await matchesCore();
    store.redo();
    expect(status(store.tasks.get("a"))).toBe("blocked:Legal sign-off");
    await matchesCore();
    store.stop();
  });

  it("change the status and clear the note in one step, and complete keeping it", async () => {
    const init = { ...task("a", "1"), phase: Phase.BLOCKED, statusNote: "Legal sign-off" };
    const { core, handlers } = fakeCore([init]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const matchesCore = () =>
      vi.waitFor(() => expect(store.tasks.get("a")).toEqual(core.read()[0]));

    store.startTask("a");
    expect(status(store.tasks.get("a"))).toBe("doing:");
    await matchesCore();
    store.undo();
    expect(status(store.tasks.get("a"))).toBe("blocked:Legal sign-off");
    await matchesCore();

    store.complete("a");
    expect(status(store.tasks.get("a"))).toBe("done:Legal sign-off");
    expect(store.tasks.get("a")?.reopenPhase).toBe(Phase.BLOCKED);
    await matchesCore();
    store.uncomplete("a");
    expect(status(store.tasks.get("a"))).toBe("blocked:Legal sign-off");
    expect(store.tasks.get("a")?.reopenPhase).toBe(Phase.UNSPECIFIED);
    await matchesCore();
    store.stop();
  });

  it("an explicit status on a done task clears the note, and the same status edits only it", async () => {
    const init = { ...task("a", "1"), phase: Phase.TODO, statusNote: "n" };
    const { core, handlers } = fakeCore([init]);
    const { store } = await startedStore([...core.tasks.values()], handlers);
    const matchesCore = () =>
      vi.waitFor(() => expect(store.tasks.get("a")).toEqual(core.read()[0]));

    store.complete("a");
    store.setPhase("a", Phase.DONE, "Shipped");
    expect(status(store.tasks.get("a"))).toBe("done:Shipped");
    await matchesCore();
    store.setPhase("a", Phase.WAITING_FOR_FEEDBACK);
    expect(status(store.tasks.get("a"))).toBe("feedback:");
    await matchesCore();
    expect(core.undo).toHaveLength(3);
    store.stop();
  });

  it("set the note alone, one step each, and predict no change for the note it has", async () => {
    const init = { ...task("a", "1"), phase: Phase.DONE, statusNote: "" };
    const { core, handlers } = fakeCore([init]);
    const { store } = await startedStore([...core.tasks.values()], handlers);

    store.setStatusNote("a", " First ");
    store.setStatusNote("a", "Second");
    expect(status(store.tasks.get("a"))).toBe("done:Second");
    const before = store.tasks.get("a");
    store.setStatusNote("a", "Second ");
    expect(store.tasks.get("a")).toEqual(before);
    await vi.waitFor(() => expect(core.tasks.get("a")?.statusNote).toBe("Second"));
    await vi.waitFor(() => expect(core.revision).toBe(3n)); // two notes; the same one is a no-op
    expect(core.undo).toHaveLength(2);

    store.undo();
    expect(status(store.tasks.get("a"))).toBe("done:First");
    store.setStatusNote("a", "");
    expect(status(store.tasks.get("a"))).toBe("done:");
    await vi.waitFor(() => expect(core.tasks.get("a")?.statusNote).toBe(""));
    store.stop();
  });

  it("shows a note at once and rolls back with a notice when the core fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const init = { ...task("a", "1"), phase: Phase.DOING };
    const { core, handlers } = fakeCore([init]);
    const { store } = await startedStore([...core.tasks.values()], handlers);

    core.failNext = true;
    store.setStatusNote("a", "Ana");
    expect(status(store.tasks.get("a"))).toBe("doing:Ana");
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(status(store.tasks.get("a"))).toBe("doing:");

    core.failNext = true;
    store.setPhase("a", Phase.BLOCKED, "Legal");
    expect(status(store.tasks.get("a"))).toBe("blocked:Legal");
    await vi.waitFor(() => expect(status(store.tasks.get("a"))).toBe("doing:"));
    expect(core.undo).toHaveLength(0);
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
    const target = planMove(
      store.dayOrder(new Date()),
      id,
      drop,
      today,
      (d) => store.dayTasks(d),
      (p) => store.childrenOf(p),
    );
    if (target) store.move(id, target, session);
    return target;
  };
  /** One Alt+Arrow step over the visible rows. */
  const step = (store: TaskStore, id: string, dir: "up" | "down", session?: string) => {
    const drop = keyboardDrop(store.rows(today, new Set(), today, ""), id, dir, today);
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
    const visible = store
      .rows(today, new Set(), today, "")
      .filter((r) => r.task.id !== B && r.task.id !== C);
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
    const target = planMove(
      store.dayOrder(new Date()),
      C,
      { above: A, below: B },
      today,
      (d) => store.dayTasks(d),
      (p) => store.childrenOf(p),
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

describe("TaskStore subtasks", () => {
  afterEach(() => vi.restoreAllMocks());
  const tomorrow = toPbDate(addDays(new Date(), 1));
  const sub = (id: string, parent: string, rank: string, title = id) => ({
    ...task(id, rank, title),
    parentId: parent,
  });
  const done = (t: Task, completedWithParent = false): Task => ({
    ...t,
    phase: Phase.DONE,
    completedAt: timestampFromDate(new Date()),
    completedWithParent,
  });
  /** P with S1 (open) and S2 (done), and T, as internal/core treeSeed. */
  const seed = () => [
    task("p", "1", "P"),
    sub("s1", "p", "1", "S1"),
    done(sub("s2", "p", "2", "S2")),
    task("t", "2", "T"),
  ];
  /** seed with P done: S1 closed by P's completion, S2 done before it (doneTreeSeed). */
  const doneSeed = () =>
    seed().map((t) => (t.id === "p" ? done(t) : t.id === "s1" ? done(t, true) : t));
  /** Each task as `id parent/phase/day`, sorted by ID: the tree the user sees, without ranks. */
  const tree = (tasks: Map<string, Task>) =>
    [...tasks.values()]
      .sort((a, b) => (a.id < b.id ? -1 : 1))
      .map((t) => {
        const phase = statusInfo(t.phase).key;
        const flags = (t.completedWithParent ? "+with" : "") + (t.collapsed ? " collapsed" : "");
        return `${t.id} ${t.parentId}/${phase}${flags}/${dayKey(t.day)}`;
      });
  const titles = (tasks: Task[]) => tasks.map((t) => t.title);
  /** A started store over a fake core holding `initial`, with requests recorded per RPC. */
  async function setup(initial: Task[]) {
    const fake = fakeCore(initial);
    const sent: Record<string, unknown[]> = {};
    const handlers = Object.fromEntries(
      Object.entries(fake.handlers).map(([name, h]) => [
        name,
        (req: unknown, ctx: unknown) => {
          (sent[name] ??= []).push(req);
          return (h as (req: unknown, ctx: unknown) => unknown)(req, ctx);
        },
      ]),
    ) as typeof fake.handlers;
    const { store } = await startedStore([...fake.core.tasks.values()], handlers);
    const matchesCore = () =>
      vi.waitFor(() => expect(tree(store.tasks)).toEqual(tree(fake.core.tasks)));
    return { store, core: fake.core, sent, matchesCore };
  }

  it("keeps subtasks out of the day order and lists them under their parent", async () => {
    const { store } = await setup(seed());
    expect(titles(store.dayOrder(new Date()))).toEqual(["P", "T"]);
    expect(titles(store.dayTasks(today))).toEqual(["P", "T"]);
    expect(titles(store.forDay(new Date()))).toEqual(["P", "T"]);
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "S2"]);
    expect(store.childrenOf("t")).toEqual([]);
    store.stop();
  });

  it("shows each parent's visible subtasks after it, following the view", async () => {
    const { store, matchesCore } = await setup(seed());
    const shown = () =>
      store
        .rows(today, new Set(), today, "")
        .map((r) => (r.depth ? `  ${r.task.title}` : r.task.title));
    expect(shown()).toEqual(["P", "  S1", "T"]);
    store.showCompleted = true;
    expect(shown()).toEqual(["P", "  S1", "  S2", "T"]);
    store.showCompleted = false;

    store.setCollapsed("p", true);
    expect(shown()).toEqual(["P", "T"]); // at once
    await matchesCore();
    store.setCollapsed("p", false);
    store.add("S3", new Date(), undefined, "p");
    expect(shown()).toEqual(["P", "  S1", "  S3", "T"]);
    await matchesCore();
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "S2", "S3"]);
    store.stop();
  });

  it("complete a parent with its open subtasks, and reopen what it closed, one step each", async () => {
    // TestTreeComplete: "complete a parent closes …", "reopen a parent reopens what it closed".
    const { store, matchesCore } = await setup(seed());
    const initial = tree(store.tasks);
    store.complete("p");
    const completed = [
      `p /done/${dayKey(today)}`,
      `s1 p/done+with/${dayKey(today)}`,
      `s2 p/done/${dayKey(today)}`,
      `t /todo/${dayKey(today)}`,
    ];
    expect(tree(store.tasks)).toEqual(completed); // at once
    await matchesCore();

    store.uncomplete("p");
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();

    store.undo();
    expect(tree(store.tasks)).toEqual(completed);
    await matchesCore();
    store.undo();
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();
    store.stop();
  });

  it("reopen a done parent with one of its subtasks, in the same step", async () => {
    // TestTreeComplete: "reopen a subtask reopens its parent only", "start a done parent …".
    const { store, matchesCore } = await setup(doneSeed());
    const initial = tree(store.tasks);
    store.uncomplete("s2");
    expect(tree(store.tasks)).toEqual([
      `p /todo/${dayKey(today)}`,
      `s1 p/done+with/${dayKey(today)}`,
      `s2 p/todo/${dayKey(today)}`,
      `t /todo/${dayKey(today)}`,
    ]);
    await matchesCore();
    store.undo();
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();

    store.startTask("p");
    expect(tree(store.tasks).slice(0, 3)).toEqual([
      `p /doing/${dayKey(today)}`,
      `s1 p/todo/${dayKey(today)}`,
      `s2 p/done/${dayKey(today)}`,
    ]);
    await matchesCore();
    store.stop();
  });

  it("set a parent to Done with a waiting subtask, and back, one step each", async () => {
    // TestTreeComplete: the SetPhase cases with waitingTreeSeed (S1 waiting for review).
    const waiting = seed().map((t) =>
      t.id === "s1" ? { ...t, phase: Phase.WAITING_FOR_REVIEW } : t,
    );
    const { store, matchesCore } = await setup(waiting);
    const initial = tree(store.tasks);
    store.setPhase("p", Phase.DONE);
    const completed = [
      `p /done/${dayKey(today)}`,
      `s1 p/done+with/${dayKey(today)}`,
      `s2 p/done/${dayKey(today)}`,
      `t /todo/${dayKey(today)}`,
    ];
    expect(tree(store.tasks)).toEqual(completed); // at once
    await matchesCore();

    // Leaving Done reopens what it closed: S1 gets its waiting status back (domain.Task.Reopen).
    store.setPhase("p", Phase.NEEDS_FOLLOW_UP);
    expect(tree(store.tasks)).toEqual([
      `p /followup/${dayKey(today)}`,
      `s1 p/review/${dayKey(today)}`,
      `s2 p/done/${dayKey(today)}`,
      `t /todo/${dayKey(today)}`,
    ]);
    await matchesCore();

    store.undo();
    expect(tree(store.tasks)).toEqual(completed);
    await matchesCore();
    store.undo();
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();
    store.stop();
  });

  it("delete a parent with its subtree at once, and undo brings it all back", async () => {
    // TestTreeDelete
    const { store, matchesCore } = await setup(seed());
    const initial = tree(store.tasks);
    store.remove("p");
    expect([...store.tasks.keys()]).toEqual(["t"]);
    await matchesCore();
    store.undo();
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();
    store.remove("s1");
    expect([...store.tasks.keys()].sort()).toEqual(["p", "s2", "t"]);
    await matchesCore();
    store.stop();
  });

  it("nest a task as the parent's last subtask, expanding it; undo keeps it expanded", async () => {
    const { store, core, sent, matchesCore } = await setup([
      { ...task("p", "1", "P"), collapsed: true },
      sub("s1", "p", "1", "S1"),
      { ...task("t", "2", "T"), day: tomorrow },
    ]);
    store.nest("t", "p");
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "T"]);
    expect(store.tasks.get("t")?.day).toEqual(today);
    expect(store.tasks.get("p")?.collapsed).toBe(false);
    await matchesCore();
    expect(sent.nestTask).toMatchObject([{ taskId: "t", parentTaskId: "p" }]);
    expect(store.tasks.get("t")?.rank).toBe(core.tasks.get("t")?.rank);

    store.undo();
    expect(store.tasks.get("t")?.parentId).toBe("");
    expect(store.tasks.get("t")?.day).toEqual(tomorrow);
    expect(store.tasks.get("p")?.collapsed).toBe(false); // the view state is kept
    await matchesCore();
    store.stop();
  });

  it("unnest a subtask right after its parent", async () => {
    const { store, core, matchesCore } = await setup(seed());
    store.unnest("s1");
    expect(titles(store.dayOrder(new Date()))).toEqual(["P", "S1", "T"]);
    expect(titles(store.childrenOf("p"))).toEqual(["S2"]);
    await matchesCore();
    expect(store.tasks.get("s1")?.rank).toBe(core.tasks.get("s1")?.rank);
    store.undo();
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "S2"]);
    await matchesCore();
    store.stop();
  });

  it("collapse at once without an undo step, a run's end or a lost redo", async () => {
    const { store, core, matchesCore } = await setup(seed());
    store.setPriority("p", Priority.LOW);
    store.setCollapsed("p", true);
    expect(store.tasks.get("p")?.collapsed).toBe(true);
    store.setPriority("p", Priority.HIGH); // still the same run
    store.undo();
    expect(store.tasks.get("p")?.priority).toBe(Priority.UNSPECIFIED);
    expect(store.tasks.get("p")?.collapsed).toBe(true); // undo keeps the view state
    await matchesCore();
    expect(core.undo).toHaveLength(0);

    store.setCollapsed("p", false);
    store.redo(); // collapsing cleared nothing to redo
    expect(store.tasks.get("p")?.priority).toBe(Priority.HIGH);
    expect(store.tasks.get("p")?.collapsed).toBe(false);
    await vi.waitFor(() => expect(core.undo).toHaveLength(1));
    await matchesCore();
    expect(store.tasks.get("p")?.priority).toBe(Priority.HIGH);
    store.stop();
  });

  it("add a subtask last, or after a sibling, on the parent's day", async () => {
    const { store, sent, matchesCore } = await setup([
      { ...task("p", "1", "P"), day: tomorrow },
      { ...sub("s1", "p", "1", "S1"), day: tomorrow },
      { ...sub("s2", "p", "2", "S2"), day: tomorrow },
    ]);
    const n = store.add("N", new Date(), undefined, "p");
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "S2", "N"]);
    expect(store.tasks.get(n)?.day).toEqual(tomorrow);
    const m = store.add("M", new Date(), "s1", "p");
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "M", "S2", "N"]);
    expect(titles(store.dayTasks(tomorrow))).toEqual(["P"]);
    await matchesCore();
    expect(sent.addTask).toMatchObject([
      { taskId: n, parentTaskId: "p", day: tomorrow },
      { taskId: m, parentTaskId: "p", afterTaskId: "s1" },
    ]);
    store.stop();
  });

  it("add with a priority predicts it and sends it in the one add", async () => {
    const { store, sent, matchesCore, core } = await setup(seed());
    const h = store.add("H", new Date(), undefined, undefined, Priority.HIGH);
    const s = store.add("S", new Date(), undefined, "p", Priority.LOW);
    const n = store.add("N");
    expect(store.tasks.get(h)?.priority).toBe(Priority.HIGH);
    expect(store.tasks.get(s)?.priority).toBe(Priority.LOW);
    expect(store.tasks.get(n)?.priority).toBe(Priority.UNSPECIFIED);
    await matchesCore();
    expect(sent.addTask).toMatchObject([
      { taskId: h, priority: Priority.HIGH },
      { taskId: s, parentTaskId: "p", priority: Priority.LOW },
      { taskId: n, priority: Priority.UNSPECIFIED },
    ]);
    expect(store.tasks.get(h)?.priority).toBe(Priority.HIGH);
    expect(core.undo).toHaveLength(3); // one step per add
    store.stop();
  });

  it("move with the parent only when it changes, carrying a parent's subtasks", async () => {
    const { store, sent, matchesCore } = await setup(seed());
    const get = (id: string) => store.tasks.get(id)!;
    // A reorder among siblings leaves the parent unset.
    store.move("s2", { day: today, before: get("s1"), rank: rankBetween("", "1"), parent: "p" });
    expect(titles(store.childrenOf("p"))).toEqual(["S2", "S1"]);
    // To the top level after T.
    store.move("s1", { day: today, after: get("t"), rank: rankBetween("2", ""), parent: "" });
    expect(titles(store.dayOrder(new Date()))).toEqual(["P", "T", "S1"]);
    expect(get("s1").parentId).toBe("");
    // The parent to tomorrow: its remaining subtask goes with it.
    store.move("p", { day: tomorrow, rank: "1", parent: "" });
    expect(get("s2").day).toEqual(tomorrow);
    expect(get("s1").day).toEqual(today);
    await matchesCore();
    expect(sent.moveTask?.map((r) => (r as { parentTaskId?: string }).parentTaskId)).toEqual([
      undefined,
      "",
      undefined,
    ]);

    store.undo();
    expect(get("p").day).toEqual(today);
    expect(get("s2").day).toEqual(today);
    await matchesCore();
    store.stop();
  });

  it("make one undo step of a parent's keyboard run that carries its subtasks", async () => {
    // TestTreeMoveRunIsOneStep: the union merge (ADR 0019 amends ADR 0013).
    const { store, core, matchesCore } = await setup([
      ...seed(),
      { ...task("u", "5", "U"), day: tomorrow },
    ]);
    const initial = tree(store.tasks);
    const onTomorrow = (id: string) => dayKey(store.tasks.get(id)?.day) === dayKey(tomorrow);

    // Within the day, then across: the second move is the first to carry the subtasks.
    store.move("p", { day: today, after: store.tasks.get("t"), rank: "3", parent: "" }, "run");
    store.move("p", { day: tomorrow, rank: "1", parent: "" }, "run");
    expect(onTomorrow("s1")).toBe(true);
    store.undo();
    expect(tree(store.tasks)).toEqual(initial); // at once, the subtasks too
    await matchesCore();
    expect(core.undo).toHaveLength(0);

    // Across, then within the new day: only the first move carries them.
    store.move("p", { day: tomorrow, rank: "1", parent: "" }, "run2");
    store.move("p", { day: tomorrow, after: store.tasks.get("u"), rank: "6", parent: "" }, "run2");
    const moved = tree(store.tasks);
    store.undo();
    expect(tree(store.tasks)).toEqual(initial);
    store.redo();
    expect(tree(store.tasks)).toEqual(moved);
    expect(onTomorrow("s2")).toBe(true);
    await matchesCore();
    expect(core.undo).toHaveLength(1);
    store.stop();
  });

  it("make one undo step of a subtask's Alt+arrow run among its siblings", async () => {
    // AC-29: the TaskList way (keyboardDrop over the rows, planMove with childrenOf).
    const { store, sent, core, matchesCore } = await setup([
      task("p", "1", "P"),
      sub("s1", "p", "1", "S1"),
      sub("s2", "p", "2", "S2"),
      sub("s3", "p", "3", "S3"),
      task("t", "2", "T"),
    ]);
    const step = (id: string, dir: "up" | "down") => {
      const drop = keyboardDrop(store.rows(today, new Set(), today, ""), id, dir, today);
      const target =
        drop &&
        planMove(
          store.dayOrder(new Date()),
          id,
          drop,
          today,
          (d) => store.dayTasks(d),
          (p) => store.childrenOf(p),
        );
      if (target) store.move(id, target, "run");
      return target;
    };
    expect(step("s1", "up")).toBeNull();
    expect(step("s1", "down")).not.toBeNull();
    expect(step("s1", "down")).not.toBeNull();
    expect(titles(store.childrenOf("p"))).toEqual(["S2", "S3", "S1"]);
    expect(step("s1", "down")).toBeNull();
    const coreOrder = () =>
      [...core.tasks.values()]
        .filter((t) => t.parentId === "p")
        .sort((a, b) => (a.rank < b.rank ? -1 : 1))
        .map((t) => t.title);
    await vi.waitFor(() => expect(coreOrder()).toEqual(["S2", "S3", "S1"]));
    expect(sent.moveTask?.map((r) => (r as { parentTaskId?: string }).parentTaskId)).toEqual([
      undefined,
      undefined,
    ]);

    store.undo();
    expect(titles(store.childrenOf("p"))).toEqual(["S1", "S2", "S3"]);
    await vi.waitFor(() => expect(coreOrder()).toEqual(["S1", "S2", "S3"]));
    await matchesCore();
    expect(core.undo).toHaveLength(0);
    store.stop();
  });

  it("show what the core changed beyond the prediction", async () => {
    const { store, core, matchesCore } = await setup(seed());
    // Another client added S3 under P and nested X under T; no change event arrives.
    core.tasks.set("s3", sub("s3", "p", "3", "S3"));
    store.complete("p");
    await vi.waitFor(() => expect(store.tasks.get("s3")?.completedWithParent).toBe(true));

    core.tasks.set("x", sub("x", "t", "1", "X"));
    store.tasks = new Map(store.tasks).set("x", task("x", "3", "X")); // the view's stale copy
    store.remove("t");
    await vi.waitFor(() => expect(store.tasks.has("x")).toBe(false));
    await matchesCore();
    store.stop();
  });

  it("roll back a nest the core rejects, leaving no step", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { store, matchesCore } = await setup([done(task("p", "1", "P")), task("t", "2", "T")]);
    const initial = tree(store.tasks);
    store.nest("t", "p");
    expect(store.tasks.get("t")?.parentId).toBe("p");
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(tree(store.tasks)).toEqual(initial);
    store.undo(); // nothing to undo
    expect(tree(store.tasks)).toEqual(initial);
    await matchesCore();
    store.stop();
  });
});

describe("TaskStore.move with subtasks", () => {
  // ADR 0019/0020: a move to another day carries the task's subtasks, in one step.
  const [P, S, G, B, Q] = ["1", "2", "3", "4", "5"].map(
    (c) => c.repeat(8) + "-0000-4000-8000-000000000000",
  );
  const [now, next] = [new Date(), addDays(new Date(), 1)];
  const tomorrow = toPbDate(next);
  /** P and B today; S and G under P; Q alone tomorrow. */
  const seed = () => [
    task(P, "1", "P"),
    task(B, "2", "B"),
    { ...task(S, "1", "S"), parentId: P },
    { ...task(G, "2", "G"), parentId: P },
    { ...task(Q, "1", "Q"), day: tomorrow },
  ];
  /** Each task's day key, by title. */
  const days = (tasks: Map<string, Task>) =>
    Object.fromEntries([...tasks.values()].map((t) => [t.title, dayKey(t.day)]));
  const at = (key: string, ...titles: string[]) =>
    Object.fromEntries(titles.map((title) => [title, key]));
  const initial = { ...at(dayKey(today), "P", "B", "S", "G"), Q: dayKey(tomorrow) };
  const carried = { ...initial, ...at(dayKey(tomorrow), "P", "S", "G") };
  /** Moves P by `drop` over `day`'s order, the way the views do. */
  const moveP = (store: TaskStore, day: Date, drop: Drop, session?: string) => {
    const target = planMove(
      store.dayOrder(day),
      P,
      drop,
      toPbDate(day),
      (d) => store.dayTasks(d),
      (id) => store.childrenOf(id),
    );
    store.move(P, target!, session);
  };

  it("predicts the subtasks moving and keeps them there between the answer and the event", async () => {
    // AC-24 (store side)
    const { core, handlers } = fakeCore(seed());
    const answer = deferred();
    const { store, events } = await startedStore([...core.tasks.values()], {
      ...handlers,
      async moveTask(req, ctx) {
        await answer.promise;
        return handlers.moveTask!(req, ctx);
      },
    });

    moveP(store, next, { above: Q });
    expect(days(store.tasks)).toEqual(carried); // synchronously, before any answer

    answer.resolve();
    await vi.waitFor(() => expect(core.revision).toBe(2n));
    await vi.waitFor(() => expect(store.tasks.get(P)?.rank).toBe(core.tasks.get(P)?.rank));
    expect(days(store.tasks)).toEqual(carried); // the answer carries the subtasks: no snap back
    expect(days(core.tasks)).toEqual(carried);

    events.push({ revision: 2n, upserted: [P, S, G].map((id) => core.tasks.get(id)!) });
    await vi.waitFor(() => expect(store.revision).toBe(2n));
    expect(days(store.tasks)).toEqual(carried);
    store.stop();
  });

  it("leaves the subtasks where they are on a move within the day", async () => {
    const { core, handlers } = fakeCore(seed());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    moveP(store, now, { above: B });
    expect(days(store.tasks)).toEqual(initial);
    await vi.waitFor(() => expect(core.revision).toBe(2n));
    expect(days(store.tasks)).toEqual(initial);
    expect(days(core.tasks)).toEqual(initial);
    store.stop();
  });

  it("undoes and redoes the subtasks with the task", async () => {
    const { core, handlers } = fakeCore(seed());
    const { store } = await startedStore([...core.tasks.values()], handlers);
    moveP(store, next, { above: Q });
    await vi.waitFor(() => expect(core.revision).toBe(2n));

    store.undo();
    expect(days(store.tasks)).toEqual(initial); // predicted at once
    await vi.waitFor(() => expect(core.revision).toBe(3n));
    expect(days(core.tasks)).toEqual(initial);
    store.redo();
    expect(days(store.tasks)).toEqual(carried);
    await vi.waitFor(() => expect(core.revision).toBe(4n));
    expect(days(core.tasks)).toEqual(carried);
    store.stop();
  });

  for (const [name, first, second] of [
    ["to another day, then within it", "cross", "within"],
    ["within the day, then to another day", "within", "cross"],
  ] as const) {
    it(`merges a keyboard run ${name} into one step of every task it moved`, async () => {
      const { core, handlers } = fakeCore(seed());
      const { store } = await startedStore([...core.tasks.values()], handlers);
      for (const kind of [first, second]) {
        if (kind === "cross") moveP(store, next, { above: Q }, "run");
        else if (first === "cross") moveP(store, next, { below: Q }, "run");
        else moveP(store, now, { above: B }, "run");
      }
      expect(days(store.tasks)).toEqual(carried);
      await vi.waitFor(() => expect(core.revision).toBe(3n));
      const moved = summary(store.tasks);

      store.undo();
      expect(days(store.tasks)).toEqual(initial); // the mirror's merged step restores S and G
      await vi.waitFor(() => expect(core.revision).toBe(4n));
      expect(days(core.tasks)).toEqual(initial);
      expect(core.undo).toHaveLength(0);

      store.redo();
      expect(days(store.tasks)).toEqual(carried);
      await vi.waitFor(() => expect(core.revision).toBe(5n));
      expect(days(core.tasks)).toEqual(carried);
      expect(store.tasks.get(P)?.rank).toBe(core.tasks.get(P)?.rank);
      expect(summary(store.tasks)).toEqual(moved);
      store.stop();
    });
  }
});

/**
 * Each task's live links and blocked state, sorted by ID: `id blocked? role:other,…`. Links to
 * tasks not in `tasks` are left out, as the core hides links of deleted tasks.
 */
function relations(tasks: Map<string, Task>, blocked: (id: string) => boolean) {
  return [...tasks.values()]
    .sort((a, b) => (a.id < b.id ? -1 : 1))
    .map((t) => {
      const links = t.links
        .filter((l) => tasks.has(l.taskId))
        .map((l) => `${LinkRole[l.role]}:${l.taskId}`);
      return `${t.id}${blocked(t.id) ? " blocked" : ""} ${links.join(",")}`.trim();
    });
}

describe("TaskStore links", () => {
  /** A store over a fake core with tasks a, b and c and the given links (dependent, prereq). */
  async function linkedStore(...initial: [string, string, LinkKind][]) {
    const { core, handlers } = fakeCore([task("a", "1"), task("b", "2"), task("c", "3")]);
    for (const [dependent, prereq, kind] of initial) core.link(dependent, prereq, kind);
    const { store } = await startedStore(core.read(), handlers);
    const coreRelations = () => {
      const view = new Map(core.read().map((t) => [t.id, t]));
      return relations(view, (id) => view.get(id)!.blocked);
    };
    // The core's blocked also counts the Blocked phase; store.blocked is the link term only.
    const shown = () =>
      relations(
        store.tasks,
        (id) => store.blocked(id) || isBlockedStatus(store.tasks.get(id)!.phase),
      );
    const matchesCore = () => vi.waitFor(() => expect(shown()).toEqual(coreRelations()));
    return { core, store, shown, matchesCore };
  }

  it("read a Blocked task as blocked like the core, with or without a blocker link", async () => {
    const { store, shown, matchesCore } = await linkedStore(["b", "a", LinkKind.BLOCKED_BY]);

    store.setPhase("c", Phase.BLOCKED);
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c blocked"]);
    expect(store.blocked("c")).toBe(false); // the link glyph stays link-only
    await matchesCore();
    store.setPhase("b", Phase.BLOCKED);
    store.complete("a");
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c blocked"]);
    await matchesCore();
    store.setPhase("c", Phase.DOING);
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]);
    await matchesCore();
    store.stop();
  });

  it("show a link at once and undo and redo it as one step of both tasks", async () => {
    const { core, store, shown, matchesCore } = await linkedStore();

    store.link("b", "a", LinkKind.BLOCKED_BY);
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]); // before any answer
    await matchesCore();
    expect(core.links.size).toBe(1);

    store.undo();
    expect(shown()).toEqual(["a", "b", "c"]);
    await matchesCore();
    expect(core.links.size).toBe(0);

    store.redo();
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]);
    await matchesCore();
    expect(core.undo).toHaveLength(1);
    expect(store.notice).toBeNull();
    store.stop();
  });

  it("replace a link in one step, and undo restores the previous kind and direction", async () => {
    const { core, store, shown, matchesCore } = await linkedStore(["b", "a", LinkKind.BLOCKED_BY]);
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]);

    store.link("a", "b", LinkKind.DEPENDS_ON);
    expect(shown()).toEqual(["a DEPENDS_ON:b", "b NEEDED_BY:a", "c"]);
    await matchesCore();

    store.undo();
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]);
    await matchesCore();
    expect(core.links.get("a|b")?.kind).toBe(LinkKind.BLOCKED_BY);
    store.stop();
  });

  it("unlink in one step, and undo restores the link", async () => {
    const { store, shown, matchesCore } = await linkedStore(["b", "a", LinkKind.BLOCKED_BY]);

    store.unlink("a", "b");
    expect(shown()).toEqual(["a", "b", "c"]);
    await matchesCore();
    store.undo();
    expect(shown()).toEqual(["a BLOCKS:b", "b blocked BLOCKED_BY:a", "c"]);
    await matchesCore();
    store.stop();
  });

  it("roll back a link the core rejects as a cycle, with the notice", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { core, store, shown } = await linkedStore(
      ["b", "a", LinkKind.BLOCKED_BY],
      ["c", "b", LinkKind.BLOCKED_BY],
    );
    const before = shown();

    store.link("a", "c", LinkKind.BLOCKED_BY);
    expect(store.blocked("a")).toBe(true);
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(shown()).toEqual(before);
    expect(core.undo).toHaveLength(0);

    // The rejected link left no step: the next undo has nothing to revert.
    const revision = core.revision;
    store.undo();
    expect(shown()).toEqual(before);
    await vi.waitFor(() => expect(store.revision).toBe(revision));
    vi.restoreAllMocks();
    store.stop();
  });

  it("unblock dependents at once when a blocker is completed or deleted", async () => {
    const { store, matchesCore } = await linkedStore(
      ["b", "a", LinkKind.BLOCKED_BY],
      ["c", "a", LinkKind.DEPENDS_ON],
    );
    expect(store.blocked("b")).toBe(true);

    store.complete("a");
    expect(store.blocked("b")).toBe(false);
    await matchesCore();
    store.undo();
    expect(store.blocked("b")).toBe(true);
    await matchesCore();

    store.remove("a");
    expect(store.blocked("b")).toBe(false);
    await matchesCore();
    store.undo(); // the link comes back with the task
    expect(store.blocked("b")).toBe(true);
    expect(store.linksOf("c").map((l) => l.taskId)).toEqual(["a"]);
    await matchesCore();
    store.stop();
  });
});

describe("TaskStore related tasks", () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("keeps the other ends of links outside the range, after a resync too", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    vi.spyOn(console, "error").mockImplementation(() => {});
    const far = (id: string) => ({ ...task(id, "1"), day: toPbDate(addDays(new Date(), 60)) });
    const linked = (id: string, other: string) => ({
      ...task(id, "1"),
      links: [create(TaskLinkSchema, { taskId: other, role: LinkRole.BLOCKED_BY })],
    });
    const drop = deferred();
    let watches = 0;
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        // Page 1 is loaded fresh and page 2 merged in, at start and on every resync.
        getSnapshot: (req) =>
          req.pageToken === ""
            ? { tasks: [linked("a", "x")], related: [far("x")], revision: 1n, nextPageToken: "p2" }
            : { tasks: [linked("b", "y")], related: [far("y")], revision: 1n },
        async *watchChanges(_req, ctx) {
          watches++;
          yield { revision: 0n };
          if (watches === 1) {
            await drop.promise;
            throw new ConnectError("fell behind", Code.Aborted);
          }
          await new Promise((resolve) => ctx.signal.addEventListener("abort", resolve));
        },
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();
    await vi.waitFor(() => expect(store.tasks.has("y")).toBe(true));
    expect([...store.tasks.keys()].sort()).toEqual(["a", "b", "x", "y"]);
    expect(store.blocked("a")).toBe(true);
    expect(titles(store)).toEqual(["a", "b"]); // related tasks show on their own day only

    drop.resolve();
    await vi.advanceTimersByTimeAsync(500);
    await vi.waitFor(() => expect(watches).toBe(2));
    await vi.waitFor(() => expect(store.tasks.has("y")).toBe(true));
    expect([...store.tasks.keys()].sort()).toEqual(["a", "b", "x", "y"]);
    expect(store.blocked("a")).toBe(true);
    expect(store.blocked("b")).toBe(true);
    store.stop();
  });
});

describe("TaskStore.searchCandidates", () => {
  it("asks the core and lets the latest search win", async () => {
    const first = deferred();
    const requests: SearchLinkCandidatesRequest[] = [];
    const { store } = await startedStore([task("a", "1"), task("b", "2")], {
      async searchLinkCandidates(req) {
        requests.push(req);
        if (req.query === "b") await first.promise;
        return { candidates: [{ task: task("b", "2", `${req.query} match`) }] };
      },
    });

    const stale = store.searchCandidates("a", "b", new Date());
    const latest = await store.searchCandidates("a", "bu", new Date());
    first.resolve();
    expect(latest?.map((c) => c.task?.title)).toEqual(["bu match"]);
    expect(await stale).toBeNull();
    expect(requests.map((r) => [r.taskId, r.query, r.day])).toEqual([
      ["a", "b", today],
      ["a", "bu", today],
    ]);
    store.stop();
  });

  it("aborts the request and resolves to null when the caller's signal aborts", async () => {
    let requestSignal: AbortSignal | undefined;
    const { store } = await startedStore([task("a", "1")], {
      searchLinkCandidates: (_req, ctx) => {
        requestSignal = ctx.signal;
        return new Promise((_resolve, reject) =>
          ctx.signal.addEventListener("abort", () =>
            reject(new ConnectError("canceled", Code.Canceled)),
          ),
        );
      },
    });
    const caller = new AbortController();
    const search = store.searchCandidates("a", "x", new Date(), caller.signal);
    await vi.waitFor(() => expect(requestSignal).toBeDefined());
    caller.abort();
    expect(requestSignal?.aborted).toBe(true);
    expect(await search).toBeNull();
    store.stop();
  });

  it("resolves to null when the search fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { store } = await startedStore([task("a", "1")], {
      searchLinkCandidates: () => {
        throw new ConnectError("disk full", Code.Internal);
      },
    });
    expect(await store.searchCandidates("a", "x", new Date())).toBeNull();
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
    // unified-filters: the Done status filter shows completed tasks whatever show completed is.
    expect(store.forDay(now, undefined, now, true).map((t) => t.title)).toEqual([
      "carried",
      "done-today",
      "today",
    ]);
    expect(
      store
        .rows(toPbDate(now), new Set(), toPbDate(now), "", undefined, true)
        .map((r) => r.task.title),
    ).toEqual(["carried", "done-today", "today"]);
    store.showCompleted = true;
    expect(titles(store)).toEqual(["carried", "done-today", "today"]);
    store.stop();
  });

  it("projects every day as a scan of the tasks with domain InRange would", async () => {
    const now = new Date();
    const on = (n: number) => toPbDate(addDays(now, n));
    const at = (id: string, rank: string, day: number) => ({ ...task(id, rank), day: on(day) });
    const done = (t: Task, day: number) => ({
      ...t,
      phase: Phase.DONE,
      completedAt: timestampFromDate(addDays(now, day)),
    });
    const tasks = [
      at("own", "5", 0),
      at("own-2", "1", 0),
      at("carried", "3", -2),
      at("carried-2", "1", -1),
      { ...at("doing", "2", -1), phase: Phase.DOING },
      done(at("done-on-day", "4", 0), 0),
      done(at("done-on-day-later", "6", 0), 1),
      done(at("done-elsewhere-earlier", "2", -3), 0),
      done(at("done-elsewhere-later", "1", 2), 0),
      done(at("done-before", "7", -2), -2),
      { ...at("done-undated", "8", -1), phase: Phase.DONE },
      { ...at("sub", "0", 0), parentId: "own" },
      { ...done(at("sub-done", "0", -1), 0), parentId: "carried" },
      at("other-day", "1", 3),
      at("tomorrow", "2", 1),
    ];
    // The old projection: one scan per day (domain.Task.InRange for [day, day]).
    const inDay = (t: Task, key: string, carry: boolean) => {
      if (t.phase === Phase.DONE && t.completedAt) {
        const c = t.completedAt;
        if (dayKey(toPbDate(new Date(Number(c.seconds) * 1000))) === key) return true;
      }
      const day = dayKey(t.day);
      if (day > key) return false;
      return day === key || (carry && t.phase !== Phase.DONE);
    };
    const scan = (day: Date, today: Date) => {
      const key = dayKey(toPbDate(day));
      const carry = key === dayKey(toPbDate(today));
      return tasks
        .filter((t) => !t.parentId && inDay(t, key, carry))
        .sort(
          (a, b) =>
            dayKey(a.day).localeCompare(dayKey(b.day)) ||
            (a.rank < b.rank ? -1 : a.rank > b.rank ? 1 : 0) ||
            (a.id < b.id ? -1 : a.id > b.id ? 1 : 0),
        )
        .map((t) => t.id);
    };
    const { store } = await startedStore(tasks, {});
    const ids = (ts: Task[]) => ts.map((t) => t.id);

    // Today as now and, after a midnight rollover, as tomorrow: the index stays the same.
    for (const today of [0, 1]) {
      for (let n = -4; n <= 4; n++) {
        const day = addDays(now, n);
        const name = `day ${n}, today ${today}`;
        expect(ids(store.dayOrder(day, addDays(now, today))), name).toEqual(
          scan(day, addDays(now, today)),
        );
        expect(ids(store.dayOrder(day)), name).toEqual(scan(day, day));
        expect(ids(store.dayTasks(toPbDate(day))), name).toEqual(
          tasks
            .filter((t) => !t.parentId && dayKey(t.day) === dayKey(toPbDate(day)))
            .sort((a, b) => (a.rank < b.rank ? -1 : a.rank > b.rank ? 1 : 0))
            .map((t) => t.id),
        );
      }
    }
    expect(ids(store.dayOrder(now))).toEqual([
      "done-elsewhere-earlier",
      "carried",
      "carried-2",
      "doing",
      "own-2",
      "done-on-day",
      "own",
      "done-on-day-later",
      "done-elsewhere-later",
    ]);
    store.stop();
  });

  it("follows the tasks when they change", async () => {
    const { store } = await startedStore([task("a", "1")], {});
    const before = store.dayOrder(new Date());
    expect(store.dayOrder(new Date())).toEqual(before);
    store.tasks = new Map([...store.tasks, ["b", task("b", "0")]]);
    expect(store.dayOrder(new Date()).map((t) => t.id)).toEqual(["b", "a"]);
    expect(store.dayTasks(today).map((t) => t.id)).toEqual(["b", "a"]);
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

/** A step of seriesCore: each task's and series' state before and after it. */
type SeriesStep = {
  tasks: { id: string; before?: Task; after?: Task }[];
  series: { id: string; before?: Series; after?: Series }[];
};

/**
 * A fake core for repeating series, following internal/core/series.go: SetRecurrence changes the
 * rule of the task's active series or creates one (under the client's series ID, else "srv")
 * anchored on the task's day, and records nothing for the rule it has; StopRecurrence removes
 * the series row (tasks keep their series ID) and records nothing for a plain task; completing
 * or deleting a series' open occurrence generates the next one (`<id>+`, tomorrow) in the same
 * step, and the prerequisite in `prereqs` of the task gains a link to it. Answers carry the
 * series of their tasks; undo and redo replay a step and never generate. `failNext` fails the
 * next SetRecurrence or StopRecurrence.
 */
function seriesCore(initial: Task[], active: Series[], prereqs: Record<string, string> = {}) {
  const tasks = new Map(initial.map((t) => [t.id, t]));
  const series = new Map(active.map((s) => [s.id, s]));
  // Each series' open occurrence: its task with the latest day.
  const open = new Map<string, string>();
  for (const t of initial) if (t.seriesId) open.set(t.seriesId, t.id);
  const core = {
    tasks,
    series,
    revision: 1n,
    failNext: false,
    undo: [] as SeriesStep[],
    redo: [] as SeriesStep[],
  };
  const fail = () => {
    if (!core.failNext) return;
    core.failNext = false;
    throw new ConnectError("disk full", Code.Internal);
  };
  const seriesOf = (ts: (Task | undefined)[]) => [
    ...new Set(ts.flatMap((t) => (t && series.has(t.seriesId) ? [series.get(t.seriesId)!] : []))),
  ];
  const apply = (step: SeriesStep, state: "before" | "after") => {
    for (const t of step.tasks) {
      if (t[state]) tasks.set(t.id, t[state]);
      else tasks.delete(t.id);
    }
    for (const s of step.series) {
      if (s[state]) series.set(s.id, s[state]);
      else series.delete(s.id);
    }
  };
  const record = (step: SeriesStep) => {
    apply(step, "after");
    core.revision++;
    core.undo.push(step);
    core.redo = [];
  };
  /** The step of task `id` changing to `after`, with the next occurrence it generates. */
  const generating = (id: string, after: Task | undefined): SeriesStep => {
    const t = tasks.get(id)!;
    const step: SeriesStep = { tasks: [{ id, before: t, after }], series: [] };
    if (!series.has(t.seriesId) || open.get(t.seriesId) !== id) return step;
    const next = { ...t, id: `${id}+`, day: toPbDate(addDays(new Date(), 1)), phase: Phase.TODO };
    step.tasks.push({ id: next.id, after: next });
    open.set(t.seriesId, next.id);
    const p = tasks.get(prereqs[id]);
    if (p) {
      const link = create(TaskLinkSchema, { taskId: next.id, role: LinkRole.BLOCKS });
      step.tasks.push({ id: p.id, before: p, after: { ...p, links: [...p.links, link] } });
    }
    return step;
  };
  const precondition = (msg: string) => new ConnectError(msg, Code.FailedPrecondition);
  const replay = (from: SeriesStep[], to: SeriesStep[], state: "before" | "after") => {
    const s = from.pop();
    if (!s) return { revision: core.revision };
    to.push(s);
    apply(s, state);
    core.revision++;
    const upserted = s.tasks.flatMap((t) => (t[state] ? [t[state]] : []));
    return {
      revision: core.revision,
      upserted,
      removedIds: s.tasks.filter((t) => !t[state]).map((t) => t.id),
      series: s.series.flatMap((r) => (r[state] ? [r[state]] : [])),
      removedSeriesIds: s.series.filter((r) => !r[state]).map((r) => r.id),
    };
  };
  const handlers: Partial<ServiceImpl<typeof PlannerService>> = {
    getSnapshot: () => ({
      tasks: [...tasks.values()],
      series: seriesOf([...tasks.values()]),
      revision: core.revision,
    }),
    setRecurrence: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      if (t.parentId) throw precondition("subtask");
      const cur = series.get(t.seriesId);
      const recurrence = req.recurrence!;
      if (cur && JSON.stringify(cur.recurrence) === JSON.stringify(recurrence))
        return { task: t, revision: core.revision };
      if (cur) {
        const changed = { ...cur, recurrence };
        record({ tasks: [], series: [{ id: cur.id, before: cur, after: changed }] });
        return { task: t, revision: core.revision, series: [changed] };
      }
      const s = create(SeriesSchema, { id: req.seriesId || "srv", recurrence, anchor: t.day });
      const after = { ...t, seriesId: s.id };
      open.set(s.id, t.id);
      record({ tasks: [{ id: t.id, before: t, after }], series: [{ id: s.id, after: s }] });
      return { task: after, revision: core.revision, series: [s] };
    },
    stopRecurrence: (req) => {
      fail();
      const t = tasks.get(req.taskId)!;
      const cur = series.get(t.seriesId);
      if (!cur) return { task: t, revision: core.revision };
      record({ tasks: [], series: [{ id: cur.id, before: cur }] });
      return { task: t, revision: core.revision, removedSeriesIds: [cur.id] };
    },
    completeTask: (req) => {
      const t = tasks.get(req.taskId)!;
      const step = generating(t.id, { ...t, phase: Phase.DONE });
      record(step);
      const upserted = step.tasks.map((c) => c.after!);
      return {
        task: tasks.get(t.id),
        revision: core.revision,
        upserted,
        series: seriesOf(upserted),
      };
    },
    deleteTask: (req) => {
      const step = generating(req.taskId, undefined);
      record(step);
      const upserted = step.tasks.slice(1).map((c) => c.after!);
      return {
        revision: core.revision,
        removedIds: [req.taskId],
        upserted,
        series: seriesOf(upserted),
      };
    },
    undo: () => replay(core.undo, core.redo, "before"),
    redo: () => replay(core.redo, core.undo, "after"),
  };
  return { core, handlers };
}

describe("TaskStore series", () => {
  afterEach(() => vi.restoreAllMocks());
  const daily = create(SeriesSchema, {
    id: "s1",
    recurrence: ruleToProto({ kind: "daily" }),
    anchor: today,
  });
  const repeating = (id: string, rank: string, seriesId = "s1") => ({
    ...task(id, rank),
    seriesId,
  });
  /** How task `t` repeats in `series`: its cadence text, or "plain". */
  const cadence = (t: Task, series: ReadonlyMap<string, Series>) => {
    const s = t.parentId ? undefined : series.get(t.seriesId);
    return s ? cadenceText(ruleFromProto(s.recurrence)!) : "plain";
  };
  /** Each task as `id/phase/cadence[/links]`, sorted by ID. */
  const shown = (tasks: Map<string, Task>, series: ReadonlyMap<string, Series>) =>
    [...tasks.values()]
      .sort((a, b) => (a.id < b.id ? -1 : 1))
      .map((t) => {
        const links = t.links.map((l) => l.taskId).join(",");
        const phase = t.phase === Phase.DONE ? "done" : "todo";
        return `${t.id}/${phase}/${cadence(t, series)}${links ? `/${links}` : ""}`;
      });
  /** A store over seriesCore, with the series IDs it sends in SetRecurrence. */
  async function setup(...args: Parameters<typeof seriesCore>) {
    const fake = seriesCore(...args);
    const sent: string[] = [];
    const { store, events } = await startedStore([], {
      ...fake.handlers,
      setRecurrence: (req, ctx) => {
        sent.push(req.seriesId);
        return fake.handlers.setRecurrence!(req, ctx);
      },
    });
    const { core } = fake;
    const view = () => shown(store.tasks, store.series);
    const matchesCore = () =>
      vi.waitFor(() => expect(view()).toEqual(shown(core.tasks, core.series)));
    const label = (id: string) => {
      const s = store.seriesOf(store.tasks.get(id)!);
      return s ? cadenceText(ruleFromProto(s.recurrence)!) : "plain";
    };
    return { store, core, events, sent, view, matchesCore, label };
  }

  it("fold series from snapshot pages and events; a task outside them is plain", async () => {
    const events = eventQueue();
    const weekly = create(SeriesSchema, {
      id: "s2",
      recurrence: ruleToProto({ kind: "weekly", days: [DayOfWeek.MONDAY, DayOfWeek.THURSDAY] }),
    });
    const transport = createRouterTransport(({ service }) => {
      service(PlannerService, {
        getSnapshot: (req) =>
          req.pageToken === ""
            ? {
                tasks: [repeating("a", "1"), repeating("x", "5", "gone")],
                related: [repeating("r", "6", "s2")],
                series: [daily],
                revision: 1n,
                nextPageToken: "p2",
              }
            : {
                tasks: [repeating("b", "2", "s2"), { ...repeating("sub", "1"), parentId: "a" }],
                series: [weekly, daily],
                revision: 1n,
              },
        watchChanges: (_req, ctx) => events.stream(ctx.signal),
      });
    });
    const store = new TaskStore(createClient(PlannerService, transport));
    await store.start();
    await vi.waitFor(() => expect(store.tasks.has("b")).toBe(true));
    const labels = () =>
      [...store.tasks.values()].map((t) => `${t.id} ${cadence(t, store.series)}`);
    expect(labels()).toEqual(["a daily", "x plain", "r Mon Thu", "b Mon Thu", "sub plain"]);
    expect(store.seriesOf(store.tasks.get("a")!)).toEqual(daily);
    expect(store.seriesOf(store.tasks.get("x")!)).toBeUndefined(); // its series isn't listed
    expect(store.seriesOf(store.tasks.get("sub")!)).toBeUndefined(); // subtasks never repeat
    expect(store.seriesOf(task("plain", "1"))).toBeUndefined();

    // Another client stops s1 and changes s2's rule.
    const monthly = { ...weekly, recurrence: ruleToProto({ kind: "monthly", day: 15 }) };
    events.push({ revision: 2n, removedSeriesIds: ["s1"] });
    events.push({ revision: 3n, series: [monthly] });
    await vi.waitFor(() => expect(store.revision).toBe(3n));
    expect(labels()).toEqual(["a plain", "x plain", "r monthly 15", "b monthly 15", "sub plain"]);
    expect(store.tasks.get("a")?.seriesId).toBe("s1"); // tasks keep their series ID
    store.stop();
  });

  it("drop the step of a series another device changed (AC-12)", async () => {
    const { store, core, events, matchesCore, label } = await setup([task("a", "1")], []);
    store.setRecurrence("a", { kind: "daily" });
    await matchesCore();
    const id = store.tasks.get("a")!.seriesId;
    // Another device changes the rule: the core drops the step holding the series.
    const weekly = create(SeriesSchema, {
      id,
      recurrence: ruleToProto({ kind: "weekly", days: [DayOfWeek.MONDAY] }),
      anchor: today,
    });
    core.series.set(id, weekly);
    core.undo.length = 0;
    events.push({
      revision: ++core.revision,
      originClientId: "sync:r2",
      series: [weekly],
      upserted: [...core.tasks.values()],
    });
    await vi.waitFor(() => expect(label("a")).toBe("Mon"));

    store.undo(); // nothing left to undo: the series stays as the other device left it
    expect(label("a")).toBe("Mon");
    store.stop();
  });

  it("show a new series at once under the ID they send, and undo and redo it", async () => {
    const { store, core, sent, matchesCore, label } = await setup([task("a", "1")], []);
    store.setRecurrence("a", { kind: "daily" });
    expect(label("a")).toBe("daily");
    const id = store.tasks.get("a")!.seriesId;
    expect(id).toMatch(/^[0-9a-f-]{36}$/);
    expect(store.series.get(id)?.anchor).toEqual(today);
    await matchesCore();
    expect(sent).toEqual([id]);
    expect(core.series.has(id)).toBe(true);

    store.undo();
    expect(label("a")).toBe("plain");
    expect(store.tasks.get("a")?.seriesId).toBe("");
    await matchesCore();
    store.redo();
    expect(label("a")).toBe("daily");
    expect(store.tasks.get("a")?.seriesId).toBe(id);
    await matchesCore();
    store.stop();
  });

  it("change and stop a series' rule at once, one step each", async () => {
    const { store, core, matchesCore, label } = await setup([repeating("a", "1")], [daily]);
    store.setRecurrence("a", { kind: "weekly", days: [DayOfWeek.THURSDAY, DayOfWeek.MONDAY] });
    expect(label("a")).toBe("Mon Thu");
    expect([...store.series.keys()]).toEqual(["s1"]);
    store.stopRecurrence("a");
    expect(label("a")).toBe("plain");
    expect(store.tasks.get("a")?.seriesId).toBe("s1");
    expect(store.series.size).toBe(0);
    await matchesCore();
    expect(core.undo).toHaveLength(2);

    store.undo();
    expect(label("a")).toBe("Mon Thu");
    store.undo();
    expect(label("a")).toBe("daily");
    await matchesCore();
    store.redo();
    store.redo();
    expect(label("a")).toBe("plain");
    await matchesCore();
    store.stop();
  });

  it("re-key to the core's series when the task's series was already active there", async () => {
    const fake = seriesCore([repeating("a", "1")], [daily]);
    // The view hasn't heard of s1 yet (no change event), so the store predicts a new series.
    const { store } = await startedStore([], {
      ...fake.handlers,
      getSnapshot: () => ({ tasks: [repeating("a", "1")], revision: 1n }),
    });
    const a = () => store.tasks.get("a")!;
    expect(store.seriesOf(a())).toBeUndefined();
    store.setRecurrence("a", { kind: "everyNDays", n: 3 });
    const predicted = a().seriesId;
    expect(predicted).not.toBe("s1");
    expect(cadence(a(), store.series)).toBe("every 3d");

    await vi.waitFor(() => expect(a().seriesId).toBe("s1"));
    expect([...store.series.keys()]).toEqual(["s1"]); // the prediction is gone
    expect(cadence(a(), store.series)).toBe("every 3d");
    expect(fake.core.series.get("s1")?.recurrence).toEqual(
      ruleToProto({ kind: "everyNDays", n: 3 }),
    );

    store.undo();
    await vi.waitFor(() => expect(cadence(a(), store.series)).toBe("daily"));
    expect([...store.series.keys()]).toEqual(["s1"]);
    store.redo(); // predicted with the core's series, not the one the store chose
    expect(cadence(a(), store.series)).toBe("every 3d");
    expect([...store.series.keys()]).toEqual(["s1"]);
    expect(a().seriesId).toBe("s1");
    await vi.waitFor(() => expect(fake.core.undo).toHaveLength(1));
    expect([...store.series.keys()]).toEqual(["s1"]);
    store.stop();
  });

  it("roll back a set or a stop the core rejects, with the notice and no step", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const initial = [task("a", "1"), repeating("b", "2")];
    const { store, core, view, label } = await setup(initial, [daily]);
    const before = view();

    core.failNext = true;
    store.setRecurrence("a", { kind: "monthly", day: 15 });
    expect(label("a")).toBe("monthly 15");
    await vi.waitFor(() => expect(store.notice?.text).toBe(ROLLBACK_NOTICE));
    expect(label("a")).toBe("plain");
    expect(store.tasks.get("a")?.seriesId).toBe("");

    core.failNext = true;
    store.stopRecurrence("b");
    expect(label("b")).toBe("plain");
    await vi.waitFor(() => expect(label("b")).toBe("daily"));
    expect(view()).toEqual(before);

    store.undo(); // nothing to undo
    expect(view()).toEqual(before);
    await vi.waitFor(() => expect(core.undo).toHaveLength(0));
    expect(core.revision).toBe(1n);
    store.stop();
  });

  it("adopt the occurrence a completion generates: undo removes it, redo restores it", async () => {
    const { store, core, view, matchesCore } = await seriesStore();
    store.complete("a");
    expect(view()).toEqual(["a/done/daily", "p/todo/plain/a"]); // not predicted
    await matchesCore();
    const generated = ["a/done/daily", "a+/todo/daily", "p/todo/plain/a,a+"];
    expect(view()).toEqual(generated);

    store.undo(); // predicted from the mirror, which took the occurrence and p into the step
    expect(view()).toEqual(["a/todo/daily", "p/todo/plain/a"]);
    await matchesCore();
    store.redo();
    expect(view()).toEqual(generated); // the same ID
    await matchesCore();
    store.stop();
  });

  it("adopt the next occurrence a deletion generates", async () => {
    const { store, view, matchesCore } = await seriesStore();
    store.remove("a");
    expect(view()).toEqual(["p/todo/plain/a"]);
    await matchesCore();
    expect(view()).toEqual(["a+/todo/daily", "p/todo/plain/a,a+"]);

    store.undo();
    expect(view()).toEqual(["a/todo/daily", "p/todo/plain/a"]);
    await matchesCore();
    store.redo();
    expect(view()).toEqual(["a+/todo/daily", "p/todo/plain/a,a+"]);
    await matchesCore();
    store.stop();
  });

  it("say which tasks may repeat and by what rule", async () => {
    const done = { ...task("d", "3"), phase: Phase.DONE };
    const doneRepeating = { ...repeating("e", "4"), phase: Phase.DONE };
    const sub = { ...repeating("s", "1"), parentId: "a" };
    const { store } = await setup(
      [repeating("a", "1"), task("b", "2"), done, doneRepeating, sub],
      [daily],
    );
    const may = (id: string) => store.mayRepeat(store.tasks.get(id)!);
    expect(["a", "b", "d", "e", "s"].map(may)).toEqual([true, true, false, true, false]);
    expect(store.ruleOf(store.tasks.get("a")!)).toEqual({ kind: "daily" });
    expect(store.ruleOf(store.tasks.get("b")!)).toBeUndefined();
    expect(store.ruleOf(store.tasks.get("s")!)).toBeUndefined(); // subtasks never repeat
    store.stop();
  });

  it("predict no nest or move under a parent for a task of an active series", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const { store, view } = await setup([repeating("a", "1"), task("p", "2")], [daily]);
    const before = view();
    const parentOf = () => store.tasks.get("a")?.parentId;
    store.nest("a", "p");
    expect(parentOf()).toBe("");
    store.move("a", { day: today, rank: rankBetween("", ""), parent: "p" });
    expect(parentOf()).toBe("");
    expect(view()).toEqual(before);
    store.stop();
  });

  /** Daily task a, the open occurrence of s1, blocked by p. */
  async function seriesStore() {
    const blocks = create(TaskLinkSchema, { taskId: "a", role: LinkRole.BLOCKS });
    const p = { ...task("p", "2"), links: [blocks] };
    return setup([repeating("a", "1"), p], [daily], { a: "p" });
  }
});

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

import { create } from "@bufbuild/protobuf";
import { createClient, createRouterTransport } from "@connectrpc/connect";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  Phase,
  PlannerService,
  Priority,
  TaskSchema,
  type Task,
} from "../gen/dayplan/v1/planner_pb";
import { rowActions } from "./actions";
import { toPbDate } from "./day";
import { Grace } from "./grace.svelte";
import { TaskFilters } from "./task-filters.svelte";
import { TaskStore } from "./stores/tasks.svelte";

const today = toPbDate(new Date());
const task = (
  id: string,
  rank: string,
  init: {
    phase?: Phase;
    priority?: Priority;
    parentId?: string;
    statusNote?: string;
    reopenPhase?: Phase;
  } = {},
) => create(TaskSchema, { id, rank, title: id, day: today, ...init });

/** An answer that never comes: the store keeps its prediction, which is what the tests read. */
const never = () => new Promise<never>(() => {});

/**
 * A started store holding `initial`, whose changes are predicted and never answered, with the row
 * actions over it. `sent` records each mutation RPC the store makes, by name.
 */
async function setup(...initial: ReturnType<typeof task>[]) {
  const sent: string[] = [];
  const pending = (name: string) => () => {
    sent.push(name);
    return never();
  };
  const transport = createRouterTransport(({ service }) => {
    service(PlannerService, {
      getSnapshot: () => ({ tasks: initial, revision: 1n }),
      watchChanges: async function* () {
        yield { revision: 0n };
        await never();
      },
      updateTask: pending("update"),
      completeTask: pending("complete"),
      uncompleteTask: pending("uncomplete"),
      startTask: pending("start"),
      stopTask: pending("stop"),
      setPriority: pending("priority"),
      setPhase: pending("phase"),
      setStatusNote: pending("note"),
      deleteTask: pending("delete"),
    });
  });
  const store = new TaskStore(createClient(PlannerService, transport));
  await store.start();
  stores.push(store);
  const grace = new Grace();
  const onhide = vi.fn();
  const filters = new TaskFilters(new Grace());
  const prio = { filters, blocked: (t: Task) => store.blocked(t.id), onhide: vi.fn() };
  const actions = rowActions(store, grace, onhide, prio);
  const get = (id: string) => store.tasks.get(id)!;
  return { store, grace, onhide, prio, actions, get, sent };
}

/** Lets the store send whatever it queued. */
const settle = () => new Promise((r) => setTimeout(r, 0));

let stores: TaskStore[] = [];
afterEach(() => {
  stores.forEach((s) => s.stop());
  stores = [];
});

describe("rowActions status", () => {
  it("cycle moves open → in progress → done → back to in progress (reopen restores)", async () => {
    const { actions, get } = await setup(task("a", "1"));
    const phases = [];
    for (let i = 0; i < 3; i++) {
      actions.cycle(get("a"));
      phases.push(get("a").phase);
    }
    expect(phases).toEqual([Phase.DOING, Phase.DONE, Phase.DOING]);
  });

  it.each([
    ["toggleDone", Phase.TODO, Phase.DONE, "complete"],
    ["toggleDone", Phase.DOING, Phase.DONE, "complete"],
    ["toggleDone", Phase.DONE, Phase.TODO, "uncomplete"],
    ["toggleDoing", Phase.TODO, Phase.DOING, "start"],
    ["toggleDoing", Phase.DONE, Phase.DOING, "start"],
    ["toggleDoing", Phase.DOING, Phase.TODO, "stop"],
    ["cycle", Phase.WAITING_FOR_FEEDBACK, Phase.DOING, "start"],
    ["toggleDoing", Phase.WAITING_FOR_REVIEW, Phase.DOING, "start"],
    ["toggleDone", Phase.NEEDS_FOLLOW_UP, Phase.DONE, "complete"],
    ["cycle", Phase.BLOCKED, Phase.DOING, "start"],
    ["toggleDoing", Phase.BLOCKED, Phase.DOING, "start"],
    ["toggleDone", Phase.BLOCKED, Phase.DONE, "complete"],
  ] as const)("%s from phase %d goes to %d (%s)", async (action, from, to, rpc) => {
    const { actions, get, sent } = await setup(task("a", "1", { phase: from }));
    actions[action](get("a"));
    expect(get("a").phase).toBe(to);
    await vi.waitFor(() => expect(sent).toEqual([rpc]));
  });

  it("setPhase sets any status, and the current one sends nothing", async () => {
    const { actions, get, sent } = await setup(task("a", "1", { phase: Phase.DOING }));
    actions.setPhase(get("a"), Phase.DOING);
    await settle();
    expect(sent).toEqual([]);
    actions.setPhase(get("a"), Phase.WAITING_FOR_REVIEW);
    expect(get("a").phase).toBe(Phase.WAITING_FOR_REVIEW);
    await vi.waitFor(() => expect(sent).toEqual(["phase"]));
  });

  // AC-14: Space and s clear a Blocked task's note on the way to In progress; x keeps it.
  it.each([
    ["cycle", Phase.DOING, ""],
    ["toggleDoing", Phase.DOING, ""],
    ["toggleDone", Phase.DONE, "Legal sign-off"],
  ] as const)("%s from Blocked: %d with note %j", async (action, phase, note) => {
    const init = { phase: Phase.BLOCKED, statusNote: "Legal sign-off" };
    const { actions, get } = await setup(task("a", "1", init));
    actions[action](get("a"));
    expect(get("a").phase).toBe(phase);
    expect(get("a").statusNote).toBe(note);
  });

  // AC-10: x or Space on a task completed from Blocked restores Blocked and its note.
  it.each(["toggleDone", "cycle"] as const)("%s reopens to the recorded status", async (action) => {
    const init = { phase: Phase.DONE, statusNote: "Legal sign-off", reopenPhase: Phase.BLOCKED };
    const { actions, get, sent } = await setup(task("a", "1", init));
    actions[action](get("a"));
    expect(get("a").phase).toBe(Phase.BLOCKED);
    expect(get("a").statusNote).toBe("Legal sign-off");
    await vi.waitFor(() => expect(sent).toEqual(["uncomplete"]));
  });

  it("setPhase with a note sends one SetPhase, and on the current status edits the note", async () => {
    const { actions, get, sent } = await setup(task("a", "1", { phase: Phase.DOING }));
    actions.setPhase(get("a"), Phase.BLOCKED, " Legal sign-off ");
    expect(get("a").phase).toBe(Phase.BLOCKED);
    expect(get("a").statusNote).toBe("Legal sign-off");
    actions.setPhase(get("a"), Phase.BLOCKED, "Ana");
    expect(get("a").statusNote).toBe("Ana");
    // The note edit queues behind the first answer, which never comes here.
    await vi.waitFor(() => expect(sent).toEqual(["phase"]));
  });

  it("saveStatusNote sets the note and keeps the status", async () => {
    const { actions, get, sent } = await setup(task("a", "1", { phase: Phase.WAITING_FOR_REVIEW }));
    actions.saveStatusNote(get("a"), "Ana's review");
    expect(get("a").phase).toBe(Phase.WAITING_FOR_REVIEW);
    expect(get("a").statusNote).toBe("Ana's review");
    await vi.waitFor(() => expect(sent).toEqual(["note"]));
  });

  it("does nothing for a task that is gone", async () => {
    const { actions, sent } = await setup(task("a", "1"));
    const gone = task("b", "2");
    actions.cycle(gone);
    actions.toggleDone(gone);
    actions.setPhase(gone, Phase.DONE);
    actions.setPhase(gone, Phase.BLOCKED, "n");
    actions.saveStatusNote(gone, "n");
    actions.cyclePriority(gone, 1);
    actions.commit(gone, "B");
    actions.saveNotes(gone, "n", "s");
    await settle();
    expect(sent).toEqual([]);
  });
});

describe("rowActions grace period", () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
  afterEach(() => vi.useRealTimers());

  it("keeps a task completed with completed tasks hidden for the grace period", async () => {
    const { actions, get, grace, onhide } = await setup(task("a", "1"));
    actions.toggleDone(get("a"));
    expect(grace.leaving.has("a")).toBe(true);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).toHaveBeenCalledExactlyOnceWith("a");
    expect(grace.leaving.has("a")).toBe(false);
  });

  it("cancels the grace period when the task is reopened", async () => {
    const { actions, get, grace, onhide } = await setup(task("a", "1"));
    actions.toggleDone(get("a"));
    actions.toggleDone(get("a"));
    expect(grace.leaving.has("a")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).not.toHaveBeenCalled();
  });

  it("ends a parent's grace period when reopening a subtask reopens it", async () => {
    // ADR 0019: completing P completes S with it; reopening S reopens P, which then stays.
    const { actions, get, grace, onhide } = await setup(
      task("p", "1"),
      task("s", "1", { parentId: "p" }),
    );
    actions.toggleDone(get("p"));
    expect(get("s").phase).toBe(Phase.DONE);
    expect(grace.leaving.has("p")).toBe(true);
    actions.toggleDone(get("s"));
    expect(get("p").phase).toBe(Phase.TODO);
    expect(grace.leaving.has("p")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).not.toHaveBeenCalled();
  });

  it("keeps a task set to Done from the picker for the grace period", async () => {
    const { actions, get, grace, onhide } = await setup(
      task("a", "1", { phase: Phase.WAITING_FOR_FEEDBACK }),
    );
    actions.setPhase(get("a"), Phase.DONE);
    expect(get("a").phase).toBe(Phase.DONE);
    expect(grace.leaving.has("a")).toBe(true);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).toHaveBeenCalledExactlyOnceWith("a");
  });

  it("cancels the grace period when the picker reopens the task", async () => {
    const { actions, get, grace, onhide } = await setup(task("a", "1"));
    actions.toggleDone(get("a"));
    actions.setPhase(get("a"), Phase.NEEDS_FOLLOW_UP);
    expect(grace.leaving.has("a")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(onhide).not.toHaveBeenCalled();
  });

  it("ends a parent's grace period when the picker reopens its subtask", async () => {
    const { actions, get, grace } = await setup(task("p", "1"), task("s", "1", { parentId: "p" }));
    actions.toggleDone(get("p"));
    actions.setPhase(get("s"), Phase.WAITING_FOR_REVIEW);
    expect(get("p").phase).toBe(Phase.TODO);
    expect(grace.leaving.has("p")).toBe(false);
  });

  it("starts no grace period with completed tasks shown", async () => {
    const { actions, get, grace, store } = await setup(task("a", "1"));
    store.showCompleted = true;
    actions.toggleDone(get("a"));
    expect(get("a").phase).toBe(Phase.DONE);
    expect(grace.leaving.has("a")).toBe(false);
    store.showCompleted = false; // a persisted pref: put it back
  });
});

describe("rowActions priority", () => {
  it.each([
    [Priority.UNSPECIFIED, 1, Priority.LOW],
    [Priority.HIGH, 1, Priority.UNSPECIFIED],
    [Priority.UNSPECIFIED, -1, Priority.HIGH],
    [Priority.MEDIUM, -1, Priority.LOW],
  ] as const)("from %d by %d is %d", async (from, dir, to) => {
    const { actions, get } = await setup(task("a", "1", { priority: from }));
    actions.cyclePriority(get("a"), dir);
    expect(get("a").priority).toBe(to);
  });
});

describe("rowActions re-prioritise grace", () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
  afterEach(() => vi.useRealTimers());

  it("keeps a filtered row that stops matching for the grace period", async () => {
    const { actions, get, prio } = await setup(task("a", "1", { priority: Priority.HIGH }));
    prio.filters.togglePriority(Priority.HIGH);
    actions.cyclePriority(get("a"), 1);
    expect(get("a").priority).toBe(Priority.UNSPECIFIED);
    expect(prio.filters.grace.leaving.has("a")).toBe(true);
    await vi.advanceTimersByTimeAsync(600);
    expect(prio.onhide).toHaveBeenCalledExactlyOnceWith("a");
    expect(prio.filters.grace.leaving.has("a")).toBe(false);
  });

  it("cancels the grace period when the row matches again", async () => {
    const { actions, get, prio } = await setup(task("a", "1", { priority: Priority.HIGH }));
    prio.filters.togglePriority(Priority.HIGH);
    actions.cyclePriority(get("a"), 1);
    actions.cyclePriority(get("a"), -1);
    expect(get("a").priority).toBe(Priority.HIGH);
    expect(prio.filters.grace.leaving.has("a")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(prio.onhide).not.toHaveBeenCalled();
  });

  it("starts no grace period with no level", async () => {
    const { actions, get, prio } = await setup(task("a", "1", { priority: Priority.HIGH }));
    actions.cyclePriority(get("a"), 1);
    expect(prio.filters.grace.leaving.size).toBe(0);
    await vi.advanceTimersByTimeAsync(600);
    expect(prio.onhide).not.toHaveBeenCalled();
  });

  it("restarts the grace period on each press", async () => {
    const { actions, get, prio } = await setup(task("a", "1", { priority: Priority.HIGH }));
    prio.filters.togglePriority(Priority.HIGH);
    actions.cyclePriority(get("a"), 1); // none
    await vi.advanceTimersByTimeAsync(400);
    actions.cyclePriority(get("a"), 1); // low: shown only by the grace, still leaving
    await vi.advanceTimersByTimeAsync(400);
    expect(prio.filters.grace.leaving.has("a")).toBe(true);
    expect(prio.onhide).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(200);
    expect(prio.onhide).toHaveBeenCalledExactlyOnceWith("a");
  });

  it("starts no grace period for a context parent", async () => {
    const { actions, get, prio } = await setup(
      task("p", "1", { priority: Priority.LOW }),
      task("c", "2", { priority: Priority.HIGH, parentId: "p" }),
    );
    prio.filters.togglePriority(Priority.HIGH);
    actions.cyclePriority(get("p"), 1); // low → medium: it never matched
    expect(get("p").priority).toBe(Priority.MEDIUM);
    expect(prio.filters.grace.leaving.has("p")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    expect(prio.onhide).not.toHaveBeenCalled();
  });
});

describe("rowActions remove and commit", () => {
  it("remove deletes the task", async () => {
    const { actions, get, store } = await setup(task("a", "1"), task("b", "2"));
    actions.remove(get("a"));
    expect([...store.tasks.keys()]).toEqual(["b"]);
  });

  it("commit saves the trimmed title", async () => {
    const { actions, get } = await setup(task("a", "1"));
    actions.commit(get("a"), "  New title  ");
    expect(get("a").title).toBe("New title");
  });

  it("commit of the same title sends nothing", async () => {
    const { actions, get, sent } = await setup(task("a", "1"));
    actions.commit(get("a"), " a ");
    await settle();
    expect(sent).toEqual([]);
  });

  it("commit of a blank title deletes the task", async () => {
    const { actions, get, store } = await setup(task("a", "1"));
    actions.commit(get("a"), "   ");
    expect(store.tasks.has("a")).toBe(false);
  });
});

describe("rowActions notes", () => {
  it("saves each change of a session's notes", async () => {
    const { actions, get, sent } = await setup(task("a", "1"));
    actions.saveNotes(get("a"), "first", "s1");
    actions.saveNotes(get("a"), "first draft", "s1");
    expect(get("a").notes).toBe("first draft");
    // Ops are sent one after the other: the second waits for the first's answer.
    await vi.waitFor(() => expect(sent).toEqual(["update"]));
  });
});

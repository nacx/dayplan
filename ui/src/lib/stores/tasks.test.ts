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
import { createClient, createRouterTransport } from "@connectrpc/connect";
import { describe, expect, it, vi } from "vitest";
import {
  PlannerService,
  TaskSchema,
  WatchChangesResponseSchema,
  type GetSnapshotRequest,
} from "../../gen/dayplan/v1/planner_pb";
import { toPbDate } from "../day";
import { TaskStore } from "./tasks.svelte";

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

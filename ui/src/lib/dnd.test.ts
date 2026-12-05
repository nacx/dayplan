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

import { attachClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/attach-closest-edge";
import type { Input } from "@atlaskit/pragmatic-drag-and-drop/types";
import { monitorForElements } from "@atlaskit/pragmatic-drag-and-drop/adapter/element-adapter";
import { describe, expect, it, vi } from "vitest";
import {
  canDrop,
  EDGE,
  EDGE_SPEED,
  edgeSpeed,
  inChildZone,
  resolve,
  watchDrags,
  type DragData,
} from "./dnd";

// Spied so a test can play a monitor's events: jsdom has no native drag.
vi.mock(import("@atlaskit/pragmatic-drag-and-drop/adapter/element-adapter"), async (original) => {
  const actual = await original();
  return { ...actual, monitorForElements: vi.fn(actual.monitorForElements) };
});

const drag = (o: Partial<DragData> = {}): DragData => ({
  type: "task",
  id: "t",
  day: "2026-12-07",
  from: "2026-12-07",
  done: false,
  ...o,
});

/** A 20 px high row at the top of the page. */
const row = {
  getBoundingClientRect: () => DOMRect.fromRect({ x: 0, y: 0, width: 100, height: 20 }),
} as Element;

/** A row target's data, read at `y` px from the row's top. */
function rowData(id: string, day: string, y: number) {
  const input: Input = {
    altKey: false,
    button: 0,
    buttons: 1,
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    clientX: 10,
    clientY: y,
    pageX: 10,
    pageY: y,
  };
  return attachClosestEdge(
    { type: "row", id, day },
    { element: row, input, allowedEdges: ["top", "bottom"] },
  );
}

describe("canDrop", () => {
  it("lets an open task land on any day", () => {
    expect(canDrop(drag(), "2026-12-07")).toBe(true);
    expect(canDrop(drag(), "2026-12-09")).toBe(true);
    // A carried-over task dragged from today's cell.
    expect(canDrop(drag({ from: "2026-12-08" }), "2026-12-08")).toBe(true);
  });

  it("keeps a completed task within the cell of its own day", () => {
    // AC-22
    expect(canDrop(drag({ done: true }), "2026-12-07")).toBe(true);
    expect(canDrop(drag({ done: true }), "2026-12-09")).toBe(false);
    // From the cell of the day it was completed on, it can't land anywhere.
    expect(canDrop(drag({ done: true, from: "2026-12-01" }), "2026-12-01")).toBe(false);
    expect(canDrop(drag({ done: true, from: "2026-12-01" }), "2026-12-07")).toBe(false);
  });
});

describe("resolve", () => {
  it("reads a row with its closest edge", () => {
    expect(resolve([{ data: rowData("a", "2026-12-07", 3) }])).toEqual({
      type: "row",
      id: "a",
      day: "2026-12-07",
      edge: "top",
    });
    expect(resolve([{ data: rowData("a", "2026-12-07", 17) }])).toMatchObject({ edge: "bottom" });
  });

  it("reads a row's make-child zone as the child edge", () => {
    const data = { type: "row", id: "a", day: "2026-12-07", child: true };
    expect(resolve([{ data }])).toEqual({ type: "row", id: "a", day: "2026-12-07", edge: "child" });
  });

  it("prefers the innermost row, then the day", () => {
    const day = { data: { type: "day", day: "2026-12-09" } };
    expect(resolve([{ data: rowData("a", "2026-12-09", 3) }, day])).toMatchObject({
      type: "row",
      id: "a",
    });
    expect(resolve([day, { data: rowData("a", "2026-12-09", 3) }])).toMatchObject({ type: "row" });
    expect(resolve([day])).toEqual({ type: "day", day: "2026-12-09" });
  });

  it("is null over no target, or one it doesn't know", () => {
    expect(resolve([])).toBeNull();
    expect(resolve([{ data: { type: "other" } }])).toBeNull();
    expect(resolve([{ data: { type: "row", id: "a", day: "2026-12-07" } }])).toBeNull();
  });
});

describe("edgeSpeed", () => {
  // A region from y 100 to y 500.
  const at = (y: number) => edgeSpeed(y, 100, 500);

  it("doesn't scroll away from the edges", () => {
    expect(at(300)).toBe(0);
    expect(at(100 + EDGE)).toBe(0);
    expect(at(500 - EDGE)).toBe(0);
  });

  it("scrolls up near the top and down near the bottom, faster closer to the edge", () => {
    expect(at(100 + EDGE - 1)).toBe(-1);
    expect(at(100 + EDGE / 2)).toBe(-EDGE_SPEED / 2);
    expect(at(100)).toBe(-EDGE_SPEED);
    expect(at(500 - EDGE + 1)).toBe(1);
    expect(at(500 - EDGE / 2)).toBe(EDGE_SPEED / 2);
    expect(at(500)).toBe(EDGE_SPEED);
  });

  it("keeps full speed just past an edge, over the chrome, and stops further away", () => {
    expect(at(100 - EDGE)).toBe(-EDGE_SPEED);
    expect(at(500 + EDGE)).toBe(EDGE_SPEED);
    expect(at(100 - EDGE - 1)).toBe(0);
    expect(at(500 + EDGE + 1)).toBe(0);
  });
});

describe("watchDrags", () => {
  it("reports a task drag's start and its drop, and nothing else's", () => {
    const on = vi.fn();
    const stop = watchDrags(on);
    const monitor = vi.mocked(monitorForElements).mock.lastCall![0];
    const source = (data: Record<string, unknown>) => ({ source: { data } }) as never;

    expect(monitor.canMonitor?.(source(drag()))).toBe(true);
    expect(monitor.canMonitor?.(source({ type: "file" }))).toBe(false);
    monitor.onGenerateDragPreview?.(source(drag()));
    expect(on.mock.calls).toEqual([[true]]);
    monitor.onDrop?.(source(drag()));
    expect(on.mock.calls).toEqual([[true], [false]]);
    stop();
  });
});

describe("inChildZone", () => {
  const rect = { left: 100, top: 50, width: 400, height: 40 };

  it.each<[string, number, number, boolean]>([
    ["the right part, centred", 400, 70, true],
    ["just past the left part", 281, 70, true],
    ["the left part (the title)", 279, 70, false],
    ["the top edge", 400, 57, false],
    ["the bottom edge", 400, 83, false],
    ["just inside the edges", 400, 59, true],
  ])("%s", (_, x, y, want) => {
    expect(inChildZone(rect, x, y)).toBe(want);
  });
});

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

// The one drag mechanism (ADR 0007): @atlaskit/pragmatic-drag-and-drop wrapped as Svelte 5
// attachments plus a monitor, with typed source and target data: rows, and day cells for the
// calendar views (ADR 0020). #8 extends the data types with a make-child edge.

import {
  draggable,
  dropTargetForElements,
  monitorForElements,
} from "@atlaskit/pragmatic-drag-and-drop/adapter/element-adapter";
import { attachClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/attach-closest-edge";
import { extractClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/extract-closest-edge";
import type { Attachment } from "svelte/attachments";

/**
 * What is being dragged: task `id`, its own `day` (dayKey), the day of the cell (or list) the
 * drag started in (`from`), and whether it is done.
 */
export type DragData = { type: "task"; id: string; day: string; from: string; done: boolean };

/**
 * The data a drop target registers: a row, with the day of the cell (or list) it shows in, or a
 * day cell's empty area. #8 adds a make-child edge.
 */
export type DropData = { type: "row"; id: string; day: string } | { type: "day"; day: string };

/**
 * Resolved drop target passed to the monitor: a gap above or below a row (in the cell of `day`),
 * or a day cell's empty area; #8 adds edge "child".
 */
export type DropTarget =
  { type: "row"; id: string; day: string; edge: "top" | "bottom" } | { type: "day"; day: string };

const isDrag = (d: Record<string | symbol, unknown>): d is DragData =>
  d.type === "task" && typeof d.id === "string";

/**
 * Makes the element a draggable task while `canDrag()` holds. `ondrag` hears when its drag
 * starts (true) and ends, dropped or cancelled (false).
 */
export function draggableTask(o: {
  id: string;
  /** The task's own day (dayKey). */
  day: () => string;
  /** The day of the cell (or list) the row shows in (dayKey). */
  from: () => string;
  done: () => boolean;
  canDrag: () => boolean;
  ondrag?: (dragging: boolean) => void;
}): Attachment<HTMLElement> {
  return (element) =>
    draggable({
      element,
      canDrag: () => o.canDrag(),
      getInitialData: (): DragData => ({
        type: "task",
        id: o.id,
        day: o.day(),
        from: o.from(),
        done: o.done(),
      }),
      onDragStart: () => o.ondrag?.(true),
      onDrop: () => o.ondrag?.(false),
    });
}

/**
 * Whether the dragged task may land in the cell (or list) of `day` (dayKey). A completed task
 * only reorders within the cell of its own day (ADR 0020): dragged from the cell of the day it
 * was completed on, or onto another day, it has nowhere to land, so no indicator shows.
 */
export function canDrop(source: DragData, day: string): boolean {
  return !source.done || (source.from === source.day && day === source.day);
}

/**
 * Makes the element a drop target for task `id`, shown in the cell (or list) of `day`, resolving
 * the closest edge: top or bottom.
 */
export function taskDropTarget(o: { id: string; day: () => string }): Attachment<HTMLElement> {
  return (element) =>
    dropTargetForElements({
      element,
      // A task is not a target for itself: dropping it there changes nothing.
      canDrop: ({ source }) =>
        isDrag(source.data) && source.data.id !== o.id && canDrop(source.data, o.day()),
      getData: ({ input }) =>
        attachClosestEdge({ type: "row", id: o.id, day: o.day() } satisfies DropData, {
          element,
          input,
          allowedEdges: ["top", "bottom"],
        }),
    });
}

/**
 * Makes the element (a day cell's empty area) a drop target for day `day` (dayKey): a drop there
 * appends the task to the day.
 */
export function dayDropTarget(o: { day: () => string }): Attachment<HTMLElement> {
  return (element) =>
    dropTargetForElements({
      element,
      canDrop: ({ source }) => isDrag(source.data) && canDrop(source.data, o.day()),
      getData: (): DropData => ({ type: "day", day: o.day() }),
    });
}

/**
 * The target under the pointer, from the drop targets innermost first: the innermost row, read
 * with its closest edge, else the innermost day cell; null over neither.
 */
export function resolve(
  targets: readonly { data: Record<string | symbol, unknown> }[],
): DropTarget | null {
  for (const { data } of targets) {
    if (data.type !== "row" || typeof data.id !== "string" || typeof data.day !== "string") {
      continue;
    }
    const edge = extractClosestEdge(data);
    if (edge !== "top" && edge !== "bottom") return null;
    return { type: "row", id: data.id, day: data.day, edge };
  }
  for (const { data } of targets) {
    if (data.type === "day" && typeof data.day === "string") return { type: "day", day: data.day };
  }
  return null;
}

/** How close to a scroll region's top or bottom edge (px) a drag scrolls it. */
export const EDGE = 48;
/** The fastest a drag scrolls a region, in px per frame: at its edge and past it. */
export const EDGE_SPEED = 16;

/**
 * How far a region spanning `top`..`bottom` (viewport px) scrolls this frame with the pointer at
 * `y`: up (negative) or down within EDGE of an edge, faster closer to it, at full speed up to
 * EDGE past it (over the chrome around the region); 0 elsewhere.
 */
export function edgeSpeed(y: number, top: number, bottom: number): number {
  const ramp = (depth: number) => Math.ceil((EDGE_SPEED * Math.min(depth, EDGE)) / EDGE);
  if (y < top - EDGE || y > bottom + EDGE) return 0;
  if (y < top + EDGE) return -ramp(top + EDGE - y);
  if (y > bottom - EDGE) return ramp(y - (bottom - EDGE));
  return 0;
}

/**
 * Makes the element (a scroll region) scroll while a task is dragged near its top or bottom
 * edge: WebKit's native drag doesn't scroll an inner overflow. Frames run only while the pointer
 * is near an edge, reading its last place, so holding it there keeps scrolling and a drag
 * elsewhere costs nothing. The region's box is read once per drag: it doesn't move meanwhile.
 */
export const scrollOnDrag: Attachment<HTMLElement> = (element) => {
  let frame = 0;
  let box: DOMRect | null = null;
  let x = 0;
  let y = 0;
  const speed = () =>
    box && x >= box.left && x <= box.right ? edgeSpeed(y, box.top, box.bottom) : 0;
  const scroll = () => {
    const dy = speed();
    frame = dy === 0 ? 0 : requestAnimationFrame(scroll);
    if (dy !== 0) element.scrollTop += dy;
  };
  const follow = (input: { clientX: number; clientY: number }) => {
    ({ clientX: x, clientY: y } = input);
    if (frame === 0 && speed() !== 0) frame = requestAnimationFrame(scroll);
  };
  const stop = () => {
    cancelAnimationFrame(frame);
    frame = 0;
    box = null;
  };
  const unmonitor = monitorForElements({
    canMonitor: ({ source }) => isDrag(source.data),
    onDragStart: ({ location }) => {
      box = element.getBoundingClientRect();
      follow(location.current.input);
    },
    onDrag: ({ location }) => follow(location.current.input),
    onDrop: stop,
  });
  return () => {
    stop();
    unmonitor();
  };
};

/** A target's identity for the hover dedupe: type, ID, day and edge. */
function key(t: DropTarget | null): string {
  if (!t) return "";
  return t.type === "row" ? `row|${t.id}|${t.day}|${t.edge}` : `day|${t.day}`;
}

/**
 * Watches task drags: `onHover` with the current target (null outside any), `onDrop` with the
 * source and the target (null for a cancelled drop). Returns the cleanup.
 * `onHover` is called only when the target changes, so moving over a row costs nothing.
 */
export function monitorTasks(o: {
  onHover(target: DropTarget | null): void;
  onDrop(source: DragData, target: DropTarget | null): void;
}): () => void {
  let last: DropTarget | null = null;
  const hover = (target: DropTarget | null) => {
    if (key(target) === key(last)) return;
    last = target;
    o.onHover(target);
  };
  return monitorForElements({
    canMonitor: ({ source }) => isDrag(source.data),
    onDrag: ({ location }) => hover(resolve(location.current.dropTargets)),
    onDropTargetChange: ({ location }) => hover(resolve(location.current.dropTargets)),
    onDrop: ({ source, location }) => {
      hover(null);
      if (isDrag(source.data)) o.onDrop(source.data, resolve(location.current.dropTargets));
    },
  });
}

/**
 * Calls on(true) when a task drag starts and on(false) when it ends. Returns the cleanup.
 * The start is heard at the native dragstart (onGenerateDragPreview): onDragStart comes a frame
 * later, and a swipe in between would page under the held row.
 */
export function watchDrags(on: (dragging: boolean) => void): () => void {
  return monitorForElements({
    canMonitor: ({ source }) => isDrag(source.data),
    onGenerateDragPreview: () => on(true),
    onDrop: () => on(false),
  });
}

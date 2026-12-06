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
// attachments plus a monitor, with typed source and target data: rows (with a make-child zone,
// ADR 0019), and day cells for the calendar views (ADR 0020).

import {
  draggable,
  dropTargetForElements,
  monitorForElements,
} from "@atlaskit/pragmatic-drag-and-drop/adapter/element-adapter";
import { attachClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/attach-closest-edge";
import { extractClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/extract-closest-edge";
import { preserveOffsetOnSource } from "@atlaskit/pragmatic-drag-and-drop/utils/preserve-offset-on-source";
import { setCustomNativeDragPreview } from "@atlaskit/pragmatic-drag-and-drop/utils/set-custom-native-drag-preview";
import type { Attachment } from "svelte/attachments";

/**
 * What is being dragged: task `id`, its own `day` (dayKey), the day of the cell (or list) the
 * drag started in (`from`), and whether it is done.
 */
export type DragData = { type: "task"; id: string; day: string; from: string; done: boolean };

/**
/**
 * The data a drop target registers: a row, with the day of the cell (or list) it shows in and
 * `child` set when the pointer is over its make-child zone (otherwise the closest edge is
 * attached), or a day cell's empty area.
 */
export type DropData =
  { type: "row"; id: string; day: string; child?: true } | { type: "day"; day: string };

/**
 * Resolved drop target passed to the monitor: a gap above or below a row (in the cell of `day`),
 * or "child" (make the dragged task the row's last subtask, ADR 0019), or a day cell's empty area.
 */
export type DropTarget =
  | { type: "row"; id: string; day: string; edge: "top" | "bottom" | "child" }
  | { type: "day"; day: string };

const isDrag = (d: Record<string | symbol, unknown>): d is DragData =>
  d.type === "task" && typeof d.id === "string";

/**
 * Makes the element a draggable task while `canDrag()` holds. `ondrag` hears when its drag
 * starts (true) and ends, dropped or cancelled (false). `carries()` lists the elements that move
 * with it (a parent's subtask rows): the drag preview then shows the element and them as one
 * block; with none it is the browser's own preview of the element.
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
  carries?: () => HTMLElement[];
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
      onGenerateDragPreview: ({ nativeSetDragImage, location }) => {
        const rows = o.carries?.() ?? [];
        if (rows.length === 0) return;
        setCustomNativeDragPreview({
          nativeSetDragImage,
          getOffset: preserveOffsetOnSource({ element, input: location.current.input }),
          render: ({ container }) => {
            container.append(block(element, rows));
          },
        });
      },
      onDragStart: () => o.ondrag?.(true),
      onDrop: () => o.ondrag?.(false),
    });
}

/**
 * A copy of `element` with `rows` below it, as wide as `element`, on the surface colour: the
 * drag preview of a block. Copies keep their classes (and so their styles) but not their IDs.
 */
function block(element: HTMLElement, rows: HTMLElement[]): HTMLElement {
  const box = document.createElement("div");
  box.style.width = `${element.getBoundingClientRect().width}px`;
  box.style.background = "var(--surface)";
  box.style.listStyle = "none";
  for (const el of [element, ...rows]) {
    const copy = el.cloneNode(true) as HTMLElement;
    copy.removeAttribute("id");
    for (const inner of copy.querySelectorAll("[id]")) inner.removeAttribute("id");
    box.append(copy);
  }
  return box;
}

/**
 * The make-child zone of a row's rect: its right part (from `CHILD_X` of its width), away from
 * the top and bottom edges (`CHILD_Y` of its height each), which stay the gaps above and below.
 */
const CHILD_X = 0.45;
const CHILD_Y = 0.2;

/** Whether the point (`x`, `y`) is in the make-child zone of a row at `rect`. */
export function inChildZone(
  rect: { left: number; top: number; width: number; height: number },
  x: number,
  y: number,
): boolean {
  const rx = (x - rect.left) / rect.width;
  const ry = (y - rect.top) / rect.height;
  return rx > CHILD_X && ry > CHILD_Y && ry < 1 - CHILD_Y;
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
 * Makes the element a drop target for task `id`, a row at `depth` shown in the cell (or list) of
 * `day`, resolving the closest edge: top or bottom. `accepts(source)` says whether the dragged
 * task `source` may land under this row's parent here (tree.ts mayNest: already its subtask, or
 * it has no subtasks of its own, doesn't repeat and the parent is not done, ADR 0019). On a
 * top-level row it adds the make-child zone ("child": the row's last subtask); a subtask row's
 * edges are gaps between that parent's subtasks, so the row is no target at all for a task it
 * doesn't accept.
 */
export function taskDropTarget(o: {
  id: string;
  day: () => string;
  depth: 0 | 1;
  accepts: (source: string) => boolean;
}): Attachment<HTMLElement> {
  return (element) =>
    dropTargetForElements({
      element,
      // A task is not a target for itself: dropping it there changes nothing.
      canDrop: ({ source }) =>
        isDrag(source.data) &&
        source.data.id !== o.id &&
        canDrop(source.data, o.day()) &&
        (o.depth === 0 || o.accepts(source.data.id)),
      getData: ({ input, source }) => {
        const data: DropData = { type: "row", id: o.id, day: o.day() };
        if (
          o.depth === 0 &&
          isDrag(source.data) &&
          inChildZone(element.getBoundingClientRect(), input.clientX, input.clientY) &&
          o.accepts(source.data.id)
        ) {
          return { ...data, child: true };
        }
        return attachClosestEdge(data, { element, input, allowedEdges: ["top", "bottom"] });
      },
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
 * with its make-child zone or closest edge, else the innermost day cell; null over neither.
 */
export function resolve(
  targets: readonly { data: Record<string | symbol, unknown> }[],
): DropTarget | null {
  for (const { data } of targets) {
    if (data.type !== "row" || typeof data.id !== "string" || typeof data.day !== "string") {
      continue;
    }
    if (data.child === true) return { type: "row", id: data.id, day: data.day, edge: "child" };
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
 * Watches task drags: `onStart` with the source, `onHover` with the current target (null outside
 * any), `onDrop` with the source and the target (null for a cancelled drop). Returns the cleanup.
 * `onHover` is called only when the target changes, so moving over a row costs nothing.
 */
export function monitorTasks(o: {
  onStart?(source: DragData): void;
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
    onDragStart: ({ source }) => {
      if (isDrag(source.data)) o.onStart?.(source.data);
    },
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

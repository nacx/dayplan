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
// attachments plus a monitor, with typed source and target data. Later features extend the data
// types: #11 day-cell targets.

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

/** What is being dragged. */
export type DragData = { type: "task"; id: string };

/**
 * The data a drop target registers: a row, with `child` set when the pointer is over its
 * make-child zone (otherwise the closest edge is attached). #11 adds { type: "day"; day }.
 */
export type DropData = { type: "row"; id: string; child?: true };

/**
 * Resolved drop target passed to the monitor: a gap above or below a row, or "child" (make the
 * dragged task the row's last subtask, ADR 0019); #11 adds { type: "day"; day }.
 */
export type DropTarget = { type: "row"; id: string; edge: "top" | "bottom" | "child" };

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
  canDrag: () => boolean;
  ondrag?: (dragging: boolean) => void;
  carries?: () => HTMLElement[];
}): Attachment<HTMLElement> {
  return (element) =>
    draggable({
      element,
      canDrag: () => o.canDrag(),
      getInitialData: (): DragData => ({ type: "task", id: o.id }),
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
 * Makes the element a drop target for task `id`, a row at `depth`, resolving the closest edge:
 * top or bottom. `accepts(source)` says whether the dragged task `source` may become a subtask
 * here (it has no subtasks of its own and the parent is not done, ADR 0019). On a top-level row
 * it adds the make-child zone ("child": the row's last subtask); a subtask row's edges are gaps
 * between that parent's subtasks, so the row is no target at all for a task it doesn't accept.
 */
export function taskDropTarget(o: {
  id: string;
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
        (o.depth === 0 || o.accepts(source.data.id)),
      getData: ({ input, source }) => {
        const data: DropData = { type: "row", id: o.id };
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

/** The target under the pointer: the innermost drop target, read with its closest edge. */
function resolve(
  targets: readonly { data: Record<string | symbol, unknown> }[],
): DropTarget | null {
  const data = targets[0]?.data;
  if (data?.type !== "row" || typeof data.id !== "string") return null;
  if (data.child === true) return { type: "row", id: data.id, edge: "child" };
  const edge = extractClosestEdge(data);
  if (edge !== "top" && edge !== "bottom") return null;
  return { type: "row", id: data.id, edge };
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
    if (target?.id === last?.id && target?.edge === last?.edge) return;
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

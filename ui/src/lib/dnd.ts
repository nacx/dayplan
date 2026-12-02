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
// types: #8 a make-child edge, #11 day-cell targets.

import {
  draggable,
  dropTargetForElements,
  monitorForElements,
} from "@atlaskit/pragmatic-drag-and-drop/adapter/element-adapter";
import { attachClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/attach-closest-edge";
import { extractClosestEdge } from "@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge/extract-closest-edge";
import type { Attachment } from "svelte/attachments";

/** What is being dragged. */
export type DragData = { type: "task"; id: string };

/** The data a drop target registers. #8 adds a make-child edge, #11 { type: "day"; day }. */
export type DropData = { type: "row"; id: string };

/**
 * Resolved drop target passed to the monitor: a gap above or below a row, or "child" (make the
 * dragged task the row's last subtask, ADR 0019); #11 adds { type: "day"; day }.
 */
export type DropTarget = { type: "row"; id: string; edge: "top" | "bottom" | "child" };

const isDrag = (d: Record<string | symbol, unknown>): d is DragData =>
  d.type === "task" && typeof d.id === "string";

/**
 * Makes the element a draggable task while `canDrag()` holds. `ondrag` hears when its drag
 * starts (true) and ends, dropped or cancelled (false).
 */
export function draggableTask(o: {
  id: string;
  canDrag: () => boolean;
  ondrag?: (dragging: boolean) => void;
}): Attachment<HTMLElement> {
  return (element) =>
    draggable({
      element,
      canDrag: () => o.canDrag(),
      getInitialData: (): DragData => ({ type: "task", id: o.id }),
      onDragStart: () => o.ondrag?.(true),
      onDrop: () => o.ondrag?.(false),
    });
}

/** Makes the element a drop target for task `id`, resolving the closest edge: top or bottom. */
export function taskDropTarget(o: { id: string }): Attachment<HTMLElement> {
  return (element) =>
    dropTargetForElements({
      element,
      // A task is not a target for itself: dropping it there changes nothing.
      canDrop: ({ source }) => isDrag(source.data) && source.data.id !== o.id,
      getData: ({ input }) =>
        attachClosestEdge({ type: "row", id: o.id } satisfies DropData, {
          element,
          input,
          allowedEdges: ["top", "bottom"],
        }),
    });
}

/** The target under the pointer: the innermost drop target, read with its closest edge. */
function resolve(
  targets: readonly { data: Record<string | symbol, unknown> }[],
): DropTarget | null {
  const data = targets[0]?.data;
  if (data?.type !== "row" || typeof data.id !== "string") return null;
  const edge = extractClosestEdge(data);
  if (edge !== "top" && edge !== "bottom") return null;
  return { type: "row", id: data.id, edge };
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
    if (target?.id === last?.id && target?.edge === last?.edge) return;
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

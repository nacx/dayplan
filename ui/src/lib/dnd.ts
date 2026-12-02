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

import type { Attachment } from "svelte/attachments";

/** What is being dragged. */
export type DragData = { type: "task"; id: string };

/** The data a drop target registers. #8 adds a make-child edge, #11 { type: "day"; day }. */
export type DropData = { type: "row"; id: string };

/** Resolved drop target passed to the monitor; #8 adds edge "child", #11 adds { type: "day"; day }. */
export type DropTarget = { type: "row"; id: string; edge: "top" | "bottom" };

/** Makes the element a draggable task while `canDrag()` holds. */
export function draggableTask(o: { id: string; canDrag: () => boolean }): Attachment<HTMLElement> {
  throw new Error("not implemented");
}

/** Makes the element a drop target for task `id`, resolving the closest edge: top or bottom. */
export function taskDropTarget(o: { id: string }): Attachment<HTMLElement> {
  throw new Error("not implemented");
}

/**
 * Watches task drags: `onHover` with the current target (null outside any), `onDrop` with the
 * source and the target (null for a cancelled drop). Returns the cleanup.
 */
export function monitorTasks(o: {
  onHover(target: DropTarget | null): void;
  onDrop(source: DragData, target: DropTarget | null): void;
}): () => void {
  throw new Error("not implemented");
}

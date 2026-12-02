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

// Prediction-only mirror of the link rules in internal/domain/link.go (ADR 0018): how a task is
// blocked (domain.Blocked) and how a link reads from each of its tasks (domain.Link.Role). The
// core is the authority: these only predict what it will answer, so the view changes at once.
import { create } from "@bufbuild/protobuf";
import {
  LinkKind,
  LinkRole,
  Phase,
  TaskLinkSchema,
  type Task,
  type TaskLink,
} from "../gen/dayplan/v1/planner_pb";

/** How each link role reads from the task, in the order the link groups are shown. */
export const LINK_GROUPS = [
  { role: LinkRole.BLOCKED_BY, label: "Blocked by" },
  { role: LinkRole.BLOCKS, label: "Blocks" },
  { role: LinkRole.DEPENDS_ON, label: "Depends on" },
  { role: LinkRole.NEEDED_BY, label: "Needed by" },
] as const;

/** The label of a link role ("Blocked by", …), or "" when unspecified. */
export function roleLabel(role: LinkRole): string {
  return LINK_GROUPS.find((g) => g.role === role)?.label ?? "";
}

/**
 * Whether task `t` is blocked in `view`: domain.Blocked over its live links. A BLOCKED_BY link
 * blocks while its prerequisite is in the view and not done. The store keeps every live other
 * end of its tasks' links (snapshot `related` tasks), so a prerequisite missing from the view is
 * deleted, or about to be, and doesn't block. Use this, not `Task.blocked`: the server's value is
 * not predicted (completing a blocker doesn't touch its dependents in the view).
 */
export function isBlocked(t: Task, view: ReadonlyMap<string, Task>): boolean {
  return t.links.some((l) => {
    if (l.role !== LinkRole.BLOCKED_BY) return false;
    const prereq = view.get(l.taskId);
    return !!prereq && prereq.phase !== Phase.DONE;
  });
}

/**
 * The view after linking `dependent` to `prereq` with `kind`, as LinkTasks: any link between the
 * two (either kind or direction) is replaced, on both tasks. Unchanged when either task is
 * missing, they are the same task or the kind is unspecified (the core rejects those).
 */
export function predictLink(
  view: Map<string, Task>,
  dependent: string,
  prereq: string,
  kind: LinkKind,
): Map<string, Task> {
  const d = view.get(dependent);
  const p = view.get(prereq);
  if (!d || !p || dependent === prereq || kind === LinkKind.UNSPECIFIED) return view;
  const hard = kind === LinkKind.BLOCKED_BY;
  const next = new Map(view);
  next.set(dependent, withLink(d, prereq, hard ? LinkRole.BLOCKED_BY : LinkRole.DEPENDS_ON));
  next.set(prereq, withLink(p, dependent, hard ? LinkRole.BLOCKS : LinkRole.NEEDED_BY));
  return next;
}

/**
 * The view after unlinking tasks `a` and `b`, as UnlinkTasks: the link between them goes, whatever
 * its kind or direction. Unchanged when neither task has one.
 */
export function predictUnlink(view: Map<string, Task>, a: string, b: string): Map<string, Task> {
  let next = view;
  for (const [id, other] of [
    [a, b],
    [b, a],
  ]) {
    const t = view.get(id);
    if (!t?.links.some((l) => l.taskId === other)) continue;
    if (next === view) next = new Map(view);
    next.set(id, { ...t, links: t.links.filter((l) => l.taskId !== other) });
  }
  return next;
}

/** `t` with its link to `other` (if any) replaced by one with `role`, kept in the core's order. */
function withLink(t: Task, other: string, role: LinkRole): Task {
  const links = t.links.filter((l) => l.taskId !== other);
  links.push(create(TaskLinkSchema, { taskId: other, role }));
  return { ...t, links: links.sort(byRoleThenId) };
}

/** The order of Task.links: by role, then by the other task's ID. */
function byRoleThenId(a: TaskLink, b: TaskLink): number {
  return a.role - b.role || (a.taskId < b.taskId ? -1 : a.taskId > b.taskId ? 1 : 0);
}

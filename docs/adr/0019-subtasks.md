<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 19. Subtasks: one level, cascades in the core

**Status:** accepted (2026-12-02), refines [0017](0017-explicit-neighbour-moves.md) and amends
[0013](0013-undo-steps.md); amended by [0025](0025-status-notes-and-reopen-restore.md): a reopen cascade restores each task's earlier
status; amended by [0033](0033-remote-merge-and-effective-state.md): parents are effective (normalized on
read), and a merged violation never fails a command that didn't create it

**Context.** Tasks can be broken into subtasks. The data model already had a parent and a rank
scoped to (day, parent), but no command set a parent and the UI hid subtasks. A subtask lives on
its parent's day, so a change to a parent (moving it to another day, completing, reopening or
deleting it) changes its subtasks too, and each of those is still one user intent with one undo
step. Several clients undo independently, so an undo can meet a tree another client has changed
since. Whether a parent's subtasks are shown is a view preference the user wants kept across
restarts, but it is not a change they expect to undo.

**Decision.**
- **One level.** A subtask's parent is a live top-level task on the same day; a subtask has no
  subtasks. A done parent has no open subtasks. A deleted parent leaves no live subtasks.
- **Intent commands.** `NestTask` (make a task the last subtask of another) and `UnnestTask` (make
  a subtask top-level, right after its former parent) are intent RPCs whose position the core
  computes (ADR 0011). `AddTask` takes an optional parent. Nesting under a done parent, a subtask
  or with a task that has subtasks is `FAILED_PRECONDITION`; an unknown or deleted parent is too,
  since `NOT_FOUND` stays for the task a request is about.
- **Positional moves (refines 0017).** `MoveTask` takes an optional `parent_task_id` with explicit
  presence: unset keeps the current parent, empty means the top level, an ID places the task under
  that parent. Neighbours are the live siblings of (day, parent); a parent fixes the day. A move of
  a parent to another day rewrites the parent and every subtask (they take the new day and keep
  their ranks), so a move is no longer always one row. The UI still reads drops into explicit
  neighbours and a parent; Nest/Unnest are the keyboard intents.
- **Cascades in one place.** `Service.tree` widens every recorded command's step: a top-level
  task's day change carries its subtasks; completing it completes its open subtasks and marks them
  `completed_with_parent`; reopening it reopens exactly those; deleting it deletes its subtasks;
  reopening a subtask of a done parent reopens the parent. Each is one undo step. Finishing the
  last subtask does not complete the parent. Commands describe only their direct change; future
  commands (scheduling) get the cascades by going through `apply`. *(Amended by ADR 0025: every
  task a cascade reopens gets back the status it was completed from, with its note, not To do.)*
- **Invariants on every write.** `apply` runs `checkTree` for commands, undo and redo alike, next
  to the link cycle check (ADR 0018). An undo or redo whose result would break the tree (another
  client nested under the moved parent, completed or deleted it) is `FAILED_PRECONDITION` and keeps
  its step.
- **Collapsed is view state.** `collapsed` is stored and streamed, set only by `SetCollapsed` and
  by `NestTask` (which expands the new parent). `SetCollapsed` records no undo step, doesn't seal
  the history and doesn't end a move or edit run; undo and redo keep each task's current
  `collapsed` instead of restoring an old one.
- **Undo merging (amends 0013).** When steps coalesce, the merged step is the union of their
  before/after maps: the oldest before and the newest after of each task. A run of moves of a
  parent that crosses a day boundary then undoes as one step with every subtask.
- **Responses.** Commands that can change more than one task (complete, uncomplete, start, stop,
  move, nest, unnest) return `upserted`, the task and every subtask or parent they changed, and
  `DeleteTask` returns `removed_ids`, so an optimistic UI reconciles the whole step.

*(Amended by ADR 0033: after a merge, stored parents may form a cycle, nest two levels, or point
at a task that isn't live or is on another day. The graph holds the effective parents: taken
oldest position stamp first, a parent that would break one of these rules is ignored and the task
shows top-level on its own day; a command that writes the task stores that effective value. A
done parent with an open subtask that a merge left fails no command that didn't create that pair:
moving the parent (the subtask carried) or editing either passes, nesting another open task under a
done parent still fails.)*

**Consequences.** Every structural rule and cascade is enforced and tested in the core; the UI
keeps a prediction-only mirror of the cascades (`ui/src/lib/subtasks.ts`) and its own reading of
drops and keys. Undo can now be refused when another client changed the tree, as for link cycles;
single-window use never meets it. A recurring task's subtasks are left to scheduling, which must
call `Service.tree` rather than repeat the cascades.

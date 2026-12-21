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

# 13. Undo history as before/after steps

**Status:** accepted (2026-12-01), refines [0005](0005-commands-and-undo.md); amended
(2026-12-02) for priority runs, move runs and sealing; amended by [0019](0019-subtasks.md)
(merged steps are a union, view state records no step) and [0020](0020-calendar-views.md)
(same-session move steps merge their after states by union); amended by
[0029](0029-sync-model.md) (undo stays per device); amended (2026-12-19) for remote drops by kind
and shared entity; amended by [0041](0041-android-editing-and-targeted-undo.md) (each step
knows its commit revision; `UndoAt` undoes only a named step)

**Context.** ADR 0005 puts a bounded per-client undo/redo stack in the core, phrased as commands
with `Do` and `Undo`. Every mutation built so far, and the planned move, nest and postpone, changes
whole `domain.Task` values. Writing an `Undo` per command would repeat the same logic many times,
each copy needing its own tests. Notes are saved as the user types, so one editing session sends
many updates that the user thinks of as one change.

**Decision.**
- An undo **step** records, for every task a command touched, its state before and after the
  command. A missing state means the task is absent (not created yet, or deleted). Do applies the
  "after" states, Undo applies the "before" states; both go through the same `Service.apply` path
  as any command (persist, update memory, publish).
- Each `ClientID` has its own undo and redo stacks, capped at **100** steps. At most **64** client
  histories are kept; beyond that the least recently used one is evicted. Memory stays bounded
  whatever client IDs are sent.
- A new step clears the redo stack. Consecutive steps of one client **coalesce** into one step
  only when they have the same kind and the same task, there is nothing to redo, and the history
  is not sealed:
  - updates also need the same non-empty **edit session** (a notes-editing session);
  - moves also need the same non-empty **move session** (a keyboard run of moves), so a move and
    an edit never merge, even with the same session string;
  - priority changes need nothing more (pressing `p` three times is one change);
  - any other kind never coalesces.
- Undo and redo **seal** the history, so the next step never merges into an older one. Any other
  step, an undo or a redo ends a run.
- Undo or redo with an empty stack succeeds, changes nothing, publishes nothing and returns the
  current revision. If the store fails, the step stays where it was.
- Commands that change nothing (completing a done task) record no step and keep the revision.
- Deletes stay soft, so undoing a delete is an upsert of the "before" state.
- *Amended by [0019](0019-subtasks.md):* a step can hold many tasks (a parent and its subtasks),
  so merging takes the union of the two steps' tasks: the oldest "before" and the newest "after" of
  each. `SetCollapsed` is view state: it records no step and doesn't seal, and undo and redo keep
  each task's current `collapsed`.
- *Amended by [0029](0029-sync-model.md), remote changes:* history stays on its replica and
  is never synced. When `ApplyRemote` merges a batch, it drops steps from every client's undo and
  redo stacks on this replica:
  - every step holding an entity whose stored register the batch changed (`RemoteResult.Changed`,
    which includes a winning write with the same value);
  - then, in the same client's history, every step that shares an entity with a dropped step,
    until nothing else matches. Steps hold whole values, so undoing a kept neighbour would
    otherwise silently revert the dropped step's change too.

  Entities match by kind: a task, a link pair, a series, or a task's reminder. A reminder change
  never drops a step that holds only the task's values. Writes that lose the merge drop nothing,
  and neither do tasks whose visible state moves only through normalization: undoing those
  overwrites no other device's write. The drop happens under the merge's lock, keeps the order of
  the remaining steps and seals a history it changed. The UI's undo mirror drops the same way for
  the tasks and series a `sync:<replica>` change event lists.

**Consequences.** New commands get undo and redo for free by building their step. Undo restores
this client's "before" state even if another client changed the task since: it is a write like any
other, and merging is out of scope. Histories are in memory and lost on restart, as in ADR 0005.

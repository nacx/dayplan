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

**Status:** accepted (2026-12-01), refines [0005](0005-commands-and-undo.md)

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
- A new step clears the redo stack. Consecutive updates of the same task by the same client with
  the same non-empty **edit session** coalesce into one step (a notes-editing session).
- Undo or redo with an empty stack succeeds, changes nothing, publishes nothing and returns the
  current revision. If the store fails, the step stays where it was.
- Commands that change nothing (completing a done task) record no step and keep the revision.
- Deletes stay soft, so undoing a delete is an upsert of the "before" state.

**Consequences.** New commands get undo and redo for free by building their step. Undo restores
this client's "before" state even if another client changed the task since: it is a write like any
other, and merging is out of scope. Histories are in memory and lost on restart, as in ADR 0005.

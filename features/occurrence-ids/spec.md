# Deterministic IDs for generated recurring occurrences
Source: ADR 0029 (`docs/adr/0029-sync-model.md`, "Generated IDs are deterministic"), mobile roadmap feature 2 · Size: small · Format: lean

## Problem
When a recurring occurrence is completed, set to Done, or deleted (skipped), the planner generates the
series' next occurrence (with copies of its subtasks) under fresh random IDs. Once replicas sync
(ADR 0029), two devices that complete the same occurrence while offline would each create a different
next occurrence, leaving two open occurrences of one series. If both devices give the generated task the
same ID, their writes merge into one task instead.

## Goals
- The successor generated from an occurrence gets an ID computed only from the series ID and the
  occurrence's ID, and each copied subtask gets an ID computed only from the successor's ID and the
  subtask it was copied from. Any replica, on any app version, computes the same IDs.
- Generation stays a single command that always succeeds as it does today, including when the derived ID
  was used before.
- The derivation (namespace and seed layout) is documented in the ADRs and frozen forever.

## Non-goals
- `ApplyRemote`, effective-state normalization or repairing two open occurrences (feature 3).
- Per-device undo (feature 4), sync transport and pairing.
- Rewriting the IDs of occurrences generated before this change (no migration).
- Any API or proto change. The UI still doesn't predict the generated occurrence.
- Making other client-chosen IDs (`AddTask.task_id`, `SetRecurrence.series_id`) deterministic.

## Behavior
- **Triggers are unchanged.** `CompleteTask`, `SetPhase` to Done and `DeleteTask` on the open occurrence
  of an active series still generate. Nothing else generates.
- **Successor ID:** `successor = D(series ID, occurrence ID)`.
- **Subtask ID:** each copied subtask gets `D'(successor ID, template subtask ID)`. The template subtask is
  the live subtask of the occurrence being completed or deleted that it is copied from.
- **The derivation.** Both functions are name-based UUIDs (version 5) under one fixed dayplan namespace
  UUID. They are written as canonical lower-case UUID strings, like every other ID, and never change once
  shipped. The exact namespace and byte layout are fixed in design and recorded in the ADR.
- **When a derived ID was used before by a deleted task** (soft-deleted, for example by undoing the
  generating command), generation brings that task back alive under the same ID:
  - Its content is copied afresh, exactly as a new occurrence would be: current template, the day
    computed now, rank, status To do.
  - It keeps its original `created_at`.
  - Copied subtasks follow the same rule under their own derived IDs. Subtasks of the earlier generation
    that have no counterpart in the current template stay deleted.
- **When a derived ID is already a live task,** that task is left untouched, and the generated task (or
  subtask) gets a random ID as today. The command succeeds.
- **The rest of generation is unchanged:** copied links, the series' open pointer, undo and redo
  replaying the recorded step with the same IDs, and change events and responses carrying the task.
- **Existing data is left alone.** Tasks generated before the change keep their IDs. An open occurrence
  that has a random ID still generates a deterministic successor.

## Acceptance criteria
"Two replicas" means two independent planner instances (separate stores) seeded with identical series and
tasks, IDs included, and the same clock.

- **AC-1 Complete is deterministic across replicas**
  Given two replicas with the same series R whose open occurrence X has two subtasks
  When `CompleteTask(X)` runs on each
  Then the successor has the same ID on both, and each copied subtask has the same ID on both, matched by
  the subtask it was copied from.
- **AC-2 SetPhase Done is deterministic**
  Given the AC-1 setup
  When `SetPhase(X, Done)` runs on one replica and `CompleteTask(X)` on the other
  Then the successor and subtask IDs are equal across the two.
- **AC-3 Delete (skip) is deterministic and matches complete**
  Given the AC-1 setup
  When `DeleteTask(X)` runs on one replica and `CompleteTask(X)` on the other
  Then the successor and subtask IDs are equal across the two.
- **AC-4 IDs are well-formed and new**
  Given an occurrence X is completed
  When the successor and its subtasks are returned in the response's `upserted` and in the change event
  Then each ID is a canonical lower-case version-5 UUID, and none equals X's ID, R's ID or a template
  subtask's ID.
- **AC-5 The chain continues deterministically**
  Given the AC-1 setup, and the successor S is completed on both replicas
  Then S's successor has the same ID on both, and it differs from S and from X.
- **AC-6 A new series over the same task starts a new lineage**
  Given X is completed in series R (creating S), X is reopened, R is stopped, and `SetRecurrence` on X
  creates series R2 with X as its open occurrence
  When X is completed
  Then the command succeeds, the new successor's ID differs from S's ID, and S is unchanged.
- **AC-7 Undo, then generate again, revives the same ID**
  Given X is completed (creating S with subtasks), and the completion is undone
  When X is completed again (or deleted) at a later time
  Then the successor has S's ID and is live, with content copied afresh from X's current state (current
  title and subtasks, the day computed from the new time, status To do), and with S's original
  `created_at`. Copied subtasks of the current template have their derived IDs and are live. A subtask
  from the first generation that has no counterpart in the current template stays deleted. The series'
  open occurrence is S.
- **AC-8 Undo and redo of generation are unchanged**
  Given X is completed (creating S)
  When the step is undone and then redone
  Then undo removes S and its subtasks and the series' open occurrence is X again; redo brings back S and
  its subtasks with the same IDs and makes S the open occurrence.
- **AC-9 A live task with the derived ID is never touched**
  Given a replica where a live, unrelated task L already has the ID that completing X would derive (for
  example, L added with `AddTask.task_id` set to the successor ID that another replica derived)
  When X is completed
  Then the command succeeds, the successor gets a different ID, L is unchanged, and the series' open
  occurrence is the new successor.
- **AC-10 A live task with a derived subtask ID is never touched**
  Given a live task holds the ID that a copied subtask would derive
  When X is completed
  Then the command succeeds, that subtask copy gets a different ID, the live task is unchanged, and the
  other subtask copies keep their derived IDs.
- **AC-11 Pre-existing data keeps its IDs**
  Given a database whose open occurrence O was generated before this change, with a random ID
  When the planner is upgraded and O is completed
  Then O and every other existing task keep their IDs, and O's successor gets the derived ID.
- **AC-12 The derivation is documented and frozen**
  ADR 0029 and ADR 0022 state the namespace UUID, the seed layout for successors and subtasks, the
  revive rule and the random fallback, and say that the derivation never changes. A test pins the
  derived IDs for a fixed input (golden values), so an accidental change fails the build.

## Edge cases & errors
- The series ends (no day left): nothing is generated (unchanged) → no AC needed beyond existing tests.
- Undo then complete again: revive the same ID → AC-7.
- Stop, then a new series over the same task: new lineage → AC-6.
- The derived ID is a live task, for the successor or for a subtask: random fallback → AC-9, AC-10.
- Reopening X while S is open, then completing X again: generates nothing (X isn't the open occurrence) →
  unchanged, covered by existing tests.
- Completing an older, non-open occurrence: generates nothing → unchanged.
- Two replicas generating with different local "today", rank or clocks: same IDs. Field values that
  differ are merged per group by sync → feature 3 / ADR 0029, out of scope.
- Hash collisions with random IDs: negligible (UUIDv5 vs v7 version bits differ); handled by AC-9 anyway.

## Open questions
None.

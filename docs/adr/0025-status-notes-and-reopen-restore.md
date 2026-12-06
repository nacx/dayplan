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

# 25. Status notes, the Blocked status and reopen restore

**Status:** accepted (2026-12-06), amends [0018](0018-task-links.md), [0019](0019-subtasks.md)
and [0022](0022-recurring-series.md)

**Context.** A task could only be blocked by another task, through a `blocks` link, so a blocker
outside the app (a person, a review, an outside event) needed a placeholder task. The waiting
statuses (#35) said *that* a task waits, but not *on what*. The user chose a generic model over a
blocker-specific one (#28): Blocked becomes a status, and any status can carry one short note.
The note has to stay right over time: it describes the status it was written for, so a new status
must drop it, but completing a task is not a new judgement about it, and reopening it should give
back what it was. Until now reopening always returned To do (task-statuses), which loses a waiting
status as well. Every change must stay one optimistic intent with one undo step (ADR 0013), across
several clients.

**Decision.**
- **Blocked is a phase.** `PHASE_BLOCKED` (7) is an open status like the waiting ones: it carries
  over, counts as pending and never generates a recurring occurrence. It counts toward the task's
  own derived `blocked` state (amends 0018), but it never blocks other tasks: dependents are
  blocked only through `blocks` links.
- **The status note is a task field.** `domain.Task.StatusNote` (`Task.status_note` in the API,
  the `status_note` column) is one line of at most 200 code points, trimmed; empty means none.
  Unlike reminders (ADR 0024), it is not a separate entity: it is part of the task's state, is
  never delivered or consumed, and must come back exactly with the status on undo, which whole
  task values in undo steps (ADR 0013) already do. The limit and the one-line rule (no `\r`, `\n`,
  `\v`, `\f`, U+0085, U+2028, U+2029) are checked by protovalidate (`max_len` and a CEL rule) and
  again in the core (`validStatusNote`, counting code points as sent, before trimming). The `/`
  filter doesn't match it, and a recurring occurrence doesn't copy it.
- **The note's lifetime.** An explicit status clears the note (`WithPhase` to any open status:
  `SetPhase`, `StartTask`, `StopTask`, a status picked on a done task). Completing keeps it, and
  reopening keeps it.
- **Reopen restores.** Completing an open task records the phase it had (`ReopenPhase`, the
  `reopen_phase` column; output-only `Task.reopen_phase`, set only while the task is done).
  Completing a done task keeps the recorded phase. Reopening sets the phase back to the recorded
  one and resets it; zero (a task saved before this change) reopens To do. This is the only reopen
  rule, so the subtask cascades follow it too (amends 0019). Starting a done task is an explicit
  status, not a reopen: In progress, no note, nothing restored.
- **A status and its note change atomically.** `SetPhase` takes an optional `note`. Unset, the
  lifetime rules above apply (the same status keeps the note); set, the task ends with that status
  and that note, in one step. `SetPhase` to Done shares
  `Service.complete` with `CompleteTask`, so it records the reopen phase, cascades and generates
  the same way (amends 0022); on a task already done, a different note is a note-only change that
  generates nothing. `SetStatusNote` (an intent, ADR 0011) changes only the note; its note is
  required. Setting the status and note a task already has is a no-op with no undo step. Both
  record default (`stepOther`) steps, which never merge.
- **Storage.** Migration 0006 adds `status_note TEXT NOT NULL DEFAULT ''` and `reopen_phase INTEGER
  NOT NULL DEFAULT 0`; the defaults already mean "none", so existing rows need no backfill. Reads
  reject a `reopen_phase` outside the phases or equal to Done.

**Consequences.** One picker sets every status, and a waiting status may now carry free text (it
lifts the #35 boundary). Reopening a task gives back its earlier status everywhere: the check, `x`,
Space, `UncompleteTask` and every cascade; tests of earlier features that asserted "reopen → To
do" now assert the restore. The UI predicts the new rules with its mirrors in `lib/phase.ts`
(`completed`, `reopened`, `withPhase`, `withStatusNote`) and reads Blocked as blocked like the
core; the core's answer stays authoritative. Snapshots carry two more fields per task, which costs
a few percent on large snapshot benchmarks, well within the frame budget. The note is available to
a future standup report (#19).

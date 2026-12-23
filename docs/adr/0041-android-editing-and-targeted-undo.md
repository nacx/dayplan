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

# 41. Android editing: an ordered pending-edit overlay, and undo of a named step

**Status:** accepted (2026-12-21); amended by [0045](0045-android-task-detail.md): pending edits settle per live view; amends [0013](0013-undo-steps.md) (each undo step knows its
commit revision, and an undo can name the step it reverts) and refines
[0039](0039-android-day-views-and-zone.md) (what the Android overlay holds and how its writes are
sent); amended by [0043](0043-android-gestures-drops-and-day-views.md): the overlay predicts a pending
drop's order, and pending edits apply only to their own day's view

**Context.** Android editing makes the Today screen editable: add a task, tap the status check,
set a status (with a note) or a priority from an action sheet, and delete with an **Undo** offered
on a snackbar for deletes only. ADR 0039 says the Kotlin store holds only pending writes, shown until
a `WatchDay` view at or past the write's revision confirms them, and android-today built that for
one view preference (collapse), with a coroutine per tap. Edits need more: several kinds, applied
in the order they were made (two quick taps on a check must start and then complete the task), a
notice when one fails, and an undo that reverts exactly the delete the snackbar names. `Undo` pops
the client's newest step, whatever it is: after another edit, or after a synced change from another
device dropped the delete's step (ADR 0013, as amended by 0029), it would revert something else.

**Decision.**

- **Undo of a named step.** Every undo step records the revision its command was committed at
  (stamped after the commit is announced; a command merged into the newest step re-stamps it; a Redo
  stamps the step it puts back with the redo's revision). `Planner.UndoAt(client, revision)` reverts
  the client's newest step only when it has that revision; otherwise it returns `ErrPrecondition`
  (FAILED_PRECONDITION) and changes nothing. The API exposes it as the optional
  `UndoRequest.step_revision` (`> 0`); unset keeps `Undo`'s behaviour. A dropped step can never match,
  so "undo this delete" either restores that delete or fails. `Redo` has no guard (no client needs one).
- **An ordered pending-edit overlay on Android.** The Today view model keeps one ordered list of
  pending edits (`today/Pending.kt`: add, status, priority, delete, restore, collapse), each with a
  token and, once answered, the answer's revision; a view at or past it drops the edit.
  `today/Predict.kt` applies them to the view: the edited task only, mirroring the core's per-task
  rules (the status note's lifetime from ADR 0025, reopen to the recorded status). Cascades, order
  and counts come from the confirming view; Kotlin never re-implements them (ADR 0028). New tasks get
  client-made IDs (ADR 0014), so the pending row and the confirmed row are the same row.
- **One serial writer per process.** `core/EditWriter` sends edits one at a time, in the order they
  were made, off the main thread. `CoreHolder` owns it in its process-lifetime scope, so edits
  already made are still sent when the screen goes away. A failed intent edit drops its pending entry
  and shows a notice (ADR 0039); a failed collapse stays silent (a view preference).
- **Deletes alone offer Undo.** The view model keeps the latest delete's snapshot, position and
  answer revision; Undo restores the snapshot at once and sends `Undo` with `step_revision`, after
  the delete in the writer's order. Any failure of that undo shows "Can't undo: changed on another
  device". The offer ends after 8 s, at the next edit, or when the app leaves the foreground.

**Consequences.**

- A client can offer "undo this" without reverting anything else, and a synced change can't turn
  an Undo into a different revert. The desktop keeps plain `Undo`/`Redo` (it has the full history).
- The phone's predictions cover only what the user edited. Counts and cascades lag the edit until
  the confirming view arrives (milliseconds on the device).
- A new Android screen that edits reuses `Pending`, `predict` and `EditWriter` instead of starting
  its own coroutines.

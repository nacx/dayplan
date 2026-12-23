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


# 45. Android task detail: a task view, Go's rules for stored values, and settling per view

**Status:** accepted (2026-12-23); amends [0039](0039-android-day-views-and-zone.md) (an entity
view, bounded by one task's fan-out instead of a cap) and [0041](0041-android-editing-and-targeted-undo.md)
(pending edits settle per live view)

**Context.** The phone gets a task detail: a page, opened by a tap on a row, that edits the title,
notes, subtasks, links, the repeat cadence and the reminder, and holds what the action sheet held.
Four things don't fit the existing rules:
- **No read gives a task's detail.** The day views leave notes bodies out (ADR 0039), and they don't
  carry the task at the other end of a link. `GetSnapshot` does, but it is one-shot, O(n) over the
  carry-over, and a screen must not follow `WatchChanges` (ADR 0039).
- **Stored values the phone would compute.** A reminder preset ("Tomorrow", "Next week") is an
  instant that is stored and synced, and a notes checkbox toggle rewrites the stored notes. ADR 0042
  keeps such rules out of Kotlin (`SnoozeAt`).
- **Two live views, one set of pending edits.** With the detail open over the list, the list's view
  and the task's view both confirm the same edits, separately and in either order. `Pending` dropped
  an answered edit at the first view at or past its revision (ADR 0041), so the other view would
  briefly show the old state.
- **A deleted task.** A view stream that fails for a missing task never reaches the screen:
  `keptStream` resubscribes on every error and hides the code.

**Decision.**
- **`WatchTask(task_id)`**, a latest-value view on the shared `watchView` (ADR 0044): the task with
  its notes, its live subtasks (as `DayTask`, notes left out), the task at the other end of each link
  (any day, with its relations), and the series of all of them. A task that doesn't exist or is deleted
  is sent **in-band** (`deleted`, with the revision), from the first message on; an undo or a sync
  merge that revives it sends it again. Only a malformed ID is an error (INVALID_ARGUMENT). The view
  isn't capped: it is bounded by one task's fan-out (its subtasks and links), not by ADR 0039's 2,000
  tasks.
- **Go's rules for stored values**, behind the bridge as `SnoozeAt`:
  `domain.Presets(now)` / `bridge.ReminderPresets` (In 1 hour, Later today 18:00 before 17:00,
  Tomorrow 09:00, Next week Monday 09:00) and `domain.ToggleTaskLine` / `bridge.ToggleTaskLine` (a
  port of `markdown.ts` `toggleTask`). Shared fixtures (`test/fixtures/reminder-presets.json`,
  `notes.json`) are read by the Go tests and by `time.test.ts` / `markdown.test.ts`, so the Mac's
  copies stay equal. Rendering stays in Kotlin (commonmark-java with GFM task lists and autolinks), as
  presentation: only http, https and mailto links open, and each rendered checkbox carries the source
  line `ToggleTaskLine` flips (`notes.json`'s `lines` cases).
- **Pending edits settle per live view.** `Pending` keeps each answer's revision and the views that
  are live (the list, and `ViewKey.Task(id)` while a detail is open). A view predicts only the edits
  it hasn't shown yet (`pendingFor`), and an answered edit is dropped once every live view reached it.
  A notes edit replaces its own session's pending one (one per autosave run).
- **One send path.** `DetailModel` sends through `TodayViewModel` as its `EditSink`: one writer, one
  `Pending`, one delete Undo offer. Every intent reads its task from the task's own view (its own day
  for moves and deletes), so a linked task on another day is fully editable. Any edit, notes autosave
  included, ends a delete's Undo offer, as ADR 0041 says.

**Consequences.**
- The action sheet is gone: the detail page holds its controls (`TaskControls.kt`), and the shared
  intents (`Intents.kt`) send the same commands from the list and the detail.
- A new entity view follows the same shape: in-band absence from the first message, never a
  subscribe-time NOT_FOUND, and side records (`series`) for every task it carries.
- The Mac could read `WatchTask` for its expanded row, and use the bridge-free `domain.Presets` and
  `ToggleTaskLine` through the API if they ever move server side; today it keeps its TS copies,
  pinned by the fixtures.

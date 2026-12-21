// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package dev.nacx.dayplan.today

import dev.nacx.dayplan.core.ReminderNoteKind
import java.time.Instant
import java.time.LocalDate

/** What the Today screen shows. */
sealed interface TodayUiState {
    /** The core is opening: the header date only, no list and no spinner. */
    data class Starting(val day: LocalDate, val today: LocalDate = day) : TodayUiState

    /** Today's view. [rows] empty reads "Nothing planned for today."; [omitted] > 0 ends the list with a line. */
    data class Ready(
        val day: LocalDate,
        val counts: Counts,
        val showCompleted: Boolean,
        val rows: List<RowUi>,
        val omitted: Int,
        /** The snackbar's notice: a delete with Undo, a failed undo or a failed edit; null for none. */
        val notice: Notice? = null,
        /** The quiet reminder note above the list (android-alarms); null for none. */
        val reminderNote: ReminderNoteKind? = null,
        /** The local date; [day] differs from it when another day is shown. */
        val today: LocalDate = day,
    ) : TodayUiState {
        /** Another day than today is shown. */
        val away: Boolean get() = day != today
    }

    /** The core couldn't open. */
    data class Failed(val reason: String) : TodayUiState
}

/** What the snackbar says (spec: Delete and its Undo; Pending edits and failures). */
sealed interface Notice {
    /** A delete of [title] (with [subtasks] subtasks), with Undo. */
    data class Deleted(val title: String, val subtasks: Int) : Notice

    /** Undo found the delete changed elsewhere (or otherwise no longer undoable). */
    data object CantUndo : Notice

    /** An edit the core rejected or that couldn't reach it, with a short [reason]. */
    data class Failed(val reason: String) : Notice

    /** A drop the core refused because the list changed meanwhile (or ranks tie). */
    data object MoveRefused : Notice
}

/** The header counts over today's top-level tasks. */
data class Counts(val open: Int, val inProgress: Int, val done: Int)

/** A task's status, from its phase. */
enum class Status { TODO, DOING, FEEDBACK, REVIEW, FOLLOW_UP, BLOCKED, DONE }

/** A task's priority. */
enum class Priority { NONE, LOW, MEDIUM, HIGH }

/** One row of the list: a top-level task (depth 0) or a subtask (depth 1). */
data class RowUi(
    val id: String,
    val depth: Int,
    val title: String,
    val status: Status,
    val priority: Priority,
    val carriedOver: Boolean,
    val blockedByPrerequisite: Boolean,
    val linked: Boolean,
    val hasNotes: Boolean,
    val statusNote: String?,
    val cadence: String?,
    val reminder: ReminderUi?,
    /** Subtask progress and collapse; top-level parents only. */
    val progress: Progress?,
    /** The parent of a subtask; null for a top-level task. */
    val parentId: String? = null,
    /** The status a check tap reopens a done task to; null unless done. */
    val reopenStatus: Status? = null,
    /** The task's own day (the parent's for a subtask): the drop ports group rows by it. */
    val day: LocalDate? = null,
    /** The task has subtasks (hidden ones count) or repeats: it must stay top-level. */
    val pinned: Boolean = false,
)

/** The row facts the drop ports read (Drops.kt); [fallback] is the view day for a row without [RowUi.day]. */
fun RowUi.dropRow(fallback: LocalDate): DropRow =
    DropRow(id, depth, parentId, day ?: fallback, status == Status.DONE, pinned)

/** A parent's subtask progress over every subtask, and whether its subtasks are shown. */
data class Progress(val done: Int, val total: Int, val expanded: Boolean)

/** A reminder chip: its [label], and [soon] when due within the hour. */
data class ReminderUi(val label: String, val soon: Boolean, val at: Instant)

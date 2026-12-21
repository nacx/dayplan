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
    data class Starting(val day: LocalDate) : TodayUiState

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
    ) : TodayUiState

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
)

/** A parent's subtask progress over every subtask, and whether its subtasks are shown. */
data class Progress(val done: Int, val total: Int, val expanded: Boolean)

/** A reminder chip: its [label], and [soon] when due within the hour. */
data class ReminderUi(val label: String, val soon: Boolean, val at: Instant)

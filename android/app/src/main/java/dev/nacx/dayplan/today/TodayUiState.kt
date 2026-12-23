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
import dev.nacx.dayplan.prefs.ViewMode
import java.time.Instant
import java.time.LocalDate
import java.time.YearMonth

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
        /** The view (android-calendar): [rows] in Day, [week] in Week ([counts] then covers the week). */
        val mode: ViewMode = ViewMode.DAY,
        /** The week agenda's days, Monday first; null in Day. */
        val week: List<DaySection>? = null,
        /** The month grid unfolded under the header; null when folded. */
        val month: MonthUi? = null,
        /** The month grid of the "Move to day…" sheet; null when it isn't open. */
        val picker: MonthUi? = null,
        /** The priority and status filters (unified-filters); in memory only. */
        val filters: TaskFilters = TaskFilters(),
        /** Each filter option's count over the shown day or week. */
        val filterCounts: FilterCounts = FilterCounts(),
        /** The ids of the shown tasks (subtasks included) that match [filters]: the leave diff's input, not rendered. */
        val matched: Set<String> = emptySet(),
        /** The ids of every shown task (subtasks included), matching or not: the leave diff's input, not rendered. */
        val present: Set<String> = emptySet(),
        /** The leave diff's scope: the mode, the day or week start, and [filters]. */
        val scope: String = "",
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

    /** The shown detail's task was deleted elsewhere (ADR 0045). */
    data object TaskDeleted : Notice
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
    /** A parent shown only for its matching subtasks under the active filters (dimmed). */
    val context: Boolean = false,
)

/** The row facts the drop ports read (Drops.kt); [fallback] is the view day for a row without [RowUi.day]. */
fun RowUi.dropRow(fallback: LocalDate): DropRow =
    DropRow(id, depth, parentId, day ?: fallback, status == Status.DONE, pinned)

/** A parent's subtask progress over every subtask, and whether its subtasks are shown. */
data class Progress(val done: Int, val total: Int, val expanded: Boolean)

/** A reminder chip: its [label], and [soon] when due within the hour. */
data class ReminderUi(val label: String, val soon: Boolean, val at: Instant)

/**
 * One day of the week agenda (android-calendar): its heading [label] (weekday and date), whether it
 * is [today], its unfinished count [open] (open + in progress) and its [rows], as Day shows them.
 */
data class DaySection(
    val day: LocalDate,
    val label: String,
    val today: Boolean,
    val open: Int,
    val rows: List<RowUi>,
    /** The filters are active: empty [rows] read "No matching tasks". */
    val filtered: Boolean = false,
)

/**
 * One cell of a month grid: [inMonth] false for the neighbouring months' days, [selected] on the
 * shown day, [open] the day's unfinished tasks (open + in progress).
 */
data class MonthCell(val day: LocalDate, val inMonth: Boolean, val today: Boolean, val selected: Boolean, val open: Int)

/** A month grid: [month], its [label] ("December 2026") and its Monday-first [cells] (28–42). */
data class MonthUi(val month: YearMonth, val label: String, val cells: List<MonthCell>)

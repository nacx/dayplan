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

import dev.nacx.dayplan.core.toInstant
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * The rows of [view] (pending edits already predicted on it): top-level tasks in the core's order,
 * each followed by its subtasks unless it is collapsed, completed ones only when [showCompleted]
 * or while in [keep] (a completion's grace period). [reveal], a chosen search result
 * (mobile-search AC-13), shows whatever these would hide: done, filtered out, or a subtask under a
 * collapsed parent, which then shows expanded with that one subtask under it. Its rows are never
 * cached, so no cached row carries a reveal. [filters] (unified-filters) shows only the matching
 * tasks, plus those in [filterKeep] (their filter grace), [pending] (left the filters, grace not
 * started yet) and [added] (added while filtered). Presentation only: every rule comes from the view
 * (ADR 0028, 0047).
 */
fun rows(
    view: WatchDayResponse,
    showCompleted: Boolean,
    keep: Set<String>,
    now: Instant,
    zone: ZoneId,
    cache: RowCache? = null,
    reveal: String? = null,
    filters: TaskFilters = TaskFilters(),
    filterKeep: Set<String> = emptySet(),
    pending: Set<String> = emptySet(),
    added: Set<String> = emptySet(),
): List<RowUi> {
    val today = view.day.toLocalDate()
    val cadences = view.seriesList.associate { it.id to cadenceText(it.recurrence) }
    val out = ArrayList<RowUi>(view.tasksCount)
    val shownDone = showCompleted || filters.showsDone
    val visible = { t: DayTask -> shownDone || !t.isDone() || t.task.id in keep }
    val hit = { t: DayTask ->
        filters.matches(t) || t.task.id in filterKeep || t.task.id in pending || t.task.id in added
    }
    val build = { t: DayTask, depth: Int, progress: Progress?, cadence: String? ->
        cache?.get(t) ?: row(t, depth, progress, cadence, today, now, zone).also { cache?.put(t, it) }
    }
    for (t in view.tasksList) {
        val holds = reveal != null && t.subtasksList.any { it.task.id == reveal }
        val touched = holds || t.task.id == reveal
        if (!visible(t) && !touched) continue
        val expanded = !t.task.collapsed
        val progress = if (t.subtasksCount > 0) {
            Progress(t.subtasksList.count { it.isDone() }, t.subtasksCount, expanded || holds)
        } else {
            null
        }
        // A revealed row (or a parent holding one) is built afresh, never from the cache.
        val parentRow = { if (touched) row(t, 0, progress, cadences[t.task.seriesId], today, now, zone) else build(t, 0, progress, cadences[t.task.seriesId]) }
        val subRow = { c: DayTask -> if (c.task.id == reveal) row(c, 1, null, null, today, now, zone) else build(c, 1, null, null) }
        if (hit(t) || touched) {
            out += parentRow()
            if (!expanded && !holds) continue
            for (c in t.subtasksList) {
                when {
                    c.task.id == reveal -> out += subRow(c)
                    // Under a collapsed parent, only the revealed subtask shows.
                    !expanded -> Unit
                    visible(c) -> out += subRow(c)
                }
            }
            continue
        }
        // A parent that doesn't match, shown dimmed for its matching subtasks only (even collapsed);
        // the flag is set on a copy, never in the cache.
        if (!filters.active) continue
        val hits = t.subtasksList.filter { visible(it) && hit(it) }
        if (hits.isEmpty()) continue
        out += build(t, 0, progress, cadences[t.task.seriesId]).copy(context = true)
        for (c in hits) out += build(c, 1, null, null)
    }
    return out
}

/**
 * The rows of the last [rows] call by entry identity: a prediction keeps every entry it didn't
 * edit (predict copies the list, not the entries), so a tap rebuilds only the edited row. Used
 * from one thread at a time (the state's flow).
 */
class RowCache {
    private var source: WatchDayResponse? = null
    private var now: Instant? = null
    private var zone: ZoneId? = null
    private val rows = java.util.IdentityHashMap<DayTask, RowUi>()

    /**
     * Keeps the rows while [view] (the core's view the prediction starts from: a new one brings
     * new entries anyway), [now] and [zone] are the same; clears them otherwise, which also
     * bounds the cache to one core view and the edits made on it.
     */
    fun reset(view: WatchDayResponse, now: Instant, zone: ZoneId) {
        if (source !== view || this.now != now || this.zone != zone) {
            rows.clear()
            source = view
            this.now = now
            this.zone = zone
        }
    }

    internal fun get(t: DayTask): RowUi? = rows[t]

    internal fun put(t: DayTask, row: RowUi) {
        rows[t] = row
    }
}

/** The local date of a proto date. */
fun com.google.type.Date.toLocalDate(): LocalDate = LocalDate.of(year, month, day)

/** This day as the API's date. */
fun LocalDate.toProtoDate(): com.google.type.Date =
    com.google.type.Date.newBuilder().setYear(year).setMonth(monthValue).setDay(dayOfMonth).build()

private fun DayTask.isDone() = task.phase == Phase.PHASE_DONE

private fun row(
    t: DayTask,
    depth: Int,
    progress: Progress?,
    cadence: String?,
    today: LocalDate,
    now: Instant,
    zone: ZoneId,
): RowUi {
    val task = t.task
    val reminder = if (task.hasRemindAt()) {
        val at = task.remindAt.toInstant()
        ReminderUi(reminderLabel(at, today, zone), isSoon(at, now), at)
    } else {
        null
    }
    return RowUi(
        id = task.id,
        depth = depth,
        title = task.title,
        status = task.phase.toStatus(),
        priority = task.priority.toPriority(),
        carriedOver = t.carriedOver,
        blockedByPrerequisite = t.blockedByPrerequisite,
        linked = task.linksCount > 0 && !t.blockedByPrerequisite,
        hasNotes = t.hasNotes,
        statusNote = task.statusNote.ifEmpty { null },
        cadence = cadence,
        reminder = reminder,
        progress = progress,
        parentId = task.parentId.ifEmpty { null },
        reopenStatus = if (task.phase == Phase.PHASE_DONE) task.reopenPhase.toStatus() else null,
        day = if (task.hasDay()) task.day.toLocalDate() else null,
        // Must stay top-level (the core's checkParent/checkSeries): it has subtasks or repeats.
        pinned = depth == 0 && (t.subtasksCount > 0 || cadence != null),
    )
}


/** The status a phase shows; an unknown phase shows as To do. */
fun Phase.toStatus(): Status = when (this) {
    Phase.PHASE_DOING -> Status.DOING
    Phase.PHASE_DONE -> Status.DONE
    Phase.PHASE_WAITING_FOR_FEEDBACK -> Status.FEEDBACK
    Phase.PHASE_WAITING_FOR_REVIEW -> Status.REVIEW
    Phase.PHASE_NEEDS_FOLLOW_UP -> Status.FOLLOW_UP
    Phase.PHASE_BLOCKED -> Status.BLOCKED
    else -> Status.TODO
}

internal fun ProtoPriority.toPriority(): Priority = when (this) {
    ProtoPriority.PRIORITY_LOW -> Priority.LOW
    ProtoPriority.PRIORITY_MEDIUM -> Priority.MEDIUM
    ProtoPriority.PRIORITY_HIGH -> Priority.HIGH
    else -> Priority.NONE
}

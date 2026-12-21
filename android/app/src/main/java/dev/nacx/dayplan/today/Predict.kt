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

import com.google.type.Date
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

// The phone's prediction mirror of the core's per-task rules (ADR 0025, 0041): what an edit does to
// the edited task only. Cascades, ordering and counts come from the confirming view (ADR 0028).

/** The view day an edit belongs to, for the edits that add or move rows (null: any view). */
private val Edit.day: java.time.LocalDate?
    get() = when (this) {
        is Edit.Add -> day
        is Edit.Restore -> day
        is Edit.Move -> day
        else -> null
    }

/** [view] with every edit in [edits] applied, in order. */
fun predict(view: WatchDayResponse, edits: List<Edit>): WatchDayResponse {
    if (edits.isEmpty()) return view
    val tasks = view.tasksList.toMutableList()
    val day = if (view.hasDay()) view.day.toLocalDate() else null
    for (e in edits) {
        // An add, an undone delete or a drop shows only in its own day's view (ADR 0043).
        if (day != null && e.day?.let { it != day } == true) continue
        when (e) {
            is Edit.Add -> if (find(tasks, e.id) == null) tasks += newTask(e)
            is Edit.Collapse -> update(tasks, e.id) { it.toBuilder().setCollapsed(e.collapsed).build() }
            is Edit.SetPriority -> update(tasks, e.id) { it.toBuilder().setPriority(e.priority.toProto()).build() }
            is Edit.SetStatus -> update(tasks, e.id) { withStatus(it, e.status, e.note) }
            is Edit.Delete -> remove(tasks, e.id)
            is Edit.Restore -> if (find(tasks, e.id) == null) restore(tasks, e)
            is Edit.Move -> Unit
        }
    }
    return view.toBuilder().clearTasks().addAllTasks(tasks).build()
}

/** Task [id] as [edits] predict it on [view] (null when absent or deleted): the edited task alone, cheap on a tap. */
fun predictTask(view: WatchDayResponse, edits: List<Edit>, id: String): Task? {
    var t: Task? = view.tasksList.firstNotNullOfOrNull { d ->
        if (d.task.id == id) d.task else d.subtasksList.firstOrNull { it.task.id == id }?.task
    }
    for (e in edits) {
        if (e.id != id) continue
        t = when (e) {
            is Edit.Add -> t ?: newTask(e).task
            is Edit.Collapse -> t?.toBuilder()?.setCollapsed(e.collapsed)?.build()
            is Edit.SetPriority -> t?.toBuilder()?.setPriority(e.priority.toProto())?.build()
            is Edit.SetStatus -> t?.let { withStatus(it, e.status, e.note) }
            is Edit.Delete -> null
            is Edit.Restore -> t ?: e.snapshot.task
            is Edit.Move -> t
        }
    }
    return t
}

/**
 * The next-frame prediction of drop [e] on [view] (a prediction mirror of the core's resolveDrop,
 * ADR 0043): the task's block between the named rows or under the parent, carried_over cleared and
 * the day set when it adopts the view's day. The confirming view's order wins.
 */
fun predictDrop(view: WatchDayResponse, e: Edit.Move): WatchDayResponse = view

/**
 * The status note after a change from [from] to [to] (ADR 0025, domain.Task WithPhase, Complete,
 * Reopen): a change to a different open status clears it, the same status keeps it, completing
 * and reopening ([reopen]: UncompleteTask) keep it. An [explicit] note (the sheet's field; "" for
 * none) replaces it.
 */
fun predictedNote(from: Status, to: Status, note: String, explicit: String? = null, reopen: Boolean = false): String = when {
    explicit != null -> explicit
    from == to || to == Status.DONE || reopen -> note
    else -> ""
}

/** The phase a status is stored as. */
fun Status.toPhase(): Phase = when (this) {
    Status.TODO -> Phase.PHASE_TODO
    Status.DOING -> Phase.PHASE_DOING
    Status.FEEDBACK -> Phase.PHASE_WAITING_FOR_FEEDBACK
    Status.REVIEW -> Phase.PHASE_WAITING_FOR_REVIEW
    Status.FOLLOW_UP -> Phase.PHASE_NEEDS_FOLLOW_UP
    Status.BLOCKED -> Phase.PHASE_BLOCKED
    Status.DONE -> Phase.PHASE_DONE
}

/** The priority as stored (None is unspecified). */
fun Priority.toProto(): ProtoPriority = when (this) {
    Priority.NONE -> ProtoPriority.PRIORITY_UNSPECIFIED
    Priority.LOW -> ProtoPriority.PRIORITY_LOW
    Priority.MEDIUM -> ProtoPriority.PRIORITY_MEDIUM
    Priority.HIGH -> ProtoPriority.PRIORITY_HIGH
}

/** Task [t] set to [status] with [note]: completing records the reopen status, anything else resets it. */
private fun withStatus(t: Task, status: Status, note: String): Task {
    val b = t.toBuilder().setStatusNote(note)
    val done = t.phase == Phase.PHASE_DONE
    when {
        status == Status.DONE && !done -> b.setPhase(Phase.PHASE_DONE).setReopenPhase(t.phase)
        status == Status.DONE -> Unit
        else -> b.setPhase(status.toPhase()).setReopenPhase(Phase.PHASE_UNSPECIFIED)
    }
    return b.build()
}

private fun newTask(e: Edit.Add): DayTask = DayTask.newBuilder()
    .setTask(
        Task.newBuilder()
            .setId(e.id)
            .setTitle(e.title)
            .setDay(Date.newBuilder().setYear(e.day.year).setMonth(e.day.monthValue).setDay(e.day.dayOfMonth))
            .setPhase(Phase.PHASE_TODO),
    )
    .build()

/** The top-level index of [id], or of the parent whose subtask it is, with the subtask's index (-1 for a top-level task). */
private fun find(tasks: List<DayTask>, id: String): Pair<Int, Int>? {
    for ((i, t) in tasks.withIndex()) {
        if (t.task.id == id) return i to -1
        val j = t.subtasksList.indexOfFirst { it.task.id == id }
        if (j >= 0) return i to j
    }
    return null
}

private fun update(tasks: MutableList<DayTask>, id: String, change: (Task) -> Task) {
    val (i, j) = find(tasks, id) ?: return
    val t = tasks[i]
    tasks[i] = if (j < 0) {
        t.toBuilder().setTask(change(t.task)).build()
    } else {
        val sub = t.getSubtasks(j)
        t.toBuilder().setSubtasks(j, sub.toBuilder().setTask(change(sub.task))).build()
    }
}

private fun remove(tasks: MutableList<DayTask>, id: String) {
    val (i, j) = find(tasks, id) ?: return
    if (j < 0) tasks.removeAt(i) else tasks[i] = tasks[i].toBuilder().removeSubtasks(j).build()
}

/** Puts a deleted task back: top-level at its index, a subtask under its parent (if shown) at its index. */
private fun restore(tasks: MutableList<DayTask>, e: Edit.Restore) {
    val parent = e.snapshot.task.parentId
    if (parent.isEmpty()) {
        tasks.add(e.index.coerceIn(0, tasks.size), e.snapshot)
        return
    }
    val i = tasks.indexOfFirst { it.task.id == parent }
    if (i < 0) return
    val p = tasks[i]
    tasks[i] = p.toBuilder().addSubtasks(e.index.coerceIn(0, p.subtasksCount), e.snapshot).build()
}

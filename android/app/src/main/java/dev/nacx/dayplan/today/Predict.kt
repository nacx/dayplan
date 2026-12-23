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

import com.google.protobuf.Timestamp
import com.google.type.Date
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority
import dev.nacx.dayplan.proto.dayplan.v1.Series
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskLink
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskResponse

// The phone's prediction mirror of the core's per-task rules (ADR 0025, 0041): what an edit does to
// the edited task only. Cascades and counts come from the confirming view (ADR 0028); a pending
// drop also predicts its order, for the next frame (ADR 0043).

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
    var series = view.seriesList
    val day = if (view.hasDay()) view.day.toLocalDate() else null
    for (e in edits) {
        // An add, an undone delete or a drop shows only in its own day's view (ADR 0043); a move
        // to the end of another day (a month cell, "Move to day…", android-calendar) takes the task
        // out of this one.
        if (day != null && e.day?.let { it != day } == true) {
            if (e is Edit.Move && e.drop == Drop()) remove(tasks, e.id)
            continue
        }
        when (e) {
            is Edit.Add -> if (find(tasks, e.id) == null) tasks += newTask(e)
            is Edit.Collapse -> update(tasks, e.id) { it.toBuilder().setCollapsed(e.collapsed).build() }
            is Edit.SetPriority -> update(tasks, e.id) { it.toBuilder().setPriority(e.priority.toProto()).build() }
            is Edit.SetStatus -> update(tasks, e.id) { withStatus(it, e.status, e.note) }
            is Edit.Delete -> remove(tasks, e.id)
            is Edit.Restore -> if (find(tasks, e.id) == null) restore(tasks, e)
            is Edit.Move -> drop(tasks, e, view.day)
            is Edit.Rename -> update(tasks, e.id) { it.toBuilder().setTitle(e.title).build() }
            is Edit.Notes -> updateDay(tasks, e.id) { it.toBuilder().setHasNotes(e.notes.isNotBlank()).build() }
            is Edit.AddSub -> addSub(tasks, e)
            is Edit.Link -> link(tasks, e.id, e.other, e.kind)
            is Edit.Unlink -> unlink(tasks, e.id, e.other)
            is Edit.Remind -> update(tasks, e.id) { withReminder(it, e.atMs) }
            is Edit.Repeat -> {
                series = repeat(series, find(tasks, e.id)?.let { (i, j) -> if (j < 0) tasks[i].task else null }, e)
                update(tasks, e.id) { withSeries(it, e) }
            }
        }
    }
    return view.toBuilder().clearTasks().addAllTasks(tasks).clearSeries().addAllSeries(series).build()
}

/**
 * The week agenda's [days] (android-calendar) with every edit in [edits] applied, in order: each
 * day as [predict] predicts it (an add or a drop shows only in its own day's section), and a drop
 * moves its task between sections. A drop from another day lands as the core's cell rule lands it
 * (ADR 0044: between the rows when they are the day's own, else at the near end of its own tasks;
 * no row: last), and the task then leaves every section it no longer shows in: a prediction mirror
 * of domain.Task.ShownOn (its own day; today too while it is open and planned before [today]).
 */
fun predictWeek(days: List<WatchDayResponse>, edits: List<Edit>, today: java.time.LocalDate): List<WatchDayResponse> {
    if (edits.isEmpty()) return days
    var out = days
    for (e in edits) {
        out = if (e is Edit.Move) moveInWeek(out, e, today) else out.map { predict(it, listOf(e)) }
    }
    return out
}

/** [days] after drop [e] (see [predictWeek]). */
private fun moveInWeek(days: List<WatchDayResponse>, e: Edit.Move, today: java.time.LocalDate): List<WatchDayResponse> {
    val t = days.indexOfFirst { it.day.toLocalDate() == e.day }
    if (t < 0) return days
    val target = days[t]
    val landed = if (find(target.tasksList, e.id) != null) {
        predict(target, listOf(e))
    } else {
        val moving = days.firstNotNullOfOrNull { v -> find(v.tasksList, e.id)?.let { (i, j) -> if (j < 0) v.tasksList[i] else v.tasksList[i].getSubtasks(j) } }
            ?: return days
        val tasks = target.tasksList.toMutableList()
        cellDrop(tasks, moving, e, target.day)
        target.toBuilder().clearTasks().addAllTasks(tasks).build()
    }
    // Where the task now is: its (or its new parent's) day, and whether it is open.
    val (i, j) = find(landed.tasksList, e.id) ?: return days.mapIndexed { k, v -> if (k == t) landed else v }
    val top = landed.tasksList[i]
    val day = top.task.day.toLocalDate()
    val open = (if (j < 0) top else top.getSubtasks(j)).task.phase != Phase.PHASE_DONE
    return days.mapIndexed { k, v ->
        when {
            k == t -> landed
            find(v.tasksList, e.id) == null -> v
            else -> {
                val d = v.day.toLocalDate()
                val shows = d == day || (d == today && open && day.isBefore(today))
                if (shows) v else v.toBuilder().clearTasks().addAllTasks(v.tasksList.toMutableList().also { remove(it, e.id) }).build()
            }
        }
    }
}

/**
 * Lands [moving] (a task of another day) in [tasks], the view of [viewDay], as the core's cellDrop
 * and appendDrop do: under [Edit.Move.drop]'s parent when it names one; with no row, last; between
 * the rows when either is one of the day's own; else at the near end of the day's own tasks. It
 * takes the day (its subtasks with it) and is no longer carried over.
 */
private fun cellDrop(tasks: MutableList<DayTask>, moving: DayTask, e: Edit.Move, viewDay: Date) {
    fun onDay(t: DayTask) = t.toBuilder().setCarriedOver(false).setTask(t.task.toBuilder().setDay(viewDay))
        .also { b -> b.clearSubtasks().addAllSubtasks(t.subtasksList.map { s -> s.toBuilder().setCarriedOver(false).setTask(s.task.toBuilder().setDay(viewDay)).build() }) }
        .build()
    val parent = e.drop.parent.orEmpty()
    if (parent.isNotEmpty()) {
        val pi = tasks.indexOfFirst { it.task.id == parent }.takeIf { it >= 0 } ?: return
        val pt = tasks[pi]
        val subs = pt.subtasksList.toMutableList()
        val at = when {
            e.drop.above != null -> subs.indexOfFirst { it.task.id == e.drop.above } + 1
            e.drop.below != null -> subs.indexOfFirst { it.task.id == e.drop.below }.takeIf { it >= 0 } ?: subs.size
            else -> subs.size
        }.coerceIn(0, subs.size)
        subs.add(at, onDay(moving).toBuilder().clearSubtasks().setCarriedOver(pt.carriedOver).setTask(moving.task.toBuilder().setParentId(parent).setDay(pt.task.day)).build())
        tasks[pi] = pt.toBuilder().clearSubtasks().addAllSubtasks(subs).build()
        return
    }
    val entry = onDay(moving).let { it.toBuilder().setTask(it.task.toBuilder().setParentId("")).build() }
    val own = { t: DayTask? -> t != null && t.task.day == viewDay }
    val firstOwn = tasks.indexOfFirst { own(it) }
    val lastOwn = tasks.indexOfLast { own(it) }
    val above = e.drop.above?.let { a -> tasks.firstOrNull { it.task.id == a } }
    val below = e.drop.below?.let { b -> tasks.firstOrNull { it.task.id == b } }
    val point = above ?: below
    val at = when {
        point == null -> if (lastOwn >= 0) lastOwn + 1 else tasks.size
        own(above) -> tasks.indexOf(above) + 1
        own(below) -> tasks.indexOf(below)
        point.task.day.toLocalDate().isBefore(viewDay.toLocalDate()) -> if (firstOwn >= 0) firstOwn else tasks.size
        else -> if (lastOwn >= 0) lastOwn + 1 else tasks.size
    }
    tasks.add(at.coerceIn(0, tasks.size), entry)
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
            is Edit.Move -> t // the order and the parent come from predict; the task itself is unchanged
            is Edit.Rename -> t?.toBuilder()?.setTitle(e.title)?.build()
            is Edit.Notes -> t?.toBuilder()?.setNotes(e.notes)?.build()
            is Edit.AddSub -> t ?: Task.newBuilder().setId(e.id).setTitle(e.title).setParentId(e.parent).setPhase(Phase.PHASE_TODO).build()
            is Edit.Link -> t?.let { withLink(it, e.other, if (e.kind == LinkKind.LINK_KIND_BLOCKED_BY) LinkRole.LINK_ROLE_BLOCKED_BY else LinkRole.LINK_ROLE_DEPENDS_ON) }
            is Edit.Unlink -> t?.let { withoutLink(it, e.other) }
            is Edit.Remind -> t?.let { withReminder(it, e.atMs) }
            is Edit.Repeat -> t?.let { withSeries(it, e) }
        }
    }
    return t
}

/**
 * The next-frame prediction of drop [e] on [view] (a prediction mirror of the core's resolveDrop,
 * ADR 0043): the task's block between the named rows or under the parent, carried_over cleared and
 * the day set when it adopts the view's day. The confirming view's order wins.
 */
fun predictDrop(view: WatchDayResponse, e: Edit.Move): WatchDayResponse {
    val tasks = view.tasksList.toMutableList()
    drop(tasks, e, view.day)
    return view.toBuilder().clearTasks().addAllTasks(tasks).build()
}

/** Moves [e]'s task in [tasks] (a view of [viewDay]) as predictDrop says; nothing when a row is missing. */
private fun drop(tasks: MutableList<DayTask>, e: Edit.Move, viewDay: Date) {
    val (i, j) = find(tasks, e.id) ?: return
    val moving = if (j < 0) tasks[i] else tasks[i].getSubtasks(j)
    val parent = e.drop.parent.orEmpty()
    if (parent.isNotEmpty()) {
        val p = tasks.firstOrNull { it.task.id == parent } ?: return
        if (j < 0 && moving.subtasksCount > 0) return // a parent never nests (the core refuses it)
        remove(tasks, e.id)
        val pi = tasks.indexOfFirst { it.task.id == parent }
        val pt = tasks[pi]
        val subs = pt.subtasksList.toMutableList()
        val at = when {
            e.drop.above != null -> subs.indexOfFirst { it.task.id == e.drop.above } + 1
            e.drop.below != null -> subs.indexOfFirst { it.task.id == e.drop.below }.takeIf { it >= 0 } ?: subs.size
            else -> subs.size
        }.coerceIn(0, subs.size)
        val sub = moving.toBuilder().clearSubtasks().setCarriedOver(pt.carriedOver)
            .setTask(moving.task.toBuilder().setParentId(parent).setDay(pt.task.day))
            .build()
        subs.add(at, sub)
        tasks[pi] = pt.toBuilder().clearSubtasks().addAllSubtasks(subs).build()
        return
    }
    remove(tasks, e.id)
    if (e.drop.above == null && e.drop.below == null) {
        // No row (android-calendar): the end of the day, as the core's appendDrop: last among the
        // day's own tasks, at the top level, taking the day (a completed task of another day never
        // gets here: the drag layer offers it no target and the core refuses it).
        cellDrop(tasks, moving, e, viewDay)
        return
    }
    val above = e.drop.above?.let { a -> tasks.firstOrNull { it.task.id == a } }
    val below = e.drop.below?.let { b -> tasks.firstOrNull { it.task.id == b } }
    val own = { t: DayTask? -> t != null && t.task.day == viewDay }
    val done = moving.task.phase == Phase.PHASE_DONE
    val home = moving.task.day
    // The core's landing rule (resolveDrop): an open task, or one of the day, next to a row of the
    // day's own section takes the day; a task of the day dropped among other days' rows goes first
    // among the day's own; anything else keeps its day, between the rows.
    val adopts = (home == viewDay || !done) && (own(above) || own(below))
    var entry = moving
    if (moving.task.parentId.isNotEmpty()) {
        entry = entry.toBuilder().setTask(entry.task.toBuilder().setParentId("")).build()
    }
    val at = when {
        adopts -> {
            entry = entry.toBuilder().setCarriedOver(false).setTask(entry.task.toBuilder().setDay(viewDay))
                .also { b -> b.clearSubtasks().addAllSubtasks(entry.subtasksList.map { it.toBuilder().setCarriedOver(false).setTask(it.task.toBuilder().setDay(viewDay)).build() }) }
                .build()
            if (own(above)) tasks.indexOf(above) + 1 else tasks.indexOf(below)
        }
        home == viewDay -> tasks.indexOfFirst { own(it) }.takeIf { it >= 0 } ?: tasks.size
        above != null -> tasks.indexOf(above) + 1
        below != null -> tasks.indexOf(below)
        else -> tasks.size
    }
    tasks.add(at.coerceIn(0, tasks.size), entry)
}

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
            .setDay(e.day.toProtoDate())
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

/**
 * [view] (a task's detail) with every edit in [edits] applied, in order (ADR 0045): the task's own
 * fields, its subtasks (status, title, adds, reorders, deletes and undos), its links on both ends
 * (the related tasks too), its series and its reminder. The confirming view wins.
 */
fun predictDetail(view: WatchTaskResponse, edits: List<Edit>): WatchTaskResponse {
    if (edits.isEmpty() || view.deleted) return view
    val id = view.task.id
    var task = view.task
    var blocked = view.blockedByPrerequisite
    val subs = view.subtasksList.toMutableList()
    val related = view.relatedList.toMutableList()
    var series = view.seriesList
    val known = { other: String -> related.firstOrNull { it.id == other } }
    for (e in edits) {
        when {
            e.id == id -> when (e) {
                is Edit.Delete -> return WatchTaskResponse.newBuilder().setRevision(view.revision).setDeleted(true).build()
                is Edit.Link -> {
                    task = withLink(task, e.other, if (e.kind == LinkKind.LINK_KIND_BLOCKED_BY) LinkRole.LINK_ROLE_BLOCKED_BY else LinkRole.LINK_ROLE_DEPENDS_ON)
                    known(e.other)?.let { o -> related[related.indexOf(o)] = withLink(o, id, if (e.kind == LinkKind.LINK_KIND_BLOCKED_BY) LinkRole.LINK_ROLE_BLOCKS else LinkRole.LINK_ROLE_NEEDED_BY) }
                    blocked = blockedBy(task, related)
                }
                is Edit.Unlink -> {
                    task = withoutLink(task, e.other)
                    known(e.other)?.let { o -> related[related.indexOf(o)] = withoutLink(o, id) }
                    blocked = blockedBy(task, related)
                }
                is Edit.Repeat -> {
                    series = repeat(series, task, e)
                    task = withSeries(task, e)
                }
                is Edit.Move -> if (e.drop == Drop()) task = task.toBuilder().setDay(e.day.toProtoDate()).build()
                else -> task = predictOne(task, e)
            }
            // A link made from the other end (the other task's detail, or the Mac's predicted
            // side): this task's side follows.
            e is Edit.Link && e.other == id -> {
                task = withLink(task, e.id, if (e.kind == LinkKind.LINK_KIND_BLOCKED_BY) LinkRole.LINK_ROLE_BLOCKS else LinkRole.LINK_ROLE_NEEDED_BY)
            }
            e is Edit.Unlink && e.other == id -> task = withoutLink(task, e.id)
            e is Edit.AddSub && e.parent == id -> if (subs.none { it.task.id == e.id }) {
                subs += DayTask.newBuilder().setTask(
                    Task.newBuilder().setId(e.id).setTitle(e.title).setParentId(id).setDay(task.day).setPhase(Phase.PHASE_TODO),
                ).build()
            }
            e is Edit.Restore && e.snapshot.task.parentId == id -> if (subs.none { it.task.id == e.id }) {
                subs.add(e.index.coerceIn(0, subs.size), e.snapshot)
            }
            e is Edit.Move && e.drop.parent == id -> moveSub(subs, e)
            subs.any { it.task.id == e.id } -> {
                val i = subs.indexOfFirst { it.task.id == e.id }
                when (e) {
                    is Edit.Delete -> subs.removeAt(i)
                    is Edit.Notes -> subs[i] = subs[i].toBuilder().setHasNotes(e.notes.isNotBlank()).build()
                    else -> subs[i] = subs[i].toBuilder().setTask(predictOne(subs[i].task, e)).build()
                }
            }
            known(e.id) != null -> {
                val o = known(e.id)!!
                related[related.indexOf(o)] = predictOne(o, e)
                if (e is Edit.SetStatus) blocked = blockedBy(task, related)
            }
        }
    }
    return view.toBuilder()
        .setTask(task)
        .setBlockedByPrerequisite(blocked)
        .clearSubtasks().addAllSubtasks(subs)
        .clearRelated().addAllRelated(related)
        .clearSeries().addAllSeries(series)
        .build()
}

/** [t] after edit [e] of its own fields (status, priority, title, notes, reminder, collapse). */
private fun predictOne(t: Task, e: Edit): Task = when (e) {
    is Edit.SetStatus -> withStatus(t, e.status, e.note)
    is Edit.SetPriority -> t.toBuilder().setPriority(e.priority.toProto()).build()
    is Edit.Rename -> t.toBuilder().setTitle(e.title).build()
    is Edit.Notes -> t.toBuilder().setNotes(e.notes).build()
    is Edit.Remind -> withReminder(t, e.atMs)
    is Edit.Collapse -> t.toBuilder().setCollapsed(e.collapsed).build()
    else -> t
}

/** Whether [t] is blocked by an unfinished prerequisite among [related] (domain.Blocked over the known ends). */
private fun blockedBy(t: Task, related: List<Task>): Boolean = t.linksList.any { l ->
    l.role == LinkRole.LINK_ROLE_BLOCKED_BY && related.firstOrNull { it.id == l.taskId }?.let { it.phase != Phase.PHASE_DONE } == true
}

/** Moves subtask [e] (a drop under its parent) between the named subtasks of [subs]. */
private fun moveSub(subs: MutableList<DayTask>, e: Edit.Move) {
    val i = subs.indexOfFirst { it.task.id == e.id }
    if (i < 0) return
    val moving = subs.removeAt(i)
    val at = when {
        e.drop.above != null -> subs.indexOfFirst { it.task.id == e.drop.above } + 1
        e.drop.below != null -> subs.indexOfFirst { it.task.id == e.drop.below }.takeIf { it >= 0 } ?: subs.size
        else -> subs.size
    }.coerceIn(0, subs.size)
    subs.add(at, moving)
}

/** [t] with its link to [other] (if any) replaced by one with [role], in the core's order (links.ts withLink). */
private fun withLink(t: Task, other: String, role: LinkRole): Task {
    val links = t.linksList.filter { it.taskId != other } + TaskLink.newBuilder().setTaskId(other).setRole(role).build()
    return t.toBuilder().clearLinks().addAllLinks(links.sortedWith(compareBy({ it.roleValue }, { it.taskId }))).build()
}

/** [t] without its link to [other]. */
private fun withoutLink(t: Task, other: String): Task =
    if (t.linksList.none { it.taskId == other }) t else t.toBuilder().clearLinks().addAllLinks(t.linksList.filter { it.taskId != other }).build()

/** [t] with its reminder at [atMs] (Unix ms), or none. */
private fun withReminder(t: Task, atMs: Long?): Task =
    if (atMs == null) t.toBuilder().clearRemindAt().build() else t.toBuilder().setRemindAt(timestampOf(atMs)).build()

/** [t] after cadence edit [e]: a new series takes its client-made ID; a stop leaves the ID (its series is no longer listed). */
private fun withSeries(t: Task, e: Edit.Repeat): Task =
    if (e.rule != null && t.seriesId.isEmpty() && e.seriesId != null) t.toBuilder().setSeriesId(e.seriesId).build() else t

/** The listed series after cadence edit [e] of [t] (null when the task isn't known): set or replaced, or removed on a stop. */
private fun repeat(series: List<Series>, t: Task?, e: Edit.Repeat): List<Series> {
    val sid = t?.seriesId?.ifEmpty { null } ?: e.seriesId ?: return series
    val rest = series.filter { it.id != sid }
    return if (e.rule == null) rest else rest + Series.newBuilder().setId(sid).setRecurrence(e.rule).build()
}

/** Links [id] to [other] in a day view, on whichever ends it shows (links.ts predictLink, per side). */
private fun link(tasks: MutableList<DayTask>, id: String, other: String, kind: LinkKind) {
    val hard = kind == LinkKind.LINK_KIND_BLOCKED_BY
    update(tasks, id) { withLink(it, other, if (hard) LinkRole.LINK_ROLE_BLOCKED_BY else LinkRole.LINK_ROLE_DEPENDS_ON) }
    update(tasks, other) { withLink(it, id, if (hard) LinkRole.LINK_ROLE_BLOCKS else LinkRole.LINK_ROLE_NEEDED_BY) }
    val prereq = find(tasks, other)?.let { (i, j) -> if (j < 0) tasks[i].task else tasks[i].getSubtasks(j).task }
    if (hard && prereq != null && prereq.phase != Phase.PHASE_DONE) updateDay(tasks, id) { it.toBuilder().setBlockedByPrerequisite(true).build() }
}

/** Unlinks [id] and [other] in a day view (links.ts predictUnlink); a task left with no Blocked by link isn't blocked. */
private fun unlink(tasks: MutableList<DayTask>, id: String, other: String) {
    for ((a, b) in listOf(id to other, other to id)) {
        update(tasks, a) { withoutLink(it, b) }
        updateDay(tasks, a) { d ->
            if (d.task.linksList.none { it.role == LinkRole.LINK_ROLE_BLOCKED_BY }) d.toBuilder().setBlockedByPrerequisite(false).build() else d
        }
    }
}

/** Adds subtask [e] at the end of its parent's subtasks, when the parent is in the view. */
private fun addSub(tasks: MutableList<DayTask>, e: Edit.AddSub) {
    if (find(tasks, e.id) != null) return
    val i = tasks.indexOfFirst { it.task.id == e.parent }
    if (i < 0) return
    val p = tasks[i]
    val sub = DayTask.newBuilder().setCarriedOver(p.carriedOver).setTask(
        Task.newBuilder().setId(e.id).setTitle(e.title).setParentId(e.parent).setDay(p.task.day).setPhase(Phase.PHASE_TODO),
    ).build()
    tasks[i] = p.toBuilder().addSubtasks(sub).build()
}

/** Changes the day-view entry of [id] (its flags, not only its task). */
private fun updateDay(tasks: MutableList<DayTask>, id: String, change: (DayTask) -> DayTask) {
    val (i, j) = find(tasks, id) ?: return
    tasks[i] = if (j < 0) change(tasks[i]) else tasks[i].toBuilder().setSubtasks(j, change(tasks[i].getSubtasks(j))).build()
}

/** The protobuf timestamp of [ms] (Unix milliseconds). */
internal fun timestampOf(ms: Long): Timestamp =
    Timestamp.newBuilder().setSeconds(Math.floorDiv(ms, 1000L)).setNanos((Math.floorMod(ms, 1000L) * 1_000_000).toInt()).build()

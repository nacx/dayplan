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

import android.util.Log
import com.connectrpc.getOrThrow
import com.google.protobuf.FieldMask
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.ReminderPresets
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.ClearReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.LinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.SearchLinkCandidatesRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.StopRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UnlinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskResponse
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.util.UUID

/**
 * The task detail's state and intents (option B, ADR 0045): a back stack of task IDs, the top one's
 * core view (WatchTask) with the pending edits predicted on it, and every edit the page makes. Each
 * intent reads its task from that view, never from the list, so a linked task on any day is fully
 * editable; edits go through [sink], Today's send path (one [Pending], one writer, one Undo offer).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class DetailModel(
    private val scope: CoroutineScope,
    private val holder: CoreHolder,
    private val pending: Pending,
    private val sink: EditSink,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
    /** The list's "show completed" choice: completed subtasks show in the detail only when it is on (spec). */
    private val showCompleted: Flow<Boolean> = flowOf(true),
) {
    private val ids = MutableStateFlow<List<String>>(emptyList())

    /** The open details' task IDs, the shown one last (empty: closed). */
    val stack: StateFlow<List<String>> get() = ids

    /** Whether a detail is open (the stack isn't empty): Back belongs to the detail while it is. */
    val open: StateFlow<Boolean> = ids.map { it.isNotEmpty() }.stateIn(scope, SharingStarted.Eagerly, false)

    /** The shown task's last core view (null while closed or before its first view). */
    @Volatile private var lastView: WatchTaskResponse? = null

    /**
     * The core view of the shown task, kept like Today's (null while closed or before it arrives).
     * A task this phone just made isn't in the core until its add is answered (its view would read
     * as deleted: ADR 0041's client-made IDs), so its stream opens once the add has settled.
     */
    private val views: Flow<WatchTaskResponse?> = ids.map { it.lastOrNull() }.distinctUntilChanged().flatMapLatest { id ->
        lastView = null
        if (id == null) {
            pending.live(setOf(ViewKey.List))
            flowOf(null)
        } else {
            pending.live(setOf(ViewKey.List, ViewKey.Task(id)))
            flow<WatchTaskResponse?> {
                emit(null)
                val ready = holder.state.first { it is CoreState.Ready } as CoreState.Ready
                pending.edits.first { edits -> edits.none { (it is Edit.Add || it is Edit.AddSub) && it.id == id } }
                keptStream("task", WatchTaskRequest.newBuilder().setTaskId(id).build()) { ready.planner.watchTask() }
                    .onEach { v -> received(id, v) }
                    .collect { emit(it) }
            }
        }
    }.flowOn(calls)

    /** The last page shown, kept while the stack changes until the new top's view arrives. */
    @Volatile private var held: DetailUi? = null

    /**
     * The shown detail, or null when closed (or before the first page's view). While the stack
     * changes (a link followed, Back) the previous page stays until the new top's view arrives, so
     * the page never passes through "closed": follows push, Backs pop, and Back stays handled.
     * Collected only while the page is (the stream and the core's watcher stop in the background);
     * a task deleted meanwhile is the stream's first message when it resumes.
     */
    val detail: StateFlow<DetailUi?> = combine(views, ids, pending.edits, showCompleted) { v, stack, _, completed ->
        val id = stack.lastOrNull()
        val next = when {
            id == null -> null
            v == null || v.deleted || v.task.id != id -> held
            else -> predictDetail(v, pending.pendingFor(ViewKey.Task(id), v.revision)).let { shown ->
                if (shown.deleted) held else detailUi(shown, stack.size - 1, completed)
            }
        }
        held = next
        next
        // Predicted where it is collected (the page's main thread): an edit shows on the next frame
        // without a hop to another dispatcher and back (AC-25). Only the core's stream runs on [calls].
    }.stateIn(scope, SharingStarted.WhileSubscribed(STOP_MS), null)

    private val found = MutableStateFlow<List<LinkCandidateUi>>(emptyList())

    /** The link picker's candidates for its last search. */
    val candidates: StateFlow<List<LinkCandidateUi>> get() = found

    @Volatile private var searchJob: Job? = null

    /** Notes typed but not sent yet (the autosave run), with the token of their at-once prediction. */
    private class Typed(val edit: Edit.Notes, val token: Long)

    @Volatile private var typed: Typed? = null

    @Volatile private var saveJob: Job? = null

    /** Titles typed but not committed yet (the detail's title, a subtask's rename), by task. */
    private val titles = java.util.concurrent.ConcurrentHashMap<String, String>()

    /** Sends edit [e] through the sink, timing it from here to the page's composition (AC-25, EditTiming). */
    private fun edit(e: Edit, send: suspend (PlannerServiceClientInterface) -> Long): Long? {
        EditTiming.released()
        return sink.edit(e, send)
    }

    /** Task [id]'s view arrived: it settles the pending edits; a deleted task leaves the stack. */
    private fun received(id: String, v: WatchTaskResponse) {
        pending.received(ViewKey.Task(id), v.revision)
        lastView = v
        if (v.deleted && ids.value.lastOrNull() == id) {
            ids.value = ids.value.dropLast(1)
            sink.notify(Notice.TaskDeleted)
        }
    }

    /** Opens task [id]'s detail from the list (the stack starts over). */
    fun open(id: String) {
        EditTiming.released() // AC-25: tap to the detail's first composition, in-app
        flush()
        ids.value = listOf(id)
    }

    /** Opens task [id]'s detail on top of the shown one (a link or a subtask). */
    fun follow(id: String) {
        flush()
        if (ids.value.lastOrNull() != id) ids.value = ids.value + id
    }

    /** Back: pops the shown detail; false when none was open. */
    fun back(): Boolean {
        if (ids.value.isEmpty()) return false
        flush()
        ids.value = ids.value.dropLast(1)
        return true
    }

    /** Closes every detail (a reveal, a delete of the shown task). */
    fun clear() {
        flush()
        ids.value = emptyList()
    }

    /** The shown task as predicted (null while closed, before its view, or deleted). */
    private fun shown(): WatchTaskResponse? {
        val id = ids.value.lastOrNull() ?: return null
        val v = lastView?.takeIf { !it.deleted && it.task.id == id } ?: return null
        return predictDetail(v, pending.pendingFor(ViewKey.Task(id), v.revision)).takeIf { !it.deleted }
    }

    /** Renames the shown task (one line, trimmed; an empty title changes nothing). */
    fun rename(title: String) {
        val t = shown()?.task ?: return
        rename(t.id, title)
    }

    /** Renames task [id] (the detail's or one of its subtasks) to [title]; a blank title changes nothing. */
    fun rename(id: String, title: String) {
        titles.remove(id)
        renameTask(id, title, knownTitle(id))
    }

    /**
     * Task [id]'s title as typed so far, not committed (no Done, the field still focused): committed
     * for that task when the page is left (back, a link, a reveal), whichever task shows then.
     */
    fun typingTitle(id: String, title: String) {
        titles[id] = title
    }

    /** Task [id]'s title in the shown view (itself or a subtask), or null when it isn't there. */
    private fun knownTitle(id: String): String? {
        val v = shown() ?: return null
        return if (v.task.id == id) v.task.title else v.subtasksList.firstOrNull { it.task.id == id }?.task?.title
    }

    private fun renameTask(id: String, title: String, current: String?) {
        val clean = titleInput(title).trim()
        if (clean.isEmpty() || clean == current) return
        edit(Edit.Rename(id, clean)) { p ->
            p.updateTask(
                UpdateTaskRequest.newBuilder().setClientId(TODAY_CLIENT)
                    .setTask(Task.newBuilder().setId(id).setTitle(clean))
                    .setUpdateMask(FieldMask.newBuilder().addPaths("title")).build(),
            ).getOrThrow().revision
        }
    }

    /**
     * Saves [text] as the shown task's notes, typed in edit [session] (autosave, ADR 0045): shown at
     * once, sent [SAVE_MS] after the last keystroke (one edit per run, coalesced by the session into
     * one undo step), and at once when the detail is left.
     */
    fun notes(text: String, session: String) {
        val t = shown()?.task ?: return
        val e = Edit.Notes(t.id, text.takeCodePoints(MAX_NOTES), session)
        // Shown at once (a Notes edit replaces its session's pending one); sent after a pause.
        val token = pending.add(e)
        typed = Typed(e, token)
        saveJob?.cancel()
        saveJob = scope.launch {
            delay(SAVE_MS)
            flush()
        }
    }

    /** Sends what is typed but not committed: the notes, and any title (leaving the detail, or the autosave's pause). */
    private fun flush() {
        for ((id, title) in titles.toMap()) rename(id, title)
        saveJob?.cancel()
        val t = typed ?: return
        typed = null
        // The send replaces the at-once prediction (same task and session); without a core, drop it.
        if (sendNotes(t.edit) == null) pending.drop(t.token)
    }

    private fun sendNotes(e: Edit.Notes): Long? = edit(e) { p ->
        p.updateTask(
            UpdateTaskRequest.newBuilder().setClientId(TODAY_CLIENT)
                .setTask(Task.newBuilder().setId(e.id).setNotes(e.notes))
                .setUpdateMask(FieldMask.newBuilder().addPaths("notes"))
                .setEditSession(e.session).build(),
        ).getOrThrow().revision
    }

    /** Flips the notes' task-list checkbox on source [line] (Go's rule, the bridge's ToggleTaskLine). */
    fun toggleChecklist(line: Int) {
        val t = shown()?.task ?: return
        val handle = (holder.state.value as? CoreState.Ready)?.handle ?: return
        flush()
        val next = handle.toggleTaskLine(t.notes, line)
        if (next != t.notes) sendNotes(Edit.Notes(t.id, next, UUID.randomUUID().toString()))
    }

    /** Sets the shown task's status, with [note] for the statuses that take one. */
    fun setStatus(status: Status, note: String = "") {
        val t = shown()?.task ?: return
        statusIntent(t, status, note).let { edit(it.edit, it.send) }
    }

    /** Sets the shown task's priority. */
    fun setPriority(priority: Priority) {
        val t = shown()?.task ?: return
        priorityIntent(t.id, priority).let { edit(it.edit, it.send) }
    }

    /** Moves the shown task to the end of [day]; nothing for its own day or a completed task. */
    fun moveToDay(day: LocalDate) {
        val t = shown()?.task ?: return
        if (t.day.toLocalDate() == day || t.phase == Phase.PHASE_DONE) return
        dropIntent(t.id, day, Drop()).let { edit(it.edit, it.send) }
    }

    /** Deletes the shown task (with Undo), closing every detail first so its own delete shows no notice. */
    fun delete() {
        val v = shown() ?: return
        val snapshot = DayTask.newBuilder().setTask(v.task.toBuilder().setNotes(""))
            .setHasNotes(v.task.notes.isNotBlank())
            .setBlockedByPrerequisite(v.blockedByPrerequisite)
            .addAllSubtasks(v.subtasksList).build()
        clear()
        // Its index among its siblings isn't in its view: Today finds it in its list (-1).
        EditTiming.released()
        sink.delete(snapshot, -1, v.task.day.toLocalDate())
    }

    /** Adds a subtask [title] at the end of the shown task's subtasks; nothing for a blank title, a subtask or a completed task. */
    fun addSubtask(title: String) {
        val p = shown()?.task ?: return
        val clean = titleInput(title).trim()
        if (clean.isEmpty() || p.parentId.isNotEmpty() || p.phase == Phase.PHASE_DONE) return
        val id = UUID.randomUUID().toString() // client-made, so the pending row is the confirmed one (ADR 0014)
        edit(Edit.AddSub(id, p.id, clean)) { planner ->
            planner.addTask(
                AddTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).setTitle(clean)
                    .setParentTaskId(p.id).setDay(p.day).build(),
            ).getOrThrow().revision
        }
    }

    /** The shown task's predicted view and subtask [id]'s index in it. */
    private fun subtask(id: String): Pair<WatchTaskResponse, Int>? {
        val v = shown() ?: return null
        val i = v.subtasksList.indexOfFirst { it.task.id == id }
        return if (i < 0) null else v to i
    }

    /** Renames subtask [id]. */
    fun renameSubtask(id: String, title: String) = rename(id, title)

    /** Cycles subtask [id]'s status (To do → In progress → Done → back), as the row's check. */
    fun cycleSubtask(id: String) {
        val (v, i) = subtask(id) ?: return
        cycleIntent(v.getSubtasks(i).task).let { edit(it.edit, it.send) }
    }

    /** A swipe right on subtask [id]: Done, or back to To do when done (the row's swipe). */
    fun toggleSubtaskDone(id: String) {
        val (v, i) = subtask(id) ?: return
        val t = v.getSubtasks(i).task
        val to = if (t.phase == Phase.PHASE_DONE) Status.TODO else Status.DONE
        statusIntent(t, to, null).let { edit(it.edit, it.send) }
    }

    /** Moves subtask [id] between [above] and [below] (null: an end) under the shown task, on its day. */
    fun reorderSubtask(id: String, above: String?, below: String?) {
        val (v, _) = subtask(id) ?: return
        dropIntent(id, v.task.day.toLocalDate(), Drop(above, below, v.task.id)).let { edit(it.edit, it.send) }
    }

    /** Deletes subtask [id] (with Undo), its snapshot and index taken from the task view. */
    fun deleteSubtask(id: String) {
        val (v, i) = subtask(id) ?: return
        EditTiming.released()
        sink.delete(v.getSubtasks(i), i, v.task.day.toLocalDate())
    }

    /** Links the shown task to [other] as [kind] (a link between the two is replaced). */
    fun link(other: String, kind: LinkKind) {
        val t = shown()?.task ?: return
        if (other == t.id) return
        edit(Edit.Link(t.id, other, kind)) { p ->
            p.linkTasks(
                LinkTasksRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).setPrerequisiteTaskId(other).setKind(kind).build(),
            ).getOrThrow().revision
        }
    }

    /** Removes the link between the shown task and [other]. */
    fun unlink(other: String) {
        val t = shown()?.task ?: return
        edit(Edit.Unlink(t.id, other)) { p ->
            p.unlinkTasks(UnlinkTasksRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).setOtherTaskId(other).build()).getOrThrow().revision
        }
    }

    /**
     * Searches link candidates for [query] (empty: the shown task's day) for picking with [kind]:
     * the latest search wins. A candidate that would close a Blocked by cycle is disabled (the Mac's
     * LinkPopover rule), unless it already is its Blocked by link, whose pick unlinks it.
     */
    fun search(query: String, kind: LinkKind) {
        val t = shown()?.task ?: return
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return
        searchJob?.cancel()
        EditTiming.released() // AC-25: keystroke to the candidates composed, in-app
        searchJob = scope.launch(calls) {
            val req = SearchLinkCandidatesRequest.newBuilder().setTaskId(t.id).setQuery(query).setDay(t.day).setPageSize(SEARCH_SIZE).build()
            val answer = runCatching { planner.searchLinkCandidates(req).getOrThrow() }.getOrElse { e ->
                Log.w(LogcatSink.TAG, "link search failed: ${e::class.simpleName}")
                return@launch
            }
            val linked = t.linksList.associate { it.taskId to it.role.kind() }
            val own = t.day.toLocalDate()
            found.value = answer.candidatesList.map { c ->
                val k = linked[c.task.id]
                LinkCandidateUi(
                    id = c.task.id,
                    title = c.task.title,
                    day = c.task.day.toLocalDate().takeIf { it != own },
                    linked = k,
                    disabled = kind == LinkKind.LINK_KIND_BLOCKED_BY && c.createsCycle && k != LinkKind.LINK_KIND_BLOCKED_BY,
                )
            }
        }
    }

    /** Makes the shown task repeat with [rule] (its series, or a new one with a client-made ID). */
    fun setRepeat(rule: Recurrence) {
        val t = shown()?.task ?: return
        val sid = t.seriesId.ifEmpty { UUID.randomUUID().toString() }
        edit(Edit.Repeat(t.id, rule, sid)) { p ->
            val req = SetRecurrenceRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).setRecurrence(rule)
            if (t.seriesId.isEmpty()) req.setSeriesId(sid)
            p.setRecurrence(req.build()).getOrThrow().revision
        }
    }

    /** Stops the shown task's series. */
    fun stopRepeat() {
        val t = shown()?.task ?: return
        edit(Edit.Repeat(t.id, null, null)) { p ->
            p.stopRecurrence(StopRecurrenceRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).build()).getOrThrow().revision
        }
    }

    /** The quick reminder choices now (Go's rule, at this model's clock and zone), or null when the core isn't open. */
    fun presets(): ReminderPresets? {
        val handle = (holder.state.value as? CoreState.Ready)?.handle ?: return null
        return handle.reminderPresets(clock.millis(), clock.zone.id)
    }

    /** Sets the shown task's reminder at [atMs] (Unix ms). */
    fun setReminder(atMs: Long) {
        val t = shown()?.task ?: return
        edit(Edit.Remind(t.id, atMs)) { p ->
            p.setReminder(
                SetReminderRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).setRemindAt(timestampOf(atMs)).build(),
            ).getOrThrow().revision
        }
    }

    /** Clears the shown task's reminder. */
    fun clearReminder() {
        val t = shown()?.task ?: return
        edit(Edit.Remind(t.id, null)) { p ->
            p.clearReminder(ClearReminderRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(t.id).build()).getOrThrow().revision
        }
    }

    /** The page's state from the predicted view [v], [depth] details deep; completed subtasks only when [completed]. */
    private fun detailUi(v: WatchTaskResponse, depth: Int, completed: Boolean): DetailUi {
        val t = v.task
        val own = t.day.toLocalDate()
        val related = v.relatedList.associateBy { it.id }
        val groups = LinkGroup.entries.mapNotNull { g ->
            val links = t.linksList.filter { it.role.group() == g }.mapNotNull { l ->
                val o = related[l.taskId] ?: return@mapNotNull null
                val done = o.phase == Phase.PHASE_DONE
                LinkUi(o.id, o.title, o.phase.toStatus(), done, o.day.toLocalDate().takeIf { it != own }, g == LinkGroup.BLOCKED_BY && !done)
            }
            if (links.isEmpty()) null else LinkGroupUi(g, links)
        }
        val series = v.seriesList.firstOrNull { t.seriesId.isNotEmpty() && it.id == t.seriesId }
        return DetailUi(
            id = t.id,
            title = t.title,
            day = own,
            status = t.phase.toStatus(),
            statusNote = t.statusNote,
            priority = t.priority.toPriority(),
            done = t.phase == Phase.PHASE_DONE,
            isSubtask = t.parentId.isNotEmpty(),
            notes = t.notes,
            subtasks = v.subtasksList.filter { completed || it.task.phase != Phase.PHASE_DONE }.map { s ->
                SubtaskUi(s.task.id, s.task.title, s.task.phase.toStatus(), s.task.phase == Phase.PHASE_DONE, s.hasNotes, s.blockedByPrerequisite)
            },
            links = groups,
            repeat = if (t.parentId.isNotEmpty()) null else series?.let { s -> cadenceText(s.recurrence)?.let { RepeatUi(it, s.recurrence) } },
            reminder = if (t.hasRemindAt()) {
                val at = Instant.ofEpochSecond(t.remindAt.seconds, t.remindAt.nanos.toLong())
                DetailReminderUi(at.toEpochMilli(), reminderWhen(at, clock.zone))
            } else {
                null
            },
            depth = depth,
        )
    }

    private companion object {
        /** How long after the last keystroke the notes are saved (the Mac's NOTES_SAVE_MS). */
        const val SAVE_MS = 300L

        /** The most link candidates a search lists (the core's cap). */
        const val SEARCH_SIZE = 20

        /** How long the page's stream outlives its last collector (a rotation, a short trip away). */
        const val STOP_MS = 5_000L
    }
}

/** The group a link of this role shows in. */
private fun LinkRole.group(): LinkGroup? = when (this) {
    LinkRole.LINK_ROLE_BLOCKED_BY -> LinkGroup.BLOCKED_BY
    LinkRole.LINK_ROLE_BLOCKS -> LinkGroup.BLOCKS
    LinkRole.LINK_ROLE_DEPENDS_ON -> LinkGroup.DEPENDS_ON
    LinkRole.LINK_ROLE_NEEDED_BY -> LinkGroup.NEEDED_BY
    else -> null
}

/**
 * The kind this task is linked to the other with, read from its own side (the Mac's LinkPopover
 * roleOf): Blocked by or Depends on; a link the other way (Blocks, Needed by) is none, so a pick
 * replaces it rather than unlinking.
 */
private fun LinkRole.kind(): LinkKind? = when (this) {
    LinkRole.LINK_ROLE_BLOCKED_BY -> LinkKind.LINK_KIND_BLOCKED_BY
    LinkRole.LINK_ROLE_DEPENDS_ON -> LinkKind.LINK_KIND_DEPENDS_ON
    else -> null
}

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

import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.time.LocalDate

/** One pending write, predicted on the view until a view at its answer's revision confirms it (ADR 0039, 0041). */
sealed interface Edit {
    /** The task it targets (an add's client-made ID). */
    val id: String

    /** A new top-level task at the end of [day]. */
    data class Add(override val id: String, val title: String, val day: LocalDate) : Edit

    /** A status change; [note] is the status note the row shows after it (see predictedNote). */
    data class SetStatus(override val id: String, val status: Status, val note: String) : Edit

    /** A priority change. */
    data class SetPriority(override val id: String, val priority: Priority) : Edit

    /**
     * A delete of the task (and its subtasks); [snapshot] and [index] let an undo put it back. [day]
     * is the view day it was deleted from (null: any view).
     */
    data class Delete(override val id: String, val snapshot: DayTask, val index: Int, val day: LocalDate? = null) : Edit

    /** An undone delete: [snapshot] back at top-level [index] (or under its parent) in the view of [day] (null: any). */
    data class Restore(override val id: String, val snapshot: DayTask, val index: Int, val day: LocalDate? = null) : Edit

    /** A drop of the task (and its subtasks) at [drop] in the view of [day] (DropTask, NestTask or UnnestTask). */
    data class Move(override val id: String, val drop: Drop, val day: LocalDate) : Edit

    /** A collapse or expand of a parent's subtasks (a view preference: it fails silently). */
    data class Collapse(override val id: String, val collapsed: Boolean) : Edit

    /** A new title (UpdateTask title). */
    data class Rename(override val id: String, val title: String) : Edit

    /**
     * New notes (UpdateTask notes) typed in edit [session]: a later Notes of the same task and
     * session replaces this one while it is pending (one per autosave run, ADR 0045).
     */
    data class Notes(override val id: String, val notes: String, val session: String) : Edit

    /** A new subtask [title] with client-made [id] at the end of [parent]'s subtasks. */
    data class AddSub(override val id: String, val parent: String, val title: String) : Edit

    /** A link from the task to [other] as [kind], replacing any link between the two (LinkTasks). */
    data class Link(override val id: String, val other: String, val kind: LinkKind) : Edit

    /** The link between the task and [other] removed (UnlinkTasks). */
    data class Unlink(override val id: String, val other: String) : Edit

    /**
     * A cadence set (SetRecurrence) with the client-made [seriesId] for a series it creates, or
     * stopped (StopRecurrence) when [rule] is null.
     */
    data class Repeat(override val id: String, val rule: Recurrence?, val seriesId: String?) : Edit

    /** A reminder set at [atMs] (Unix ms, SetReminder), or cleared (ClearReminder) when null. */
    data class Remind(override val id: String, val atMs: Long?) : Edit
}

/** A view that settles pending edits: the day or week list, or one task's detail (ADR 0045). */
sealed interface ViewKey {
    /** The list's view (Day's WatchDay or Week's WatchDays). */
    data object List : ViewKey

    /** The detail's view of task [id] (WatchTask). */
    data class Task(val id: String) : ViewKey
}

/**
 * The pending edits, in the order they were made, each with a token and, once the core answered,
 * the answer's revision. An answered edit stays until every live view (the list, and the detail's
 * task while it is open: ADR 0045) has reached its revision, so a view predicts it until that view
 * shows it ([pendingFor]); a failed edit is dropped at once. A Notes edit replaces the same task
 * and session's earlier one while that one is pending (one per autosave run). Thread-safe: taps
 * add from the main thread, answers and views settle from others.
 */
class Pending {
    private class Entry(val edit: Edit, val token: Long, val revision: Long?)

    private var entries = emptyList<Entry>()
    private var tokens = 0L

    /** The views that settle edits; the list's alone until a detail opens. */
    private var views: Set<ViewKey> = setOf(ViewKey.List)

    /** The revision of the last view of each kind received, to settle answers that arrive after it. */
    private val seen = HashMap<ViewKey, Long>()
    private val mutable = MutableStateFlow<List<Edit>>(emptyList())

    /** The pending edits, oldest first. */
    val edits: StateFlow<List<Edit>> get() = mutable

    /** Adds [edit] (shown at once) and returns its token; a Notes edit replaces its session's pending one. */
    fun add(edit: Edit): Long = synchronized(this) {
        val token = ++tokens
        val kept = if (edit is Edit.Notes) {
            entries.filterNot { (it.edit as? Edit.Notes)?.let { n -> n.id == edit.id && n.session == edit.session } == true }
        } else {
            entries
        }
        publish(kept + Entry(edit, token, null))
        token
    }

    /** The core answered edit [token] at [revision]: dropped now if every live view already reached it. */
    fun settle(token: Long, revision: Long): Unit = synchronized(this) {
        if (entries.none { it.token == token }) return
        publish(
            entries.mapNotNull {
                when {
                    it.token != token -> it
                    reached(revision) -> null
                    else -> Entry(it.edit, token, revision)
                }
            },
        )
    }

    /** The views now live: an answered edit is dropped once each of them reached its revision. */
    fun live(views: Set<ViewKey>): Unit = synchronized(this) {
        this.views = views
        seen.keys.retainAll(views)
        prune()
    }

    /** The list's view at [viewRevision] arrived (see the per-view [received]). */
    fun received(viewRevision: Long) = received(ViewKey.List, viewRevision)

    /** A view of [view] at [viewRevision] arrived: drops every edit each live view has now reached. */
    fun received(view: ViewKey, viewRevision: Long): Unit = synchronized(this) {
        // A view never moves a settled revision back (a late view of an older revision).
        seen[view] = maxOf(seen[view] ?: -1L, viewRevision)
        prune()
    }

    /**
     * The edits [view] at [viewRevision] still predicts: unanswered, or answered after that
     * revision (the revision alone decides: [view] names the caller).
     */
    @Suppress("UNUSED_PARAMETER")
    fun pendingFor(view: ViewKey, viewRevision: Long): List<Edit> = synchronized(this) {
        entries.filter { it.revision == null || it.revision > viewRevision }.map { it.edit }
    }

    /** Drops edit [token] (it failed, or it is no longer wanted). */
    fun drop(token: Long): Unit = synchronized(this) {
        publish(entries.filter { it.token != token })
    }

    /** Whether every live view has reached [revision]. */
    private fun reached(revision: Long): Boolean = views.all { (seen[it] ?: -1L) >= revision }

    private fun prune() = publish(entries.filter { it.revision == null || !reached(it.revision) })

    private fun publish(next: List<Entry>) {
        if (next.size == entries.size && next.zip(entries).all { (a, b) -> a === b }) return
        entries = next
        mutable.value = next.map { it.edit }
    }
}

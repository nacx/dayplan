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

    /** A delete of the task (and its subtasks); [snapshot] and [index] let an undo put it back. */
    data class Delete(override val id: String, val snapshot: DayTask, val index: Int) : Edit

    /** An undone delete: [snapshot] back at top-level [index] (or under its parent) until confirmed. */
    data class Restore(override val id: String, val snapshot: DayTask, val index: Int) : Edit

    /** A collapse or expand of a parent's subtasks (a view preference: it fails silently). */
    data class Collapse(override val id: String, val collapsed: Boolean) : Edit
}

/**
 * The pending edits, in the order they were made, each with a token and, once the core answered,
 * the answer's revision. An edit is dropped once a view at or past its revision arrives (it is
 * then in the view), or when it fails.
 */
class Pending {
    private val mutable = MutableStateFlow<List<Edit>>(emptyList())

    /** The pending edits, oldest first. */
    val edits: StateFlow<List<Edit>> get() = mutable

    /** Adds [edit] (shown at once) and returns its token. */
    fun add(edit: Edit): Long = TODO("slice 2")

    /** The core answered edit [token] at [revision]: dropped now if a view at [revision] already arrived. */
    fun settle(token: Long, revision: Long): Unit = TODO("slice 2")

    /** A view at [viewRevision] arrived: drops every edit answered at or before it. */
    fun received(viewRevision: Long): Unit = TODO("slice 2")

    /** Drops edit [token] (it failed, or it is no longer wanted). */
    fun drop(token: Long): Unit = TODO("slice 2")
}

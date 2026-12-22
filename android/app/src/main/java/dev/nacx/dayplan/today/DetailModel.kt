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

import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.ReminderPresets
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.time.Clock
import java.time.LocalDate

/**
 * The task detail's state and intents (option B, ADR 0045): a back stack of task IDs, the top one's
 * core view (WatchTask) with the pending edits predicted on it, and every edit the page makes. Each
 * intent reads its task from that view, never from the list, so a linked task on any day is fully
 * editable; edits go through [sink], Today's send path.
 */
class DetailModel(
    private val scope: CoroutineScope,
    private val holder: CoreHolder,
    private val pending: Pending,
    private val sink: EditSink,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
) {
    private val ids = MutableStateFlow<List<String>>(emptyList())

    /** The open details' task IDs, the shown one last (empty: closed). */
    val stack: StateFlow<List<String>> get() = ids

    /** The shown detail, or null when closed (or its first view hasn't arrived). */
    val detail: StateFlow<DetailUi?> = MutableStateFlow(null)

    /** The link picker's candidates for its last search. */
    val candidates: StateFlow<List<LinkCandidateUi>> = MutableStateFlow(emptyList())

    /** Opens task [id]'s detail from the list (the stack starts over). */
    fun open(id: String): Unit = TODO()

    /** Opens task [id]'s detail on top of the shown one (a link or a subtask). */
    fun follow(id: String): Unit = TODO()

    /** Back: pops the shown detail; false when none was open. */
    fun back(): Boolean = TODO()

    /** Closes every detail (a reveal, a delete of the shown task). */
    fun clear(): Unit = TODO()

    /** Renames the shown task (one line, trimmed; an empty title changes nothing). */
    fun rename(title: String): Unit = TODO()

    /** Saves [text] as the shown task's notes, typed in edit [session] (autosave, ADR 0045). */
    fun notes(text: String, session: String): Unit = TODO()

    /** Flips the notes' task-list checkbox on source [line] (Go's rule, the bridge's ToggleTaskLine). */
    fun toggleChecklist(line: Int): Unit = TODO()

    /** Sets the shown task's status, with [note] for the statuses that take one. */
    fun setStatus(status: Status, note: String = ""): Unit = TODO()

    /** Sets the shown task's priority. */
    fun setPriority(priority: Priority): Unit = TODO()

    /** Moves the shown task to the end of [day]. */
    fun moveToDay(day: LocalDate): Unit = TODO()

    /** Deletes the shown task (with Undo) and closes every detail. */
    fun delete(): Unit = TODO()

    /** Adds a subtask [title] at the end of the shown task's subtasks. */
    fun addSubtask(title: String): Unit = TODO()

    /** Renames subtask [id]. */
    fun renameSubtask(id: String, title: String): Unit = TODO()

    /** Cycles subtask [id]'s status (To do → In progress → Done → To do), as the row's check. */
    fun cycleSubtask(id: String): Unit = TODO()

    /** Moves subtask [id] between [above] and [below] (null: an end) under the shown task. */
    fun reorderSubtask(id: String, above: String?, below: String?): Unit = TODO()

    /** Deletes subtask [id] (with Undo). */
    fun deleteSubtask(id: String): Unit = TODO()

    /** Links the shown task to [other] as [kind]. */
    fun link(other: String, kind: LinkKind): Unit = TODO()

    /** Removes the link between the shown task and [other]. */
    fun unlink(other: String): Unit = TODO()

    /** Searches link candidates for [query] (empty: the shown day's tasks), for picking with [kind]. */
    fun search(query: String, kind: LinkKind): Unit = TODO()

    /** Makes the shown task repeat with [rule]. */
    fun setRepeat(rule: Recurrence): Unit = TODO()

    /** Stops the shown task's series. */
    fun stopRepeat(): Unit = TODO()

    /** The quick reminder choices now (Go's rule), or null when the core isn't open. */
    fun presets(): ReminderPresets? = TODO()

    /** Sets the shown task's reminder at [atMs] (Unix ms). */
    fun setReminder(atMs: Long): Unit = TODO()

    /** Clears the shown task's reminder. */
    fun clearReminder(): Unit = TODO()
}

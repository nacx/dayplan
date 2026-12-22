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

import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import java.time.LocalDate

/**
 * What a task's detail page shows (option B, ADR 0045): the predicted task view, formatted. The
 * core's view decides everything; this only carries it to the page.
 */
data class DetailUi(
    /** The task's ID. */
    val id: String,
    /** Its title. */
    val title: String,
    /** Its own day (the app bar's title). */
    val day: LocalDate,
    /** Its status and the status note the row shows. */
    val status: Status,
    val statusNote: String,
    /** Its priority. */
    val priority: Priority,
    /** Completed: Repeat and Reminder are read-only, Move to day… and Add subtask aren't offered. */
    val done: Boolean,
    /** A subtask: no Subtasks or Repeat section. */
    val isSubtask: Boolean,
    /** The notes' Markdown ("" for none). */
    val notes: String,
    /** Its subtasks, in order (empty on a subtask). */
    val subtasks: List<SubtaskUi>,
    /** The non-empty link groups, in [LinkGroup] order. */
    val links: List<LinkGroupUi>,
    /** The cadence, or null when it doesn't repeat. */
    val repeat: RepeatUi?,
    /** The reminder, or null when it has none. */
    val reminder: DetailReminderUi?,
    /** How many details are open under this one (0: opened from the list); Back pops one. */
    val depth: Int,
)

/** A subtask of the detail's task. */
data class SubtaskUi(
    val id: String,
    val title: String,
    val status: Status,
    val done: Boolean,
    val hasNotes: Boolean,
    val blocked: Boolean,
)

/** The four ways a link reads from the task, in the order they show (links.ts LINK_GROUPS). */
enum class LinkGroup { BLOCKED_BY, BLOCKS, DEPENDS_ON, NEEDED_BY }

/** The links of one group. */
data class LinkGroupUi(val group: LinkGroup, val links: List<LinkUi>)

/** One link: the other task, its day when it differs from the detail's, and its emphasis. */
data class LinkUi(
    val id: String,
    val title: String,
    val status: Status,
    val done: Boolean,
    /** The other task's day, or null when it is the detail's own day. */
    val day: LocalDate?,
    /** An unfinished blocker (a Blocked by link to an unfinished task). */
    val blocking: Boolean,
)

/** A cadence: its [text] (as the row's) and its [rule], to fill the editor. */
data class RepeatUi(val text: String, val rule: Recurrence)

/** A reminder at [atMs] (Unix ms), and its full date and time [text]. */
data class DetailReminderUi(val atMs: Long, val text: String)

/** A link picker candidate (SearchLinkCandidates). */
data class LinkCandidateUi(
    val id: String,
    val title: String,
    /** Its day, or null when it is the shown day. */
    val day: LocalDate?,
    /** The kind it is linked with now, or null when it isn't linked. */
    val linked: LinkKind?,
    /** Linking it with the picker's kind would create a cycle: shown disabled. */
    val disabled: Boolean,
)

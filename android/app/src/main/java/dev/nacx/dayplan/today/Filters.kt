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

// The priority and status filters (spec unified-filters, ADR 0047): presentation only, in memory,
// computed from the view's fields (phase, priority, blocked_by_prerequisite). The twin of the
// desktop's filter-rules.ts; both read test/fixtures/filters.json.

/** The selected priorities and statuses (multi-select); an empty set leaves that dimension off. */
data class TaskFilters(
    val priorities: Set<Priority> = emptySet(),
    val statuses: Set<Status> = emptySet(),
) {
    /** Some value is selected. */
    val active: Boolean get() = priorities.isNotEmpty() || statuses.isNotEmpty()

    /** How many values are selected (the filter button's badge). */
    val count: Int get() = priorities.size + statuses.size

    /** A stable key of the selection, whatever the toggle order: part of the leave diff's scope. */
    val key: String get() = priorities.sorted().joinToString(",") + "|" + statuses.sorted().joinToString(",")

    /** Done is selected: done rows show whatever show completed is. */
    val showsDone: Boolean get() = Status.DONE in statuses

    /** [p] toggled in or out. */
    fun toggle(p: Priority): TaskFilters = copy(priorities = if (p in priorities) priorities - p else priorities + p)

    /** [s] toggled in or out. */
    fun toggle(s: Status): TaskFilters = copy(statuses = if (s in statuses) statuses - s else statuses + s)
}

/** Per-option counts of top-level tasks: each dimension applies only the other one's selection. */
data class FilterCounts(
    val priority: Map<Priority, Int> = emptyMap(),
    val status: Map<Status, Int> = emptyMap(),
)

/**
 * Whether [t] is in status [s]: Blocked also matches an open task blocked by a prerequisite; Done
 * matches only done tasks, and a done task matches no other status.
 */
fun statusMatches(t: DayTask, s: Status): Boolean {
    val own = t.task.phase.toStatus()
    if (s == Status.DONE || own == Status.DONE) return own == s
    return own == s || (s == Status.BLOCKED && t.blockedByPrerequisite)
}

private fun TaskFilters.priorityPasses(t: DayTask) = priorities.isEmpty() || t.task.priority.toPriority() in priorities

private fun TaskFilters.statusPasses(t: DayTask) = statuses.isEmpty() || statuses.any { statusMatches(t, it) }

/** Both dimensions: OR within a dimension, AND across; true when nothing is selected. */
fun TaskFilters.matches(t: DayTask): Boolean = priorityPasses(t) && statusPasses(t)

/**
 * Counts over top-level [tasks] before the show-completed filter (the week: every day's tasks,
 * deduped by id). Priority: open tasks (and done ones while Done is selected) passing the status
 * selection. Status: open tasks in that status (done tasks for Done) passing the priority selection.
 */
fun filterCounts(tasks: List<DayTask>, f: TaskFilters): FilterCounts {
    val priority = Priority.entries.associateWith { 0 }.toMutableMap()
    val status = Status.entries.associateWith { 0 }.toMutableMap()
    for (t in tasks) {
        val done = t.task.phase.toStatus() == Status.DONE
        if ((!done || f.showsDone) && f.statusPasses(t)) priority.merge(t.task.priority.toPriority(), 1, Int::plus)
        if (!f.priorityPasses(t)) continue
        for (s in Status.entries) if (statusMatches(t, s)) status.merge(s, 1, Int::plus)
    }
    return FilterCounts(priority, status)
}

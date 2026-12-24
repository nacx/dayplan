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
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import java.io.File
import java.time.LocalDateTime
import java.time.ZoneId
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

// The shared filter cases (test/fixtures/filters.json, ADR 0047): the Mac's filter-rules.test.ts
// reads the same ones, so both apps filter and count alike.
class FiltersTest {
    private val zone = ZoneId.of("Europe/Madrid")
    private val now = LocalDateTime.of(2026, 12, 1, 14, 20).atZone(zone).toInstant()

    @Suppress("UNCHECKED_CAST")
    private val cases: List<Map<String, Any?>> by lazy {
        // Gradle runs unit tests from the module directory (android/app).
        val file = generateSequence(File("").absoluteFile) { it.parentFile }
            .map { File(it, "test/fixtures/filters.json") }
            .first { it.isFile }
        (MiniJson(file.readText()).value() as Map<String, Any?>).getValue("cases") as List<Map<String, Any?>>
    }

    private val statusKeys = mapOf(
        "todo" to Status.TODO, "doing" to Status.DOING, "feedback" to Status.FEEDBACK, "review" to Status.REVIEW,
        "followup" to Status.FOLLOW_UP, "blocked" to Status.BLOCKED, "done" to Status.DONE,
    )
    private val priorityKeys = mapOf("high" to Priority.HIGH, "medium" to Priority.MEDIUM, "low" to Priority.LOW, "none" to Priority.NONE)

    /** The case's tasks as a view: subtasks (listed right after their parent) under it. */
    @Suppress("UNCHECKED_CAST")
    private fun view(c: Map<String, Any?>): WatchDayResponse {
        val specs = c.getValue("tasks") as List<Map<String, Any?>>
        fun day(m: Map<String, Any?>) = DayTask.newBuilder()
            .setTask(
                Task.newBuilder().setId(m.getValue("id") as String).setTitle(m.getValue("id") as String)
                    .setPhase(Phase.valueOf(m.getValue("phase") as String))
                    .setPriority(ProtoPriority.valueOf(m.getValue("priority") as String)),
            )
            .setBlockedByPrerequisite(m["linkBlocked"] == true)
        val tops = specs.filter { it["parent"] == null }.map { top ->
            day(top).addAllSubtasks(specs.filter { it["parent"] == top["id"] }.map { day(it).build() }).build()
        }
        return WatchDayResponse.newBuilder()
            .setDay(com.google.type.Date.newBuilder().setYear(2026).setMonth(12).setDay(1))
            .addAllTasks(tops).build()
    }

    @Suppress("UNCHECKED_CAST")
    private fun filters(c: Map<String, Any?>) = TaskFilters(
        (c.getValue("priorities") as List<String>).map { ProtoPriority.valueOf(it).toPriority() }.toSet(),
        (c.getValue("statuses") as List<String>).map { statusKeys.getValue(it) }.toSet(),
    )

    @Test
    fun casesAreLoaded() {
        assertTrue("filters.json has cases", cases.isNotEmpty())
    }

    @Suppress("UNCHECKED_CAST")
    @Test
    fun rowsReadTheMacsCases() {
        for (c in cases.filter { it["expectShown"] != null }) {
            val got = rows(view(c), c["showCompleted"] == true, emptySet(), now, zone, filters = filters(c))
            val name = c["name"] as String
            assertEquals(name, c["expectShown"] as List<String>, got.map { it.id })
            assertEquals(name, (c["expectContext"] as List<String>?) ?: emptyList<String>(), got.filter { it.context }.map { it.id })
        }
    }

    @Suppress("UNCHECKED_CAST")
    @Test
    fun countsReadTheMacsCases() {
        for (c in cases.filter { it["expectCounts"] != null }) {
            val got = filterCounts(view(c).tasksList, filters(c))
            val want = c.getValue("expectCounts") as Map<String, Map<String, Double>>
            val name = c["name"] as String
            for ((k, n) in want["priority"].orEmpty()) assertEquals("$name: priority $k", n.toInt(), got.priority[priorityKeys.getValue(k)] ?: 0)
            for ((k, n) in want["status"].orEmpty()) assertEquals("$name: status $k", n.toInt(), got.status[statusKeys.getValue(k)] ?: 0)
        }
    }

    @Test
    fun toggleAddsAndRemoves() {
        val f = TaskFilters().toggle(Priority.HIGH).toggle(Status.BLOCKED).toggle(Priority.LOW).toggle(Priority.HIGH)
        assertEquals(setOf(Priority.LOW), f.priorities)
        assertEquals(setOf(Status.BLOCKED), f.statuses)
        assertEquals(2, f.count)
        assertEquals(TaskFilters().toggle(Priority.LOW).toggle(Status.BLOCKED).key, f.key)
    }
}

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
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.Series
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskLink
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotSame
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Test
import java.time.LocalDateTime
import java.time.ZoneId
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

class TodayRowsTest {
    private val zone = ZoneId.of("Europe/Madrid")
    private val now = LocalDateTime.of(2026, 12, 1, 14, 20).atZone(zone).toInstant()

    private fun task(id: String, phase: Phase = Phase.PHASE_TODO, b: Task.Builder.() -> Unit = {}) =
        Task.newBuilder().setId(id).setTitle("task $id").setPhase(phase).apply(b).build()

    private fun day(t: Task, vararg subs: Task, b: DayTask.Builder.() -> Unit = {}) =
        DayTask.newBuilder().setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).apply(b).build()

    private fun view(vararg ts: DayTask, b: WatchDayResponse.Builder.() -> Unit = {}) =
        WatchDayResponse.newBuilder().setDay(com.google.type.Date.newBuilder().setYear(2026).setMonth(12).setDay(1))
            .addAllTasks(ts.toList()).apply(b).build()

    private val parent = day(
        task("p"),
        task("s1", Phase.PHASE_DONE),
        task("s2"),
        task("s3", Phase.PHASE_DOING),
    )

    @Test
    fun completedTasksAreHiddenUnlessShown() {
        val v = view(day(task("a")), day(task("d", Phase.PHASE_DONE)), parent)
        assertEquals(listOf("a", "p", "s2", "s3"), rows(v, false, emptySet(), now, zone).map { it.id })
        assertEquals(listOf("a", "d", "p", "s1", "s2", "s3"), rows(v, true, emptySet(), now, zone).map { it.id })
    }

    @Test
    fun progressCountsEverySubtaskWhateverIsShown() {
        val p = rows(view(parent), false, emptySet(), now, zone).first()
        assertEquals(Progress(done = 1, total = 3, expanded = true), p.progress)
        val sub = rows(view(parent), false, emptySet(), now, zone)[1]
        assertEquals(1, sub.depth)
        assertNull(sub.progress)
    }

    @Test
    fun collapseFollowsTheStoredStateUnlessOverridden() {
        val collapsed = view(day(task("p") { collapsed = true }, task("s")))
        assertEquals(listOf("p"), rows(collapsed, false, emptySet(), now, zone).map { it.id })
        assertEquals(false, rows(collapsed, false, emptySet(), now, zone)[0].progress?.expanded)
        assertEquals(listOf("p", "s"), rows(predict(collapsed, listOf(Edit.Collapse("p", false))), false, emptySet(), now, zone).map { it.id })
        assertEquals(listOf("p"), rows(predict(view(parent), listOf(Edit.Collapse("p", true))), false, emptySet(), now, zone).map { it.id })
    }

    @Test
    fun statusPriorityNoteAndGlyphs() {
        val link = TaskLink.newBuilder().setTaskId("x").setRole(LinkRole.LINK_ROLE_BLOCKED_BY).build()
        val v = view(
            day(task("w", Phase.PHASE_WAITING_FOR_REVIEW) { priority = ProtoPriority.PRIORITY_HIGH; statusNote = "with Pau" }),
            day(task("b") { addLinks(link) }) { blockedByPrerequisite = true; carriedOver = true },
            day(task("l") { addLinks(link) }) { hasNotes = true },
            day(task("u", Phase.PHASE_UNSPECIFIED)),
        )
        val r = rows(v, false, emptySet(), now, zone)
        assertEquals(listOf(Status.REVIEW, Status.TODO, Status.TODO, Status.TODO), r.map { it.status })
        assertEquals(Priority.HIGH, r[0].priority)
        assertEquals(Priority.NONE, r[1].priority)
        assertEquals("with Pau", r[0].statusNote)
        assertNull(r[1].statusNote)
        assertEquals(listOf(false, true, false, false), r.map { it.blockedByPrerequisite })
        assertEquals(listOf(false, false, true, false), r.map { it.linked })
        assertEquals(listOf(false, true, false, false), r.map { it.carriedOver })
        assertEquals(listOf(false, false, true, false), r.map { it.hasNotes })
    }

    @Test
    fun cadenceOnlyForTopLevelTasksOfALiveSeries() {
        val daily = Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance()).build()
        val v = view(
            day(task("o") { seriesId = "s1" }, task("c") { seriesId = "s1" }),
            day(task("stopped") { seriesId = "gone" }),
        ) { addSeries(Series.newBuilder().setId("s1").setRecurrence(daily)) }
        val r = rows(v, false, emptySet(), now, zone)
        assertEquals(listOf("daily", null, null), r.map { it.cadence })
    }

    @Test
    fun reminderChip() {
        fun ts(h: Int, m: Int, d: Int = 1) =
            LocalDateTime.of(2026, 12, d, h, m).atZone(zone).toInstant().let { Timestamp.newBuilder().setSeconds(it.epochSecond) }
        val v = view(
            day(task("soon") { setRemindAt(ts(14, 50)) }),
            day(task("later") { setRemindAt(ts(17, 20)) }),
            day(task("tomorrow") { setRemindAt(ts(9, 0, d = 2)) }),
            day(task("none")),
        )
        val r = rows(v, false, emptySet(), now, zone)
        assertEquals(listOf(true, false, false), r.take(3).map { it.reminder?.soon })
        assertEquals("14:50", r[0].reminder?.label)
        assertNull(r[3].reminder)
    }

    @Test
    fun theCacheRebuildsOnlyEditedRows() {
        val v = view(day(task("a")), day(task("b")))
        val cache = RowCache()
        cache.reset(v, now, zone)
        val first = rows(v, false, emptySet(), now, zone, cache)
        val edited = predict(v, listOf(Edit.SetPriority("b", Priority.HIGH)))
        val second = rows(edited, false, emptySet(), now, zone, cache)
        assertSame(first[0], second[0]) // "a" untouched: the same row
        assertEquals(Priority.HIGH, second[1].priority)
        // Another minute (or a new core view) starts over.
        val later = now.plusSeconds(60)
        cache.reset(v, later, zone)
        assertNotSame(first[0], rows(v, false, emptySet(), later, zone, cache)[0])
    }
}

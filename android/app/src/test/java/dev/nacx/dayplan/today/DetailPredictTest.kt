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
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.Series
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskLink
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskResponse
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.LocalDate

/** The detail's edits predicted on the list's view and on the task's own view (ADR 0045). */
class DetailPredictTest {
    private val today = LocalDate.of(2026, 12, 22)

    private fun task(id: String, parent: String = "", phase: Phase = Phase.PHASE_TODO, vararg links: Pair<String, LinkRole>) =
        Task.newBuilder().setId(id).setTitle(id).setParentId(parent).setPhase(phase).setDay(today.toProtoDate())
            .addAllLinks(links.map { (o, r) -> TaskLink.newBuilder().setTaskId(o).setRole(r).build() }).build()

    private fun day(t: Task, vararg subs: Task) =
        DayTask.newBuilder().setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun list(vararg ts: DayTask) = WatchDayResponse.newBuilder().setRevision(3).setDay(today.toProtoDate()).addAllTasks(ts.toList()).build()

    private fun detail(t: Task, subs: List<Task> = emptyList(), related: List<Task> = emptyList()) = WatchTaskResponse.newBuilder()
        .setRevision(3).setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).addAllRelated(related).build()

    private fun WatchDayResponse.entry(id: String): DayTask = tasksList.flatMap { listOf(it) + it.subtasksList }.first { it.task.id == id }

    private val daily = Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance()).build()

    @Test
    fun noEditsIsTheSameDetail() {
        val v = detail(task("t"))
        assertSame(v, predictDetail(v, emptyList()))
    }

    @Test
    fun renameNotesAndReminderOnBothViews() {
        val edits = listOf(Edit.Rename("t", "Buy paint"), Edit.Notes("t", "# Plan", "s"), Edit.Remind("t", 1_800_000_000_000L))
        val row = predict(list(day(task("t"))), edits).entry("t")
        assertEquals("Buy paint", row.task.title)
        assertTrue(row.hasNotes)
        assertEquals(1_800_000_000L, row.task.remindAt.seconds)
        val d = predictDetail(detail(task("t")), edits + Edit.Remind("t", null))
        assertEquals("Buy paint", d.task.title)
        assertEquals("# Plan", d.task.notes)
        assertFalse(d.task.hasRemindAt())
        assertFalse(predict(list(day(task("t"))), listOf(Edit.Notes("t", " ", "s"))).entry("t").hasNotes)
    }

    @Test
    fun subtasksAddReorderDeleteAndRestore() {
        val p = task("p")
        val a = task("a", "p")
        val b = task("b", "p")
        val c = task("c", "p")
        var d = predictDetail(detail(p, listOf(a, b)), listOf(Edit.AddSub("c", "p", "c")))
        assertEquals(listOf("a", "b", "c"), d.subtasksList.map { it.task.id })
        assertEquals("p", d.subtasksList[2].task.parentId)
        d = predictDetail(detail(p, listOf(a, b, c)), listOf(Edit.Move("c", Drop(above = "a", parent = "p"), today)))
        assertEquals(listOf("a", "c", "b"), d.subtasksList.map { it.task.id })
        val gone = predictDetail(detail(p, listOf(a, b)), listOf(Edit.Delete("b", day(b), 1, today)))
        assertEquals(listOf("a"), gone.subtasksList.map { it.task.id })
        val back = predictDetail(detail(p, listOf(a)), listOf(Edit.Restore("b", day(b), 1, today)))
        assertEquals(listOf("a", "b"), back.subtasksList.map { it.task.id })
        val done = predictDetail(detail(p, listOf(a)), listOf(Edit.SetStatus("a", Status.DONE, "")))
        assertEquals(Phase.PHASE_DONE, done.subtasksList[0].task.phase)
        // The list shows the add under its parent too.
        assertEquals(listOf("a", "c"), predict(list(day(p, a)), listOf(Edit.AddSub("c", "p", "c"))).entry("p").subtasksList.map { it.task.id })
    }

    @Test
    fun linkAndUnlinkOnBothEnds() {
        val t = task("t")
        val u = task("u")
        var d = predictDetail(detail(t, related = emptyList()), listOf(Edit.Link("t", "u", LinkKind.LINK_KIND_BLOCKED_BY)))
        assertEquals(listOf("u" to LinkRole.LINK_ROLE_BLOCKED_BY), d.task.linksList.map { it.taskId to it.role })
        // With the other end known (related), its side follows and the task is blocked while it is open.
        d = predictDetail(detail(t, related = listOf(u)), listOf(Edit.Link("t", "u", LinkKind.LINK_KIND_BLOCKED_BY)))
        assertTrue(d.blockedByPrerequisite)
        assertEquals(listOf("t" to LinkRole.LINK_ROLE_BLOCKS), d.relatedList[0].linksList.map { it.taskId to it.role })
        // A relink replaces the kind.
        d = predictDetail(d, listOf(Edit.Link("t", "u", LinkKind.LINK_KIND_DEPENDS_ON)))
        assertEquals(listOf("u" to LinkRole.LINK_ROLE_DEPENDS_ON), d.task.linksList.map { it.taskId to it.role })
        assertFalse(d.blockedByPrerequisite)
        d = predictDetail(d, listOf(Edit.Unlink("t", "u")))
        assertTrue(d.task.linksList.isEmpty())
        assertTrue(d.relatedList[0].linksList.isEmpty())
        // On the list: the row's link and blocked state follow.
        val row = predict(list(day(t), day(u)), listOf(Edit.Link("t", "u", LinkKind.LINK_KIND_BLOCKED_BY)))
        assertTrue(row.entry("t").blockedByPrerequisite)
        assertEquals(LinkRole.LINK_ROLE_BLOCKS, row.entry("u").task.linksList.single().role)
        assertFalse(predict(row, listOf(Edit.Unlink("t", "u"))).entry("t").blockedByPrerequisite)
        // A link made from the other end shows on this task's side.
        val other = predictDetail(detail(t), listOf(Edit.Link("u", "t", LinkKind.LINK_KIND_DEPENDS_ON)))
        assertEquals(listOf("u" to LinkRole.LINK_ROLE_NEEDED_BY), other.task.linksList.map { it.taskId to it.role })
    }

    @Test
    fun aCompletedBlockerUnblocks() {
        val t = task("t", links = arrayOf("u" to LinkRole.LINK_ROLE_BLOCKED_BY))
        val u = task("u", links = arrayOf("t" to LinkRole.LINK_ROLE_BLOCKS))
        val v = detail(t, related = listOf(u)).toBuilder().setBlockedByPrerequisite(true).build()
        assertFalse(predictDetail(v, listOf(Edit.SetStatus("u", Status.DONE, ""))).blockedByPrerequisite)
    }

    @Test
    fun repeatSetChangeAndStop() {
        val t = task("t")
        var d = predictDetail(detail(t), listOf(Edit.Repeat("t", daily, "s1")))
        assertEquals("s1", d.task.seriesId)
        assertEquals(listOf("s1"), d.seriesList.map { it.id })
        val weekly = Recurrence.newBuilder().setEveryNDays(Recurrence.EveryNDays.newBuilder().setN(3)).build()
        d = predictDetail(d, listOf(Edit.Repeat("t", weekly, "s2"))) // an existing series keeps its ID
        assertEquals(listOf("s1"), d.seriesList.map { it.id })
        assertEquals(3, d.seriesList.single().recurrence.everyNDays.n)
        d = predictDetail(d, listOf(Edit.Repeat("t", null, null)))
        assertTrue(d.seriesList.isEmpty())
        val row = predict(list(day(t)), listOf(Edit.Repeat("t", daily, "s1")))
        assertEquals("s1", row.entry("t").task.seriesId)
        assertEquals(listOf(Series.newBuilder().setId("s1").setRecurrence(daily).build()), row.seriesList)
    }

    @Test
    fun deletingTheTaskItselfReadsAsDeleted() {
        val t = task("t")
        val d = predictDetail(detail(t), listOf(Edit.Delete("t", day(t), 0, today)))
        assertTrue(d.deleted)
        assertEquals(3L, d.revision)
    }

    @Test
    fun moveToDaySetsTheTasksDay() {
        val t = task("t")
        val d = predictDetail(detail(t), listOf(Edit.Move("t", Drop(), today.plusDays(2))))
        assertEquals(today.plusDays(2), d.task.day.toLocalDate())
    }
}

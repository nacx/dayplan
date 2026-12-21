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
import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Test
import java.time.LocalDate
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

class PredictTest {
    private fun task(id: String, phase: Phase = Phase.PHASE_TODO, note: String = "", parent: String = "", reopen: Phase = Phase.PHASE_UNSPECIFIED) =
        Task.newBuilder().setId(id).setTitle(id).setPhase(phase).setStatusNote(note).setParentId(parent).setReopenPhase(reopen).build()

    private fun day(t: Task, vararg subs: Task) =
        DayTask.newBuilder().setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun view(vararg ts: DayTask) = WatchDayResponse.newBuilder().setRevision(3).addAllTasks(ts.toList()).build()

    private fun WatchDayResponse.ids() = tasksList.flatMap { listOf(it.task.id) + it.subtasksList.map { s -> s.task.id } }

    private fun WatchDayResponse.task(id: String): Task =
        tasksList.flatMap { listOf(it) + it.subtasksList }.first { it.task.id == id }.task

    @Test
    fun noEditsIsTheSameView() {
        val v = view(day(task("a")))
        assertSame(v, predict(v, emptyList()))
    }

    @Test
    fun statusPredictsPhaseNoteAndReopen() {
        val v = view(day(task("a", Phase.PHASE_BLOCKED, note = "Ana")), day(task("p"), task("s", parent = "p")))
        val done = predict(v, listOf(Edit.SetStatus("a", Status.DONE, "Ana"))).task("a")
        assertEquals(Phase.PHASE_DONE, done.phase)
        assertEquals(Phase.PHASE_BLOCKED, done.reopenPhase)
        assertEquals("Ana", done.statusNote)
        val doing = predict(v, listOf(Edit.SetStatus("a", Status.DOING, ""))).task("a")
        assertEquals(Phase.PHASE_DOING, doing.phase)
        assertEquals("", doing.statusNote)
        val sub = predict(v, listOf(Edit.SetStatus("s", Status.REVIEW, "x"))).task("s")
        assertEquals(Phase.PHASE_WAITING_FOR_REVIEW, sub.phase)
        assertEquals("x", sub.statusNote)
        // Edits apply in order: complete, then reopen to the recorded status.
        val back = predict(v, listOf(Edit.SetStatus("a", Status.DONE, "Ana"), Edit.SetStatus("a", Status.BLOCKED, "Ana"))).task("a")
        assertEquals(Phase.PHASE_BLOCKED, back.phase)
        assertEquals(Phase.PHASE_UNSPECIFIED, back.reopenPhase)
    }

    @Test
    fun noteRulesMirrorTheCore() {
        // A different open status clears it; the same status, completing and reopening keep it; explicit wins.
        assertEquals("", predictedNote(Status.BLOCKED, Status.DOING, "n"))
        assertEquals("", predictedNote(Status.TODO, Status.DOING, "n"))
        assertEquals("", predictedNote(Status.DONE, Status.TODO, "n"))
        assertEquals("n", predictedNote(Status.REVIEW, Status.REVIEW, "n"))
        assertEquals("n", predictedNote(Status.BLOCKED, Status.DONE, "n"))
        assertEquals("n", predictedNote(Status.DONE, Status.REVIEW, "n", reopen = true))
        assertEquals("new", predictedNote(Status.TODO, Status.BLOCKED, "n", explicit = "new"))
        assertEquals("", predictedNote(Status.BLOCKED, Status.BLOCKED, "n", explicit = ""))
    }

    @Test
    fun priorityAndCollapse() {
        val v = view(day(task("p"), task("s", parent = "p")))
        val p = predict(v, listOf(Edit.SetPriority("p", Priority.HIGH), Edit.Collapse("p", true)))
        assertEquals(ProtoPriority.PRIORITY_HIGH, p.task("p").priority)
        assertEquals(true, p.task("p").collapsed)
        assertEquals(ProtoPriority.PRIORITY_UNSPECIFIED, predict(p, listOf(Edit.SetPriority("p", Priority.NONE))).task("p").priority)
    }

    @Test
    fun deleteRemovesTheTaskWithItsSubtasks() {
        val v = view(day(task("a")), day(task("p"), task("s1", parent = "p"), task("s2", parent = "p")))
        assertEquals(listOf("a"), predict(v, listOf(Edit.Delete("p", v.getTasks(1), 1))).ids())
        assertEquals(listOf("a", "p", "s2"), predict(v, listOf(Edit.Delete("s1", v.getTasks(1).getSubtasks(0), 0))).ids())
    }

    @Test
    fun addsRestoresAndMovesShowOnlyInTheirOwnDaysView() {
        val d1 = java.time.LocalDate.of(2026, 12, 1)
        val d2 = d1.plusDays(1)
        val on = { d: java.time.LocalDate, v: WatchDayResponse ->
            v.toBuilder().setDay(com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth)).build()
        }
        val v = view(day(task("a")), day(task("p")))
        val p = v.getTasks(1)
        val gone = on(d1, predict(v, listOf(Edit.Delete("p", p, 1, d1))))
        // Today's pending add and undone delete stay off tomorrow's view, and show on today's.
        val edits = listOf(Edit.Add("n", "new", d1), Edit.Restore("p", p, 1, d1))
        assertEquals(listOf("a"), predict(on(d2, gone), edits).ids())
        assertEquals(listOf("a", "p", "n"), predict(gone, edits).ids())
        // Edits without a day (android-editing's) apply to any view.
        assertEquals(listOf("a", "p"), predict(on(d2, gone), listOf(Edit.Restore("p", p, 1))).ids())
    }

    @Test
    fun restorePutsTheSnapshotBackInPlace() {
        val v = view(day(task("a")), day(task("p"), task("s1", parent = "p"), task("s2", parent = "p")), day(task("z")))
        val p = v.getTasks(1)
        val gone = predict(v, listOf(Edit.Delete("p", p, 1)))
        assertEquals(listOf("a", "p", "s1", "s2", "z"), predict(gone, listOf(Edit.Restore("p", p, 1))).ids())
        val s1 = p.getSubtasks(0)
        val noSub = predict(v, listOf(Edit.Delete("s1", s1, 0)))
        assertEquals(listOf("a", "p", "s1", "s2", "z"), predict(noSub, listOf(Edit.Restore("s1", s1, 0))).ids())
        // Already back in the view (confirmed): nothing is added twice.
        assertEquals(v.ids(), predict(v, listOf(Edit.Restore("p", p, 1))).ids())
    }

    @Test
    fun addAppendsATopLevelTask() {
        val v = view(day(task("a")))
        val p = predict(v, listOf(Edit.Add("n1", "Buy milk", LocalDate.of(2026, 12, 21)), Edit.Add("n2", "b", LocalDate.of(2026, 12, 21))))
        assertEquals(listOf("a", "n1", "n2"), p.ids())
        val n = p.task("n1")
        assertEquals("Buy milk", n.title)
        assertEquals(Phase.PHASE_TODO, n.phase)
        assertEquals(21, n.day.day)
        // Once the view has it, the add predicts nothing more.
        assertEquals(listOf("a", "n1", "n2"), predict(p, listOf(Edit.Add("n1", "Buy milk", LocalDate.of(2026, 12, 21)))).ids())
    }

    @Test
    fun editsOfAbsentTasksChangeNothing() {
        val v = view(day(task("a")))
        assertEquals(v.tasksList, predict(v, listOf(Edit.SetPriority("x", Priority.LOW), Edit.Delete("x", day(task("x")), 0))).tasksList)
    }

    @Test
    fun predictTaskMatchesTheFullPrediction() {
        val v = view(day(task("a", Phase.PHASE_BLOCKED, note = "n")), day(task("p"), task("s", parent = "p")))
        val edits = listOf(
            Edit.SetStatus("a", Status.DONE, "n"),
            Edit.SetPriority("s", Priority.LOW),
            Edit.Add("n1", "new", LocalDate.of(2026, 12, 21)),
            Edit.Delete("p", v.getTasks(1), 1),
        )
        val full = predict(v, edits)
        assertEquals(full.task("a"), predictTask(v, edits, "a"))
        assertEquals(full.task("n1"), predictTask(v, edits, "n1"))
        assertEquals(null, predictTask(v, edits, "p"))
        assertEquals(ProtoPriority.PRIORITY_LOW, predictTask(v, edits.take(2), "s")?.priority)
    }
}

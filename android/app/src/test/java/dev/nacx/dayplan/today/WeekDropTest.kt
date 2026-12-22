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
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.LocalDate

// The week agenda's drop reading (weekDrop) and its cross-day prediction (predictWeek, a mirror of
// the core's cellDrop/appendDrop and domain.Task.ShownOn), android-calendar.
class WeekDropTest {
    private val mon = LocalDate.of(2026, 12, 21)
    private val today = mon.plusDays(1) // Tuesday
    private val wed = mon.plusDays(2)
    private val fri = mon.plusDays(4)

    private fun row(id: String, day: LocalDate, depth: Int = 0, parent: String? = null, done: Boolean = false) =
        DropRow(id, depth, parent, day, done, pinned = false)

    // ---- weekDrop ----

    @Test
    fun aHeadingOrAddRowIsTheEndOfItsDay() {
        val (drop, line) = weekDrop(listOf(row("C", wed)), wed, mon, row("A", mon), null, null)!!
        assertEquals(Drop(), drop)
        assertEquals("a:$wed", line.rowId)
    }

    @Test
    fun aRowEdgeInAnotherDayReadsAsInDay() {
        val rows = listOf(row("C", wed), row("D", wed))
        val (drop, line) = weekDrop(rows, wed, mon, row("A", mon), "D", Edge.TOP)!!
        assertEquals(Drop(above = "C", below = "D", parent = ""), drop)
        assertEquals(weekRowKey(wed, "D"), line.rowId)
    }

    @Test
    fun aCompletedTaskHasNoTargetOnAnotherDay() {
        val done = row("K", mon, done = true)
        assertNull(weekDrop(listOf(row("C", wed)), wed, mon, done, "C", Edge.TOP))
        assertNull(weekDrop(listOf(row("C", wed)), wed, mon, done, null, null))
        // Within its own day it still reorders.
        val own = listOf(row("B", mon), done)
        assertEquals(Drop(above = null, below = "B", parent = ""), weekDrop(own, mon, mon, done, "B", Edge.TOP)?.first)
    }

    @Test
    fun aNestInAnotherDayFollowsMayNest() {
        val rows = listOf(row("C", wed))
        assertEquals(Drop(parent = "C"), weekDrop(rows, wed, mon, row("A", mon), "C", Edge.CHILD)?.first)
        assertNull(weekDrop(rows, wed, mon, row("A", mon).copy(pinned = true), "C", Edge.CHILD))
    }

    // ---- predictWeek ----

    private fun task(id: String, day: LocalDate, phase: Phase = Phase.PHASE_TODO, parent: String = "") =
        Task.newBuilder().setId(id).setTitle(id).setDay(day.toProtoDate()).setPhase(phase).setParentId(parent).build()

    private fun entry(t: Task, carried: Boolean = false, vararg subs: Task) =
        DayTask.newBuilder().setTask(t).setCarriedOver(carried).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun view(day: LocalDate, vararg ts: DayTask) =
        WatchDayResponse.newBuilder().setDay(day.toProtoDate()).setRevision(3).addAllTasks(ts.toList()).build()

    private fun week(vararg vs: WatchDayResponse): List<WatchDayResponse> {
        val byDay = vs.associateBy { it.day.toLocalDate() }
        return (0L until 7L).map { mon.plusDays(it) }.map { d -> byDay[d] ?: view(d) }
    }

    private fun List<WatchDayResponse>.on(day: LocalDate): List<String> =
        first { it.day.toLocalDate() == day }.tasksList.flatMap { listOf(it.task.id) + it.subtasksList.map { s -> ">" + s.task.id } }

    @Test
    fun aDropBetweenAnotherDaysRowsMovesTheTask() {
        val w = week(
            view(mon, entry(task("A", mon)), entry(task("B", mon))),
            view(wed, entry(task("C", wed)), entry(task("D", wed))),
        )
        val out = predictWeek(w, listOf(Edit.Move("A", Drop(above = "C", below = "D", parent = ""), wed)), today)
        assertEquals(listOf("B"), out.on(mon))
        assertEquals(listOf("C", "A", "D"), out.on(wed))
        assertEquals(wed, out.first { it.day.toLocalDate() == wed }.tasksList[1].task.day.toLocalDate())
    }

    @Test
    fun theEndOfADayAndAnEmptyDay() {
        val w = week(view(mon, entry(task("A", mon), false, task("A1", mon, parent = "A"))), view(fri, entry(task("E", fri))))
        val out = predictWeek(w, listOf(Edit.Move("A", Drop(), wed), Edit.Move("A1", Drop(), fri)), today)
        assertEquals(emptyList<String>(), out.on(mon))
        assertEquals(listOf("A"), out.on(wed)) // A1 left it below
        assertEquals(listOf("E", "A1"), out.on(fri))
    }

    @Test
    fun aCarriedTaskMovedLaterLeavesTodayButMovedEarlierStaysCarried() {
        val carried = { view(today, entry(task("X", mon), carried = true), entry(task("T", today))) }
        val w = week(view(mon, entry(task("X", mon))), carried())
        // To Friday (after today): X shows only under Friday.
        val later = predictWeek(w, listOf(Edit.Move("X", Drop(), fri)), today)
        assertEquals(emptyList<String>(), later.on(mon))
        assertEquals(listOf("T"), later.on(today))
        assertEquals(listOf("X"), later.on(fri))
        // To Monday's end again from today's copy: still before today, so today keeps it carried.
        val earlier = predictWeek(week(view(mon, entry(task("Y", mon)), entry(task("X", mon))), carried()), listOf(Edit.Move("X", Drop(above = "Y", parent = ""), mon)), today)
        assertEquals(listOf("X", "T"), earlier.on(today))
    }

    @Test
    fun aSubtaskDroppedInAnotherDaysGapLeavesItsParent() {
        val w = week(
            view(mon, entry(task("B", mon), false, task("B1", mon, parent = "B"))),
            view(today, entry(task("T", today))),
        )
        val out = predictWeek(w, listOf(Edit.Move("B1", Drop(above = "T", parent = ""), today)), today)
        assertEquals(listOf("B"), out.on(mon))
        assertEquals(listOf("T", "B1"), out.on(today))
    }
}

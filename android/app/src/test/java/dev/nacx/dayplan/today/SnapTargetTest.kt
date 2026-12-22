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

import dev.nacx.dayplan.today.SnapRead.EndOf
import dev.nacx.dayplan.today.SnapRead.RowEdge
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.LocalDate

// The snap rule (android-polish design.md "Drag"): every candidate names an item wholly above the
// probe, so its indicator ends above the thumb. Rows are 100 px tall; the list is 1000 px wide.
class SnapTargetTest {
    private fun row(key: String, top: Int, sub: Boolean = false, day: LocalDate? = null) =
        SnapItem(key, top, 100, nestZone = !sub, day = day)

    // A, B, C, D, each top-level.
    private val day = listOf(row("A", 0), row("B", 100), row("C", 200), row("D", 300))
    private fun read(items: List<SnapItem>, lifted: Set<String>, y: Float, x: Float = 300f) = snapTargetAt(items, lifted, y, x, 1000f)

    @Test
    fun theFirstGapIsReadWithNothingAbove() {
        // D to first: the probe in A (nothing wholly above it) reads A's top.
        assertEquals(listOf(RowEdge("A", Edge.TOP)), read(day, setOf("D"), 40f))
    }

    @Test
    fun aGapIsTheBottomOfTheRowAboveOrTheTopOfTheRowBelow() {
        // The probe in B: upper half → bottom of A, then top of B; lower half → top of B.
        assertEquals(listOf(RowEdge("A", Edge.BOTTOM), RowEdge("B", Edge.TOP)), read(day, setOf("D"), 120f))
        assertEquals(listOf(RowEdge("B", Edge.TOP)), read(day, setOf("D"), 170f))
    }

    @Test
    fun theLastGapIsReadBelowTheLastRow() {
        // A to the last gap: the probe below D reads D's bottom.
        assertEquals(listOf(RowEdge("D", Edge.BOTTOM)), read(day, setOf("A"), 430f))
    }

    @Test
    fun nestingUnderTheRowJustAboveTheLiftedBlock() {
        // B lifted, the probe in B's own slot on the right: CHILD of A (the lifted space is C's top).
        assertEquals(RowEdge("A", Edge.CHILD), read(day, setOf("B"), 130f, x = 800f).first())
        // On the left, the gap below A (dragDrop + dropInPlace make it "no target" for B).
        assertEquals(listOf(RowEdge("A", Edge.BOTTOM), RowEdge("C", Edge.TOP)), read(day, setOf("B"), 130f))
    }

    @Test
    fun theLastRowNestsUnderTheRowAboveIt() {
        // A, B with B (last) lifted: the probe in B's space on the right nests under A.
        val two = listOf(row("A", 0), row("B", 100))
        assertEquals(RowEdge("A", Edge.CHILD), read(two, setOf("B"), 140f, x = 800f).first())
        assertEquals(listOf(RowEdge("A", Edge.BOTTOM)), read(two, setOf("B"), 140f))
    }

    @Test
    fun theTwoGapsAfterAnExpandedParent() {
        // P with S1, S2, then R: in R's upper half, the subtask gap after S2 first, then the top-level gap.
        val tree = listOf(row("P", 0), row("S1", 100, sub = true), row("S2", 200, sub = true), row("R", 300))
        assertEquals(listOf(RowEdge("S2", Edge.BOTTOM), RowEdge("R", Edge.TOP)), read(tree, setOf("X"), 320f))
        assertEquals(listOf(RowEdge("R", Edge.TOP)), read(tree, setOf("X"), 370f))
        // A subtask row has no make-child zone: the right part reads the halves too.
        assertEquals(listOf(RowEdge("S2", Edge.BOTTOM), RowEdge("R", Edge.TOP)), read(tree, setOf("X"), 320f, x = 800f))
        // Over S1 (pinned tasks can't take it: dragDrop refuses, then the subtask gap above S1 is refused too).
        assertEquals(listOf(RowEdge("P", Edge.CHILD), RowEdge("P", Edge.BOTTOM), RowEdge("S1", Edge.TOP)), read(tree, setOf("X"), 120f, x = 800f))
    }

    @Test
    fun weekHeadingsAndAddRows() {
        val thu = LocalDate.of(2026, 12, 24)
        val fri = LocalDate.of(2026, 12, 25)
        val week = listOf(
            SnapItem("h:$thu", 0, 60, SnapKind.HEADING, thu, hasRows = true),
            row("r:$thu/P", 60, day = thu),
            row("r:$thu/Q", 160, day = thu),
            SnapItem("a:$thu", 260, 50, SnapKind.ADD, thu, hasRows = true),
            SnapItem("h:$fri", 310, 60, SnapKind.HEADING, fri),
            SnapItem("a:$fri", 370, 50, SnapKind.ADD, fri),
        )
        // Just under Thursday's heading: the end of Thursday; lower in P: the top of P.
        assertEquals(listOf(EndOf(thu)), read(week, emptySet(), 80f))
        assertEquals(listOf(RowEdge("r:$thu/P", Edge.TOP)), read(week, emptySet(), 130f))
        // Past Thursday's add row: the bottom of its last row.
        assertEquals(listOf(RowEdge("r:$thu/Q", Edge.BOTTOM)), read(week, emptySet(), 330f))
        // Under Friday's heading (an empty day) and past its add row: the end of Friday.
        assertEquals(listOf(EndOf(fri)), read(week, emptySet(), 390f))
        assertEquals(listOf(EndOf(fri)), read(week, emptySet(), 440f))
    }

    @Test
    fun aHeadingUnderTheProbeAndAProbeOutsideTheListReadNothing() {
        val thu = LocalDate.of(2026, 12, 24)
        assertEquals(emptyList<SnapRead>(), read(listOf(SnapItem("h:$thu", 0, 60, SnapKind.HEADING, thu)), emptySet(), 30f))
        assertEquals(emptyList<SnapRead>(), read(day, emptySet(), 150f, x = -5f))
        assertEquals(emptyList<SnapRead>(), read(day, emptySet(), 150f, x = 1005f))
    }
}

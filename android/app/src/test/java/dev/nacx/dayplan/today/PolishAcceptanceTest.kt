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

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import dev.nacx.dayplan.prefs.ViewMode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.LocalDate
import java.time.YearMonth
import java.util.Locale

/**
 * The pure parts of android-polish (README: test/acceptance/android-polish), against the contracts
 * of design.md "Interfaces & contracts": the header's date ladder (`dateForms`, `shortDayDate`,
 * `numericWeek`), the snap rule that reads a drag's target at the probe (`snapTargetAt`, design.md's
 * table), the in-place check (`dropInPlace`), the month cell above the probe (`MonthTargets.cellAbove`)
 * and the landing in words' terms (`landingTarget`). Today is Tuesday 22 December 2026, as in the
 * spec; the week of the spec's Week cases runs Monday 21 to Sunday 27 December. Item geometry is in
 * px of the list's viewport, 1000 px wide: x 300 is on the left part, x 800 on the right (nest) part.
 */
class PolishAcceptanceTest {
    private val uk = Locale.UK
    private val today = LocalDate.of(2026, 12, 22)
    private fun d(y: Int, m: Int, day: Int) = LocalDate.of(y, m, day)

    // ---- Header: the date ladder ----

    // AC-1: Day's ladder for a day of this year: the full date, then the short month, then the short
    // form at 92 % and 85 %; every form keeps the context line as it is.
    @Test
    fun ac1_dayLadderThisYear() {
        val forms = dateForms(d(2026, 12, 30), ViewMode.DAY, today, "Wednesday", uk)
        assertEquals(
            listOf("30 December" to 1f, "30 Dec" to 1f, "30 Dec" to 0.92f, "30 Dec" to 0.85f),
            forms.map { it.text to it.scale },
        )
        assertTrue("a form of this year's day changes the context line: $forms", forms.all { it.context == null })
    }

    // AC-1: Day's ladder for a day of another year: the full date, the short month with the year,
    // then the year moved up to the context line ("Friday · 2027"), at 100 %, 92 % and 85 %.
    @Test
    fun ac1_dayLadderAnotherYear() {
        val forms = dateForms(d(2027, 2, 5), ViewMode.DAY, today, "Friday", uk)
        assertEquals(
            listOf(
                DateForm("5 February 2027"),
                DateForm("5 Feb 2027"),
                DateForm("5 Feb", "Friday · 2027"),
                DateForm("5 Feb", "Friday · 2027", 0.92f),
                DateForm("5 Feb", "Friday · 2027", 0.85f),
            ),
            forms,
        )
    }

    // AC-1: Week's ladder for the cross-year week (28 Dec – 3 Jan): the range, unspaced, 92 %, 85 %,
    // then the numeric range, at 85 %, and unspaced at 85 % (the step that fits at 360 dp / 1.5).
    @Test
    fun ac1_weekLadderCrossYear() {
        val forms = dateForms(d(2026, 12, 30), ViewMode.WEEK, today, "Next week · 2026–27", uk)
        assertEquals(
            listOf(
                "28 Dec – 3 Jan" to 1f,
                "28 Dec–3 Jan" to 1f,
                "28 Dec–3 Jan" to 0.92f,
                "28 Dec–3 Jan" to 0.85f,
                "28/12 – 3/1" to 1f,
                "28/12 – 3/1" to 0.85f,
                "28/12–3/1" to 0.85f,
            ),
            forms.map { it.text to it.scale },
        )
        // Any day of the week gives that week's ladder.
        assertEquals(forms, dateForms(d(2026, 12, 28), ViewMode.WEEK, today, "Next week · 2026–27", uk))
        assertEquals(forms, dateForms(d(2027, 1, 3), ViewMode.WEEK, today, "Next week · 2026–27", uk))
    }

    // AC-1: the ladder's first form is the label shown today (dayDate / weekLabel): a state whose full
    // label fits keeps it.
    @Test
    fun ac1_theLadderStartsAtTodaysLabel() {
        val cases = listOf(
            Triple(d(2026, 12, 22), ViewMode.DAY, dayDate(d(2026, 12, 22), today, uk)),
            Triple(d(2026, 12, 30), ViewMode.DAY, dayDate(d(2026, 12, 30), today, uk)),
            Triple(d(2027, 2, 5), ViewMode.DAY, dayDate(d(2027, 2, 5), today, uk)),
            Triple(d(2026, 12, 22), ViewMode.WEEK, weekLabel(d(2026, 12, 21), uk)),
            Triple(d(2026, 12, 30), ViewMode.WEEK, weekLabel(d(2026, 12, 28), uk)),
        )
        for ((day, mode, first) in cases) {
            val forms = dateForms(day, mode, today, "Context", uk)
            assertEquals("$mode $day: the first form", DateForm(first), forms.first())
        }
    }

    // AC-1: the short forms of a day and the numeric week range, in the locale's day/month order.
    @Test
    fun ac1_shortAndNumericLabels() {
        assertEquals("30 Dec", shortDayDate(d(2026, 12, 30), today, uk))
        assertEquals("5 Feb 2027", shortDayDate(d(2027, 2, 5), today, uk))
        assertEquals("28/12 – 3/1", numericWeek(d(2026, 12, 28), uk))
        assertEquals("28/12–3/1", numericWeek(d(2026, 12, 28), uk, spaced = false))
        assertEquals("21/12 – 27/12", numericWeek(d(2026, 12, 21), uk))
        // en-US writes the month first.
        assertEquals("12/28 – 1/3", numericWeek(d(2026, 12, 28), Locale.US))
        assertEquals("12/28–1/3", numericWeek(d(2026, 12, 28), Locale.US, spaced = false))
    }

    // AC-2: no form is ellipsized or cut mid-word: each form's words are whole words of a full label
    // (the day's or the week's, or their numeric range), never "…".
    @Test
    fun ac2_noFormIsEllipsizedOrCut() {
        for ((day, mode) in listOf(d(2026, 12, 30) to ViewMode.DAY, d(2027, 2, 5) to ViewMode.DAY, d(2026, 12, 30) to ViewMode.WEEK)) {
            for (f in dateForms(day, mode, today, "Context", uk)) {
                assertFalse("$mode $day: \"${f.text}\" is ellipsized", f.text.contains('…') || f.text.contains("..."))
                assertTrue("$mode $day: \"${f.text}\" is empty", f.text.isNotBlank())
                assertTrue("$mode $day: \"${f.text}\" scaled below 85 %", f.scale >= 0.85f - 1e-3f)
            }
        }
    }

    // ---- Drag landing: the snap rule ----

    private val w = 1000f
    private val left = 300f
    private val right = 800f

    private fun row(key: String, top: Int, size: Int = 100, nest: Boolean = true, day: LocalDate? = null) =
        SnapItem(key, top, size, SnapKind.ROW, day, nestZone = nest)

    private fun heading(day: LocalDate, top: Int, hasRows: Boolean, size: Int = 40) =
        SnapItem("h:$day", top, size, SnapKind.HEADING, day, nestZone = false, hasRows = hasRows)

    private fun addRow(day: LocalDate, top: Int, hasRows: Boolean, size: Int = 40) =
        SnapItem("a:$day", top, size, SnapKind.ADD, day, nestZone = false, hasRows = hasRows)

    private fun top(k: String) = SnapRead.RowEdge(k, Edge.TOP)
    private fun bottom(k: String) = SnapRead.RowEdge(k, Edge.BOTTOM)
    private fun child(k: String) = SnapRead.RowEdge(k, Edge.CHILD)

    /** The first candidate (the preferred reading), or null when there's none. */
    private fun first(items: List<SnapItem>, lifted: Set<String>, y: Float, x: Float): SnapRead? =
        snapTargetAt(items, lifted, y, x, w).firstOrNull()

    /** Day: top-level A, B, C, D, 100 px each. */
    private val abcd = listOf(row("A", 0), row("B", 100), row("C", 200), row("D", 300))

    private fun dropRow(id: String, parent: String? = null, pinned: Boolean = false, done: Boolean = false, day: LocalDate = today) =
        DropRow(id, if (parent == null) 0 else 1, parent, day, done, pinned)

    private val abcdRows = listOf("A", "B", "C", "D").map { dropRow(it) }

    /** What dragDrop makes of [read] for [id] over [rows] (as DragState does), with mayNest. */
    private fun dropOf(rows: List<DropRow>, id: String, read: SnapRead?): Pair<Drop, DropLine>? {
        val edge = read as? SnapRead.RowEdge ?: return null
        val task = rows.first { it.id == id }
        return dragDrop(rows, id, edge.rowId, edge.edge) { p -> mayNest(task, rows.firstOrNull { it.id == p }) }
    }

    /**
     * Where [read]'s indicator is drawn, as a y in the viewport: a row's TOP at its top, its BOTTOM
     * and CHILD (the tinted row) at its bottom, the end of a day on its heading's bottom.
     */
    private fun indicatorY(items: List<SnapItem>, read: SnapRead): Int = when (read) {
        is SnapRead.RowEdge -> items.first { it.key == read.rowId }.let { if (read.edge == Edge.TOP) it.top else it.top + it.size }
        is SnapRead.EndOf -> items.first { it.key == "h:${read.day}" }.let { it.top + it.size }
    }

    /** Fails unless every candidate over a sweep of probes names a non-lifted item whose indicator ends at or above the probe. */
    private fun checkIndicatorsAboveTheProbe(what: String, items: List<SnapItem>, lifted: Set<String>) {
        val end = items.maxOf { it.top + it.size } + 120
        for (y in 0..end step 5) for (x in listOf(left, right)) {
            for (c in snapTargetAt(items, lifted, y.toFloat(), x, w)) {
                if (c is SnapRead.RowEdge) assertFalse("$what: probe ($x, $y) names the lifted $c", c.rowId in lifted)
                assertTrue("$what: probe ($x, $y) reads $c, whose indicator (y ${indicatorY(items, c)}) is below the probe", indicatorY(items, c) <= y)
            }
        }
    }

    // AC-5: with D lifted, a probe in B's upper half reads A's bottom and in its lower half B's top,
    // at either side of the list; both are the gap between A and B, so D lands A, D, B, C.
    @Test
    fun ac5_reorderReadsTheGapAboveTheProbe() {
        val lifted = setOf("D")
        assertEquals(bottom("A"), first(abcd, lifted, 120f, left))
        assertEquals(top("B"), first(abcd, lifted, 180f, left))
        // Near the right edge, the lower 40 % of B is a gap, not a nest.
        assertEquals(top("B"), first(abcd, lifted, 180f, right))
        for (read in listOf(bottom("A"), top("B"))) {
            assertEquals("D over $read", Drop(above = "A", below = "B", parent = ""), dropOf(abcdRows, "D", read)?.first)
        }
        // A lifted to the gap between C and D: B, C, A, D.
        assertEquals(top("D"), first(abcd, setOf("A"), 380f, left))
        assertEquals(Drop(above = "C", below = "D", parent = ""), dropOf(abcdRows, "A", top("D"))?.first)
    }

    // AC-5: past an expanded parent P (subtask P1), Q's upper half reads the subtask gap after P1 and
    // its lower half the top-level gap between P's block and Q.
    @Test
    fun ac5_theHalvesAfterAnExpandedParent() {
        val items = listOf(row("P", 0), row("P1", 100, nest = false), row("Q", 200), row("X", 300))
        val rows = listOf(dropRow("P"), dropRow("P1", "P"), dropRow("Q"), dropRow("X"))
        val lifted = setOf("X")
        assertEquals(bottom("P1"), first(items, lifted, 220f, left))
        assertEquals(top("Q"), first(items, lifted, 280f, left))
        assertEquals(Drop(above = "P1", below = null, parent = "P"), dropOf(rows, "X", bottom("P1"))?.first)
        assertEquals(Drop(above = "P", below = "Q", parent = ""), dropOf(rows, "X", top("Q"))?.first)
    }

    // AC-5: a pinned task T (it has subtasks) over S1, P's first subtask, reads P's bottom first and S1's
    // top next; P's bottom gives the line after P's block (below the probe, so DragState refuses it) and
    // S1's top is a subtask gap T can't take: the drag shows no target there.
    @Test
    fun ac5_aPinnedTaskOverASubtaskHasNoTarget() {
        val items = listOf(row("P", 0), row("S1", 100, nest = false), row("S2", 200, nest = false), row("T", 300))
        val rows = listOf(dropRow("P"), dropRow("S1", "P"), dropRow("S2", "P"), dropRow("T", pinned = true))
        val reads = snapTargetAt(items, setOf("T"), 130f, left, w)
        assertEquals(listOf(bottom("P"), top("S1")), reads.take(2))
        val afterBlock = dropOf(rows, "T", bottom("P"))
        assertEquals(DropLine("S2", LineEdge.AFTER), afterBlock?.second)
        val s2 = items.first { it.key == "S2" }
        assertTrue("the line after P's block (S2's bottom) is below the probe", s2.top + s2.size > 130)
        assertNull(dropOf(rows, "T", top("S1")))
    }

    // AC-5, AC-6, AC-7, AC-9: whatever the probe, every candidate's indicator (line and dot, tinted row,
    // highlighted heading) ends at or above the probe, so it never sits in the thumb zone below it.
    @Test
    fun ac5_everyIndicatorEndsAboveTheProbe() {
        checkIndicatorsAboveTheProbe("Day, D lifted", abcd, setOf("D"))
        checkIndicatorsAboveTheProbe("Day, B lifted", abcd, setOf("B"))
        checkIndicatorsAboveTheProbe("Day, A lifted", abcd, setOf("A"))
        checkIndicatorsAboveTheProbe("Day, expanded parent", listOf(row("P", 0), row("P1", 100, nest = false), row("Q", 200), row("X", 300)), setOf("X"))
        checkIndicatorsAboveTheProbe("Week", week, setOf("r:$mon/m"))
        checkIndicatorsAboveTheProbe("Week, Friday with a row", weekFri, setOf("r:$mon/m"))
    }

    // AC-6: with A and B top-level and B lifted, B's own space on the right part (the top 60 % of the
    // band) reads "subtask of A": the row just above the lifted block, with or without rows after it.
    @Test
    fun ac6_nestingUnderTheRowAboveTheLiftedBlock() {
        val ab = listOf(row("A", 0), row("B", 100))
        val abRows = listOf(dropRow("A"), dropRow("B"))
        assertEquals(child("A"), first(ab, setOf("B"), 130f, right))
        assertEquals(Drop(parent = "A"), dropOf(abRows, "B", child("A"))?.first)
        // The same with C after the block: B's space counts as part of C.
        val abc = listOf(row("A", 0), row("B", 100), row("C", 200))
        assertEquals(child("A"), first(abc, setOf("B"), 150f, right))
        // On the left part, the same probe is the gap after A (B's own place).
        assertEquals(bottom("A"), first(abc, setOf("B"), 150f, left))
        // A nest refused by dragDrop falls back to the half rule: CHILD of A first, then A's bottom.
        assertEquals(listOf(child("A"), bottom("A")), snapTargetAt(abc, emptySet(), 120f, right, w).take(2))
    }

    // AC-6: a subtask row (no nest zone) is never read as a parent: the half rule applies.
    @Test
    fun ac6_aSubtaskRowHasNoNestZone() {
        val items = listOf(row("A", 0), row("A1", 100, nest = false), row("C", 200), row("X", 300))
        val reads = snapTargetAt(items, setOf("X"), 220f, right, w)
        assertFalse("a subtask row read as a parent: $reads", child("A1") in reads)
        assertEquals(bottom("A1"), reads.firstOrNull())
    }

    /** Week of 21 December: Monday (lifted M), Thursday (P, Q), Friday (empty), Saturday (empty). */
    private val mon = d(2026, 12, 21)
    private val thu = d(2026, 12, 24)
    private val fri = d(2026, 12, 25)
    private val sat = d(2026, 12, 26)
    private val week = listOf(
        heading(mon, 0, true), row("r:$mon/m", 40, 60, day = mon), addRow(mon, 100, true),
        heading(thu, 140, true), row("r:$thu/p", 180, 60, day = thu), row("r:$thu/q", 240, 60, day = thu), addRow(thu, 300, true),
        heading(fri, 340, false), addRow(fri, 380, false),
        heading(sat, 420, false), addRow(sat, 460, false),
    )

    /** The same week with Friday holding F. */
    private val weekFri = listOf(
        heading(mon, 0, true), row("r:$mon/m", 40, 60, day = mon), addRow(mon, 100, true),
        heading(thu, 140, true), row("r:$thu/p", 180, 60, day = thu), row("r:$thu/q", 240, 60, day = thu), addRow(thu, 300, true),
        heading(fri, 340, true), row("r:$fri/f", 380, 60, day = fri), addRow(fri, 440, true),
    )

    // AC-7: in Week, with Monday's M lifted, Q's upper half reads P's bottom and its lower half Q's top
    // (the gap between P and Q, as list keys); weekDrop lands either as Thursday P, M, Q.
    @Test
    fun ac7_anotherDaysGap() {
        val lifted = setOf("r:$mon/m")
        assertEquals(bottom("r:$thu/p"), first(week, lifted, 250f, left))
        assertEquals(top("r:$thu/q"), first(week, lifted, 290f, left))
        val thuRows = listOf(dropRow("p", day = thu), dropRow("q", day = thu))
        val m = dropRow("m", day = mon)
        for (read in listOf(bottom("p"), top("q"))) {
            assertEquals("M over $read", Drop(above = "p", below = "q", parent = ""), weekDrop(thuRows, thu, mon, m, read.rowId, read.edge)?.first)
        }
    }

    // AC-7: the end of a day is read from its heading (a probe in the top 60 % of its first row, or a
    // day with no rows) and from its add row when it has no rows; otherwise those read the rows' edges.
    @Test
    fun ac7_theEndOfADayFromItsHeadingAndAddRow() {
        val lifted = setOf("r:$mon/m")
        // Thursday's heading with the probe in P's top 60 %: the end of Thursday; lower: P's top.
        assertEquals(SnapRead.EndOf(thu), first(week, lifted, 190f, left))
        assertEquals(top("r:$thu/p"), first(week, lifted, 230f, left))
        // Friday (no rows): from its heading and from its add row.
        assertEquals(SnapRead.EndOf(fri), first(week, lifted, 390f, left))
        assertEquals(SnapRead.EndOf(fri), first(week, lifted, 430f, left))
        // Thursday's add row (Thursday has rows): Q's bottom; Q over its add row: Q's bottom.
        assertEquals(bottom("r:$thu/q"), first(week, lifted, 350f, left))
        assertEquals(bottom("r:$thu/q"), first(week, lifted, 310f, left))
        // Friday holding F: its heading reads the end of Friday, F's lower part F's top.
        assertEquals(SnapRead.EndOf(fri), first(weekFri, lifted, 390f, left))
        assertEquals(top("r:$fri/f"), first(weekFri, lifted, 430f, left))
        // The end of a day lands as a drop naming no row.
        assertEquals(Drop(), weekDrop(listOf(dropRow("f", day = fri)), fri, mon, dropRow("m", day = mon), null, null)?.first)
    }

    // AC-7: the first item is a heading with the probe on it: no target (the heading is under the probe).
    @Test
    fun ac7_noTargetOnTheFirstHeading() {
        assertEquals(emptyList<SnapRead>(), snapTargetAt(week, setOf("r:$mon/m"), 20f, left, w))
    }

    // AC-9: the first gap (a probe on the first row, nothing above it) and the last gap (below the last
    // row) are reachable: D to first lands D, A, B, C; A to last lands B, C, D, A.
    @Test
    fun ac9_theFirstAndTheLastGap() {
        assertEquals(top("A"), first(abcd, setOf("D"), 30f, left))
        assertEquals(Drop(above = null, below = "A", parent = ""), dropOf(abcdRows, "D", top("A"))?.first)
        assertEquals(bottom("D"), first(abcd, setOf("A"), 410f, left))
        assertEquals(Drop(above = "D", below = null, parent = ""), dropOf(abcdRows, "A", bottom("D"))?.first)
        // B, the last row, lifted: on the left of its own space, the gap after A (its own place).
        assertEquals(bottom("A"), first(listOf(row("A", 0), row("B", 100)), setOf("B"), 130f, left))
    }

    // AC-10: outside the list (left or right of it) nothing is read.
    @Test
    fun ac10_nothingOutsideTheList() {
        assertEquals(emptyList<SnapRead>(), snapTargetAt(abcd, setOf("D"), 150f, -5f, w))
        assertEquals(emptyList<SnapRead>(), snapTargetAt(abcd, setOf("D"), 150f, w + 5f, w))
    }

    // ---- Drag landing: no change in place ----

    // AC-10: a drop that leaves the task where it is (its own gap, parent "" or null) is in place; a
    // real move (first, last, a nest) isn't.
    @Test
    fun ac10_ownPlaceIsInPlace() {
        val rows = listOf(dropRow("A"), dropRow("B"), dropRow("C"))
        assertTrue(dropInPlace(rows, "B", Drop(above = "A", below = "C", parent = "")))
        assertTrue(dropInPlace(rows, "B", Drop(above = "A", below = "C", parent = null)))
        assertTrue(dropInPlace(rows, "A", Drop(above = null, below = "B", parent = "")))
        assertTrue(dropInPlace(rows, "C", Drop(above = "B", below = null, parent = "")))
        assertFalse(dropInPlace(rows, "B", Drop(above = null, below = "A", parent = "")))
        assertFalse(dropInPlace(rows, "B", Drop(above = "C", below = null, parent = "")))
        assertFalse(dropInPlace(rows, "B", Drop(parent = "A")))
    }

    // AC-10: subtasks: nesting A1 again under its own parent where it already is is in place;
    // unnesting it isn't.
    @Test
    fun ac10_subtasksInPlace() {
        val rows = listOf(dropRow("A"), dropRow("A1", "A"), dropRow("A2", "A"), dropRow("B"))
        assertTrue(dropInPlace(rows, "A1", Drop(above = null, below = "A2", parent = "A")))
        assertTrue(dropInPlace(rows, "A2", Drop(parent = "A")))
        assertFalse(dropInPlace(rows, "A1", Drop(above = "A2", below = null, parent = "A")))
        assertFalse(dropInPlace(rows, "A1", Drop(above = "A", below = "B", parent = "")))
        // A parent's block moved after its own last subtask is its own place.
        assertTrue(dropInPlace(rows, "A", Drop(above = null, below = "B", parent = "")))
    }

    // AC-10: the end of a day (Drop()) is in place only when the task's block is already last among its
    // day's top-level rows.
    @Test
    fun ac10_endOfDayInPlace() {
        val rows = listOf(dropRow("A"), dropRow("B"), dropRow("B1", "B"))
        assertTrue(dropInPlace(rows, "B", Drop()))
        assertFalse(dropInPlace(rows, "A", Drop()))
    }

    // AC-10: rows carried from different days are different groups: the check can't tell, so it says
    // "not in place" and a real move never loses its indicator.
    @Test
    fun ac10_carriedGroupsAreNeverInPlace() {
        val rows = listOf(dropRow("X", day = today.minusDays(2)), dropRow("Y", day = today.minusDays(1)), dropRow("Z"))
        assertFalse(dropInPlace(rows, "Y", Drop(above = "X", below = "Z", parent = "")))
    }

    // AC-10: a completed task has no target on another day (android-calendar AC-9, unchanged).
    @Test
    fun ac10_aCompletedTaskHasNoTargetOnAnotherDay() {
        val k = dropRow("k", done = true, day = mon)
        assertNull(weekDrop(listOf(dropRow("p", day = thu)), thu, mon, k, "p", Edge.TOP))
        assertNull(weekDrop(listOf(dropRow("p", day = thu)), thu, mon, k, null, null))
    }

    // ---- Drag landing: the month cell above the probe ----

    /** Each day of [month]'s grid at its slot: 7 columns of 40 px from x 0, rows of 40 px from y 100. */
    private fun place(t: MonthTargets, month: YearMonth) {
        val days = monthGrid(month)
        t.show(days.toSet())
        days.forEachIndexed { i, day -> t.cells[day] = Rect((i % 7) * 40f, 100f + (i / 7) * 40f, (i % 7) * 40f + 40f, 140f + (i / 7) * 40f) }
        t.gridBounds = Rect(0f, 100f, 280f, 100f + days.size / 7 * 40f)
    }

    // AC-8: the probe reads the cell above it in its column (December 2026: 5 rows, y 100–300), down to
    // the slack below the grid: the 30th from just under its row; nothing in the list below the slack,
    // in the grid's top row, beside or above the grid.
    @Test
    fun ac8_theCellAboveTheProbe() {
        val t = MonthTargets()
        val dec = YearMonth.of(2026, 12)
        place(t, dec)
        val grid = monthGrid(dec)
        val slack = 24f
        // Wednesday 30 December: the 5th row (y 260–300), 3rd column (x 80–120).
        assertEquals(d(2026, 12, 30), t.cellAbove(Offset(100f, 305f), slack))
        // Inside the 3rd row, the cell above it (2nd row) in the 4th column: index 7 + 3.
        assertEquals(grid[10], t.cellAbove(Offset(140f, 185f), slack))
        assertNull("in the list below the slack", t.cellAbove(Offset(100f, 330f), slack))
        assertNull("in the grid's top row (no cell above it)", t.cellAbove(Offset(100f, 110f), slack))
        assertNull("above the grid", t.cellAbove(Offset(100f, 50f), slack))
        assertNull("right of the grid", t.cellAbove(Offset(300f, 185f), slack))
        assertNull("left of the grid", t.cellAbove(Offset(-5f, 185f), slack))
    }

    // AC-8: after paging, the probe names the shown month's day, whatever bounds the paged-away month
    // left behind (android-calendar review FX-2).
    @Test
    fun ac8_theShownMonthsCell() {
        val t = MonthTargets()
        place(t, YearMonth.of(2026, 12))
        val dec = t.cells.toMap()
        val jan = monthGrid(YearMonth.of(2027, 1))
        place(t, YearMonth.of(2027, 1))
        for ((day, r) in dec) if (day !in jan) t.cells[day] = r
        // Inside the 3rd row, 5th column: the cell above it is Friday 8 January 2027 (index 7 + 4).
        assertEquals(d(2027, 1, 8), jan[11])
        assertEquals(d(2027, 1, 8), t.cellAbove(Offset(180f, 185f), 24f))
    }

    // ---- Drag landing: in words' terms ----

    private val titles = mapOf("a" to "A", "a1" to "A1", "b" to "B", "p" to "P", "q" to "Q", "m" to "Wrap the presents", "d" to "D")

    /** Titles by task ID, or by Week list key ("r:<day>/<id>"). */
    private val titleOf: (String) -> String? = { k -> titles[weekRowId(k) ?: k] }

    // AC-5: a gap in Day names the row above it, or "first" (null) at the top.
    @Test
    fun ac5_aGapInWords() {
        assertEquals(
            LandingTarget.Gap(today, crossDay = false, afterTitle = "A", subtask = false, movedTitle = "D"),
            landingTarget(Drop("a", "b", ""), DropLine("b", LineEdge.TOP), null, today, false, null, "D", titleOf),
        )
        assertEquals(
            LandingTarget.Gap(today, crossDay = false, afterTitle = null, subtask = false, movedTitle = "D"),
            landingTarget(Drop(null, "a", ""), DropLine("a", LineEdge.TOP), null, today, false, null, "D", titleOf),
        )
        // A gap among subtasks.
        assertEquals(
            LandingTarget.Gap(today, crossDay = false, afterTitle = "A1", subtask = true, movedTitle = "D"),
            landingTarget(Drop("a1", null, "a"), DropLine("a1", LineEdge.BOTTOM), null, today, false, null, "D", titleOf),
        )
        // The top-level gap after an expanded parent names the parent's block.
        assertEquals(
            LandingTarget.Gap(today, crossDay = false, afterTitle = "P", subtask = false, movedTitle = "D"),
            landingTarget(Drop("p", "q", ""), DropLine("q", LineEdge.TOP), null, today, false, null, "D", titleOf),
        )
    }

    // AC-6: a nest names the parent.
    @Test
    fun ac6_aNestInWords() {
        assertEquals(
            LandingTarget.Child("A", "B"),
            landingTarget(Drop(parent = "a"), DropLine("a", LineEdge.CHILD), null, today, false, null, "B", titleOf),
        )
    }

    // AC-7: another day's gap names the day ("→ Thu 24 Dec · after P · Wrap the presents"); the end of
    // a day names the day.
    @Test
    fun ac7_anotherDayInWords() {
        assertEquals(
            LandingTarget.Gap(thu, crossDay = true, afterTitle = "P", subtask = false, movedTitle = "Wrap the presents"),
            landingTarget(Drop("p", "q", ""), DropLine("r:$thu/q", LineEdge.TOP), thu, mon, false, null, "Wrap the presents", titleOf),
        )
        assertEquals(
            LandingTarget.EndOfDay(fri),
            landingTarget(Drop(), DropLine("a:$fri", LineEdge.TOP), fri, mon, true, null, "Wrap the presents", titleOf),
        )
    }

    // AC-8: a hovered month cell is the landing, and it wins over a list target.
    @Test
    fun ac8_aCellInWords() {
        val d30 = d(2026, 12, 30)
        assertEquals(LandingTarget.Cell(d30), landingTarget(null, null, null, today, false, d30, "A", titleOf))
        assertEquals(LandingTarget.Cell(d30), landingTarget(Drop("a", "b", ""), DropLine("b", LineEdge.TOP), null, today, false, d30, "A", titleOf))
    }

    // AC-10: no target, no landing ("Release: no change").
    @Test
    fun ac10_noTargetNoLanding() {
        assertNull(landingTarget(null, null, null, today, false, null, "A", titleOf))
    }
}

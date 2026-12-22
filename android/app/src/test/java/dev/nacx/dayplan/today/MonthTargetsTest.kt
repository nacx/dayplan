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
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.LocalDate
import java.time.YearMonth

// The month grid's drop targets (android-calendar AC-17, review round 1 FX-2): after paging, a
// drop on a cell names the shown month's day, whatever bounds the paged-away month left behind.
class MonthTargetsTest {
    /** Each day of [month]'s grid at its slot (7 columns of 10 px, rows of 10 px). */
    private fun place(t: MonthTargets, month: YearMonth) {
        val days = monthGrid(month)
        t.show(days.toSet())
        days.forEachIndexed { i, d -> t.cells[d] = Rect((i % 7) * 10f, (i / 7) * 10f, (i % 7) * 10f + 10f, (i / 7) * 10f + 10f) }
    }

    @Test
    fun aDropAfterPagingNamesTheShownMonthsDay() {
        val t = MonthTargets()
        place(t, YearMonth.of(2026, 12))
        // Paging to January: its cells take the same slots; December's bounds were left behind.
        val dec = t.cells.toMap()
        val jan = monthGrid(YearMonth.of(2027, 1))
        t.show(jan.toSet())
        for ((d, r) in dec) if (d !in jan) t.cells[d] = r // a stale write racing the page
        jan.forEachIndexed { i, d -> t.cells[d] = Rect((i % 7) * 10f, (i / 7) * 10f, (i % 7) * 10f + 10f, (i / 7) * 10f + 10f) }
        // The slot of 7 January (Thursday of the 2nd row: index 10).
        assertEquals(LocalDate.of(2027, 1, 7), t.dayAt(Offset(35f, 15f)))
        for (i in jan.indices) assertEquals(jan[i], t.dayAt(Offset((i % 7) * 10f + 5f, (i / 7) * 10f + 5f)))
    }

    @Test
    fun noCellOutsideTheGrid() {
        val t = MonthTargets()
        place(t, YearMonth.of(2026, 12))
        assertNull(t.dayAt(Offset(500f, 500f)))
    }
}

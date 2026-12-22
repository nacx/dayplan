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

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.LocalDate

// dropInPlace (android-polish AC-10): a presentation mirror of planMove's no-op check.
class DropInPlaceTest {
    private val today = LocalDate.of(2026, 12, 22)
    private fun r(id: String, parent: String? = null, day: LocalDate = today) =
        DropRow(id, if (parent == null) 0 else 1, parent, day, done = false, pinned = false)

    // A, B (with B1, B2), C.
    private val rows = listOf(r("A"), r("B"), r("B1", "B"), r("B2", "B"), r("C"))

    @Test
    fun aTopLevelTaskInItsOwnGap() {
        assertTrue(dropInPlace(rows, "B", Drop(above = "A", below = "C", parent = "")))
        assertTrue(dropInPlace(rows, "B", Drop(above = "A", below = "C", parent = null)))
        assertFalse(dropInPlace(rows, "B", Drop(above = null, below = "A", parent = "")))
        assertFalse(dropInPlace(rows, "A", Drop(parent = "B")))
        assertTrue(dropInPlace(rows, "A", Drop(above = null, below = "B", parent = "")))
    }

    @Test
    fun aSubtaskInItsOwnGap() {
        assertTrue(dropInPlace(rows, "B1", Drop(above = null, below = "B2", parent = "B")))
        assertFalse(dropInPlace(rows, "B1", Drop(above = "B2", below = null, parent = "B")))
        assertFalse(dropInPlace(rows, "B1", Drop(above = "A", below = "B", parent = "")))
    }

    @Test
    fun theEndOfTheDay() {
        assertTrue(dropInPlace(rows, "C", Drop()))
        assertFalse(dropInPlace(rows, "A", Drop()))
    }

    @Test
    fun carriedNeighboursAreNeverInPlace() {
        val carried = listOf(r("X", day = today.minusDays(1)), r("A"), r("B"))
        assertFalse(dropInPlace(carried, "A", Drop(above = "X", below = "B", parent = "")))
    }
}

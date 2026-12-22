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

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.LocalDate

// landingTarget (android-polish pinned label): the drag's target in the words' terms.
class LandingTest {
    private val today = LocalDate.of(2026, 12, 22)
    private val thu = LocalDate.of(2026, 12, 24)
    private val titles = mapOf("a" to "A", "p" to "P", "s2" to "S2")
    private fun land(drop: Drop?, line: DropLine?, targetDay: LocalDate? = null, endOfDay: Boolean = false, cell: LocalDate? = null) =
        landingTarget(drop, line, targetDay, today, endOfDay, cell, "Moved") { titles[it] }

    @Test
    fun gapsChildrenDaysAndCells() {
        assertEquals(LandingTarget.Gap(today, false, "A", false, "Moved"), land(Drop("a", "b", ""), DropLine("b", LineEdge.TOP)))
        assertEquals(LandingTarget.Gap(today, false, null, false, "Moved"), land(Drop(null, "a", ""), DropLine("a", LineEdge.TOP)))
        assertEquals(LandingTarget.Gap(today, false, "S2", true, "Moved"), land(Drop("s2", null, "p"), DropLine("s2", LineEdge.BOTTOM)))
        assertEquals(LandingTarget.Gap(thu, true, "P", false, "Moved"), land(Drop("p", null, ""), DropLine("r:$thu/p", LineEdge.BOTTOM), targetDay = thu))
        assertEquals(LandingTarget.Child("A", "Moved"), land(Drop(parent = "a"), DropLine("a", LineEdge.CHILD)))
        assertEquals(LandingTarget.EndOfDay(thu), land(Drop(), DropLine("a:$thu", LineEdge.TOP), targetDay = thu, endOfDay = true))
        assertEquals(LandingTarget.Cell(thu), land(Drop("a", "b", ""), DropLine("b", LineEdge.TOP), cell = thu))
        assertNull(land(null, null))
    }
}

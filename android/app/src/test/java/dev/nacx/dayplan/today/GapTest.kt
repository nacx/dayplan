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

/** Where the landing gap is drawn for each drop line (android-ui-tweaks D-C), which the drag's guard checks. */
class GapTest {
    // P (with subtasks s1, s2), Q, R: 50 px rows from 0.
    private val items = listOf(
        GapItem("P", 0, 50),
        GapItem("s1", 50, 50, sub = true),
        GapItem("s2", 100, 50, sub = true),
        GapItem("Q", 150, 50),
        GapItem("R", 200, 50),
    )

    @Test
    fun bottomOpensUnderTheRow() {
        assertEquals(GapSpot("Q", 200), gapSpot(items, emptySet(), "Q", LineEdge.BOTTOM))
    }

    @Test
    fun topOpensUnderThePreviousRowOrFirst() {
        assertEquals(GapSpot("s2", 150), gapSpot(items, emptySet(), "Q", LineEdge.TOP))
        assertEquals("the first gap", GapSpot(null, 0), gapSpot(items, emptySet(), "P", LineEdge.TOP))
        assertEquals("P lifted: the first gap is before s1", GapSpot(null, 50), gapSpot(items, setOf("P"), "s1", LineEdge.TOP))
    }

    @Test
    fun aNestUnderAnExpandedParentOpensAfterItsLastSubtask() {
        // The read edge is P's bottom (50), but the task lands as P's last subtask: the gap is under s2.
        assertEquals(GapSpot("s2", 150), gapSpot(items, emptySet(), "P", LineEdge.CHILD))
        assertEquals("a parent with no shown subtasks", GapSpot("Q", 200), gapSpot(items, emptySet(), "Q", LineEdge.CHILD))
        assertEquals("the lifted last subtask is skipped", GapSpot("s1", 100), gapSpot(items, setOf("s2"), "P", LineEdge.CHILD))
    }

    @Test
    fun afterABlockOpensAfterItsLastSubtask() {
        assertEquals(GapSpot("s2", 150), gapSpot(items, emptySet(), "P", LineEdge.AFTER))
    }

    @Test
    fun aRowNotShownHasNoGap() {
        assertNull(gapSpot(items, emptySet(), "Z", LineEdge.BOTTOM))
    }

    @Test
    fun theEndOfADayOpensUnderItsLastRowOrHeading() {
        val week = listOf(
            GapItem("h:2026-12-22", 0, 40),
            GapItem("r:2026-12-22/a", 40, 50),
            GapItem("r:2026-12-22/b", 90, 50),
            GapItem("a:2026-12-22", 140, 40),
            GapItem("h:2026-12-23", 180, 40),
            GapItem("a:2026-12-23", 220, 40),
        )
        val day22: (GapItem) -> Boolean = { weekRowId(it.key) != null && weekItemDay(it.key).toString() == "2026-12-22" }
        assertEquals(GapSpot("r:2026-12-22/b", 140), gapAfterRun(week, emptySet(), 0, day22))
        assertEquals("its last row lifted", GapSpot("r:2026-12-22/a", 90), gapAfterRun(week, setOf("r:2026-12-22/b"), 0, day22))
        val day23: (GapItem) -> Boolean = { weekRowId(it.key) != null && weekItemDay(it.key).toString() == "2026-12-23" }
        assertEquals("an empty day: under its heading", GapSpot("h:2026-12-23", 220), gapAfterRun(week, emptySet(), 4, day23))
    }

    @Test
    fun clearPutsEveryRowBackAtOnce() {
        val s = GapSlide().also { it.gapPx = 36f }
        s.retarget(setOf("Q"))
        kotlinx.coroutines.runBlocking { s.run() }
        assertEquals(36f, s.shiftOf("Q"), 0.01f)
        s.clear()
        assertEquals(0f, s.shiftOf("Q"), 0.01f)
        s.retarget(setOf("Q"))
        assertEquals("a retarget after a clear starts from 0", 0f, s.shiftOf("Q"), 0.01f)
    }
}

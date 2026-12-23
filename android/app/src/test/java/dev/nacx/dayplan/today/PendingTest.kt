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
import org.junit.Test

class PendingTest {
    private fun e(id: String) = Edit.SetPriority(id, Priority.LOW)

    @Test
    fun editsStayUntilAViewAtTheirRevision() {
        val p = Pending()
        val a = p.add(e("a"))
        val b = p.add(e("b"))
        assertEquals(listOf(e("a"), e("b")), p.edits.value)
        p.settle(a, 5)
        p.received(4) // an older view: not in it yet
        assertEquals(listOf(e("a"), e("b")), p.edits.value)
        p.received(5)
        assertEquals(listOf(e("b")), p.edits.value) // b is still unanswered
        p.settle(b, 5) // answered at a revision a view already reached
        assertEquals(emptyList<Edit>(), p.edits.value)
    }

    @Test
    fun dropAndStaleTokens() {
        val p = Pending()
        val a = p.add(e("a"))
        p.add(e("b"))
        p.drop(a)
        assertEquals(listOf(e("b")), p.edits.value)
        p.settle(a, 9) // a dropped edit's late answer changes nothing
        p.drop(a)
        assertEquals(listOf(e("b")), p.edits.value)
    }

    // ADR 0045: with the detail open, the list and the task view settle the same edits.
    @Test
    fun anEditStaysUntilEveryLiveViewReachedIt() {
        val task = ViewKey.Task("a")
        for (listFirst in listOf(true, false)) {
            val p = Pending()
            p.live(setOf(ViewKey.List, task))
            val a = p.add(e("a"))
            p.settle(a, 5)
            val (first, second) = if (listFirst) ViewKey.List to task else task to ViewKey.List
            p.received(first, 5)
            assertEquals("kept until $second reaches it", listOf(e("a")), p.edits.value)
            assertEquals("$first no longer predicts it", emptyList<Edit>(), p.pendingFor(first, 5))
            assertEquals("$second still predicts it", listOf(e("a")), p.pendingFor(second, 4))
            p.received(second, 5)
            assertEquals(emptyList<Edit>(), p.edits.value)
        }
    }

    @Test
    fun closingTheDetailSettlesOnTheListAlone() {
        val p = Pending()
        p.live(setOf(ViewKey.List, ViewKey.Task("a")))
        val a = p.add(e("a"))
        p.settle(a, 3)
        p.received(ViewKey.List, 3)
        assertEquals(listOf(e("a")), p.edits.value)
        p.live(setOf(ViewKey.List))
        assertEquals(emptyList<Edit>(), p.edits.value)
    }

    @Test
    fun aLateOlderViewNeverMovesTheRevisionBack() {
        val p = Pending()
        p.received(ViewKey.List, 7)
        p.received(ViewKey.List, 4) // a late view
        val a = p.add(e("a"))
        p.settle(a, 6) // already reached: dropped at once
        assertEquals(emptyList<Edit>(), p.edits.value)
    }

    @Test
    fun aViewThatDoesNotEmitHoldsTheEditOnlyForItself() {
        val p = Pending()
        val task = ViewKey.Task("b")
        p.live(setOf(ViewKey.List, task))
        val a = p.add(e("a")) // an edit the task view of b never shows
        p.settle(a, 2)
        p.received(ViewKey.List, 2)
        assertEquals(emptyList<Edit>(), p.pendingFor(ViewKey.List, 2))
        assertEquals(listOf(e("a")), p.edits.value)
        p.received(task, 9) // its next view, whatever changed
        assertEquals(emptyList<Edit>(), p.edits.value)
    }

    @Test
    fun aNotesEditReplacesItsSessionsPendingOne() {
        val p = Pending()
        p.add(Edit.Notes("a", "x", "s1"))
        p.add(Edit.Notes("a", "xy", "s1"))
        p.add(Edit.Notes("b", "z", "s1"))
        p.add(Edit.Notes("a", "new", "s2"))
        assertEquals(
            listOf(Edit.Notes("a", "xy", "s1"), Edit.Notes("b", "z", "s1"), Edit.Notes("a", "new", "s2")),
            p.edits.value,
        )
    }
}

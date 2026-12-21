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
}

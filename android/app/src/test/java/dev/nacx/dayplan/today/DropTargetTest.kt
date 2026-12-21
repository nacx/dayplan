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

class DropTargetTest {
    private val items = listOf(ItemSpan("A", 0, 100), ItemSpan("A1", 100, 100, nestZone = false), ItemSpan("B", 200, 100))

    @Test
    fun readsEdgesTheChildZoneAndNothingOutside() {
        assertEquals("A" to Edge.TOP, rowTargetAt(items, emptySet(), 10f, 100f, 1000f))
        assertEquals("A" to Edge.BOTTOM, rowTargetAt(items, emptySet(), 90f, 100f, 1000f))
        assertEquals("A" to Edge.CHILD, rowTargetAt(items, emptySet(), 50f, 600f, 1000f))
        // The child zone is the middle of the height on the right part only.
        assertEquals("A" to Edge.TOP, rowTargetAt(items, emptySet(), 10f, 900f, 1000f))
        assertEquals("A" to Edge.TOP, rowTargetAt(items, emptySet(), 40f, 500f, 1000f))
        // A subtask row has no child zone.
        assertEquals("A1" to Edge.TOP, rowTargetAt(items, emptySet(), 140f, 900f, 1000f))
        // The lifted block and anything outside the list read nothing.
        assertNull(rowTargetAt(items, setOf("B"), 250f, 100f, 1000f))
        assertNull(rowTargetAt(items, emptySet(), 350f, 100f, 1000f))
        assertNull(rowTargetAt(items, emptySet(), 50f, -5f, 1000f))
        assertNull(rowTargetAt(items, emptySet(), 50f, 1005f, 1000f))
    }
}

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
package dev.nacx.dayplan.remind

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant

class ArmingTest {
    private val now = Instant.parse("2026-12-21T10:00:00Z")

    @Test
    fun armFollowsTheNextReminderAndThePermissions() {
        val later = now.plusSeconds(3600)
        val past = now.minusSeconds(120)
        data class Case(val name: String, val next: Instant?, val on: Boolean, val exact: Boolean, val afterWake: Boolean, val want: Arm)
        val cases = listOf(
            Case("no reminder", null, true, true, false, Arm.None),
            Case("notifications off", later, false, true, false, Arm.None),
            Case("exact", later, true, true, false, Arm.At(later, true)),
            Case("inexact", later, true, false, false, Arm.At(later, false)),
            Case("past fires at once", past, true, true, false, Arm.At(past, true)),
            Case("past after an unsettled run waits", past, true, true, true, Arm.At(now.plusMillis(RETRY_MS), true)),
            Case("now after an unsettled run waits", now, true, false, true, Arm.At(now.plusMillis(RETRY_MS), false)),
            Case("future after a run arms it", later, true, true, true, Arm.At(later, true)),
            Case("off after a run", past, false, true, true, Arm.None),
        )
        for (c in cases) assertEquals(c.name, c.want, arm(c.next, now, c.on, c.exact, c.afterWake))
    }

    @Test
    fun settledNeedsTheNextReminderBeyondTheMargin() {
        assertTrue("none", settled(null, now))
        assertTrue("far", settled(now.plusSeconds(60), now))
        assertFalse("past", settled(now.minusSeconds(1), now))
        assertFalse("now", settled(now, now))
        assertFalse("inside the margin", settled(now.plusMillis(END_MARGIN_MS), now))
        assertTrue("just beyond", settled(now.plusMillis(END_MARGIN_MS + 1), now))
    }
}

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

import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Clock
import java.time.Instant
import java.time.ZoneId

/** A snooze sets the reminder through Go's rule and the core; a failure shows nothing. */
class SnoozeTest {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @After
    fun tearDown() = scope.cancel()

    private val id = "0b3e8c6a-4f1d-4b7e-9a51-2f6d8c9e1a07"
    private val clock = Clock.fixed(Instant.parse("2026-12-21T14:30:15Z"), ZoneId.of("Europe/Madrid"))

    @Test
    fun onlyCanonicalTaskIdsAreAccepted() {
        assertTrue(isTaskId(id))
        assertFalse(isTaskId(""))
        assertFalse(isTaskId("not-a-uuid"))
        assertFalse(isTaskId("0b3e8c6a-4f1d-4b7e-9a51"))
    }

    @Test
    fun aSnoozeSetsTheBridgesInstant() {
        val core = StreamCore(scope)
        val at = Instant.parse("2026-12-22T08:00:00Z")
        core.handle.onSnoozeAt = { _, _, _ -> at.toEpochMilli() }
        var sent: SetReminderRequest? = null
        core.transport.unary = { path, _, body ->
            if (path.endsWith("/SetReminder")) sent = SetReminderRequest.parseFrom(body)
            TransportResponse(200, "Content-Type: application/proto\n", ByteArray(0))
        }
        val ok = runBlocking { snoozeTask(core.ready(), id, Snooze.TOMORROW, clock) }
        assertTrue(ok)
        assertEquals("tomorrow@${clock.millis()}@Europe/Madrid", core.handle.snoozes.single())
        assertEquals(REMINDER_CLIENT, sent!!.clientId)
        assertEquals(id, sent!!.taskId)
        assertEquals(at.epochSecond, sent!!.remindAt.seconds)
    }

    @Test
    fun aSnoozeOfADeletedTaskFailsQuietly() {
        val core = StreamCore(scope)
        core.transport.unary = { _, _, _ ->
            TransportResponse(404, "Content-Type: application/json\n", """{"code":"not_found","message":"task not found"}""".toByteArray())
        }
        assertFalse(runBlocking { snoozeTask(core.ready(), id, Snooze.TEN_MINUTES, clock) })
    }
}

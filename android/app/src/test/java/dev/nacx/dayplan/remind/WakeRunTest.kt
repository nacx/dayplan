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

import dev.nacx.dayplan.proto.dayplan.v1.DueReminder
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchRemindersResponse
import dev.nacx.dayplan.remind.StreamCore.Companion.ts
import dev.nacx.dayplan.remind.StreamCore.Companion.waitFor
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant

/** One wake-up over fake core streams. */
class WakeRunTest {
    private companion object {
        const val NOT_PAIRED = "sync is not paired"
        const val UNAUTHORIZED = "not authorized"
    }

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @After
    fun tearDown() = scope.cancel()

    private val wake = FakeWakeUps()
    private val notes = FakeNotifications()
    private val core = StreamCore(scope)

    private fun next(at: Instant?) = WatchNextReminderResponse.newBuilder().apply { if (at != null) remindAt = ts(at) }.build()
    private fun due(id: String, at: Instant, late: Boolean = false) = WatchRemindersResponse.newBuilder()
        .setReminder(DueReminder.newBuilder().setTaskId(id).setTitle("T $id").setRemindAt(ts(at)).setLate(late)).build()

    private fun start() = scope.async {
        WakeRun(notes, Rearm(wake, notes), passError = { syncPassError(it, NOT_PAIRED, UNAUTHORIZED) }).run(core.ready())
    }

    @Test
    fun postsEachDueReminderAndArmsTheNext() {
        val now = Instant.now()
        val later = now.plusSeconds(3600)
        // Rearm's own read gets the later reminder.
        core.onOpen = { name, s -> if (name == "WatchNextReminder" && core.opened(name) >= 2) s.send(next(later)) }
        val run = start()
        val dueStream = core.stream("WatchReminders")
        dueStream.send(WatchRemindersResponse.getDefaultInstance())
        // The core announces the next instant before it delivers the reminders of this one.
        core.stream("WatchNextReminder").send(next(later))
        dueStream.send(due("a", now))
        dueStream.send(due("b", now))
        val r = runBlocking { run.await() }
        assertEquals(2, r.posted)
        assertEquals(setOf("a", "b"), notes.shown.keys)
        assertTrue(r.settled)
        assertEquals(Arm.At(later, true), wake.armed)
        assertTrue("streams closed", core.stream("WatchReminders").cancelled)
    }

    @Test
    fun keepsWatchingWhileTheNextReminderIsInsideTheMargin() {
        val now = Instant.now()
        val soon = now.plusMillis(500)
        core.onOpen = { name, s -> if (name == "WatchNextReminder" && core.opened(name) >= 2) s.send(next(null)) }
        val run = start()
        core.stream("WatchReminders").send(WatchRemindersResponse.getDefaultInstance())
        core.stream("WatchNextReminder").send(next(soon))
        Thread.sleep(700)
        core.stream("WatchNextReminder").send(next(null))
        core.stream("WatchReminders").send(due("s", soon))
        val r = runBlocking { run.await() }
        assertEquals("the reminder 500 ms ahead, delivered at 700 ms, is posted", 1, r.posted)
        assertEquals(null, wake.armed)
    }

    @Test
    fun aLateReminderOnAnUnpairedPhoneShowsAtOnce() {
        core.handle.onSyncNow = { throw IllegalStateException(NOT_PAIRED) }
        val now = Instant.now()
        val past = now.minusSeconds(600)
        core.onOpen = { name, s -> if (name == "WatchNextReminder" && core.opened(name) >= 2) s.send(next(null)) }
        val run = start()
        core.stream("WatchReminders").send(WatchRemindersResponse.getDefaultInstance())
        core.stream("WatchNextReminder").send(next(past))
        core.stream("WatchReminders").send(due("late", past, late = true))
        core.stream("WatchNextReminder").send(next(null))
        val r = runBlocking { run.await() }
        assertEquals(1, r.posted)
        assertTrue(notes.shown.getValue("late").late)
        assertTrue("at most one hold pass while unpaired", core.handle.syncCalls.count { it == "now:$HOLD_PASS_MS" } <= 1)
    }

    @Test
    fun aHeldReminderOnAPairedPhoneRunsSyncPassesUntilReleased() {
        val now = Instant.now()
        val past = now.minusSeconds(600)
        core.handle.onSyncNow = { Thread.sleep(50) }
        core.onOpen = { name, s -> if (name == "WatchNextReminder" && core.opened(name) >= 2) s.send(next(null)) }
        val run = start()
        core.stream("WatchReminders").send(WatchRemindersResponse.getDefaultInstance())
        core.stream("WatchNextReminder").send(next(past))
        waitFor("a hold pass") { core.handle.syncCalls.count { it == "now:$HOLD_PASS_MS" } >= 2 }
        // The attempt ended: the core releases the hold and delivers it, marked late.
        core.stream("WatchNextReminder").send(next(null))
        core.stream("WatchReminders").send(due("held", past, late = true))
        val r = runBlocking { run.await() }
        assertEquals(1, r.posted)
        assertTrue(r.settled)
        assertEquals("the consumption is pushed", "now:$PUSH_MS", core.handle.syncCalls.last())
    }

    @Test
    fun anUnsettledRunRetriesLaterInsteadOfLooping() {
        val past = Instant.now().minusSeconds(600)
        core.handle.onSyncNow = { throw IllegalStateException(NOT_PAIRED) }
        core.onOpen = { name, s -> if (name == "WatchNextReminder") s.send(next(past)) }
        val started = Instant.now()
        val r = runBlocking { start().await() }
        assertEquals(false, r.settled)
        val armed = wake.armed!!.at
        assertTrue("armed RETRY_MS later, not in the past: $armed", !armed.isBefore(started.plusMillis(RETRY_MS)))
    }

    @Test
    fun notificationsOffConsumesNothing() {
        notes.on = false
        wake.arm(Instant.now().plusSeconds(60), true)
        core.onOpen = { name, s -> if (name == "WatchNextReminder") s.send(next(Instant.now().plusSeconds(60))) }
        val r = runBlocking { start().await() }
        assertEquals(0, r.posted)
        assertEquals("never watched", 0, core.opened("WatchReminders"))
        assertEquals(Arm.None, r.arm)
        waitFor("cancelled") { wake.armed == null }
    }
}

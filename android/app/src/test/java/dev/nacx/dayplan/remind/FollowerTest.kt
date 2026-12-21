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

import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderResponse
import dev.nacx.dayplan.remind.StreamCore.Companion.ts
import dev.nacx.dayplan.remind.StreamCore.Companion.waitFor
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant

/** Keeping the wake-up current: the foreground follower, the sync job's hook, withdrawals. */
class FollowerTest {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @After
    fun tearDown() = scope.cancel()

    private class Fg : ForegroundSource {
        override val foreground = MutableStateFlow(false)
    }

    private val wake = FakeWakeUps()
    private val notes = FakeNotifications()
    private val core = StreamCore(scope)

    private fun next(at: Instant?) = WatchNextReminderResponse.newBuilder().apply { if (at != null) remindAt = ts(at) }.build()
    private fun task(id: String, phase: Phase) = Task.newBuilder().setId(id).setPhase(phase).build()

    @Test
    fun finishedOrRemovedIsTheMacsRule() {
        val c = WatchChangesResponse.newBuilder()
            .addUpserted(task("done", Phase.PHASE_DONE))
            .addUpserted(task("doing", Phase.PHASE_DOING))
            .addRemovedIds("gone")
            .build()
        assertEquals(setOf("done", "gone"), finishedOrRemoved(c))
        assertEquals(emptySet<String>(), finishedOrRemoved(WatchChangesResponse.getDefaultInstance()))
    }

    @Test
    fun theFollowerReArmsOnEveryNextReminderOnlyInTheForeground() {
        val fg = Fg()
        core.ready()
        val follower = ReminderFollower(core.holder, fg, Rearm(wake, notes), wake, notes, scope)
        follower.start()
        Thread.sleep(100)
        assertEquals("nothing streams in the background", 0, core.opened("WatchNextReminder"))
        fg.foreground.value = true
        val t1 = Instant.now().plusSeconds(3600)
        core.stream("WatchNextReminder").send(next(t1))
        waitFor("armed at t1") { wake.armed == Arm.At(t1, true) }
        assertEquals(t1, follower.next.value)
        val t2 = Instant.now().plusSeconds(600)
        core.stream("WatchNextReminder").send(next(t2))
        waitFor("moved to t2") { wake.armed == Arm.At(t2, true) }
        core.stream("WatchNextReminder").send(next(null))
        waitFor("cleared") { wake.armed == null }
        fg.foreground.value = false
        waitFor("next is null in the background") { follower.next.value == null }
        waitFor("the stream closed") { core.stream("WatchNextReminder").cancelled }
    }

    @Test
    fun theFollowerWithdrawsFinishedTasks() {
        val fg = Fg().also { it.foreground.value = true }
        core.ready()
        notes.post(ReminderNote("a", "A", null, Instant.now(), false), Instant.now())
        notes.post(ReminderNote("b", "B", null, Instant.now(), false), Instant.now())
        ReminderFollower(core.holder, fg, Rearm(wake, notes), wake, notes, scope).start()
        core.stream("WatchChanges").send(WatchChangesResponse.newBuilder().setRevision(1).build())
        core.stream("WatchChanges").send(WatchChangesResponse.newBuilder().setRevision(2).addUpserted(task("a", Phase.PHASE_DONE)).build())
        waitFor("a withdrawn") { !notes.shown.containsKey("a") }
        assertTrue("b still shows", notes.shown.containsKey("b"))
    }

    @Test
    fun theSyncJobHookWithdrawsDuringThePassThenReArms() {
        val later = Instant.now().plusSeconds(1800)
        core.onOpen = { name, s ->
            if (name == "WatchChanges") s.send(WatchChangesResponse.newBuilder().setRevision(1).build())
            if (name == "WatchNextReminder") s.send(next(later))
        }
        notes.post(ReminderNote("x", "X", null, Instant.now(), false), Instant.now())
        val ready = core.ready()
        var passed = false
        // On Default: the pass blocks its thread, as the real pass blocks an IO thread.
        runBlocking(Dispatchers.Default) {
            RemindHooks(notes, Rearm(wake, notes)).aroundSync(ready) {
                core.stream("WatchChanges").send(WatchChangesResponse.newBuilder().setRevision(2).addRemovedIds("x").build())
                waitFor("x withdrawn during the pass") { !notes.shown.containsKey("x") }
                passed = true
            }
        }
        assertTrue(passed)
        assertEquals(Arm.At(later, true), wake.armed)
    }
}

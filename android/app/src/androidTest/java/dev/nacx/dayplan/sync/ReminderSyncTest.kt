/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan.sync

import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.work.ListenableWorker
import androidx.work.testing.TestListenableWorkerBuilder
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.remind.FIRE_AHEAD_MS
import dev.nacx.dayplan.remind.ReminderNote
import dev.nacx.dayplan.remind.action
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.fireNow
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.hhmm
import dev.nacx.dayplan.remind.minuteAhead
import dev.nacx.dayplan.remind.phoneOff
import dev.nacx.dayplan.remind.reminderOf
import dev.nacx.dayplan.remind.shown
import dev.nacx.dayplan.remind.sleepUntil
import dev.nacx.dayplan.remind.snoozed
import dev.nacx.dayplan.remind.task
import dev.nacx.dayplan.remind.text
import dev.nacx.dayplan.remind.waitArmed
import dev.nacx.dayplan.remind.waitGone
import dev.nacx.dayplan.remind.waitShown
import dev.nacx.dayplan.remind.waitUntil
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.clearPrefs
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.idOf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import java.util.UUID

/**
 * Reminders on a phone paired with the host test peer (make android-peer), which plays the Mac
 * (README: test/acceptance/android-alarms): consumption visible on the Mac, the late-reminder hold
 * released by one sync attempt, re-arms from synced changes and the background job, withdrawals
 * for tasks finished on the Mac, and a snooze the Mac sees. Real-minute waits are grouped: one late
 * case serves AC-1 and AC-7 (a, b, c).
 */
@RunWith(AndroidJUnit4::class)
class ReminderSyncTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun paired() = runBlocking<Unit> {
        grantNotifications()
        Peer.grantLocalNetwork()
        Peer.resume()
        Peer.clear()
        val ready = awaitReady()
        planner = ready.planner.also { it.freshStart() }
        ready.sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
        ready.sync.joinWorker(JoinWorkerRequest.newBuilder().setLink(Peer.link()).build()).getOrThrow()
        clearNotifications()
    }

    @After
    fun unpair() = runBlocking<Unit> {
        finishActivities()
        Peer.resume()
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
        clearNotifications()
        clearPrefs()
    }

    private fun unique(prefix: String) = prefix + " " + UUID.randomUUID().toString().take(6)

    /**
     * One sync pass of the phone's core (no hooks), to bring the Mac's tasks over in setup; a pass
     * that times out (a slow peer late in a long device run) is retried once.
     */
    private fun pull() = runBlocking {
        withContext(Dispatchers.IO) {
            val handle = awaitReady().handle
            try {
                handle.syncNow(15_000)
            } catch (e: Exception) {
                if (e.message?.contains("timed out") != true) throw e
                handle.syncNow(30_000)
            }
        }
    }

    /** Adds [title] on the Mac with a reminder at [at] (or none) and pulls it into the phone; its phone ID. */
    private fun fromMac(title: String, at: Instant?): String {
        Peer.add(title)
        if (at != null) Peer.remind(title, at)
        pull()
        return runBlocking { planner.idOf(title) }.also { id ->
            if (at != null) assertEquals("fixture: the Mac's reminder of \"$title\" on the phone", at, runBlocking { planner.reminderOf(id) })
        }
    }

    /** The background sync job's run, as WorkManager starts it. */
    private fun backgroundRun(): ListenableWorker.Result = runBlocking { TestListenableWorkerBuilder<SyncWorker>(context).build().doWork() }

    /** Waits until the Mac's pending reminder of [title] satisfies [ok]. */
    private fun macReminder(what: String, title: String, timeoutMs: Long = 15_000, ok: (Instant?) -> Boolean) =
        waitUntil("$what (the Mac has ${Peer.reminder(title)})", timeoutMs) { ok(Peer.reminder(title)) }

    // AC-1, AC-7 (a, b, c): late reminders on a paired phone wait for one sync attempt the wake-up
    // starts. The phone is off over T; meanwhile the Mac clears one, completes another's task and
    // moves a third. When the wake-up fires, only the untouched one shows, marked late, as soon as
    // the attempt ends; the Mac sees it consumed; the moved one shows at its new time (on time, and
    // consumed for the Mac too), and an on-time reminder in between shows at its time.
    @Test
    fun ac1_ac7_lateRemindersWaitForOneSyncOnAPairedPhone() {
        // AC-7: consumed/cleared/finished elsewhere → nothing; moved → at the new time; otherwise late after the attempt. AC-1: consumption reaches the Mac.
        val t = minuteAhead()
        val onTime = t.plus(2, ChronoUnit.MINUTES)
        val moved = t.plus(3, ChronoUnit.MINUTES)
        val cleared = unique("Cleared")
        val finished = unique("Finished")
        val moving = unique("Moved")
        val kept = unique("Kept")
        val fresh = unique("Fresh")
        val ids = listOf(cleared, finished, moving, kept).associateWith { fromMac(it, t) }
        val freshId = fromMac(fresh, onTime)
        runBlocking { app().rearm(planner) }
        phoneOff()
        sleepUntil(t.plusSeconds(65))

        Peer.clearReminder(cleared)
        Peer.complete(finished)
        Peer.remind(moving, moved)
        val fired = fireNow().toEpochMilli()
        val n = waitShown("the untouched late reminder", ids.getValue(kept), FIRE_AHEAD_MS + 12_000)
        val after = System.currentTimeMillis() - fired
        assertTrue("shown $after ms after the wake-up, want ≤ 10 s", after <= 11_000)
        assertEquals("Was due ${hhmm(t)}", n.text())
        Thread.sleep(3_000)
        assertNull("the reminder cleared on the Mac showed", shown(ids.getValue(cleared)))
        assertNull("the reminder of the task finished on the Mac showed", shown(ids.getValue(finished)))
        assertNull("the moved reminder showed at its old time", shown(ids.getValue(moving)))
        macReminder("the late reminder consumed for the Mac", kept) { it == null }
        assertEquals("the moved reminder on the phone", moved, runBlocking { planner.reminderOf(ids.getValue(moving)) })
        waitArmed("armed at the next reminder (the on-time one)") { it?.at == onTime }

        sleepUntil(onTime)
        val f = waitShown("the on-time reminder", freshId, 10_000)
        assertEquals("on time: no text", "", f.text())
        macReminder("the on-time reminder consumed for the Mac", fresh) { it == null }
        sleepUntil(moved)
        val m = waitShown("the moved reminder at its new time", ids.getValue(moving), 10_000)
        assertEquals("at its new time: no text", "", m.text())
        assertEquals(moved.toEpochMilli(), m.notification.`when`)
    }

    // AC-7 (c): with the hub unreachable (the worker hangs), the late reminder still shows, marked late, no later than 10 s after the wake-up.
    @Test
    fun ac7c_aHangingHubStillShowsTheLateReminderWithinTenSeconds() {
        // AC-7: worker unreachable → shown late ≤ 10 s after the wake-up.
        val t = minuteAhead()
        val id = fromMac(unique("Hung"), t)
        phoneOff()
        sleepUntil(t.plusSeconds(65))
        Peer.hang()
        val fired = fireNow().toEpochMilli()
        val n = waitShown("the late reminder with the hub hanging", id, FIRE_AHEAD_MS + 15_000)
        val after = System.currentTimeMillis() - fired
        assertTrue("shown $after ms after the wake-up, want ≤ 10 s (+1 s for the alarm)", after <= 11_000)
        assertEquals("Was due ${hhmm(t)}", n.text())
    }

    // AC-4 (a): with Today open, a reminder the Mac moves or clears re-arms the wake-up at the new time, or cancels it.
    @Test
    fun ac4_syncedChangesWhileOpenReArm() {
        // AC-4: moved through sync → armed at T'; cleared → nothing armed.
        val title = unique("Moving")
        val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(1, ChronoUnit.HOURS)
        val t2 = t.plus(1, ChronoUnit.HOURS)
        ActivityScenario.launch(MainActivity::class.java).use {
            Peer.add(title)
            Peer.remind(title, t)
            waitArmed("armed at T once synced", 20_000) { it?.at == t }
            Peer.remind(title, t2)
            waitArmed("re-armed at T' when the Mac moves it", 20_000) { it?.at == t2 }
            Peer.clearReminder(title)
            waitArmed("nothing armed when the Mac clears it", 20_000) { it == null }
        }
    }

    // AC-4 (b): with the app closed, the background sync job that brings a new earlier reminder at T0 re-arms the wake-up at T0.
    @Test
    fun ac4_theBackgroundJobReArmsForANewEarlierReminder() {
        // AC-4: the background sync job receives a reminder at T0 < T → armed at T0.
        val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(2, ChronoUnit.HOURS)
        val t0 = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(30, ChronoUnit.MINUTES)
        fromMac(unique("Later"), t)
        runBlocking { app().rearm(planner) }
        waitArmed("armed at T") { it?.at == t }

        val earlier = unique("Earlier")
        Peer.add(earlier)
        Peer.remind(earlier, t0)
        assertEquals(ListenableWorker.Result.success(), backgroundRun())
        val armed = waitArmed("re-armed at T0 by the background job") { it?.at == t0 }
        assertTrue("not exact: $armed", armed!!.exact)
    }

    // AC-9 (b): a shown reminder whose task the Mac completes or deletes is withdrawn while the phone's
    // core runs: with Today open, and during the background sync job with the app closed.
    @Test
    fun ac9_aTaskFinishedOnTheMacWithdrawsItsNotification() {
        // AC-9: completed or deleted through sync while the core runs → removed.
        val done = unique("Done on the Mac")
        val doneId = fromMac(done, null)
        val bg = unique("Done in the background")
        val bgId = fromMac(bg, null)
        for ((id, title) in listOf(doneId to done, bgId to bg)) {
            app().notifications.post(ReminderNote(id, title, LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
            waitShown("the notification of \"$title\"", id)
        }

        ActivityScenario.launch(MainActivity::class.java).use {
            Peer.complete(done)
            waitGone("completed on the Mac with Today open", doneId, 20_000)
        }
        Thread.sleep(2_000) // the app is in the background again
        Peer.complete(bg)
        assertEquals(ListenableWorker.Result.success(), backgroundRun())
        assertEquals(
            "fixture: the background run didn't bring the Mac's completion (the phone has it ${runBlocking { planner.task(bgId)?.phase }})",
            Phase.PHASE_DONE,
            runBlocking { planner.task(bgId)?.phase },
        )
        waitGone("completed on the Mac, seen by the background job", bgId, 10_000)

        val deleted = unique("Deleted on the Mac")
        val deletedId = fromMac(deleted, null)
        app().notifications.post(ReminderNote(deletedId, deleted, LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        waitShown("the notification of \"$deleted\"", deletedId)
        ActivityScenario.launch(MainActivity::class.java).use {
            Peer.clear()
            waitGone("deleted on the Mac with Today open", deletedId, 20_000)
        }
    }

    // AC-8: a snooze from the notification with the app closed reaches the Mac: its reminder is now + 1 h (to the minute).
    @Test
    fun ac8_aSnoozeIsVisibleOnTheMac() {
        // AC-8: the snoozed reminder is visible on the Mac after sync.
        val title = unique("Snoozed")
        val id = fromMac(title, null)
        app().notifications.post(ReminderNote(id, title, LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        val action = waitShown("the notification", id).action("1 hour")
        val before = Instant.now()
        action.actionIntent.send()
        waitGone("after the snooze", id, 10_000)
        val want = setOf(snoozed("1 hour", before), snoozed("1 hour", Instant.now()))
        macReminder("the snooze on the Mac", title, 20_000) { it in want }
    }
}

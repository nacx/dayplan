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

import android.util.Log
import dev.nacx.dayplan.LogLines
import com.google.protobuf.MessageLite
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.DueReminder
import dev.nacx.dayplan.proto.dayplan.v1.GetSyncStatusResponse
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchRemindersResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchSyncStatusResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import java.util.Collections
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds

/**
 * Acceptance tests of the phone's reminder delivery on the JVM (README: test/acceptance/android-alarms):
 * the wake-up run, the re-arm, the foreground follower, the sync job's hook and the withdrawals,
 * driven through their public API over the real generated client and a [FakeTransport] that plays
 * the core's reminder streams (WatchReminders consumes on send, WatchNextReminder opens with its
 * current value), with [FakeWakeUps] and [FakeNotifications] in place of AlarmManager and
 * NotificationManager. The real clock runs: the run's bounds are real time.
 */
class AlarmsAcceptanceTest {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val clock: Clock = Clock.systemUTC()

    @After
    fun tearDown() = scope.cancel()

    /**
     * One server stream the fake core opened: headers and [initial] first, then what the test sends
     * (a send waits for the initial message, so the order holds). [start] it once registered.
     */
    private class Stream(private val l: TransportListener, private val initial: MessageLite?, private val then: (Stream) -> Unit) {
        private val ready = CountDownLatch(1)

        /** The client cancelled it (a cancelled watcher gets nothing more). */
        @Volatile var cancelled = false

        fun start(): Stream {
            Thread {
                l.onHeaders(200, "Content-Type: application/connect+proto\n")
                if (initial != null) synchronized(this) { l.onData(envelope(initial)) }
                ready.countDown()
                then(this)
            }.start()
            return this
        }

        /** Sends [m] unless the stream was cancelled; whether it was sent. */
        fun send(m: MessageLite): Boolean {
            ready.await(5, TimeUnit.SECONDS)
            if (cancelled) return false
            synchronized(this) { l.onData(envelope(m)) }
            return true
        }
    }

    /**
     * The fake core: its reminder streams, the next reminder, the changes, and the sync status.
     * [paired] decides the sync status and whether syncNow fails with the bridge's "not paired".
     */
    private class FakeCore(@Volatile var paired: Boolean = false, next: Instant? = null) {
        /** Registration and priming of a watcher happen under it, with every change (as internal/core/next.go). */
        private val lock = Any()
        val reminders: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val nexts: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val changes: MutableList<Stream> = Collections.synchronizedList(mutableListOf())

        /** The core's current next reminder (WatchNextReminder's first message). */
        @Volatile var next: Instant? = next

        /** What the core does once a WatchReminders stream is live (after its opening message). */
        @Volatile var onRemindersOpen: (Stream) -> Unit = {}

        /** What a sync pass does (default: nothing), after the not-paired check. */
        @Volatile var onSync: (Long) -> Unit = {}

        val handle = FakeHandle().also { h ->
            h.onSyncNow = { timeout ->
                if (!paired) throw IllegalStateException(NOT_PAIRED)
                onSync(timeout)
            }
        }

        private fun status() = SyncStatus.newBuilder()
            .setRole(if (paired) SyncRole.SYNC_ROLE_JOINED else SyncRole.SYNC_ROLE_OFF)
            .setState(if (paired) SyncState.SYNC_STATE_SYNCING else SyncState.SYNC_STATE_UNPAIRED)
            .build()

        val transport = FakeTransport(
            unary = { path, _, _ ->
                if (path.endsWith("/GetSyncStatus")) {
                    TransportResponse(200, "Content-Type: application/proto\n", GetSyncStatusResponse.newBuilder().setStatus(status()).build().toByteArray())
                } else {
                    TransportResponse(404, "Content-Type: application/json\n", """{"code":"unimplemented"}""".toByteArray())
                }
            },
            stream = { path, l ->
                when {
                    path.endsWith("/WatchReminders") -> {
                        val s = synchronized(lock) { Stream(l, WatchRemindersResponse.getDefaultInstance()) { onRemindersOpen(it) }.also { reminders += it } }
                        s.start()
                        StreamHandle { s.cancelled = true }
                    }
                    path.endsWith("/WatchNextReminder") -> {
                        val s = synchronized(lock) { Stream(l, nextMessage(this.next)) {}.also { nexts += it } }
                        s.start()
                        StreamHandle { s.cancelled = true }
                    }
                    path.endsWith("/WatchChanges") -> {
                        val s = synchronized(lock) { Stream(l, WatchChangesResponse.newBuilder().setRevision(1).build()) {}.also { changes += it } }
                        s.start()
                        StreamHandle { s.cancelled = true }
                    }
                    path.endsWith("/WatchSyncStatus") -> {
                        val s = Stream(l, WatchSyncStatusResponse.newBuilder().setStatus(status()).build()) {}.start()
                        StreamHandle { s.cancelled = true }
                    }
                    else -> StreamHandle {}
                }
            },
        )

        /** The core sends [due] to every registered WatchReminders watcher; how many got it. */
        fun deliver(due: DueReminder): Int =
            synchronized(lock) { reminders.toList() }.count { it.send(WatchRemindersResponse.newBuilder().setReminder(due).build()) }

        /** The core's next reminder changes to [at]: every open WatchNextReminder stream gets it. */
        fun moveNext(at: Instant?) {
            val watchers = synchronized(lock) {
                next = at
                nexts.toList()
            }
            for (s in watchers) s.send(nextMessage(at))
        }

        /** The core sends [change] to every open WatchChanges stream. */
        fun change(change: WatchChangesResponse) {
            for (s in synchronized(lock) { changes.toList() }) s.send(change)
        }

        fun remindersOpened() = reminders.size

        companion object {
            fun nextMessage(at: Instant?): WatchNextReminderResponse =
                WatchNextReminderResponse.newBuilder().also { if (at != null) it.setRemindAt(ts(at)) }.build()
        }
    }

    /** Records when each post lands. */
    private class TimedNotes(val fake: FakeNotifications = FakeNotifications()) : ReminderNotifications by fake {
        val postedAt = CopyOnWriteArrayList<Long>()

        override fun post(note: ReminderNote, now: Instant) {
            postedAt += System.currentTimeMillis()
            fake.post(note, now)
        }
    }

    private class Fg(value: Boolean) : ForegroundSource {
        override val foreground = MutableStateFlow(value)
    }

    private fun holder(core: FakeCore): CoreHolder =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, core.handle) }
            .also { it.ensureOpen() }

    private fun ready(core: FakeCore): CoreState.Ready = runBlocking {
        withTimeout(5_000) { holder(core).state.first { it is CoreState.Ready } } as CoreState.Ready
    }

    /** Starts a wake-up run on [core]; the test drives the core while it runs. */
    private fun startWake(core: FakeCore, notes: ReminderNotifications, wakeUps: FakeWakeUps): Deferred<WakeResult> {
        val ready = ready(core)
        return scope.async { WakeRun(notes, Rearm(wakeUps, notes, clock), clock).run(ready) }
    }

    private fun Deferred<WakeResult>.result(timeoutMs: Long = 40_000): WakeResult = runBlocking {
        try {
            withTimeout(timeoutMs) { await() }
        } catch (e: Exception) {
            throw AssertionError("the wake-up run didn't end within $timeoutMs ms", e)
        }
    }

    private fun due(id: String, title: String, at: Instant, late: Boolean, day: LocalDate = LocalDate.of(2026, 12, 1)) =
        DueReminder.newBuilder().setTaskId(id).setTitle(title).setRemindAt(ts(at)).setLate(late)
            .setDay(com.google.type.Date.newBuilder().setYear(day.year).setMonth(day.monthValue).setDay(day.dayOfMonth))
            .build()

    private fun now(): Instant = clock.instant()

    private fun minute(): Instant = now().truncatedTo(ChronoUnit.MINUTES)

    private fun syncPasses(core: FakeCore, timeoutMs: Long) = core.handle.syncCalls.count { it == "now:$timeoutMs" }

    // ---- AC-1: a due reminder is posted with its title, and the consumption is pushed ----

    // AC-1: at a reminder's time the wake-up posts it with the task's ID, title, day, time and not late, then ends settled with nothing armed.
    @Test
    fun ac1_aDueReminderIsPosted() {
        val t = minute()
        val core = FakeCore(next = t)
        core.onRemindersOpen = {
            core.deliver(due(A, "Buy milk", t, late = false))
            core.moveNext(null)
        }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps().also { it.arm(t, true) }
        val result = startWake(core, notes, wakeUps).result()

        assertEquals("posted", listOf(ReminderNote(A, "Buy milk", LocalDate.of(2026, 12, 1), t, late = false)), notes.posted.toList())
        assertEquals("the result's count", 1, result.posted)
        assertTrue("a run with nothing left is settled", result.settled)
        assertEquals("nothing to arm", Arm.None, result.arm)
        assertNull("the wake-up is cancelled", wakeUps.armed)
    }

    // AC-1: on a paired phone the consumption (a synced write) is pushed with one PUSH_MS pass after posting.
    @Test
    fun ac1_onAPairedPhoneTheConsumptionIsPushed() {
        val t = minute()
        val core = FakeCore(paired = true, next = t)
        core.onRemindersOpen = {
            core.deliver(due(A, "Buy milk", t, late = false))
            core.moveNext(null)
        }
        val notes = FakeNotifications()
        val postedAtPush = CopyOnWriteArrayList<Int>()
        core.onSync = { timeout -> if (timeout == PUSH_MS) postedAtPush += notes.posted.size }
        startWake(core, notes, FakeWakeUps()).result()

        assertEquals("posted", listOf(A), notes.posted.map { it.taskId })
        assertEquals("one push pass, after the post: ${core.handle.syncCalls}", listOf(1), postedAtPush.toList())
    }

    // AC-1 (ARCH-1): the core announces the next instant before it delivers the reminder; the run still waits for and posts it.
    @Test
    fun ac1_theNextInstantBeforeTheDueReminderStillPosts() {
        val t = minute()
        val core = FakeCore(next = t)
        core.onRemindersOpen = {
            core.moveNext(null)
            Thread.sleep(150)
            core.deliver(due(A, "Buy milk", t, late = false))
        }
        val notes = FakeNotifications()
        startWake(core, notes, FakeWakeUps()).result()
        assertEquals("posted after the next instant was already none", listOf(A), notes.posted.map { it.taskId })
    }

    // AC-1 (r2 ARCH-1): a next reminder 500 ms ahead keeps the run watching, so the one delivered at 700 ms is posted (never cancelled while one can come due).
    @Test
    fun ac1_aReminderDueMomentsLaterIsStillPosted() {
        val t = minute()
        val core = FakeCore(next = t)
        val soon = now().plusMillis(500)
        core.onRemindersOpen = {
            core.deliver(due(A, "First", t, late = false))
            core.moveNext(soon)
            Thread.sleep(700)
            core.deliver(due(B, "Second", soon, late = false))
            core.moveNext(null)
        }
        val notes = FakeNotifications()
        val result = startWake(core, notes, FakeWakeUps()).result()
        assertEquals("both posted", listOf(A, B), notes.posted.map { it.taskId })
        assertEquals(2, result.posted)
    }

    // ---- AC-2: one notification per due reminder ----

    // AC-2: two reminders due in the same minute post two notifications, one per task; a later reminder for one of them replaces that task's.
    @Test
    fun ac2_oneNotificationPerDueReminder() {
        val t = minute()
        val core = FakeCore(next = t)
        core.onRemindersOpen = {
            core.deliver(due(A, "Alpha", t, late = false))
            core.deliver(due(B, "Bravo", t, late = false))
            core.moveNext(null)
        }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps()
        assertEquals(2, startWake(core, notes, wakeUps).result().posted)
        assertEquals("one per task", setOf(A, B), notes.shown.keys)

        val t2 = t.plus(1, ChronoUnit.MINUTES)
        core.next = t2
        core.onRemindersOpen = {
            core.deliver(due(A, "Alpha", t2, late = false))
            core.moveNext(null)
        }
        startWake(core, notes, wakeUps).result()
        assertEquals("still one per task", setOf(A, B), notes.shown.keys)
        assertEquals("A's notification is the later reminder", t2, notes.shown.getValue(A).remindAt)
    }

    // ---- AC-3: the next reminder is armed, not consumed ----

    // AC-3: with reminders at T1 < T2, the run at T1 posts only T1's and arms an exact wake-up at T2.
    @Test
    fun ac3_theNextReminderIsArmedAfterAWakeUp() {
        val t1 = minute()
        val t2 = t1.plus(1, ChronoUnit.HOURS)
        val core = FakeCore(next = t1)
        core.onRemindersOpen = {
            core.deliver(due(A, "First", t1, late = false))
            core.moveNext(t2)
        }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps()
        val result = startWake(core, notes, wakeUps).result()

        assertEquals("only T1's posted", listOf(A), notes.posted.map { it.taskId })
        assertTrue("settled: the next is an hour away", result.settled)
        assertEquals("the run's arm", Arm.At(t2, exact = true), result.arm)
        assertEquals("armed at T2", Arm.At(t2, exact = true), wakeUps.armed)
    }

    // AC-3: Rearm reads the core's current next reminder (WatchNextReminder's first message), arms it, and closes the stream.
    @Test
    fun ac3_rearmArmsTheCoresNextReminder() = runBlocking<Unit> {
        val t = minute().plus(2, ChronoUnit.HOURS)
        val core = FakeCore(next = t)
        val wakeUps = FakeWakeUps()
        val arm = Rearm(wakeUps, FakeNotifications(), clock)(ready(core).planner)
        assertEquals(Arm.At(t, exact = true), arm)
        assertEquals(Arm.At(t, exact = true), wakeUps.armed)
        waitFor("the next-reminder stream closed") { core.nexts.isNotEmpty() && core.nexts.all { it.cancelled } }
    }

    // ---- AC-4: changes re-arm (the foreground follower, the sync job's hook) ----

    // AC-4: in the foreground the follower re-arms on every change of the next reminder (moved, cleared) and publishes it; in the background it stops following and leaves the wake-up armed.
    @Test
    fun ac4_theFollowerReArmsWhileInTheForeground() {
        val t = minute().plus(1, ChronoUnit.HOURS)
        val core = FakeCore(next = t)
        val fg = Fg(true)
        val wakeUps = FakeWakeUps()
        val notes = FakeNotifications()
        val holder = holder(core)
        val follower = ReminderFollower(holder, fg, Rearm(wakeUps, notes, clock), wakeUps, notes, scope)
        follower.start()

        waitFor("armed at T") { wakeUps.armed == Arm.At(t, true) }
        waitFor("the follower's next is T") { follower.next.value == t }

        val moved = t.plus(30, ChronoUnit.MINUTES)
        core.moveNext(moved)
        waitFor("re-armed at T' after a move") { wakeUps.armed == Arm.At(moved, true) }
        waitFor("next is T'") { follower.next.value == moved }

        core.moveNext(null)
        waitFor("cancelled when cleared") { wakeUps.armed == null && wakeUps.calls.lastOrNull() == "cancel" }
        waitFor("next is none") { follower.next.value == null }

        val t3 = t.plus(3, ChronoUnit.HOURS)
        core.moveNext(t3)
        waitFor("armed at T3") { wakeUps.armed == Arm.At(t3, true) }

        fg.foreground.value = false
        waitFor("no next in the background") { follower.next.value == null }
        waitFor("the follower's streams closed") { core.nexts.all { it.cancelled } }
        core.moveNext(t3.plus(1, ChronoUnit.HOURS))
        Thread.sleep(300)
        assertEquals("the wake-up stays armed in the background", Arm.At(t3, true), wakeUps.armed)
    }

    // AC-4: the background sync job's pass runs inside the hooks, which then re-arm for a new earlier reminder at T0 the pass brought.
    @Test
    fun ac4_theSyncJobReArmsForANewEarlierReminder() = runBlocking<Unit> {
        val t = minute().plus(2, ChronoUnit.HOURS)
        val t0 = minute().plus(30, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        val wakeUps = FakeWakeUps().also { it.arm(t, true) }
        val notes = FakeNotifications()
        var passes = 0
        RemindHooks(notes, Rearm(wakeUps, notes, clock)).aroundSync(ready(core)) {
            passes++
            core.moveNext(t0)
        }
        assertEquals("the pass ran once", 1, passes)
        assertEquals("re-armed at T0", Arm.At(t0, exact = true), wakeUps.armed)
    }

    // ---- AC-6: late on an unpaired phone ----

    // AC-6: on an unpaired phone a late reminder is posted at once, marked late, with no hold (no sync-pass loop).
    @Test
    fun ac6_aLateReminderOnAnUnpairedPhoneIsPostedAtOnce() {
        val t = minute().minus(5, ChronoUnit.MINUTES)
        val core = FakeCore(paired = false, next = t)
        core.onRemindersOpen = {
            core.deliver(due(A, "Late", t, late = true))
            core.moveNext(null)
        }
        val notes = TimedNotes()
        val started = System.currentTimeMillis()
        val result = startWake(core, notes, FakeWakeUps()).result()

        assertEquals("posted", listOf(ReminderNote(A, "Late", LocalDate.of(2026, 12, 1), t, late = true)), notes.fake.posted.toList())
        val after = notes.postedAt.first() - started
        assertTrue("posted $after ms after the run started, want at once (< 1500 ms)", after < 1_500)
        assertTrue("a sync-pass loop on an unpaired phone: ${core.handle.syncCalls}", core.handle.syncCalls.size <= 1)
        assertTrue(result.settled)
    }

    // ---- AC-7: late on a paired phone waits for one sync attempt ----

    // AC-7 (c): a held late reminder (the next instant stays past) makes the run start a sync pass; when the attempt ends the core releases it and it is posted, marked late.
    @Test
    fun ac7c_aHeldReminderIsPostedWhenTheAttemptEnds() {
        val t = minute().minus(3, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        val firstPassAt = CopyOnWriteArrayList<Long>()
        core.onSync = { timeout ->
            if (timeout == HOLD_PASS_MS && firstPassAt.isEmpty()) {
                firstPassAt += System.currentTimeMillis()
                Thread.sleep(200)
                core.deliver(due(A, "Held", t, late = true))
                core.moveNext(null)
            }
        }
        val notes = TimedNotes()
        val result = startWake(core, notes, FakeWakeUps()).result()

        assertTrue("a hold pass ran: ${core.handle.syncCalls}", firstPassAt.isNotEmpty())
        assertEquals("posted late", listOf(ReminderNote(A, "Held", LocalDate.of(2026, 12, 1), t, late = true)), notes.fake.posted.toList())
        assertTrue("posted after the attempt started", notes.postedAt.first() >= firstPassAt.first())
        assertTrue(result.settled)
    }

    // AC-7 (a): the sync shows another device consumed or cleared the reminder (or finished/deleted the task): the next instant clears with no delivery, nothing is posted and nothing armed.
    @Test
    fun ac7a_aReminderConsumedElsewhereIsNotShown() {
        val t = minute().minus(3, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        core.onSync = { timeout -> if (timeout == HOLD_PASS_MS) core.moveNext(null) }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps().also { it.arm(t, true) }
        val result = startWake(core, notes, wakeUps).result()

        assertTrue("a hold pass ran: ${core.handle.syncCalls}", syncPasses(core, HOLD_PASS_MS) >= 1)
        assertTrue("nothing posted: ${notes.posted}", notes.posted.isEmpty())
        assertTrue(result.settled)
        assertNull("nothing armed", wakeUps.armed)
    }

    // AC-7 (b): the sync moves the reminder: nothing is posted now and the wake-up is armed at the new time.
    @Test
    fun ac7b_aMovedReminderIsArmedAtItsNewTime() {
        val t = minute().minus(3, ChronoUnit.MINUTES)
        val moved = minute().plus(30, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        core.onSync = { timeout -> if (timeout == HOLD_PASS_MS) core.moveNext(moved) }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps()
        startWake(core, notes, wakeUps).result()

        assertTrue("nothing posted: ${notes.posted}", notes.posted.isEmpty())
        assertEquals("armed at the new time", Arm.At(moved, exact = true), wakeUps.armed)
    }

    // AC-7 (c): with the worker unreachable (every pass hangs to its bound) the core's 10 s hold releases the reminder and it is posted no later than ~10 s after the wake-up.
    @Test
    fun ac7c_aHangingWorkerStillPostsWithinTenSeconds() {
        val t = minute().minus(3, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        core.onSync = { timeout ->
            Thread.sleep(timeout)
            throw IllegalStateException("sync pass timed out")
        }
        val notes = TimedNotes()
        val started = System.currentTimeMillis()
        val run = startWake(core, notes, FakeWakeUps())
        // The core's HoldMax (10 s): the reminder is released whatever the attempt does.
        Thread {
            Thread.sleep(10_000)
            core.deliver(due(A, "Held", t, late = true))
            core.moveNext(null)
        }.start()
        run.result(60_000)

        assertEquals("posted late", listOf(A), notes.fake.posted.map { it.taskId })
        assertTrue(notes.fake.posted.single().late)
        val after = notes.postedAt.first() - started
        assertTrue("posted $after ms after the wake-up, want ≤ 11 s", after <= 11_000)
    }

    // AC-7 (several due): a fresh reminder is posted at once, the late one only after the hold releases it.
    @Test
    fun ac7_freshAtOnceLateAfterTheHold() {
        val late = minute().minus(3, ChronoUnit.MINUTES)
        val fresh = minute()
        val core = FakeCore(paired = true, next = late)
        core.onRemindersOpen = { core.deliver(due(B, "Fresh", fresh, late = false)) }
        val releasedAt = CopyOnWriteArrayList<Long>()
        core.onSync = { timeout ->
            if (timeout == HOLD_PASS_MS && releasedAt.isEmpty()) {
                Thread.sleep(1_000)
                releasedAt += System.currentTimeMillis()
                core.deliver(due(A, "Late", late, late = true))
                core.moveNext(null)
            }
        }
        val notes = TimedNotes()
        startWake(core, notes, FakeWakeUps()).result()

        assertEquals("fresh first, then late", listOf(B, A), notes.fake.posted.map { it.taskId })
        assertTrue("the fresh one was posted before the hold released", notes.postedAt[0] < releasedAt.first())
        assertTrue("the late one after", notes.postedAt[1] >= releasedAt.first())
    }

    // AC-7 (ARCH-5): a run that never settles (the next instant stays past) ends by its bound and re-arms RETRY_MS later, not at once, so a stuck reminder can't loop the process.
    @Test
    fun ac7_anUnsettledRunIsReArmedAfterTheRetryDelay() {
        val t = minute().minus(3, ChronoUnit.MINUTES)
        val core = FakeCore(paired = true, next = t)
        core.onSync = {
            Thread.sleep(100)
            throw IllegalStateException("sync pass timed out")
        }
        val wakeUps = FakeWakeUps()
        val started = System.currentTimeMillis()
        val result = startWake(core, FakeNotifications(), wakeUps).result(60_000)
        val ended = now()

        val took = System.currentTimeMillis() - started
        assertTrue("the run took $took ms, want ≤ WAKE_MAX_MS + PUSH_MS + 2 s", took <= WAKE_MAX_MS + PUSH_MS + 2_000)
        assertFalse("not settled", result.settled)
        val armed = wakeUps.armed ?: throw AssertionError("nothing armed after an unsettled run: ${wakeUps.calls}")
        val want = ended.plusMillis(RETRY_MS)
        assertTrue(
            "armed at ${armed.at}, want ≈ now + RETRY_MS ($want)",
            !armed.at.isBefore(want.minusSeconds(WAKE_MAX_MS / 1_000 + 5)) && !armed.at.isAfter(want.plusSeconds(2)),
        )
    }

    // ---- AC-9: withdraw on finish or delete while the core runs ----

    // AC-9 (b): a change's removed tasks and the tasks it completed are the ones whose notification goes; other upserts aren't.
    @Test
    fun ac9_finishedOrRemoved() {
        val change = WatchChangesResponse.newBuilder().setRevision(5)
            .addRemovedIds(A)
            .addUpserted(Task.newBuilder().setId(B).setTitle("Done").setPhase(Phase.PHASE_DONE))
            .addUpserted(Task.newBuilder().setId(C).setTitle("Doing").setPhase(Phase.PHASE_DOING))
            .addUpserted(Task.newBuilder().setId(D).setTitle("Todo").setPhase(Phase.PHASE_TODO))
            .build()
        assertEquals(setOf(A, B), finishedOrRemoved(change))
        assertEquals(emptySet<String>(), finishedOrRemoved(WatchChangesResponse.newBuilder().setRevision(1).build()))
    }

    // AC-9 (b): while a block runs on the core (the sync job's pass), notifications of tasks completed or deleted meanwhile are withdrawn; others stay.
    @Test
    fun ac9_withdrawDuringABackgroundPass() = runBlocking<Unit> {
        val core = FakeCore()
        val notes = FakeNotifications()
        for (id in listOf(A, B, C)) notes.post(ReminderNote(id, "T", null, minute(), false), now())
        val planner = ready(core).planner
        withdrawDuring(planner, notes) {
            waitQuietly(2_000) { core.changes.any { !it.cancelled } }
            core.change(
                WatchChangesResponse.newBuilder().setRevision(2).addRemovedIds(A)
                    .addUpserted(Task.newBuilder().setId(B).setPhase(Phase.PHASE_DONE)).build(),
            )
            waitQuietly(2_000) { notes.withdrawn.containsAll(listOf(A, B)) }
        }
        assertEquals("withdrawn", setOf(A, B), notes.withdrawn.toSet())
        assertEquals("still shown", setOf(C), notes.shown.keys)
    }

    // AC-9 (b): in the foreground the follower withdraws the notification of a task completed or deleted (here or through sync), using a later removal as the marker for "not withdrawn".
    @Test
    fun ac9_theFollowerWithdrawsFinishedTasks() {
        val core = FakeCore(next = minute().plus(1, ChronoUnit.HOURS))
        val notes = FakeNotifications()
        for (id in listOf(A, B, C, D)) notes.post(ReminderNote(id, "T", null, minute(), false), now())
        val wakeUps = FakeWakeUps()
        ReminderFollower(holder(core), Fg(true), Rearm(wakeUps, notes, clock), wakeUps, notes, scope).start()
        waitFor("the follower watches the changes") { core.changes.any { !it.cancelled } }

        core.change(WatchChangesResponse.newBuilder().setRevision(2).addUpserted(Task.newBuilder().setId(A).setPhase(Phase.PHASE_DONE)).build())
        waitFor("A (completed) withdrawn") { A in notes.withdrawn }
        core.change(WatchChangesResponse.newBuilder().setRevision(3).setOriginClientId("sync:mac").addRemovedIds(B).build())
        waitFor("B (deleted through sync) withdrawn") { B in notes.withdrawn }
        core.change(WatchChangesResponse.newBuilder().setRevision(4).addUpserted(Task.newBuilder().setId(C).setPhase(Phase.PHASE_DOING)).build())
        core.change(WatchChangesResponse.newBuilder().setRevision(5).addRemovedIds(D).build())
        waitFor("the marker D withdrawn") { D in notes.withdrawn }
        assertFalse("C (started, not finished) was withdrawn", C in notes.withdrawn)
    }

    // AC-9 (b): the sync job's hook withdraws finished tasks during the pass.
    @Test
    fun ac9_theSyncJobWithdrawsFinishedTasks() = runBlocking<Unit> {
        val core = FakeCore(paired = true)
        val notes = FakeNotifications()
        notes.post(ReminderNote(A, "T", null, minute(), false), now())
        val wakeUps = FakeWakeUps()
        RemindHooks(notes, Rearm(wakeUps, notes, clock)).aroundSync(ready(core)) {
            waitQuietly(2_000) { core.changes.any { !it.cancelled } }
            core.change(WatchChangesResponse.newBuilder().setRevision(2).setOriginClientId("sync:mac").addRemovedIds(A).build())
            waitQuietly(2_000) { A in notes.withdrawn }
        }
        assertEquals(listOf(A), notes.withdrawn.toList())
    }

    // ---- AC-12, AC-13, AC-14: what is armed ----

    // AC-12: notifications off → no wake-up is armed whatever the next reminder or exactness.
    @Test
    fun ac12_notificationsOffArmNothing() {
        val n = now()
        for (next in listOf(n.plusSeconds(3_600), n.minusSeconds(600), null)) {
            for (exact in listOf(true, false)) for (afterWake in listOf(true, false)) {
                assertEquals("next=$next exact=$exact afterWake=$afterWake", Arm.None, arm(next, n, notificationsOn = false, canExact = exact, afterWake = afterWake))
            }
        }
    }

    // AC-12: with notifications off a wake-up never opens WatchReminders (consumes nothing) and cancels the wake-up.
    @Test
    fun ac12_aWakeUpWithNotificationsOffConsumesNothing() {
        val t = minute()
        val core = FakeCore(next = t)
        core.onRemindersOpen = { core.deliver(due(A, "Buy milk", t, late = false)) }
        val notes = FakeNotifications(on = false)
        val wakeUps = FakeWakeUps().also { it.arm(t, true) }
        val result = startWake(core, notes, wakeUps).result()

        assertEquals("WatchReminders opened", 0, core.remindersOpened())
        assertTrue("posted: ${notes.posted}", notes.posted.isEmpty())
        assertNull("the wake-up is cancelled", wakeUps.armed)
        assertEquals("cancel was the last call", "cancel", wakeUps.calls.last())
        assertEquals(Arm.None, result.arm)
    }

    // AC-12: when notifications are allowed again, the next run arms at once for the overdue reminder (it is then delivered as late).
    @Test
    fun ac12_allowedAgainArmsAtOnceForAnOverdueReminder() = runBlocking<Unit> {
        val overdue = minute().minus(10, ChronoUnit.MINUTES)
        val notes = FakeNotifications(on = false)
        val wakeUps = FakeWakeUps()
        val rearm = Rearm(wakeUps, notes, clock)
        assertEquals("off", Arm.None, rearm.apply(overdue))
        notes.on = true
        val arm = rearm.apply(overdue) as? Arm.At ?: throw AssertionError("nothing armed once allowed again: ${wakeUps.calls}")
        assertTrue("armed at ${arm.at}, want at once (≤ now)", !arm.at.isAfter(now().plusSeconds(1)) && !arm.at.isBefore(overdue))
        assertTrue(arm.exact)
        assertEquals(arm, wakeUps.armed)
    }

    // AC-13: exact wake-ups not allowed → an inexact wake-up at the next reminder; allowed → exact.
    @Test
    fun ac13_inexactWhenExactIsNotAllowed() = runBlocking<Unit> {
        val n = now()
        val next = n.plusSeconds(3_600)
        assertEquals(Arm.At(next, exact = false), arm(next, n, notificationsOn = true, canExact = false, afterWake = false))
        assertEquals(Arm.At(next, exact = true), arm(next, n, notificationsOn = true, canExact = true, afterWake = false))

        val wakeUps = FakeWakeUps(exact = false)
        val rearm = Rearm(wakeUps, FakeNotifications(), clock)
        assertEquals(Arm.At(next, exact = false), rearm.apply(next))
        assertEquals("armed inexact", Arm.At(next, exact = false), wakeUps.armed)
        wakeUps.exact = true
        assertEquals("the next arm is exact once access is back", Arm.At(next, exact = true), rearm.apply(next))
    }

    // AC-14: no active reminder → nothing armed (pure rule, Rearm and a wake-up run with nothing due).
    @Test
    fun ac14_noReminderNoWakeUp() = runBlocking<Unit> {
        assertEquals(Arm.None, arm(null, now(), notificationsOn = true, canExact = true, afterWake = false))
        assertEquals(Arm.None, arm(null, now(), notificationsOn = true, canExact = true, afterWake = true))

        val wakeUps = FakeWakeUps().also { it.arm(now().plusSeconds(60), true) }
        assertEquals(Arm.None, Rearm(wakeUps, FakeNotifications(), clock).apply(null))
        assertNull(wakeUps.armed)

        val core = FakeCore(next = null)
        val armed = FakeWakeUps().also { it.arm(now().plusSeconds(60), true) }
        assertEquals(Arm.None, Rearm(armed, FakeNotifications(), clock)(ready(core).planner))
        assertNull("Rearm with no next reminder cancels", armed.armed)

        val notes = FakeNotifications()
        val runArmed = FakeWakeUps().also { it.arm(now().plusSeconds(60), true) }
        val result = startWake(core, notes, runArmed).result()
        assertEquals(0, result.posted)
        assertEquals(Arm.None, result.arm)
        assertNull(runArmed.armed)
    }

    // AC-3, AC-7, AC-14: the arming rule: a future next arms at it; a past one at once; right after an unsettled run, RETRY_MS from now.
    @Test
    fun ac3_theArmingRule() {
        val n = Instant.parse("2026-12-01T09:00:30Z")
        val future = Instant.parse("2026-12-01T10:00:00Z")
        val past = Instant.parse("2026-12-01T08:58:00Z")
        assertEquals(Arm.At(future, true), arm(future, n, notificationsOn = true, canExact = true, afterWake = false))
        assertEquals("a future next after a settled-or-not run is still the next", Arm.At(future, true), arm(future, n, notificationsOn = true, canExact = true, afterWake = true))
        val atOnce = arm(past, n, notificationsOn = true, canExact = true, afterWake = false) as? Arm.At
            ?: throw AssertionError("a past next arms nothing")
        assertTrue("a past next arms at once (≤ now), got ${atOnce.at}", !atOnce.at.isAfter(n))
        assertEquals(Arm.At(n.plusMillis(RETRY_MS), true), arm(past, n, notificationsOn = true, canExact = true, afterWake = true))
    }

    // AC-7: a run is settled only with no next reminder or one beyond END_MARGIN_MS.
    @Test
    fun ac7_settled() {
        val n = Instant.parse("2026-12-01T09:00:30Z")
        assertTrue("none", settled(null, n))
        assertTrue("an hour away", settled(n.plusSeconds(3_600), n))
        assertTrue("just beyond the margin", settled(n.plusMillis(END_MARGIN_MS + 1), n))
        assertFalse("within the margin", settled(n.plusMillis(END_MARGIN_MS - 500), n))
        assertFalse("500 ms ahead", settled(n.plusMillis(500), n))
        assertFalse("now", settled(n, n))
        assertFalse("past (held)", settled(n.minusSeconds(120), n))
    }

    // AC-7: the hold loop runs another pass only while unsettled, with time left, and not after NOT_PAIRED or UNAUTHORIZED.
    @Test
    fun ac7_holdPass() {
        val left: Duration = 5.seconds
        assertTrue("first pass", holdPass(settled = false, lastError = null, left = left))
        assertTrue("after another failure", holdPass(settled = false, lastError = SyncPassError.OTHER, left = left))
        assertFalse("settled", holdPass(settled = true, lastError = null, left = left))
        assertFalse("not paired", holdPass(settled = false, lastError = SyncPassError.NOT_PAIRED, left = left))
        assertFalse("not authorized", holdPass(settled = false, lastError = SyncPassError.UNAUTHORIZED, left = left))
        assertFalse("no time left", holdPass(settled = false, lastError = null, left = Duration.ZERO))
        assertFalse("time is up", holdPass(settled = false, lastError = SyncPassError.OTHER, left = (-1).milliseconds))
    }

    // ---- AC-16: logs carry IDs and instants, never titles ----

    // AC-16: a re-arm on boot, app update or exact-alarm access change writes a line naming its trigger, and no title.
    @Test
    fun ac16_theSystemReArmIsLogged() = runBlocking<Unit> {
        LogLines.clear()
        val secret = "Quarterly secret plan"
        val later = minute().plus(3, ChronoUnit.HOURS)
        val core = FakeCore(next = later)
        val wakeUps = FakeWakeUps()
        val notes = FakeNotifications()
        val planner = ready(core).planner
        for ((action, trigger) in listOf(
            "android.intent.action.BOOT_COMPLETED" to "boot",
            "android.intent.action.MY_PACKAGE_REPLACED" to "app updated",
            "android.app.action.SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED" to "exact-alarm access changed",
        )) {
            assertEquals(Arm.At(later, exact = true), rearmFor(action, Rearm(wakeUps, notes, clock), planner))
            assertTrue("no line names the $trigger re-arm: ${LogLines.lines}", LogLines.lines.any { it.contains("re-arm: $trigger") })
        }
        assertTrue(LogLines.lines.none { it.contains(secret) })
    }

    // AC-16: a wake-up that posts, a re-arm and a withdrawal write debug lines with the task ID and the armed instant, and no line contains a title.
    @Test
    fun ac16_logsWithoutTitles() = runBlocking<Unit> {
        Log.d("probe", "recorder installed")
        assertTrue(
            "the recording android.util.Log (src/test/java/android/util/Log.java) isn't on the test classpath",
            LogLines.lines.any { it.contains("recorder installed") },
        )
        LogLines.clear()
        val secret = "Quarterly secret plan"
        val t = minute()
        val core = FakeCore(next = t)
        val later = t.plus(4, ChronoUnit.HOURS)
        core.onRemindersOpen = {
            core.deliver(due(A, secret, t, late = false))
            core.deliver(due(B, "$secret, part two", t, late = true))
            core.moveNext(later)
        }
        val notes = FakeNotifications()
        val wakeUps = FakeWakeUps()
        startWake(core, notes, wakeUps).result()
        withdrawDuring(ready(core).planner, notes) {
            waitQuietly(2_000) { core.changes.any { !it.cancelled } }
            core.change(WatchChangesResponse.newBuilder().setRevision(2).addRemovedIds(A).build())
            waitQuietly(2_000) { A in notes.withdrawn }
        }
        Rearm(wakeUps, notes, clock).apply(null)

        val lines = LogLines.lines.toList()
        assertTrue("no log line at all", lines.isNotEmpty())
        assertTrue("no line names the posted task's ID $A: $lines", lines.any { it.contains(A) })
        assertTrue(
            "no line carries the armed instant $later: $lines",
            lines.any { it.contains(later.toString()) || it.contains(later.toEpochMilli().toString()) },
        )
        val leaked = lines.filter { it.contains("secret", ignoreCase = true) || it.contains("Quarterly", ignoreCase = true) }
        assertTrue("log lines with a title: $leaked", leaked.isEmpty())
    }

    private companion object {
        const val A = "0198f2a0-0000-7000-8000-00000000000a"
        const val B = "0198f2a0-0000-7000-8000-00000000000b"
        const val C = "0198f2a0-0000-7000-8000-00000000000c"
        const val D = "0198f2a0-0000-7000-8000-00000000000d"

        /** The bridge's ErrNotPairedMessage (mobile/bridge/bridge.go). */
        const val NOT_PAIRED = "sync is not paired"

        fun ts(at: Instant): Timestamp = Timestamp.newBuilder().setSeconds(at.epochSecond).setNanos(at.nano).build()

        fun waitFor(what: String, timeoutMs: Long = 5_000, ok: () -> Boolean) {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (!ok()) {
                if (System.currentTimeMillis() > deadline) fail(what)
                Thread.sleep(5)
            }
        }

        /** Waits up to [timeoutMs] for [ok] without failing (the assertion after it says what was missing). */
        fun waitQuietly(timeoutMs: Long, ok: () -> Boolean) {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (!ok() && System.currentTimeMillis() < deadline) Thread.sleep(5)
        }
    }
}

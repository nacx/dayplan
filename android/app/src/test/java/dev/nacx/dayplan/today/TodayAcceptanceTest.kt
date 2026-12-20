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

import androidx.lifecycle.viewModelScope
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.endOfStream
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import com.google.protobuf.Timestamp
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZoneOffset
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * Acceptance tests of the Today view model (README: test/acceptance/android-today): the ACs the
 * design maps to JVM tests only (AC-8's stale view and NOT_FOUND, AC-14's minute ticker, AC-16,
 * AC-19's client side), driven through the public API over the real generated client and a
 * [FakeTransport] that plays the core.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class TodayAcceptanceTest {
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val vms = mutableListOf<TodayViewModel>()
    private val collectors = mutableListOf<Job>()

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        collectors.forEach { it.cancel() }
        vms.forEach { it.viewModelScope.cancel() }
        scope.cancel()
        runBlocking(main) {}
        Dispatchers.resetMain()
        main.close()
    }

    /** A clock a test moves by hand. */
    private class MovableClock(var now: Instant, private val zone: ZoneId = ZoneOffset.UTC) : Clock() {
        override fun getZone(): ZoneId = zone
        override fun withZone(zone: ZoneId): Clock = MovableClock(now, zone)
        override fun instant(): Instant = now
    }

    /** One WatchDay stream the fake core opened: the test sends views and ends it. */
    private class DayStream(private val listener: TransportListener) {
        private val headersSent = CountDownLatch(1)
        val openedAt: Long = System.nanoTime()

        init {
            Thread {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
            }.start()
        }

        fun send(view: WatchDayResponse) {
            headersSent.await(5, TimeUnit.SECONDS)
            listener.onData(envelope(view))
        }

        /** Ends the stream normally (the core closed it). */
        fun end() {
            headersSent.await(5, TimeUnit.SECONDS)
            listener.onData(endOfStream())
            listener.onEnd("", "")
        }

        /** Fails the stream (a transport error). */
        fun fail() {
            headersSent.await(5, TimeUnit.SECONDS)
            listener.onEnd("", "internal error")
        }
    }

    /** The fake core: WatchDay streams in opening order, and the SetCollapsed answer. */
    private class FakeCore {
        val streams: MutableList<DayStream> = Collections.synchronizedList(mutableListOf())
        val collapseCalls = CountDownLatch(1)

        /** Answers SetCollapsed; blocks on [release] first when set. */
        @Volatile var collapseAnswer: () -> TransportResponse = { ok(1) }

        val transport = FakeTransport(
            unary = { path, _, _ ->
                if (path.endsWith("/SetCollapsed")) {
                    collapseCalls.countDown()
                    collapseAnswer()
                } else {
                    TransportResponse(404, "Content-Type: application/json\n", """{"code":"unimplemented"}""".toByteArray())
                }
            },
            stream = { path, l ->
                if (path.endsWith("/WatchDay")) streams += DayStream(l)
                StreamHandle {}
            },
        )

        /** Waits until the [n]th stream (1-based) is open and returns it. */
        fun stream(n: Int, timeoutMs: Long = 10_000): DayStream {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (streams.size < n) {
                if (System.currentTimeMillis() > deadline) fail("WatchDay stream $n never opened (${streams.size} opened)")
                Thread.sleep(5)
            }
            return streams[n - 1]
        }

        companion object {
            fun ok(revision: Long) = TransportResponse(
                200,
                "Content-Type: application/proto\n",
                SetCollapsedResponse.newBuilder().setRevision(revision).build().toByteArray(),
            )

            fun notFound() = TransportResponse(
                404,
                "Content-Type: application/json\n",
                """{"code":"not_found","message":"task not found"}""".toByteArray(),
            )
        }
    }

    private fun holder(core: FakeCore) =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, FakeHandle()) }
            .also { it.ensureOpen() }

    private fun vm(core: FakeCore, clock: Clock, prefs: FakePrefs = FakePrefs()) =
        TodayViewModel(holder(core), prefs, clock).also { vms += it }

    /** Records every state the view model publishes, while subscribed. */
    private fun record(vm: TodayViewModel): MutableList<TodayUiState> {
        val seen = Collections.synchronizedList(mutableListOf<TodayUiState>())
        collectors += scope.launch { vm.state.collect { seen += it } }
        return seen
    }

    private suspend fun TodayViewModel.await(what: String, timeoutMs: Long = 10_000, ok: (TodayUiState.Ready) -> Boolean): TodayUiState.Ready =
        try {
            withTimeout(timeoutMs) { state.first { it is TodayUiState.Ready && ok(it) } } as TodayUiState.Ready
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the state is ${state.value}", e)
        }

    private val dec1 = LocalDate.of(2026, 12, 1)
    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)

    private fun date(d: LocalDate) =
        com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

    private fun task(id: String, phase: Phase = Phase.PHASE_TODO, collapsed: Boolean = false, remindAt: Instant? = null, parent: String = "") =
        Task.newBuilder().setId(id).setTitle(id).setPhase(phase).setCollapsed(collapsed).setParentId(parent).also {
            if (remindAt != null) it.setRemindAt(Timestamp.newBuilder().setSeconds(remindAt.epochSecond))
        }.build()

    private fun entry(t: Task, carried: Boolean = false, subs: List<Task> = emptyList()) =
        DayTask.newBuilder().setTask(t).setCarriedOver(carried)
            .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).setCarriedOver(carried).build() }).build()

    private fun view(revision: Long, vararg entries: DayTask, day: LocalDate = dec1) =
        WatchDayResponse.newBuilder().setDay(date(day)).setRevision(revision).addAllTasks(entries.toList())
            .setCounts(DayCounts.newBuilder().setOpen(entries.size)).build()

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    // AC-8: when SetCollapsed fails (NOT_FOUND: another client deleted the parent just before),
    // the subtasks hide at once, then the row returns to the stored state with no error state, and
    // the screen ends on the core's next view (the parent gone).
    @Test
    fun ac8_aFailedCollapseRevertsToTheCoreState() = runBlocking<Unit> {
        val core = FakeCore()
        val release = CountDownLatch(1)
        core.collapseAnswer = {
            release.await(5, TimeUnit.SECONDS)
            FakeCore.notFound()
        }
        val vm = vm(core, fixed)
        val seen = record(vm)
        core.stream(1).send(view(5, entry(task("P"), subs = listOf(task("S", parent = "P"))), entry(task("X"))))
        vm.await("the parent expanded") { it.ids() == listOf("P", "S", "X") }

        vm.toggleCollapsed("P")
        val hidden = vm.await("the subtasks hidden at once, before the core answers", 2_000) { it.ids() == listOf("P", "X") }
        assertEquals(false, hidden.rows.first { it.id == "P" }.progress?.expanded)

        release.countDown()
        vm.await("the row back to the stored (expanded) state after the failure") { it.ids() == listOf("P", "S", "X") }

        core.stream(1).send(view(6, entry(task("X"))))
        vm.await("the core's state: the parent gone") { it.ids() == listOf("X") }
        assertTrue("an error state was shown: $seen", seen.none { it is TodayUiState.Failed })
    }

    // AC-8: after SetCollapsed answers OK at revision 10, a stale view (revision 9, still expanded)
    // keeps the collapse; the view at revision 10 agrees; a later change elsewhere (revision 11,
    // expanded) shows the subtasks again, since the override is gone.
    @Test
    fun ac8_aStaleViewAfterTheAnswerKeepsTheCollapse() = runBlocking<Unit> {
        val core = FakeCore()
        core.collapseAnswer = { FakeCore.ok(10) }
        val vm = vm(core, fixed)
        record(vm)
        val stream = core.stream(1)
        stream.send(view(5, entry(task("P"), subs = listOf(task("S", parent = "P"))), entry(task("X"))))
        vm.await("the parent expanded") { it.ids() == listOf("P", "S", "X") }

        vm.toggleCollapsed("P")
        vm.await("the subtasks hidden at once") { it.ids() == listOf("P", "X") }
        assertTrue("SetCollapsed was never called", core.collapseCalls.await(5, TimeUnit.SECONDS))
        Thread.sleep(200) // let the answer land before the stale view

        val x2 = task("X").toBuilder().setTitle("X2").build()
        stream.send(view(9, entry(task("P"), subs = listOf(task("S", parent = "P"))), entry(x2)))
        val stale = vm.await("the stale view rendered") { s -> s.rows.any { it.title == "X2" } }
        assertEquals("a stale view undid the collapse", listOf("P", "X"), stale.ids())

        stream.send(view(10, entry(task("P", collapsed = true), subs = listOf(task("S", parent = "P"))), entry(task("X"))))
        vm.await("the view that includes the write") { s -> s.ids() == listOf("P", "X") && s.rows.any { it.title == "X" } }

        stream.send(view(11, entry(task("P", collapsed = false), subs = listOf(task("S", parent = "P"))), entry(task("X"))))
        vm.await("expanded elsewhere after the override cleared") { it.ids() == listOf("P", "S", "X") }
    }

    // AC-14: R1 (in 30 min) is soon, R2 (just over an hour) isn't, R3 (tomorrow) shows its day and
    // time and isn't soon, R0 (already past) isn't soon; when the clock crosses the minute after
    // which R2 is within the hour, R2 turns soon within a minute without any new view.
    @Test
    fun ac14_theReminderAccentFollowsTheClock() = runBlocking<Unit> {
        val start = Instant.parse("2026-12-01T10:00:59.800Z")
        val clock = MovableClock(start)
        val core = FakeCore()
        val vm = vm(core, clock)
        record(vm)
        core.stream(1).send(
            view(
                1,
                entry(task("R1", remindAt = Instant.parse("2026-12-01T10:30:00Z"))),
                entry(task("R2", remindAt = Instant.parse("2026-12-01T11:01:00Z"))),
                entry(task("R3", remindAt = Instant.parse("2026-12-02T09:00:00Z"))),
                entry(task("R0", remindAt = Instant.parse("2026-12-01T09:00:00Z"))),
            ),
        )
        val s = vm.await("the reminders") { it.rows.size == 4 }
        val r = s.rows.associateBy { it.id }
        assertEquals("R1 soon", true, r.getValue("R1").reminder?.soon)
        assertEquals("R2 soon", false, r.getValue("R2").reminder?.soon)
        assertEquals("R3 soon", false, r.getValue("R3").reminder?.soon)
        assertEquals("R0 (past) soon", false, r.getValue("R0").reminder?.soon)
        val r3 = r.getValue("R3").reminder?.label.orEmpty()
        assertTrue("R3's label \"$r3\" lacks its day and time (Wed 09:00)", r3.contains("Wed") && r3.contains("09:00"))
        assertEquals("R1's label", "10:30", r.getValue("R1").reminder?.label)

        clock.now = Instant.parse("2026-12-01T10:01:00.300Z")
        vm.await("R2 soon after the minute turns", timeoutMs = 65_000) { st ->
            st.rows.first { it.id == "R2" }.reminder?.soon == true
        }
        assertEquals("only one stream (no resubscribe drove it)", 1, core.streams.size)
    }

    // AC-16: when the Today stream ends, then fails, the screen keeps its last rows (never an
    // error, never back to Starting), resubscribes with a bounded backoff (500 ms, then 1 s), and
    // shows the core's current state; a message resets the backoff.
    @Test
    fun ac16_theStreamRecoversWithoutAnError() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, fixed)
        val seen = record(vm)
        val first = core.stream(1)
        first.send(view(1, entry(task("A"))))
        vm.await("the first view") { it.ids() == listOf("A") }
        val endedAt = System.nanoTime()
        first.end()

        core.stream(2).fail()
        val third = core.stream(3)
        val gapMs = (third.openedAt - endedAt) / 1_000_000
        assertTrue("the third stream opened $gapMs ms after the first ended, want ≥ 1400 (500 ms + 1 s backoff)", gapMs >= 1_400)
        assertTrue("the third stream opened $gapMs ms after the first ended, want a bounded backoff (< 5 s)", gapMs < 5_000)
        third.send(view(3, entry(task("A")), entry(task("B"))))
        vm.await("the core's current state") { it.ids() == listOf("A", "B") }

        val afterFirst = seen.dropWhile { !(it is TodayUiState.Ready && it.ids() == listOf("A")) }
        for (s in afterFirst) {
            if (s !is TodayUiState.Ready || !s.ids().contains("A")) fail("while the stream was down the screen showed $s, want the last rows")
        }

        val endedAgain = System.nanoTime()
        third.end()
        val fourth = core.stream(4)
        val resetMs = (fourth.openedAt - endedAgain) / 1_000_000
        assertTrue("after a message the backoff restarts at 500 ms; the next stream opened after $resetMs ms", resetMs < 1_500)
    }

    // AC-19: when the core's view moves to the next day (midnight while visible), the state shows
    // the new day and the task as carried over; after the screen stops collecting for longer than
    // the subscription grace (background), collecting again opens a new stream whose view is shown.
    @Test
    fun ac19_aNewDayReRenders() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, fixed)
        val starting = withTimeout(5_000) { vm.state.first() }
        if (starting is TodayUiState.Starting) assertEquals("Starting's date", dec1, starting.day)

        val collector = scope.launch { vm.state.collect {} }
        val stream = core.stream(1)
        stream.send(view(1, entry(task("T"))))
        val before = vm.await("today") { it.ids() == listOf("T") }
        assertEquals(dec1, before.day)
        assertFalse(before.rows.single().carriedOver)

        val dec2 = dec1.plusDays(1)
        stream.send(view(2, entry(task("T"), carried = true), day = dec2))
        val after = vm.await("the next day") { it.day == dec2 }
        assertTrue("T isn't carried over on the next day", after.rows.single { it.id == "T" }.carriedOver)

        collector.cancel()
        Thread.sleep(5_600)
        val dec3 = dec2.plusDays(1)
        collectors += scope.launch { vm.state.collect {} }
        core.stream(2).send(view(3, entry(task("T"), carried = true), day = dec3))
        vm.await("the day after resubscribing") { it.day == dec3 }
    }
}

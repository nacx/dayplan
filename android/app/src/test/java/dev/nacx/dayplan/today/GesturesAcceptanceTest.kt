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
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.Transport
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.NestTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.NestTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityResponse
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.UndoResponse
import dev.nacx.dayplan.proto.dayplan.v1.UnnestTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UnnestTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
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
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File
import java.nio.ByteBuffer
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import java.util.Collections
import java.util.Locale
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicLong

/**
 * Acceptance tests of Android gestures (README: test/acceptance/android-gestures) on the JVM.
 *
 * - The view model's public API (go, goToday, onForeground, add, drop, nest, unnest, toggleDone,
 *   tapCheck, setStatus) on the main dispatcher as the screen calls it, over the real generated
 *   client and a fake core ([DayCore]) that answers WatchDay with the view of the day each stream
 *   asks for, records every unary call and answers it at a fresh revision (or holds it behind a
 *   gate, or fails it). "At once" means before the core answers or before a view confirms.
 * - The row reading of a drag and of the TalkBack moves (snapTargetAt since android-polish, dragDrop, mayNest,
 *   rowMoves): the finger's place over the still list read into the Drop the phone sends; where the
 *   drop lands is the core's (Go acceptance tests in the same folder).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class GesturesAcceptanceTest {
    private val main = Executors.newSingleThreadExecutor { r -> Thread(r, MAIN_THREAD) }.asCoroutineDispatcher()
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

    /** One unary call the fake core received; [revision] is its answer's, once answered OK. */
    private class Call(val method: String, val body: ByteArray) {
        @Volatile var revision: Long = 0
        @Volatile var answered = false
    }

    /**
     * The fake core. Each WatchDay stream records the day it asks for ([Stream.day], null: the
     * request names no day) and gets [views]' view of that day (null: [TODAY]) as soon as it opens,
     * then every view [publish]ed for that day. Every unary call is recorded in arrival order and
     * answered OK at a fresh revision (from 101), unless [fail] returns an error for it; while
     * [gate] is set, every call waits for it before answering (a slow core).
     */
    private class DayCore : Transport {
        inner class Stream(val day: LocalDate?, private val listener: TransportListener) {
            private val headersSent = CountDownLatch(1)

            @Volatile var cancelled = false

            fun open() {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
                views[day ?: TODAY]?.let { send(it) }
            }

            fun send(view: WatchDayResponse) {
                headersSent.await(5, TimeUnit.SECONDS)
                if (!cancelled) listener.onData(envelope(view))
            }
        }

        val streams: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val views = ConcurrentHashMap<LocalDate, WatchDayResponse>()
        val calls = CopyOnWriteArrayList<Call>()
        private val revisions = AtomicLong(100)

        @Volatile var gate: CountDownLatch? = null
        @Volatile var fail: (Call) -> TransportResponse? = { null }

        override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
            val call = Call(path.substringAfterLast('/'), body)
            calls += call
            gate?.await(10, TimeUnit.SECONDS)
            return (fail(call) ?: ok(call)).also { call.answered = true }
        }

        override fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle {
            if (!path.endsWith("/WatchDay")) return StreamHandle {}
            val req = WatchDayRequest.parseFrom(unwrap(body))
            val s = Stream(if (req.hasDay()) req.day.local() else null, listener)
            streams += s
            Thread { s.open() }.start()
            return StreamHandle { s.cancelled = true }
        }

        /** Makes [view] the current view of its day and sends it on every open stream of that day. */
        fun publish(view: WatchDayResponse) {
            val day = view.day.local()
            views[day] = view
            synchronized(streams) { streams.toList() }.filter { !it.cancelled && (it.day ?: TODAY) == day }.forEach { it.send(view) }
        }

        private fun ok(call: Call): TransportResponse {
            val r = revisions.incrementAndGet()
            call.revision = r
            val bytes = when (call.method) {
                "AddTask" -> {
                    val req = AddTaskRequest.parseFrom(call.body)
                    AddTaskResponse.newBuilder().setRevision(r)
                        .setTask(Task.newBuilder().setId(req.taskId).setTitle(req.title).setDay(req.day)).build().toByteArray()
                }
                "StartTask" -> StartTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "CompleteTask" -> CompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "UncompleteTask" -> UncompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetPhase" -> SetPhaseResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetPriority" -> SetPriorityResponse.newBuilder().setRevision(r).build().toByteArray()
                "DeleteTask" -> DeleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "Undo" -> UndoResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetCollapsed" -> SetCollapsedResponse.newBuilder().setRevision(r).build().toByteArray()
                "DropTask" -> DropTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "NestTask" -> NestTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "UnnestTask" -> UnnestTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                else -> return error(501, "unimplemented", "not faked: ${call.method}")
            }
            return TransportResponse(200, "Content-Type: application/proto\n", bytes)
        }

        /** Waits until [n] WatchDay streams opened and returns the [n]th (1-based). */
        fun stream(n: Int, timeoutMs: Long = 10_000): Stream {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (streams.size < n) {
                if (System.currentTimeMillis() > deadline) fail("WatchDay stream $n never opened (${streams.size} opened)")
                Thread.sleep(5)
            }
            return streams[n - 1]
        }

        /** The day of the newest open WatchDay stream (null: no day asked), failing when none is open. */
        fun watching(): LocalDate? =
            synchronized(streams) { streams.lastOrNull { !it.cancelled } }?.day
                ?: if (streams.any { !it.cancelled }) null else fail("no WatchDay stream open").let { null }

        /** Waits until [n] calls named [method] arrived (and, with [answered], were answered) and returns them. */
        fun await(method: String, n: Int = 1, answered: Boolean = true, timeoutMs: Long = 10_000): List<Call> {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (true) {
                val got = calls.filter { it.method == method && (!answered || it.answered) }
                if (got.size >= n) return got
                if (System.currentTimeMillis() > deadline) fail("$n $method call(s) never ${if (answered) "answered" else "arrived"}; calls ${methods()}")
                Thread.sleep(5)
            }
        }

        /** The methods called, in order. */
        fun methods(): List<String> = calls.map { it.method }

        companion object {
            fun error(status: Int, code: String, message: String) = TransportResponse(
                status,
                "Content-Type: application/json\n",
                """{"code":"$code","message":"$message"}""".toByteArray(),
            )

            fun failedPrecondition() = error(400, "failed_precondition", "the drop no longer fits the list")

            fun notFound() = error(404, "not_found", "task not found")

            /** A stream request's message: the body without its Connect envelope, when it has one. */
            fun unwrap(body: ByteArray): ByteArray =
                if (body.size >= 5 && body[0].toInt() == 0 && ByteBuffer.wrap(body, 1, 4).int == body.size - 5) body.copyOfRange(5, body.size) else body
        }
    }

    /** The task a call targets, for the calls that name one. */
    private fun Call.taskId(): String = when (method) {
        "StartTask" -> StartTaskRequest.parseFrom(body).taskId
        "CompleteTask" -> CompleteTaskRequest.parseFrom(body).taskId
        "UncompleteTask" -> UncompleteTaskRequest.parseFrom(body).taskId
        "SetPhase" -> SetPhaseRequest.parseFrom(body).taskId
        "SetPriority" -> SetPriorityRequest.parseFrom(body).taskId
        "DeleteTask" -> DeleteTaskRequest.parseFrom(body).taskId
        "SetCollapsed" -> SetCollapsedRequest.parseFrom(body).taskId
        "DropTask" -> DropTaskRequest.parseFrom(body).taskId
        "NestTask" -> NestTaskRequest.parseFrom(body).taskId
        "UnnestTask" -> UnnestTaskRequest.parseFrom(body).taskId
        "AddTask" -> AddTaskRequest.parseFrom(body).taskId
        else -> ""
    }

    private fun holder(core: DayCore) =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core, FakeHandle()) }
            .also { it.ensureOpen() }

    private fun vm(core: DayCore, prefs: FakePrefs = FakePrefs()) =
        TodayViewModel(holder(core), prefs, fixed).also { vms += it }

    /** Records every state the view model publishes, while subscribed (keeps the state hot). */
    private fun record(vm: TodayViewModel): MutableList<TodayUiState> {
        val seen = Collections.synchronizedList(mutableListOf<TodayUiState>())
        collectors += scope.launch { vm.state.collect { seen += it } }
        return seen
    }

    /** Runs [block] on the main dispatcher, where the screen calls the intents. */
    private suspend fun <T> onMain(block: () -> T): T = withContext(Dispatchers.Main) { block() }

    private suspend fun TodayViewModel.await(what: String, timeoutMs: Long = 10_000, ok: (TodayUiState.Ready) -> Boolean): TodayUiState.Ready =
        try {
            withTimeout(timeoutMs) { state.first { it is TodayUiState.Ready && ok(it) } } as TodayUiState.Ready
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the state is ${state.value}", e)
        }

    /** The current state, which must be Ready. */
    private fun TodayViewModel.ready(): TodayUiState.Ready =
        state.value as? TodayUiState.Ready ?: throw AssertionError("the state isn't Ready: ${state.value}")

    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)
    private val dec1 = TODAY
    private val nov30 = TODAY.minusDays(1)
    private val dec2 = TODAY.plusDays(1)

    private fun date(d: LocalDate) =
        com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

    private fun task(
        id: String,
        day: LocalDate = dec1,
        phase: Phase = Phase.PHASE_TODO,
        parent: String = "",
        reopen: Phase = Phase.PHASE_UNSPECIFIED,
    ) = Task.newBuilder().setId(id).setTitle(id).setPhase(phase).setParentId(parent).setReopenPhase(reopen).setDay(date(day)).build()

    private fun entry(t: Task, carried: Boolean = false, subs: List<Task> = emptyList()) =
        DayTask.newBuilder().setTask(t).setCarriedOver(carried)
            .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).setCarriedOver(carried).build() }).build()

    private fun view(day: LocalDate, revision: Long, vararg entries: DayTask) =
        WatchDayResponse.newBuilder().setDay(date(day)).setRevision(revision).addAllTasks(entries.toList())
            .setCounts(DayCounts.newBuilder().setOpen(entries.size)).build()

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    private fun TodayUiState.Ready.row(id: String): RowUi? = rows.firstOrNull { it.id == id }

    private fun TodayUiState.Ready.status(id: String): Status? = row(id)?.status

    /** Starts [vm] on [core]'s views and waits until it shows today's rows [ids]. */
    private suspend fun start(core: DayCore, vm: TodayViewModel, vararg ids: String): MutableList<TodayUiState> {
        val seen = record(vm)
        vm.await("today's first view") { it.day == dec1 && it.ids() == ids.toList() }
        return seen
    }

    /** A drop with a normalized parent (null for the top level, as "" and null both mean). */
    private fun Drop?.n(): Drop? = this?.copy(parent = parent?.takeIf { it.isNotEmpty() })

    // ---- Day header and navigation ----

    // AC-1: the screen opens on today: the state is for today (not away) and the header's label
    // reads "Today"; the day view is asked with no day (it follows midnight).
    @Test
    fun ac1_theScreenOpensOnToday() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")))
        val vm = vm(core)
        start(core, vm, "A")
        val s = vm.ready()
        assertEquals("the day shown", dec1, s.day)
        assertEquals("today", dec1, s.today)
        assertFalse("away from today on open", s.away)
        assertNull("the first day view asks for a day (it wouldn't follow midnight)", core.stream(1).day)
        assertEquals("the header label on today", "Today", dayLabel(dec1, dec1, Locale.UK))
    }

    // AC-1/AC-2: the header's label names the day: "Today", "Yesterday", "Tomorrow", otherwise the
    // locale's short weekday and date ("Tue 22 Dec" in the UK). A fixed day reads by the current
    // today: after midnight, tomorrow's date reads "Today" (spec edge case).
    @Test
    fun ac2_theHeaderLabelNamesTheDay() {
        assertEquals("Today", dayLabel(dec1, dec1, Locale.UK))
        assertEquals("Tomorrow", dayLabel(dec2, dec1, Locale.UK))
        assertEquals("Yesterday", dayLabel(nov30, dec1, Locale.UK))
        assertEquals("another day, en-GB", "Tue 22 Dec", dayLabel(LocalDate.of(2026, 12, 22), dec1, Locale.UK))
        assertEquals("tomorrow's date after midnight", "Today", dayLabel(dec2, dec2, Locale.UK))
        assertEquals("today's date after midnight", "Yesterday", dayLabel(dec1, dec2, Locale.UK))
    }

    // AC-2: Next day shows tomorrow's view (asked for tomorrow) with only its rows, never today's
    // rows under tomorrow's date; Previous day twice shows yesterday's view (its planned tasks and
    // the ones completed yesterday), away from today.
    @Test
    fun ac2_nextAndPreviousDayShowThoseDays() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("X", nov30), carried = true), entry(task("A")))
        core.views[dec2] = view(dec2, 5, entry(task("T", dec2)))
        core.views[nov30] = view(nov30, 5, entry(task("DoneY", LocalDate.of(2026, 11, 28), Phase.PHASE_DONE)), entry(task("X", nov30)), entry(task("Y", nov30)))
        val vm = vm(core, FakePrefs(showCompleted = true))
        val seen = start(core, vm, "X", "A")

        onMain { vm.go(1) }
        val tomorrow = vm.await("tomorrow shown") { it.day == dec2 }
        vm.await("tomorrow's rows") { it.day == dec2 && it.ids() == listOf("T") }
        assertTrue("tomorrow isn't away from today", tomorrow.away)
        assertEquals("the day the newest view asks for", dec2, core.watching())
        val stale = synchronized(seen) { seen.toList() }.filterIsInstance<TodayUiState.Ready>()
            .filter { it.day == dec2 && it.ids().any { id -> id in setOf("X", "A") } }
        assertTrue("today's rows shown under tomorrow's date: $stale", stale.isEmpty())

        onMain { vm.go(-1) }
        vm.await("back on today") { it.day == dec1 && it.ids() == listOf("X", "A") }
        onMain { vm.go(-1) }
        val yesterday = vm.await("yesterday's rows") { it.day == nov30 && it.ids() == listOf("DoneY", "X", "Y") }
        assertTrue("yesterday isn't away from today", yesterday.away)
        assertEquals("the day the newest view asks for", nov30, core.watching())
        assertFalse("X is carried over on its own day", yesterday.row("X")!!.carriedOver)
    }

    // AC-3: from a day 3 days ahead, Today shows today's view (with the carried-over task), not
    // away; today's view is asked with no day again (it follows midnight).
    @Test
    fun ac3_todayReturnsFromAnotherDay() = runBlocking<Unit> {
        val core = DayCore()
        val dec4 = dec1.plusDays(3)
        core.views[dec1] = view(dec1, 5, entry(task("X", nov30), carried = true), entry(task("A")))
        core.views[dec4] = view(dec4, 5, entry(task("F", dec4)))
        val vm = vm(core)
        start(core, vm, "X", "A")

        onMain { vm.go(3) }
        assertTrue("3 days ahead isn't away", vm.await("3 days ahead") { it.day == dec4 && it.ids() == listOf("F") }.away)
        onMain { vm.goToday() }
        val today = vm.await("today again") { it.day == dec1 && it.ids() == listOf("X", "A") }
        assertFalse("today is away", today.away)
        assertTrue("X isn't shown carried over", today.row("X")!!.carriedOver)
        assertNull("today's view asks for a day (it wouldn't follow midnight)", core.watching())
    }

    // AC-7: tomorrow's view is live: a view the core sends for tomorrow (another client's add,
    // synced) shows without any user action.
    @Test
    fun ac7_anotherDayIsLive() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")))
        core.views[dec2] = view(dec2, 5, entry(task("T", dec2)))
        val vm = vm(core)
        start(core, vm, "A")
        onMain { vm.go(1) }
        vm.await("tomorrow's rows") { it.day == dec2 && it.ids() == listOf("T") }

        core.publish(view(dec2, 6, entry(task("T", dec2)), entry(task("FromMac", dec2))))
        vm.await("the synced task on tomorrow", 2_000) { it.day == dec2 && it.ids() == listOf("T", "FromMac") }
    }

    // AC-8: on tomorrow, a title from the New task bar shows at once at the end of tomorrow's rows
    // and the core gets AddTask for tomorrow; a check tap and a status from the sheet on a tomorrow
    // task are sent (StartTask, CompleteTask).
    @Test
    fun ac8_anotherDayIsEditable() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")))
        core.views[dec2] = view(dec2, 5, entry(task("T1", dec2)), entry(task("T2", dec2)))
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(core, vm, "A")
        onMain { vm.go(1) }
        vm.await("tomorrow's rows") { it.day == dec2 && it.ids() == listOf("T1", "T2") }

        core.gate = CountDownLatch(1)
        assertTrue("add refused a title", onMain { vm.add("Buy milk") })
        val shown = vm.await("the new row at once on tomorrow", 2_000) { it.day == dec2 && it.rows.size == 3 }
        assertEquals("the new row's title (last)", "Buy milk", shown.rows.last().title)
        core.gate!!.countDown()
        val add = AddTaskRequest.parseFrom(core.await("AddTask").single().body)
        assertEquals("the day the task is added to", date(dec2), add.day)
        assertEquals("the requested position (none: the end of the day)", "", add.afterTaskId)

        onMain { vm.tapCheck("T1") }
        vm.await("T1 in progress at once") { it.status("T1") == Status.DOING }
        assertEquals("the check tap's call", "T1", core.await("StartTask").single().taskId())
        onMain { vm.setStatus("T2", Status.DONE) }
        vm.await("T2 done at once") { it.status("T2") == Status.DONE }
        assertEquals("the sheet's Done call", "T2", core.await("CompleteTask").single().taskId())
    }

    // AC-8 (edge): a task added on tomorrow and not yet confirmed never shows on today.
    @Test
    fun ac8_aPendingAddStaysOnItsDay() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")))
        core.views[dec2] = view(dec2, 5, entry(task("T", dec2)))
        val vm = vm(core)
        val seen = start(core, vm, "A")
        onMain { vm.go(1) }
        vm.await("tomorrow's rows") { it.day == dec2 && it.ids() == listOf("T") }

        core.gate = CountDownLatch(1)
        assertTrue("add refused a title", onMain { vm.add("Buy milk") })
        vm.await("the new row at once on tomorrow", 2_000) { it.day == dec2 && it.rows.size == 2 }
        onMain { vm.goToday() }
        vm.await("today again") { it.day == dec1 }
        Thread.sleep(300)
        val leaked = synchronized(seen) { seen.toList() }.filterIsInstance<TodayUiState.Ready>()
            .filter { it.day == dec1 && it.rows.any { r -> r.title == "Buy milk" } }
        assertTrue("tomorrow's new task shown on today: $leaked", leaked.isEmpty())
        core.gate!!.countDown()
    }

    // AC-9: with yesterday shown, the app's return to the foreground shows today.
    @Test
    fun ac9_theForegroundShowsToday() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")))
        core.views[nov30] = view(nov30, 5, entry(task("Y", nov30)))
        val vm = vm(core)
        start(core, vm, "A")
        onMain { vm.go(-1) }
        vm.await("yesterday shown") { it.day == nov30 && it.ids() == listOf("Y") }

        // A start without a real stop first (a rotation, back from Sync) keeps the day (review r1 PRAC-1).
        onMain { vm.onForeground() }
        kotlinx.coroutines.delay(300)
        assertTrue("a replayed start left yesterday", (vm.state.value as? TodayUiState.Ready)?.day == nov30)

        // The app went to the background (onStop, not a configuration change) and came back.
        onMain { vm.onStopped(); vm.onForeground() }
        val today = vm.await("today after the foreground") { it.day == dec1 && it.ids() == listOf("A") }
        assertFalse("away after the foreground", today.away)
    }

    // ---- Drops through the view model ----

    // AC-11: C dropped between A and B reads A, C, B at once (before the core answers); the core
    // gets DropTask(C, today, above A, below B, top level); the confirming view keeps A, C, B.
    @Test
    fun ac11_aDropShowsAtOnceAndReachesTheCore() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")), entry(task("B")), entry(task("C")))
        val vm = vm(core)
        start(core, vm, "A", "B", "C")

        core.gate = CountDownLatch(1)
        onMain { vm.drop("C", Drop(above = "A", below = "B", parent = "")) }
        vm.await("A, C, B at once, before the core answers", 1_000) { it.ids() == listOf("A", "C", "B") }
        core.gate!!.countDown()
        val call = core.await("DropTask").single()
        DropTaskRequest.parseFrom(call.body).let {
            assertEquals("C", it.taskId)
            assertEquals("the drop's day", date(dec1), it.day)
            assertEquals("above", "A", it.aboveTaskId)
            assertEquals("below", "B", it.belowTaskId)
            assertEquals("parent (top level)", "", it.parentTaskId)
            assertTrue("no client ID", it.clientId.isNotEmpty())
        }
        core.publish(view(dec1, call.revision, entry(task("A")), entry(task("C")), entry(task("B"))))
        vm.await("the confirming view") { it.ids() == listOf("A", "C", "B") }
        Thread.sleep(300)
        assertEquals("the rows after the confirming view", listOf("A", "C", "B"), vm.ready().ids())
        assertNull("a notice after a landed drop", vm.ready().notice)
    }

    // AC-16: parent A (subtasks A1, A2) dropped after B shows as one block at once: B, A, A1, A2.
    @Test
    fun ac16_aParentDropShowsAsABlockAtOnce() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A"), subs = listOf(task("A1", parent = "A"), task("A2", parent = "A"))), entry(task("B")))
        val vm = vm(core)
        start(core, vm, "A", "A1", "A2", "B")

        core.gate = CountDownLatch(1)
        onMain { vm.drop("A", Drop(above = "B", parent = "")) }
        vm.await("B, A, A1, A2 at once", 1_000) { it.ids() == listOf("B", "A", "A1", "A2") }
        core.gate!!.countDown()
        assertEquals("the task dropped", "A", core.await("DropTask").single().taskId())
    }

    // AC-17: carried-over X dropped between today's A and B shows at once as A, X, B, no longer
    // carried over.
    @Test
    fun ac17_aCarriedTaskDroppedAmongTodaysShowsAdoptedAtOnce() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("X", nov30), carried = true), entry(task("A")), entry(task("B")))
        val vm = vm(core)
        start(core, vm, "X", "A", "B")

        core.gate = CountDownLatch(1)
        onMain { vm.drop("X", Drop(above = "A", below = "B", parent = "")) }
        val shown = vm.await("A, X, B at once", 1_000) { it.ids() == listOf("A", "X", "B") }
        assertFalse("X still shown carried over", shown.row("X")!!.carriedOver)
        core.gate!!.countDown()
    }

    // AC-21: a drop the core refuses (the list changed by a sync meanwhile) ends on the core's
    // order, with the quiet notice "Couldn't move the task — the list changed"; nothing is retried.
    @Test
    fun ac21_aRefusedDropShowsTheCoresOrderAndANotice() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")), entry(task("B")), entry(task("C")))
        val vm = vm(core)
        start(core, vm, "A", "B", "C")

        core.gate = CountDownLatch(1)
        onMain { vm.drop("C", Drop(above = "A", below = "B", parent = "")) }
        core.await("DropTask", answered = false)
        core.publish(view(dec1, 6, entry(task("B")), entry(task("A")), entry(task("C"))))
        core.fail = { if (it.method == "DropTask") DayCore.failedPrecondition() else null }
        core.gate!!.countDown()
        val after = vm.await("the core's order with the notice") { it.ids() == listOf("B", "A", "C") && it.notice == Notice.MoveRefused }
        assertEquals("the rows", listOf("B", "A", "C"), after.ids())
        Thread.sleep(300)
        assertEquals("calls after the refusal", listOf("DropTask"), core.methods())
    }

    // AC-21 (edge): the dragged task deleted by a sync before the drop lands: NOT_FOUND ends it
    // silently (no notice) on the core's view.
    @Test
    fun ac21_aDropOfATaskDeletedBySyncEndsSilently() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")), entry(task("B")), entry(task("C")))
        val vm = vm(core)
        start(core, vm, "A", "B", "C")

        core.gate = CountDownLatch(1)
        onMain { vm.drop("C", Drop(above = "A", below = "B", parent = "")) }
        core.await("DropTask", answered = false)
        core.publish(view(dec1, 6, entry(task("A")), entry(task("B"))))
        core.fail = { if (it.method == "DropTask") DayCore.notFound() else null }
        core.gate!!.countDown()
        vm.await("the core's view without C") { it.ids() == listOf("A", "B") }
        core.await("DropTask")
        Thread.sleep(300)
        assertNull("a notice for a task deleted elsewhere", vm.ready().notice)
    }

    // AC-27: TalkBack's Make subtask of the task above sends NestTask and shows the task under its
    // new parent at once; Move out of parent sends UnnestTask and shows it top-level right after
    // its parent's block at once.
    @Test
    fun ac27_talkBackNestAndUnnestReachTheCore() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("A")), entry(task("B"), subs = listOf(task("B1", parent = "B"))), entry(task("C")))
        val vm = vm(core)
        start(core, vm, "A", "B", "B1", "C")

        core.gate = CountDownLatch(1)
        onMain { vm.nest("C", "B") }
        val nested = vm.await("C under B at once", 1_000) { it.ids() == listOf("A", "B", "B1", "C") && it.row("C")?.parentId == "B" }
        assertEquals("C's depth", 1, nested.row("C")!!.depth)
        core.gate!!.countDown()
        NestTaskRequest.parseFrom(core.await("NestTask").single().body).let {
            assertEquals("C", it.taskId)
            assertEquals("B", it.parentTaskId)
        }
        val r1 = core.await("NestTask").single().revision
        core.publish(view(dec1, r1, entry(task("A")), entry(task("B"), subs = listOf(task("B1", parent = "B"), task("C", parent = "B")))))
        vm.await("the nest confirmed") { it.ids() == listOf("A", "B", "B1", "C") }

        core.gate = CountDownLatch(1)
        onMain { vm.unnest("B1") }
        val out = vm.await("B1 top-level after B's block at once", 1_000) { it.ids() == listOf("A", "B", "C", "B1") && it.row("B1")?.depth == 0 }
        assertNull("B1's parent", out.row("B1")!!.parentId)
        core.gate!!.countDown()
        assertEquals("the unnested task", "B1", UnnestTaskRequest.parseFrom(core.await("UnnestTask").single().body).taskId)
    }

    // ---- Swipe right ----

    // AC-22: a swipe right on an open (To do) task shows it Done at once and completes it
    // (CompleteTask, not the check's Start); with completed hidden it stays in place for the 2 s
    // grace, then leaves.
    @Test
    fun ac22_swipeRightCompletesWithTheGraceThenHides() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("T")), entry(task("U")))
        val vm = vm(core, FakePrefs(showCompleted = false))
        start(core, vm, "T", "U")

        val swiped = System.nanoTime()
        onMain { vm.toggleDone("T") }
        vm.await("T shown done at once", 1_000) { it.status("T") == Status.DONE }
        val call = core.await("CompleteTask").single()
        assertEquals("the task completed", "T", call.taskId())
        core.publish(view(dec1, call.revision, entry(task("T", phase = Phase.PHASE_DONE, reopen = Phase.PHASE_TODO)), entry(task("U"))))
        Thread.sleep((1_000 - (System.nanoTime() - swiped) / 1_000_000).coerceAtLeast(0))
        assertEquals("the rows 1 s after the swipe (T in place)", listOf("T", "U"), vm.ready().ids())
        vm.await("T gone after the grace", 5_000) { it.ids() == listOf("U") }
        val goneMs = (System.nanoTime() - swiped) / 1_000_000
        assertTrue("T left $goneMs ms after the swipe, want about 2 s (1.5..3.5 s)", goneMs in 1_500..3_500)
        assertFalse("the swipe started the task: ${core.methods()}", "StartTask" in core.methods())
    }

    // AC-22: with completed shown, a swipe right on a Done task makes it To do at once (whatever it
    // was before completion) and the core is told To do.
    @Test
    fun ac22_swipeRightOnADoneTaskMakesItToDo() = runBlocking<Unit> {
        val core = DayCore()
        core.views[dec1] = view(dec1, 5, entry(task("D", phase = Phase.PHASE_DONE, reopen = Phase.PHASE_DOING)), entry(task("U")))
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(core, vm, "D", "U")

        onMain { vm.toggleDone("D") }
        vm.await("D shown To do at once", 1_000) { it.status("D") == Status.TODO }
        val set = core.await("SetPhase").last()
        SetPhaseRequest.parseFrom(set.body).let {
            assertEquals("D", it.taskId)
            assertEquals("the phase sent", Phase.PHASE_TODO, it.phase)
        }
        Thread.sleep(2_500)
        assertEquals("D's status after the grace", Status.TODO, vm.ready().status("D"))
    }

    // AC-23: a swipe right on an in-progress parent with open subtasks does what a check tap on it
    // does: the same calls to the core and the same rows at once (the parent Done).
    @Test
    fun ac23_swipeRightOnAParentIsTheCheckTap() = runBlocking<Unit> {
        fun parentView() = view(
            dec1, 5,
            entry(task("A", phase = Phase.PHASE_DOING), subs = listOf(task("A1", parent = "A"), task("A2", phase = Phase.PHASE_DOING, parent = "A"))),
            entry(task("U")),
        )
        val swipe = DayCore().also { it.views[dec1] = parentView() }
        val tap = DayCore().also { it.views[dec1] = parentView() }
        val swipeVm = vm(swipe, FakePrefs(showCompleted = true))
        val tapVm = vm(tap, FakePrefs(showCompleted = true))
        start(swipe, swipeVm, "A", "A1", "A2", "U")
        start(tap, tapVm, "A", "A1", "A2", "U")

        swipe.gate = CountDownLatch(1)
        tap.gate = CountDownLatch(1)
        onMain { swipeVm.toggleDone("A") }
        onMain { tapVm.tapCheck("A") }
        val bySwipe = swipeVm.await("A done at once by the swipe", 1_000) { it.status("A") == Status.DONE }
        val byTap = tapVm.await("A done at once by the tap", 1_000) { it.status("A") == Status.DONE }
        assertEquals("the rows' statuses at once (swipe vs tap)", byTap.rows.map { it.id to it.status }, bySwipe.rows.map { it.id to it.status })
        swipe.gate!!.countDown()
        tap.gate!!.countDown()
        swipe.await("CompleteTask")
        tap.await("CompleteTask")
        Thread.sleep(300)
        assertEquals("the calls (swipe vs tap)", tap.calls.map { it.method to it.taskId() }, swipe.calls.map { it.method to it.taskId() })
    }

    // ---- Row reading of a drag and of the TalkBack moves ----

    private fun r(id: String, day: LocalDate = dec1, parent: String? = null, done: Boolean = false, pinned: Boolean = false) =
        DropRow(id, if (parent == null) 0 else 1, parent, day, done, pinned)

    /** Rows laid out one under the other, [h] px each, from the list's top (subtask rows have no nest zone). */
    private fun spans(vararg ids: String, h: Int = 100) = ids.mapIndexed { i, id -> SnapItem(id, i * h, h, nestZone = !id.matches(Regex(".*\\d"))) }

    private val width = 1000f

    /**
     * Reads the probe at ([x], [y]) over [items] while [id]'s [lifted] block is dragged, as the drag
     * layer does since android-polish (the snap rule, superseding "the row under the finger"): the
     * first candidate dragDrop accepts whose line ends at or above the probe and that moves the task.
     */
    private fun read(visible: List<DropRow>, items: List<SnapItem>, id: String, lifted: Set<String>, x: Float, y: Float): Pair<Drop, DropLine>? {
        val task = visible.first { it.id == id }
        return snapTargetAt(items, lifted, y, x, width).asSequence()
            .filterIsInstance<SnapRead.RowEdge>()
            .mapNotNull { dragDrop(visible, id, it.rowId, it.edge) { p -> mayNest(task, visible.firstOrNull { it.id == p }) } }
            .firstOrNull { (drop, line) ->
                val item = items.first { it.key == line.rowId }
                (if (line.edge == LineEdge.TOP) item.top else item.top + item.size) <= y && !dropInPlace(visible, id, drop)
            }
    }

    // AC-11 (reading superseded by android-polish's snap rule): the probe on the top part of B (left
    // side) while C is lifted reads the gap between A and B: Drop(above A, below B, top level), the
    // line on A's bottom edge (the same place as B's top).
    @Test
    fun ac11_aFingerBetweenTwoRowsReadsTheirGap() {
        val visible = listOf(r("A"), r("B"), r("C"))
        assertEquals("the item above the probe", SnapRead.RowEdge("A", Edge.BOTTOM), snapTargetAt(spans("A", "B", "C"), setOf("C"), 115f, 100f, width).first())
        val read = read(visible, spans("A", "B", "C"), "C", setOf("C"), x = 100f, y = 115f)
        assertNotNull("C over B's top read as nothing", read)
        assertEquals("the drop", Drop(above = "A", below = "B"), read!!.first.n())
        assertEquals("the line", DropLine("A", LineEdge.BOTTOM), read.second)
    }

    // AC-12 (reading superseded by android-polish): the probe on the right part just under A, in B's
    // lifted space, reads a nest: Drop(parent A), shown as A's child.
    @Test
    fun ac12_theRightPartOfARowReadsANest() {
        val visible = listOf(r("A"), r("B"))
        assertEquals("the item above the probe", SnapRead.RowEdge("A", Edge.CHILD), snapTargetAt(spans("A", "B"), setOf("B"), 130f, 800f, width).first())
        val read = read(visible, spans("A", "B"), "B", setOf("B"), x = 800f, y = 130f)
        assertEquals("the drop", Drop(parent = "A"), read?.first.n())
        assertEquals("the line", DropLine("A", LineEdge.CHILD), read?.second)
    }

    // AC-13: the right part of a row never reads a nest the Mac refuses: a task with subtasks, a
    // repeating task (both pinned), or any task over a Done row read as a gap or nothing; a plain
    // task over an open row nests (the control). mayNest says so too.
    @Test
    fun ac13_aRefusedNestReadsAsAGapOrNothing() {
        val visible = listOf(r("A"), r("P", pinned = true), r("P1", parent = "P"), r("R", pinned = true), r("D", done = true), r("X"))
        val items = spans("A", "P", "P1", "R", "D", "X")
        val byId = visible.associateBy { it.id }
        for ((what, id, target) in listOf(Triple("a task with subtasks", "P", "A"), Triple("a repeating task", "R", "A"), Triple("a task over a Done row", "X", "D"))) {
            assertFalse("mayNest: $what", mayNest(byId.getValue(id), byId.getValue(target)))
            val lifted = if (id == "P") setOf("P", "P1") else setOf(id)
            val y = items.first { it.key == target }.let { it.top + it.size + 30f } // just under the target (android-polish)
            val read = read(visible, items, id, lifted, x = 800f, y = y)
            assertTrue("$what over $target's right part reads a nest: $read", read == null || read.first.n()?.parent == null)
        }
        assertTrue("mayNest: a plain task under an open row", mayNest(byId.getValue("X"), byId.getValue("A")))
        assertTrue("mayNest: a subtask under its own parent", mayNest(byId.getValue("P1"), byId.getValue("P")))
        assertEquals("the control: X just under A's right part", Drop(parent = "A"), read(visible, items, "X", setOf("X"), x = 800f, y = 130f)?.first.n())
    }

    // AC-14: subtask A1 lifted over B's top (left side) reads the top-level gap after A's block:
    // Drop(above A, below B, top level).
    @Test
    fun ac14_aSubtaskOverTheNextTopLevelRowReadsATopLevelGap() {
        val visible = listOf(r("A"), r("A1", parent = "A"), r("B"))
        // The probe in B's lower half (android-polish: the upper half is the subtask gap after A's block).
        val read = read(visible, spans("A", "A1", "B"), "A1", setOf("A1"), x = 100f, y = 270f)
        assertEquals("the drop", Drop(above = "A", below = "B"), read?.first.n())
    }

    // AC-15: A3 lifted over A2's top reads the gap between A1 and A2 in A's subtask list.
    @Test
    fun ac15_aSubtaskOverASiblingReadsTheSiblingGap() {
        val visible = listOf(r("A"), r("A1", parent = "A"), r("A2", parent = "A"), r("A3", parent = "A"))
        val read = read(visible, spans("A", "A1", "A2", "A3"), "A3", setOf("A3"), x = 100f, y = 210f)
        assertEquals("the drop", Drop(above = "A1", below = "A2", parent = "A"), read?.first.n())
        assertEquals("the line (android-polish: on A1's bottom, A2's top)", DropLine("A1", LineEdge.BOTTOM), read?.second)
    }

    // AC-16: parent A lifted with its block (A, A1, A2) over B's bottom half reads the end of the
    // list after B; the lifted rows are never targets.
    @Test
    fun ac16_aLiftedBlockOverTheLastRowReadsTheEnd() {
        val visible = listOf(r("A"), r("A1", parent = "A"), r("A2", parent = "A"), r("B"))
        val items = spans("A", "A1", "A2", "B")
        val lifted = setOf("A", "A1", "A2")
        // android-polish: the probe below B (the last gap) reads B's bottom.
        assertEquals("the item above the probe", listOf(SnapRead.RowEdge("B", Edge.BOTTOM)), snapTargetAt(items, lifted, 430f, 100f, width))
        assertEquals("the drop", Drop(above = "B"), read(visible, items, "A", lifted, x = 100f, y = 430f)?.first.n())
        val overOwn = snapTargetAt(items, lifted, 150f, 100f, width)
        assertTrue("a lifted row read as the target: $overOwn", overOwn.none { it is SnapRead.RowEdge && it.rowId in lifted })
    }

    // AC-17: carried-over X (yesterday) lifted over today's B's top reads the gap between A and B;
    // today's A lifted over carried Y2's top reads the gap between Y1 and Y2 (the core lands each).
    @Test
    fun ac17_dropsAcrossTheCarriedBoundaryNameTheirRows() {
        val visible = listOf(r("X", nov30), r("A"), r("B"))
        assertEquals("X over B", Drop(above = "A", below = "B"), read(visible, spans("X", "A", "B"), "X", setOf("X"), x = 100f, y = 215f)?.first.n())
        val carried = listOf(r("Y1", nov30), r("Y2", nov30), r("A"), r("B"))
        assertEquals("A over Y2", Drop(above = "Y1", below = "Y2"), read(carried, spans("Y1", "Y2", "A", "B"), "A", setOf("A"), x = 100f, y = 115f)?.first.n())
    }

    // AC-19: with Done D hidden (not a visible row), B lifted over A's top reads Drop(below A): the
    // core keeps the hidden task's place.
    @Test
    fun ac19_hiddenTasksAreNotRowsOfTheDrop() {
        val visible = listOf(r("A"), r("B"))
        assertEquals("B over A's top", Drop(below = "A"), read(visible, spans("A", "B"), "B", setOf("B"), x = 100f, y = 10f)?.first.n())
    }

    // AC-20: a finger outside the list (above it) reads no target: nothing is sent; the same finger
    // over a row reads one (the control).
    @Test
    fun ac20_outsideTheListReadsNothing() {
        assertTrue("above the list", snapTargetAt(spans("A", "B", "C"), setOf("C"), -40f, 100f, width).isEmpty())
        assertTrue("the control: over B", snapTargetAt(spans("A", "B", "C"), setOf("C"), 150f, 100f, width).isNotEmpty())
    }

    // AC-27: each row's TalkBack moves are offered only when they apply. Over carried X (yesterday),
    // A, parent B (subtask B1), C, Done D and E (today): Move up/down step one visible sibling with
    // the Mac's keyboard rule (a top-level row passes whole blocks; the step into another day's
    // group names only the row crossed into); no Move up for today's first own row (it stays first
    // of its section); Make subtask of the top-level row above when nesting is allowed (not for a
    // parent, nor under a Done row, nor for the first row); Move out of parent only on a subtask.
    @Test
    fun ac27_rowMovesOfferWhatApplies() {
        val visible = listOf(
            r("X", nov30), r("A"), r("B", pinned = true), r("B1", parent = "B"), r("C"), r("D", done = true), r("E"),
        )
        fun moves(id: String) = rowMoves(visible, id, dec1).let { it.copy(up = it.up.n(), down = it.down.n()) }
        assertEquals("X", RowMoves(up = null, down = Drop(below = "A"), nestUnder = null, unnest = false), moves("X"))
        assertEquals("A", RowMoves(up = null, down = Drop(above = "B", below = "C"), nestUnder = "X", unnest = false), moves("A"))
        assertEquals("B (a parent)", RowMoves(up = Drop(above = "X", below = "A"), down = Drop(above = "C", below = "D"), nestUnder = null, unnest = false), moves("B"))
        assertEquals("B1 (the only subtask)", RowMoves(up = null, down = null, nestUnder = null, unnest = true), moves("B1"))
        assertEquals("C", RowMoves(up = Drop(above = "A", below = "B"), down = Drop(above = "D", below = "E"), nestUnder = "B", unnest = false), moves("C"))
        assertEquals("E (last, under a Done row)", RowMoves(up = Drop(above = "C", below = "D"), down = null, nestUnder = null, unnest = false), moves("E"))
        assertEquals("keyboardDrop: a subtask among siblings", Drop(above = "S2", parent = "P"), keyboardDrop(
            listOf(r("P"), r("S1", parent = "P"), r("S2", parent = "P")), "S1", up = false, viewDay = dec1,
        ).n())
    }

    companion object {
        const val MAIN_THREAD = "test-main"

        /** The fixed clock's local date. */
        val TODAY: LocalDate = LocalDate.of(2026, 12, 1)

        private fun com.google.type.Date.local(): LocalDate = LocalDate.of(year, month, day)
    }
}

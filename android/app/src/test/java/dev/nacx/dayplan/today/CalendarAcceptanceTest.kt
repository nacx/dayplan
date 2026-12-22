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
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.NestTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseResponse
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.UnnestTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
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
import java.time.DayOfWeek
import java.time.Instant
import java.time.LocalDate
import java.time.YearMonth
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
 * Acceptance tests of the Android calendar (README: test/acceptance/android-calendar) on the JVM.
 *
 * - The view model's public API (showMode, go, goToday, onForeground, toggleMonth, pageMonth, pick,
 *   dropIn, moveToDay, pickerMonth, add(title, day)) on the main dispatcher as the screen calls it,
 *   over the real generated client and a fake core ([CalendarCore]) that answers WatchDay,
 *   WatchDays and WatchDayCounts with the views of the days each stream asks for, records every
 *   unary call and answers it at a fresh revision (or holds it behind a gate, or fails it). "At
 *   once" means before the core answers.
 * - The calendar's presentation math and labels (Calendar.kt): Monday-first weeks and month grids,
 *   the week's range and the month's name. Where a drop lands is the core's (Go acceptance tests).
 *
 * Today is Tuesday 22 December 2026, as in the spec's ACs.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class CalendarAcceptanceTest {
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
     * The fake core. It holds one view per day ([views]; a day without one is empty) at the
     * current revision. Each stream records what it asks for: a WatchDay its day (null: no day,
     * [TODAY]), a WatchDays or WatchDayCounts its [Stream.from] and [Stream.count]. Each gets the
     * current views of its days as soon as it opens, then again whenever [publish] changes one of
     * them. A WatchDays message's period counts count every top-level task of its days once (or
     * [weekCounts] when set). Unary calls are recorded in arrival order and answered OK at a fresh
     * revision, unless [fail] returns an error for one; while [gate] is set, every call waits for
     * it (a slow core).
     */
    private class CalendarCore : Transport {
        inner class Stream(val kind: String, val from: LocalDate?, val count: Int, private val listener: TransportListener) {
            private val headersSent = CountDownLatch(1)

            @Volatile var cancelled = false

            /** The days the stream shows. */
            val days: List<LocalDate> get() = if (kind == WATCH_DAY) listOf(from ?: TODAY) else (0 until count).map { from!!.plusDays(it.toLong()) }

            fun open() {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
                push()
            }

            fun push() {
                headersSent.await(5, TimeUnit.SECONDS)
                val bytes = synchronized(this@CalendarCore) {
                    when (kind) {
                        WATCH_DAY -> envelope(viewOf(from ?: TODAY))
                        WATCH_DAYS -> envelope(daysOf(from!!, count))
                        else -> envelope(countsOf(from!!, count))
                    }
                }
                if (!cancelled) listener.onData(bytes)
            }
        }

        val streams: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val views = ConcurrentHashMap<LocalDate, WatchDayResponse>()
        val calls = CopyOnWriteArrayList<Call>()
        private val revisions = AtomicLong(100)

        @Volatile var revision: Long = 5

        @Volatile var weekCounts: DayCounts? = null

        @Volatile var gate: CountDownLatch? = null

        @Volatile var fail: (Call) -> TransportResponse? = { null }

        override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
            val call = Call(path.substringAfterLast('/'), body)
            calls += call
            gate?.await(10, TimeUnit.SECONDS)
            return (fail(call) ?: ok(call)).also { call.answered = true }
        }

        override fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle {
            val kind = path.substringAfterLast('/')
            val s = when (kind) {
                WATCH_DAY -> WatchDayRequest.parseFrom(unwrap(body)).let { Stream(kind, if (it.hasDay()) it.day.local() else null, 1, listener) }
                WATCH_DAYS -> WatchDaysRequest.parseFrom(unwrap(body)).let { Stream(kind, it.from.local(), it.count, listener) }
                WATCH_DAY_COUNTS -> WatchDayCountsRequest.parseFrom(unwrap(body)).let { Stream(kind, it.from.local(), it.count, listener) }
                else -> return StreamHandle {}
            }
            streams += s
            Thread { s.open() }.start()
            return StreamHandle { s.cancelled = true }
        }

        /** The view of [day] at the current revision (empty when none is set). */
        fun viewOf(day: LocalDate): WatchDayResponse =
            (views[day] ?: WatchDayResponse.newBuilder().setDay(date(day)).setCounts(DayCounts.getDefaultInstance()).build())
                .toBuilder().setRevision(revision).build()

        fun daysOf(from: LocalDate, count: Int): WatchDaysResponse {
            val days = (0 until count).map { viewOf(from.plusDays(it.toLong())) }
            val once = days.flatMap { it.tasksList }.distinctBy { it.task.id }.map { it.task.phase }
            val counts = weekCounts ?: DayCounts.newBuilder()
                .setOpen(once.count { it != Phase.PHASE_DOING && it != Phase.PHASE_DONE })
                .setInProgress(once.count { it == Phase.PHASE_DOING })
                .setDone(once.count { it == Phase.PHASE_DONE }).build()
            return WatchDaysResponse.newBuilder().setFrom(date(from)).setRevision(revision).addAllDays(days).setCounts(counts).build()
        }

        fun countsOf(from: LocalDate, count: Int): WatchDayCountsResponse =
            WatchDayCountsResponse.newBuilder().setFrom(date(from)).setRevision(revision)
                .addAllCounts((0 until count).map { viewOf(from.plusDays(it.toLong())).counts }).build()

        /** Makes [view] the current view of its day at [rev] and sends the new views on every open stream showing that day. */
        fun publish(view: WatchDayResponse, rev: Long = revision + 1) {
            val day = view.day.local()
            synchronized(this) {
                revision = maxOf(revision, rev)
                views[day] = view
            }
            synchronized(streams) { streams.toList() }.filter { !it.cancelled && day in it.days }.forEach { it.push() }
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
                "DeleteTask" -> DeleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "DropTask" -> DropTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "NestTask" -> NestTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "UnnestTask" -> UnnestTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                else -> return error(501, "unimplemented", "not faked: ${call.method}")
            }
            return TransportResponse(200, "Content-Type: application/proto\n", bytes)
        }

        /** The open (not cancelled) streams of [kind]. */
        fun open(kind: String): List<Stream> = synchronized(streams) { streams.filter { !it.cancelled && it.kind == kind } }

        /** Waits until an open stream of [kind] satisfies [ok] and returns it. */
        fun awaitStream(kind: String, what: String, timeoutMs: Long = 10_000, ok: (Stream) -> Boolean = { true }): Stream {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (true) {
                open(kind).lastOrNull(ok)?.let { return it }
                if (System.currentTimeMillis() > deadline) fail("$what: no open $kind stream does; open: ${describe()}")
                Thread.sleep(5)
            }
        }

        /** Waits until no stream of [kind] is open. */
        fun awaitClosed(kind: String, what: String, timeoutMs: Long = 10_000) {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (open(kind).isNotEmpty()) {
                if (System.currentTimeMillis() > deadline) fail("$what: $kind still open: ${describe()}")
                Thread.sleep(5)
            }
        }

        fun describe(): String = synchronized(streams) { streams.filter { !it.cancelled }.map { "${it.kind}(${it.from}, ${it.count})" } }.toString()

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
            const val WATCH_DAY = "WatchDay"
            const val WATCH_DAYS = "WatchDays"
            const val WATCH_DAY_COUNTS = "WatchDayCounts"

            fun error(status: Int, code: String, message: String) = TransportResponse(
                status,
                "Content-Type: application/json\n",
                """{"code":"$code","message":"$message"}""".toByteArray(),
            )

            fun failedPrecondition() = error(400, "failed_precondition", "the drop no longer fits the list")

            /** A stream request's message: the body without its Connect envelope, when it has one. */
            fun unwrap(body: ByteArray): ByteArray =
                if (body.size >= 5 && body[0].toInt() == 0 && ByteBuffer.wrap(body, 1, 4).int == body.size - 5) body.copyOfRange(5, body.size) else body
        }
    }

    private fun holder(core: CalendarCore) =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core, FakeHandle()) }
            .also { it.ensureOpen() }

    private fun vm(core: CalendarCore, prefs: FakePrefs = FakePrefs()) =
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

    private val fixed = Clock.fixed(Instant.parse("2026-12-22T10:00:00Z"), ZoneOffset.UTC)
    private val mon = LocalDate.of(2026, 12, 21)
    private val tue = TODAY
    private val wed = LocalDate.of(2026, 12, 23)
    private val thu = LocalDate.of(2026, 12, 24)
    private val fri = LocalDate.of(2026, 12, 25)
    private val sun = LocalDate.of(2026, 12, 27)

    private fun task(
        id: String,
        day: LocalDate = tue,
        phase: Phase = Phase.PHASE_TODO,
        parent: String = "",
    ) = Task.newBuilder().setId(id).setTitle(id).setPhase(phase).setParentId(parent).setDay(date(day)).build()

    private fun entry(t: Task, carried: Boolean = false, subs: List<Task> = emptyList()) =
        DayTask.newBuilder().setTask(t).setCarriedOver(carried)
            .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).setCarriedOver(carried).build() }).build()

    /** The view of [day] listing [entries], with counts by phase as the core counts them. */
    private fun view(day: LocalDate, vararg entries: DayTask): WatchDayResponse {
        val phases = entries.map { it.task.phase }
        return WatchDayResponse.newBuilder().setDay(date(day)).addAllTasks(entries.toList())
            .setCounts(
                DayCounts.newBuilder()
                    .setOpen(phases.count { it != Phase.PHASE_DOING && it != Phase.PHASE_DONE })
                    .setInProgress(phases.count { it == Phase.PHASE_DOING })
                    .setDone(phases.count { it == Phase.PHASE_DONE }),
            ).build()
    }

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    /** The Week section of [day], failing when the state has none. */
    private fun TodayUiState.Ready.section(day: LocalDate): DaySection =
        week?.firstOrNull { it.day == day } ?: throw AssertionError("no Week section for $day; mode $mode, week ${week?.map { it.day }}")

    /** The row ids of [day]'s Week section (null when the state has no such section). */
    private fun TodayUiState.Ready.idsOn(day: LocalDate): List<String>? = week?.firstOrNull { it.day == day }?.rows?.map { it.id }

    /** The month grid's cell of [day], failing when it has none. */
    private fun MonthUi.cell(day: LocalDate): MonthCell = cells.firstOrNull { it.day == day } ?: throw AssertionError("no cell for $day in $month")

    /** The Monday-to-Sunday days from [monday]. */
    private fun weekFrom(monday: LocalDate) = (0L..6L).map { monday.plusDays(it) }

    /** Starts [vm] on [core]'s views and waits until it shows today's Day rows [ids]. */
    private suspend fun start(vm: TodayViewModel, vararg ids: String): MutableList<TodayUiState> {
        val seen = record(vm)
        vm.await("today's first view") { it.day == tue && it.ids() == ids.toList() }
        return seen
    }

    /** Starts [vm] and shows Week, waiting until the week of [day] shows. */
    private suspend fun startWeek(vm: TodayViewModel, day: LocalDate = tue): MutableList<TodayUiState> {
        val seen = record(vm)
        vm.await("the first view") { it.day == tue }
        onMain { vm.showMode(ViewMode.WEEK) }
        vm.await("the week shown") { it.mode == ViewMode.WEEK && it.week?.map { s -> s.day } == weekFrom(day.with(DayOfWeek.MONDAY)) }
        return seen
    }

    // ---- Views and switching ----

    // AC-1: from Day on today (Tuesday 22 Dec), Week lists Monday 21 to Sunday 27 Dec in order,
    // each with a heading label; only today's section is marked today. The week is asked once
    // (WatchDays from Monday 21 for 7 days) and Day's stream is closed; the choice is stored; the
    // header names the week's range.
    @Test
    fun ac1_weekShowsTheShownDaysWeek() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val prefs = FakePrefs()
        val vm = vm(core, prefs)
        start(vm, "A")

        onMain { vm.showMode(ViewMode.WEEK) }
        val s = vm.await("Week shown") { it.mode == ViewMode.WEEK && it.week != null }
        val week = s.week!!
        assertEquals("the sections' days", weekFrom(mon), week.map { it.day })
        assertTrue("a section without a heading label: $week", week.all { it.label.isNotBlank() })
        for (sec in week) {
            assertTrue("${sec.day}'s heading doesn't name its date: \"${sec.label}\"", sec.label.contains(sec.day.dayOfMonth.toString()))
        }
        assertEquals("the sections marked today", listOf(tue), week.filter { it.today }.map { it.day })
        assertEquals("the shown day", tue, s.day)
        assertEquals("today's section rows", listOf("A"), s.section(tue).rows.map { it.id })
        val stream = core.awaitStream(CalendarCore.WATCH_DAYS, "the week's stream") { it.from == mon }
        assertEquals("the week's stream days", 7, stream.count)
        core.awaitClosed(CalendarCore.WATCH_DAY, "Day's stream in Week")
        assertEquals("the stored view", ViewMode.WEEK, prefs.storedView.value)
        assertEquals("the header's range", "21 – 27 Dec", weekLabel(mon, Locale.UK))
    }

    // AC-2: each Week section lists exactly the rows Day's view of that date has, in order: Monday's
    // unfinished X under Monday (not carried) and, carried, under today; the task completed on
    // Wednesday under Wednesday (completed shown). Each heading's count is the day's unfinished
    // tasks (open + in progress), and the counts row is the core's period counts (never a sum of
    // the days, which would count X twice).
    @Test
    fun ac2_weekListsEachDayLikeDay() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[mon] = view(mon, entry(task("X", mon)), entry(task("M", mon, Phase.PHASE_DOING)))
        core.views[tue] = view(tue, entry(task("X", mon), carried = true), entry(task("M", mon, Phase.PHASE_DOING), carried = true), entry(task("A")))
        core.views[wed] = view(wed, entry(task("W", wed)), entry(task("Done", wed, Phase.PHASE_DONE)))
        core.views[fri] = view(fri, entry(task("F", fri)))
        core.weekCounts = DayCounts.newBuilder().setOpen(4).setInProgress(1).setDone(1).build()
        val vm = vm(core, FakePrefs(showCompleted = true))
        startWeek(vm)

        val s = vm.await("the week's rows") { it.idsOn(wed) == listOf("W", "Done") }
        assertEquals("Monday", listOf("X", "M"), s.idsOn(mon))
        assertEquals("today", listOf("X", "M", "A"), s.idsOn(tue))
        assertEquals("Friday", listOf("F"), s.idsOn(fri))
        for (d in listOf(thu, sun)) assertEquals("$d (empty)", emptyList<String>(), s.idsOn(d))
        assertFalse("X carried on Monday", s.section(mon).rows.first { it.id == "X" }.carriedOver)
        assertTrue("X not carried on today", s.section(tue).rows.first { it.id == "X" }.carriedOver)
        assertEquals("the completed task's status", Status.DONE, s.section(wed).rows.first { it.id == "Done" }.status)
        assertEquals("Monday's open count (open + in progress)", 2, s.section(mon).open)
        assertEquals("today's open count (open + in progress)", 3, s.section(tue).open)
        assertEquals("Wednesday's open count", 1, s.section(wed).open)
        assertEquals("Thursday's open count", 0, s.section(thu).open)
        assertEquals("the counts row: the week's", Counts(open = 4, inProgress = 1, done = 1), s.counts)
    }

    // AC-3: from Day on 15 Jan 2027, Week shows 11–17 Jan with 15 Jan as the shown day (the screen
    // scrolls to it: device test), and Day again shows 15 Jan.
    @Test
    fun ac3_switchingKeepsTheShownDay() = runBlocking<Unit> {
        val core = CalendarCore()
        val jan15 = LocalDate.of(2027, 1, 15)
        core.views[tue] = view(tue, entry(task("A")))
        core.views[jan15] = view(jan15, entry(task("J", jan15)))
        val vm = vm(core)
        start(vm, "A")
        onMain { vm.go(24) }
        vm.await("15 Jan in Day") { it.day == jan15 && it.ids() == listOf("J") }

        onMain { vm.showMode(ViewMode.WEEK) }
        val week = vm.await("the week of 15 Jan") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == LocalDate.of(2027, 1, 11) }
        assertEquals("the sections", weekFrom(LocalDate.of(2027, 1, 11)), week.week!!.map { it.day })
        assertEquals("the shown day in Week", jan15, week.day)
        assertEquals("15 Jan's rows", listOf("J"), week.idsOn(jan15))
        core.awaitStream(CalendarCore.WATCH_DAYS, "the week of 11 Jan asked") { it.from == LocalDate.of(2027, 1, 11) && it.count == 7 }

        onMain { vm.showMode(ViewMode.DAY) }
        val day = vm.await("Day on 15 Jan again") { it.mode == ViewMode.DAY && it.day == jan15 && it.ids() == listOf("J") }
        assertNull("Week sections in Day", day.week)
        core.awaitStream(CalendarCore.WATCH_DAY, "15 Jan's day view asked") { it.from == jan15 }
        core.awaitClosed(CalendarCore.WATCH_DAYS, "the week's stream in Day")
    }

    // AC-3 (edge: a week across two years): from Day on Friday 1 Jan 2027, Week shows Monday 28 Dec
    // 2026 to Sunday 3 Jan 2027, and its range names both months.
    @Test
    fun ac3_aWeekAcrossTwoYears() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val vm = vm(core)
        start(vm, "A")
        onMain { vm.go(10) }
        vm.await("1 Jan in Day") { it.day == LocalDate.of(2027, 1, 1) }
        onMain { vm.showMode(ViewMode.WEEK) }
        val s = vm.await("the week of 1 Jan") { it.mode == ViewMode.WEEK && it.week != null }
        assertEquals("the sections", weekFrom(LocalDate.of(2026, 12, 28)), s.week!!.map { it.day })
        val label = weekLabel(LocalDate.of(2026, 12, 28), Locale.UK)
        assertTrue("the range \"$label\" doesn't name 28 Dec and 3 Jan", label.contains("28 Dec") && label.contains("3 Jan"))
    }

    // AC-4: in Week on the current week, Next shows the next week (28 Dec – 3 Jan) away from today
    // (the Today control shows); Today shows the current week again, not away.
    @Test
    fun ac4_weekPagingAndToday() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val vm = vm(core)
        startWeek(vm)
        assertFalse("away on the current week", vm.ready().away)

        onMain { vm.go(1) }
        val next = vm.await("the next week") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == LocalDate.of(2026, 12, 28) }
        assertEquals("the next week's sections", weekFrom(LocalDate.of(2026, 12, 28)), next.week!!.map { it.day })
        assertTrue("not away on the next week (no Today control)", next.away)
        assertTrue("today marked on the next week", next.week!!.none { it.today })
        core.awaitStream(CalendarCore.WATCH_DAYS, "the next week asked") { it.from == LocalDate.of(2026, 12, 28) }

        onMain { vm.goToday() }
        val back = vm.await("the current week again") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == mon }
        assertFalse("away after Today", back.away)
        assertEquals("the shown day after Today", tue, back.day)
    }

    // AC-5: Week chosen and a later week shown; the next launch (a new view model on the same
    // stored preferences) opens in Week on the current week.
    @Test
    fun ac5_theViewIsRememberedAcrossLaunches() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val prefs = FakePrefs()
        val first = vm(core, prefs)
        startWeek(first)
        onMain { first.go(2) }
        first.await("two weeks ahead") { it.week?.firstOrNull()?.day == mon.plusWeeks(2) }
        assertEquals("the stored view", ViewMode.WEEK, prefs.storedView.value)
        first.viewModelScope.cancel()

        val again = vm(core, prefs)
        record(again)
        val s = again.await("the next launch in Week on the current week") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == mon }
        assertEquals("the shown day on the next launch", tue, s.day)
        assertFalse("away on the next launch", s.away)
    }

    // AC-5: in Week on a later week with the month grid open, a return to the foreground keeps
    // Week and shows the current week with the grid folded.
    @Test
    fun ac5_theForegroundShowsTheCurrentWeekWithTheGridFolded() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val vm = vm(core)
        startWeek(vm)
        onMain { vm.go(1) }
        vm.await("the next week") { it.week?.firstOrNull()?.day == LocalDate.of(2026, 12, 28) }
        onMain { vm.toggleMonth() }
        vm.await("the grid open") { it.month != null }

        onMain { vm.onStopped(); vm.onForeground() }
        val s = vm.await("the current week after the foreground") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == mon && it.month == null }
        assertEquals("the shown day", tue, s.day)
    }

    // AC-11: Week is live: a view the core sends with another client's task for Thursday (synced)
    // shows it under Thursday without any user action, and Thursday's open count goes up.
    @Test
    fun ac11_weekIsLive() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        core.views[thu] = view(thu, entry(task("T", thu)))
        val vm = vm(core)
        startWeek(vm)
        assertEquals("Thursday's open count before", 1, vm.ready().section(thu).open)

        core.publish(view(thu, entry(task("T", thu)), entry(task("FromMac", thu))))
        val s = vm.await("the synced task under Thursday", 2_000) { it.idsOn(thu) == listOf("T", "FromMac") }
        assertEquals("Thursday's open count after", 2, s.section(thu).open)
    }

    // ---- Edits in Week ----

    // AC-6: in Week, A dropped between C and D in Wednesday's section shows at once (before the core
    // answers) as Wednesday C, A, D and Monday B; the core gets DropTask(A, Wednesday, above C,
    // below D, top level).
    @Test
    fun ac6_aCrossDayDropShowsAtOnceAndReachesTheCore() = runBlocking<Unit> {
        val core = CalendarCore()
        val nextMon = LocalDate.of(2026, 12, 28)
        val nextWed = LocalDate.of(2026, 12, 30)
        core.views[tue] = view(tue)
        core.views[nextMon] = view(nextMon, entry(task("A", nextMon)), entry(task("B", nextMon)))
        core.views[nextWed] = view(nextWed, entry(task("C", nextWed)), entry(task("D", nextWed)))
        val vm = vm(core)
        startWeek(vm)
        onMain { vm.go(1) }
        vm.await("next week's rows") { it.idsOn(nextMon) == listOf("A", "B") && it.idsOn(nextWed) == listOf("C", "D") }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("A", nextWed, Drop(above = "C", below = "D")) }
        vm.await("C, A, D and B at once", 1_000) { it.idsOn(nextWed) == listOf("C", "A", "D") && it.idsOn(nextMon) == listOf("B") }
        core.gate!!.countDown()
        DropTaskRequest.parseFrom(core.await("DropTask").single().body).let {
            assertEquals("A", it.taskId)
            assertEquals("the drop's day", date(nextWed), it.day)
            assertEquals("above", "C", it.aboveTaskId)
            assertEquals("below", "D", it.belowTaskId)
            assertEquals("parent (top level)", "", it.parentTaskId)
        }
    }

    // AC-7: a drop on Thursday's empty area (a Drop naming no row) shows X as Thursday's only row at
    // once and sends DropTask(X, Thursday) with no row and no parent; a drop on Friday's heading
    // shows Friday E, Y at once.
    @Test
    fun ac7_aDropOnAnEmptyDayOrAHeadingLandsAtTheEnd() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[mon] = view(mon, entry(task("X", mon)), entry(task("Y", mon)))
        core.views[tue] = view(tue, entry(task("X", mon), carried = true), entry(task("Y", mon), carried = true))
        core.views[fri] = view(fri, entry(task("E", fri)))
        val vm = vm(core)
        startWeek(vm)
        vm.await("the week's rows") { it.idsOn(mon) == listOf("X", "Y") && it.idsOn(fri) == listOf("E") }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("X", thu, Drop()) }
        vm.await("X alone on Thursday at once", 1_000) { it.idsOn(thu) == listOf("X") && "X" !in it.idsOn(mon).orEmpty() }
        core.gate!!.countDown()
        DropTaskRequest.parseFrom(core.await("DropTask").single().body).let {
            assertEquals("X", it.taskId)
            assertEquals("the drop's day", date(thu), it.day)
            assertEquals("no row above", "", it.aboveTaskId)
            assertEquals("no row below", "", it.belowTaskId)
            assertEquals("no parent", "", it.parentTaskId)
        }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("Y", fri, Drop()) }
        vm.await("E, Y on Friday at once", 1_000) { it.idsOn(fri) == listOf("E", "Y") }
        core.gate!!.countDown()
        assertEquals("the second drop's day", date(fri), DropTaskRequest.parseFrom(core.await("DropTask", 2)[1].body).day)
    }

    // AC-8: A (subtasks A1, A2) dropped on Wednesday's heading shows A, A1, A2 under Wednesday at
    // once; B1 (B's subtask) dropped between T1 and T2 of Thursday shows top-level there at once,
    // and B has no subtasks left.
    @Test
    fun ac8_crossDayDropsCarrySubtasksAndUnnest() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue)
        core.views[mon] = view(mon)
        val a = entry(task("A", fri), subs = listOf(task("A1", fri, parent = "A"), task("A2", fri, parent = "A")))
        val b = entry(task("B", fri), subs = listOf(task("B1", fri, parent = "B")))
        core.views[fri] = view(fri, a, b)
        core.views[thu] = view(thu, entry(task("T1", thu)), entry(task("T2", thu)))
        val vm = vm(core)
        startWeek(vm)
        vm.await("the week's rows") { it.idsOn(fri) == listOf("A", "A1", "A2", "B", "B1") }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("A", wed, Drop()) }
        vm.await("A's block on Wednesday at once", 1_000) { it.idsOn(wed) == listOf("A", "A1", "A2") && it.idsOn(fri) == listOf("B", "B1") }
        core.gate!!.countDown()
        core.await("DropTask")

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("B1", thu, Drop(above = "T1", below = "T2")) }
        val s = vm.await("B1 top-level on Thursday at once", 1_000) { it.idsOn(thu) == listOf("T1", "B1", "T2") }
        val b1 = s.section(thu).rows.first { it.id == "B1" }
        assertEquals("B1's depth", 0, b1.depth)
        assertNull("B1's parent", b1.parentId)
        assertTrue("B still lists B1: ${s.idsOn(fri)}", "B1" !in s.idsOn(fri).orEmpty())
        core.gate!!.countDown()
    }

    // AC-9: carried-over X (Monday's, shown under Monday and today) dropped on Friday shows only
    // under Friday at once, from either copy: not under Monday, not carried into today.
    @Test
    fun ac9_aCarriedTaskDroppedOnAnotherDayLeavesBothCopies() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[mon] = view(mon, entry(task("X", mon)))
        core.views[tue] = view(tue, entry(task("X", mon), carried = true), entry(task("A")))
        core.views[fri] = view(fri, entry(task("F", fri)))
        val vm = vm(core)
        startWeek(vm)
        vm.await("the week's rows") { it.idsOn(tue) == listOf("X", "A") }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("X", fri, Drop(above = "F")) }
        val s = vm.await("X only under Friday at once", 1_000) {
            it.idsOn(fri) == listOf("F", "X") && it.idsOn(mon) == emptyList<String>() && it.idsOn(tue) == listOf("A")
        }
        assertFalse("X carried on Friday", s.section(fri).rows.first { it.id == "X" }.carriedOver)
        core.gate!!.countDown()
    }

    // AC-10: a section's add line adds at the end of that day: the new row shows at once at the end
    // of Thursday's section and the core gets AddTask for Thursday (no position: the end).
    @Test
    fun ac10_aSectionsAddLineAddsToItsDay() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        core.views[thu] = view(thu, entry(task("T", thu)))
        val vm = vm(core)
        startWeek(vm)

        core.gate = CountDownLatch(1)
        assertTrue("add refused a title", onMain { vm.add("Buy milk", thu) })
        val s = vm.await("the new row at once at the end of Thursday", 1_000) { it.section(thu).rows.size == 2 }
        assertEquals("the new row's title (last)", "Buy milk", s.section(thu).rows.last().title)
        assertEquals("today's rows", listOf("A"), s.idsOn(tue))
        core.gate!!.countDown()
        val add = AddTaskRequest.parseFrom(core.await("AddTask").single().body)
        assertEquals("the day the task is added to", date(thu), add.day)
        assertEquals("the requested position (none: the end of the day)", "", add.afterTaskId)
    }

    // AC-12: a cross-day drop the core refuses (the list changed meanwhile) ends on the core's
    // state, with the quiet notice "Couldn't move the task — the list changed"; nothing is retried.
    @Test
    fun ac12_aRefusedCrossDayMoveShowsTheCoresStateAndANotice() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue)
        core.views[mon] = view(mon, entry(task("A", mon)), entry(task("B", mon)))
        core.views[wed] = view(wed, entry(task("C", wed)), entry(task("D", wed)))
        val vm = vm(core)
        startWeek(vm)
        vm.await("the week's rows") { it.idsOn(wed) == listOf("C", "D") }

        core.gate = CountDownLatch(1)
        onMain { vm.dropIn("A", wed, Drop(above = "C", below = "D")) }
        core.await("DropTask", answered = false)
        core.publish(view(wed, entry(task("C", wed))))
        core.publish(view(thu, entry(task("D", thu))))
        core.fail = { if (it.method == "DropTask") CalendarCore.failedPrecondition() else null }
        core.gate!!.countDown()
        val after = vm.await("the core's state with the notice") {
            it.idsOn(mon) == listOf("A", "B") && it.idsOn(wed) == listOf("C") && it.idsOn(thu) == listOf("D") && it.notice == Notice.MoveRefused
        }
        assertEquals("Monday", listOf("A", "B"), after.idsOn(mon))
        delay(300)
        assertEquals("calls after the refusal", listOf("DropTask"), core.methods())
    }

    // ---- Month grid ----

    // AC-13: on Day on today, the date tap unfolds December 2026's grid: Monday-first whole weeks
    // from Monday 30 Nov, the neighbouring months' days marked out of the month, today and the
    // shown day marked; its counts are asked for every cell. A second tap folds it and closes the
    // counts stream. The list (Day's rows) stays.
    @Test
    fun ac13_theDateTapUnfoldsTheMonthGrid() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val vm = vm(core)
        start(vm, "A")

        onMain { vm.toggleMonth() }
        val s = vm.await("the grid unfolded") { it.month != null }
        val grid = s.month!!
        assertEquals("the grid's month", YearMonth.of(2026, 12), grid.month)
        assertEquals("the grid's name", "December 2026", grid.label)
        assertEquals("the grid's days", monthGrid(YearMonth.of(2026, 12)), grid.cells.map { it.day })
        assertEquals("the first cell", LocalDate.of(2026, 11, 30), grid.cells.first().day)
        assertEquals("the cells (whole weeks)", 0, grid.cells.size % 7)
        assertFalse("30 Nov in the month", grid.cell(LocalDate.of(2026, 11, 30)).inMonth)
        assertTrue("1 Dec out of the month", grid.cell(LocalDate.of(2026, 12, 1)).inMonth)
        assertEquals("the cells marked today", listOf(tue), grid.cells.filter { it.today }.map { it.day })
        assertEquals("the cells marked selected (the shown day)", listOf(tue), grid.cells.filter { it.selected }.map { it.day })
        assertEquals("the list below the grid", listOf("A"), s.ids())
        assertEquals("the shown day with the grid open", tue, s.day)
        val counts = core.awaitStream(CalendarCore.WATCH_DAY_COUNTS, "the grid's counts asked")
        assertTrue(
            "the counts stream ${counts.from} + ${counts.count} doesn't cover the cells",
            grid.cells.all { it.day in counts.days },
        )

        onMain { vm.toggleMonth() }
        vm.await("the grid folded") { it.month == null }
        core.awaitClosed(CalendarCore.WATCH_DAY_COUNTS, "the grid's counts after folding")
    }

    // AC-13/AC-15 (edge: the grid rule): every month is Monday-first whole weeks: February 2027 is
    // exactly 4 weeks, February 2028 (leap) 5 weeks ending on 5 March, August 2026 6 weeks; weeks
    // start on Monday, also across a year.
    @Test
    fun ac13_monthsAreMondayFirstWholeWeeks() {
        val feb27 = monthGrid(YearMonth.of(2027, 2))
        assertEquals("February 2027", (0L until 28L).map { LocalDate.of(2027, 2, 1).plusDays(it) }, feb27)
        val feb28 = monthGrid(YearMonth.of(2028, 2))
        assertEquals("February 2028's cells", 35, feb28.size)
        assertEquals("February 2028's first cell", LocalDate.of(2028, 1, 31), feb28.first())
        assertTrue("29 Feb 2028 missing", LocalDate.of(2028, 2, 29) in feb28)
        assertEquals("February 2028's last cell", LocalDate.of(2028, 3, 5), feb28.last())
        val aug26 = monthGrid(YearMonth.of(2026, 8))
        assertEquals("August 2026's cells", 42, aug26.size)
        assertEquals("August 2026's first cell", LocalDate.of(2026, 7, 27), aug26.first())
        for ((name, g) in listOf("Feb 2027" to feb27, "Feb 2028" to feb28, "Aug 2026" to aug26)) {
            assertEquals("$name starts on Monday", DayOfWeek.MONDAY, g.first().dayOfWeek)
            assertTrue("$name isn't consecutive days", g.zipWithNext().all { (a, b) -> b == a.plusDays(1) })
        }
        assertEquals("the week of Tuesday 22 Dec", mon, tue.weekStart())
        assertEquals("the week of Sunday 27 Dec", mon, sun.weekStart())
        assertEquals("the week of Friday 1 Jan 2027", LocalDate.of(2026, 12, 28), LocalDate.of(2027, 1, 1).weekStart())
        assertEquals("the days of a week", weekFrom(mon), weekDays(mon))
        assertEquals("a month's name", "December 2026", monthLabel(YearMonth.of(2026, 12), Locale.UK))
        assertEquals("a cell's day", "Wednesday 23 December", longDay(wed, Locale.UK))
        assertTrue("a range across months names both: ${weekLabel(LocalDate.of(2026, 11, 30), Locale.UK)}", weekLabel(LocalDate.of(2026, 11, 30), Locale.UK).let { it.contains("30 Nov") && it.contains("6 Dec") })
    }

    // AC-14: each cell's count is its day's unfinished tasks (open + in progress) from the core's
    // counts: today with 2 of its own and 1 carried marks 3; a day next week with 2 open, 1 in
    // progress and 1 completed marks 3; an empty day 0. When another client adds a task to the
    // empty day, its cell reads 1 without any user action.
    @Test
    fun ac14_monthCellsShowUnfinishedCounts() = runBlocking<Unit> {
        val core = CalendarCore()
        val nextTue = LocalDate.of(2026, 12, 29)
        val empty = LocalDate.of(2026, 12, 31)
        core.views[tue] = view(tue, entry(task("C", mon), carried = true), entry(task("A")), entry(task("B")))
        core.views[nextTue] = view(
            nextTue,
            entry(task("N1", nextTue)), entry(task("N2", nextTue)),
            entry(task("N3", nextTue, Phase.PHASE_DOING)), entry(task("N4", nextTue, Phase.PHASE_DONE)),
        )
        val vm = vm(core)
        start(vm, "C", "A", "B")
        onMain { vm.toggleMonth() }

        val s = vm.await("the grid's counts") { it.month?.cell(tue)?.open == 3 }
        assertEquals("next Tuesday's cell", 3, s.month!!.cell(nextTue).open)
        assertEquals("the empty day's cell", 0, s.month!!.cell(empty).open)

        core.publish(view(empty, entry(task("FromMac", empty))))
        vm.await("the empty day's cell after the sync", 2_000) { it.month?.cell(empty)?.open == 1 }
    }

    // AC-15: with the grid open on December 2026, › shows January 2027, a right swipe (one month
    // back) December again; › twice and then Today December 2026 again, with the grid still open.
    // The shown day never changes while paging.
    @Test
    fun ac15_monthPaging() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("A")))
        val vm = vm(core)
        start(vm, "A")
        onMain { vm.toggleMonth() }
        vm.await("December 2026") { it.month?.month == YearMonth.of(2026, 12) }

        onMain { vm.pageMonth(1) }
        val jan = vm.await("January 2027") { it.month?.month == YearMonth.of(2027, 1) }
        assertEquals("January's name", "January 2027", jan.month!!.label)
        assertEquals("the shown day while paging", tue, jan.day)
        assertEquals("the rows while paging", listOf("A"), jan.ids())
        core.awaitStream(CalendarCore.WATCH_DAY_COUNTS, "January's counts asked") { s -> LocalDate.of(2027, 1, 31) in s.days }

        onMain { vm.pageMonth(-1) }
        assertEquals("the shown day", tue, vm.await("December again") { it.month?.month == YearMonth.of(2026, 12) }.day)

        onMain { vm.pageMonth(1); vm.pageMonth(1) }
        vm.await("February 2027") { it.month?.month == YearMonth.of(2027, 2) }
        onMain { vm.goToday() }
        val back = vm.await("December 2026 after Today") { it.month?.month == YearMonth.of(2026, 12) }
        assertNotNull("Today folded the grid", back.month)
        assertEquals("the shown day after Today", tue, back.day)
    }

    // AC-16: in Day with the grid open, 5 Feb 2027 picked (after paging) folds the grid and shows
    // Day on 5 Feb 2027; in Week with the grid open, a picked day folds it and shows that day's week.
    @Test
    fun ac16_pickingADay() = runBlocking<Unit> {
        val core = CalendarCore()
        val feb5 = LocalDate.of(2027, 2, 5)
        core.views[tue] = view(tue, entry(task("A")))
        core.views[feb5] = view(feb5, entry(task("F", feb5)))
        val vm = vm(core)
        start(vm, "A")
        onMain { vm.toggleMonth() }
        vm.await("the grid") { it.month != null }
        onMain { vm.pageMonth(2) }
        vm.await("February 2027") { it.month?.month == YearMonth.of(2027, 2) }

        onMain { vm.pick(feb5) }
        val day = vm.await("Day on 5 Feb 2027") { it.day == feb5 && it.month == null && it.ids() == listOf("F") }
        assertEquals("the mode", ViewMode.DAY, day.mode)
        core.awaitStream(CalendarCore.WATCH_DAY, "5 Feb's view asked") { it.from == feb5 }

        onMain { vm.goToday() }
        vm.await("today") { it.day == tue }
        onMain { vm.showMode(ViewMode.WEEK) }
        vm.await("Week") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == mon }
        onMain { vm.toggleMonth() }
        vm.await("the grid in Week") { it.month != null }
        val dec30 = LocalDate.of(2026, 12, 30)
        onMain { vm.pick(dec30) }
        val week = vm.await("the week of 30 Dec") { it.month == null && it.week?.firstOrNull()?.day == LocalDate.of(2026, 12, 28) }
        assertEquals("the shown day (its section is scrolled to: device test)", dec30, week.day)
        assertEquals("the mode", ViewMode.WEEK, week.mode)
    }

    // AC-17: in Day on today with the grid open, A dropped on the 30th's cell leaves today's list at
    // once and the core gets DropTask(A, 30 Dec) with no row and no parent (the end of that day); a
    // drop of B on its own day's cell sends nothing and changes nothing.
    @Test
    fun ac17_aDropOnAMonthCell() = runBlocking<Unit> {
        val core = CalendarCore()
        val dec30 = LocalDate.of(2026, 12, 30)
        core.views[tue] = view(tue, entry(task("A")), entry(task("B")))
        core.views[dec30] = view(dec30, entry(task("Z", dec30)))
        val vm = vm(core)
        start(vm, "A", "B")
        onMain { vm.toggleMonth() }
        vm.await("the grid") { it.month?.cell(dec30)?.open == 1 }

        core.gate = CountDownLatch(1)
        onMain { vm.moveToDay("A", dec30) }
        vm.await("A gone from today at once", 1_000) { it.ids() == listOf("B") }
        core.gate!!.countDown()
        DropTaskRequest.parseFrom(core.await("DropTask").single().body).let {
            assertEquals("A", it.taskId)
            assertEquals("the drop's day", date(dec30), it.day)
            assertEquals("no row above", "", it.aboveTaskId)
            assertEquals("no row below", "", it.belowTaskId)
            assertEquals("no parent", "", it.parentTaskId)
        }

        onMain { vm.moveToDay("B", tue) }
        delay(300)
        assertEquals("calls after a drop on the task's own day's cell", listOf("DropTask"), core.methods())
        assertEquals("today's rows", listOf("B"), vm.ready().ids())
    }

    // AC-18: "Move to day…" opens a grid on the task's month (its counts asked while it shows);
    // picking the 24th moves T with T1 away from today's list at once and sends DropTask(T, 24 Dec)
    // with no row and no parent; picking the task's own day sends nothing; closing the grid closes
    // its counts stream.
    @Test
    fun ac18_moveToDayFromTheSheet() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("T"), subs = listOf(task("T1", parent = "T"))), entry(task("U")))
        val vm = vm(core)
        start(vm, "T", "T1", "U")

        onMain { vm.pickerMonth(YearMonth.of(2026, 12)) }
        val open = vm.await("the sheet's grid") { it.picker != null }
        assertEquals("the sheet grid's month", YearMonth.of(2026, 12), open.picker!!.month)
        assertNull("the header grid unfolded by the sheet", open.month)
        core.awaitStream(CalendarCore.WATCH_DAY_COUNTS, "the sheet grid's counts asked")

        onMain { vm.moveToDay("U", tue) }
        delay(300)
        assertTrue("a call for the task's own day: ${core.methods()}", core.methods().isEmpty())

        core.gate = CountDownLatch(1)
        onMain { vm.moveToDay("T", thu) }
        vm.await("T and T1 gone from today at once", 1_000) { it.ids() == listOf("U") }
        core.gate!!.countDown()
        DropTaskRequest.parseFrom(core.await("DropTask").single().body).let {
            assertEquals("T", it.taskId)
            assertEquals("the picked day", date(thu), it.day)
            assertEquals("no row above", "", it.aboveTaskId)
            assertEquals("no row below", "", it.belowTaskId)
            assertEquals("no parent", "", it.parentTaskId)
        }

        onMain { vm.pickerMonth(null) }
        vm.await("the sheet's grid closed") { it.picker == null }
        core.awaitClosed(CalendarCore.WATCH_DAY_COUNTS, "the sheet grid's counts after closing")
    }

    // AC-18: a subtask moved with "Move to day…" leaves its parent's rows at once.
    @Test
    fun ac18_moveToDayOfASubtask() = runBlocking<Unit> {
        val core = CalendarCore()
        core.views[tue] = view(tue, entry(task("S"), subs = listOf(task("S1", parent = "S"), task("S2", parent = "S"))))
        val vm = vm(core)
        start(vm, "S", "S1", "S2")
        onMain { vm.pickerMonth(YearMonth.of(2026, 12)) }
        vm.await("the sheet's grid") { it.picker != null }

        core.gate = CountDownLatch(1)
        onMain { vm.moveToDay("S1", thu) }
        vm.await("S1 gone from today at once", 1_000) { it.ids() == listOf("S", "S2") }
        core.gate!!.countDown()
        assertEquals("the moved task", "S1", DropTaskRequest.parseFrom(core.await("DropTask").single().body).taskId)
    }

    companion object {
        const val MAIN_THREAD = "test-main"

        /** The fixed clock's local date: Tuesday 22 December 2026. */
        val TODAY: LocalDate = LocalDate.of(2026, 12, 22)

        private fun date(d: LocalDate) =
            com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

        private fun com.google.type.Date.local(): LocalDate = LocalDate.of(year, month, day)
    }
}

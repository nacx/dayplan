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

import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.Transport
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.core.resetMainAfter
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityResponse
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskResponse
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
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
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
import java.time.ZoneOffset
import java.util.Collections
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicLong
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * Acceptance tests of the unified filters on Android (README: test/acceptance/unified-filters) on
 * the JVM.
 *
 * The view model's public API (toggleFilter, clearFilters, toggleShowCompleted, setStatus,
 * setPriority, tapCheck, add, go, showMode, revealOnToday) on the main dispatcher as the screen
 * calls it, over the real generated client and a fake core ([FiltersCore]) that answers WatchDay,
 * WatchDays and WatchDayCounts with the views of the days each stream asks for. Unlike the
 * calendar's fake, it applies the edits it answers (add, status, priority) to its views and sends
 * them at the answer's revision, as the core does, so a view seen after navigating back is the
 * core's. What the screen draws (the sheet, the button, the chips) is the instrumented
 * FiltersTest's; the rule's own cases are test/fixtures/filters.json's (FiltersTest unit test).
 *
 * Today is Tuesday 22 December 2026; the grace of a row leaving the filters is the completion
 * grace, [TodayViewModel.GRACE_MS] (2 s).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class FiltersAcceptanceTest {
    private val main = Executors.newSingleThreadExecutor { r -> Thread(r, MAIN_THREAD) }.asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val vms = mutableListOf<TodayViewModel>()
    private val collectors = mutableListOf<Job>()

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        collectors.forEach { it.cancel() }
        resetMainAfter(main, vms, scope)
    }

    /** One unary call the fake core received; [revision] is its answer's. */
    private class Call(val method: String, val body: ByteArray) {
        @Volatile var revision: Long = 0
    }

    /**
     * The fake core: one view per day ([views]; a day without one is empty) at [revision]. Each
     * stream gets the current views of its days when it opens and whenever [publish] (or an edit)
     * changes one of them. Unary calls are recorded, applied to the views and answered at a fresh
     * revision.
     */
    private class FiltersCore : Transport {
        inner class Stream(val kind: String, val from: LocalDate?, val count: Int, private val listener: TransportListener) {
            private val headersSent = CountDownLatch(1)

            @Volatile var cancelled = false

            val days: List<LocalDate> get() = if (kind == WATCH_DAY) listOf(from ?: TODAY) else (0 until count).map { from!!.plusDays(it.toLong()) }

            fun open() {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
                push()
            }

            fun push() {
                headersSent.await(5, TimeUnit.SECONDS)
                val bytes = synchronized(this@FiltersCore) {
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

        override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
            val call = Call(path.substringAfterLast('/'), body)
            calls += call
            return ok(call)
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

        fun viewOf(day: LocalDate): WatchDayResponse =
            (views[day] ?: WatchDayResponse.newBuilder().setDay(date(day)).setCounts(DayCounts.getDefaultInstance()).build())
                .toBuilder().setRevision(revision).build()

        fun daysOf(from: LocalDate, count: Int): WatchDaysResponse {
            val days = (0 until count).map { viewOf(from.plusDays(it.toLong())) }
            val phases = days.flatMap { it.tasksList }.distinctBy { it.task.id }.map { it.task.phase }
            return WatchDaysResponse.newBuilder().setFrom(date(from)).setRevision(revision).addAllDays(days)
                .setCounts(countsFor(phases)).build()
        }

        fun countsOf(from: LocalDate, count: Int): WatchDayCountsResponse =
            WatchDayCountsResponse.newBuilder().setFrom(date(from)).setRevision(revision)
                .addAllCounts((0 until count).map { viewOf(from.plusDays(it.toLong())).counts }).build()

        /** Makes [view] the current view of its day at [rev] and sends it on every open stream showing that day. */
        fun publish(view: WatchDayResponse, rev: Long = revision + 1) {
            val day = view.day.local()
            synchronized(this) {
                revision = maxOf(revision, rev)
                views[day] = view
            }
            synchronized(streams) { streams.toList() }.filter { !it.cancelled && day in it.days }.forEach { it.push() }
        }

        /** Rewrites task [id] (top-level or subtask) with [change] in whichever view holds it, at [rev]. */
        fun change(id: String, rev: Long, change: (Task.Builder) -> Unit) {
            for ((_, v) in views.entries.toList()) {
                if (v.tasksList.none { it.task.id == id || it.subtasksList.any { s -> s.task.id == id } }) continue
                val entries = v.tasksList.map { e ->
                    val subs = e.subtasksList.map { s -> if (s.task.id == id) s.toBuilder().setTask(s.task.toBuilder().also(change)).build() else s }
                    val top = if (e.task.id == id) e.task.toBuilder().also(change).build() else e.task
                    e.toBuilder().setTask(top).clearSubtasks().addAllSubtasks(subs).build()
                }
                publish(v.toBuilder().clearTasks().addAllTasks(entries).setCounts(countsFor(entries.map { it.task.phase })).build(), rev)
            }
        }

        private fun ok(call: Call): TransportResponse {
            val r = revisions.incrementAndGet()
            call.revision = r
            val bytes = when (call.method) {
                "AddTask" -> {
                    val req = AddTaskRequest.parseFrom(call.body)
                    val t = Task.newBuilder().setId(req.taskId).setTitle(req.title).setDay(req.day).setPriority(req.priority)
                        .setPhase(Phase.PHASE_TODO).build()
                    val day = req.day.local()
                    val v = viewOf(day)
                    publish(v.toBuilder().addTasks(DayTask.newBuilder().setTask(t)).setCounts(countsFor(v.tasksList.map { it.task.phase } + t.phase)).build(), r)
                    AddTaskResponse.newBuilder().setRevision(r).setTask(t).build().toByteArray()
                }
                "SetPhase" -> {
                    val req = SetPhaseRequest.parseFrom(call.body)
                    change(req.taskId, r) { it.setPhase(req.phase) }
                    SetPhaseResponse.newBuilder().setRevision(r).build().toByteArray()
                }
                "SetPriority" -> {
                    val req = SetPriorityRequest.parseFrom(call.body)
                    change(req.taskId, r) { it.setPriority(req.priority) }
                    SetPriorityResponse.newBuilder().setRevision(r).build().toByteArray()
                }
                "StartTask" -> {
                    change(StartTaskRequest.parseFrom(call.body).taskId, r) { it.setPhase(Phase.PHASE_DOING) }
                    StartTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                }
                "CompleteTask" -> {
                    change(CompleteTaskRequest.parseFrom(call.body).taskId, r) { it.setReopenPhase(it.phase).setPhase(Phase.PHASE_DONE) }
                    CompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                }
                "UncompleteTask" -> {
                    change(UncompleteTaskRequest.parseFrom(call.body).taskId, r) {
                        it.setPhase(if (it.reopenPhase == Phase.PHASE_UNSPECIFIED) Phase.PHASE_TODO else it.reopenPhase)
                    }
                    UncompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                }
                else -> return TransportResponse(
                    501,
                    "Content-Type: application/json\n",
                    """{"code":"unimplemented","message":"not faked: ${call.method}"}""".toByteArray(),
                )
            }
            return TransportResponse(200, "Content-Type: application/proto\n", bytes)
        }

        /** Waits until [n] calls named [method] arrived and returns them. */
        fun await(method: String, n: Int = 1, timeoutMs: Long = 10_000): List<Call> {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (true) {
                val got = calls.filter { it.method == method && it.revision != 0L }
                if (got.size >= n) return got
                if (System.currentTimeMillis() > deadline) fail("$n $method call(s) never answered; calls ${calls.map { it.method }}")
                Thread.sleep(5)
            }
        }

        companion object {
            const val WATCH_DAY = "WatchDay"
            const val WATCH_DAYS = "WatchDays"
            const val WATCH_DAY_COUNTS = "WatchDayCounts"

            fun countsFor(phases: List<Phase>): DayCounts = DayCounts.newBuilder()
                .setOpen(phases.count { it != Phase.PHASE_DOING && it != Phase.PHASE_DONE })
                .setInProgress(phases.count { it == Phase.PHASE_DOING })
                .setDone(phases.count { it == Phase.PHASE_DONE }).build()

            /** A stream request's message: the body without its Connect envelope, when it has one. */
            fun unwrap(body: ByteArray): ByteArray =
                if (body.size >= 5 && body[0].toInt() == 0 && ByteBuffer.wrap(body, 1, 4).int == body.size - 5) body.copyOfRange(5, body.size) else body
        }
    }

    private fun holder(core: FiltersCore) =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core, FakeHandle()) }
            .also { it.ensureOpen() }

    private fun vm(core: FiltersCore, prefs: FakePrefs = FakePrefs()) =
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

    private fun task(
        id: String,
        phase: Phase = Phase.PHASE_TODO,
        priority: ProtoPriority = ProtoPriority.PRIORITY_UNSPECIFIED,
        day: LocalDate = tue,
        parent: String = "",
        collapsed: Boolean = false,
    ) = Task.newBuilder().setId(id).setTitle(id).setPhase(phase).setPriority(priority).setParentId(parent)
        .setCollapsed(collapsed).setDay(date(day)).build()

    private fun entry(t: Task, linkBlocked: Boolean = false, subs: List<DayTask> = emptyList()) =
        DayTask.newBuilder().setTask(t).setBlockedByPrerequisite(linkBlocked).addAllSubtasks(subs).build()

    private fun sub(t: Task, linkBlocked: Boolean = false) = DayTask.newBuilder().setTask(t).setBlockedByPrerequisite(linkBlocked).build()

    /** The view of [day] listing [entries], with the core's counts. */
    private fun view(day: LocalDate, vararg entries: DayTask): WatchDayResponse =
        WatchDayResponse.newBuilder().setDay(date(day)).addAllTasks(entries.toList())
            .setCounts(FiltersCore.countsFor(entries.map { it.task.phase })).build()

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    private fun TodayUiState.Ready.row(id: String): RowUi =
        rows.firstOrNull { it.id == id } ?: throw AssertionError("no row $id in ${ids()}")

    /** The row ids of [day]'s Week section (null when the state has none). */
    private fun TodayUiState.Ready.idsOn(day: LocalDate): List<String>? = week?.firstOrNull { it.day == day }?.rows?.map { it.id }

    private fun TodayUiState.Ready.section(day: LocalDate): DaySection =
        week?.firstOrNull { it.day == day } ?: throw AssertionError("no Week section for $day; week ${week?.map { it.day }}")

    private val HIGH = ProtoPriority.PRIORITY_HIGH
    private val MEDIUM = ProtoPriority.PRIORITY_MEDIUM
    private val LOW = ProtoPriority.PRIORITY_LOW

    /** Starts [vm] on [core]'s views and waits until today's Day rows are [ids]. */
    private suspend fun start(vm: TodayViewModel, vararg ids: String) {
        record(vm)
        vm.await("today's first view") { it.day == tue && it.ids() == ids.toList() }
    }

    /** Shows Week and waits until the week of today shows. */
    private suspend fun showWeek(vm: TodayViewModel) {
        onMain { vm.showMode(ViewMode.WEEK) }
        vm.await("the week shown") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == tue.with(DayOfWeek.MONDAY) }
    }

    /**
     * Asserts that row [id] stays shown about 1 s after [t0] (nanoTime) and is gone within the grace
     * (about 2 s after [t0], 1.5..3.5 s).
     */
    private suspend fun keptForTheGrace(vm: TodayViewModel, id: String, t0: Long, what: String) {
        Thread.sleep((1_000 - (System.nanoTime() - t0) / 1_000_000).coerceAtLeast(0))
        assertTrue("$what: $id gone 1 s after the change (rows ${vm.ready().ids()})", vm.ready().rows.any { it.id == id })
        vm.await("$what: $id gone after the grace", 5_000) { s -> s.rows.none { it.id == id } }
        val goneMs = (System.nanoTime() - t0) / 1_000_000
        assertTrue("$what: $id left $goneMs ms after the change, want about 2 s (1.5..3.5 s)", goneMs in 1_500..3_500)
    }

    // ---- Rule (AC-3, AC-4, AC-7, AC-8, AC-9, AC-25) ----

    // AC-3: A (To do) blocked by an unfinished prerequisite and C (Blocked) show under Blocked; B
    // (the prerequisite, To do) doesn't. A also shows under To do.
    @Test
    fun ac3_blockedIncludesLinkBlockedTasks() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("A"), linkBlocked = true), entry(task("B")), entry(task("C", Phase.PHASE_BLOCKED)))
        val vm = vm(core)
        start(vm, "A", "B", "C")

        onMain { vm.toggleFilter(Status.BLOCKED) }
        val s = vm.await("Blocked applied") { it.ids() == listOf("A", "C") }
        assertEquals("the selected statuses", setOf(Status.BLOCKED), s.filters.statuses)
        assertEquals("the Blocked count (A and C)", 2, s.filterCounts.status[Status.BLOCKED])
        assertEquals("the To do count (A and B: A counts under both)", 2, s.filterCounts.status[Status.TODO])

        onMain { vm.toggleFilter(Status.BLOCKED) }
        onMain { vm.toggleFilter(Status.TODO) }
        vm.await("To do applied (A matches To do too)") { it.filters.statuses == setOf(Status.TODO) && it.ids() == listOf("A", "B") }
    }

    // AC-4: high and Needs follow-up together show only the high follow-ups.
    @Test
    fun ac4_priorityAndStatusCombine() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(
            tue,
            entry(task("HT", priority = HIGH)),
            entry(task("LT", priority = LOW)),
            entry(task("HF", Phase.PHASE_NEEDS_FOLLOW_UP, HIGH)),
            entry(task("LF", Phase.PHASE_NEEDS_FOLLOW_UP, LOW)),
        )
        val vm = vm(core)
        start(vm, "HT", "LT", "HF", "LF")

        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Status.FOLLOW_UP) }
        val s = vm.await("high and Needs follow-up applied") { it.ids() == listOf("HF") }
        assertEquals(TaskFilters(setOf(Priority.HIGH), setOf(Status.FOLLOW_UP)), s.filters)
    }

    // AC-7: 2 open Blocked (high, low), 1 open high To do and 1 done high: Blocked 2, To do 1,
    // high 2 and Done 1 with no filter; with Blocked active, high 1 and low 1, and Blocked still 2.
    @Test
    fun ac7_eachOptionCountsWhatItWouldMatch() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(
            tue,
            entry(task("BH", Phase.PHASE_BLOCKED, HIGH)),
            entry(task("BL", Phase.PHASE_BLOCKED, LOW)),
            entry(task("TH", priority = HIGH)),
            entry(task("DH", Phase.PHASE_DONE, HIGH)),
        )
        val vm = vm(core)
        start(vm, "BH", "BL", "TH")

        val none = vm.ready().filterCounts
        assertEquals("Blocked", 2, none.status[Status.BLOCKED])
        assertEquals("To do", 1, none.status[Status.TODO])
        assertEquals("Done (completed tasks)", 1, none.status[Status.DONE])
        assertEquals("In progress", 0, none.status[Status.DOING] ?: 0)
        assertEquals("high (open tasks only)", 2, none.priority[Priority.HIGH])
        assertEquals("low", 1, none.priority[Priority.LOW])

        onMain { vm.toggleFilter(Status.BLOCKED) }
        val blocked = vm.await("Blocked applied") { it.ids() == listOf("BH", "BL") }.filterCounts
        assertEquals("high under Blocked", 1, blocked.priority[Priority.HIGH])
        assertEquals("low under Blocked", 1, blocked.priority[Priority.LOW])
        assertEquals("Blocked ignores its own filter", 2, blocked.status[Status.BLOCKED])
        assertEquals("To do ignores the status filter", 1, blocked.status[Status.TODO])
    }

    // AC-8: with show completed on, Blocked hides the done task; cleared, the done task shows again
    // (drawn done, dimmed).
    @Test
    fun ac8_aStatusFilterWithoutDoneHidesDoneRows() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("D", Phase.PHASE_DONE)), entry(task("B", Phase.PHASE_BLOCKED)), entry(task("T")))
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(vm, "D", "B", "T")

        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("the done task hidden under Blocked") { it.ids() == listOf("B") }
        onMain { vm.toggleFilter(Status.BLOCKED) }
        val s = vm.await("the done task back once cleared") { !it.filters.active && it.ids() == listOf("D", "B", "T") }
        assertEquals("the done row's status", Status.DONE, s.row("D").status)
        assertTrue("show completed is still on", s.showCompleted)
    }

    // AC-25: with show completed off, Done shows only the done task; Done and Blocked show both; Done
    // counts the completed tasks.
    @Test
    fun ac25_theDoneStatusFilter() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("D", Phase.PHASE_DONE, HIGH)), entry(task("B", Phase.PHASE_BLOCKED)), entry(task("T")))
        val vm = vm(core, FakePrefs(showCompleted = false))
        start(vm, "B", "T")
        assertEquals("Done's count", 1, vm.ready().filterCounts.status[Status.DONE])

        onMain { vm.toggleFilter(Status.DONE) }
        val done = vm.await("Done shows the done task") { it.ids() == listOf("D") }
        assertEquals("the done row's status", Status.DONE, done.row("D").status)
        assertFalse("show completed turned on", done.showCompleted)
        assertEquals("high includes the done task Done shows", 1, done.filterCounts.priority[Priority.HIGH])

        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("Done and Blocked show both") { it.ids() == listOf("D", "B") }
    }

    // AC-9: with show completed on, high shows the done high task and the open one, not the done low.
    @Test
    fun ac9_showCompletedUnderAPriorityFilter() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(
            tue,
            entry(task("DH", Phase.PHASE_DONE, HIGH)),
            entry(task("DL", Phase.PHASE_DONE, LOW)),
            entry(task("OH", priority = HIGH)),
        )
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(vm, "DH", "DL", "OH")

        onMain { vm.toggleFilter(Priority.HIGH) }
        val s = vm.await("high applied") { it.ids() == listOf("DH", "OH") }
        assertEquals("the done high row's status", Status.DONE, s.row("DH").status)
    }

    // ---- Leaving the filters (AC-10) ----

    // AC-10: under Needs follow-up, T set to In progress from the sheet stays, In progress, for
    // about 2 s, then hides; setting it back (the phone has no status undo) shows it again.
    @Test
    fun ac10_aStatusChangeLeavesAfterTheGrace() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("T", Phase.PHASE_NEEDS_FOLLOW_UP)), entry(task("U", Phase.PHASE_NEEDS_FOLLOW_UP)), entry(task("V")))
        val vm = vm(core)
        start(vm, "T", "U", "V")
        onMain { vm.toggleFilter(Status.FOLLOW_UP) }
        vm.await("Needs follow-up applied") { it.ids() == listOf("T", "U") }

        val t0 = System.nanoTime()
        onMain { vm.setStatus("T", Status.DOING) }
        val kept = vm.await("T shown In progress at once", 1_000) { it.rows.any { r -> r.id == "T" && r.status == Status.DOING } }
        assertEquals("the rows right after the change", listOf("T", "U"), kept.ids())
        keptForTheGrace(vm, "T", t0, "a status change")

        onMain { vm.toggleFilter(Status.DOING) } // T is In progress: reach it to set it back
        vm.await("T under In progress") { it.ids() == listOf("T", "U") }
        onMain { vm.toggleFilter(Status.DOING) }
        vm.await("Needs follow-up alone again") { it.filters.statuses == setOf(Status.FOLLOW_UP) && it.ids() == listOf("U") }
        // Undo restores the old value: here the old value set back by another route (a sync).
        core.await("SetPhase")
        core.change("T", core.revision + 1) { it.setPhase(Phase.PHASE_NEEDS_FOLLOW_UP) }
        vm.await("T shown again as Needs follow-up") { it.ids() == listOf("T", "U") && it.row("T").status == Status.FOLLOW_UP }
    }

    // AC-10: under high, a priority change to none keeps T for the grace; a second change within it
    // (none → low) restarts the grace; set back to high it shows again.
    @Test
    fun ac10_aPriorityChangeLeavesAfterTheGraceAndAChangeWithinRestartsIt() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("T", priority = HIGH)), entry(task("U", priority = HIGH)), entry(task("V", priority = LOW)))
        val vm = vm(core)
        start(vm, "T", "U", "V")
        onMain { vm.toggleFilter(Priority.HIGH) }
        vm.await("high applied") { it.ids() == listOf("T", "U") }

        onMain { vm.setPriority("T", Priority.NONE) }
        vm.await("T shown with no priority at once", 1_000) { it.rows.any { r -> r.id == "T" && r.priority == Priority.NONE } }
        Thread.sleep(1_000)
        val t1 = System.nanoTime()
        onMain { vm.setPriority("T", Priority.LOW) }
        vm.await("T shown low at once", 1_000) { it.rows.any { r -> r.id == "T" && r.priority == Priority.LOW } }
        keptForTheGrace(vm, "T", t1, "a second priority change within the grace")

        core.await("SetPriority", 2)
        core.change("T", core.revision + 1) { it.setPriority(HIGH) }
        vm.await("T back under high") { it.ids() == listOf("T", "U") }
    }

    // AC-10 (edge): under Blocked, A's prerequisite finished elsewhere unblocks A: it stays for the
    // grace, then hides; a task another device makes Blocked appears at once.
    @Test
    fun ac10_aRowUnblockedElsewhereLeavesAfterTheGrace() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("A"), linkBlocked = true), entry(task("C", Phase.PHASE_BLOCKED)), entry(task("N")))
        val vm = vm(core)
        start(vm, "A", "C", "N")
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("Blocked applied") { it.ids() == listOf("A", "C") }

        val t0 = System.nanoTime()
        core.publish(view(tue, entry(task("A")), entry(task("C", Phase.PHASE_BLOCKED)), entry(task("N"))))
        vm.await("A no longer link-blocked, still shown") { s -> s.rows.any { it.id == "A" && !it.blockedByPrerequisite } }
        keptForTheGrace(vm, "A", t0, "a prerequisite finished elsewhere")

        core.publish(view(tue, entry(task("A")), entry(task("C", Phase.PHASE_BLOCKED)), entry(task("N", Phase.PHASE_BLOCKED))))
        vm.await("N, made Blocked elsewhere, appears") { it.ids() == listOf("C", "N") }
    }

    // AC-10 (edge): a check tap completing an In progress task under In progress keeps it for the
    // grace (show completed off), then it hides.
    @Test
    fun ac10_aCheckTapUnderAStatusFilter() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("T", Phase.PHASE_DOING)), entry(task("U", Phase.PHASE_DOING)))
        val vm = vm(core)
        start(vm, "T", "U")
        onMain { vm.toggleFilter(Status.DOING) }
        vm.await("In progress applied") { it.filters.statuses == setOf(Status.DOING) }

        val t0 = System.nanoTime()
        onMain { vm.tapCheck("T") }
        vm.await("T shown done at once", 1_000) { it.rows.any { r -> r.id == "T" && r.status == Status.DONE } }
        keptForTheGrace(vm, "T", t0, "a check tap")
    }

    // ---- Adding while filtered (AC-11) ----

    // AC-11: under high and Blocked, a task added is To do with no priority (AddTask carries none)
    // and stays past any grace; the next day and back hides it.
    @Test
    fun ac11_aTaskAddedWhileFilteredDoesNotInheritAndStays() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("S", Phase.PHASE_BLOCKED, HIGH)), entry(task("M", priority = LOW)))
        val vm = vm(core)
        start(vm, "S", "M")
        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("high and Blocked applied") { it.ids() == listOf("S") }

        assertTrue("add refused a title", onMain { vm.add("New idea") })
        val added = vm.await("the new task shown") { s -> s.rows.any { it.title == "New idea" } }
        val row = added.rows.first { it.title == "New idea" }
        assertEquals("the new task's status", Status.TODO, row.status)
        assertEquals("the new task's priority", Priority.NONE, row.priority)
        val req = AddTaskRequest.parseFrom(core.await("AddTask").single().body)
        assertEquals("the priority sent", ProtoPriority.PRIORITY_UNSPECIFIED, req.priority)
        Thread.sleep(2_500) // well past the grace: it stays
        assertEquals("the rows after the grace", listOf("S", row.id), vm.ready().ids())

        onMain { vm.go(1) }
        vm.await("the next day") { it.day == wed }
        onMain { vm.go(-1) }
        val back = vm.await("the new task hidden once back") { it.day == tue && it.ids() == listOf("S") }
        assertEquals("the filters kept", TaskFilters(setOf(Priority.HIGH), setOf(Status.BLOCKED)), back.filters)
    }

    // AC-11 (review r1 PRAC-1): a return to the foreground also moves the view, and the task added
    // on the day it left is forgotten, as with ‹ ›.
    @Test
    fun ac11_aReturnToTheForegroundForgetsTheAddedTask() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("S", priority = HIGH)))
        core.views[wed] = view(wed, entry(task("W", priority = HIGH, day = wed)))
        val vm = vm(core)
        start(vm, "S")
        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.go(1) }
        vm.await("Wednesday under high") { it.day == wed && it.ids() == listOf("W") }
        assertTrue("add refused a title", onMain { vm.add("New idea") })
        vm.await("the new task shown") { s -> s.rows.any { it.title == "New idea" } }

        onMain { vm.onStopped(); vm.onForeground() }
        vm.await("today again") { it.day == tue }
        onMain { vm.go(1) }
        vm.await("the new task hidden on Wednesday") { it.day == wed && it.ids() == listOf("W") }
    }

    // AC-11 (Week): a task added to Wednesday's section under high stays there; the next week and
    // back hides it.
    @Test
    fun ac11_aTaskAddedInTheWeekStaysUntilTheWeekChanges() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[wed] = view(wed, entry(task("W", priority = HIGH, day = wed)), entry(task("X", day = wed)))
        core.views[tue] = view(tue, entry(task("A", priority = HIGH)))
        val vm = vm(core)
        start(vm, "A")
        showWeek(vm)
        onMain { vm.toggleFilter(Priority.HIGH) }
        vm.await("high applied in the week") { it.idsOn(wed) == listOf("W") }

        assertTrue("add refused a title", onMain { vm.add("In the week", wed) })
        vm.await("the new task in Wednesday's section") { s -> s.section(wed).rows.map { it.title } == listOf("W", "In the week") }
        Thread.sleep(2_500)
        assertEquals("Wednesday after the grace", listOf("W", "In the week"), vm.ready().section(wed).rows.map { it.title })

        onMain { vm.go(1) }
        vm.await("the next week") { it.week?.firstOrNull()?.day == mon.plusWeeks(1) }
        onMain { vm.go(-1) }
        vm.await("the new task hidden once back") { it.week?.firstOrNull()?.day == mon && it.idsOn(wed) == listOf("W") }
    }

    // ---- Not persisted (AC-14) ----

    // AC-14: with high, Blocked and show completed on, a new view model over the same preferences
    // (the app restarted) has no priority or status filter and show completed still on.
    @Test
    fun ac14_filtersAreNotKeptShowCompletedIs() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("S", Phase.PHASE_BLOCKED, HIGH)), entry(task("D", Phase.PHASE_DONE)))
        val prefs = FakePrefs(showCompleted = false)
        val first = vm(core, prefs)
        start(first, "S")
        onMain { first.toggleFilter(Priority.HIGH) }
        onMain { first.toggleFilter(Status.BLOCKED) }
        onMain { first.toggleShowCompleted() }
        first.await("the filters and show completed on") { it.filters.count == 2 && it.showCompleted }

        val next = vm(core, prefs)
        record(next)
        val s = next.await("the restarted view") { it.day == tue && it.showCompleted }
        assertEquals("the filters after a restart", TaskFilters(), s.filters)
        assertEquals("the rows after a restart", listOf("S", "D"), s.ids())
    }

    // ---- Android options (AC-15, AC-16, AC-17, AC-18, AC-19, AC-22, AC-23) ----

    // AC-15: high shows only the high task; with high deselected, "none" shows only the task without
    // a priority.
    @Test
    fun ac15_thePriorityFilter() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("H", priority = HIGH)), entry(task("L", priority = LOW)), entry(task("N")))
        val vm = vm(core)
        start(vm, "H", "L", "N")

        onMain { vm.toggleFilter(Priority.HIGH) }
        vm.await("high applied") { it.ids() == listOf("H") }
        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Priority.NONE) }
        val s = vm.await("none applied") { it.ids() == listOf("N") }
        assertEquals("the selected priorities", setOf(Priority.NONE), s.filters.priorities)
    }

    // AC-16: Waiting for review shows only the review task.
    @Test
    fun ac16_theStatusFilter() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("T")), entry(task("R", Phase.PHASE_WAITING_FOR_REVIEW)), entry(task("B", Phase.PHASE_BLOCKED)))
        val vm = vm(core)
        start(vm, "T", "R", "B")

        onMain { vm.toggleFilter(Status.REVIEW) }
        vm.await("Waiting for review applied") { it.ids() == listOf("R") }
    }

    // AC-17 (state): the filters are in the state the day and the week draw their indicator from:
    // active, with the badge's count of chosen values, in Day and in Week.
    @Test
    fun ac17_theActiveFiltersAreInTheDayAndWeekState() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("H", Phase.PHASE_BLOCKED, HIGH)), entry(task("L", priority = LOW)))
        val vm = vm(core)
        start(vm, "H", "L")
        assertFalse("active with nothing chosen", vm.ready().filters.active)

        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Status.BLOCKED) }
        val day = vm.await("two values chosen") { it.filters.count == 2 }
        assertTrue("active in Day", day.filters.active)
        showWeek(vm)
        val week = vm.ready()
        assertEquals("the badge's count in Week", 2, week.filters.count)
        assertTrue("active in Week", week.filters.active)
    }

    // AC-18: the clear action leaves no priority or status filter, and show completed unchanged.
    @Test
    fun ac18_oneActionClearsTheFilters() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("H", Phase.PHASE_BLOCKED, HIGH)), entry(task("L", priority = LOW)), entry(task("D", Phase.PHASE_DONE)))
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(vm, "H", "L", "D")
        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("both applied") { it.ids() == listOf("H") }

        onMain { vm.clearFilters() }
        val s = vm.await("cleared") { !it.filters.active && it.ids() == listOf("H", "L", "D") }
        assertEquals("the filters", TaskFilters(), s.filters)
        assertTrue("show completed changed", s.showCompleted)
    }

    // AC-19: under high, every Week section shows only its high tasks; a section with none is empty
    // and marked filtered (it reads "No matching tasks").
    @Test
    fun ac19_theWeekAgendaFiltersEachDay() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[mon] = view(mon, entry(task("MH", priority = HIGH, day = mon)), entry(task("ML", priority = LOW, day = mon)))
        core.views[tue] = view(tue, entry(task("TH", priority = HIGH)))
        core.views[wed] = view(wed, entry(task("WL", priority = LOW, day = wed)))
        val vm = vm(core)
        start(vm, "TH")
        onMain { vm.toggleFilter(Priority.HIGH) }
        vm.await("high applied") { it.ids() == listOf("TH") }

        showWeek(vm)
        val s = vm.await("the week filtered") { it.idsOn(mon) == listOf("MH") }
        assertEquals("today", listOf("TH"), s.idsOn(tue))
        assertEquals("Wednesday (no high task)", emptyList<String>(), s.idsOn(wed))
        assertTrue("Wednesday isn't marked filtered", s.section(wed).filtered)
        assertTrue("Thursday (empty) isn't marked filtered", s.section(thu).filtered)
    }

    // AC-22: two priorities, then two statuses, are selected together and show either; choosing
    // one again leaves only the other.
    @Test
    fun ac22_multiSelectInBothDimensions() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(
            tue,
            entry(task("H", priority = HIGH)),
            entry(task("M", Phase.PHASE_BLOCKED, MEDIUM)),
            entry(task("L", Phase.PHASE_NEEDS_FOLLOW_UP, LOW)),
            entry(task("R", Phase.PHASE_WAITING_FOR_REVIEW)),
        )
        val vm = vm(core)
        start(vm, "H", "M", "L", "R")

        onMain { vm.toggleFilter(Priority.HIGH) }
        onMain { vm.toggleFilter(Priority.LOW) }
        vm.await("high or low") { it.filters.priorities == setOf(Priority.HIGH, Priority.LOW) && it.ids() == listOf("H", "L") }
        onMain { vm.toggleFilter(Priority.HIGH) }
        vm.await("low alone") { it.filters.priorities == setOf(Priority.LOW) && it.ids() == listOf("L") }
        onMain { vm.toggleFilter(Priority.LOW) }

        onMain { vm.toggleFilter(Status.BLOCKED) }
        onMain { vm.toggleFilter(Status.REVIEW) }
        vm.await("Blocked or review") { it.filters.statuses == setOf(Status.BLOCKED, Status.REVIEW) && it.ids() == listOf("M", "R") }
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("review alone") { it.filters.statuses == setOf(Status.REVIEW) && it.ids() == listOf("R") }
    }

    // AC-23 (state): a filter with a zero count is selectable and leaves Day with no rows under an
    // active filter (the screen reads "No matching tasks").
    @Test
    fun ac23_aZeroCountFilterSelectsAnEmptyDay() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("T")))
        val vm = vm(core)
        start(vm, "T")
        assertEquals("Blocked's count", 0, vm.ready().filterCounts.status[Status.BLOCKED] ?: 0)

        onMain { vm.toggleFilter(Status.BLOCKED) }
        val s = vm.await("Blocked applied") { it.filters.active }
        assertEquals("the rows", emptyList<String>(), s.ids())
    }

    // ---- Navigation, subtasks, reveal (AC-20, AC-21, AC-24) ----

    // AC-20: Blocked stays active and applied on the next day and in the week.
    @Test
    fun ac20_theFiltersPersistAcrossNavigation() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("TB", Phase.PHASE_BLOCKED)), entry(task("TT")))
        core.views[wed] = view(wed, entry(task("WB", Phase.PHASE_BLOCKED, day = wed)), entry(task("WT", day = wed)))
        val vm = vm(core)
        start(vm, "TB", "TT")
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("Blocked applied") { it.ids() == listOf("TB") }

        onMain { vm.go(1) }
        val next = vm.await("the next day, filtered") { it.day == wed && it.ids() == listOf("WB") }
        assertEquals("the filters on the next day", setOf(Status.BLOCKED), next.filters.statuses)
        showWeekFrom(vm)
        val week = vm.await("the week, filtered") { it.idsOn(tue) == listOf("TB") && it.idsOn(wed) == listOf("WB") }
        assertEquals("the filters in the week", setOf(Status.BLOCKED), week.filters.statuses)
    }

    /** Shows Week from whichever day is shown, waiting for the week of today. */
    private suspend fun showWeekFrom(vm: TodayViewModel) {
        onMain { vm.showMode(ViewMode.WEEK) }
        vm.await("the week shown") { it.mode == ViewMode.WEEK && it.week?.firstOrNull()?.day == mon }
    }

    // AC-21: under Blocked, the To do parent P is a context row with only its Blocked subtask, in
    // Day (also when P is collapsed) and in the week agenda.
    @Test
    fun ac21_subtasksUnderANonMatchingParent() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(
            tue,
            entry(task("P"), subs = listOf(sub(task("SB", Phase.PHASE_BLOCKED, parent = "P")), sub(task("ST", parent = "P")))),
            entry(task("Q")),
        )
        val vm = vm(core)
        start(vm, "P", "SB", "ST", "Q")

        onMain { vm.toggleFilter(Status.BLOCKED) }
        val day = vm.await("Blocked applied") { it.ids() == listOf("P", "SB") }
        assertTrue("P isn't a context row", day.row("P").context)
        assertFalse("SB is a context row", day.row("SB").context)

        showWeek(vm)
        val week = vm.await("the week filtered") { it.idsOn(tue) == listOf("P", "SB") }
        assertTrue("P isn't a context row in the week", week.section(tue).rows.first { it.id == "P" }.context)

        onMain { vm.showMode(ViewMode.DAY) }
        vm.await("Day again") { it.mode == ViewMode.DAY && it.ids() == listOf("P", "SB") }
        core.publish(
            view(
                tue,
                entry(task("P", collapsed = true), subs = listOf(sub(task("SB", Phase.PHASE_BLOCKED, parent = "P")), sub(task("ST", parent = "P")))),
                entry(task("Q")),
            ),
        )
        val collapsed = vm.await("P collapsed") { s -> s.rows.firstOrNull { it.id == "P" }?.progress?.expanded == false }
        assertEquals("a collapsed context parent still shows its matching subtask", listOf("P", "SB"), collapsed.ids())
    }

    // AC-24: a reminder opening T, which Blocked hides, clears the filters and T shows; one opening a
    // task the filters show keeps them.
    @Test
    fun ac24_aReminderRevealClearsHidingFilters() = runBlocking<Unit> {
        val core = FiltersCore()
        core.views[tue] = view(tue, entry(task("B", Phase.PHASE_BLOCKED)), entry(task("T")))
        val vm = vm(core)
        start(vm, "B", "T")
        onMain { vm.toggleFilter(Status.BLOCKED) }
        vm.await("Blocked applied") { it.ids() == listOf("B") }

        assertNotNull("no row for B", vm.revealOnToday("B"))
        assertEquals("the filters after revealing a shown task", setOf(Status.BLOCKED), vm.ready().filters.statuses)

        val index = vm.revealOnToday("T")
        val s = vm.await("the filters cleared and T shown") { !it.filters.active && it.ids() == listOf("B", "T") }
        assertEquals("T's row index", s.ids().indexOf("T"), index)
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

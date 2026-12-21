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
import com.connectrpc.Headers
import com.connectrpc.ResponseMessage
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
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
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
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
import dev.nacx.dayplan.proto.dayplan.v1.UndoRequest
import dev.nacx.dayplan.proto.dayplan.v1.UndoResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.MutableStateFlow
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
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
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
import java.util.concurrent.atomic.AtomicReference

/**
 * Acceptance tests of Android editing (README: test/acceptance/android-editing) at the view model:
 * the intents (add, tapCheck, setStatus, setPriority, delete, undoDelete, dismissNotice,
 * onBackground) driven through the public API, on the main dispatcher as the screen calls them,
 * over the real generated client and a [FakeTransport] that plays the core. The fake answers every
 * edit at a fresh revision (or holds the answers behind a latch, or fails them) and sends the day
 * views the test chooses, so "at once" means before the core answers or before a view confirms.
 * What reaches the core is read from the requests the fake received.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class EditingAcceptanceTest {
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

    /** One WatchDay stream the fake core opened: the test sends its views. */
    private class DayStream(private val listener: TransportListener) {
        private val headersSent = CountDownLatch(1)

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
    }

    /** One unary call the fake core received; [revision] is its answer's, once answered OK. */
    private class Call(val method: String, val body: ByteArray) {
        @Volatile var revision: Long = 0
        @Volatile var answered = false
    }

    /**
     * The fake core: WatchDay streams in opening order, every unary call in arrival order, each
     * answered OK at a fresh revision (from 101), unless [fail] returns an error for it. While
     * [gate] is set, every call waits for it before answering (a slow core).
     */
    private class FakeCore {
        val streams: MutableList<DayStream> = Collections.synchronizedList(mutableListOf())
        val calls = CopyOnWriteArrayList<Call>()
        private val revisions = AtomicLong(100)

        @Volatile var gate: CountDownLatch? = null
        @Volatile var fail: (Call) -> TransportResponse? = { null }

        val transport = FakeTransport(
            unary = { path, _, body ->
                val call = Call(path.substringAfterLast('/'), body)
                calls += call
                gate?.await(10, TimeUnit.SECONDS)
                (fail(call) ?: ok(call)).also { call.answered = true }
            },
            stream = { path, l ->
                if (path.endsWith("/WatchDay")) streams += DayStream(l)
                StreamHandle {}
            },
        )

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
                else -> return error(501, "unimplemented", "not faked: ${call.method}")
            }
            return TransportResponse(200, "Content-Type: application/proto\n", bytes)
        }

        /** Waits until the [n]th stream (1-based) is open and returns it. */
        fun stream(n: Int = 1, timeoutMs: Long = 10_000): DayStream {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (streams.size < n) {
                if (System.currentTimeMillis() > deadline) fail("WatchDay stream $n never opened (${streams.size} opened)")
                Thread.sleep(5)
            }
            return streams[n - 1]
        }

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

            fun notFound() = error(404, "not_found", "task not found")

            fun failedPrecondition() = error(400, "failed_precondition", "the step is no longer the newest")

            fun unavailable() = error(503, "unavailable", "core unavailable")
        }
    }

    /** The task a status-changing call targets. */
    private fun Call.taskId(): String = when (method) {
        "StartTask" -> StartTaskRequest.parseFrom(body).taskId
        "CompleteTask" -> CompleteTaskRequest.parseFrom(body).taskId
        "UncompleteTask" -> UncompleteTaskRequest.parseFrom(body).taskId
        "SetPhase" -> SetPhaseRequest.parseFrom(body).taskId
        "SetPriority" -> SetPriorityRequest.parseFrom(body).taskId
        "DeleteTask" -> DeleteTaskRequest.parseFrom(body).taskId
        "SetCollapsed" -> SetCollapsedRequest.parseFrom(body).taskId
        else -> fail("$method has no task id").let { "" }
    }

    private fun holder(core: FakeCore) =
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, FakeHandle()) }
            .also { it.ensureOpen() }

    private fun vm(core: FakeCore, prefs: FakePrefs = FakePrefs(), holder: CoreHolder = holder(core)) =
        TodayViewModel(holder, prefs, fixed).also { vms += it }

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

    private val dec1 = LocalDate.of(2026, 12, 1)
    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)

    private fun date(d: LocalDate) =
        com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

    private fun task(
        id: String,
        phase: Phase = Phase.PHASE_TODO,
        title: String = id,
        parent: String = "",
        priority: dev.nacx.dayplan.proto.dayplan.v1.Priority = dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_UNSPECIFIED,
        note: String = "",
        reopen: Phase = Phase.PHASE_UNSPECIFIED,
    ) = Task.newBuilder().setId(id).setTitle(title).setPhase(phase).setParentId(parent).setPriority(priority)
        .setStatusNote(note).setReopenPhase(reopen).setDay(date(dec1)).build()

    private fun entry(t: Task, carried: Boolean = false, subs: List<Task> = emptyList()) =
        DayTask.newBuilder().setTask(t).setCarriedOver(carried)
            .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun view(revision: Long, vararg entries: DayTask) =
        WatchDayResponse.newBuilder().setDay(date(dec1)).setRevision(revision).addAllTasks(entries.toList())
            .setCounts(DayCounts.newBuilder().setOpen(entries.size)).build()

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    private fun TodayUiState.Ready.row(id: String): RowUi? = rows.firstOrNull { it.id == id }

    private fun TodayUiState.Ready.status(id: String): Status? = row(id)?.status

    /** Starts [vm] on [first] and waits until it shows [ids]. */
    private suspend fun start(core: FakeCore, vm: TodayViewModel, first: WatchDayResponse, vararg ids: String): MutableList<TodayUiState> {
        val seen = record(vm)
        core.stream().send(first)
        vm.await("the first view") { it.ids() == ids.toList() }
        return seen
    }

    // AC-1: "  Buy milk " added from the entry bar appears at once (before the core answers) as a
    // top-level To do row with no priority at the end of today's tasks, after the carried-over
    // one and today's; the core gets AddTask("Buy milk", today, no parent, no position, no
    // priority) with the row's ID, and the confirming view keeps the same row.
    @Test
    fun ac1_addAppendsATrimmedTopLevelTaskForTodayAtTheEnd() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("C"), carried = true), entry(task("A")), entry(task("B"))), "C", "A", "B")

        core.gate = CountDownLatch(1)
        assertTrue("add refused a non-blank title", onMain { vm.add("  Buy milk ") })
        val shown = vm.await("the new row at once, before the core answers", 2_000) { it.rows.size == 4 }
        assertEquals("the rows before the new one", listOf("C", "A", "B"), shown.ids().take(3))
        val row = shown.rows.last()
        assertEquals("Buy milk", row.title)
        assertEquals("the new row's depth", 0, row.depth)
        assertNull("the new row's parent", row.parentId)
        assertEquals(Status.TODO, row.status)
        assertEquals(Priority.NONE, row.priority)
        assertFalse("the new row is carried over", row.carriedOver)

        core.gate!!.countDown()
        val call = core.await("AddTask").single()
        val req = AddTaskRequest.parseFrom(call.body)
        assertEquals("the stored title", "Buy milk", req.title)
        assertEquals("the stored day", date(dec1), req.day)
        assertEquals("the stored parent", "", req.parentTaskId)
        assertEquals("the requested position (none: the end of the day)", "", req.afterTaskId)
        assertEquals("the stored priority", dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_UNSPECIFIED, req.priority)
        assertEquals("the task ID sent (the row's)", row.id, req.taskId)

        core.stream().send(view(call.revision, entry(task("C"), carried = true), entry(task("A")), entry(task("B")), entry(task(row.id, title = "Buy milk"))))
        val confirmed = vm.await("the confirming view") { it.rows.size == 4 }
        assertEquals("the confirmed rows", listOf("C", "A", "B", row.id), confirmed.ids())
    }

    // AC-2: an empty or whitespace-only title adds nothing: add returns false (the field keeps its
    // text), no row appears and the core gets no AddTask.
    @Test
    fun ac2_aBlankTitleAddsNothing() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("A"))), "A")

        assertFalse("add(\"\") accepted", onMain { vm.add("") })
        assertFalse("add(\"   \") accepted", onMain { vm.add("   ") })
        assertFalse("add(tabs and newlines) accepted", onMain { vm.add(" \t\n ") })
        Thread.sleep(300)
        assertEquals("the rows", listOf("A"), vm.ready().ids())
        assertTrue("the core got AddTask: ${core.methods()}", core.methods().none { it == "AddTask" })
    }

    // AC-4: on an empty day, "a", "b" and "c" added in quick succession with a slow core show at
    // once in that order; the core gets the AddTasks one at a time, in that order; the confirming
    // view keeps the order.
    @Test
    fun ac4_repeatedAddsKeepTheirOrder() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5))

        core.gate = CountDownLatch(1)
        for (t in listOf("a", "b", "c")) assertTrue("add(\"$t\") refused", onMain { vm.add(t) })
        vm.await("a, b, c at once", 2_000) { s -> s.rows.map { it.title } == listOf("a", "b", "c") }

        core.await("AddTask", answered = false)
        Thread.sleep(300)
        assertEquals("AddTask calls in flight before the first answer", 1, core.methods().count { it == "AddTask" })

        core.gate!!.countDown()
        val calls = core.await("AddTask", n = 3)
        assertEquals("the order the core got", listOf("a", "b", "c"), calls.map { AddTaskRequest.parseFrom(it.body).title })
        val ids = calls.map { AddTaskRequest.parseFrom(it.body).taskId }
        core.stream().send(view(calls.last().revision, *ids.zip(listOf("a", "b", "c")).map { (id, t) -> entry(task(id, title = t)) }.toTypedArray()))
        val confirmed = vm.await("the confirming view") { s -> s.rows.size == 3 }
        assertEquals("the confirmed order", listOf("a", "b", "c"), confirmed.rows.map { it.title })
        assertEquals("the confirmed rows are the predicted ones", ids, confirmed.ids())
    }

    // AC-5: with completed shown, a check tap on To do, In progress, Done (completed from Review),
    // Feedback and Blocked shows In progress, Done, Review, In progress and In progress at once,
    // and the core gets StartTask, CompleteTask, UncompleteTask, StartTask and StartTask.
    @Test
    fun ac5_theCheckCyclesTheStatus() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(
            core, vm,
            view(
                5,
                entry(task("T1", Phase.PHASE_TODO)),
                entry(task("T2", Phase.PHASE_DOING)),
                entry(task("T3", Phase.PHASE_DONE, reopen = Phase.PHASE_WAITING_FOR_REVIEW)),
                entry(task("T4", Phase.PHASE_WAITING_FOR_FEEDBACK)),
                entry(task("T5", Phase.PHASE_BLOCKED)),
            ),
            "T1", "T2", "T3", "T4", "T5",
        )

        core.gate = CountDownLatch(1)
        for (id in listOf("T1", "T2", "T3", "T4", "T5")) onMain { vm.tapCheck(id) }
        val want = mapOf("T1" to Status.DOING, "T2" to Status.DONE, "T3" to Status.REVIEW, "T4" to Status.DOING, "T5" to Status.DOING)
        vm.await("every new status at once, before the core answers", 2_000) { s -> want.all { (id, st) -> s.status(id) == st } }

        core.gate!!.countDown()
        core.await("StartTask", n = 3)
        core.await("CompleteTask")
        core.await("UncompleteTask")
        val sent = core.calls.associate { it.taskId() to it.method }
        assertEquals(
            "the call per task",
            mapOf("T1" to "StartTask", "T2" to "CompleteTask", "T3" to "UncompleteTask", "T4" to "StartTask", "T5" to "StartTask"),
            sent,
        )
    }

    // AC-7: with completed hidden, a check tap completing In progress task T keeps T in place,
    // shown done (also once the view confirms it), and T leaves the list about 2 s after the tap.
    @Test
    fun ac7_aCompletedTaskStaysForTheGracePeriodThenLeaves() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = false))
        start(core, vm, view(5, entry(task("T", Phase.PHASE_DOING)), entry(task("U"))), "T", "U")

        val tapped = System.nanoTime()
        onMain { vm.tapCheck("T") }
        vm.await("T shown done at once", 1_000) { it.status("T") == Status.DONE }
        val call = core.await("CompleteTask").single()
        core.stream().send(view(call.revision, entry(task("T", Phase.PHASE_DONE, reopen = Phase.PHASE_DOING)), entry(task("U"))))
        Thread.sleep((1_000 - (System.nanoTime() - tapped) / 1_000_000).coerceAtLeast(0))
        val during = vm.ready()
        assertEquals("the rows 1 s after the tap (T in place)", listOf("T", "U"), during.ids())
        assertEquals("T's status 1 s after the tap", Status.DONE, during.status("T"))

        vm.await("T gone after the grace period", 5_000) { it.ids() == listOf("U") }
        val goneMs = (System.nanoTime() - tapped) / 1_000_000
        assertTrue("T left $goneMs ms after the tap, want about 2 s (1.5..3.5 s)", goneMs in 1_500..3_500)
    }

    // AC-7: a second check tap within the grace period reopens T to In progress (UncompleteTask),
    // and T stays in the list after the grace period would have ended.
    @Test
    fun ac7_aTapWithinTheGracePeriodReopensAndKeepsTheTask() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = false))
        start(core, vm, view(5, entry(task("T", Phase.PHASE_DOING)), entry(task("U"))), "T", "U")

        onMain { vm.tapCheck("T") }
        vm.await("T shown done at once", 1_000) { it.status("T") == Status.DONE }
        val complete = core.await("CompleteTask").single()
        core.stream().send(view(complete.revision, entry(task("T", Phase.PHASE_DONE, reopen = Phase.PHASE_DOING)), entry(task("U"))))
        Thread.sleep(500)

        onMain { vm.tapCheck("T") }
        vm.await("T reopened to In progress at once", 1_000) { it.status("T") == Status.DOING }
        val reopen = core.await("UncompleteTask").single()
        assertEquals("the task reopened", "T", reopen.taskId())
        core.stream().send(view(reopen.revision, entry(task("T", Phase.PHASE_DOING)), entry(task("U"))))
        Thread.sleep(2_500)
        assertEquals("the rows after the grace period", listOf("T", "U"), vm.ready().ids())
        assertEquals("T's status after the grace period", Status.DOING, vm.ready().status("T"))
    }

    // AC-9: from the sheet, In progress shows at once and sends SetPhase(In progress) without a
    // note; Done shows at once and sends CompleteTask; To do shows at once and sends SetPhase(To do).
    @Test
    fun ac9_aStatusFromTheSheet() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(core, vm, view(5, entry(task("T"))), "T")

        onMain { vm.setStatus("T", Status.DOING) }
        vm.await("In progress at once") { it.status("T") == Status.DOING }
        val doing = core.await("SetPhase").single()
        SetPhaseRequest.parseFrom(doing.body).let {
            assertEquals("T", it.taskId)
            assertEquals(Phase.PHASE_DOING, it.phase)
            assertFalse("SetPhase(In progress) carries a note", it.hasNote())
        }
        core.stream().send(view(doing.revision, entry(task("T", Phase.PHASE_DOING))))

        onMain { vm.setStatus("T", Status.DONE) }
        vm.await("Done at once") { it.status("T") == Status.DONE }
        val done = core.await("CompleteTask").single()
        assertEquals("T", done.taskId())
        core.stream().send(view(done.revision, entry(task("T", Phase.PHASE_DONE, reopen = Phase.PHASE_DOING))))

        onMain { vm.setStatus("T", Status.TODO) }
        vm.await("To do at once") { it.status("T") == Status.TODO }
        val todo = core.await("SetPhase", n = 2).last()
        SetPhaseRequest.parseFrom(todo.body).let {
            assertEquals("T", it.taskId)
            assertEquals(Phase.PHASE_TODO, it.phase)
        }
    }

    // AC-10: Blocked with "waiting on Ana" shows the Blocked status and the note at once and sends
    // SetPhase(Blocked, "waiting on Ana"); Review with an empty note shows Review with no note and
    // sends SetPhase(Review) with no note.
    @Test
    fun ac10_waitingStatusesAndBlockedTakeAnOptionalNote() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("T")), entry(task("U", note = ""))), "T", "U")

        onMain { vm.setStatus("T", Status.BLOCKED, "waiting on Ana") }
        val blocked = vm.await("Blocked with the note at once") { it.status("T") == Status.BLOCKED }
        assertEquals("T's note at once", "waiting on Ana", blocked.row("T")?.statusNote)
        SetPhaseRequest.parseFrom(core.await("SetPhase").single().body).let {
            assertEquals("T", it.taskId)
            assertEquals(Phase.PHASE_BLOCKED, it.phase)
            assertEquals("the stored note", "waiting on Ana", it.note)
        }

        onMain { vm.setStatus("U", Status.REVIEW, "") }
        val review = vm.await("Review at once") { it.status("U") == Status.REVIEW }
        assertTrue("U shows a note: \"${review.row("U")?.statusNote}\"", review.row("U")?.statusNote.isNullOrEmpty())
        SetPhaseRequest.parseFrom(core.await("SetPhase", n = 2).last().body).let {
            assertEquals("U", it.taskId)
            assertEquals(Phase.PHASE_WAITING_FOR_REVIEW, it.phase)
            assertEquals("the stored note (none)", "", it.note)
        }
    }

    // AC-11: High shows at once and sends SetPriority(High); None shows at once and sends
    // SetPriority(unspecified), which clears it.
    @Test
    fun ac11_setThePriority() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("T"))), "T")

        onMain { vm.setPriority("T", Priority.HIGH) }
        vm.await("High at once") { it.row("T")?.priority == Priority.HIGH }
        val high = core.await("SetPriority").single()
        SetPriorityRequest.parseFrom(high.body).let {
            assertEquals("T", it.taskId)
            assertEquals(dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_HIGH, it.priority)
        }
        core.stream().send(view(high.revision, entry(task("T", priority = dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_HIGH))))
        vm.await("High confirmed") { it.row("T")?.priority == Priority.HIGH }

        onMain { vm.setPriority("T", Priority.NONE) }
        vm.await("None at once") { it.row("T")?.priority == Priority.NONE }
        SetPriorityRequest.parseFrom(core.await("SetPriority", n = 2).last().body).let {
            assertEquals("T", it.taskId)
            assertTrue("SetPriority(None) sends no priority", it.hasPriority())
            assertEquals(dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_UNSPECIFIED, it.priority)
        }
    }

    // AC-12: after the phone completed Q, deleting parent P (two subtasks) removes P and both at
    // once, sends DeleteTask(P) and offers Deleted("P", 2); Undo brings P and its subtasks back at
    // once in their place, clears the notice, and sends one Undo for the phone's client that names
    // the delete's revision (so the core undoes only that step); Q stays completed.
    @Test
    fun ac12_deleteAndUndoRestoresExactlyThatTask() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = true))
        val p = entry(task("P"), subs = listOf(task("S1", parent = "P"), task("S2", Phase.PHASE_DOING, parent = "P")))
        start(core, vm, view(5, entry(task("Q", Phase.PHASE_DOING)), p, entry(task("X"))), "Q", "P", "S1", "S2", "X")

        onMain { vm.tapCheck("Q") }
        val complete = core.await("CompleteTask").single()
        val qDone = entry(task("Q", Phase.PHASE_DONE, reopen = Phase.PHASE_DOING))
        core.stream().send(view(complete.revision, qDone, p, entry(task("X"))))
        vm.await("Q completed") { it.status("Q") == Status.DONE }

        onMain { vm.delete("P") }
        val deleted = vm.await("P and its subtasks gone at once") { it.ids() == listOf("Q", "X") }
        assertEquals("the notice", Notice.Deleted("P", 2), deleted.notice)
        val del = core.await("DeleteTask").single()
        assertEquals("P", del.taskId())
        core.stream().send(view(del.revision, qDone, entry(task("X"))))

        onMain { vm.undoDelete() }
        val back = vm.await("P and its subtasks back at once, in their place") { it.ids() == listOf("Q", "P", "S1", "S2", "X") }
        assertEquals("S2's state after the undo", Status.DOING, back.status("S2"))
        assertNotEquals("the delete's notice still shows after Undo", Notice.Deleted("P", 2), back.notice)
        val undo = core.await("Undo").single()
        UndoRequest.parseFrom(undo.body).let {
            assertTrue("Undo names no step: it could undo another one", it.hasStepRevision())
            assertEquals("the step Undo names (the delete's revision)", del.revision, it.stepRevision)
            assertEquals("Undo's client (the delete's)", DeleteTaskRequest.parseFrom(del.body).clientId, it.clientId)
        }
        core.stream().send(view(undo.revision, qDone, p, entry(task("X"))))
        val after = vm.await("the confirming view") { it.ids() == listOf("Q", "P", "S1", "S2", "X") }
        assertEquals("Q after the undo", Status.DONE, after.status("Q"))
        Thread.sleep(300)
        assertEquals("calls after the undo", listOf("CompleteTask", "DeleteTask", "Undo"), core.methods())
    }

    // AC-13: when the guarded Undo fails (FAILED_PRECONDITION: a synced change dropped the step),
    // nothing comes back, nothing else is sent, and the notice says it can't undo.
    @Test
    fun ac13_undoAfterARemoteChangeRestoresNothing() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("T")), entry(task("X"))), "T", "X")

        onMain { vm.delete("T") }
        vm.await("T gone at once") { it.ids() == listOf("X") }
        val del = core.await("DeleteTask").single()
        core.stream().send(view(del.revision, entry(task("X"))))
        core.fail = { c -> if (c.method == "Undo") FakeCore.failedPrecondition() else null }

        onMain { vm.undoDelete() }
        val after = vm.await("the can't-undo notice") { it.notice == Notice.CantUndo }
        assertEquals("the rows after the failed undo", listOf("X"), after.ids())
        assertEquals("the step Undo named", del.revision, UndoRequest.parseFrom(core.await("Undo").single().body).stepRevision)
        Thread.sleep(300)
        assertEquals("the rows a moment later", listOf("X"), vm.ready().ids())
        assertEquals("calls", listOf("DeleteTask", "Undo"), core.methods())
    }

    // AC-14: the delete's notice and its Undo end when the snackbar goes away (dismissNotice, as
    // its timeout does), when another edit is made from the phone (a check tap, a priority), and
    // when the app leaves the foreground: afterwards undoDelete sends nothing.
    @Test
    fun ac14_theDeleteNoticeEnds() = runBlocking<Unit> {
        val ends = linkedMapOf<String, suspend (TodayViewModel) -> Unit>(
            "dismissed" to { vm -> onMain { vm.dismissNotice() } },
            "another edit (check)" to { vm -> onMain { vm.tapCheck("X") } },
            "another edit (priority)" to { vm -> onMain { vm.setPriority("X", Priority.LOW) } },
            "the app in the background" to { vm -> onMain { vm.onBackground() } },
        )
        for ((what, end) in ends) {
            val core = FakeCore()
            val vm = vm(core)
            start(core, vm, view(5, entry(task("T")), entry(task("X"))), "T", "X")

            onMain { vm.delete("T") }
            vm.await("$what: the notice") { it.notice == Notice.Deleted("T", 0) }
            core.await("DeleteTask")
            end(vm)
            vm.await("$what: the notice gone") { it.notice == null }

            onMain { vm.undoDelete() }
            Thread.sleep(300)
            assertTrue("$what: undoDelete sent Undo: ${core.methods()}", core.methods().none { it == "Undo" })
            assertFalse("$what: T came back", vm.ready().ids().contains("T"))
            vms.remove(vm)
            vm.viewModelScope.cancel()
        }
    }

    // AC-14: a second delete replaces the notice with the newer task's, and its Undo restores only
    // the newer task (one Undo, naming the second delete's revision).
    @Test
    fun ac14_aSecondDeleteReplacesTheNotice() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("T")), entry(task("U")), entry(task("X"))), "T", "U", "X")

        onMain { vm.delete("T") }
        vm.await("T's notice") { it.notice == Notice.Deleted("T", 0) }
        onMain { vm.delete("U") }
        vm.await("U's notice replaces T's") { it.notice == Notice.Deleted("U", 0) && it.ids() == listOf("X") }
        val dels = core.await("DeleteTask", n = 2)
        core.stream().send(view(dels.last().revision, entry(task("X"))))

        onMain { vm.undoDelete() }
        vm.await("U back at once, T still gone") { it.ids() == listOf("U", "X") }
        val undo = core.await("Undo").single()
        assertEquals("the step Undo names (the second delete's)", dels.last().revision, UndoRequest.parseFrom(undo.body).stepRevision)
        Thread.sleep(300)
        assertEquals("Undo calls", 1, core.methods().count { it == "Undo" })
    }

    // AC-15: adding, a check tap, a status and a priority from the sheet show no notice at any
    // point, and undoDelete afterwards sends nothing (nothing offers to undo them).
    @Test
    fun ac15_noNoticeForOtherEdits() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        val seen = start(core, vm, view(5, entry(task("A")), entry(task("B"))), "A", "B")

        assertTrue(onMain { vm.add("New") })
        onMain { vm.tapCheck("A") }
        onMain { vm.setStatus("B", Status.BLOCKED, "on hold") }
        onMain { vm.setPriority("A", Priority.HIGH) }
        core.await("AddTask")
        core.await("StartTask")
        core.await("SetPhase")
        core.await("SetPriority")
        Thread.sleep(300)
        val notices = seen.filterIsInstance<TodayUiState.Ready>().mapNotNull { it.notice }
        assertTrue("notices shown: $notices", notices.isEmpty())

        onMain { vm.undoDelete() }
        Thread.sleep(300)
        assertTrue("undoDelete sent Undo: ${core.methods()}", core.methods().none { it == "Undo" })
    }

    // AC-17: with a slow core, a check tap shows In progress at once and keeps it through views
    // that predate the write (one before the answer, one after it at an older revision) until the
    // view at the answer's revision confirms it: no state in between shows To do again.
    @Test
    fun ac17_aPendingStatusNeverFlickers() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        val seen = start(core, vm, view(5, entry(task("T")), entry(task("X"))), "T", "X")
        val stream = core.stream()

        core.gate = CountDownLatch(1)
        onMain { vm.tapCheck("T") }
        vm.await("In progress at once", 1_000) { it.status("T") == Status.DOING }
        val mark = seen.size

        stream.send(view(6, entry(task("T")), entry(task("X", title = "X2"))))
        vm.await("a stale view before the answer") { s -> s.row("X")?.title == "X2" }
        assertEquals("T after a stale view before the answer", Status.DOING, vm.ready().status("T"))

        core.gate!!.countDown()
        val call = core.await("StartTask").single()
        stream.send(view(call.revision - 1, entry(task("T")), entry(task("X", title = "X3"))))
        vm.await("a stale view after the answer") { s -> s.row("X")?.title == "X3" }
        assertEquals("T after a stale view after the answer", Status.DOING, vm.ready().status("T"))

        stream.send(view(call.revision, entry(task("T", Phase.PHASE_DOING)), entry(task("X", title = "X4"))))
        vm.await("the confirming view") { s -> s.row("X")?.title == "X4" }
        val flicker = seen.drop(mark).filterIsInstance<TodayUiState.Ready>().filter { it.status("T") != Status.DOING }
        assertTrue("T showed another status before the confirming view: ${flicker.map { it.status("T") }}", flicker.isEmpty())
    }

    // AC-17: the same for a priority: High shows at once and stays through stale views until the
    // view at the answer's revision confirms it.
    @Test
    fun ac17_aPendingPriorityNeverFlickers() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        val seen = start(core, vm, view(5, entry(task("T")), entry(task("X"))), "T", "X")
        val stream = core.stream()

        core.gate = CountDownLatch(1)
        onMain { vm.setPriority("T", Priority.HIGH) }
        vm.await("High at once", 1_000) { it.row("T")?.priority == Priority.HIGH }
        val mark = seen.size

        stream.send(view(6, entry(task("T")), entry(task("X", title = "X2"))))
        vm.await("a stale view before the answer") { s -> s.row("X")?.title == "X2" }

        core.gate!!.countDown()
        val call = core.await("SetPriority").single()
        stream.send(view(call.revision - 1, entry(task("T")), entry(task("X", title = "X3"))))
        vm.await("a stale view after the answer") { s -> s.row("X")?.title == "X3" }

        val high = dev.nacx.dayplan.proto.dayplan.v1.Priority.PRIORITY_HIGH
        stream.send(view(call.revision, entry(task("T", priority = high)), entry(task("X", title = "X4"))))
        vm.await("the confirming view") { s -> s.row("X")?.title == "X4" }
        val flicker = seen.drop(mark).filterIsInstance<TodayUiState.Ready>().filter { it.row("T")?.priority != Priority.HIGH }
        assertTrue("T showed another priority before the confirming view: ${flicker.map { it.row("T")?.priority }}", flicker.isEmpty())
    }

    // AC-18: two quick check taps on a To do task, before the first write is answered, show In
    // progress then Done; the core gets StartTask, and only after it answered, CompleteTask.
    @Test
    fun ac18_quickRepeatedTapsApplyInOrder() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, FakePrefs(showCompleted = true))
        start(core, vm, view(5, entry(task("T"))), "T")

        core.gate = CountDownLatch(1)
        onMain { vm.tapCheck("T") }
        vm.await("In progress at once", 1_000) { it.status("T") == Status.DOING }
        onMain { vm.tapCheck("T") }
        vm.await("Done at once", 1_000) { it.status("T") == Status.DONE }

        core.await("StartTask", answered = false)
        Thread.sleep(300)
        assertEquals("calls sent before the first answer", listOf("StartTask"), core.methods())

        core.gate!!.countDown()
        val complete = core.await("CompleteTask").single()
        assertEquals("the calls, in order", listOf("StartTask", "CompleteTask"), core.methods())
        assertTrue("both calls target T", core.calls.all { it.taskId() == "T" })
        core.stream().send(view(complete.revision, entry(task("T", Phase.PHASE_DONE, reopen = Phase.PHASE_DOING))))
        vm.await("Done confirmed") { it.status("T") == Status.DONE }
    }

    // AC-19: a check tap on T, which another client deleted, fails (NOT_FOUND): T goes back to the
    // live view's status and a "Couldn't save" notice with a reason shows; the next view (T gone)
    // removes it. A priority on a deleted task fails the same way.
    @Test
    fun ac19_aFailedEditRevertsWithANotice() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("T")), entry(task("U")), entry(task("X"))), "T", "U", "X")
        core.fail = { c -> if (c.method == "StartTask" || c.method == "SetPriority") FakeCore.notFound() else null }

        onMain { vm.tapCheck("T") }
        val failed = vm.await("the failure notice, T back to the live view") { s ->
            s.notice is Notice.Failed && s.status("T") == Status.TODO
        }
        assertTrue("the failure has no reason", (failed.notice as Notice.Failed).reason.isNotBlank())
        core.stream().send(view(6, entry(task("U")), entry(task("X"))))
        vm.await("T gone with the live view") { it.ids() == listOf("U", "X") }

        onMain { vm.dismissNotice() }
        vm.await("the notice dismissed") { it.notice == null }
        onMain { vm.setPriority("U", Priority.HIGH) }
        val failedPriority = vm.await("the priority failure notice, U back to no priority") { s ->
            s.notice is Notice.Failed && s.row("U")?.priority == Priority.NONE
        }
        assertTrue("the failure has no reason", (failedPriority.notice as Notice.Failed).reason.isNotBlank())
    }

    // AC-19: a failed add (the call fails) removes the pending row, shows the notice and offers
    // its title back to the entry bar.
    @Test
    fun ac19_aFailedAddGivesItsTitleBack() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        start(core, vm, view(5, entry(task("A"))), "A")
        val restored = CopyOnWriteArrayList<String>()
        collectors += scope.launch { vm.restoreTitle.collect { restored += it } }
        core.fail = { c -> if (c.method == "AddTask") FakeCore.unavailable() else null }

        core.gate = CountDownLatch(1)
        assertTrue(onMain { vm.add("Buy milk") })
        vm.await("the pending row", 1_000) { s -> s.rows.map { it.title } == listOf("A", "Buy milk") }
        core.gate!!.countDown()

        val after = vm.await("the pending row gone with a notice") { s -> s.ids() == listOf("A") && s.notice is Notice.Failed }
        assertTrue("the failure has no reason", (after.notice as Notice.Failed).reason.isNotBlank())
        val deadline = System.currentTimeMillis() + 5_000
        while (restored.isEmpty() && System.currentTimeMillis() < deadline) Thread.sleep(10)
        assertEquals("the titles given back to the entry bar", listOf("Buy milk"), restored.toList())
    }

    /** Records the thread each edit call of the generated client is made on. */
    private class RecordingPlanner(private val d: PlannerServiceClientInterface) : PlannerServiceClientInterface by d {
        val threads = ConcurrentHashMap<String, MutableList<String>>()

        private fun rec(method: String) {
            threads.computeIfAbsent(method) { CopyOnWriteArrayList() } += Thread.currentThread().name
        }

        override suspend fun addTask(request: AddTaskRequest, headers: Headers): ResponseMessage<AddTaskResponse> =
            rec("AddTask").let { d.addTask(request, headers) }

        override suspend fun startTask(request: StartTaskRequest, headers: Headers): ResponseMessage<StartTaskResponse> =
            rec("StartTask").let { d.startTask(request, headers) }

        override suspend fun completeTask(request: CompleteTaskRequest, headers: Headers): ResponseMessage<CompleteTaskResponse> =
            rec("CompleteTask").let { d.completeTask(request, headers) }

        override suspend fun uncompleteTask(request: UncompleteTaskRequest, headers: Headers): ResponseMessage<UncompleteTaskResponse> =
            rec("UncompleteTask").let { d.uncompleteTask(request, headers) }

        override suspend fun setPhase(request: SetPhaseRequest, headers: Headers): ResponseMessage<SetPhaseResponse> =
            rec("SetPhase").let { d.setPhase(request, headers) }

        override suspend fun setPriority(request: SetPriorityRequest, headers: Headers): ResponseMessage<SetPriorityResponse> =
            rec("SetPriority").let { d.setPriority(request, headers) }

        override suspend fun deleteTask(request: DeleteTaskRequest, headers: Headers): ResponseMessage<DeleteTaskResponse> =
            rec("DeleteTask").let { d.deleteTask(request, headers) }

        override suspend fun undo(request: UndoRequest, headers: Headers): ResponseMessage<UndoResponse> =
            rec("Undo").let { d.undo(request, headers) }

        override suspend fun setCollapsed(request: SetCollapsedRequest, headers: Headers): ResponseMessage<SetCollapsedResponse> =
            rec("SetCollapsed").let { d.setCollapsed(request, headers) }
    }

    /**
     * Wraps the planner client [holder] hands out once its core is ready. CoreHolder builds the
     * generated client itself and has no seam for a decorator, so this swaps its Ready state
     * (private field "mutableState") by reflection before any view model reads it.
     */
    private suspend fun CoreHolder.wrapPlanner(wrap: (PlannerServiceClientInterface) -> PlannerServiceClientInterface) {
        val ready = withTimeout(5_000) { state.first { it is CoreState.Ready } } as CoreState.Ready
        val field = CoreHolder::class.java.getDeclaredField("mutableState").apply { isAccessible = true }
        @Suppress("UNCHECKED_CAST")
        (field.get(this) as MutableStateFlow<CoreState>).value = ready.copy(planner = wrap(ready.planner))
    }

    // AC-23: every edit in the spec (add, check taps that start, complete and reopen, a status with
    // a note, a priority, a delete and its undo), made from the main thread as the screen makes
    // them, calls the generated client off the main thread. (FakeTransport.threads can't tell: the
    // bridge always calls the transport on its own threads.)
    @Test
    fun ac23_noCoreCallOnTheMainThread() = runBlocking<Unit> {
        val core = FakeCore()
        val holder = holder(core)
        val recording = AtomicReference<RecordingPlanner>()
        holder.wrapPlanner { RecordingPlanner(it).also(recording::set) }
        val vm = vm(core, FakePrefs(showCompleted = true), holder)
        start(
            core, vm,
            view(5, entry(task("A")), entry(task("B")), entry(task("C", Phase.PHASE_DOING)), entry(task("D", Phase.PHASE_DONE, reopen = Phase.PHASE_TODO)), entry(task("P"))),
            "A", "B", "C", "D", "P",
        )

        assertTrue(onMain { vm.add("New") })
        onMain { vm.tapCheck("A") }
        onMain { vm.tapCheck("C") }
        onMain { vm.tapCheck("D") }
        onMain { vm.setStatus("B", Status.BLOCKED, "on hold") }
        onMain { vm.setPriority("B", Priority.HIGH) }
        onMain { vm.delete("P") }
        core.await("DeleteTask")
        onMain { vm.undoDelete() }
        val methods = listOf("AddTask", "StartTask", "CompleteTask", "UncompleteTask", "SetPhase", "SetPriority", "DeleteTask", "Undo")
        for (m in methods) core.await(m)

        val threads = recording.get().threads
        for (m in methods) {
            val on = threads[m].orEmpty()
            assertTrue("$m never went through the generated client", on.isNotEmpty())
            assertTrue("$m was called on the main thread ($on)", on.none { it == MAIN_THREAD })
        }
    }

    private companion object {
        /** The name of the main dispatcher's thread in these tests. */
        const val MAIN_THREAD = "test-main"
    }
}

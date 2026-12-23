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
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.core.resetMainAfter
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset
import java.util.concurrent.Executors

@OptIn(ExperimentalCoroutinesApi::class)
class TodayViewModelTest {
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val vms = mutableListOf<TodayViewModel>()
    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        resetMainAfter(main, vms, scope)
    }

    /** A WatchDay stream that sends [view] and stays open. */
    private fun views(listener: TransportListener, view: WatchDayResponse): StreamHandle {
        Thread {
            listener.onHeaders(200, "Content-Type: application/connect+proto\n")
            listener.onData(envelope(view))
        }.start()
        return StreamHandle { }
    }

    private fun holder(t: FakeTransport, fail: String? = null) =
        CoreHolder({ File("/tmp") }, "", scope) { _, _, _ ->
            if (fail != null) throw Exception(fail)
            Opened(t, FakeHandle())
        }.also { it.ensureOpen() }

    private fun vm(holder: CoreHolder, prefs: FakePrefs) = TodayViewModel(holder, prefs, fixed).also {
        vms += it
        scope.launch { it.state.collect {} }
    }

    private val view = WatchDayResponse.newBuilder()
        .setDay(com.google.type.Date.newBuilder().setYear(2026).setMonth(12).setDay(1))
        .addTasks(DayTask.newBuilder().setTask(Task.newBuilder().setId("open").setPhase(Phase.PHASE_TODO)))
        .addTasks(DayTask.newBuilder().setTask(Task.newBuilder().setId("done").setPhase(Phase.PHASE_DONE)))
        .setCounts(DayCounts.newBuilder().setOpen(1).setDone(1))
        .build()

    // unified-filters: the filters' leave diff runs on the state's upstream, so an active filter
    // doesn't keep the WatchDay stream open once the screen stops collecting (ADR 0028).
    @Test
    fun theStreamStopsInTheBackgroundWithAFilterActive(): Unit = runBlocking {
        val cancelled = java.util.concurrent.CountDownLatch(1)
        val t = FakeTransport(stream = { _, l -> views(l, view); StreamHandle { cancelled.countDown() } })
        val vm = TodayViewModel(holder(t), FakePrefs(), fixed).also { vms += it }
        val collector = scope.launch { vm.state.collect {} }
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready } }
        vm.toggleFilter(Priority.HIGH)
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready && it.filters.active } }
        collector.cancel()
        // WhileSubscribed(5 s): the stream is cancelled once the stop timeout passes.
        assertEquals(true, cancelled.await(10, java.util.concurrent.TimeUnit.SECONDS))
    }

    @Test
    fun theDoneCountTogglesCompletedTasksAndStoresTheChoice(): Unit = runBlocking {
        val prefs = FakePrefs()
        val vm = vm(holder(FakeTransport(stream = { _, l -> views(l, view) })), prefs)
        val hidden = withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready } } as TodayUiState.Ready
        assertEquals(listOf("open"), hidden.rows.map { it.id })
        assertEquals(Counts(open = 1, inProgress = 0, done = 1), hidden.counts)

        vm.toggleShowCompleted()
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready && it.showCompleted && it.rows.size == 2 } }
        assertEquals(true, prefs.stored.value)

        vm.toggleShowCompleted()
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready && !it.showCompleted && it.rows.size == 1 } }
        assertEquals(false, prefs.stored.value)
    }

    @Test
    fun aStoredChoiceShowsCompletedTasks(): Unit = runBlocking {
        val vm = vm(holder(FakeTransport(stream = { _, l -> views(l, view) })), FakePrefs(showCompleted = true))
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready && it.rows.size == 2 } }
    }

    @Test
    fun aCoreThatFailedShowsItsReason(): Unit = runBlocking {
        val vm = vm(holder(FakeTransport(), fail = "disk full"), FakePrefs())
        val s = withTimeout(5_000) { vm.state.first { it is TodayUiState.Failed } }
        assertEquals(TodayUiState.Failed("disk full"), s)
    }

    // Back from the background (the stream stopped after the 5 s grace), the screen keeps the last
    // view until the new stream's first view: never Starting, so the list (and its scroll) stays.
    @Test
    fun aRestartedStreamKeepsTheLastView(): Unit = runBlocking {
        val opened = java.util.concurrent.atomic.AtomicInteger()
        val t = FakeTransport(stream = { _, l ->
            if (opened.incrementAndGet() == 1) {
                views(l, view)
            } else {
                // The new stream is open but its first view hasn't arrived yet.
                Thread { l.onHeaders(200, "Content-Type: application/connect+proto\n") }.start()
                StreamHandle { }
            }
        })
        val vm = TodayViewModel(holder(t), FakePrefs(), fixed).also { vms += it }
        val first = scope.launch { vm.state.collect {} }
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready } }
        first.cancel()
        Thread.sleep(5_600)

        val seen = java.util.Collections.synchronizedList(mutableListOf<TodayUiState>())
        val again = scope.launch { vm.state.collect { seen += it } }
        withTimeout(5_000) { while (opened.get() < 2) kotlinx.coroutines.delay(10) }
        Thread.sleep(300)
        again.cancel()
        val starting = seen.filterIsInstance<TodayUiState.Starting>()
        assertEquals("states seen after coming back: $seen", emptyList<TodayUiState>(), starting)
        assertEquals(listOf("open"), (seen.last() as TodayUiState.Ready).rows.map { it.id })
    }

    // The check tap maps the shown status to the desktop's click: To do and waiting statuses start,
    // In progress completes, Done reopens; each tap reads what the screen shows (pending included).
    @Test
    fun aCheckTapSendsTheIntentForTheShownStatus(): Unit = runBlocking {
        val waiting = WatchDayResponse.newBuilder(view)
            .addTasks(DayTask.newBuilder().setTask(Task.newBuilder().setId("w").setPhase(Phase.PHASE_BLOCKED).setStatusNote("Ana")))
            .build()
        val answer = dev.nacx.dayplan.proto.dayplan.v1.StartTaskResponse.newBuilder().setRevision(1).build().toByteArray()
        val t = FakeTransport(
            unary = { _, _, _ -> dev.nacx.dayplan.core.TransportResponse(200, "Content-Type: application/proto\n", answer) },
            stream = { _, l -> views(l, waiting) },
        )
        val vm = vm(holder(t), FakePrefs(showCompleted = true))
        withTimeout(5_000) { vm.state.first { it is TodayUiState.Ready } }
        vm.tapCheck("open")
        vm.tapCheck("open")
        vm.tapCheck("done")
        vm.tapCheck("w")
        val s = withTimeout(5_000) {
            vm.state.first { it is TodayUiState.Ready && it.rows.first { r -> r.id == "w" }.status == Status.DOING }
        } as TodayUiState.Ready
        assertEquals(Status.DONE, s.rows.first { it.id == "open" }.status)
        assertEquals(Status.TODO, s.rows.first { it.id == "done" }.status)
        assertEquals(null, s.rows.first { it.id == "w" }.statusNote) // starting clears the note (ADR 0025)
        withTimeout(5_000) { while (synchronized(t) { t.paths.count { !it.endsWith("WatchDay") } } < 4) kotlinx.coroutines.delay(10) }
        assertEquals(
            listOf("StartTask", "CompleteTask", "UncompleteTask", "StartTask"),
            synchronized(t) { t.paths.filter { !it.endsWith("WatchDay") }.map { it.substringAfterLast('/') } },
        )
    }

    @Test
    fun failedEditReasonsAreShort() {
        assertEquals("the task was deleted elsewhere", TodayViewModel.reason(com.connectrpc.ConnectException(com.connectrpc.Code.NOT_FOUND)))
        assertEquals("the planner couldn't be reached", TodayViewModel.reason(IllegalStateException()))
    }
}

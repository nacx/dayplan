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

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.font.FontWeight
import com.connectrpc.getOrThrow
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.ReminderPresets
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.Transport
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.ClearReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.ClearReminderResponse
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.LinkCandidate
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.LinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.LinkTasksResponse
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.SearchLinkCandidatesRequest
import dev.nacx.dayplan.proto.dayplan.v1.SearchLinkCandidatesResponse
import dev.nacx.dayplan.proto.dayplan.v1.Series
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetRecurrenceResponse
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderResponse
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.StopRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.StopRecurrenceResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskLink
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.UnlinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.UnlinkTasksResponse
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskResponse
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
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
import java.time.ZoneId
import java.time.ZonedDateTime
import java.util.Collections
import java.util.Locale
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicLong
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * Acceptance tests of the Android task detail (README: test/acceptance/android-details) at the
 * model: [DetailModel]'s public API (the stack and every intent) driven on the main dispatcher as
 * the page calls it, over the real generated client and a [TaskCore] that plays the core (WatchTask
 * per requested task, every write answered at a fresh revision, held behind a gate or failed). The
 * edits go through a recording [EditSink] on the one [Pending], as Today's send path does, so "at
 * once" means before the core answers. The list's rows are read through `predict` and `rows`, the
 * way Today shows them. Plus the pure parts the page renders with: per-view settling, the notes
 * renderer and its link allowlist, `takeCodePoints` and `reminderWhen`.
 *
 * Today is Tuesday 22 December 2026, 10:20 in Europe/Madrid, as in the spec.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class DetailsAcceptanceTest {
    private val main = Executors.newSingleThreadExecutor { r -> Thread(r, MAIN_THREAD) }.asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        scope.cancel()
        runBlocking(main) {}
        Dispatchers.resetMain()
        main.close()
    }

    // ---- The fake core ----

    /** One unary call the fake core received; [revision] is its answer's, once answered OK. */
    private class Call(val method: String, val body: ByteArray) {
        @Volatile var revision: Long = 0
        @Volatile var answered = false
    }

    /**
     * The fake core: WatchTask streams per requested task (each opens on that task's current view,
     * when there is one), every unary call in arrival order, answered OK at a fresh revision (from
     * 101) unless [fail] returns an error. While [gate] is set, every call waits for it (a slow
     * core). SearchLinkCandidates answers [candidates].
     */
    private class TaskCore : Transport {
        inner class Stream(val id: String, private val listener: TransportListener) {
            private val headersSent = CountDownLatch(1)

            @Volatile var cancelled = false

            fun open() {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
                views[id]?.let { send(it) }
            }

            fun send(view: WatchTaskResponse) {
                headersSent.await(5, TimeUnit.SECONDS)
                if (!cancelled) listener.onData(envelope(view))
            }
        }

        val streams: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val views = ConcurrentHashMap<String, WatchTaskResponse>()
        val calls = CopyOnWriteArrayList<Call>()
        private val revisions = AtomicLong(100)

        @Volatile var gate: CountDownLatch? = null
        @Volatile var fail: (Call) -> TransportResponse? = { null }
        @Volatile var candidates: List<LinkCandidate> = emptyList()

        override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
            val call = Call(path.substringAfterLast('/'), body)
            calls += call
            if (call.method != "SearchLinkCandidates") gate?.await(10, TimeUnit.SECONDS)
            return (fail(call) ?: ok(call)).also { call.answered = true }
        }

        override fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle {
            if (!path.endsWith("/WatchTask")) return StreamHandle {}
            val s = Stream(WatchTaskRequest.parseFrom(unwrap(body)).taskId, listener)
            streams += s
            Thread { s.open() }.start()
            return StreamHandle { s.cancelled = true }
        }

        /** Makes [view] the current view of its task and sends it on that task's open streams. */
        fun publish(view: WatchTaskResponse) = publish(view.task.id, view)

        /** Makes [view] the current view of task [id] (a deleted view names none) and sends it. */
        fun publish(id: String, view: WatchTaskResponse) {
            views[id] = view
            synchronized(streams) { streams.toList() }.filter { !it.cancelled && it.id == id }.forEach { it.send(view) }
        }

        /** The task IDs WatchTask was opened for, in order. */
        fun watched(): List<String> = synchronized(streams) { streams.map { it.id } }

        private fun ok(call: Call): TransportResponse {
            if (call.method == "SearchLinkCandidates") {
                return TransportResponse(200, "Content-Type: application/proto\n", SearchLinkCandidatesResponse.newBuilder().addAllCandidates(candidates).build().toByteArray())
            }
            val r = revisions.incrementAndGet()
            call.revision = r
            val bytes = when (call.method) {
                "AddTask" -> {
                    val req = AddTaskRequest.parseFrom(call.body)
                    AddTaskResponse.newBuilder().setRevision(r)
                        .setTask(Task.newBuilder().setId(req.taskId).setTitle(req.title).setParentId(req.parentTaskId)).build().toByteArray()
                }
                "UpdateTask" -> UpdateTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "StartTask" -> StartTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "CompleteTask" -> CompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "UncompleteTask" -> UncompleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetPhase" -> SetPhaseResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetPriority" -> SetPriorityResponse.newBuilder().setRevision(r).build().toByteArray()
                "DeleteTask" -> DeleteTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "DropTask" -> DropTaskResponse.newBuilder().setRevision(r).build().toByteArray()
                "LinkTasks" -> LinkTasksResponse.newBuilder().setRevision(r).build().toByteArray()
                "UnlinkTasks" -> UnlinkTasksResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetRecurrence" -> SetRecurrenceResponse.newBuilder().setRevision(r).build().toByteArray()
                "StopRecurrence" -> StopRecurrenceResponse.newBuilder().setRevision(r).build().toByteArray()
                "SetReminder" -> SetReminderResponse.newBuilder().setRevision(r).build().toByteArray()
                "ClearReminder" -> ClearReminderResponse.newBuilder().setRevision(r).build().toByteArray()
                else -> return error(501, "unimplemented", "not faked: ${call.method}")
            }
            return TransportResponse(200, "Content-Type: application/proto\n", bytes)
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

            /** A stream request's message: the body without its Connect envelope, when it has one. */
            fun unwrap(body: ByteArray): ByteArray =
                if (body.size >= 5 && body[0].toInt() == 0 && ByteBuffer.wrap(body, 1, 4).int == body.size - 5) body.copyOfRange(5, body.size) else body
        }
    }

    /**
     * The send path the detail is given (Today's, as [EditSink]): each edit is added to the one
     * [Pending] and sent through the core's writer; an answer settles it, a failure drops it with a
     * "Couldn't save" notice. Deletes and notices are recorded (and a delete is sent as one).
     */
    private class Sink(private val holder: CoreHolder, private val pending: Pending) : EditSink {
        val edits = CopyOnWriteArrayList<Edit>()
        val deletes = CopyOnWriteArrayList<Triple<DayTask, Int, LocalDate>>()
        val notices = CopyOnWriteArrayList<Notice>()

        override fun edit(e: Edit, send: suspend (PlannerServiceClientInterface) -> Long): Long? {
            val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return null
            edits += e
            val token = pending.add(e)
            holder.writer.submit(
                send = { send(planner) },
                onDone = { r ->
                    r.onSuccess { pending.settle(token, it) }.onFailure {
                        pending.drop(token)
                        notices += Notice.Failed(it.message ?: "")
                    }
                },
            )
            return token
        }

        override fun delete(snapshot: DayTask, index: Int, day: LocalDate) {
            deletes += Triple(snapshot, index, day)
            edit(Edit.Delete(snapshot.task.id, snapshot, index, day)) { p ->
                p.deleteTask(DeleteTaskRequest.newBuilder().setClientId("android-today").setTaskId(snapshot.task.id).build()).getOrThrow().revision
            }
        }

        override fun notify(notice: Notice) {
            notices += notice
        }
    }

    /** A detail model on [core], with its handle, the one [Pending] and the recording sink. */
    private class Fixture(val model: DetailModel, val pending: Pending, val sink: Sink, val handle: FakeHandle)

    private fun fixture(core: TaskCore, clock: Clock = fixed): Fixture = runBlocking {
        val handle = FakeHandle()
        val holder = CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core, handle) }
        holder.ensureOpen()
        withTimeout(10_000) { holder.state.first { it is CoreState.Ready } }
        val pending = Pending()
        val sink = Sink(holder, pending)
        Fixture(DetailModel(scope, holder, pending, sink, clock), pending, sink, handle)
    }

    /** Runs [block] on the main dispatcher, where the page calls the intents. */
    private fun <T> onMain(block: () -> T): T = runBlocking { withContext(Dispatchers.Main) { block() } }

    /** Waits until the shown detail satisfies [ok] and returns it. */
    private fun DetailModel.await(what: String, timeoutMs: Long = 10_000, ok: (DetailUi) -> Boolean): DetailUi = runBlocking {
        try {
            withTimeout(timeoutMs) { detail.first { it != null && ok(it) } }!!
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the detail is ${detail.value}", e)
        }
    }

    /** Waits until the stack is [ids]. */
    private fun DetailModel.awaitStack(what: String, vararg ids: String, timeoutMs: Long = 10_000) = runBlocking {
        try {
            withTimeout(timeoutMs) { stack.first { it == ids.toList() } }
        } catch (e: Exception) {
            throw AssertionError("$what: the stack never read ${ids.toList()}; it is ${stack.value}", e)
        }
    }

    /** Waits until the detail is closed (no detail shown). */
    private fun DetailModel.awaitClosed(what: String) = runBlocking {
        try {
            withTimeout(10_000) { stack.first { it.isEmpty() } }
            withTimeout(10_000) { detail.first { it == null } }
        } catch (e: Exception) {
            throw AssertionError("$what: the detail never closed; stack ${stack.value}, detail ${detail.value}", e)
        }
    }

    /** Opens task [id]'s detail and waits for its first view. */
    private fun Fixture.open(id: String): DetailUi {
        onMain { model.open(id) }
        return model.await("$id's detail") { it.id == id }
    }

    // ---- Fixtures ----

    private val madrid = ZoneId.of("Europe/Madrid")
    private val fixed = Clock.fixed(ZonedDateTime.of(2026, 12, 22, 10, 20, 0, 0, madrid).toInstant(), madrid)
    private val dec22 = LocalDate.of(2026, 12, 22)
    private val dec23 = LocalDate.of(2026, 12, 23)
    private val thu = LocalDate.of(2026, 12, 24)
    private val fri = LocalDate.of(2026, 12, 25)

    private fun date(d: LocalDate) =
        com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

    private fun ts(at: Instant) = Timestamp.newBuilder().setSeconds(at.epochSecond).setNanos(at.nano).build()

    private fun at(day: LocalDate, h: Int, m: Int): Instant = day.atTime(h, m).atZone(madrid).toInstant()

    private fun task(
        id: String,
        title: String = id,
        day: LocalDate = dec22,
        phase: Phase = Phase.PHASE_TODO,
        parent: String = "",
        notes: String = "",
        note: String = "",
        priority: ProtoPriority = ProtoPriority.PRIORITY_UNSPECIFIED,
        links: List<Pair<String, LinkRole>> = emptyList(),
        remind: Instant? = null,
        series: String = "",
    ): Task {
        val b = Task.newBuilder().setId(id).setTitle(title).setDay(date(day)).setPhase(phase).setParentId(parent)
            .setNotes(notes).setStatusNote(note).setPriority(priority).setSeriesId(series)
            .addAllLinks(links.map { (other, role) -> TaskLink.newBuilder().setTaskId(other).setRole(role).build() })
        if (remind != null) b.setRemindAt(ts(remind))
        return b.build()
    }

    private fun entry(t: Task, subs: List<Task> = emptyList(), hasNotes: Boolean = t.notes.isNotEmpty()) =
        DayTask.newBuilder().setTask(t.toBuilder().setNotes("")).setHasNotes(hasNotes)
            .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun view(
        revision: Long,
        t: Task,
        subs: List<Task> = emptyList(),
        related: List<Task> = emptyList(),
        series: List<Series> = emptyList(),
        blocked: Boolean = false,
    ) = WatchTaskResponse.newBuilder().setRevision(revision).setTask(t)
        .addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() })
        .addAllRelated(related).addAllSeries(series).setBlockedByPrerequisite(blocked).build()

    private fun deleted(revision: Long) = WatchTaskResponse.newBuilder().setRevision(revision).setDeleted(true).build()

    private fun dayView(revision: Long, vararg entries: DayTask, series: List<Series> = emptyList()) =
        WatchDayResponse.newBuilder().setDay(date(dec22)).setRevision(revision).addAllTasks(entries.toList())
            .addAllSeries(series).setCounts(DayCounts.newBuilder().setOpen(entries.size)).build()

    private val daily = Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance()).build()

    private fun series(id: String, r: Recurrence) = Series.newBuilder().setId(id).setRecurrence(r).setAnchor(date(dec22)).build()

    /** The row of [id] as Today shows it, with [edits] predicted on [day]. */
    private fun row(day: WatchDayResponse, edits: List<Edit>, id: String): RowUi =
        rows(predict(day, edits), true, emptySet(), fixed.instant(), madrid).firstOrNull { it.id == id }
            ?: throw AssertionError("no row $id in ${rows(predict(day, edits), true, emptySet(), fixed.instant(), madrid).map { it.id }}")

    private fun DetailUi.subtaskTitles() = subtasks.map { it.title }

    private fun DetailUi.linkIds(group: LinkGroup) = links.firstOrNull { it.group == group }?.links.orEmpty().map { it.id }

    // ---- AC-1, AC-13: the stack ----

    // AC-1: a row's tap opens that task's detail: the stack holds it, WatchTask is opened for it, and
    // the detail shows its title, day, status and note, priority, notes and depth 0.
    @Test
    fun ac1_openShowsTheTasksView() {
        val core = TaskCore()
        core.publish(
            view(
                5,
                task("T", "Buy paint", day = dec23, phase = Phase.PHASE_BLOCKED, note = "waiting on Ana", priority = ProtoPriority.PRIORITY_HIGH, notes = "# Plan"),
            ),
        )
        val f = fixture(core)
        val d = f.open("T")
        assertEquals(listOf("T"), f.model.stack.value)
        assertEquals("the stream opened", listOf("T"), core.watched())
        assertEquals("Buy paint", d.title)
        assertEquals("the app bar's day (the task's own)", dec23, d.day)
        assertEquals(Status.BLOCKED, d.status)
        assertEquals("waiting on Ana", d.statusNote)
        assertEquals(Priority.HIGH, d.priority)
        assertEquals("# Plan", d.notes)
        assertFalse(d.done)
        assertFalse(d.isSubtask)
        assertEquals("opened from the list", 0, d.depth)
    }

    // AC-1 (two views, ADR 0045): with the list and the detail both live, an answered edit stays
    // predicted on the view that hasn't reached its revision, and is dropped only once both have, in
    // either arrival order; a view that isn't live doesn't hold it back.
    @Test
    fun ac1_editsSettleOnTheListAndTheDetailInEitherOrder() {
        for (listFirst in listOf(true, false)) {
            val p = Pending()
            p.live(setOf(ViewKey.List, ViewKey.Task("T")))
            val e = Edit.Rename("T", "Buy paint")
            p.settle(p.add(e), 10)
            val (firstView, secondView) = if (listFirst) ViewKey.List to ViewKey.Task("T") else ViewKey.Task("T") to ViewKey.List
            p.received(firstView, 10)
            assertFalse("$firstView at 10 still predicts the edit", e in p.pendingFor(firstView, 10))
            assertTrue("$secondView at 9 no longer predicts the edit", e in p.pendingFor(secondView, 9))
            assertTrue("the edit was dropped before $secondView reached it", e in p.edits.value)
            p.received(secondView, 10)
            assertFalse("the edit is still pending once both views reached it", e in p.edits.value)
        }

        val p = Pending()
        p.live(setOf(ViewKey.List))
        val e = Edit.Rename("T", "x")
        p.settle(p.add(e), 10)
        p.received(ViewKey.List, 10)
        assertFalse("a closed detail's view held the edit back", e in p.edits.value)

        val q = Pending()
        q.live(setOf(ViewKey.List, ViewKey.Task("T")))
        q.received(ViewKey.List, 12)
        q.received(ViewKey.Task("T"), 12)
        val late = Edit.Rename("T", "y")
        q.settle(q.add(late), 11)
        assertFalse("an answer older than both views wasn't dropped at once", late in q.edits.value)
    }

    // AC-13: following U then V pushes their details (depth 1, 2); Back shows V's caller U, then T,
    // then closes (back() false once closed). Opening from the list starts the stack over.
    @Test
    fun ac13_followingLinksStacksAndBackUnwinds() {
        val core = TaskCore()
        core.publish(view(5, task("T", links = listOf("U" to LinkRole.LINK_ROLE_BLOCKED_BY)), related = listOf(task("U"))))
        core.publish(view(5, task("U", links = listOf("V" to LinkRole.LINK_ROLE_BLOCKED_BY, "T" to LinkRole.LINK_ROLE_BLOCKS)), related = listOf(task("V"), task("T"))))
        core.publish(view(5, task("V", links = listOf("U" to LinkRole.LINK_ROLE_BLOCKS)), related = listOf(task("U"))))
        val f = fixture(core)
        f.open("T")

        onMain { f.model.follow("U") }
        assertEquals(1, f.model.await("U's detail") { it.id == "U" }.depth)
        onMain { f.model.follow("V") }
        assertEquals(2, f.model.await("V's detail") { it.id == "V" }.depth)
        assertEquals(listOf("T", "U", "V"), f.model.stack.value)

        assertTrue(onMain { f.model.back() })
        f.model.await("Back to U") { it.id == "U" }
        assertTrue(onMain { f.model.back() })
        f.model.await("Back to T") { it.id == "T" && it.depth == 0 }
        assertTrue(onMain { f.model.back() })
        f.model.awaitClosed("the last Back")
        assertFalse("back() with no detail open", onMain { f.model.back() })

        f.open("T")
        onMain { f.model.follow("U") }
        f.model.await("U again") { it.id == "U" }
        onMain { f.model.open("V") }
        f.model.awaitStack("open from the list starts over", "V")
    }

    // ---- AC-2: the sheet's controls ----

    // AC-2: on a task of another day (Wednesday, shown from a link or the week), Blocked with "waiting
    // on Ana", High and Move to day… the 24th each show at once and send what the sheet sent, for that
    // task and its own day.
    @Test
    fun ac2_theSheetsActionsOnATaskOfAnotherDay() {
        val core = TaskCore()
        core.publish(view(5, task("T", day = dec23)))
        val f = fixture(core)
        f.open("T")

        core.gate = CountDownLatch(1)
        onMain { f.model.setStatus(Status.BLOCKED, "waiting on Ana") }
        onMain { f.model.setPriority(Priority.HIGH) }
        f.model.await("Blocked with its note and High at once", 2_000) {
            it.status == Status.BLOCKED && it.statusNote == "waiting on Ana" && it.priority == Priority.HIGH
        }
        core.gate!!.countDown()
        val phase = SetPhaseRequest.parseFrom(core.await("SetPhase").single().body)
        assertEquals("T", phase.taskId)
        assertEquals(Phase.PHASE_BLOCKED, phase.phase)
        assertEquals("waiting on Ana", phase.note)
        val prio = SetPriorityRequest.parseFrom(core.await("SetPriority").single().body)
        assertEquals("T", prio.taskId)
        assertEquals(ProtoPriority.PRIORITY_HIGH, prio.priority)

        onMain { f.model.moveToDay(thu) }
        val drop = DropTaskRequest.parseFrom(core.await("DropTask").single().body)
        assertEquals("T", drop.taskId)
        assertEquals("Move to day… lands on the 24th", date(thu), drop.day)
        assertEquals("the end of the day: no row above", "", drop.aboveTaskId)
        assertEquals("the end of the day: no row below", "", drop.belowTaskId)
        assertEquals("the end of the day: no parent", "", drop.parentTaskId)
        assertTrue("Move to day… isn't an Edit.Move of T: ${f.sink.edits}", f.sink.edits.any { it is Edit.Move && it.id == "T" })
    }

    // AC-2: Delete deletes the shown task (with Undo, through Today's delete with the snapshot from
    // the task view and the task's own day) and closes every open detail; the own delete's later
    // deleted view shows no "This task was deleted".
    @Test
    fun ac2_deleteClosesEveryDetail() {
        val core = TaskCore()
        core.publish(view(5, task("T", links = listOf("U" to LinkRole.LINK_ROLE_BLOCKED_BY)), related = listOf(task("U", day = thu))))
        core.publish(view(5, task("U", day = thu, links = listOf("T" to LinkRole.LINK_ROLE_BLOCKS)), subs = listOf(task("U1", parent = "U", day = thu)), related = listOf(task("T"))))
        val f = fixture(core)
        f.open("T")
        onMain { f.model.follow("U") }
        f.model.await("U's detail") { it.id == "U" }

        onMain { f.model.delete() }
        f.model.awaitClosed("Delete")
        val (snapshot, _, day) = f.sink.deletes.single()
        assertEquals("the deleted task", "U", snapshot.task.id)
        assertEquals("the snapshot keeps its subtasks (Undo brings them back)", listOf("U1"), snapshot.subtasksList.map { it.task.id })
        assertEquals("the delete's day is U's own", thu, day)

        core.publish("U", deleted(200))
        Thread.sleep(300)
        assertFalse("the own delete showed \"This task was deleted\"", Notice.TaskDeleted in f.sink.notices)
    }

    // ---- AC-3: rename ----

    // AC-3: a rename shows at once in the detail and on the row (before the core answers), trimmed,
    // and sends UpdateTask(title) for the task.
    @Test
    fun ac3_renameShowsAtOnceAndSendsUpdateTask() {
        val core = TaskCore()
        core.publish(view(5, task("T", "Buy pant")))
        val f = fixture(core)
        f.open("T")

        core.gate = CountDownLatch(1)
        onMain { f.model.rename("  Buy paint ") }
        f.model.await("the new title at once", 2_000) { it.title == "Buy paint" }
        assertEquals("the row at once", "Buy paint", row(dayView(5, entry(task("T", "Buy pant"))), f.pending.edits.value, "T").title)

        core.gate!!.countDown()
        val req = UpdateTaskRequest.parseFrom(core.await("UpdateTask").single().body)
        assertEquals("T", req.task.id)
        assertEquals("Buy paint", req.task.title)
        assertEquals(listOf("title"), req.updateMask.pathsList)
    }

    // AC-3: an empty or blank title sends nothing and the detail keeps the saved title.
    @Test
    fun ac3_aBlankTitleSendsNothing() {
        val core = TaskCore()
        core.publish(view(5, task("T", "Buy paint")))
        val f = fixture(core)
        f.open("T")
        onMain { f.model.rename("") }
        onMain { f.model.rename("   ") }
        Thread.sleep(500)
        assertTrue("a blank title reached the core: ${core.methods()}", core.methods().none { it == "UpdateTask" })
        assertEquals("Buy paint", f.model.detail.value?.title)
    }

    // AC-3: titles are cut at 1,000 code points, never inside a surrogate pair.
    @Test
    fun ac3_titlesCountCodePoints() {
        val emoji = "😀".repeat(1_001)
        val cut = emoji.takeCodePoints(1_000)
        assertEquals("code points kept", 1_000, cut.codePointCount(0, cut.length))
        assertEquals("UTF-16 units kept", 2_000, cut.length)
        assertEquals("a😀", "a😀b".takeCodePoints(2))
        assertEquals("ab", "ab".takeCodePoints(5))
        assertEquals("", "abc".takeCodePoints(0))
    }

    // ---- AC-4, AC-6: notes rendering ----

    private val colors = NotesColors(Color.Black, Color.Gray, Color.Blue, Color.LightGray)
    private val planNotes = "# Plan\n- [ ] call\n- [x] book\n**bold** [site](https://example.com)"

    // AC-4: AC-4's notes render as a heading, two checkboxes (call unchecked on line 1, book checked
    // on line 2), bold text and a link to https://example.com, with none of the Markdown showing.
    @Test
    fun ac4_notesRenderWithoutTheirMarkup() {
        val r = renderNotes(planNotes, colors)
        val text = r.text.text
        for (word in listOf("Plan", "call", "book", "bold", "site")) assertTrue("\"$word\" isn't in the rendered text \"$text\"", text.contains(word))
        for (markup in listOf("#", "**", "[ ]", "[x]", "](", "https://example.com")) {
            assertFalse("the rendered text shows the markup \"$markup\": \"$text\"", text.contains(markup))
        }
        assertEquals("the checkboxes (line, checked)", listOf(1 to false, 2 to true), r.checkboxes.map { it.line to it.checked })
        val bold = text.indexOf("bold")
        assertTrue(
            "\"bold\" isn't bold",
            r.text.spanStyles.any { it.item.fontWeight == FontWeight.Bold && it.start <= bold && it.end >= bold + 4 },
        )
        val plan = text.indexOf("Plan")
        assertTrue("the heading has no style of its own", r.text.spanStyles.any { it.start <= plan && it.end >= plan + 4 })
        val urls = r.text.getLinkAnnotations(0, text.length).map { (it.item as? LinkAnnotation.Url)?.url }
        assertEquals("the links", listOf("https://example.com"), urls)
    }

    // AC-4: every checkbox maps to the source line the shared toggle cases (test/fixtures/notes.json)
    // toggle, and no other line has one.
    @Test
    @Suppress("UNCHECKED_CAST")
    fun ac4_checkboxesMapToTheirSourceLines() {
        val file = generateSequence(File("").absoluteFile) { it.parentFile }.map { File(it, "test/fixtures/notes.json") }.first { it.isFile }
        val cases = (MiniJson(file.readText()).value() as Map<String, Any?>).getValue("toggle") as List<Map<String, Any?>>
        assertTrue("notes.json has no toggle cases", cases.isNotEmpty())
        for (c in cases) {
            val md = c.getValue("md") as String
            val line = (c.getValue("line") as Double).toInt()
            val lines = renderNotes(md, colors).checkboxes.map { it.line }
            if (c.getValue("want") != md) {
                assertTrue("${c["name"]}: no checkbox on line $line (checkboxes on $lines)", line in lines)
            } else {
                assertFalse("${c["name"]}: a checkbox on line $line, which isn't a task item", line in lines)
            }
        }
    }

    // AC-6: only http, https and mailto links open; javascript:, file: and other schemes aren't
    // tappable (no link annotation).
    @Test
    fun ac6_onlyWebLinksOpen() {
        for (ok in listOf("https://example.com", "http://example.com/a?b=c", "mailto:ana@example.com")) assertTrue("$ok refused", allowedLink(ok))
        for (no in listOf("javascript:alert(1)", "file:///etc/passwd", "ftp://example.com", "data:text/html,x", "intent://x", "example.com", "")) {
            assertFalse("$no allowed", allowedLink(no))
        }
        val r = renderNotes("[a](javascript:alert(1)) [b](file:///etc/passwd) [c](https://ok.example)", colors)
        val urls = r.text.getLinkAnnotations(0, r.text.length).mapNotNull { (it.item as? LinkAnnotation.Url)?.url }
        assertEquals("the tappable links", listOf("https://ok.example"), urls)
    }

    // ---- AC-5, AC-6: notes edits ----

    // AC-5: notes typed in one session are saved without any save action: UpdateTask(notes) with the
    // session, the last one carrying the last text; the detail reads it.
    @Test
    fun ac5_notesSaveAsTypedInOneSession() {
        val core = TaskCore()
        core.publish(view(5, task("T")))
        val f = fixture(core)
        f.open("T")
        for (typed in listOf("L", "Line", "Line one")) onMain { f.model.notes(typed, "s1") }
        f.model.await("the typed notes") { it.notes == "Line one" }
        val deadline = System.currentTimeMillis() + 5_000
        while (core.calls.lastOrNull { it.method == "UpdateTask" && it.answered }?.let { UpdateTaskRequest.parseFrom(it.body).task.notes } != "Line one") {
            if (System.currentTimeMillis() > deadline) fail("\"Line one\" was never saved; calls ${core.methods()}")
            Thread.sleep(10)
        }
        for (c in core.calls.filter { it.method == "UpdateTask" }) {
            val req = UpdateTaskRequest.parseFrom(c.body)
            assertEquals("T", req.task.id)
            assertEquals(listOf("notes"), req.updateMask.pathsList)
            assertEquals("the edit session", "s1", req.editSession)
        }
    }

    // AC-5: a later notes edit of the same task and session replaces the pending one (one per
    // autosave run); another session's is kept.
    @Test
    fun ac5_oneSessionKeepsOnePendingEdit() {
        val p = Pending()
        p.add(Edit.Notes("T", "Li", "s1"))
        p.add(Edit.Notes("T", "Line one", "s1"))
        assertEquals(listOf<Edit>(Edit.Notes("T", "Line one", "s1")), p.edits.value)
        p.add(Edit.Notes("T", "Other", "s2"))
        p.add(Edit.Notes("U", "U's", "s1"))
        assertEquals(3, p.edits.value.size)
    }

    // AC-5: leaving the detail right after typing still saves the text (the autosave flushes).
    @Test
    fun ac5_leavingFlushesTheNotes() {
        val core = TaskCore()
        core.publish(view(5, task("T")))
        val f = fixture(core)
        f.open("T")
        onMain { f.model.notes("Line one", "s1") }
        onMain { f.model.back() }
        val req = UpdateTaskRequest.parseFrom(core.await("UpdateTask", timeoutMs = 3_000).last().body)
        assertEquals("Line one", req.task.notes)
    }

    // AC-5: cleared notes take the row's notes glyph away at once.
    @Test
    fun ac5_clearedNotesDropTheRowsGlyph() {
        val day = dayView(5, entry(task("T", notes = "Line one")))
        assertTrue("fixture: the row has no notes glyph", row(day, emptyList(), "T").hasNotes)
        assertFalse("the glyph stays after the notes were cleared", row(day, listOf(Edit.Notes("T", "", "s1")), "T").hasNotes)
        assertTrue("typed notes don't show the glyph", row(dayView(5, entry(task("U"))), listOf(Edit.Notes("U", "x", "s1")), "U").hasNotes)
    }

    // AC-6: a checkbox tap saves Go's toggle (the core handle's toggleTaskLine of the shown notes and
    // that line) as the notes, at once in the detail.
    @Test
    fun ac6_aCheckboxTapSavesGosToggle() {
        val core = TaskCore()
        core.publish(view(5, task("T", notes = planNotes)))
        val f = fixture(core)
        val asked = CopyOnWriteArrayList<Pair<String, Int>>()
        f.handle.onToggleTaskLine = { md, line -> asked += md to line; "toggled $line" }
        f.open("T")

        onMain { f.model.toggleChecklist(1) }
        f.model.await("the toggled notes at once") { it.notes == "toggled 1" }
        assertEquals("Go's rule was asked", listOf(planNotes to 1), asked.toList())
        val req = UpdateTaskRequest.parseFrom(core.await("UpdateTask").single().body)
        assertEquals("toggled 1", req.task.notes)
        assertEquals(listOf("notes"), req.updateMask.pathsList)
    }

    // ---- AC-7, AC-8, AC-9: subtasks ----

    // AC-7: "Add subtask" A then B shows both at once in order (before the core answers), and the
    // row reads 0/2; the core gets AddTask(A), AddTask(B) under P with the detail's IDs. A blank line
    // adds nothing.
    @Test
    fun ac7_addSubtasksShowAtOnceInTheDetailAndTheRow() {
        val core = TaskCore()
        core.publish(view(5, task("P")))
        val f = fixture(core)
        f.open("P")

        core.gate = CountDownLatch(1)
        onMain { f.model.addSubtask("A") }
        onMain { f.model.addSubtask("B") }
        onMain { f.model.addSubtask("   ") }
        val d = f.model.await("A, B at once", 2_000) { it.subtaskTitles() == listOf("A", "B") }
        val progress = row(dayView(5, entry(task("P"))), f.pending.edits.value, "P").progress
        assertEquals("the row's count", 0 to 2, progress?.let { it.done to it.total })

        core.gate!!.countDown()
        val adds = core.await("AddTask", n = 2).map { AddTaskRequest.parseFrom(it.body) }
        Thread.sleep(300)
        assertEquals("AddTask calls (a blank line adds nothing)", 2, core.methods().count { it == "AddTask" })
        assertEquals(listOf("A", "B"), adds.map { it.title })
        assertEquals(listOf("P", "P"), adds.map { it.parentTaskId })
        assertEquals("the IDs sent are the detail's", d.subtasks.map { it.id }, adds.map { it.taskId })
        assertTrue("an ID is blank or repeated", adds.map { it.taskId }.toSet().size == 2 && adds.all { it.taskId.isNotBlank() })
        assertTrue("AddSub edits: ${f.sink.edits}", f.sink.edits.filterIsInstance<Edit.AddSub>().map { it.parent to it.title } == listOf("P" to "A", "P" to "B"))
    }

    // AC-7: renaming subtask A to A1 shows at once and sends UpdateTask(title) for A.
    @Test
    fun ac7_renameASubtask() {
        val core = TaskCore()
        core.publish(view(5, task("P"), subs = listOf(task("A", parent = "P"), task("B", parent = "P"))))
        val f = fixture(core)
        f.open("P")
        onMain { f.model.renameSubtask("A", " A1 ") }
        f.model.await("A1 at once") { it.subtaskTitles() == listOf("A1", "B") }
        val req = UpdateTaskRequest.parseFrom(core.await("UpdateTask").single().body)
        assertEquals("A", req.task.id)
        assertEquals("A1", req.task.title)
    }

    // AC-8: A's check tapped twice reads Done (StartTask, then CompleteTask), P's row 1/3; C dragged
    // above B reads A, C, B in the detail and the row, and sends DropTask inside P on P's day.
    @Test
    fun ac8_cycleAndReorderASubtask() {
        val core = TaskCore()
        val subs = listOf(task("A", parent = "P"), task("B", parent = "P"), task("C", parent = "P"))
        core.publish(view(5, task("P"), subs = subs))
        val f = fixture(core)
        f.open("P")

        core.gate = CountDownLatch(1)
        onMain { f.model.cycleSubtask("A") }
        f.model.await("A in progress at once", 2_000) { d -> d.subtasks.first { it.id == "A" }.status == Status.DOING }
        onMain { f.model.cycleSubtask("A") }
        f.model.await("A done at once", 2_000) { d -> d.subtasks.first { it.id == "A" }.done }
        onMain { f.model.reorderSubtask("C", "A", "B") }
        f.model.await("A, C, B at once", 2_000) { it.subtasks.map { s -> s.id } == listOf("A", "C", "B") }
        val day = dayView(5, entry(task("P"), subs))
        val listed = rows(predict(day, f.pending.edits.value), true, emptySet(), fixed.instant(), madrid)
        assertEquals("the day list's order", listOf("P", "A", "C", "B"), listed.map { it.id })
        assertEquals("the row's count", 1 to 3, listed.first().progress?.let { it.done to it.total })

        core.gate!!.countDown()
        assertEquals("StartTask", StartTaskRequest.parseFrom(core.await("StartTask").single().body).taskId, "A")
        assertEquals("CompleteTask", CompleteTaskRequest.parseFrom(core.await("CompleteTask").single().body).taskId, "A")
        val drop = DropTaskRequest.parseFrom(core.await("DropTask").single().body)
        assertEquals("C", drop.taskId)
        assertEquals("the drop's parent", "P", drop.parentTaskId)
        assertEquals("A", drop.aboveTaskId)
        assertEquals("B", drop.belowTaskId)
        assertEquals("the drop's day is P's", date(dec22), drop.day)
    }

    // AC-8: deleting subtask B goes through Today's delete (Undo) with B's snapshot and index taken
    // from the task view, on P's own day (Thursday here, not the list's day); B leaves the detail at
    // once.
    @Test
    fun ac8_deleteASubtaskFromTheTaskView() {
        val core = TaskCore()
        core.publish(view(5, task("P", day = thu), subs = listOf(task("A", parent = "P", day = thu), task("B", parent = "P", day = thu), task("C", parent = "P", day = thu))))
        val f = fixture(core)
        f.open("P")
        onMain { f.model.deleteSubtask("B") }
        val (snapshot, index, day) = f.sink.deletes.single()
        assertEquals("B", snapshot.task.id)
        assertEquals("B's index among P's subtasks", 1, index)
        assertEquals("P's own day", thu, day)
        f.model.await("B gone at once") { it.subtaskTitles() == listOf("A", "C") }
    }

    // AC-9: a subtask's detail is a subtask's: no subtasks (the page shows no Subtasks or Repeat).
    @Test
    fun ac9_aSubtasksDetail() {
        val core = TaskCore()
        core.publish(view(5, task("A", parent = "P")))
        val f = fixture(core)
        val d = f.open("A")
        assertTrue("isSubtask", d.isSubtask)
        assertTrue("a subtask's subtasks", d.subtasks.isEmpty())
        assertNull("a subtask's repeat", d.repeat)
    }

    // ---- AC-10..AC-12: links ----

    // AC-10: the links read in their four groups, in order, each with the other task's title and
    // status: Blocked by U (unfinished: emphasised, its day Thursday), Blocks V, Depends on W (done),
    // Needed by X; a task with no links has no groups.
    @Test
    fun ac10_linksAreGrouped() {
        val core = TaskCore()
        val links = listOf("U" to LinkRole.LINK_ROLE_BLOCKED_BY, "V" to LinkRole.LINK_ROLE_BLOCKS, "W" to LinkRole.LINK_ROLE_DEPENDS_ON, "X" to LinkRole.LINK_ROLE_NEEDED_BY)
        val related = listOf(task("U", "Buy paint", day = thu), task("V"), task("W", phase = Phase.PHASE_DONE), task("X"))
        core.publish(view(5, task("T", links = links), related = related, blocked = true))
        core.publish(view(5, task("Lone")))
        val f = fixture(core)
        val d = f.open("T")
        assertEquals(listOf(LinkGroup.BLOCKED_BY, LinkGroup.BLOCKS, LinkGroup.DEPENDS_ON, LinkGroup.NEEDED_BY), d.links.map { it.group })
        val u = d.links[0].links.single()
        assertEquals("U", u.id)
        assertEquals("Buy paint", u.title)
        assertEquals("U's day (not the detail's)", thu, u.day)
        assertTrue("an unfinished blocker is emphasised", u.blocking)
        assertEquals(listOf("V"), d.linkIds(LinkGroup.BLOCKS))
        assertNull("V is on the detail's day", d.links[1].links.single().day)
        val w = d.links[2].links.single()
        assertTrue("W is done (dimmed)", w.done)
        assertFalse("a dependency isn't a blocker", w.blocking)
        assertEquals(listOf("X"), d.linkIds(LinkGroup.NEEDED_BY))

        onMain { f.model.open("Lone") }
        assertTrue("a task with no links has groups", f.model.await("Lone's detail") { it.id == "Lone" }.links.isEmpty())
    }

    // AC-11: linking Y as Blocked by sends LinkTasks(T ← Y, BLOCKED_BY) and T's row shows a link glyph
    // at once; unlinking U sends UnlinkTasks and U leaves the detail at once.
    @Test
    fun ac11_linkAndUnlinkShowAtOnce() {
        val core = TaskCore()
        core.publish(view(5, task("T", links = listOf("U" to LinkRole.LINK_ROLE_DEPENDS_ON)), related = listOf(task("U"))))
        val f = fixture(core)
        f.open("T")

        core.gate = CountDownLatch(1)
        onMain { f.model.link("Y", LinkKind.LINK_KIND_BLOCKED_BY) }
        val r = row(dayView(5, entry(task("T"))), f.pending.edits.value, "T")
        assertTrue("T's row shows no link or blocked glyph at once", r.linked || r.blockedByPrerequisite)
        onMain { f.model.unlink("U") }
        f.model.await("U gone at once", 2_000) { d -> d.links.none { g -> g.links.any { it.id == "U" } } }

        core.gate!!.countDown()
        val link = LinkTasksRequest.parseFrom(core.await("LinkTasks").single().body)
        assertEquals("T", link.taskId)
        assertEquals("Y", link.prerequisiteTaskId)
        assertEquals(LinkKind.LINK_KIND_BLOCKED_BY, link.kind)
        val unlink = UnlinkTasksRequest.parseFrom(core.await("UnlinkTasks").single().body)
        assertEquals(setOf("T", "U"), setOf(unlink.taskId, unlink.otherTaskId))
    }

    // AC-11: the picker's search sends SearchLinkCandidates for the task and the query on the shown
    // day, and lists each candidate with its day (null on the shown day) and whether and how it is
    // linked.
    @Test
    fun ac11_searchListsCandidates() {
        val core = TaskCore()
        core.publish(view(5, task("T", links = listOf("U" to LinkRole.LINK_ROLE_DEPENDS_ON)), related = listOf(task("U"))))
        core.candidates = listOf(
            LinkCandidate.newBuilder().setTask(task("U")).build(),
            LinkCandidate.newBuilder().setTask(task("Y", day = fri)).build(),
        )
        val f = fixture(core)
        f.open("T")
        onMain { f.model.search("", LinkKind.LINK_KIND_BLOCKED_BY) }
        val got = runBlocking { withTimeout(10_000) { f.model.candidates.first { it.size == 2 } } }
        val req = SearchLinkCandidatesRequest.parseFrom(core.await("SearchLinkCandidates").last().body)
        assertEquals("T", req.taskId)
        assertEquals("", req.query)
        assertEquals("the shown day", date(dec22), req.day)
        val u = got.first { it.id == "U" }
        assertNull("U is on the shown day", u.day)
        assertEquals("U is linked as Depends on", LinkKind.LINK_KIND_DEPENDS_ON, u.linked)
        val y = got.first { it.id == "Y" }
        assertEquals(fri, y.day)
        assertNull("Y isn't linked", y.linked)
        assertFalse(y.disabled)
    }

    // AC-12: with A blocked by B and B blocked by C, C's picker lists A (creates_cycle) disabled for
    // Blocked by; Depends on links never close a cycle, so with Depends on it is enabled.
    @Test
    fun ac12_aCycleCandidateIsDisabledForBlockedByOnly() {
        val core = TaskCore()
        core.publish(view(5, task("C", links = listOf("B" to LinkRole.LINK_ROLE_BLOCKS)), related = listOf(task("B"))))
        core.candidates = listOf(LinkCandidate.newBuilder().setTask(task("A")).setCreatesCycle(true).build())
        val f = fixture(core)
        f.open("C")
        onMain { f.model.search("A", LinkKind.LINK_KIND_BLOCKED_BY) }
        assertTrue("A isn't disabled with Blocked by", runBlocking { withTimeout(10_000) { f.model.candidates.first { it.isNotEmpty() } } }.single().disabled)
        onMain { f.model.search("A", LinkKind.LINK_KIND_DEPENDS_ON) }
        runBlocking {
            withTimeout(10_000) { f.model.candidates.first { c -> c.isNotEmpty() && !c.single().disabled } }
        }
    }

    // ---- AC-14..AC-16: repeat and reminder ----

    // AC-14: Daily shows at once in the detail (as the row's cadence text) and on the row, and sends
    // SetRecurrence(daily) with a client-made series ID; Stop repeating shows none at once and sends
    // StopRecurrence.
    @Test
    fun ac14_repeatShowsAtOnceInTheDetailAndTheRow() {
        val core = TaskCore()
        core.publish(view(5, task("T")))
        core.publish(view(5, task("R", series = "s1"), series = listOf(series("s1", daily))))
        val f = fixture(core)
        f.open("T")

        onMain { f.model.setRepeat(daily) }
        val d = f.model.await("Daily at once") { it.repeat != null }
        assertEquals(daily, d.repeat!!.rule)
        assertTrue("the cadence text \"${d.repeat!!.text}\" isn't the row's", d.repeat!!.text.contains("daily", ignoreCase = true))
        assertEquals("the row's cadence", "daily", row(dayView(5, entry(task("T"))), f.pending.edits.value, "T").cadence)
        val req = SetRecurrenceRequest.parseFrom(core.await("SetRecurrence").single().body)
        assertEquals("T", req.taskId)
        assertEquals(daily, req.recurrence)
        assertTrue("no series ID sent", req.seriesId.isNotBlank())

        onMain { f.model.open("R") }
        assertNotNull(f.model.await("R repeating") { it.id == "R" }.repeat)
        onMain { f.model.stopRepeat() }
        f.model.await("no cadence at once") { it.id == "R" && it.repeat == null }
        val day = dayView(5, entry(task("R", series = "s1")), series = listOf(series("s1", daily)))
        assertNull("the row's cadence after Stop", row(day, f.pending.edits.value, "R").cadence)
        assertEquals("R", StopRecurrenceRequest.parseFrom(core.await("StopRecurrence").single().body).taskId)
    }

    // AC-15: the presets are Go's (the core handle's reminderPresets) at the model's clock in its
    // zone.
    @Test
    fun ac15_presetsAreGosAtTheModelsClock() {
        val core = TaskCore()
        val f = fixture(core)
        val asked = CopyOnWriteArrayList<Pair<Long, String>>()
        val answer = ReminderPresets(1L, null, 3L, 4L)
        f.handle.onReminderPresets = { now, zone -> asked += now to zone; answer }
        assertEquals(answer, onMain { f.model.presets() })
        assertEquals(listOf(fixed.millis() to "Europe/Madrid"), asked.toList())
    }

    // AC-15: a reminder set at Wed 23 Dec 09:00 shows at once in the detail (its full date) and as the
    // row's chip, and sends SetReminder at that instant.
    @Test
    fun ac15_setReminderShowsAtOnce() {
        val core = TaskCore()
        core.publish(view(5, task("T")))
        val f = fixture(core)
        f.open("T")
        val tomorrow = at(dec23, 9, 0)
        onMain { f.model.setReminder(tomorrow.toEpochMilli()) }
        val d = f.model.await("the reminder at once") { it.reminder != null }
        assertEquals(tomorrow.toEpochMilli(), d.reminder!!.atMs)
        assertEquals(reminderWhen(tomorrow, madrid), d.reminder!!.text)
        assertNotNull("the row's chip", row(dayView(5, entry(task("T"))), f.pending.edits.value, "T").reminder)
        val req = SetReminderRequest.parseFrom(core.await("SetReminder").single().body)
        assertEquals("T", req.taskId)
        assertEquals(tomorrow.epochSecond, req.remindAt.seconds)
    }

    // AC-16: Remove reminder shows none at once in the detail and on the row, and sends
    // ClearReminder.
    @Test
    fun ac16_clearReminderShowsAtOnce() {
        val core = TaskCore()
        val t = task("T", remind = at(dec23, 9, 0))
        core.publish(view(5, t))
        val f = fixture(core)
        assertNotNull(f.open("T").reminder)
        onMain { f.model.clearReminder() }
        f.model.await("no reminder at once") { it.reminder == null }
        assertNull("the row's chip", row(dayView(5, entry(t)), f.pending.edits.value, "T").reminder)
        assertEquals("T", ClearReminderRequest.parseFrom(core.await("ClearReminder").single().body).taskId)
    }

    // AC-16: the reminder reads its full date and time, 24 h: "Tue, 8 Dec at 09:00".
    @Test
    fun ac16_reminderWhenReadsTheFullDate() {
        assertEquals("Tue, 8 Dec at 09:00", reminderWhen(at(LocalDate.of(2026, 12, 8), 9, 0), madrid, Locale.UK))
        assertEquals("Wed, 30 Dec at 14:15", reminderWhen(at(LocalDate.of(2026, 12, 30), 14, 15), madrid, Locale.UK))
    }

    // ---- AC-19..AC-21: live, deleted, refused ----

    // AC-19: another client's rename, new subtask and reminder show in the open detail with no action.
    @Test
    fun ac19_liveUpdatesWhileOpen() {
        val core = TaskCore()
        core.publish(view(5, task("T", "Water plants")))
        val f = fixture(core)
        f.open("T")
        core.publish(view(9, task("T", "Water the plants", remind = at(dec23, 9, 0)), subs = listOf(task("S", "Balcony", parent = "T"))))
        f.model.await("the rename, the subtask and the reminder") {
            it.title == "Water the plants" && it.subtaskTitles() == listOf("Balcony") && it.reminder?.atMs == at(dec23, 9, 0).toEpochMilli()
        }
    }

    // AC-20: the shown task deleted elsewhere pops its detail with "This task was deleted": U over T
    // goes back to T; T alone closes.
    @Test
    fun ac20_deletedElsewhereClosesWithANotice() {
        val core = TaskCore()
        core.publish(view(5, task("T", links = listOf("U" to LinkRole.LINK_ROLE_BLOCKED_BY)), related = listOf(task("U"))))
        core.publish(view(5, task("U", links = listOf("T" to LinkRole.LINK_ROLE_BLOCKS)), related = listOf(task("T"))))
        val f = fixture(core)
        f.open("T")
        onMain { f.model.follow("U") }
        f.model.await("U's detail") { it.id == "U" }

        core.publish("U", deleted(9))
        f.model.awaitStack("U deleted elsewhere", "T")
        f.model.await("back on T") { it.id == "T" }
        assertEquals("notices", listOf<Notice>(Notice.TaskDeleted), f.sink.notices.toList())

        core.publish("T", deleted(10))
        f.model.awaitClosed("T deleted elsewhere")
        assertEquals("notices", listOf<Notice>(Notice.TaskDeleted, Notice.TaskDeleted), f.sink.notices.toList())
    }

    // AC-20: the shown task completed elsewhere stays open, completed (Repeat and Reminder read-only).
    @Test
    fun ac20_completedElsewhereStaysOpen() {
        val core = TaskCore()
        core.publish(view(5, task("T", series = "s1", remind = at(dec23, 9, 0)), series = listOf(series("s1", daily))))
        val f = fixture(core)
        f.open("T")
        core.publish(view(9, task("T", phase = Phase.PHASE_DONE, series = "s1", remind = at(dec23, 9, 0)), series = listOf(series("s1", daily))))
        val d = f.model.await("T completed") { it.done }
        assertEquals(listOf("T"), f.model.stack.value)
        assertNotNull("a completed task's cadence still shows", d.repeat)
        assertNotNull("a completed task's reminder still shows", d.reminder)
    }

    // AC-21: a link the core refuses (a cycle made meanwhile) isn't kept: the detail shows the core's
    // state again and "Couldn't save" is shown.
    @Test
    fun ac21_aRefusedEditShowsTheCoresState() {
        val core = TaskCore()
        core.publish(view(5, task("T")))
        core.fail = { if (it.method == "LinkTasks") TaskCore.error(400, "failed_precondition", "the link would create a cycle") else null }
        val f = fixture(core)
        f.open("T")
        onMain { f.model.link("A", LinkKind.LINK_KIND_BLOCKED_BY) }
        core.await("LinkTasks")
        val deadline = System.currentTimeMillis() + 5_000
        while (f.pending.edits.value.isNotEmpty() || f.sink.notices.none { it is Notice.Failed }) {
            if (System.currentTimeMillis() > deadline) fail("the refused link stayed pending (${f.pending.edits.value}) or no notice (${f.sink.notices})")
            Thread.sleep(10)
        }
        f.model.await("the core's state again") { it.links.isEmpty() }
    }

    companion object {
        const val MAIN_THREAD = "test-main"
    }
}

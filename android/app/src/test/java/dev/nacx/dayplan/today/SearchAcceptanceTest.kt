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
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.LastSearch
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.Transport
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.core.resetMainAfter
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskMatch
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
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
import java.time.ZoneOffset
import java.util.Collections
import java.util.Locale
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * Acceptance tests of phone task search (README: test/acceptance/mobile-search) on the JVM.
 *
 * - [SearchModel]'s public API (setQuery, showMore, refresh, query, state) on the main dispatcher as
 *   the overlay calls it, over the real generated client and a fake core ([SearchCore]) whose
 *   SearchTasks plays the core's contract on an in-memory list (open matches in list order, then
 *   done ones; pages of an offset token bound to the query) and can hold the answer to a query.
 * - The result rows ([resultRows], [highlight]): what each row shows.
 * - The reveal of a chosen result: [TodayViewModel.revealOn] over the same fake core's WatchTask,
 *   WatchDay and WatchDays, and the rows a reveal shows ([rows] with `reveal`).
 *
 * What matches and the order are the core's (Go acceptance tests in test/acceptance/mobile-search).
 * Today is Tuesday 22 December 2026.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class SearchAcceptanceTest {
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

    // ---- The fake core ----

    /** A searchable task: its [task] (without notes), [notes] and its parent's title. */
    private class Entry(val task: Task, val notes: String = "", val parentTitle: String = "")

    /**
     * The fake core. SearchTasks matches [entries] by title or notes ignoring case (a blank query
     * matches nothing) and answers the open matches in list order, then the done ones; pages hold
     * 50 (page_size 0) and the token is "<query>|<offset>" (another query's is INVALID_ARGUMENT).
     * While [holds] has a latch for a request's trimmed query, its answer waits for it. WatchDay,
     * WatchDays and WatchDayCounts answer [views] (an empty day without one), WatchTask the task's
     * [tasks] view (a deleted view without one). Other unary calls are recorded and answered 501.
     */
    private class SearchCore : Transport {
        inner class Stream(val kind: String, val from: LocalDate?, val count: Int, val id: String, private val listener: TransportListener) {
            @Volatile var cancelled = false

            val days: List<LocalDate> get() = if (kind == "WatchDay") listOf(from ?: TODAY) else (0 until count).map { from!!.plusDays(it.toLong()) }

            fun open() {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                val bytes = when (kind) {
                    "WatchDay" -> envelope(viewOf(from ?: TODAY))
                    "WatchDays" -> envelope(
                        WatchDaysResponse.newBuilder().setFrom(date(from!!)).setRevision(5)
                            .addAllDays(days.map { viewOf(it) }).setCounts(DayCounts.getDefaultInstance()).build(),
                    )
                    "WatchDayCounts" -> envelope(
                        WatchDayCountsResponse.newBuilder().setFrom(date(from!!)).setRevision(5)
                            .addAllCounts(days.map { DayCounts.getDefaultInstance() }).build(),
                    )
                    else -> envelope(tasks[id] ?: WatchTaskResponse.newBuilder().setRevision(5).setDeleted(true).build())
                }
                if (!cancelled) listener.onData(bytes)
            }
        }

        val entries = CopyOnWriteArrayList<Entry>()
        val holds = ConcurrentHashMap<String, CountDownLatch>()
        val views = ConcurrentHashMap<LocalDate, WatchDayResponse>()
        val tasks = ConcurrentHashMap<String, WatchTaskResponse>()
        val streams: MutableList<Stream> = Collections.synchronizedList(mutableListOf())

        /** Every unary call's method, in arrival order. */
        val methods = CopyOnWriteArrayList<String>()

        /** Every SearchTasks request, in arrival order, and how many were answered. */
        val searches = CopyOnWriteArrayList<SearchTasksRequest>()

        @Volatile var answered = 0

        override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
            val name = path.substringAfterLast('/')
            methods += name
            if (name != "SearchTasks") return error(501, "unimplemented", "not faked: $name")
            val req = SearchTasksRequest.parseFrom(body)
            searches += req
            try {
                holds[req.query.trim()]?.await(10, TimeUnit.SECONDS)
            } catch (e: InterruptedException) {
                // The client cancelled the call (a newer query): it is over, with no answer.
                synchronized(this) { answered++ }
                throw e
            }
            return search(req).also { synchronized(this) { answered++ } }
        }

        override fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle {
            val kind = path.substringAfterLast('/')
            val msg = unwrap(body)
            val s = when (kind) {
                "WatchDay" -> WatchDayRequest.parseFrom(msg).let { Stream(kind, if (it.hasDay()) it.day.toLocalDate() else null, 1, "", listener) }
                "WatchDays" -> WatchDaysRequest.parseFrom(msg).let { Stream(kind, it.from.toLocalDate(), it.count, "", listener) }
                "WatchDayCounts" -> WatchDayCountsRequest.parseFrom(msg).let { Stream(kind, it.from.toLocalDate(), it.count, "", listener) }
                "WatchTask" -> Stream(kind, null, 0, WatchTaskRequest.parseFrom(msg).taskId, listener)
                else -> return StreamHandle {}
            }
            streams += s
            Thread { s.open() }.start()
            return StreamHandle { s.cancelled = true }
        }

        fun viewOf(day: LocalDate): WatchDayResponse =
            (views[day] ?: WatchDayResponse.newBuilder().setDay(date(day)).setCounts(DayCounts.getDefaultInstance()).build())
                .toBuilder().setRevision(5).build()

        private fun search(req: SearchTasksRequest): TransportResponse {
            val q = req.query.trim().lowercase(Locale.ROOT)
            if (q.isEmpty()) return ok(SearchTasksResponse.getDefaultInstance())
            fun matches(s: String) = s.lowercase(Locale.ROOT).contains(q)
            val all = entries.filter { matches(it.task.title) || matches(it.notes) }.let { m ->
                m.filter { it.task.phase != Phase.PHASE_DONE } + m.filter { it.task.phase == Phase.PHASE_DONE }
            }
            val size = if (req.pageSize == 0) 50 else minOf(req.pageSize, 200)
            val offset = if (req.pageToken.isEmpty()) {
                0
            } else {
                val (tq, off) = req.pageToken.split('|')
                if (tq != q) return error(400, "invalid_argument", "page_token: issued for another query")
                off.toInt()
            }
            val page = all.drop(offset).take(size)
            val next = if (offset + size < all.size) "$q|${offset + size}" else ""
            val resp = SearchTasksResponse.newBuilder().setTotalCount(all.size).setNextPageToken(next)
            for (e in page) {
                val excerpt = if (!matches(e.task.title) && matches(e.notes)) e.notes.replace('\n', ' ') else ""
                resp.addMatches(TaskMatch.newBuilder().setTask(e.task).setParentTitle(e.parentTitle).setNotesExcerpt(excerpt))
            }
            return ok(resp.build())
        }

        /** Waits until every SearchTasks call that arrived has been answered, at least [n] of them. */
        fun awaitAnswered(n: Int, timeoutMs: Long = 10_000) {
            val deadline = System.currentTimeMillis() + timeoutMs
            while (synchronized(this) { answered < maxOf(n, searches.size) }) {
                if (System.currentTimeMillis() > deadline) fail("SearchTasks: $answered of ${searches.size} answered, want at least $n")
                Thread.sleep(5)
            }
        }

        companion object {
            fun ok(m: SearchTasksResponse) = TransportResponse(200, "Content-Type: application/proto\n", m.toByteArray())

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

    // ---- Fixtures ----

    private val fixed = Clock.fixed(Instant.parse("2026-12-22T10:00:00Z"), ZoneOffset.UTC)
    private val zone: ZoneId = ZoneOffset.UTC
    private val now: Instant = fixed.instant()

    private fun holder(core: SearchCore): CoreHolder = runBlocking {
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core, FakeHandle()) }.also {
            it.ensureOpen()
            withTimeout(10_000) { it.state.first { s -> s is CoreState.Ready } }
        }
    }

    /** A search model on [core], keeping its query in [last]; its states are recorded while it lives. */
    private fun model(core: SearchCore, last: LastSearch = LastSearch()): Pair<SearchModel, MutableList<SearchState>> {
        val m = SearchModel(scope, holder(core), last, fixed, Dispatchers.IO) { Locale.ENGLISH }
        val seen = Collections.synchronizedList(mutableListOf<SearchState>())
        collectors += scope.launch { m.state.collect { seen += it } }
        return m to seen
    }

    private fun vm(core: SearchCore, prefs: FakePrefs = FakePrefs()) =
        TodayViewModel(holder(core), prefs, fixed).also { vm ->
            vms += vm
            collectors += scope.launch { vm.state.collect { } }
        }

    /** Runs [block] on the main dispatcher, where the overlay and the screen call the intents. */
    private suspend fun <T> onMain(block: suspend () -> T): T = withContext(Dispatchers.Main) { block() }

    private suspend fun SearchModel.await(what: String, ok: (SearchState) -> Boolean): SearchState =
        try {
            withTimeout(10_000) { state.first(ok) }
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the state is ${state.value}", e)
        }

    /** Waits until [core] has received a SearchTasks request for [q] among those after the first [from]. */
    private fun awaitRequested(core: SearchCore, q: String, from: Int, timeoutMs: Long = 10_000) {
        val deadline = System.currentTimeMillis() + timeoutMs
        while (core.searches.drop(from).none { it.query.trim() == q }) {
            if (System.currentTimeMillis() > deadline) fail("SearchTasks for \"$q\" never requested: ${core.searches.map { it.query }}")
            Thread.sleep(5)
        }
    }

    /** Waits for the results of [query] satisfying [ok]. */
    private suspend fun SearchModel.results(query: String, ok: (SearchState.Results) -> Boolean = { true }): SearchState.Results =
        await("the results of \"$query\"") { it is SearchState.Results && it.query == query && ok(it) } as SearchState.Results

    private suspend fun TodayViewModel.await(what: String, ok: (TodayUiState.Ready) -> Boolean): TodayUiState.Ready =
        try {
            withTimeout(10_000) { state.first { it is TodayUiState.Ready && ok(it) } } as TodayUiState.Ready
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the state is ${state.value}", e)
        }

    private fun SearchState.Results.ids() = rows.map { it.id }

    private fun TodayUiState.Ready.ids() = rows.map { it.id }

    private fun task(id: String, title: String = id, day: LocalDate = TODAY, phase: Phase = Phase.PHASE_TODO, parent: String = "", b: Task.Builder.() -> Unit = {}) =
        Task.newBuilder().setId(id).setTitle(title).setDay(date(day)).setPhase(phase).setParentId(parent).apply(b).build()

    private fun entry(t: Task, notes: String = "", parentTitle: String = "") = Entry(t, notes, parentTitle)

    private fun dayView(day: LocalDate, vararg ts: DayTask) =
        WatchDayResponse.newBuilder().setDay(date(day)).addAllTasks(ts.toList()).setCounts(DayCounts.getDefaultInstance()).build()

    private fun dayTask(t: Task, vararg subs: Task) =
        DayTask.newBuilder().setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun taskView(t: Task) = WatchTaskResponse.newBuilder().setRevision(5).setTask(t).build()

    /** Tasks matching "re", fewer matching "ren" and fewer still "rent". */
    private fun rentCore() = SearchCore().apply {
        entries += entry(task("read", "Read the paper"))
        entries += entry(task("prep", "Prepare slides", TODAY.plusDays(1)))
        entries += entry(task("renew", "Renew passport", TODAY.plusDays(2)))
        entries += entry(task("rent", "Pay rent", TODAY.minusDays(1)))
        entries += entry(task("van", "Rent a van", TODAY.plusDays(3)))
    }

    // ---- Query and live results ----

    // AC-5: the query is trimmed ("  call  " gives the results of "call"); an empty or
    // whitespace-only query shows the hint and no results.
    @Test
    fun ac5_trimmedQueryAndBlankShowsTheHint() = runBlocking<Unit> {
        val core = SearchCore().apply {
            entries += entry(task("mum", "Call mum"))
            entries += entry(task("recall", "Recall the order", TODAY.minusDays(2)))
            entries += entry(task("gro", "Groceries"))
        }
        val (m, _) = model(core)
        assertEquals("a new search's state", SearchState.Hint, m.state.value)

        onMain { m.setQuery("call") }
        val plain = m.results("call") { it.rows.size == 2 }
        val (padded, _) = model(core)
        onMain { padded.setQuery("  call  ") }
        val r = padded.await("the results of \"  call  \"") { it is SearchState.Results && it.query.trim() == "call" } as SearchState.Results
        assertEquals("the results of \"  call  \"", plain.ids(), r.ids())
        assertEquals("the total of \"  call  \"", plain.total, r.total)
        assertEquals("the query sent for \"  call  \"", "call", core.searches.last().query.trim())

        for (blank in listOf("", " ", "   ")) {
            onMain { m.setQuery("call") }
            m.results("call")
            onMain { m.setQuery(blank) }
            m.await("the hint for \"$blank\"") { it == SearchState.Hint }
        }
    }

    // AC-6: results follow the query with no submit step, and the latest query wins: answers for
    // "r", "re" and "ren" that arrive after the answer for "rent" never replace it.
    @Test
    fun ac6_liveResultsLatestQueryWins() = runBlocking<Unit> {
        val core = rentCore()
        val (m, seen) = model(core)

        // No submit: setting the query alone brings its results.
        onMain { m.setQuery("re") }
        assertEquals(listOf("read", "prep", "renew", "rent", "van"), m.results("re").ids())

        // Typed quickly; the earlier prefixes' answers are held until "rent" has shown. Each prefix
        // reaches the core before the next is typed (a StateFlow conflates values set together),
        // so the stale requests are really in flight when "rent" is asked.
        val release = CountDownLatch(1)
        for (q in listOf("r", "re", "ren")) core.holds[q] = release
        val before = core.searches.size
        for (q in listOf("r", "re", "ren")) {
            onMain { m.setQuery(q) }
            awaitRequested(core, q, before)
        }
        onMain { m.setQuery("rent") }
        val rent = m.results("rent")
        assertEquals("the results of \"rent\"", listOf("rent", "van"), rent.ids())
        assertEquals(
            "the stale queries were sent before \"rent\"",
            listOf("r", "re", "ren", "rent"),
            core.searches.drop(before).map { it.query.trim() }.distinct().take(4),
        )
        val shownAt = seen.indexOfFirst { it is SearchState.Results && it.query == "rent" }
        release.countDown()
        core.awaitAnswered(before + 4)

        // A marker query: anything the stale answers could do happens before its results.
        onMain { m.setQuery("rent a") }
        m.results("rent a")
        val after = synchronized(seen) { seen.drop(shownAt).toList() }
        val markerAt = after.indexOfFirst { it is SearchState.Results && it.query == "rent a" }
        for (s in after.take(markerAt)) {
            if (s is SearchState.Results && s.query != "rent a") {
                assertEquals("a state shown after \"rent\"'s results, before the next query: $s", "rent", s.query)
                assertEquals("the rows shown for \"rent\"", listOf("rent", "van"), s.ids())
            }
            assertFalse("a stale state after \"rent\"'s results: $s", s is SearchState.NoMatch)
        }
    }

    // ---- Paging and count ----

    // AC-8: 120 matches show "120 results" with the first 50 and more to load; Show more twice
    // shows all 120 in order, without duplicates and with nothing more to load.
    @Test
    fun ac8_showMorePagesToTheEnd() = runBlocking<Unit> {
        val core = SearchCore().apply {
            for (i in 0 until 120) entries += entry(task("i%03d".format(i), "item %03d".format(i)))
            entries += entry(task("other", "something else"))
        }
        val want = (0 until 120).map { "i%03d".format(it) }
        val (m, _) = model(core)

        onMain { m.setQuery("item") }
        val first = m.results("item")
        assertEquals("the total", 120, first.total)
        assertEquals("the first page", want.take(50), first.ids())
        assertTrue("more after the first page", first.more)

        onMain { m.showMore() }
        val second = m.results("item") { it.rows.size > 50 }
        assertEquals("after one Show more", want.take(100), second.ids())
        assertTrue("more after the second page", second.more)
        assertEquals("the total after one Show more", 120, second.total)

        onMain { m.showMore() }
        val third = m.results("item") { it.rows.size > 100 }
        assertEquals("after two Show more", want, third.ids())
        assertFalse("more after the last page", third.more)
    }

    // AC-8: a page that repeats a match already shown (the data changed between pages) adds no
    // duplicate row.
    @Test
    fun ac8_showMoreAddsNoDuplicates() = runBlocking<Unit> {
        val core = SearchCore().apply {
            for (i in 0 until 60) entries += entry(task("i%03d".format(i), "item %03d".format(i)))
        }
        val (m, _) = model(core)
        onMain { m.setQuery("item") }
        val first = m.results("item")
        assertEquals(50, first.rows.size)

        // A new match lands at the front: the next page (offset 50) starts with the 50th, shown already.
        core.entries.add(0, entry(task("new", "item new")))
        onMain { m.showMore() }
        val all = m.results("item") { it.rows.size > 50 && !it.more }
        assertEquals("rows after Show more, each once", all.ids().distinct(), all.ids())
        assertTrue("the last match is shown: ${all.ids()}", "i059" in all.ids())
    }

    // ---- States and rows ----

    // AC-9: a query nothing matches shows "No tasks match" for it, with no rows.
    @Test
    fun ac9_noMatches() = runBlocking<Unit> {
        val core = rentCore()
        val (m, _) = model(core)
        onMain { m.setQuery("zzqx") }
        assertEquals(SearchState.NoMatch("zzqx"), m.await("no match") { it is SearchState.NoMatch })
    }

    // AC-10: each row shows its title with every occurrence of the match highlighted, its day
    // ("Tomorrow"; a short weekday and date, with the year when it isn't this year), priority and
    // phase, a subtask's parent, a notes excerpt (highlighted) for a notes-only match; done rows
    // are marked done.
    @Test
    fun ac10_resultRowContent() {
        val resp = SearchTasksResponse.newBuilder().setTotalCount(3)
            .addMatches(
                TaskMatch.newBuilder().setParentTitle("Paperwork").setTask(
                    task("form", "dentist form", TODAY.plusDays(1), Phase.PHASE_DOING, parent = "paper") { priority = ProtoPriority.PRIORITY_HIGH },
                ),
            )
            .addMatches(TaskMatch.newBuilder().setTask(task("call", "Call dentist", LocalDate.of(2025, 12, 10), Phase.PHASE_DONE)))
            .addMatches(
                TaskMatch.newBuilder().setNotesExcerpt("…ask the Dentist about the bill, the dentist said")
                    .setTask(task("rent", "Pay rent", LocalDate.of(2026, 12, 14))),
            )
            .build()

        val rows = resultRows(resp, "dentist", TODAY, Locale.ENGLISH)
        assertEquals("the rows, in the page's order", listOf("form", "call", "rent"), rows.map { it.id })

        val sub = rows[0]
        assertEquals("dentist form", sub.title)
        assertEquals("the subtask's highlighted title", listOf(0..6), sub.titleMatches)
        assertEquals("Tomorrow", sub.dayText)
        assertEquals(TODAY.plusDays(1), sub.day)
        assertEquals(Priority.HIGH, sub.priority)
        assertEquals(Status.DOING, sub.status)
        assertEquals("Paperwork", sub.parentTitle)
        assertNull("a title match has no excerpt", sub.excerpt)
        assertFalse(sub.done)

        val done = rows[1]
        assertTrue("the done row is done (dimmed)", done.done)
        assertEquals(Status.DONE, done.status)
        assertTrue("last year's day shows its year: \"${done.dayText}\"", done.dayText.contains("2025"))
        assertTrue("last year's day shows its date: \"${done.dayText}\"", done.dayText.contains("10") && done.dayText.contains("Dec"))
        assertNull("a top-level task has no parent", done.parentTitle)
        assertEquals(listOf(5..11), done.titleMatches)

        val notes = rows[2]
        assertEquals("a day this year, not near: weekday and date without the year", "Mon 14 Dec", notes.dayText)
        assertEquals("…ask the Dentist about the bill, the dentist said", notes.excerpt)
        assertEquals("every occurrence in the excerpt, any case", listOf(9..15, 37..43), notes.excerptMatches)
        assertEquals("the title doesn't match", emptyList<IntRange>(), notes.titleMatches)
    }

    // AC-10: the highlight covers every occurrence, ignoring case, of the trimmed query; nothing for a blank one.
    @Test
    fun ac10_highlightEveryOccurrence() {
        assertEquals(listOf(0..6, 12..18), highlight("Dentist and dentist", "dentist"))
        assertEquals(listOf(0..6, 12..18), highlight("Dentist and dentist", "  DENTIST "))
        assertEquals(listOf(0..1, 2..3), highlight("aaaa", "aa"))
        assertEquals(emptyList<IntRange>(), highlight("Dentist", " "))
        assertEquals(emptyList<IntRange>(), highlight("Dentist", "dentists"))
    }

    // AC-10: the model's rows come from the page as resultRows reads it.
    @Test
    fun ac10_modelRowsCarryTheRowFacts() = runBlocking<Unit> {
        val core = SearchCore().apply {
            entries += entry(
                task("form", "dentist form", TODAY.plusDays(1), Phase.PHASE_DOING, parent = "paper") { priority = ProtoPriority.PRIORITY_HIGH },
                parentTitle = "Paperwork",
            )
            entries += entry(task("rent", "Pay rent", LocalDate.of(2026, 12, 14)), notes = "ask the dentist")
        }
        val (m, _) = model(core)
        onMain { m.setQuery("dentist") }
        val r = m.results("dentist") { it.rows.size == 2 }
        assertEquals("Tomorrow", r.rows[0].dayText)
        assertEquals("Paperwork", r.rows[0].parentTitle)
        assertEquals(listOf(0..6), r.rows[0].titleMatches)
        assertEquals("ask the dentist", r.rows[1].excerpt)
        assertEquals(listOf(8..14), r.rows[1].excerptMatches)
    }

    // ---- Reopen, clear and restart ----

    // AC-14: reopening search shows the last query with results computed again on the current
    // data: a task added since is listed, one completed since is in the done section.
    @Test
    fun ac14_reopenKeepsTheQueryRefreshed() = runBlocking<Unit> {
        val core = rentCore()
        val last = LastSearch()
        val (m, _) = model(core, last)
        onMain { m.setQuery("rent") }
        assertEquals(listOf("rent", "van"), m.results("rent").ids())

        // Chosen a result; meanwhile "Pay rent" is completed and "rent car" added.
        core.entries.replaceAll { if (it.task.id == "rent") entry(it.task.toBuilder().setPhase(Phase.PHASE_DONE).build()) else it }
        core.entries += entry(task("car", "rent car", TODAY.plusDays(4)))

        // Reopened on the same model: refreshed.
        onMain { m.refresh() }
        val again = m.results("rent") { "car" in it.ids() }
        assertEquals("the query", "rent", m.query.value)
        assertEquals("the refreshed results: open first, the completed one in the done section", listOf("van", "car", "rent"), again.ids())
        assertTrue("the completed task's row is done", again.rows.last().done)

        // Reopened on a new overlay (the view model recreated): the query is kept and run again.
        val (m2, _) = model(core, last)
        assertEquals("the reopened query", "rent", m2.query.value)
        assertEquals(listOf("van", "car", "rent"), m2.results("rent").ids())
    }

    // AC-15: clearing the field shows the hint, and the next search starts empty; a new process
    // (a fresh LastSearch) starts empty.
    @Test
    fun ac15_clearingStartsEmpty() = runBlocking<Unit> {
        val core = rentCore()
        val last = LastSearch()
        val (m, _) = model(core, last)
        onMain { m.setQuery("rent") }
        m.results("rent")
        assertEquals("the kept query", "rent", last.query)

        onMain { m.setQuery("") }
        m.await("the hint after clearing") { it == SearchState.Hint }
        assertEquals("the kept query after clearing", "", last.query)
        val (reopened, _) = model(core, last)
        assertEquals("", reopened.query.value)
        assertEquals(SearchState.Hint, reopened.state.value)

        // A restart is a new process: a new LastSearch.
        val (restarted, _) = model(core, LastSearch())
        assertEquals("", restarted.query.value)
        assertEquals(SearchState.Hint, restarted.state.value)
    }

    // ---- Reveal ----

    // AC-13: the revealed row shows although the view would hide it: a done task while completed
    // tasks are hidden (the day's other done tasks stay hidden), a subtask under a collapsed parent
    // (only that subtask, under its parent); without the reveal the rows are as before, also with
    // a warm row cache.
    @Test
    fun ac13_rowsShowTheRevealedRow() {
        val view = dayView(
            TODAY,
            dayTask(task("o")),
            dayTask(task("d", phase = Phase.PHASE_DONE)),
            dayTask(task("d2", phase = Phase.PHASE_DONE)),
            dayTask(task("p") { collapsed = true }, task("s1", parent = "p"), task("s2", parent = "p"), task("s3", phase = Phase.PHASE_DONE, parent = "p")),
        )
        assertEquals(listOf("o", "p"), rows(view, false, emptySet(), now, zone).map { it.id })
        assertEquals("a revealed done task", listOf("o", "d", "p"), rows(view, false, emptySet(), now, zone, reveal = "d").map { it.id })
        assertEquals("a revealed subtask of a collapsed parent", listOf("o", "p", "s2"), rows(view, false, emptySet(), now, zone, reveal = "s2").map { it.id })
        assertEquals("a revealed done subtask of a collapsed parent", listOf("o", "p", "s3"), rows(view, false, emptySet(), now, zone, reveal = "s3").map { it.id })

        val cache = RowCache()
        cache.reset(view, now, zone)
        assertEquals(listOf("o", "p"), rows(view, false, emptySet(), now, zone, cache).map { it.id })
        assertEquals("revealed, warm cache", listOf("o", "p", "s2"), rows(view, false, emptySet(), now, zone, cache, reveal = "s2").map { it.id })
        assertEquals("the reveal cleared, warm cache", listOf("o", "p"), rows(view, false, emptySet(), now, zone, cache).map { it.id })
        assertEquals("the parent's stored state is untouched", false, rows(view, false, emptySet(), now, zone, cache)[1].progress?.expanded)
    }

    // AC-13: choosing a hidden done task shows its day with that row (and not the day's other done
    // tasks), "show completed" still off; choosing a subtask of a collapsed parent shows it under
    // the parent without SetCollapsed; leaving the day and returning hides both again.
    @Test
    fun ac13_revealOnShowsHiddenRowsUntilTheDayChanges() = runBlocking<Unit> {
        val d1 = TODAY.minusDays(9)
        val d2 = TODAY.plusDays(6)
        val done = task("d", day = d1, phase = Phase.PHASE_DONE)
        val sub = task("s1", day = d2, parent = "p")
        val core = SearchCore().apply {
            views[TODAY] = dayView(TODAY, dayTask(task("t")))
            views[d1] = dayView(d1, dayTask(task("o", day = d1)), dayTask(done), dayTask(task("d2", day = d1, phase = Phase.PHASE_DONE)))
            views[d2] = dayView(d2, dayTask(task("p", day = d2) { collapsed = true }, sub, task("s2", day = d2, parent = "p")))
            tasks["d"] = taskView(done)
            tasks["s1"] = taskView(sub)
        }
        val prefs = FakePrefs(showCompleted = false)
        val vm = vm(core, prefs)
        vm.await("today") { it.day == TODAY && it.ids() == listOf("t") }

        val shown = onMain { vm.revealOn("d") }
        val s = vm.await("the done task's day") { it.day == d1 && "d" in it.ids() }
        assertEquals("the rows of the done task's day", listOf("o", "d"), s.ids())
        assertEquals(RevealOutcome.Shown(s.ids().indexOf("d")), shown)
        assertFalse("show completed", s.showCompleted)
        assertFalse("the stored show completed", prefs.stored.value)

        val shownSub = onMain { vm.revealOn("s1") }
        val c = vm.await("the subtask's day") { it.day == d2 && "s1" in it.ids() }
        assertEquals("the rows of the collapsed parent's day", listOf("p", "s1"), c.ids())
        assertEquals(RevealOutcome.Shown(1), shownSub)
        assertFalse("SetCollapsed sent: ${core.methods}", "SetCollapsed" in core.methods)

        onMain { vm.pick(d2.plusDays(1)) }
        vm.await("the next day") { it.day == d2.plusDays(1) }
        onMain { vm.pick(d2) }
        assertEquals("back on the subtask's day: collapsed again", listOf("p"), vm.await("back on the subtask's day") { it.day == d2 && "p" in it.ids() }.ids())
        onMain { vm.pick(d1) }
        assertEquals("back on the done task's day: hidden again", listOf("o"), vm.await("back on the done task's day") { it.day == d1 && "o" in it.ids() }.ids())
    }

    // AC-17: choosing a task deleted since it was listed is Gone (the view stays where it was) and
    // the refreshed results no longer list it; a task moved to another day is shown on its
    // current day.
    @Test
    fun ac17_goneOrMovedBeforeChosen() = runBlocking<Unit> {
        val moved = TODAY.plusDays(12)
        val y = task("y", "rent a bike", moved)
        val core = SearchCore().apply {
            views[TODAY] = dayView(TODAY, dayTask(task("t")))
            views[moved] = dayView(moved, dayTask(task("a", day = moved)), dayTask(y))
            tasks["y"] = taskView(y)
            entries += entry(task("x", "rent the van", TODAY.plusDays(4)))
            entries += entry(task("y", "rent a bike", TODAY.minusDays(2)))
        }
        val vm = vm(core)
        vm.await("today") { it.day == TODAY && it.ids() == listOf("t") }
        onMain { vm.search.setQuery("rent") }
        assertEquals(listOf("x", "y"), vm.search.results("rent").ids())

        // X is deleted (by sync) before the tap.
        core.entries.removeIf { it.task.id == "x" }
        assertEquals("choosing a deleted task", RevealOutcome.Gone, onMain { vm.revealOn("x") })
        assertEquals("the shown day after Gone", TODAY, vm.await("still today") { true }.day)
        onMain { vm.search.refresh() }
        assertEquals("the refreshed results", listOf("y"), vm.search.results("rent") { "x" !in it.ids() }.ids())

        // Y moved to another day before the tap: shown on its current day.
        val shown = onMain { vm.revealOn("y") }
        val s = vm.await("the moved task's day") { it.day == moved && "y" in it.ids() }
        assertEquals(RevealOutcome.Shown(s.ids().indexOf("y")), shown)
    }

    companion object {
        const val MAIN_THREAD = "test-main"
        val TODAY: LocalDate = LocalDate.of(2026, 12, 22)

        fun date(d: LocalDate): com.google.type.Date =
            com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()
    }
}

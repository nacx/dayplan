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
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.LastSearch
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksResponse
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.TaskMatch
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import java.util.Locale
import java.util.concurrent.CopyOnWriteArrayList

/** Unit tests of [SearchModel]'s paging edges and of the result rows (the ACs are in SearchAcceptanceTest). */
class SearchModelTest {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val fixed = Clock.fixed(Instant.parse("2026-12-22T10:00:00Z"), ZoneOffset.UTC)
    private val today = LocalDate.of(2026, 12, 22)

    @After
    fun tearDown() = scope.cancel()

    private fun task(id: String, title: String, day: LocalDate = today, phase: Phase = Phase.PHASE_TODO): Task =
        Task.newBuilder().setId(id).setTitle(title).setPhase(phase).setDay(com.google.type.Date.newBuilder().setYear(day.year).setMonth(day.monthValue).setDay(day.dayOfMonth)).build()

    private fun page(total: Int, next: String, vararg ids: String): TransportResponse {
        val b = SearchTasksResponse.newBuilder().setTotalCount(total).setNextPageToken(next)
        for (id in ids) b.addMatches(TaskMatch.newBuilder().setTask(task(id, "item $id")))
        return TransportResponse(200, "Content-Type: application/proto\n", b.build().toByteArray())
    }

    private fun holder(t: FakeTransport): CoreHolder = runBlocking {
        CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(t, FakeHandle()) }.also {
            it.ensureOpen()
            withTimeout(10_000) { it.state.first { s -> s is CoreState.Ready } }
        }
    }

    private fun SearchModel.await(p: (SearchState) -> Boolean): SearchState = runBlocking { withTimeout(10_000) { state.first(p) } }

    @Test
    fun aRefusedPageTokenStartsTheQueryAgain() {
        val tokens = CopyOnWriteArrayList<String>()
        val t = FakeTransport(unary = { _, _, body ->
            val req = SearchTasksRequest.parseFrom(body)
            tokens += req.pageToken
            when (req.pageToken) {
                "" -> page(3, "t1", "a", "b")
                else -> TransportResponse(400, "Content-Type: application/json\n", """{"code":"invalid_argument","message":"page token"}""".toByteArray())
            }
        })
        val m = SearchModel(scope, holder(t), LastSearch(), fixed, Dispatchers.IO) { Locale.ENGLISH }
        m.setQuery("item")
        m.await { it is SearchState.Results }
        m.showMore()
        // The refused token restarts at page 1: the same two rows, no duplicates, and the next token again.
        runBlocking { withTimeout(10_000) { while (tokens.size < 3) Thread.sleep(5) } }
        val s = m.await { it is SearchState.Results } as SearchState.Results
        assertEquals(listOf("", "t1", ""), tokens.toList())
        assertEquals(listOf("a", "b"), s.rows.map { it.id })
        assertEquals(true, s.more)
    }

    @Test
    fun aFailedCallKeepsTheShownResults() {
        var fail = false
        val t = FakeTransport(unary = { _, _, _ ->
            if (fail) TransportResponse(500, "Content-Type: application/json\n", """{"code":"internal","message":"boom"}""".toByteArray()) else page(1, "", "a")
        })
        val m = SearchModel(scope, holder(t), LastSearch(), fixed, Dispatchers.IO) { Locale.ENGLISH }
        m.setQuery("item")
        m.await { it is SearchState.Results }
        fail = true
        m.refresh()
        Thread.sleep(200)
        assertEquals(listOf("a"), (m.state.value as SearchState.Results).rows.map { it.id })
    }

    @Test
    fun resultRowsReadThePage() {
        val resp = SearchTasksResponse.newBuilder()
            .addMatches(TaskMatch.newBuilder().setTask(task("s", "Dentist form", today.plusDays(1))).setParentTitle("Paperwork"))
            .addMatches(TaskMatch.newBuilder().setTask(task("d", "Pay rent", LocalDate.of(2025, 11, 3), Phase.PHASE_DONE)).setNotesExcerpt("ask the DENTIST"))
            .build()
        val (sub, done) = resultRows(resp, "dentist", today, Locale.ENGLISH)
        assertEquals("Tomorrow", sub.dayText)
        assertEquals("Paperwork", sub.parentTitle)
        assertNull(sub.excerpt)
        assertEquals(listOf(0..6), sub.titleMatches)
        assertEquals(false, sub.done)
        assertEquals("Mon 3 Nov 2025", done.dayText)
        assertEquals(true, done.done)
        assertEquals(Status.DONE, done.status)
        assertEquals(emptyList<IntRange>(), done.titleMatches)
        assertEquals(listOf(8..14), done.excerptMatches)
    }

    @Test
    fun highlightIndexesTheTextItself() {
        // A character whose lower case is longer as a string (İ → i̇) keeps every later index in place.
        assertEquals(listOf(2..4), highlight("İ dentist".substring(0, 2) + "ABC", "abc"))
        assertEquals(listOf(0..2, 3..5), highlight("abcABC", "abc"))
    }
}

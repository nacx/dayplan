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

import android.util.Log
import com.connectrpc.Code
import com.connectrpc.ConnectException
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LastSearch
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksResponse
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import java.time.Clock
import java.time.LocalDate
import java.util.Locale

/** What the search overlay shows (mobile-search). */
sealed interface SearchState {
    /** A blank query: the hint. */
    data object Hint : SearchState

    /** No task matches [query]. */
    data class NoMatch(val query: String) : SearchState

    /** [total] matches of [query]; [rows] are the pages loaded so far; [more] when a next page exists. */
    data class Results(val query: String, val total: Int, val rows: List<ResultUi>, val more: Boolean) : SearchState
}

/** The size of each page the overlay asks for. */
const val SEARCH_PAGE = 50

/**
 * Task search (mobile-search, ADR 0046): the query, the core's pages of matches (SearchTasks) and
 * "Show more". Every rule (matching, order, paging) is the core's; this keeps the pages loaded so
 * far and formats them. The latest query wins: a newer query (or [refresh]) cancels the work of the
 * older one, whose answer is never shown. The query outlives the overlay and this model through
 * [last]. Core calls run on [calls], never on the main thread.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class SearchModel(
    private val scope: CoroutineScope,
    private val holder: CoreHolder,
    private val last: LastSearch,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
    private val locale: () -> Locale = { Locale.getDefault() },
) {
    private val queryFlow = MutableStateFlow(last.query)
    private val stateFlow = MutableStateFlow<SearchState>(SearchState.Hint)

    /** Bumped by [refresh]: the same query runs again from its first page. */
    private val runs = MutableStateFlow(0)

    /** "Show more" taps, read by the current query's run (one kept while a page loads). */
    private val more = MutableSharedFlow<Unit>(extraBufferCapacity = 1, onBufferOverflow = BufferOverflow.DROP_LATEST)

    /** The query as typed. */
    val query: StateFlow<String> = queryFlow.asStateFlow()

    /** What the overlay shows. */
    val state: StateFlow<SearchState> = stateFlow.asStateFlow()

    init {
        scope.launch(calls) {
            combine(queryFlow.map { it.trim() }.distinctUntilChanged(), runs) { q, run -> q to run }
                .flatMapLatest { (q, _) -> pages(q) }
                .collect { stateFlow.value = it }
        }
    }

    /** Sets the query; results follow it (the latest query wins). */
    fun setQuery(q: String) {
        last.query = q
        queryFlow.value = q
    }

    /** Loads the next page of the current results (nothing without one, or for an older query). */
    fun showMore() {
        more.tryEmit(Unit)
    }

    /** Runs the current query again from its first page (the overlay reopened, a result was gone). */
    fun refresh() {
        runs.value++
    }

    /** The states of query [q]: its first page, then one more page per "Show more". */
    private fun pages(q: String): Flow<SearchState> = flow {
        if (q.isEmpty()) {
            emit(SearchState.Hint)
            return@flow
        }
        val planner = (holder.state.first { it is CoreState.Ready } as CoreState.Ready).planner
        var page = fetch(planner, q, "") ?: return@flow
        var rows = resultRows(page, q, today(), locale())
        emit(state(q, page, rows))
        more.collect {
            if (page.nextPageToken.isEmpty()) return@collect
            val next = try {
                fetch(planner, q, page.nextPageToken)
            } catch (e: ConnectException) {
                // A token the core refuses (its format changed under it): start the query again.
                if (e.code != Code.INVALID_ARGUMENT) throw e
                rows = emptyList()
                fetch(planner, q, "")
            } ?: return@collect
            val seen = rows.mapTo(HashSet()) { it.id }
            rows = rows + resultRows(next, q, today(), locale()).filter { seen.add(it.id) }
            page = next
            emit(state(q, page, rows))
        }
    }

    private fun state(q: String, page: SearchTasksResponse, rows: List<ResultUi>): SearchState =
        if (page.totalCount == 0 && rows.isEmpty()) {
            SearchState.NoMatch(q)
        } else {
            SearchState.Results(q, maxOf(page.totalCount, rows.size), rows, page.nextPageToken.isNotEmpty())
        }

    /**
     * One page of [q] from [token]; null when the call failed (logged; the shown results stay). An
     * INVALID_ARGUMENT for a token is thrown, for the caller to start over.
     */
    private suspend fun fetch(planner: PlannerServiceClientInterface, q: String, token: String): SearchTasksResponse? {
        val req = SearchTasksRequest.newBuilder().setQuery(q).setPageSize(SEARCH_PAGE).setPageToken(token).build()
        return try {
            planner.searchTasks(req).getOrThrow()
        } catch (e: CancellationException) {
            throw e
        } catch (e: ConnectException) {
            if (token.isNotEmpty() && e.code == Code.INVALID_ARGUMENT) throw e
            Log.w(LogcatSink.TAG, "task search failed: ${e.code}")
            null
        }
    }

    private fun today(): LocalDate = LocalDate.now(clock)
}

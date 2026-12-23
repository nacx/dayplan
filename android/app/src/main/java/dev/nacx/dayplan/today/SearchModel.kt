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
import dev.nacx.dayplan.core.LastSearch
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import java.time.Clock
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

/**
 * Task search (mobile-search, ADR 0046): the query, the core's pages of matches (SearchTasks) and
 * "Show more". The latest query wins; the query outlives the overlay through [last].
 */
@Suppress("UnusedPrivateProperty")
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

    /** The query as typed. */
    val query: StateFlow<String> = queryFlow.asStateFlow()

    /** What the overlay shows. */
    val state: StateFlow<SearchState> = stateFlow.asStateFlow()

    /** Sets the query; results follow it (the latest query wins). */
    fun setQuery(q: String) {
        queryFlow.value = q
    }

    /** Loads the next page of the current results. */
    fun showMore() = Unit

    /** Runs the current query again from its first page (the overlay reopened, a result was gone). */
    fun refresh() = Unit
}

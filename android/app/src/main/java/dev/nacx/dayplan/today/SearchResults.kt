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

import dev.nacx.dayplan.proto.dayplan.v1.SearchTasksResponse
import java.time.LocalDate
import java.util.Locale

/** One search result row (mobile-search): presentation only, every rule is the core's (ADR 0046). */
data class ResultUi(
    val id: String,
    val title: String,
    /** The task's own day. */
    val day: LocalDate,
    /** [day] as the row shows it: "Today", "Mon 21 Dec", with the year when it isn't this year. */
    val dayText: String,
    val priority: Priority,
    val status: Status,
    val done: Boolean,
    /** The parent's title for a subtask, else null. */
    val parentTitle: String?,
    /** One line of the notes around the match when only the notes match, else null. */
    val excerpt: String?,
    /** The ranges of [title] that match the query. */
    val titleMatches: List<IntRange>,
    /** The ranges of [excerpt] that match the query. */
    val excerptMatches: List<IntRange>,
)

/**
 * The ranges of [text] that match [query] (trimmed, compared in lower case), in order and not
 * overlapping; none for a blank query. Presentation only: the core decides what matches.
 */
@Suppress("UnusedParameter")
fun highlight(text: String, query: String): List<IntRange> = emptyList()

/** The rows of a page of SearchTasks for [query], as of [today]. */
@Suppress("UnusedParameter")
fun resultRows(resp: SearchTasksResponse, query: String, today: LocalDate, locale: Locale = Locale.getDefault()): List<ResultUi> = emptyList()

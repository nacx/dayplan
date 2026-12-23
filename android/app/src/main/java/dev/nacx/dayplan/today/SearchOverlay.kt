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

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.SearchField
import dev.nacx.dayplan.ui.theme.extras
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

/** Test tags of the search overlay (mobile-search). */
object SearchTags {
    /** The entry bar's magnifier. */
    const val OPEN = "search-open"
    const val FIELD = "search-field"
    const val CLEAR = "search-clear"
    const val CLOSE = "search-close"
    const val COUNT = "search-count"
    const val HINT = "search-hint"
    const val NO_MATCH = "search-no-match"
    const val LIST = "search-list"
    const val RESULT = "search-result"
    const val MORE = "search-more"
}

/**
 * What the search overlay reads and does (mobile-search): the [SearchModel]'s query and state and
 * intents, and [choose], which shows a chosen task where it lives ([TodayViewModel.revealOn]).
 */
class SearchUi(
    val query: StateFlow<String>,
    val state: StateFlow<SearchState>,
    val setQuery: (String) -> Unit,
    val showMore: () -> Unit,
    val refresh: () -> Unit,
    val choose: suspend (String) -> RevealOutcome,
)

/** The longest query the field takes (the core's limit, in characters). */
private const val MAX_SEARCH = 1000

/** How long "Task no longer exists" shows. */
private const val GONE_MS = 2_500L

/** A done result's alpha (design option B: dimmed, struck through). */
private const val DONE_ALPHA = 0.72f

/**
 * Task search over Today (mobile-search option B): the count and a close control on top, the
 * results in between, and the query field docked at the bottom, above the keyboard. It covers the
 * screen without replacing it, so closing it leaves the view, day and scroll position as they were.
 * Opening runs the kept query again ([SearchUi.refresh]); choosing a result calls [onChosen] with
 * the task and its row's index once the view shows it, or says the task is gone and stays.
 */
@Composable
fun SearchOverlay(ui: SearchUi, onClose: () -> Unit, onChosen: (id: String, index: Int?) -> Unit) {
    val colors = MaterialTheme.colorScheme
    val query by ui.query.collectAsStateWithLifecycle()
    val state by ui.state.collectAsStateWithLifecycle()
    val focus = remember { FocusRequester() }
    val keyboard = LocalSoftwareKeyboardController.current
    val scope = rememberCoroutineScope()
    var gone by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) {
        ui.refresh()
        focus.requestFocus()
        keyboard?.show()
    }
    LaunchedEffect(gone) {
        if (gone) {
            delay(GONE_MS)
            gone = false
        }
    }
    BackHandler(onBack = onClose)
    val choose: (String) -> Unit = { id ->
        scope.launch {
            when (val outcome = ui.choose(id)) {
                RevealOutcome.Gone -> {
                    gone = true
                    ui.refresh()
                }
                is RevealOutcome.Shown -> {
                    keyboard?.hide()
                    onChosen(id, outcome.index)
                }
            }
        }
    }
    Box(
        Modifier
            .fillMaxSize()
            .background(colors.background)
            // Taps never reach the list under the overlay.
            .clickable(enabled = false, onClick = {}),
    ) {
        Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
            TopStrip(state, onClose)
            Box(Modifier.weight(1f).fillMaxWidth()) {
                when (val s = state) {
                    SearchState.Hint -> Hint()
                    is SearchState.NoMatch -> Message(stringResource(R.string.search_no_match, s.query), SearchTags.NO_MATCH)
                    is SearchState.Results -> Results(s, choose, ui.showMore)
                }
                if (gone) GoneNotice(Modifier.align(Alignment.BottomCenter))
            }
            HorizontalDivider(color = colors.outlineVariant)
            QueryField(query, ui.setQuery, focus, onSearch = { keyboard?.hide() })
        }
    }
}

/** The count of matches (none for the hint and no-match states) and the close control. */
@Composable
private fun TopStrip(state: SearchState, onClose: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().defaultMinSize(minHeight = 52.dp).padding(start = 20.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        val count = (state as? SearchState.Results)?.total
        Text(
            text = count?.let { pluralStringResource(R.plurals.search_results, it, it) }.orEmpty(),
            fontSize = 13.sp,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.weight(1f).testTag(SearchTags.COUNT).semantics { heading() },
        )
        IconButton(onClick = onClose, modifier = Modifier.testTag(SearchTags.CLOSE)) {
            Icon(Glyphs.Close, stringResource(R.string.search_close), tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(16.dp))
        }
    }
}

/** The empty query's hint: what search finds. */
@Composable
private fun Hint() {
    Column(
        Modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 40.dp).testTag(SearchTags.HINT),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(Glyphs.Search, null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(28.dp))
        Text(
            stringResource(R.string.search_hint),
            fontSize = 15.sp,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
        )
    }
}

/** A one-line state message (no matches). */
@Composable
private fun Message(text: String, tag: String) {
    Text(
        text,
        fontSize = 15.sp,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        textAlign = TextAlign.Center,
        modifier = Modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 40.dp).testTag(tag),
    )
}

/** The results card: the rows in search order, a "Done" label before the first done one, and "Show more". */
@Composable
private fun Results(state: SearchState.Results, choose: (String) -> Unit, showMore: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val firstDone = state.rows.indexOfFirst { it.done }
    LazyColumn(Modifier.fillMaxSize().padding(horizontal = LIST_INSET).testTag(SearchTags.LIST)) {
        items(state.rows.size, key = { state.rows[it].id }) { i ->
            val row = state.rows[i]
            if (i == firstDone) {
                Text(
                    stringResource(R.string.search_done),
                    fontSize = 12.sp,
                    fontWeight = FontWeight.Medium,
                    color = colors.outline,
                    modifier = Modifier.padding(start = 8.dp, top = 14.dp, bottom = 6.dp).semantics { heading() },
                )
            }
            val first = i == 0 || i == firstDone
            val last = i == state.rows.lastIndex || i + 1 == firstDone
            val shape = RoundedCornerShape(
                topStart = if (first) 14.dp else 0.dp,
                topEnd = if (first) 14.dp else 0.dp,
                bottomStart = if (last) 14.dp else 0.dp,
                bottomEnd = if (last) 14.dp else 0.dp,
            )
            Column(Modifier.clip(shape).background(colors.surface)) {
                ResultRow(row) { choose(row.id) }
                if (!last) HorizontalDivider(color = colors.outlineVariant, modifier = Modifier.padding(start = 48.dp))
            }
        }
        if (state.more) {
            item(key = "more") {
                Text(
                    stringResource(R.string.search_show_more),
                    fontSize = 15.sp,
                    fontWeight = FontWeight.Medium,
                    color = colors.primary,
                    textAlign = TextAlign.Center,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(10.dp))
                        .clickable(role = Role.Button, onClick = showMore)
                        .padding(vertical = 16.dp)
                        .testTag(SearchTags.MORE),
                )
            }
        }
        item(key = "end") { Spacer(Modifier.size(12.dp)) }
    }
}

/**
 * One result (design option B): the status glyph; the title with the match highlighted, a meta line
 * (the phase unless To do, the parent of a subtask) and, for a notes-only match, the notes excerpt;
 * the day over the priority dot. One TalkBack item whose description holds every fact.
 */
@Composable
private fun ResultRow(row: ResultUi, onClick: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val hl = SpanStyle(background = colors.primary.copy(alpha = if (colors.background.luminance() < 0.5f) 0.30f else 0.22f))
    val status = stringResource(statusName(row.status))
    val priority = stringResource(priorityDescription(row.priority))
    val parent = row.parentTitle?.let { stringResource(R.string.search_subtask_of, it) }
    val description = listOfNotNull(row.title, row.dayText, status, priority, parent, row.excerpt).joinToString(", ")
    Row(
        Modifier
            .fillMaxWidth()
            .semantics(mergeDescendants = true) { contentDescription = description }
            .clickable(onClick = onClick)
            .testTag(SearchTags.RESULT)
            .alpha(if (row.done) DONE_ALPHA else 1f)
            .defaultMinSize(minHeight = 52.dp)
            .padding(start = 14.dp, end = 14.dp, top = 9.dp, bottom = 9.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Box(Modifier.padding(top = 1.dp)) { StatusCheck(row.status) }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(
                text = highlighted(row.title, row.titleMatches, hl),
                fontSize = 15.5.sp,
                color = if (row.done) colors.onSurfaceVariant else colors.onSurface,
                textDecoration = if (row.done) TextDecoration.LineThrough else null,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            val meta = listOfNotNull(
                status.takeIf { row.status != Status.TODO && row.status != Status.DONE },
                row.parentTitle?.let { stringResource(R.string.search_in_parent, it) },
            )
            if (meta.isNotEmpty()) {
                Text(meta.joinToString(" · "), fontSize = 12.5.sp, color = colors.onSurfaceVariant, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            row.excerpt?.let {
                Text(highlighted(it, row.excerptMatches, hl), fontSize = 12.5.sp, color = colors.onSurfaceVariant, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        Spacer(Modifier.width(10.dp))
        Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(row.dayText, fontSize = 12.5.sp, color = colors.onSurfaceVariant, maxLines = 1)
            PriorityDot(row.priority)
        }
    }
}

/** [text] with [ranges] drawn in [style]. */
private fun highlighted(text: String, ranges: List<IntRange>, style: SpanStyle): AnnotatedString = buildAnnotatedString {
    append(text)
    for (r in ranges) if (r.first >= 0 && r.last < text.length) addStyle(style, r.first, r.last + 1)
}

/** "Task no longer exists": the chosen result was deleted (by another device, say). */
@Composable
private fun GoneNotice(modifier: Modifier) {
    Text(
        stringResource(R.string.search_gone),
        fontSize = 14.sp,
        color = MaterialTheme.colorScheme.surface,
        modifier = modifier
            .padding(12.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(MaterialTheme.colorScheme.onSurface)
            .padding(horizontal = 16.dp, vertical = 12.dp)
            .semantics { liveRegion = LiveRegionMode.Polite },
    )
}

/** The query field docked at the bottom, with a clear control while it has text. */
@Composable
private fun QueryField(query: String, setQuery: (String) -> Unit, focus: FocusRequester, onSearch: () -> Unit) {
    val label = stringResource(R.string.search_placeholder)
    Box(Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surface).padding(horizontal = 8.dp, vertical = 6.dp)) {
        SearchField(
            value = query,
            onValueChange = { setQuery(singleLine(it).take(MAX_SEARCH)) },
            placeholder = label,
            fontSize = 16.sp,
            onSearch = onSearch,
            leading = { Icon(Glyphs.Search, null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp)) },
            trailing = if (query.isEmpty()) {
                null
            } else {
                {
                    IconButton(onClick = { setQuery("") }, modifier = Modifier.testTag(SearchTags.CLEAR)) {
                        Icon(Glyphs.Close, stringResource(R.string.search_clear), tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(14.dp))
                    }
                }
            },
            modifier = Modifier
                .focusRequester(focus)
                .semantics { contentDescription = label }
                .testTag(SearchTags.FIELD),
        )
    }
}

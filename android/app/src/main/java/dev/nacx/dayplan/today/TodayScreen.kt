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

import kotlinx.coroutines.withTimeoutOrNull
import androidx.compose.runtime.withFrameNanos
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.snap
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.unit.IntOffset
import androidx.compose.foundation.layout.offset
import androidx.compose.animation.core.Animatable
import androidx.compose.runtime.SideEffect
import android.animation.ValueAnimator
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.text.TextStyle as ComposeTextStyle
import androidx.compose.ui.text.rememberTextMeasurer
import android.content.res.Resources
import kotlinx.coroutines.flow.first
import kotlin.math.abs
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.FlowRow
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
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.LocalTextStyle
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Snackbar
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.EnterTransition
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.animation.shrinkVertically
import androidx.compose.animation.expandVertically
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import java.time.LocalDate
import java.time.YearMonth
import androidx.compose.ui.layout.Layout
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.ui.platform.LocalConfiguration
import java.time.format.TextStyle
import androidx.compose.foundation.layout.imePadding
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.MutableStateFlow

/** Test tags of the Today screen's fixed texts. */
object TodayTags {
    const val DATE = "date"
    const val FAILURE = "failure"
    const val REASON = "failure-reason"
    const val RETRY = "failure-retry"
    const val LIST = "today-list"
    const val ENTRY = "entry"
    const val SEND = "entry-send"
    const val NOTE_FIELD = "sheet-note"
    const val NOTE_SET = "sheet-note-set"
    const val SNACKBAR = "snackbar"
    const val UNDO = "snackbar-undo"
    const val REMINDER_NOTE = "reminder-note"
    const val NOTE_ACTION = "reminder-note-action"
    const val NOTE_DISMISS = "reminder-note-dismiss"
    const val PREV_DAY = "day-prev"
    const val NEXT_DAY = "day-next"
    const val TODAY_PILL = "day-today"
    const val DAY_ROW = "day-row"
    const val CONTEXT = "day-context"
    const val DATE_BUTTON = "date-button"
    const val VIEW_DAY = "view-day"
    const val VIEW_WEEK = "view-week"
    const val VIEW_SWITCH = "view-switch"
    const val VIEW_THUMB = "view-thumb"
    const val DROP_LINE = "drop-line"
    const val DROP_CHIP = "drop-chip"
    const val DRAG_FLOAT = "drag-float"
    const val HEADER = "header"
    const val LANDING = "landing"
    const val DRAG_CARD_MORE = "drag-more"
    const val DROP_HEAD = "drop-head"
    const val WEEK_TODAY_BADGE = "week-today-badge"
    const val SWIPE_DONE = "swipe-done"
    const val SWIPE_DELETE = "swipe-delete"
    const val FILTER_BUTTON = "filter-button"
    const val FILTER_SHEET = "filter-sheet"
    const val FILTER_CLEAR = "filter-clear"
    const val FILTER_SHOW_COMPLETED = "filter-show-completed"
    const val NO_MATCHES = "no-matches"

    /** A row's status check. */
    fun check(id: String) = "check-$id"

    /** The sheet's row for [status]. */
    fun sheetStatus(status: Status) = "sheet-status-${status.name}"

    /** The sheet's button for [priority]. */
    fun sheetPriority(priority: Priority) = "sheet-priority-${priority.name}"

    /** The filter sheet's chip for [priority]. */
    fun filterPriority(priority: Priority) = "filter-priority-${priority.name}"

    /** The filter sheet's chip for [status]. */
    fun filterStatus(status: Status) = "filter-status-${status.name}"

    /** The summary chip (under the counts) for [priority]. */
    fun summaryPriority(priority: Priority) = "filter-summary-priority-${priority.name}"

    /** The summary chip (under the counts) for [status]. */
    fun summaryStatus(status: Status) = "filter-summary-status-${status.name}"
}

/** Test tags of the task detail page (ADR 0045, option B). */
object DetailTags {
    const val PAGE = "detail"
    const val BACK = "detail-back"
    const val DAY = "detail-day"
    const val TITLE = "detail-title"
    const val STATUS_CHIP = "detail-status"
    const val NOTES = "detail-notes"
    const val NOTES_FIELD = "detail-notes-field"
    const val SAVED = "detail-saved"
    const val SUBTASKS = "detail-subtasks"
    const val ADD_SUBTASK = "detail-add-subtask"
    const val LINKS = "detail-links"
    const val ADD_LINK = "detail-add-link"
    const val LINK_SEARCH = "detail-link-search"
    const val LINK_KIND_BLOCKED = "detail-link-kind-blocked"
    const val LINK_KIND_DEPENDS = "detail-link-kind-depends"
    const val REPEAT = "detail-repeat"
    const val REPEAT_STOP = "detail-repeat-stop"
    const val REPEAT_SET = "detail-repeat-set"
    const val REPEAT_N = "detail-repeat-n"
    const val REMINDER = "detail-reminder"
    const val REMINDER_SET = "detail-reminder-set"
    const val REMINDER_REMOVE = "detail-reminder-remove"
    const val REMINDER_TIME = "detail-reminder-time"
    const val REMINDER_EARLIER = "detail-reminder-earlier"
    const val REMINDER_LATER = "detail-reminder-later"
    const val REMINDER_PAST = "detail-reminder-past"
    const val MOVE = "detail-move"
    const val DELETE = "detail-delete"

    /** A subtask row. */
    fun subtask(id: String) = "detail-subtask-$id"

    /** A subtask's check. */
    fun subtaskCheck(id: String) = "detail-subtask-check-$id"

    /** A subtask's rename control. */
    fun subtaskRename(id: String) = "detail-subtask-rename-$id"

    /** A link to task [id]. */
    fun link(id: String) = "detail-link-$id"

    /** A link's unlink control. */
    fun unlink(id: String) = "detail-unlink-$id"

    /** A link picker candidate. */
    fun candidate(id: String) = "detail-candidate-$id"

    /** A repeat kind in the editor (its LinkGroup-like name: DAILY, WEEKDAYS, WEEKLY, DAYS, WEEKS, MONTHLY). */
    fun repeatKind(kind: String) = "detail-repeat-$kind"

    /** A weekday toggle in the Weekly editor (1 = Monday … 7 = Sunday). */
    fun weekday(day: Int) = "detail-weekday-$day"

    /** A reminder preset (HOUR, LATER, TOMORROW, WEEK). */
    fun preset(kind: String) = "detail-preset-$kind"

    /** A checkbox of the rendered notes, on source [line]. */
    fun checkbox(line: Int) = "detail-checkbox-$line"
}

/** What the Today screen's edit controls do: the view model's intents (android-editing). */
class EditActions(
    val tapCheck: (String) -> Unit = {},
    val add: (String) -> Boolean = { false },
    val setStatus: (String, Status, String?) -> Unit = { _, _, _ -> },
    val setPriority: (String, Priority) -> Unit = { _, _ -> },
    val delete: (String) -> Unit = {},
    val undoDelete: () -> Unit = {},
    val dismissNotice: () -> Unit = {},
    val background: () -> Unit = {},
    val restoreTitle: Flow<String> = emptyFlow(),
    /** Day navigation (android-gestures): one day back or forward, today, and the return to the foreground. */
    val go: (Int) -> Unit = {},
    val goToday: () -> Unit = {},
    val foreground: () -> Unit = {},
    /** A drag or TalkBack drop of a task (DropTask), a nest (NestTask) and an unnest (UnnestTask). */
    val drop: (String, Drop) -> Unit = { _, _ -> },
    val nest: (String, String) -> Unit = { _, _ -> },
    val unnest: (String) -> Unit = {},
    /** A swipe right: Done (with the grace), or back to To do when done. */
    val toggleDone: (String) -> Unit = {},
    /** The view (android-calendar): Day or Week; [go] then steps a day or a week. */
    val showMode: (ViewMode) -> Unit = {},
    /** Adds a task titled by the first argument at the end of a day (a Week section's add line). */
    val addTo: (String, LocalDate) -> Boolean = { _, _ -> false },
    /** The month grid: unfold or fold it, page it by months, pick a day. */
    val toggleMonth: () -> Unit = {},
    val pageMonth: (Int) -> Unit = {},
    val pick: (LocalDate) -> Unit = {},
    /** A drop in a Week section of a day, and a move to the end of a day (a month cell, "Move to day…"). */
    val dropIn: (String, LocalDate, Drop) -> Unit = { _, _, _ -> },
    /** TalkBack's nest and unnest of a Week section's row, in that section's day. */
    val nestIn: (String, String, LocalDate) -> Unit = { _, _, _ -> },
    val unnestIn: (String, LocalDate) -> Unit = { _, _ -> },
    val moveToDay: (String, LocalDate) -> Unit = { _, _ -> },
    /** The "Move to day…" grid's month (null: closed). */
    val pickerMonth: (YearMonth?) -> Unit = {},
    /** Opens a task's detail (android-details): a row's tap, or a long-press released without moving. */
    val openDetail: (String) -> Unit = {},
    /** The filters (unified-filters): toggle a priority or a status in or out, or clear both. */
    val toggleFilterPriority: (Priority) -> Unit = {},
    val toggleFilterStatus: (Status) -> Unit = {},
    val clearFilters: () -> Unit = {},
)

/**
 * The Today screen (design option A, "Desk list"): the date and the counts, then one card with a
 * row per task as on the desktop. A tap on a status check cycles the status; the snackbar shows
 * notices (editing option A, "Docked bar").
 */
@Composable
fun TodayScreen(
    state: TodayUiState,
    onToggleCollapsed: (String) -> Unit,
    onToggleShowCompleted: () -> Unit,
    syncEntry: (@Composable () -> Unit)? = null,
    actions: EditActions = EditActions(),
    reveal: String? = null,
    onRevealed: () -> Unit = {},
    /** For a tapped reminder: shows today, then the row index to scroll to (null: not on Today). */
    revealIndex: suspend (String) -> Int? = { null },
    onNoteAction: (ReminderNoteKind) -> Unit = {},
    onNoteDismiss: () -> Unit = {},
    /** The open task detail (android-details), shown over the list; null when none is open. */
    detail: StateFlow<DetailUi?> = NO_DETAIL,
    detailActions: DetailActions = DetailActions(),
    /** The detail's link picker candidates. */
    candidates: StateFlow<List<LinkCandidateUi>> = NO_CANDIDATES,
    /** Whether a detail is open (its stack isn't empty). */
    detailStack: StateFlow<Boolean> = NOT_OPEN,
    /** Task search (mobile-search), opened from the entry bar's magnifier; null: no search. */
    search: SearchUi? = null,
) {
    // Hoisted, so the scroll position outlives any state the list isn't shown in.
    val listState = rememberLazyListState()
    // Whether a detail page covers the list (only its opening and closing recompose this screen).
    val detailShown by remember(detail) { detail.map { it != null }.distinctUntilChanged() }.collectAsStateWithLifecycle(false)
    val stacked by detailStack.collectAsStateWithLifecycle()
    val detailOpen = detailShown || stacked
    // The entry bar's text; a failed add puts its title back when the bar is empty.
    var entry by rememberSaveable { mutableStateOf("") }
    LaunchedEffect(actions.restoreTitle) { actions.restoreTitle.collect { if (entry.isEmpty()) entry = it } }
    // Task search (mobile-search): whether its overlay covers the screen, and the result chosen last
    // (its row's index once the view shows it), which the list scrolls to and flashes.
    var searchOpen by rememberSaveable { mutableStateOf(false) }
    var chosen by remember { mutableStateOf<Pair<String, Int?>?>(null) }
    // The last task added, for TalkBack's announcement.
    var added by remember { mutableStateOf("") }
    // Set by an add: the next list change scrolls the new row into view.
    var revealAdded by remember { mutableStateOf(false) }
    // A tapped reminder (android-alarms AC-10): once the list is there, scroll its row (or its
    // collapsed parent's) into view and flash it once; a task not on Today scrolls nowhere.
    var flashing by remember { mutableStateOf<String?>(null) }
    // In Week, the section the flash is in (a chosen search result's day; null: today's).
    var flashDay by remember { mutableStateOf<LocalDate?>(null) }
    val current by rememberUpdatedState(state)
    LaunchedEffect(reveal) {
        if (reveal == null) return@LaunchedEffect
        // Cleared only once done: clearing it changes this effect's key, which would cancel the scroll.
        // revealIndex shows today first (android-gestures AC-9) and waits for its view.
        try {
            val i = revealIndex(reveal)
            if (i != null) {
                // The list is composed once today's view is on screen.
                snapshotFlow { listState.layoutInfo.totalItemsCount }.first { it > i }
                listState.animateScrollToItem(i, scrollOffset = -listState.layoutInfo.viewportSize.height / 3)
                flashing = (current as? TodayUiState.Ready)?.rows?.getOrNull(i)?.id
            }
        } finally {
            onRevealed()
        }
    }
    LaunchedEffect(chosen) {
        val (id, i) = chosen ?: return@LaunchedEffect
        try {
            // The screen recomposes onto the task's day after the view model shows it: wait for the
            // row at i to be this task, then let the day change scroll to the top first (two frames).
            if (i != null) {
                withTimeoutOrNull(CHOSEN_WAIT_MS) {
                    snapshotFlow { (current as? TodayUiState.Ready)?.let { r -> r.week?.let { w -> weekRowId(weekKeys(w).getOrNull(i)) } ?: r.rows.getOrNull(i)?.id } }
                        .first { it == id }
                }
                withFrameNanos {}
                withFrameNanos {}
            }
            if (i != null) {
                snapshotFlow { listState.layoutInfo.totalItemsCount }.first { it > i }
                listState.animateScrollToItem(i, scrollOffset = -listState.layoutInfo.viewportSize.height / 3)
            }
            flashDay = (current as? TodayUiState.Ready)?.week?.let { w -> i?.let { weekItemDay(weekKeys(w).getOrNull(it)) } }
            flashing = id
        } finally {
            chosen = null
        }
    }
    // A day change slides the list in from the side it came from and starts it at the top
    // (option A); instant when animations are off (Compose scales its durations).
    val density = LocalDensity.current
    val slide = remember { Animatable(0f) }
    val shownDay = (state as? TodayUiState.Ready)?.day ?: (state as? TodayUiState.Starting)?.day
    var lastDay by remember { mutableStateOf(shownDay) }
    LaunchedEffect(shownDay) {
        val from = lastDay
        lastDay = shownDay
        if (shownDay == null || from == null || shownDay == from) return@LaunchedEffect
        listState.scrollToItem(0)
        // Animations off (Remove animations): no slide at all, not even its first frame (AC-29).
        if (!ValueAnimator.areAnimatorsEnabled()) return@LaunchedEffect
        slide.snapTo(with(density) { (if (shownDay > from) SLIDE_DP else -SLIDE_DP).dp.toPx() })
        slide.animateTo(0f, tween(SLIDE_MS))
    }
    // Back in the foreground: today again (spec).
    LifecycleEventEffect(Lifecycle.Event.ON_START) { actions.foreground() }
    LaunchedEffect(flashing) {
        if (flashing != null) {
            delay(FLASH_MS)
            flashing = null
            flashDay = null
        }
    }
    // Leaving the foreground ends the delete's Undo (spec).
    LifecycleEventEffect(Lifecycle.Event.ON_STOP) { actions.background() }
    // Leaving the screen drops the entry bar's focus, so coming back never opens the keyboard by
    // itself (android-alarms AC-15): it opens only when the user taps the field. On pause, not stop:
    // the app switcher pauses the activity without always stopping it.
    val focus = LocalFocusManager.current
    LifecycleEventEffect(Lifecycle.Event.ON_PAUSE) { focus.clearFocus(force = true) }
    // The header grid's cells, for drops of rows onto a day (android-calendar AC-17); the last
    // month shown, so the grid keeps its content while it folds.
    val monthTargets = remember { MonthTargets() }
    // The drag's landing for the header's pinned label (android-polish): written by the lists.
    val landing = remember { LandingState() }
    val lastMonth = remember { arrayOfNulls<MonthUi>(1) }
    Box(Modifier.fillMaxSize()) {
        // While search covers the screen, TalkBack reaches only search, not the list under it.
        val covered = search != null && searchOpen
        Surface(modifier = Modifier.fillMaxSize().then(if (covered) Modifier.clearAndSetSemantics {} else Modifier), color = MaterialTheme.colorScheme.background) {
            Column(modifier = Modifier.windowInsetsPadding(WindowInsets.safeDrawing)) {
                when (state) {
                    // Core failed: only why, nothing else (the date would suggest a usable day).
                    is TodayUiState.Failed -> Failed(state.reason)
                    // Starting: the date alone, no spinner (tenet: never wait).
                    is TodayUiState.Starting -> Header(HeaderUi(state.day, state.today), null, false, onToggleShowCompleted, null, actions, landing)
                    is TodayUiState.Ready -> {
                        Header(
                            HeaderUi(state.day, state.today, state.mode, state.month?.month), state.counts, state.showCompleted,
                            onToggleShowCompleted, syncEntry, actions, landing, state.filters, state.filterCounts,
                        )
                        // The month grid unfolded under the header (android-calendar), pushing the list down.
                        // With "Remove animations" on it unfolds and folds at once (AC-23).
                        val motion = ValueAnimator.areAnimatorsEnabled()
                        AnimatedVisibility(
                            visible = state.month != null,
                            enter = if (motion) expandVertically() else EnterTransition.None,
                            exit = if (motion) shrinkVertically() else ExitTransition.None,
                        ) {
                            val shownMonth = state.month ?: lastMonth[0]
                            if (shownMonth != null) {
                                lastMonth[0] = shownMonth
                                MonthGrid(shownMonth, onPick = actions.pick, onPage = actions.pageMonth, targets = monthTargets, modifier = Modifier.padding(bottom = 8.dp))
                            }
                        }
                        if (state.month == null) LaunchedEffect(Unit) { monthTargets.cells.clear() }
                        state.reminderNote?.let { kind -> ReminderNoteCard(kind, onAction = { onNoteAction(kind) }, onDismiss = onNoteDismiss) }
                        // The list fills the room above the entry bar; the snackbar floats over its
                        // bottom, just above the bar (editing option A).
                        Box(Modifier.weight(1f).fillMaxWidth()) {
                            val week = state.week
                            if (state.mode == ViewMode.WEEK && week != null) {
                                // The week agenda (android-calendar): a card per day.
                                WeekAgenda(week, state.day, listState, onToggleCollapsed, actions, actions.openDetail, flashing, monthTargets = monthTargets.takeIf { state.month != null }, landing = landing, flashDay = flashDay)
                            } else if (state.rows.isEmpty() && state.omitted == 0) {
                                // Filtered to nothing (unified-filters AC-23), or a day with nothing planned.
                                val filtered = state.filters.active
                                Text(
                                    text = stringResource(
                                        when {
                                            filtered -> R.string.no_matching
                                            state.away -> R.string.nothing_planned
                                            else -> R.string.nothing_today
                                        },
                                    ),
                                    style = MaterialTheme.typography.bodyLarge,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 24.dp)
                                        .then(if (filtered) Modifier.testTag(TodayTags.NO_MATCHES) else Modifier),
                                )
                            } else {
                                Box(
                                    Modifier.fillMaxSize().graphicsLayer {
                                        translationX = slide.value
                                        alpha = 1f - (abs(slide.value) / (SLIDE_DP * density.density)).coerceIn(0f, 1f)
                                    },
                                ) {
                                    TaskList(state.rows, state.day, state.omitted, listState, onToggleCollapsed, actions, actions.openDetail, flashing, monthTargets = monthTargets.takeIf { state.month != null }, landing = landing)
                                }
                            }
                            if (!detailOpen) state.notice?.let { NoticeBar(it, actions, Modifier.align(Alignment.BottomCenter)) }
                        }
                        EntryBar(entry, { entry = it }, onSearch = search?.let { { searchOpen = true } }, onSubmit = {
                            val title = entry.trim()
                            if (actions.add(entry)) {
                                entry = ""
                                revealAdded = true
                                added = title
                            }
                        })
                        // TalkBack hears "Added <title>" (a polite live region; announceForAccessibility
                        // is deprecated).
                        val addedText = if (added.isEmpty()) "" else stringResource(R.string.added, added)
                        Box(Modifier.size(1.dp).semantics { liveRegion = LiveRegionMode.Polite; contentDescription = addedText })
                        LaunchedEffect(state.rows.size) {
                            if (revealAdded && state.rows.isNotEmpty() && state.mode == ViewMode.DAY) listState.animateScrollToItem(state.rows.lastIndex)
                            revealAdded = false
                        }
                    }
                }
            }
        }
        DetailOverlay(detail, detailStack, (state as? TodayUiState.Ready)?.let { it.today } ?: LocalDate.now(), (state as? TodayUiState.Ready)?.picker,
            detailActions,
            candidates,
            (state as? TodayUiState.Ready)?.reminderNote?.let { kind -> { ReminderNoteCard(kind, onAction = { onNoteAction(kind) }, onDismiss = onNoteDismiss) } },
            // While a detail is open its page covers the list, so the snackbar (a subtask's Undo,
            // "Couldn't save", "This task was deleted") docks at the page's bottom, under its content:
            // shown above everything, covering none of the page's controls.
            notice = (state as? TodayUiState.Ready)?.notice?.takeIf { detailOpen }?.let { n -> { NoticeBar(n, actions) } },
        )
        if (search != null && searchOpen) {
            SearchOverlay(search, onClose = { searchOpen = false }, onChosen = { id, i ->
                searchOpen = false
                chosen = id to i
            })
        }
    }
}

/** The snackbar (editing option A: Material's dark bar): a notice, with Undo after a delete. */
@Composable
private fun NoticeBar(notice: Notice, actions: EditActions, modifier: Modifier = Modifier) {
    val dismissLabel = stringResource(R.string.dismiss)
    val text = when (notice) {
        is Notice.Deleted -> if (notice.subtasks > 0) {
            pluralStringResource(R.plurals.deleted_with_subtasks, notice.subtasks, notice.title, notice.subtasks)
        } else {
            stringResource(R.string.deleted, notice.title)
        }
        Notice.CantUndo -> stringResource(R.string.cant_undo)
        Notice.MoveRefused -> stringResource(R.string.move_refused)
        Notice.TaskDeleted -> stringResource(R.string.task_deleted_elsewhere)
        is Notice.Failed -> stringResource(R.string.couldnt_save, notice.reason)
    }
    Snackbar(
        modifier = modifier.padding(12.dp).testTag(TodayTags.SNACKBAR).semantics {
            liveRegion = LiveRegionMode.Polite
            // Reachable with TalkBack, where the snackbar stays until dismissed.
            customActions = listOf(CustomAccessibilityAction(dismissLabel) { actions.dismissNotice(); true })
        },
        action = if (notice is Notice.Deleted) {
            {
                TextButton(onClick = actions.undoDelete, modifier = Modifier.testTag(TodayTags.UNDO)) {
                    Text(stringResource(R.string.undo))
                }
            }
        } else {
            null
        },
    ) {
        Text(text, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
private fun Failed(reason: String) {
    Column(modifier = Modifier.padding(24.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            text = stringResource(R.string.core_failed),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.error,
            modifier = Modifier.testTag(TodayTags.FAILURE),
        )
        Text(
            text = reason,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.testTag(TodayTags.REASON),
        )
        // The only retry (settled): a new activity reopens the core.
        Text(
            text = stringResource(R.string.core_failed_retry),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.testTag(TodayTags.RETRY),
        )
    }
}


/**
 * What the header shows (android-calendar): the shown [day] in [mode], and the month grid's
 * [month] when it is unfolded.
 */
private data class HeaderUi(
    val day: LocalDate,
    val today: LocalDate,
    val mode: ViewMode = ViewMode.DAY,
    val month: YearMonth? = null,
)

/**
 * The header (android-calendar, option C's two lines and option B's tabs): a small context line
 * ("Today · Tuesday", "This week") with the sync entry at its end; the big date or week range, the
 * button that unfolds the month grid, with the Today control and ‹ › after it, on its own row
 * below when they don't fit beside it (the label is never cut or covered); then the Day · Week tabs
 * and the counts. Days change by taps only: the header has no swipe.
 */
@Composable
private fun Header(
    ui: HeaderUi,
    counts: Counts?,
    showCompleted: Boolean,
    onToggleShowCompleted: () -> Unit,
    syncEntry: (@Composable () -> Unit)?,
    actions: EditActions,
    landing: LandingState? = null,
    filters: TaskFilters = TaskFilters(),
    filterCounts: FilterCounts = FilterCounts(),
) {
    val (day, today, mode, month) = ui
    var filtersOpen by remember { mutableStateOf(false) }
    val locale = LocalConfiguration.current.locales[0]
    val week = mode == ViewMode.WEEK
    val start = day.weekStart()
    val context = if (week) {
        val place = when (weekPlace(start, today)) {
            WeekPlace.THIS -> stringResource(R.string.this_week)
            WeekPlace.NEXT -> stringResource(R.string.next_week)
            WeekPlace.LAST -> stringResource(R.string.last_week)
            WeekPlace.OTHER -> stringResource(R.string.week_number, weekNumber(start))
        }
        val years = weekYears(start, today)
        if (years.isEmpty()) place else stringResource(R.string.context_years, place, years)
    } else {
        val weekday = day.dayOfWeek.getDisplayName(TextStyle.FULL, locale)
        when (day) {
            today -> stringResource(R.string.context_day, stringResource(R.string.today), weekday)
            today.minusDays(1) -> stringResource(R.string.context_day, stringResource(R.string.yesterday), weekday)
            today.plusDays(1) -> stringResource(R.string.context_day, stringResource(R.string.tomorrow), weekday)
            else -> weekday
        }
    }
    val label = if (week) weekLabel(start, locale) else dayDate(day, today, locale)
    val open = month != null
    // The Today control shows whenever today isn't in view, or the open grid is on another month.
    val away = if (week) start != today.weekStart() else day != today
    val showToday = away || (open && month != YearMonth.from(today))
    val (prev, next) = when {
        open -> R.string.previous_month to R.string.next_month
        week -> R.string.previous_week to R.string.next_week
        else -> R.string.previous_day to R.string.next_day
    }
    val step = { delta: Int -> if (open) actions.pageMonth(delta) else actions.go(delta) }
    // The date ladder (android-polish AC-1): the first form that fits beside ◉ ‹ › on one line, picked
    // here in composition (a form can move the year onto the context line, a sibling row).
    // The header spans the window: its width comes from the window, not from a SubcomposeLayout
    // (composing during measure widened a race with tests polling semantics, android-polish build).
    val maxWidth = with(LocalDensity.current) { LocalWindowInfo.current.containerSize.width.toDp() }
    Box(Modifier.testTag(TodayTags.HEADER)) {
    val measurer = rememberTextMeasurer()
    val density = LocalDensity.current
    // Measured as Text lays them out: the theme's text style (letter spacing included).
    val baseStyle = LocalTextStyle.current
    val forms = remember(day, mode, today, context, locale) { dateForms(day, mode, today, context, locale) }
    val free = with(density) { maxWidth.toPx() - (HEADER_PAD * 2 + DATE_CARET + 48.dp * (if (showToday) 3 else 2)).toPx() }
    val form = remember(forms, free, density.fontScale, density.density, baseStyle) {
        forms.firstOrNull { f ->
            measurer.measure(f.text, baseStyle.merge(ComposeTextStyle(fontSize = DATE_SIZE * f.scale, fontWeight = FontWeight.Medium)), maxLines = 1, softWrap = false).size.width <= free
        } ?: forms.last()
    }
    // The context line steps down too (92 %, 85 %) so it stays one line beside the switch and sync.
    val contextText = form.context ?: context
    val contextFree = with(density) { maxWidth.toPx() - (HEADER_PAD * 2 + 48.dp * (if (syncEntry != null) 3 else 2)).toPx() }
    val contextScale = remember(contextText, contextFree, density.fontScale, density.density, baseStyle) {
        listOf(1f, 0.92f, 0.85f).firstOrNull { k ->
            measurer.measure(contextText, baseStyle.merge(ComposeTextStyle(fontSize = CONTEXT_SIZE * k)), maxLines = 1, softWrap = false).size.width <= contextFree
        } ?: 0.85f
    }
    Column(modifier = Modifier.padding(start = HEADER_PAD, end = HEADER_PAD, top = 6.dp, bottom = 4.dp)) {
        Column(Modifier.testTag(TodayTags.DAY_ROW)) {
            // The context line, with the sync entry at its end (laid out, never drawn over the date).
            Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth().defaultMinSize(minHeight = 40.dp)) {
                Text(
                    text = contextText,
                    fontSize = CONTEXT_SIZE * contextScale,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.weight(1f).testTag(TodayTags.CONTEXT),
                )
                // The Day/Week switch (android-polish): calendar-page glyphs beside the sync entry.
                ViewSwitch(week = week, onShow = actions.showMode)
                if (syncEntry != null) syncEntry()
            }
            DateRow(
                date = {
                    val toggle = stringResource(if (open) R.string.hide_month else R.string.show_month)
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier
                            .clip(RoundedCornerShape(8.dp))
                            .clickable(role = Role.Button, onClickLabel = toggle, onClick = actions.toggleMonth)
                            .semantics(mergeDescendants = true) {
                                // TalkBack hears the new day or week (with its context: "Tomorrow ·
                                // Wednesday, 23 December") when it changes, and what a tap does.
                                liveRegion = LiveRegionMode.Polite
                                contentDescription = "$context, $label"
                                stateDescription = toggle
                            }
                            .testTag(TodayTags.DATE_BUTTON),
                    ) {
                        Text(
                            text = form.text,
                            fontSize = DATE_SIZE * form.scale,
                            fontWeight = FontWeight.Medium,
                            color = MaterialTheme.colorScheme.onBackground,
                            // Laid out at its own width (the row's when it wraps), so its box is its text.
                            modifier = Modifier.width(IntrinsicSize.Max).testTag(TodayTags.DATE),
                        )
                        Icon(
                            Glyphs.Caret,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(start = 4.dp).size(16.dp).graphicsLayer { rotationZ = if (open) 180f else 0f },
                        )
                    }
                },
                controls = {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        // ◉ ‹ › (android-polish H-B): the Today control is an icon just left of ‹.
                        if (showToday) TodayButton(onClick = actions.goToday)
                        DayButton(Glyphs.Back, stringResource(prev), TodayTags.PREV_DAY) { step(-1) }
                        DayButton(Glyphs.Forward, stringResource(next), TodayTags.NEXT_DAY) { step(1) }
                    }
                },
            )
        }
        // The counts line (android-polish: the view switch moved to the context line).
        Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            if (landing != null && landing.dragging) {
                // The pinned landing label (android-polish): where the dragged task would land, in words.
                Text(
                    text = landingText(landing.target, today),
                    fontSize = 14.sp,
                    fontWeight = FontWeight.Medium,
                    color = MaterialTheme.colorScheme.primary,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier
                        .weight(1f)
                        .defaultMinSize(minHeight = 48.dp)
                        .wrapContentHeight(Alignment.CenterVertically)
                        .semantics { liveRegion = LiveRegionMode.Polite }
                        .testTag(TodayTags.LANDING),
                )
            } else if (counts != null) {
                Column {
                    Row(modifier = Modifier.fillMaxWidth().defaultMinSize(minHeight = 48.dp), verticalAlignment = Alignment.CenterVertically) {
                        // A polite live region: TalkBack announces a change in the counts.
                        Row(
                            modifier = Modifier.weight(1f).semantics(mergeDescendants = true) { liveRegion = LiveRegionMode.Polite },
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            val muted = MaterialTheme.colorScheme.onSurfaceVariant
                            // "N in progress" in the accent while something is in progress, as on the desktop.
                            val line = stringResource(R.string.counts_open, counts.open, counts.inProgress)
                            val doing = stringResource(R.string.counts_in_progress, counts.inProgress)
                            val accent = MaterialTheme.colorScheme.primary
                            val text = remember(line, doing, accent, counts.inProgress) {
                                buildAnnotatedString {
                                    append(line)
                                    val at = line.indexOf(doing)
                                    if (counts.inProgress > 0 && at >= 0) addStyle(SpanStyle(color = accent), at, at + doing.length)
                                }
                            }
                            Text(text, fontSize = 14.sp, color = muted)
                            Spacer(Modifier.width(4.dp))
                            Text(stringResource(R.string.counts_done, counts.done), fontSize = 14.sp, color = muted)
                        }
                        // Every filter, show completed included, sits behind this button (unified-filters).
                        FilterButton(filters, onClick = { filtersOpen = true })
                    }
                    if (filters.active) FilterSummary(filters, actions.toggleFilterPriority, actions.toggleFilterStatus)
                }
                if (filtersOpen) {
                    FilterSheet(filters, filterCounts, showCompleted, counts.done, actions, onToggleShowCompleted, onDismiss = { filtersOpen = false })
                }
            }
        }
    }
    }
}

/** The header's side padding, the date's size and its caret's width (with its gap): the ladder's arithmetic. */
private val HEADER_PAD = 20.dp
private val DATE_SIZE = 26.sp
private val CONTEXT_SIZE = 13.sp
private val DATE_CARET = 20.dp

/**
 * The date and its controls, always side by side (android-polish AC-1): the controls at the end, the
 * date in the rest of the width. The ladder picks a label that fits; past it (beyond 1.5 at 360 dp)
 * the label wraps at a space, never cut or covered.
 */
@Composable
private fun DateRow(date: @Composable () -> Unit, controls: @Composable () -> Unit) {
    Layout(contents = listOf(date, controls)) { (d, c), constraints ->
        val free = constraints.copy(minWidth = 0, minHeight = 0)
        val cp = c.first().measure(free)
        val width = constraints.maxWidth
        val dp = d.first().measure(free.copy(maxWidth = (width - cp.width).coerceAtLeast(0)))
        val height = maxOf(dp.height, cp.height)
        layout(width, height) {
            dp.placeRelative(0, (height - dp.height) / 2)
            cp.placeRelative(width - cp.width, (height - cp.height) / 2)
        }
    }
}

/**
 * The Day/Week switch (android-ui-tweaks W-E): a sliding pill with the letters D and W, a raised
 * thumb under the selected one. Two 48 dp selectable tabs for TalkBack ("Day view" / "Week view");
 * the letters themselves aren't read. The thumb slides, or jumps when animations are off.
 */
@Composable
private fun ViewSwitch(week: Boolean, onShow: (ViewMode) -> Unit) {
    val track = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.07f)
    val animate = ValueAnimator.areAnimatorsEnabled()
    val thumbX by animateDpAsState(if (week) SWITCH_SEGMENT else 0.dp, if (animate) tween(SWITCH_SLIDE_MS) else snap(), label = "view-thumb")
    Box(
        modifier = Modifier
            .selectableGroup()
            .testTag(TodayTags.VIEW_SWITCH)
            .drawBehind {
                val inset = Offset(SWITCH_INSET_X.toPx(), (size.height - SWITCH_TRACK.toPx()) / 2)
                drawRoundRect(
                    color = track,
                    topLeft = inset,
                    size = Size(size.width - 2 * inset.x, SWITCH_TRACK.toPx()),
                    cornerRadius = CornerRadius(SWITCH_TRACK.toPx() / 2),
                )
            },
    ) {
        // The thumb: centred on its segment's letter in both states, and 2 dp inside the track's ends
        // (6..42 dp for Day, 54..90 dp for Week in a 4..92 dp track).
        Box(
            Modifier
                .offset { IntOffset((SWITCH_INSET_X + 2.dp + thumbX).roundToPx(), ((SWITCH_SEGMENT - SWITCH_TRACK) / 2 + 2.dp).roundToPx()) }
                .size(SWITCH_SEGMENT - (SWITCH_INSET_X + 2.dp) * 2, SWITCH_TRACK - 4.dp)
                .shadow(1.dp, CircleShape)
                .background(MaterialTheme.colorScheme.surface, CircleShape)
                .testTag(TodayTags.VIEW_THUMB),
        )
        Row {
            ViewSegment(stringResource(R.string.view_day_letter), stringResource(R.string.view_day_a11y), !week, TodayTags.VIEW_DAY) { onShow(ViewMode.DAY) }
            ViewSegment(stringResource(R.string.view_week_letter), stringResource(R.string.view_week_a11y), week, TodayTags.VIEW_WEEK) { onShow(ViewMode.WEEK) }
        }
    }
}

/** One segment of [ViewSwitch]: its letter, named [label] to TalkBack. */
@Composable
private fun ViewSegment(letter: String, label: String, selected: Boolean, tag: String, onClick: () -> Unit) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .size(SWITCH_SEGMENT)
            .clip(CircleShape)
            // No ripple: the sliding thumb is the feedback.
            .selectable(selected = selected, interactionSource = null, indication = null, role = Role.Tab, onClick = onClick)
            .semantics { contentDescription = label }
            .testTag(tag),
    ) {
        Text(
            text = letter,
            fontSize = 14.sp,
            fontWeight = FontWeight.Medium,
            color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.clearAndSetSemantics {},
        )
    }
}

/** The switch's segments (touch targets), its track's height and side inset, and the thumb's slide. */
private val SWITCH_SEGMENT = 48.dp
private val SWITCH_TRACK = 32.dp
private val SWITCH_INSET_X = 4.dp
private const val SWITCH_SLIDE_MS = 160

/** The Today control (android-polish H-B): a 48 dp calendar-with-dot button, "Go to today". */
@Composable
private fun TodayButton(onClick: () -> Unit) {
    val label = stringResource(R.string.go_to_today)
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .size(48.dp)
            .clip(CircleShape)
            .clickable(role = Role.Button, onClickLabel = label, onClick = onClick)
            .semantics { contentDescription = label }
            .testTag(TodayTags.TODAY_PILL),
    ) {
        Icon(Glyphs.Today, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(19.dp))
    }
}

/** A 48 dp day-navigation button (‹ or ›) labelled for TalkBack. */
@Composable
private fun DayButton(glyph: ImageVector, label: String, tag: String, onClick: () -> Unit) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .size(48.dp)
            .clip(CircleShape)
            .clickable(role = Role.Button, onClickLabel = label, onClick = onClick)
            .semantics { contentDescription = label }
            .testTag(tag),
    ) {
        Icon(glyph, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
    }
}

@Composable
private fun TaskList(
    rows: List<RowUi>,
    day: LocalDate,
    omitted: Int,
    listState: LazyListState,
    onToggleCollapsed: (String) -> Unit,
    actions: EditActions,
    onOpen: (String) -> Unit,
    flashing: String? = null,
    modifier: Modifier = Modifier,
    /** The open month grid's cells (android-calendar): a row dropped on one moves to that day. */
    monthTargets: MonthTargets? = null,
    /** Where the drag would land, for the header's pinned label (android-polish). */
    landing: LandingState? = null,
) {
    // The row facts the drop ports read, and titles for the TalkBack actions, once per list.
    val dropRows = remember(rows, day) { rows.map { it.dropRow(day) } }
    val titles = remember(rows) { rows.associate { it.id to it.title } }
    // The drag (option B): one detector over the list lifts a row on a long-press; the rows stay
    // still while the drag layer draws the line and the floating copy (AC-10..AC-20).
    val drag = remember(listState) { DragState(listState) }
    val density = LocalDensity.current
    drag.inset = with(density) { LIST_INSET.toPx() }
    drag.readGap = with(density) { READ_GAP.toPx() }
    drag.gapPx = with(density) { GAP_HEIGHT.toPx() }
    drag.thumbClear = with(density) { GAP_THUMB_CLEAR.toPx() }
    val gridSlack = with(density) { GRID_SLACK.toPx() }
    val haptics = LocalHapticFeedback.current
    val current by rememberUpdatedState(rows)
    val currentDrop by rememberUpdatedState(dropRows)
    val currentActions by rememberUpdatedState(actions)
    val currentOpen by rememberUpdatedState(onOpen)
    val currentTargets by rememberUpdatedState(monthTargets)
    val currentLanding by rememberUpdatedState(landing)
    // Where the gesture area is on screen (read only by the callbacks, so not snapshot state).
    val originBox = remember { arrayOf(Offset.Zero) }
    /**
     * Over a month cell (read at the probe, android-polish): the end of that day (none on the shown
     * day's cell, nor for a completed task); the list shows no target meanwhile. Called after every
     * list reading (moves and autoscroll steps), so only one indicator ever shows.
     */
    fun readCell() {
        val done = current.firstOrNull { it.id == drag.lifted?.taskId }?.status == Status.DONE
        val cell = currentTargets?.cellAbove(originBox[0] + drag.probe, gridSlack)?.takeIf { it != day && !done }
        currentTargets?.hover = cell
        if (cell != null) drag.clearTarget()
    }

    /** Publishes the drag's landing for the header (an equal value doesn't recompose it). */
    fun publishLanding() {
        val l = drag.lifted ?: return
        val t = drag.target
        currentLanding?.target = landingTarget(
            t?.first, t?.second, null, day, false, currentTargets?.hover,
            current.firstOrNull { it.id == l.taskId }?.title.orEmpty(),
        ) { id -> current.firstOrNull { it.id == id }?.title }
    }

    // A row swipe (option A): right toggles Done, left deletes; past a third of the row's width.
    val swipe = remember { SwipeState() }
    val scope = rememberCoroutineScope()
    val callbacks = remember(drag) {
        ListGestureCallbacks(
            rowAt = { at -> drag.rowAt(at) },
            onLift = { id, at ->
                HapticTrace.perform(haptics, HapticFeedbackType.LongPress)
                drag.lift(id, at, current)
                landing?.dragging = true
                landing?.target = null
            },
            onDrag = { at ->
                drag.move(at, current, currentDrop)
                readCell()
                publishLanding()
            },
            onRelease = { moved, cancelled ->
                val id = drag.lifted?.taskId
                val point = drag.release()
                landing?.dragging = false
                landing?.target = null
                val cell = currentTargets?.hover
                currentTargets?.hover = null
                when {
                    id == null || cancelled -> Unit
                    // A long-press released without moving opens the sheet, as before (AC-10).
                    !moved -> currentOpen(id)
                    // Over a month cell (android-calendar AC-17): the end of that day.
                    cell != null -> {
                        EditTiming.released()
                        currentActions.moveToDay(id, cell)
                    }
                    point != null -> {
                        EditTiming.released()
                        currentActions.drop(id, point)
                    }
                }
            },
            onSwipe = { id, dx ->
                // Read here, not in composition: layoutInfo changes on every scroll frame.
                swipe.follow(id, dx, listState.layoutInfo.viewportSize.width.toFloat(), haptics)
            },
            onSwipeEnd = { id, dx, cancelled ->
                swipe.finish(scope, dx, cancelled) { right ->
                    if (right) currentActions.toggleDone(id) else currentActions.delete(id)
                }
            },
        )
    }
    // AC-30's in-app timing: a release's result is composed once the rows change (tests only).
    val seenRows = remember { arrayOfNulls<List<RowUi>>(1) }
    SideEffect {
        if (seenRows[0] !== rows) {
            seenRows[0] = rows
            EditTiming.composed()
        }
    }
    // The landing gap's slide (android-ui-tweaks D-C): each new gap slides the rows from where they are.
    LaunchedEffect(drag) { drag.slide.follow() }
    val lifted = drag.lifted
    // Autoscroll while the finger is near the list's top or bottom edge.
    LaunchedEffect(lifted?.taskId) {
        if (lifted == null) return@LaunchedEffect
        val edge = with(density) { AUTOSCROLL_EDGE.toPx() }
        val max = with(density) { AUTOSCROLL_MAX.toPx() }
        drag.autoscroll(listState, edge, max) {
            drag.lifted?.let { drag.retarget(it, current, currentDrop) }
            readCell()
            publishLanding()
        }
    }
    Box(modifier.fillMaxSize().onGloballyPositioned { originBox[0] = it.positionInRoot() }.listGestures(enabled = true) { callbacks }) {
        LazyColumn(
            state = listState,
            modifier = Modifier
                .testTag(TodayTags.LIST)
                .padding(start = LIST_INSET, end = LIST_INSET, bottom = 16.dp)
                .clip(RoundedCornerShape(14.dp))
                .background(MaterialTheme.colorScheme.surface),
        ) {
            itemsIndexed(rows, key = { _, r -> r.id }, contentType = { _, r -> r.depth }) { i, row ->
                val swiping = swipe.rowId == row.id
                // The divider slides with its row (one placeable per item root child: a divider left
                // outside would stay put and cross the slid row above it).
                Column(Modifier.gapSlid(drag.slide, row.id)) {
                    if (i > 0) HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant, thickness = 1.dp)
                    Box {
                        if (swiping) SwipeBackground(swipe, row.status == Status.DONE, Modifier.matchParentSize())
                        TaskRow(
                            row, onToggleCollapsed, actions, onOpen,
                            flash = row.id == flashing,
                            dimmed = lifted != null && row.id in lifted.block,
                            moves = { rowMoves(dropRows, row.id, day) },
                            titleOf = { id -> titles[id] },
                            modifier = if (swiping) Modifier.graphicsLayer { translationX = swipe.dx } else Modifier,
                        )
                    }
                }
            }
            if (omitted > 0) {
                item(key = "omitted") {
                    Text(
                        modifier = Modifier.gapSlid(drag.slide, "omitted").padding(horizontal = 14.dp, vertical = 14.dp),
                        text = pluralStringResource(R.plurals.more_tasks, omitted, omitted),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }
        DragLayer(drag, rows, listState, Modifier.matchParentSize(), belowFinger = monthTargets?.hover != null)
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun TaskRow(
    row: RowUi,
    onToggleCollapsed: (String) -> Unit,
    actions: EditActions,
    onOpen: (String) -> Unit,
    flash: Boolean = false,
    /** The row is part of a lifted block: the drag layer floats its copy, the row itself dims. */
    dimmed: Boolean = false,
    /** The TalkBack moves that apply to the row (computed only when the semantics are read). */
    moves: () -> RowMoves = { RowMoves(null, null, null, false) },
    titleOf: (String) -> String? = { null },
    modifier: Modifier = Modifier,
    /** In Week (android-calendar): the day of the row's section, where its TalkBack moves land. */
    moveDay: LocalDate? = null,
) {
    val colors = MaterialTheme.colorScheme
    // The reveal's flash (option B, the desktop's add highlight): the accent tint fading out once.
    // Compose scales it with the system's animation setting, so reduced motion shows none.
    val tint = remember { Animatable(0f) }
    LaunchedEffect(flash) {
        if (flash) {
            tint.snapTo(FLASH_ALPHA)
            tint.animateTo(0f, tween(FLASH_MS.toInt()))
        }
    }
    val extras = MaterialTheme.extras
    val done = row.status == Status.DONE
    val description = rowDescription(row)
    val editLabel = stringResource(R.string.open_details) // a tap opens the detail (android-details)
    val res = LocalContext.current.resources
    Row(
        modifier = modifier
            .fillMaxWidth()
            // Opaque, so a swipe's layer shows only where the row has slid away.
            .background(colors.surface)
            // One TalkBack item per row: its texts (title, tag, note, cadence, reminder) and this
            // description of what the glyphs show. The chevron stays its own control.
            .semantics(mergeDescendants = true) {
                contentDescription = description
                // TalkBack's alternatives to drag (AC-27), offered only where they apply.
                customActions = moveActions(row, moves(), titleOf, res, actions, moveDay) + statusActions(row, res, actions) + moveToDayAction(row, res, actions, onOpen)
            }
            // A tap opens the task's action sheet (android-editing); a long-press lifts the row
            // for a drag, and opens the sheet when released without moving (the list's gestures).
            .clickable(onClickLabel = editLabel, onClick = { onOpen(row.id) })
            .alpha(if (dimmed || row.context) DIMMED_ALPHA else 1f)
            .background(colors.primary.copy(alpha = tint.value))
            .defaultMinSize(minHeight = 52.dp)
            .padding(start = if (row.depth == 0) 0.dp else 32.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        CheckButton(row) { actions.tapCheck(row.id) }
        if (row.depth == 0) {
            PriorityDot(row.priority)
            Spacer(Modifier.width(12.dp))
        }
        Column(
            modifier = Modifier.weight(1f).padding(vertical = 9.dp),
            verticalArrangement = Arrangement.spacedBy(3.dp),
        ) {
            Text(
                text = row.title,
                fontSize = 16.sp,
                color = if (done) colors.onSurfaceVariant else colors.onSurface,
                textDecoration = if (done) TextDecoration.LineThrough else null,
            )
            val tag = tagOf(row.status)
            if (tag != null || row.statusNote != null || row.cadence != null || row.reminder != null) {
                FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                    if (tag != null) Tag(tag, row.status)
                    row.statusNote?.let {
                        Text(
                            text = it,
                            fontSize = 13.sp,
                            color = colors.onSurfaceVariant,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.align(Alignment.CenterVertically),
                        )
                    }
                    row.cadence?.let {
                        Text(
                            text = "$REPEAT_GLYPH $it",
                            fontSize = 12.5.sp,
                            color = colors.onSurfaceVariant,
                            modifier = Modifier.align(Alignment.CenterVertically),
                        )
                    }
                    row.reminder?.let { Reminder(it) }
                }
            }
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (row.carriedOver) Glyph(Glyphs.Carried, extras.faint)
            if (row.hasNotes) Glyph(Glyphs.Notes, extras.faint)
            if (row.blockedByPrerequisite) {
                Glyph(Glyphs.Blocked, extras.linkBlocked)
            } else if (row.linked) {
                Glyph(Glyphs.Linked, extras.linkLinked)
            }
            if (row.progress != null) {
                Chevron(row.progress) { onToggleCollapsed(row.id) }
            } else {
                Spacer(Modifier.width(6.dp))
            }
        }
    }
}

@Composable
private fun Glyph(icon: ImageVector, tint: Color) {
    Icon(icon, contentDescription = null, tint = tint, modifier = Modifier.size(16.dp))
}

/** The subtask progress and the collapse toggle: one 48 dp target. */
@Composable
private fun Chevron(progress: Progress, onClick: () -> Unit) {
    val label = stringResource(if (progress.expanded) R.string.collapse_subtasks else R.string.expand_subtasks)
    val state = stringResource(if (progress.expanded) R.string.expanded else R.string.collapsed)
    Row(
        modifier = Modifier
            .defaultMinSize(minWidth = 48.dp, minHeight = 48.dp)
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClickLabel = label, role = Role.Button, onClick = onClick)
            .semantics { stateDescription = state }
            .padding(horizontal = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.Center,
    ) {
        Text("${progress.done}/${progress.total}", fontSize = 12.5.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Icon(
            Glyphs.Chevron,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.size(14.dp).rotate(if (progress.expanded) 90f else 0f),
        )
    }
}

/** The TalkBack moves of [row]: Move up/down (DropTask), Make subtask of the row above (NestTask), Move out of its parent (UnnestTask). */
private fun moveActions(row: RowUi, moves: RowMoves, titleOf: (String) -> String?, res: Resources, actions: EditActions, day: LocalDate?): List<CustomAccessibilityAction> =
    buildList {
        // In Week the moves land in the row's own section's day, not the shown day's.
        val drop = { d: Drop -> if (day != null) actions.dropIn(row.id, day, d) else actions.drop(row.id, d) }
        moves.up?.let { d -> add(CustomAccessibilityAction(res.getString(R.string.move_up)) { drop(d); true }) }
        moves.down?.let { d -> add(CustomAccessibilityAction(res.getString(R.string.move_down)) { drop(d); true }) }
        moves.nestUnder?.let { p ->
            add(CustomAccessibilityAction(res.getString(R.string.make_subtask_of, titleOf(p).orEmpty())) {
                if (day != null) actions.nestIn(row.id, p, day) else actions.nest(row.id, p)
                true
            })
        }
        if (moves.unnest) {
            val parent = row.parentId?.let(titleOf).orEmpty()
            add(CustomAccessibilityAction(res.getString(R.string.move_out_of, parent)) {
                if (day != null) actions.unnestIn(row.id, day) else actions.unnest(row.id)
                true
            })
        }
    }

/** The TalkBack alternatives to the row swipes: Mark done / Mark not done, and Delete (AC-27). */
private fun statusActions(row: RowUi, res: Resources, actions: EditActions): List<CustomAccessibilityAction> = listOf(
    CustomAccessibilityAction(res.getString(if (row.status == Status.DONE) R.string.mark_not_done else R.string.mark_done)) { actions.toggleDone(row.id); true },
    CustomAccessibilityAction(res.getString(R.string.delete_task)) { actions.delete(row.id); true },
)

/**
 * TalkBack's "Move to day…" (android-calendar AC-22) on an open row: the sheet, on its month grid.
 * None on a completed row (it never changes day).
 */
private fun moveToDayAction(row: RowUi, res: Resources, actions: EditActions, onOpen: (String) -> Unit): List<CustomAccessibilityAction> =
    if (row.status == Status.DONE) {
        emptyList()
    } else {
        listOf(
            CustomAccessibilityAction(res.getString(R.string.move_to_day)) {
                onOpen(row.id)
                actions.pickerMonth(YearMonth.from(row.day ?: LocalDate.now()))
                true
            },
        )
    }

/** The status check as a 48 dp control: a tap cycles the status (start, complete, reopen). */
@Composable
private fun CheckButton(row: RowUi, onClick: () -> Unit) {
    val name = stringResource(statusName(row.status))
    val label = stringResource(
        when (row.status) {
            Status.DOING -> R.string.check_complete
            Status.DONE -> R.string.check_reopen
            else -> R.string.check_start
        },
    )
    Box(
        modifier = Modifier
            .size(48.dp)
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClickLabel = label, role = Role.Checkbox, onClick = onClick)
            .semantics { stateDescription = name }
            .testTag(TodayTags.check(row.id)),
        contentAlignment = Alignment.Center,
    ) {
        StatusCheck(row.status)
    }
}

@Composable
internal fun StatusCheck(status: Status) {
    val colors = MaterialTheme.colorScheme
    val extras = MaterialTheme.extras
    val shape = RoundedCornerShape(6.dp)
    val box = Modifier.size(20.dp)
    when (status) {
        Status.DONE -> Box(box.clip(shape).background(extras.doneCheck), contentAlignment = Alignment.Center) {
            Icon(Glyphs.Tick, null, tint = colors.surface, modifier = Modifier.size(14.dp))
        }
        Status.DOING -> Box(box.border(2.dp, colors.primary, shape), contentAlignment = Alignment.Center) {
            Box(Modifier.size(8.dp).clip(RoundedCornerShape(2.dp)).background(colors.primary))
        }
        Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP -> Box(
            box.border(1.5.dp, colors.onSurfaceVariant.copy(alpha = 0.7f), shape),
            contentAlignment = Alignment.Center,
        ) {
            val icon = when (status) {
                Status.FEEDBACK -> Glyphs.Feedback
                Status.REVIEW -> Glyphs.Review
                else -> Glyphs.FollowUp
            }
            Icon(icon, null, tint = colors.onSurfaceVariant, modifier = Modifier.size(13.dp))
        }
        Status.BLOCKED -> Box(box, contentAlignment = Alignment.Center) {
            Icon(Glyphs.Blocked, null, tint = extras.linkBlocked, modifier = Modifier.size(20.dp))
        }
        Status.TODO -> Box(box.border(1.5.dp, extras.faint, shape))
    }
}

@Composable
internal fun PriorityDot(priority: Priority, size: Dp = 9.dp) {
    val extras = MaterialTheme.extras
    val dot = Modifier.size(size)
    when (priority) {
        Priority.NONE -> Box(dot.border(1.5.dp, extras.faint.copy(alpha = 0.55f), CircleShape))
        Priority.LOW -> Box(dot.clip(CircleShape).background(extras.priorityLow))
        Priority.MEDIUM -> Box(dot.clip(CircleShape).background(extras.priorityMedium))
        Priority.HIGH -> Box(dot.clip(CircleShape).background(extras.priorityHigh))
    }
}

@Composable
private fun Tag(text: String, status: Status) {
    val colors = MaterialTheme.colorScheme
    val extras = MaterialTheme.extras
    val (fg, bg) = when (status) {
        Status.DOING -> colors.primary to colors.primary.copy(alpha = 0.12f)
        Status.BLOCKED -> extras.linkBlocked to extras.linkBlocked.copy(alpha = 0.11f)
        else -> colors.onSurfaceVariant to extras.chip
    }
    Text(
        text = text,
        fontSize = 12.sp,
        fontWeight = FontWeight.Medium,
        color = fg,
        modifier = Modifier.clip(CircleShape).background(bg).padding(horizontal = 7.dp, vertical = 2.dp),
    )
}

@Composable
private fun Reminder(reminder: ReminderUi) {
    val colors = MaterialTheme.colorScheme
    val fg = if (reminder.soon) colors.primary else colors.onSurfaceVariant
    val bg = if (reminder.soon) colors.primary.copy(alpha = 0.12f) else MaterialTheme.extras.chip
    Row(
        modifier = Modifier.clip(CircleShape).background(bg).padding(horizontal = 7.dp, vertical = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Icon(Glyphs.Bell, null, tint = fg, modifier = Modifier.size(13.dp))
        Text(reminder.label, fontSize = 12.5.sp, fontWeight = FontWeight.Medium, color = fg)
    }
}

/** The status's name, as TalkBack reads the check. */
internal fun statusName(status: Status): Int = when (status) {
    Status.TODO -> R.string.status_todo
    Status.DOING -> R.string.status_doing
    Status.FEEDBACK -> R.string.status_feedback
    Status.REVIEW -> R.string.status_review
    Status.FOLLOW_UP -> R.string.status_followup
    Status.BLOCKED -> R.string.status_blocked
    Status.DONE -> R.string.status_done
}

/** The priority's name, as TalkBack reads the dot. */
internal fun priorityDescription(priority: Priority): Int = when (priority) {
    Priority.NONE -> R.string.priority_none
    Priority.LOW -> R.string.priority_low
    Priority.MEDIUM -> R.string.priority_medium
    Priority.HIGH -> R.string.priority_high
}

/** The status tag shown on the row; none for To do and Done. */
@Composable
private fun tagOf(status: Status): String? = when (status) {
    Status.DOING -> stringResource(R.string.tag_doing)
    Status.FEEDBACK -> stringResource(R.string.tag_feedback)
    Status.REVIEW -> stringResource(R.string.tag_review)
    Status.FOLLOW_UP -> stringResource(R.string.tag_followup)
    Status.BLOCKED -> stringResource(R.string.tag_blocked)
    else -> null
}

/**
 * What TalkBack says of a row: its title, status (and status note), priority, carried over, blocked
 * or linked, subtask progress, cadence, notes and reminder (spec: Accessibility). It is the row's
 * whole spoken text: TalkBack reads a node's description instead of its children's texts.
 */
@Composable
private fun rowDescription(row: RowUi): String {
    val parts = mutableListOf(row.title, stringResource(statusName(row.status)))
    row.statusNote?.let { parts += it }
    if (row.depth == 0) {
        parts += stringResource(priorityDescription(row.priority))
    }
    if (row.carriedOver) parts += stringResource(R.string.carried_over)
    if (row.blockedByPrerequisite) parts += stringResource(R.string.link_blocked)
    if (row.linked) parts += stringResource(R.string.link_linked)
    row.progress?.let { parts += pluralStringResource(R.plurals.subtasks_done, it.total, it.done, it.total) }
    row.cadence?.let { parts += stringResource(R.string.repeats, it) }
    if (row.hasNotes) parts += stringResource(R.string.has_notes)
    row.reminder?.let { parts += stringResource(R.string.reminder_at, it.label) }
    return parts.joinToString(", ")
}

/** How long a chosen search result waits for its day's rows before scrolling anyway. */
private const val CHOSEN_WAIT_MS = 3_000L

/** How long the reveal's flash lasts. */
private const val FLASH_MS = 1_200L

/** The list card's side margin (Desk list): the list's viewport starts this far into the gesture area. */
internal val LIST_INSET = 12.dp

/** How close to the list's top or bottom edge a dragged row scrolls it, and its fastest scroll per frame. */
internal val AUTOSCROLL_EDGE = 48.dp
internal val AUTOSCROLL_MAX = 14.dp

/** How far below the month grid the probe still reads a cell. */
internal val GRID_SLACK = 24.dp

/** A day change slides the list this far (dp) and back (option A). */
private const val SLIDE_DP = 48

/** How long the day change's slide lasts. */
private const val SLIDE_MS = 220

/** The flash's starting accent alpha (the desktop's 18 % highlight). */
private const val FLASH_ALPHA = 0.18f

/** No detail (screens and tests without one). */
private val NO_DETAIL: StateFlow<DetailUi?> = MutableStateFlow(null)

/** No detail open. */
private val NOT_OPEN: StateFlow<Boolean> = MutableStateFlow(false)

/** No link candidates. */
private val NO_CANDIDATES: StateFlow<List<LinkCandidateUi>> = MutableStateFlow(emptyList())

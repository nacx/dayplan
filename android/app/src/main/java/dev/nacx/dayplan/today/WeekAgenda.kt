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

import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.material3.LocalTextStyle
import androidx.compose.foundation.border
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.Alignment
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.geometry.Offset
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras
import kotlinx.coroutines.flow.first
import java.time.LocalDate
import java.time.format.TextStyle as DateStyle

// The week agenda (android-calendar, option B): a card per day, its heading above it ("Tuesday
// 22 Dec · Today · 8 open"), the day's rows as Day shows them, and a faint "+ Add to Thu" row that
// turns into an inline New task line for that day. An empty day is that row alone (also its drop
// area). Rows are TaskRow with Day's gestures.

/** The kind of a week agenda item, by its key's prefix. */
internal enum class WeekItem(val prefix: String) { HEADING("h:"), ROW("r:"), ADD("a:") }

/** A row item's key: unique across the week (a carried task shows under its own day and today). */
internal fun weekRowKey(day: LocalDate, id: String) = "r:$day/$id"

/** The task ID of a row item's [key], null for other items. */
internal fun weekRowId(key: Any?): String? = (key as? String)?.takeIf { it.startsWith("r:") }?.substringAfter('/')

/** The day of an item's [key]. */
internal fun weekItemDay(key: Any?): LocalDate? = (key as? String)?.drop(2)?.substringBefore('/')?.let { runCatching { LocalDate.parse(it) }.getOrNull() }

/** The agenda's item keys in order: each day's heading, its rows, then its add row. */
fun weekKeys(sections: List<DaySection>): List<String> = sections.flatMap { s ->
    listOf("h:${s.day}") + s.rows.map { weekRowKey(s.day, it.id) } + "a:${s.day}"
}

@Composable
internal fun WeekAgenda(
    sections: List<DaySection>,
    shownDay: LocalDate,
    listState: LazyListState,
    onToggleCollapsed: (String) -> Unit,
    actions: EditActions,
    onOpen: (String) -> Unit,
    flashing: String? = null,
    modifier: Modifier = Modifier,
    /** The section the flash is in (a chosen search result's day, mobile-search); null: today's. */
    flashDay: LocalDate? = null,
    /** The open month grid's cells (android-calendar): a row dropped on one moves to that day. */
    monthTargets: MonthTargets? = null,
    /** Where the drag would land, for the header's pinned label (android-polish). */
    landing: LandingState? = null,
) {
    // Opening the week, or stepping to another one, starts at the shown day's section (AC-1, AC-3).
    val first = sections.firstOrNull()?.day
    val current by rememberUpdatedState(sections)
    LaunchedEffect(first, shownDay) {
        val i = weekKeys(current).indexOf("h:$shownDay")
        if (i < 0) return@LaunchedEffect
        // Once the week's items are laid out (the list may still hold another view's).
        snapshotFlow { listState.layoutInfo.visibleItemsInfo.firstOrNull()?.key }.first { (it as? String)?.startsWith("h:") == true || (it as? String)?.startsWith("r:") == true || (it as? String)?.startsWith("a:") == true }
        listState.scrollToItem(i)
    }
    val haptics = LocalHapticFeedback.current
    val density = LocalDensity.current
    val currentActions by rememberUpdatedState(actions)
    val currentOpen by rememberUpdatedState(onOpen)
    val currentSections by rememberUpdatedState(sections)
    val currentTargets by rememberUpdatedState(monthTargets)
    val currentLanding by rememberUpdatedState(landing)
    // Where the gesture area is on screen (read only by the callbacks, so not snapshot state).
    val originBox = remember { arrayOf(Offset.Zero) }
    val swipe = remember { SwipeState() }
    val scope = rememberCoroutineScope()
    // The drag (gestures option B, across days, android-calendar): a long-press lifts a row from its
    // day's section; a drop between rows of any day lands there, a drop on a heading or an add row
    // at the end of that day. Released without moving, it opens the sheet as on Day.
    val drag = remember(listState) { DragState(listState) }
    drag.inset = with(density) { LIST_INSET.toPx() }
    drag.readGap = with(density) { READ_GAP.toPx() }
    drag.gapPx = with(density) { GAP_HEIGHT.toPx() }
    drag.thumbClear = with(density) { GAP_THUMB_CLEAR.toPx() }
    val gridSlack = with(density) { GRID_SLACK.toPx() }
    /** Publishes the drag's landing for the header (an equal value doesn't recompose it). */
    fun publishLanding() {
        val l = drag.lifted ?: return
        val from = drag.liftedDay ?: return
        val t = drag.target
        val rows = currentSections.flatMap { it.rows }
        currentLanding?.target = landingTarget(
            t?.first, t?.second, drag.targetDay, from, drag.endOfDay, currentTargets?.hover,
            rows.firstOrNull { it.id == l.taskId }?.title.orEmpty(),
        ) { id -> rows.firstOrNull { it.id == (weekRowId(id) ?: id) }?.title }
    }
    /** Whether the lifted task is completed: it never changes day, so other days offer no target. */
    fun liftedDone(): Boolean {
        val l = drag.lifted ?: return false
        return currentSections.firstOrNull { it.day == drag.liftedDay }?.rows?.firstOrNull { it.id == l.taskId }?.status == Status.DONE
    }
    /**
     * Over a month cell (read at the probe, android-polish): the end of that day (none on the shown
     * day's cell, nor for a completed task); the list shows no target meanwhile. Called after every
     * agenda reading (moves and autoscroll steps), so only one indicator ever shows.
     */
    fun readCell() {
        val cell = currentTargets?.cellAbove(originBox[0] + drag.probe, gridSlack)?.takeIf { it != shownDay && !liftedDone() }
        currentTargets?.hover = cell
        if (cell != null) drag.clearTarget()
    }
    val callbacks = remember(listState) {
        ListGestureCallbacks(
            rowAt = { at ->
                listState.layoutInfo.visibleItemsInfo.firstOrNull { at.y >= it.offset && at.y < it.offset + it.size }
                    ?.key?.let { k -> (k as? String)?.takeIf { weekRowId(it) != null } }
            },
            onLift = { key, at ->
                val id = weekRowId(key) ?: return@ListGestureCallbacks
                val day = weekItemDay(key) ?: return@ListGestureCallbacks
                val rows = currentSections.firstOrNull { it.day == day }?.rows ?: return@ListGestureCallbacks
                HapticTrace.perform(haptics, HapticFeedbackType.LongPress)
                drag.lift(id, at, rows, key = key, day = day)
                currentLanding?.dragging = true
                currentLanding?.target = null
            },
            onDrag = { at ->
                drag.moveInWeek(at, currentSections, liftedDone())
                readCell()
                publishLanding()
            },
            onRelease = { moved, cancelled ->
                val id = drag.lifted?.taskId
                val day = drag.targetDay
                val point = drag.release()
                currentLanding?.dragging = false
                currentLanding?.target = null
                val cell = currentTargets?.hover
                currentTargets?.hover = null
                when {
                    id == null || cancelled -> Unit
                    !moved -> currentOpen(id)
                    cell != null -> {
                        EditTiming.released()
                        currentActions.moveToDay(id, cell)
                    }
                    point != null && day != null -> {
                        EditTiming.released()
                        currentActions.dropIn(id, day, point)
                    }
                }
            },
            onSwipe = { key, dx -> swipe.follow(key, dx, listState.layoutInfo.viewportSize.width.toFloat(), haptics) },
            onSwipeEnd = { key, dx, cancelled ->
                val id = weekRowId(key)
                swipe.finish(scope, dx, cancelled || id == null) { right ->
                    if (id != null) if (right) currentActions.toggleDone(id) else currentActions.delete(id)
                }
            },
        )
    }
    // AC-24's in-app timing: a release's result is composed once the sections change (tests only).
    val seen = remember { arrayOfNulls<List<DaySection>>(1) }
    SideEffect {
        if (seen[0] !== sections) {
            seen[0] = sections
            EditTiming.composed()
        }
    }
    // The landing gap's slide (android-ui-tweaks D-C): each new gap slides the rows from where they are.
    LaunchedEffect(drag) { drag.slide.follow() }
    val lifted = drag.lifted
    // Autoscroll while the finger is near the list's top or bottom edge: any day of the week can be reached.
    LaunchedEffect(lifted?.taskId) {
        if (lifted == null) return@LaunchedEffect
        val edge = with(density) { AUTOSCROLL_EDGE.toPx() }
        val max = with(density) { AUTOSCROLL_MAX.toPx() }
        drag.autoscroll(listState, edge, max) {
            drag.lifted?.let { drag.retargetWeek(it, currentSections, liftedDone()) }
            readCell()
            publishLanding()
        }
    }
    var adding by rememberSaveable { mutableStateOf<String?>(null) } // the day whose add line is open
    val locale = LocalConfiguration.current.locales[0]
    BoxWithConstraints(modifier.fillMaxSize().onGloballyPositioned { originBox[0] = it.positionInRoot() }.listGestures(enabled = true) { callbacks }) {
        // Room below Sunday, so any day's section can come to the top (AC-3).
        val tail = maxHeight * 0.75f
        LazyColumn(
            state = listState,
            contentPadding = PaddingValues(bottom = tail),
            modifier = Modifier.testTag(TodayTags.LIST).padding(horizontal = LIST_INSET),
        ) {
            for (s in sections) {
                item(key = "h:${s.day}", contentType = WeekItem.HEADING) {
                    Box(Modifier.gapSlid(drag.slide, "h:${s.day}")) { DayHeading(s, locale, drop = drag.endOfDay && drag.targetDay == s.day) }
                }
                s.rows.forEachIndexed { i, row ->
                    item(key = weekRowKey(s.day, row.id), contentType = row.depth) {
                        val swiping = swipe.rowId == weekRowKey(s.day, row.id)
                        Box(Modifier.gapSlid(drag.slide, weekRowKey(s.day, row.id)).cardPart(top = i == 0, bottom = false)) {
                            if (i > 0) HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant, thickness = 1.dp)
                            Box(Modifier.padding(top = if (i > 0) 1.dp else 0.dp)) {
                                if (swiping) SwipeBackground(swipe, row.status == Status.DONE, Modifier.matchParentSize())
                                TaskRow(
                                    row, onToggleCollapsed, actions, onOpen,
                                    flash = row.id == flashing && (if (flashDay != null) s.day == flashDay else s.today),
                                    dimmed = lifted != null && row.id in lifted.block && drag.liftedDay == s.day,
                                    // TalkBack's moves within the row's own day (as on Day).
                                    moves = { rowMoves(s.rows.map { it.dropRow(s.day) }, row.id, s.day) },
                                    titleOf = { id -> s.rows.firstOrNull { it.id == id }?.title },
                                    moveDay = s.day,
                                    modifier = if (swiping) Modifier.graphicsLayer { translationX = swipe.dx } else Modifier,
                                )
                            }
                        }
                    }
                }
                item(key = "a:${s.day}", contentType = WeekItem.ADD) {
                    Column(Modifier.gapSlid(drag.slide, "a:${s.day}")) {
                    // A day the filters leave empty (unified-filters AC-19).
                    if (s.filtered && s.rows.isEmpty()) {
                        Text(
                            text = stringResource(R.string.no_matching),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                        )
                    }
                    AddRow(
                        day = s.day,
                        short = s.day.dayOfWeek.getDisplayName(DateStyle.SHORT, locale),
                        first = s.rows.isEmpty(),
                        open = adding == s.day.toString(),
                        onOpen = { adding = s.day.toString() },
                        onClose = { if (adding == s.day.toString()) adding = null },
                        onAdd = { title -> currentActions.addTo(title, s.day) },
                    )
                    }
                }
            }
        }
        val liftedRows = sections.firstOrNull { it.day == drag.liftedDay }?.rows.orEmpty()
        DragLayer(
            drag, liftedRows, listState, Modifier.matchParentSize(),
            belowFinger = monthTargets?.hover != null,
            titleOf = { key -> weekRowId(key)?.let { id -> sections.firstNotNullOfOrNull { sec -> sec.rows.firstOrNull { it.id == id }?.title } } },
        )
    }
}

/** A part of a day's card: the surface, rounded at the card's [top] and [bottom]. */
private fun Modifier.cardPart(top: Boolean, bottom: Boolean): Modifier = composed {
    val r = 14.dp
    clip(RoundedCornerShape(topStart = if (top) r else 0.dp, topEnd = if (top) r else 0.dp, bottomStart = if (bottom) r else 0.dp, bottomEnd = if (bottom) r else 0.dp))
        .background(MaterialTheme.colorScheme.surface)
}

/** A day's heading, above its card: weekday and date, a Today chip, and its unfinished count. */
@Composable
private fun DayHeading(s: DaySection, locale: java.util.Locale, drop: Boolean = false) {
    val today = stringResource(R.string.cell_today)
    val open = stringResource(R.string.section_open, s.open)
    val spoken = listOfNotNull(s.label, today.takeIf { s.today }, open.takeIf { s.open > 0 }).joinToString(", ")
    val accent = MaterialTheme.colorScheme.primary
    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .padding(top = 10.dp)
            // A drag landing at the end of this day (android-polish): the heading is the indicator.
            .then(
                if (drop) {
                    Modifier
                        .background(accent.copy(alpha = 0.14f), RoundedCornerShape(8.dp))
                        .border(1.5.dp, accent.copy(alpha = 0.55f), RoundedCornerShape(8.dp))
                        .testTag(TodayTags.DROP_HEAD)
                } else {
                    Modifier
                },
            )
            .padding(start = 6.dp, end = 6.dp, top = 8.dp, bottom = 8.dp)
            .semantics(mergeDescendants = true) {
                heading()
                contentDescription = spoken
            },
    ) {
        val muted = MaterialTheme.colorScheme.onSurfaceVariant
        // One text, the weekday set apart from the date: "Tuesday 22 Dec".
        val weekday = s.day.dayOfWeek.getDisplayName(DateStyle.FULL, locale)
        val strong = if (s.today) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onBackground
        Text(
            buildAnnotatedString {
                withStyle(SpanStyle(fontWeight = FontWeight.Medium, color = strong)) { append(weekday) }
                withStyle(SpanStyle(color = muted)) { append(" ${s.day.dayOfMonth} ${s.day.month.getDisplayName(DateStyle.SHORT, locale)}") }
            },
            fontSize = 15.sp,
        )
        if (s.today) {
            Spacer(Modifier.width(8.dp))
            // The Today pill (android-ui-tweaks T-11): fully rounded, with its own line height so it
            // never makes today's heading taller than another day's.
            Text(
                stringResource(R.string.today),
                fontSize = 11.sp,
                fontWeight = FontWeight.Medium,
                lineHeight = 14.sp,
                style = LocalTextStyle.current.copy(lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.Both)),
                color = MaterialTheme.colorScheme.onPrimary,
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(MaterialTheme.extras.pillFill)
                    .testTag(TodayTags.WEEK_TODAY_BADGE)
                    .padding(horizontal = 7.dp, vertical = 3.dp),
            )
        }
        Spacer(Modifier.weight(1f))
        if (s.open > 0) Text(open, fontSize = 13.sp, color = muted)
    }
}

/**
 * The end of a day's card: "+ Add to Thu", which turns into an inline New task line for [day];
 * Done adds and keeps the line open for the next task, and an empty line losing the focus closes.
 */
@Composable
private fun AddRow(
    day: LocalDate,
    short: String,
    first: Boolean,
    open: Boolean,
    onOpen: () -> Unit,
    onClose: () -> Unit,
    onAdd: (String) -> Boolean,
) {
    val label = stringResource(R.string.add_to_day, short)
    var text by rememberSaveable(day) { mutableStateOf("") }
    Box(Modifier.cardPart(top = first, bottom = true)) {
        if (!first) HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant, thickness = 1.dp)
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .fillMaxWidth()
                .defaultMinSize(minHeight = 48.dp)
                .padding(start = 14.dp)
                .testTag("add-$day"),
        ) {
            Icon(Glyphs.Plus, null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(12.dp))
            if (!open) {
                // The label is the control: it fills the rest of the row.
                Text(
                    label,
                    fontSize = 15.sp,
                    color = MaterialTheme.extras.faint,
                    modifier = Modifier
                        .weight(1f)
                        .clickable(role = Role.Button, onClick = onOpen)
                        .defaultMinSize(minHeight = 48.dp)
                        .wrapContentHeight(Alignment.CenterVertically),
                )
            } else {
                val focus = remember { FocusRequester() }
                LaunchedEffect(Unit) { focus.requestFocus() }
                var focused by remember { mutableStateOf(false) }
                BasicTextField(
                    value = text,
                    onValueChange = { text = singleLine(it).take(MAX_TITLE) },
                    singleLine = true,
                    textStyle = TextStyle(fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface),
                    cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                    keyboardActions = KeyboardActions(onDone = { if (onAdd(text)) text = "" }),
                    decorationBox = { inner ->
                        Box(contentAlignment = Alignment.CenterStart) {
                            if (text.isEmpty()) Text(label, fontSize = 15.sp, color = MaterialTheme.extras.faint)
                            inner()
                        }
                    },
                    modifier = Modifier
                        .weight(1f)
                        .padding(vertical = 12.dp)
                        .padding(end = 12.dp)
                        .focusRequester(focus)
                        .onFocusChanged { f ->
                            if (focused && !f.isFocused && text.isBlank()) onClose()
                            focused = f.isFocused
                        }
                        .semantics { contentDescription = label },
                )
            }
        }
    }
}

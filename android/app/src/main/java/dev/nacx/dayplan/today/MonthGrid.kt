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

import android.animation.ValueAnimator
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.format.TextStyle
import kotlin.math.abs

// The month grid (android-calendar, option B): Monday-first whole weeks, weekday initials, the
// month's name; each cell has its day number, 1–3 accent dots for the day's unfinished tasks
// (1, 2–3, 4+), today in accent, the shown day ringed, the neighbouring months' days faint. A
// horizontal swipe pages one month per gesture. Used unfolded under the header and in the
// "Move to day…" sheet.

/**
 * Where the header grid's cells are on screen, for drops of list rows onto a day (android-calendar
 * AC-17): bounds in root coordinates, and the cell under a dragged row ([hover]).
 */
class MonthTargets {
    /** Read only by the drag's callbacks, so a plain map: layout writes it without invalidating anything. */
    val cells = java.util.concurrent.ConcurrentHashMap<LocalDate, Rect>()
    var hover by mutableStateOf<LocalDate?>(null)

    /** The days of the grid shown now: bounds of any other day (a month paged away) are stale. */
    @Volatile var shown: Set<LocalDate> = emptySet()
        private set

    /** The grid now shows [days]: forget every other day's bounds (round 1 PRAC-2). */
    fun show(days: Set<LocalDate>) {
        shown = days
        cells.keys.retainAll(days)
    }

    /** The grid's bounds in root coordinates (android-polish): read only by drags, so a plain field. */
    @Volatile var gridBounds: Rect? = null

    /**
     * The shown day under the drag's probe at [root] (root coordinates), android-polish: only while
     * [root] is inside [gridBounds] or at most [slack] px below it (that slack reaches into the list's
     * top). The cell whose bottom is the nearest at or above [root].y, in the column at [root].x. Null
     * elsewhere; a non-null result clears the list's target, so a cell and a line never show together.
     */
    fun cellAbove(root: Offset, slack: Float): LocalDate? {
        val grid = gridBounds ?: return null
        if (root.x < grid.left || root.x >= grid.right || root.y < grid.top || root.y > grid.bottom + slack) return null
        return cells.entries
            .filter { (day, r) -> day in shown && r.bottom <= root.y && root.x >= r.left && root.x < r.right }
            .maxByOrNull { it.value.bottom }
            ?.key
    }
}

/** The dots of a day with [open] unfinished tasks: 0, then 1, 2 for 2–3, 3 for 4 or more. */
fun dots(open: Int): Int = when {
    open <= 0 -> 0
    open == 1 -> 1
    open <= 3 -> 2
    else -> 3
}

/**
 * A month grid: [ui]'s cells; [onPick] for a tapped day, [onPage] for a swipe (one month per
 * gesture, ±1). With [arrows], ‹ › beside the title page it too (the sheet's grid; the header's
 * ‹ › page the header's). [targets] (the header grid) records the cells' bounds for drops.
 */
@Composable
fun MonthGrid(
    ui: MonthUi,
    onPick: (LocalDate) -> Unit,
    onPage: (Int) -> Unit,
    modifier: Modifier = Modifier,
    arrows: Boolean = false,
    targets: MonthTargets? = null,
) {
    val locale = LocalConfiguration.current.locales[0]
    val page by rememberUpdatedState(onPage)
    // Drops land only on this month's cells, whatever bounds a paged-away month left behind.
    if (targets != null) {
        val days = remember(ui.month) { ui.cells.map { it.day }.toSet() }
        SideEffect { if (targets.shown != days) targets.show(days) }
    }
    val threshold = with(LocalDensity.current) { 56.dp.toPx() }
    var drag by remember { mutableFloatStateOf(0f) }
    val slide = remember { monthSlide(ValueAnimator.areAnimatorsEnabled()) }
    Column(
        modifier
            .fillMaxWidth()
            .padding(horizontal = 12.dp)
            .clip(RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surface)
            .padding(horizontal = 8.dp, vertical = 8.dp)
            // One month per swipe, whatever its length or speed.
            .pointerInput(Unit) {
                detectHorizontalDragGestures(
                    onDragEnd = {
                        val d = drag
                        drag = 0f
                        if (abs(d) > threshold) page(if (d < 0) 1 else -1)
                    },
                    onDragCancel = { drag = 0f },
                ) { change, amount ->
                    change.consume()
                    drag += amount
                }
            }
            .then(if (targets != null) Modifier.onGloballyPositioned { targets.gridBounds = it.boundsInRoot() } else Modifier)
            .testTag("month-grid"),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth().height(40.dp)) {
            if (arrows) PageButton(Glyphs.Back, stringResource(R.string.previous_month)) { onPage(-1) }
            AnimatedContent(ui, transitionSpec = slide, contentKey = { it.month }, label = "month-title", modifier = Modifier.weight(1f)) { shown ->
                Text(
                    shown.label,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.Medium,
                    color = MaterialTheme.colorScheme.onSurface,
                    textAlign = if (arrows) TextAlign.Center else TextAlign.Start,
                    // TalkBack hears the month when it pages (AC-22).
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 6.dp).semantics { liveRegion = LiveRegionMode.Polite },
                )
            }
            if (arrows) PageButton(Glyphs.Forward, stringResource(R.string.next_month)) { onPage(1) }
        }
        Row(Modifier.fillMaxWidth()) {
            for (d in DayOfWeek.entries) {
                Text(
                    d.getDisplayName(TextStyle.NARROW, locale),
                    fontSize = 12.sp,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.weight(1f).padding(vertical = 4.dp),
                )
            }
        }
        AnimatedContent(ui, transitionSpec = slide, contentKey = { it.month }, label = "month-cells") { shown ->
            Column(Modifier.fillMaxWidth()) {
                for (week in shown.cells.chunked(7)) {
                    Row(Modifier.fillMaxWidth()) {
                        for (c in week) Cell(c, locale, targets, onPick, Modifier.weight(1f))
                    }
                }
            }
        }
    }
}

/**
 * The month's title and cells slide in from the side it was paged towards (the next month from the
 * right), the old month sliding out the other way, so a page reads as movement. A change within the
 * same month (a dot, the ringed day) doesn't slide; with "Remove animations" on it swaps at once.
 */
private fun monthSlide(motion: Boolean): AnimatedContentTransitionScope<MonthUi>.() -> ContentTransform = {
    val from = initialState.month
    val to = targetState.month
    if (!motion || from == to) {
        EnterTransition.None togetherWith ExitTransition.None
    } else {
        val dir = if (to > from) 1 else -1
        val spec = tween<androidx.compose.ui.unit.IntOffset>(MONTH_SLIDE_MS)
        (slideInHorizontally(spec) { dir * it } + fadeIn(tween(MONTH_SLIDE_MS))) togetherWith
            (slideOutHorizontally(spec) { -dir * it } + fadeOut(tween(MONTH_SLIDE_MS)))
    }
}

private const val MONTH_SLIDE_MS = 240

/** One day of the grid: a 48 dp tap target with the number, the dots and its description. */
@Composable
private fun Cell(c: MonthCell, locale: java.util.Locale, targets: MonthTargets?, onPick: (LocalDate) -> Unit, modifier: Modifier) {
    val accent = MaterialTheme.colorScheme.primary
    val hovered = targets?.hover == c.day
    val spoken = listOfNotNull(
        longDay(c.day, locale),
        if (c.open > 0) pluralStringResource(R.plurals.unfinished_tasks, c.open, c.open) else null,
        stringResource(R.string.cell_today).takeIf { c.today },
        stringResource(R.string.cell_selected).takeIf { c.selected },
    ).joinToString(", ")
    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
        modifier = modifier
            .height(48.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(if (hovered) accent.copy(alpha = 0.16f) else androidx.compose.ui.graphics.Color.Transparent)
            .clickable(role = Role.Button) { onPick(c.day) }
            .semantics(mergeDescendants = true) { contentDescription = spoken }
            .then(if (targets != null) Modifier.onGloballyPositioned { targets.cells[c.day] = it.boundsInRoot() } else Modifier),
    ) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .size(30.dp)
                .then(if (c.selected) Modifier.border(1.5.dp, accent, CircleShape) else Modifier),
        ) {
            Text(
                "${c.day.dayOfMonth}",
                fontSize = 14.sp,
                fontWeight = if (c.today) FontWeight.SemiBold else FontWeight.Normal,
                color = when {
                    c.today -> accent
                    !c.inMonth -> MaterialTheme.colorScheme.outline
                    else -> MaterialTheme.colorScheme.onSurface
                },
            )
        }
        Row(horizontalArrangement = Arrangement.spacedBy(2.dp), modifier = Modifier.height(6.dp)) {
            repeat(dots(c.open)) { Box(Modifier.size(4.dp).background(if (c.inMonth) accent else accent.copy(alpha = 0.5f), CircleShape)) }
        }
    }
}

/** A 48 dp ‹ or › of the sheet's grid. */
@Composable
private fun PageButton(glyph: androidx.compose.ui.graphics.vector.ImageVector, label: String, onClick: () -> Unit) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier.size(48.dp).clip(CircleShape).clickable(role = Role.Button, onClickLabel = label, onClick = onClick).semantics { contentDescription = label },
    ) {
        Icon(glyph, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
    }
}

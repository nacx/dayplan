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

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import androidx.compose.runtime.remember
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.unit.Constraints
import java.time.LocalDate
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import kotlinx.coroutines.flow.first
import kotlin.math.roundToInt
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.foundation.layout.widthIn
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.Animatable
import android.animation.ValueAnimator

/** A lifted block: task [taskId] with its shown subtasks ([block]), grabbed [grabDy] px below its top. */
data class Lifted(val taskId: String, val block: Set<String>, val grabDy: Float)

/**
 * A drag over the still list (design option B): what is lifted, where the finger is, and the drop
 * point it reads to. The list reads only [lifted] (to dim the source rows); the finger and the
 * target are read by the drag layer alone, so a move recomposes only the overlay.
 */
@Stable
class DragState(private val listState: LazyListState) {
    var lifted by mutableStateOf<Lifted?>(null)
        private set
    var finger by mutableStateOf(Offset.Zero)
        private set
    var target by mutableStateOf<Pair<Drop, DropLine>?>(null)
        private set

    /** The item the landing gap opens under (null: before the first shown item); meaningless while [target] is null. */
    var gapAfter by mutableStateOf<Any?>(null)
        private set

    /** Where the drawn gap's top is (px in the list), or null with no target. */
    var gapTop by mutableStateOf<Int?>(null)
        private set

    /** The gap's slide; the rows read slide.shiftOf(key) inside graphicsLayer only. */
    internal val slide = GapSlide()

    /** One gap's height (px), set by the list like [inset]. */
    var gapPx: Float
        get() = slide.gapPx
        set(v) {
            slide.gapPx = v
        }

    /** How far the drawn gap's bottom stays above the finger (GAP_THUMB_CLEAR, px), set by the list like [inset]. */
    var thumbClear = 0f

    /** The shown items as the last reading saw them, for [gapTopOf]. */
    private var gapItems: List<GapItem> = emptyList()

    /** Where the drawn gap's top is for [line] (px in the list) over the last reading's items, for the fits guard. */
    fun gapTopOf(line: DropLine): Int? = gapSpot(gapItems, lifted?.block.orEmpty().toSet<Any>(), line.rowId, line.edge)?.top

    /** Whether a gap with its top at [top] shows in the viewport and ends above the thumb zone. */
    private fun gapFits(top: Int): Boolean = top >= 0 && top + gapPx <= finger.y - thumbClear

    /** Shows [got] with its gap at [spot]: the rows after it slide down (the lifted block's [blockKeys] included). */
    private fun show(got: Pair<Drop, DropLine>, spot: GapSpot?, blockKeys: Set<Any>) {
        target = got
        gapAfter = spot?.after
        gapTop = spot?.top
        slide.retarget(if (spot == null) emptySet() else gapShift(gapItems.map { it.key }, spot.after, blockKeys))
    }

    /** Whether [day]'s heading shows and ends above the thumb zone (its tint marks the end of the day). */
    private fun headingFits(day: LocalDate): Boolean {
        val h = gapItems.firstOrNull { it.key == "h:$day" } ?: return false
        return h.top >= 0 && h.top + h.size <= probe.y
    }

    /** The left inset of the list's viewport in the gesture area (the card's margin), in px. */
    var inset = 0f

    /** How far above the finger the target is read (android-polish READ_GAP), in px; set by the list like [inset]. */
    var readGap = 0f

    /** Where the target is read: [readGap] above the finger. */
    val probe: Offset get() = finger - Offset(0f, readGap)

    /** A month cell is hovered (android-polish): the list shows no target meanwhile. */
    fun clearTarget() {
        target = null
        targetDay = null
        endOfDay = false
        gapAfter = null
        gapTop = null
        slide.retarget(emptySet())
    }

    /** In Week (android-polish): the target is the end of [targetDay], shown on its heading. */
    var endOfDay by mutableStateOf(false)
        private set

    /** In Week (android-calendar): the day of the section the block was lifted from; null in Day. */
    var liftedDay by mutableStateOf<LocalDate?>(null)
        private set

    /** In Week: the day of the section the drop lands in; null in Day or with no target. */
    var targetDay by mutableStateOf<LocalDate?>(null)
        private set

    /** The row under [at] (the gesture area's coordinates), or null. */
    fun rowAt(at: Offset): String? {
        val y = at.y.roundToInt()
        return listState.layoutInfo.visibleItemsInfo.firstOrNull { y >= it.offset && y < it.offset + it.size }?.key as? String
    }

    /**
     * Lifts [rowId] (and its shown subtasks) with the finger at [at]; in Week its list item is [key]
     * in the section of [day] ([rows] are that section's).
     */
    fun lift(rowId: String, at: Offset, rows: List<RowUi>, key: Any = rowId, day: LocalDate? = null) {
        val i = rows.indexOfFirst { it.id == rowId }
        if (i < 0) return
        val block = buildSet {
            add(rowId)
            if (rows[i].depth == 0) for (r in rows.drop(i + 1).takeWhile { it.depth == 1 }) add(r.id)
        }
        val top = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.key == key }?.offset ?: at.y.roundToInt()
        lifted = Lifted(rowId, block, at.y - top)
        liftedDay = day
        finger = at
        clearTarget()
    }

    /**
     * In Week (android-calendar): the finger moved to [at] over the agenda's [sections]. A row's
     * edge reads as in Day, over that day's rows (a drop in another day's section lands there); a
     * heading or an add row is the end of its day (a drop naming no row). A [done] task has no
     * target outside the day it was lifted from (it never changes day).
     */
    fun moveInWeek(at: Offset, sections: List<DaySection>, done: Boolean) {
        val l = lifted ?: return
        finger = at
        retargetWeek(l, sections, done)
    }

    /**
     * Reads the probe again over the agenda (after an autoscroll), with the snap rule (android-polish):
     * headings and add rows are items too, and the end of a day shows on its heading.
     */
    fun retargetWeek(l: Lifted, sections: List<DaySection>, done: Boolean) {
        val info = listState.layoutInfo
        val from = liftedDay
        val task = from?.let { d -> sections.firstOrNull { it.day == d }?.rows?.firstOrNull { it.id == l.taskId }?.dropRow(d) }
        if (from == null || task == null) {
            clearTarget()
            return
        }
        val byDay = sections.associateBy { it.day }
        val items = info.visibleItemsInfo.mapNotNull { i ->
            val key = i.key as? String ?: return@mapNotNull null
            val day = weekItemDay(key) ?: return@mapNotNull null
            val section = byDay[day] ?: return@mapNotNull null
            when {
                key.startsWith(WeekItem.HEADING.prefix) -> SnapItem(key, i.offset, i.size, SnapKind.HEADING, day, hasRows = section.rows.isNotEmpty())
                key.startsWith(WeekItem.ADD.prefix) -> SnapItem(key, i.offset, i.size, SnapKind.ADD, day, hasRows = section.rows.isNotEmpty())
                else -> {
                    val id = weekRowId(key) ?: return@mapNotNull null
                    SnapItem(key, i.offset, i.size, SnapKind.ROW, day, nestZone = section.rows.firstOrNull { it.id == id }?.depth == 0)
                }
            }
        }
        val lifted = l.block.map { weekRowKey(from, it) }.toSet()
        gapItems = info.visibleItemsInfo.map { i ->
            val id = weekRowId(i.key)
            val sub = id != null && byDay[weekItemDay(i.key)]?.rows?.firstOrNull { it.id == id }?.depth == 1
            GapItem(i.key, i.offset, i.size, sub)
        }
        val p = probe
        val moved = task.copy(done = done || task.done)
        for (read in snapTargetAt(items, lifted, p.y, p.x - inset, info.viewportSize.width.toFloat())) {
            val day = when (read) {
                is SnapRead.EndOf -> read.day
                is SnapRead.RowEdge -> weekItemDay(read.rowId)
            } ?: continue
            val rows = byDay[day]?.rows?.map { it.dropRow(day) } ?: continue
            val end = read is SnapRead.EndOf
            val got = if (read is SnapRead.RowEdge) {
                weekDrop(rows, day, from, moved, weekRowId(read.rowId), read.edge)
            } else {
                weekDrop(rows, day, from, moved, null, null)
            } ?: continue
            val (drop, line) = got
            // The gap opens where the task will be: the end of a day under its last row (or heading).
            val spot = if (end) endOfDaySpot(day, lifted) else gapSpot(gapItems, lifted, line.rowId, line.edge)
            // The end of a day always shows on its heading's tint (read above the probe), so it stays
            // a target; its gap opens only where it clears the thumb (a busy day's end is further down).
            val gap = spot?.takeIf { gapFits(it.top) }
            if (gap == null && !end) continue
            if (end && !headingFits(day)) continue
            if (day == from && dropInPlace(rows, task.id, drop)) continue
            show(got, gap, lifted)
            targetDay = day
            endOfDay = end
            return
        }
        clearTarget()
    }

    /** Where the gap opens for the end of [day]: under its last shown row that isn't lifted, or under its heading. */
    private fun endOfDaySpot(day: LocalDate, lifted: Set<Any>): GapSpot? {
        val i = gapItems.indexOfFirst { it.key == "h:$day" }
        if (i < 0) return null
        return gapAfterRun(gapItems, lifted, i) { weekRowId(it.key) != null && weekItemDay(it.key) == day }
    }

    /** The finger moved to [at]: reads the row edge under it into a drop point (null: nothing lands there). */
    fun move(at: Offset, rows: List<RowUi>, dropRows: List<DropRow>) {
        val l = lifted ?: return
        finger = at
        retarget(l, rows, dropRows)
    }

    /**
     * Reads the probe again (after an autoscroll moved the rows under it), with the snap rule
     * (android-polish): the first candidate dragDrop accepts whose indicator ends above the probe and
     * that would move the task.
     */
    fun retarget(l: Lifted, rows: List<RowUi>, dropRows: List<DropRow>) {
        val info = listState.layoutInfo
        val depth = rows.associate { it.id to it.depth }
        val items = info.visibleItemsInfo.mapNotNull { item ->
            val id = item.key as? String ?: return@mapNotNull null
            val d = depth[id] ?: return@mapNotNull null
            SnapItem(id, item.offset, item.size, nestZone = d == 0)
        }
        val task = dropRows.firstOrNull { it.id == l.taskId }
        gapItems = info.visibleItemsInfo.map { GapItem(it.key, it.offset, it.size, depth[it.key] == 1) }
        val block = l.block.toSet<Any>()
        val p = probe
        for (read in snapTargetAt(items, l.block, p.y, p.x - inset, info.viewportSize.width.toFloat())) {
            if (read !is SnapRead.RowEdge) continue
            val got = dragDrop(dropRows, l.taskId, read.rowId, read.edge) { parent -> task != null && mayNest(task, dropRows.firstOrNull { it.id == parent }) } ?: continue
            // The guard checks the gap where it is drawn, not the edge read (a nest under an expanded
            // parent opens after its last subtask, which can sit under the thumb).
            val spot = gapSpot(gapItems, block, got.second.rowId, got.second.edge) ?: continue
            if (!gapFits(spot.top)) continue
            if (dropInPlace(dropRows, l.taskId, got.first)) continue
            show(got, spot, block)
            return
        }
        clearTarget()
    }

    /** Ends the drag: the drop point to send, or null for no change. */
    fun release(): Drop? {
        val drop = target?.first
        clearTarget()
        // The drop lays the rows out anew: they don't slide back from the gap.
        slide.clear()
        lifted = null
        liftedDay = null
        return drop
    }

    /**
     * How far (px per frame) to scroll the list for the finger near its top or bottom edge; 0
     * elsewhere, and when the list can't scroll that way (so a drag held at an end stays idle).
     */
    fun scrollSpeed(edge: Float, max: Float): Float {
        val h = listState.layoutInfo.viewportSize.height.toFloat()
        val y = finger.y
        return when {
            y < edge && listState.canScrollBackward -> -max * ((edge - y) / edge).coerceIn(0f, 1f)
            y > h - edge && listState.canScrollForward -> max * ((y - (h - edge)) / edge).coerceIn(0f, 1f)
            else -> 0f
        }
    }
}

/**
 * Scrolls the list while the finger of the lifted drag is near its top or bottom edge (and the
 * list can still go that way), calling [retarget] after each step; idle elsewhere, so a held drag
 * lets the UI settle. The longer the finger stays at the edge, the faster it goes (up to 4× after
 * about a second at 60 Hz), so a long list (a busy week) is crossed in seconds. Runs until cancelled.
 */
suspend fun DragState.autoscroll(listState: LazyListState, edge: Float, max: Float, retarget: () -> Unit) {
    var held = 0
    while (true) {
        if (scrollSpeed(edge, max) == 0f) {
            held = 0
            // Frames only while the finger is near an edge: elsewhere the drag stays idle.
            snapshotFlow { scrollSpeed(edge, max) != 0f }.first { it }
        }
        withFrameNanos { }
        val v = scrollSpeed(edge, max)
        if (v != 0f) {
            held++
            listState.scrollBy(v * (1f + (held / AUTOSCROLL_RAMP_FRAMES).coerceAtMost(3f)))
            retarget()
        }
    }
}

/** Frames at the edge for each step of the autoscroll's ramp (×2 after one, up to ×4). */
private const val AUTOSCROLL_RAMP_FRAMES = 20f

/**
 * The drag overlay over the still list (android-polish D-A): the lifted task as a compact card that
 * floats above the finger, clear of the landing indicator; the accent insertion line with a dot
 * (indented for a subtask list); on a nest target, its tint and a "→ Subtask of …" pill inside it.
 * The target is read at the probe above the finger, so the indicator is always above the thumb, and
 * the card sits above the indicator (or below the finger when there's no room above, or over the
 * month grid: [belowFinger]). Reads the finger and the target, so a move recomposes only this layer.
 */
@Composable
fun DragLayer(
    drag: DragState,
    rows: List<RowUi>,
    listState: LazyListState,
    modifier: Modifier = Modifier,
    /** The title of the row a line's key names (Week keys aren't task IDs). */
    titleOf: (Any) -> String? = { key -> rows.firstOrNull { it.id == key }?.title },
    /** A month cell is the target: the card goes below the finger, off the grid. */
    belowFinger: Boolean = false,
) {
    val l = drag.lifted ?: return
    val density = LocalDensity.current
    val accent = MaterialTheme.colorScheme.primary
    val info = listState.layoutInfo
    val viewportWidth = info.viewportSize.width
    Box(modifier) {
        // Where the indicator starts (its top), for the card to stay above it.
        var indicatorTop: Int? = null
        val target = drag.target
        if (target != null && !drag.endOfDay) {
            val (drop, line) = target
            val item = info.visibleItemsInfo.firstOrNull { it.key == line.rowId }
            if (item != null) {
                if (line.edge == LineEdge.CHILD) {
                    indicatorTop = item.offset
                    // The nest target: tinted, with "→ Subtask of …" inside it, on its right.
                    Box(
                        Modifier
                            .offset { IntOffset(drag.inset.roundToInt(), item.offset) }
                            .size(with(density) { viewportWidth.toDp() }, with(density) { item.size.toDp() })
                            .background(accent.copy(alpha = 0.10f)),
                        contentAlignment = Alignment.CenterEnd,
                    ) {
                        Text(
                            text = stringResource(R.string.subtask_of, titleOf(line.rowId).orEmpty()),
                            color = MaterialTheme.colorScheme.onPrimary,
                            fontSize = 12.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier
                                .padding(end = 10.dp)
                                .widthIn(max = with(density) { (viewportWidth / 2).toDp() })
                                .background(accent, RoundedCornerShape(9.dp))
                                .padding(horizontal = 10.dp, vertical = 4.dp)
                                .testTag(TodayTags.DROP_CHIP),
                        )
                    }
                } else {
                    val y = if (line.edge == LineEdge.TOP) item.offset else item.offset + item.size
                    indicatorTop = y - with(density) { LINE_DOT_REACH.roundToPx() }
                    // Indented for a gap in a subtask list.
                    val indent = with(density) { (if (!drop.parent.isNullOrEmpty()) 42.dp else 10.dp).roundToPx() }
                    val lineWidth = viewportWidth - indent - with(density) { 10.dp.roundToPx() }
                    Box(
                        Modifier
                            .offset { IntOffset(drag.inset.roundToInt() + indent, y - with(density) { 1.dp.roundToPx() }) }
                            .size(with(density) { lineWidth.toDp() }, 2.dp)
                            .background(accent, RoundedCornerShape(1.dp))
                            .testTag(TodayTags.DROP_LINE),
                    )
                    Box(
                        Modifier
                            .offset { IntOffset(drag.inset.roundToInt() + indent - with(density) { 4.dp.roundToPx() }, y - with(density) { 4.dp.roundToPx() }) }
                            .size(8.dp)
                            .background(accent, CircleShape),
                    )
                }
            }
        } else if (target != null) {
            // The end of a day (Week): shown on its heading, which the card stays above.
            indicatorTop = info.visibleItemsInfo.firstOrNull { it.key == "h:${drag.targetDay}" }?.offset
        }
        // The lifted task as a compact card: its title on one line, and how many subtasks move with it.
        val task = rows.firstOrNull { it.id == l.taskId }
        // Every subtask moves with its parent, shown or not (collapsed, completed hidden): count the model's.
        val subtasks = if (task?.depth == 0) task.progress?.total ?: 0 else 0
        var cardHeight by remember { mutableStateOf(0) }
        val glide = remember(l.taskId) { Animatable(if (ValueAnimator.areAnimatorsEnabled()) 0f else 1f) }
        LaunchedEffect(l.taskId) { glide.animateTo(1f, tween(CARD_GLIDE_MS)) }
        val above = with(density) { CARD_ABOVE.toPx() }
        val clear = with(density) { CARD_CLEAR.toPx() }
        val flip = with(density) { CARD_FLIP.toPx() }
        val margin = with(density) { 8.dp.roundToPx() }
        LiftedChip(
            title = task?.title.orEmpty(),
            subtasks = subtasks,
            modifier = Modifier
                .offset {
                    var bottom = drag.finger.y - above
                    indicatorTop?.let { bottom = minOf(bottom, it - clear) }
                    var top = bottom - cardHeight
                    if (belowFinger || top < 0f) top = drag.finger.y + flip
                    // From the row it was lifted from to its place, over CARD_GLIDE_MS.
                    val from = drag.finger.y - l.grabDy
                    IntOffset(drag.inset.roundToInt() + margin, (from + (top - from) * glide.value).roundToInt())
                }
                .width(with(density) { (viewportWidth - 2 * margin).coerceAtLeast(0).toDp() })
                .onSizeChanged { cardHeight = it.height },
        )
    }
}

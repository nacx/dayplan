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
import androidx.compose.material3.Surface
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
import androidx.compose.ui.semantics.clearAndSetSemantics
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

    /** The left inset of the list's viewport in the gesture area (the card's margin), in px. */
    var inset = 0f

    /** How far above the finger the target is read (android-polish READ_GAP), in px; set by the list like [inset]. */
    var readGap = 0f

    /** Where the target is read: [readGap] above the finger. */
    val probe: Offset get() = finger - Offset(0f, readGap)

    /** How far an insertion line's dot reaches below the line (px), for the "ends above the probe" check. */
    var lineExtent = 0f

    /** A month cell is hovered (android-polish): the list shows no target meanwhile. */
    fun clearTarget() {
        target = null
        targetDay = null
        endOfDay = false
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
        target = null
        targetDay = null
        endOfDay = false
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
            // The end of a day shows on its heading; any other line must end above the probe.
            val shown = if (end) fits("h:$day", LineEdge.BOTTOM, p.y, 0f) else fits(line.rowId, line.edge, p.y, lineExtent)
            if (!shown) continue
            if (day == from && dropInPlace(rows, task.id, drop)) continue
            target = got
            targetDay = day
            endOfDay = end
            return
        }
        clearTarget()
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
        val p = probe
        for (read in snapTargetAt(items, l.block, p.y, p.x - inset, info.viewportSize.width.toFloat())) {
            if (read !is SnapRead.RowEdge) continue
            val got = dragDrop(dropRows, l.taskId, read.rowId, read.edge) { parent -> task != null && mayNest(task, dropRows.firstOrNull { it.id == parent }) } ?: continue
            if (!fits(got.second.rowId, got.second.edge, p.y, lineExtent)) continue
            if (dropInPlace(dropRows, l.taskId, got.first)) continue
            target = got
            return
        }
        target = null
    }

    /**
     * Whether the indicator drawn for [rowId]'s [edge] shows in the viewport and ends at or above
     * [probeY] ([extent]: how far the line's dot reaches below it): the snap rule's guard against a
     * drop line dragDrop moves elsewhere (AFTER a block, a first subtask's TOP).
     */
    private fun fits(rowId: String, edge: LineEdge, probeY: Float, extent: Float): Boolean {
        val item = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.key == rowId } ?: return false
        val y = if (edge == LineEdge.TOP) item.offset else item.offset + item.size
        return y >= 0 && y + extent <= probeY
    }

    /** Ends the drag: the drop point to send, or null for no change. */
    fun release(): Drop? {
        val drop = target?.first
        lifted = null
        target = null
        liftedDay = null
        targetDay = null
        endOfDay = false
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
 * The drag overlay over the still list (design option B): the floating copy of the lifted block,
 * the accent insertion line with a dot (indented for a subtask list), and the "Subtask of …" chip
 * and tint on a nest target. Reads the finger and the target, so a move recomposes only this layer.
 */
@Composable
fun DragLayer(
    drag: DragState,
    rows: List<RowUi>,
    listState: LazyListState,
    modifier: Modifier = Modifier,
    /** The title of the row a line's key names (Week keys aren't task IDs). */
    titleOf: (Any) -> String? = { key -> rows.firstOrNull { it.id == key }?.title },
) {
    val l = drag.lifted ?: return
    val density = LocalDensity.current
    val accent = MaterialTheme.colorScheme.primary
    // The nest target's title, for the hint drawn on the lifted block.
    val hint = drag.target?.second?.takeIf { it.edge == LineEdge.CHILD }?.let { titleOf(it.rowId).orEmpty() }
    Box(modifier) {
        val target = drag.target
        if (target != null) {
            val (drop, line) = target
            val item = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.key == line.rowId }
            if (item != null) {
                if (line.edge == LineEdge.CHILD) {
                    // The nest target: tinted, with "Subtask of …" on its right.
                    Box(
                        Modifier
                            .offset { IntOffset(drag.inset.roundToInt(), item.offset) }
                            .size(with(density) { listState.layoutInfo.viewportSize.width.toDp() }, with(density) { item.size.toDp() })
                            .background(accent.copy(alpha = 0.10f)),
                    )
                    // The hint goes on the lifted block (option A), drawn after it below.
                } else {
                    val y = if (line.edge == LineEdge.TOP) item.offset else item.offset + item.size
                    // Indented for a gap in a subtask list.
                    val indent = with(density) { (if (!drop.parent.isNullOrEmpty()) 42.dp else 10.dp).roundToPx() }
                    val lineWidth = listState.layoutInfo.viewportSize.width - indent - with(density) { 10.dp.roundToPx() }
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
        }
        // The lifted block floats under the finger.
        val block = rows.filter { it.id in l.block }
        var floatHeight by remember { mutableStateOf(0) }
        Surface(
            shape = RoundedCornerShape(10.dp),
            shadowElevation = 8.dp,
            color = MaterialTheme.colorScheme.surface,
            modifier = Modifier
                .offset { IntOffset(drag.inset.roundToInt(), (drag.finger.y - l.grabDy).roundToInt()) }
                .width(with(density) { listState.layoutInfo.viewportSize.width.toDp() })
                .alpha(0.92f)
                .onSizeChanged { floatHeight = it.height }
                .testTag(TodayTags.DRAG_FLOAT)
                // A picture of the rows: TalkBack and tests read the rows themselves.
                .clearAndSetSemantics {},
        ) {
            Column { for (r in block) TaskRow(r, onToggleCollapsed = {}, actions = EditActions(), onOpen = {}) }
        }
        // The nest hint (option A, android-calendar AC-21): an accent tab "→ Subtask of …" hanging
        // from the lifted block's lower-right edge, outside it, so neither the block nor the finger
        // on it covers it; above the block when there's no room below. Drawn last, over the float.
        hint?.let { title ->
            val top = (drag.finger.y - l.grabDy).roundToInt()
            HintTab(
                text = stringResource(R.string.subtask_of, title),
                floatTop = top,
                floatBottom = top + floatHeight,
                right = drag.inset.roundToInt() + listState.layoutInfo.viewportSize.width - with(density) { 12.dp.roundToPx() },
                maxBottom = listState.layoutInfo.viewportSize.height,
                maxWidth = listState.layoutInfo.viewportSize.width - with(density) { 24.dp.roundToPx() },
            )
        }
    }
}

/**
 * The nest hint's tab: right-aligned at [right], hanging below [floatBottom] (rounded at the
 * bottom), or above [floatTop] (rounded at the top) when it would end past [maxBottom].
 */
@Composable
private fun HintTab(text: String, floatTop: Int, floatBottom: Int, right: Int, maxBottom: Int, maxWidth: Int) {
    val accent = MaterialTheme.colorScheme.primary
    val tabHeight = with(LocalDensity.current) { 24.dp.roundToPx() }
    val below = floatBottom + tabHeight <= maxBottom
    val shape = if (below) RoundedCornerShape(bottomStart = 9.dp, bottomEnd = 9.dp) else RoundedCornerShape(topStart = 9.dp, topEnd = 9.dp)
    Layout(
        content = {
            Text(
                text = text,
                fontSize = 12.sp,
                color = MaterialTheme.colorScheme.onPrimary,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier
                    .background(accent, shape)
                    .padding(horizontal = 10.dp, vertical = 4.dp)
                    .testTag(TodayTags.DROP_CHIP),
            )
        },
    ) { measurables, constraints ->
        val p = measurables.first().measure(Constraints(maxWidth = maxWidth.coerceAtLeast(0)))
        layout(constraints.maxWidth, constraints.maxHeight) {
            p.place(right - p.width, if (below) floatBottom else floatTop - p.height)
        }
    }
}

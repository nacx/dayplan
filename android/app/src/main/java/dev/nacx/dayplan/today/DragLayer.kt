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

    /** The row under [at] (the gesture area's coordinates), or null. */
    fun rowAt(at: Offset): String? {
        val y = at.y.roundToInt()
        return listState.layoutInfo.visibleItemsInfo.firstOrNull { y >= it.offset && y < it.offset + it.size }?.key as? String
    }

    /** Lifts [rowId] (and its shown subtasks) with the finger at [at]. */
    fun lift(rowId: String, at: Offset, rows: List<RowUi>) {
        val i = rows.indexOfFirst { it.id == rowId }
        if (i < 0) return
        val block = buildSet {
            add(rowId)
            if (rows[i].depth == 0) for (r in rows.drop(i + 1).takeWhile { it.depth == 1 }) add(r.id)
        }
        val top = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.key == rowId }?.offset ?: at.y.roundToInt()
        lifted = Lifted(rowId, block, at.y - top)
        finger = at
        target = null
    }

    /** The finger moved to [at]: reads the row edge under it into a drop point (null: nothing lands there). */
    fun move(at: Offset, rows: List<RowUi>, dropRows: List<DropRow>) {
        val l = lifted ?: return
        finger = at
        retarget(l, rows, dropRows)
    }

    /** Reads the finger again (after an autoscroll moved the rows under it). */
    fun retarget(l: Lifted, rows: List<RowUi>, dropRows: List<DropRow>) {
        val info = listState.layoutInfo
        val depth = rows.associate { it.id to it.depth }
        val items = info.visibleItemsInfo.mapNotNull { item ->
            val id = item.key as? String ?: return@mapNotNull null
            val d = depth[id] ?: return@mapNotNull null
            ItemSpan(id, item.offset, item.size, nestZone = d == 0)
        }
        val (rowId, edge) = rowTargetAt(items, l.block, finger.y, finger.x - inset, info.viewportSize.width.toFloat()) ?: run {
            target = null
            return
        }
        val task = dropRows.firstOrNull { it.id == l.taskId }
        target = dragDrop(dropRows, l.taskId, rowId, edge) { p -> task != null && mayNest(task, dropRows.firstOrNull { it.id == p }) }
    }

    /** Ends the drag: the drop point to send, or null for no change. */
    fun release(): Drop? {
        val drop = target?.first
        lifted = null
        target = null
        return drop
    }

    /** How far (px per frame) to scroll the list for the finger near its top or bottom edge; 0 elsewhere. */
    fun scrollSpeed(edge: Float, max: Float): Float {
        val h = listState.layoutInfo.viewportSize.height.toFloat()
        val y = finger.y
        return when {
            y < edge -> -max * ((edge - y) / edge).coerceIn(0f, 1f)
            y > h - edge -> max * ((y - (h - edge)) / edge).coerceIn(0f, 1f)
            else -> 0f
        }
    }
}

/**
 * The drag overlay over the still list (design option B): the floating copy of the lifted block,
 * the accent insertion line with a dot (indented for a subtask list), and the "Subtask of …" chip
 * and tint on a nest target. Reads the finger and the target, so a move recomposes only this layer.
 */
@Composable
fun DragLayer(drag: DragState, rows: List<RowUi>, listState: LazyListState, modifier: Modifier = Modifier) {
    val l = drag.lifted ?: return
    val density = LocalDensity.current
    val accent = MaterialTheme.colorScheme.primary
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
                    val title = rows.firstOrNull { it.id == line.rowId }?.title.orEmpty()
                    Text(
                        text = stringResource(R.string.subtask_of, title),
                        fontSize = 12.sp,
                        color = MaterialTheme.colorScheme.onPrimary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier
                            .offset { IntOffset(drag.inset.roundToInt() + listState.layoutInfo.viewportSize.width / 2, item.offset + with(density) { 6.dp.roundToPx() }) }
                            .width(with(density) { (listState.layoutInfo.viewportSize.width / 2).toDp() - 14.dp })
                            .background(accent, RoundedCornerShape(10.dp))
                            .padding(horizontal = 9.dp, vertical = 3.dp)
                            .testTag(TodayTags.DROP_CHIP),
                    )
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
        Surface(
            shape = RoundedCornerShape(10.dp),
            shadowElevation = 8.dp,
            color = MaterialTheme.colorScheme.surface,
            modifier = Modifier
                .offset { IntOffset(drag.inset.roundToInt(), (drag.finger.y - l.grabDy).roundToInt()) }
                .width(with(density) { listState.layoutInfo.viewportSize.width.toDp() })
                .alpha(0.92f)
                .testTag(TodayTags.DRAG_FLOAT)
                // A picture of the rows: TalkBack and tests read the rows themselves.
                .clearAndSetSemantics {},
        ) {
            Column { for (r in block) TaskRow(r, onToggleCollapsed = {}, actions = EditActions(), onOpen = {}) }
        }
    }
}

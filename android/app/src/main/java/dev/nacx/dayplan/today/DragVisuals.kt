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

import kotlinx.coroutines.flow.collectLatest
import androidx.compose.runtime.snapshotFlow
import kotlin.math.roundToInt
import androidx.compose.ui.unit.IntOffset
import androidx.compose.foundation.layout.offset
import android.animation.ValueAnimator
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animate
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.semantics.invisibleToUser
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R

/**
 * The drag's landing (android-ui-tweaks D-C): the target is read this far above the finger, so a gap
 * opened at the read edge (GAP_HEIGHT tall) ends above the 48 dp thumb zone with 4 dp to spare.
 */
internal val READ_GAP = 64.dp

/** The lifted card's bottom sits this far above the finger, and this far above the indicator's top. */
internal val CARD_ABOVE = 40.dp
internal val CARD_CLEAR = 6.dp

/** Where the card goes when there's no room above: this far below the finger. */
internal val CARD_FLIP = 30.dp

/** How long the card glides from the row to its place above the finger. */
internal const val CARD_GLIDE_MS = 140

/** A lifted block's source rows, in the list and in the subtasks: they dim while the copy floats. */
internal const val DIMMED_ALPHA = 0.35f

/** The landing gap's height (android-ui-tweaks D-C): the rows after it slide down this far. */
internal val GAP_HEIGHT = 36.dp

/**
 * How far the drawn gap's bottom stays above the finger: the thumb zone's radius (24 dp, a 48 dp circle
 * centred on the touch point) plus 4 dp. With READ_GAP 64 dp, a gap whose top is at the probe ends there.
 */
internal val GAP_THUMB_CLEAR = 28.dp

/** How long the rows take to slide when the gap opens, moves or closes. */
internal const val GAP_SLIDE_MS = 120

/** How far a gap in a subtask list (or a nest's gap) is indented. */
internal val GAP_INDENT = 42.dp

/**
 * Which shown items slide down one gap while a gap is open: every key after [after] in [order] moves,
 * the lifted [block]'s dimmed rows included (they keep their layout space, so they move with the rest).
 * [block] is used only so that [after] and "the first item" skip the lifted keys. With [after] = null
 * the gap opens before the first non-lifted item. Keys not in the result don't move.
 */
internal fun gapShift(order: List<Any>, after: Any?, block: Set<Any>): Set<Any> {
    val from = if (after == null) order.indexOfFirst { it !in block } else order.indexOf(after).let { if (it < 0) -1 else it + 1 }
    if (from < 0) return emptySet()
    return order.subList(from, order.size).toSet()
}

/** A shown list item for placing the gap: its key, its laid-out top and height (px), and whether it is a subtask row. */
internal data class GapItem(val key: Any, val top: Int, val size: Int, val sub: Boolean = false)

/** Where the gap opens: under [after] (null: before the first shown item that isn't lifted), with its top at [top] (px). */
internal data class GapSpot(val after: Any?, val top: Int)

/**
 * Where the gap is drawn for a drop line on [key]'s [edge] over the shown [items] (in list order),
 * skipping the lifted [block]: under the item for BOTTOM; under the item before it for TOP (the first
 * gap when there is none); and for CHILD (a nest lands as the last subtask) and AFTER (the end of a
 * parent's block), under the parent's last shown subtask, or the parent itself. Null when [key] isn't shown.
 */
internal fun gapSpot(items: List<GapItem>, block: Set<Any>, key: Any, edge: LineEdge): GapSpot? {
    val i = items.indexOfFirst { it.key == key }
    if (i < 0) return null
    val item = items[i]
    return when (edge) {
        LineEdge.BOTTOM -> GapSpot(item.key, item.top + item.size)
        LineEdge.TOP -> {
            val prev = items.subList(0, i).lastOrNull { it.key !in block }
            if (prev == null) GapSpot(null, item.top) else GapSpot(prev.key, prev.top + prev.size)
        }
        LineEdge.CHILD, LineEdge.AFTER -> gapAfterRun(items, block, i) { it.sub }
    }
}

/** The gap under the last item that isn't lifted in the run of [inRun] items right after items[[start]] (or under items[[start]]). */
internal fun gapAfterRun(items: List<GapItem>, block: Set<Any>, start: Int, inRun: (GapItem) -> Boolean): GapSpot {
    var last = items[start]
    for (it in items.subList(start + 1, items.size)) {
        if (!inRun(it)) break
        if (it.key !in block) last = it
    }
    return GapSpot(last.key, last.top + last.size)
}

/**
 * The gap's slide: [retarget] records each key's current shift as `from`, sets the new `to`
 * ([gapPx] for the shifted keys, 0 for the rest), resets the progress and bumps [generation]; [run]
 * animates the progress 0 → 1 over [GAP_SLIDE_MS] (snapped when animators are off).
 * shiftOf(key) = lerp(from[key], to[key], progress), so a retarget mid-slide starts where the rows are.
 */
@Stable
internal class GapSlide {
    /** One gap's height in px (set by the list from [GAP_HEIGHT]). */
    var gapPx = 0f

    var generation by mutableIntStateOf(0)
        private set
    private var from by mutableStateOf<Map<Any, Float>>(emptyMap())
    private var to by mutableStateOf<Map<Any, Float>>(emptyMap())
    private var progress by mutableFloatStateOf(1f)
    private var shifted: Set<Any>? = null

    /** The gap now shifts [shifted]: the rows start from where they are. The same set again changes nothing. */
    fun retarget(shifted: Set<Any>) {
        if (shifted == this.shifted) return
        this.shifted = shifted
        from = (from.keys + to.keys).associateWith { shiftOf(it) }.filterValues { it != 0f }
        to = shifted.associateWith { gapPx }
        progress = 0f
        generation++
    }

    /** Puts every row back at once (a drag ended or started): nothing slides. */
    fun clear() {
        shifted = null
        from = emptyMap()
        to = emptyMap()
        progress = 1f
    }

    /**
     * Runs every slide as the gap moves, until cancelled: the lists start it once per drag state, so a
     * retarget never recomposes them (the generation is read in a snapshot flow, not in composition).
     */
    suspend fun follow() {
        snapshotFlow { generation }.collectLatest { run() }
    }

    /** Slides the rows to their place over [GAP_SLIDE_MS], or at once when animations are off. */
    suspend fun run() {
        if (!ValueAnimator.areAnimatorsEnabled()) {
            progress = 1f
            return
        }
        animate(progress, 1f, animationSpec = tween(GAP_SLIDE_MS, easing = LinearEasing)) { v, _ -> progress = v }
    }

    /** How far [key] is slid down now (px). */
    fun shiftOf(key: Any): Float {
        val a = from[key] ?: 0f
        val b = to[key] ?: 0f
        return a + (b - a) * progress
    }
}

/** The lifted task: its title on one line and, for a parent, "+N subtasks". Invisible to TalkBack. Tag DRAG_FLOAT. */
@Composable
internal fun LiftedChip(title: String, subtasks: Int, modifier: Modifier = Modifier) {
    val accent = MaterialTheme.colorScheme.primary
    Surface(
        shape = RoundedCornerShape(10.dp),
        shadowElevation = 8.dp,
        color = MaterialTheme.colorScheme.surface,
        modifier = modifier
            .testTag(TodayTags.DRAG_FLOAT)
            // A picture of the task: TalkBack reads the rows themselves (tests read its texts).
            .semantics { invisibleToUser() },
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.heightIn(min = CHIP_HEIGHT).padding(start = 12.dp, end = 10.dp)) {
            Text(
                text = title,
                fontSize = 15.sp,
                color = MaterialTheme.colorScheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f, fill = false),
            )
            if (subtasks > 0) {
                Text(
                    text = pluralStringResource(R.plurals.subtasks_moving, subtasks, subtasks),
                    fontSize = 12.sp,
                    color = accent,
                    maxLines = 1,
                    modifier = Modifier
                        .padding(start = 8.dp)
                        .background(accent.copy(alpha = 0.12f), RoundedCornerShape(50))
                        .padding(horizontal = 8.dp, vertical = 2.dp)
                        .testTag(TodayTags.DRAG_CARD_MORE),
                )
            }
        }
    }
}

/** The lifted chip's height, and the widest it gets (a share of the list's width): it shows the title's start. */
internal val CHIP_HEIGHT = 40.dp
internal const val CHIP_MAX_WIDTH = 0.75f

/** The dashed landing gap; [label] ("→ Subtask of X") for a nest, [indent] for a subtask list. Tag DROP_LINE. */
@Composable
internal fun LandingGap(label: String?, indent: Dp, modifier: Modifier = Modifier) {
    val accent = MaterialTheme.colorScheme.primary
    Box(modifier.padding(start = indent).testTag(TodayTags.DROP_LINE)) {
        Box(
            contentAlignment = Alignment.CenterStart,
            modifier = Modifier
                .matchParentSize()
                .padding(horizontal = 8.dp, vertical = 3.dp)
                .drawBehind {
                    val r = CornerRadius(8.dp.toPx())
                    drawRoundRect(accent.copy(alpha = 0.06f), cornerRadius = r)
                    val w = 1.5.dp.toPx()
                    drawRoundRect(
                        accent,
                        topLeft = Offset(w / 2, w / 2),
                        size = Size(size.width - w, size.height - w),
                        cornerRadius = r,
                        style = Stroke(w, pathEffect = PathEffect.dashPathEffect(floatArrayOf(5.dp.toPx(), 4.dp.toPx()))),
                    )
                },
        ) {
            if (label != null) {
                Text(
                    text = label,
                    color = accent,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.Medium,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.padding(horizontal = 12.dp).testTag(TodayTags.DROP_CHIP),
                )
            }
        }
    }
}

/**
 * Slides an item down by its share of the landing gap, at placement only: the list's layout (and so
 * the drag's hit test on its layout info) keeps the item's place. An offset rather than a layer: a
 * graphicsLayer here would add an empty node around the row in the semantics tree.
 */
internal fun Modifier.gapSlid(slide: GapSlide, key: Any): Modifier = offset { IntOffset(0, slide.shiftOf(key).roundToInt()) }

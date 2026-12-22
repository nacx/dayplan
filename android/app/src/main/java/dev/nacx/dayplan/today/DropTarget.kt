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

import java.time.LocalDate

/**
 * A laid-out list item: row [id] at [top] (px, in the list's viewport) with height [size]; [nestZone]
 * is false for a subtask row, which has no make-child zone.
 */
data class ItemSpan(val id: String, val top: Int, val size: Int, val nestZone: Boolean = true)

/**
 * The row and edge under the finger at ([x], [y]) over the still list (design option B): CHILD over
 * the middle 60 % of a row's height and its right 45 % of [width]; otherwise the nearer edge (TOP or
 * BOTTOM) of the row under the finger. Rows in [lifted] (the dragged block) are skipped. Null when
 * the finger is outside the list. dragDrop then reads the edge into a drop point.
 */
fun rowTargetAt(items: List<ItemSpan>, lifted: Set<String>, y: Float, x: Float, width: Float): Pair<String, Edge>? {
    if (x < 0f || x > width) return null
    val item = items.firstOrNull { y >= it.top && y < it.top + it.size } ?: return null
    if (item.id in lifted) return null
    val inMiddle = y >= item.top + item.size * CHILD_FROM && y <= item.top + item.size * CHILD_TO
    if (item.nestZone && inMiddle && x > width * CHILD_X) return item.id to Edge.CHILD
    return item.id to if (y < item.top + item.size / 2f) Edge.TOP else Edge.BOTTOM
}

/** The make-child zone: the middle of a row's height (from, to) on its right part (from [CHILD_X] of the width). */
private const val CHILD_FROM = 0.2f
private const val CHILD_TO = 0.8f
private const val CHILD_X = 0.55f

/** What a laid-out item is, for the snap rule (android-polish): a task row, or Week's day heading or add row. */
enum class SnapKind { ROW, HEADING, ADD }

/**
 * A laid-out item in the list's viewport (px), keyed by its list key: a task ID in Day; "r:<day>/<id>",
 * "h:<day>" or "a:<day>" in Week (WeekAgenda's keys, which retargetWeek maps back with weekRowId). Day
 * gives rows only (the "omitted" note is left out); Week gives headings and add rows too, with [day]
 * set. [nestZone] is false for a subtask row; [hasRows], for a HEADING or ADD item, says whether its
 * day has rows, shown or not.
 */
data class SnapItem(
    val key: String,
    val top: Int,
    val size: Int,
    val kind: SnapKind = SnapKind.ROW,
    val day: LocalDate? = null,
    val nestZone: Boolean = true,
    val hasRows: Boolean = false,
)

/** A candidate read by [snapTargetAt]: a row's edge (a list key), or the end of a day (Week). */
sealed interface SnapRead {
    data class RowEdge(val rowId: String, val edge: Edge) : SnapRead
    data class EndOf(val day: LocalDate) : SnapRead
}

/**
 * The snap rule (android-polish D-A, design.md "Drag"): the target is read at a probe READ_GAP above
 * the finger, always from an item wholly above it, so its indicator ends above the thumb. Lifted items
 * ([lifted]: list keys of the lifted block, in the lifted day only) are left out and their space
 * counts as part of the next item. Returns the candidates in preference order (empty: no target); the
 * caller keeps the first one dragDrop/weekDrop accepts whose indicator ends at or above the probe.
 */
fun snapTargetAt(items: List<SnapItem>, lifted: Set<String>, probeY: Float, x: Float, width: Float): List<SnapRead> {
    if (x < 0f || x > width) return emptyList()
    val rem = items.filter { it.key !in lifted }
    if (rem.isEmpty()) return emptyList()
    val e = rem.indexOfLast { it.top + it.size <= probeY }
    val right = x > width * CHILD_X
    if (e < 0) {
        // Nothing above the probe: the first gap (AC-9), never a heading under the probe.
        val n = rem.first()
        return if (n.kind == SnapKind.ROW && n.top <= probeY) listOf(SnapRead.RowEdge(n.key, Edge.TOP)) else emptyList()
    }
    val eItem = rem[e]
    val n = rem.getOrNull(e + 1)
    // How far the probe is into the next item; the lifted block's space counts as its top (0).
    val band = n?.size ?: liftedBand(items, lifted, eItem)
    val nTop = n?.top ?: (eItem.top + eItem.size)
    val frac = ((probeY - nTop) / band.coerceAtLeast(1)).coerceAtLeast(0f)
    return when (eItem.kind) {
        SnapKind.ROW -> {
            val nest = frac < CHILD_SNAP && right && eItem.nestZone
            // N's top is a candidate only when the probe is in N itself, not in the lifted space above it.
            val nTopOk = n != null && n.kind == SnapKind.ROW && n.top <= probeY
            val half = when {
                !nTopOk -> listOf(SnapRead.RowEdge(eItem.key, Edge.BOTTOM))
                frac < 0.5f -> listOf(SnapRead.RowEdge(eItem.key, Edge.BOTTOM), SnapRead.RowEdge(n!!.key, Edge.TOP))
                else -> listOf(SnapRead.RowEdge(n!!.key, Edge.TOP))
            }
            if (nest) listOf(SnapRead.RowEdge(eItem.key, Edge.CHILD)) + half else half
        }
        SnapKind.HEADING -> {
            val day = eItem.day ?: return emptyList()
            if (n == null || n.kind != SnapKind.ROW || n.day != day || frac < CHILD_SNAP || n.top > probeY) listOf(SnapRead.EndOf(day))
            else listOf(SnapRead.RowEdge(n.key, Edge.TOP))
        }
        SnapKind.ADD -> {
            val day = eItem.day ?: return emptyList()
            val last = rem.subList(0, e).lastOrNull { it.kind == SnapKind.ROW && it.day == day }
            val anyRow = items.any { it.kind == SnapKind.ROW && it.day == day }
            when {
                last != null -> listOf(SnapRead.RowEdge(last.key, Edge.BOTTOM))
                // Its rows are scrolled off: the line couldn't be shown.
                eItem.hasRows && !anyRow -> emptyList()
                // An empty day, or one whose rows are all lifted.
                else -> listOf(SnapRead.EndOf(day))
            }
        }
    }
}

/** The height of the lifted block's space right after [e] (the probe is in it when nothing follows), or [e]'s own height. */
private fun liftedBand(items: List<SnapItem>, lifted: Set<String>, e: SnapItem): Int {
    val after = items.filter { it.key in lifted && it.top >= e.top + e.size }
    return if (after.isEmpty()) e.size else after.maxOf { it.top + it.size } - (e.top + e.size)
}

/** The snap rule's make-child zone: the top 60 % of the item below the row (android-polish). */
private const val CHILD_SNAP = 0.6f

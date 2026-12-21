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

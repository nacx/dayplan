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

/** A laid-out list item: row [id] at [top] (px, in the list's viewport) with height [size]. */
data class ItemSpan(val id: String, val top: Int, val size: Int)

/**
 * The row and edge under the finger at ([x], [y]) over the still list (design option B): CHILD over
 * the middle 60 % of a row's height and its right 45 % of [width]; otherwise the nearer edge (TOP or
 * BOTTOM) of the row under the finger. Rows in [lifted] (the dragged block) are skipped. Null when
 * the finger is outside the list. dragDrop then reads the edge into a drop point.
 */
fun rowTargetAt(items: List<ItemSpan>, lifted: Set<String>, y: Float, x: Float, width: Float): Pair<String, Edge>? = null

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

// The phone's reading of a drag or a keyboard (TalkBack) move into a drop point: ports of the Mac's
// ui/src/lib/order.ts dragDrop, keyboardDrop and siblingDrop, and of tree.ts mayNest. This is UI
// policy (ADR 0017): the landing rule itself runs in the core (DropTask, ADR 0043). The shared
// cases in test/fixtures/drops.json keep the ports in step with order.ts.

/**
 * The row facts the ports read, one per visible row. Groups are by [day] (the task's own day, as
 * order.ts groupOf): carried rows of different earlier days are different groups. [pinned]: the task
 * has subtasks (hidden ones count) or repeats, so it must stay top-level.
 */
data class DropRow(
    val id: String,
    val depth: Int,
    val parentId: String?,
    val day: LocalDate,
    val done: Boolean,
    val pinned: Boolean,
)

/** The visible rows around a drop point (the moved task left out); null at a list end. [parent]: "" top level. */
data class Drop(val above: String? = null, val below: String? = null, val parent: String? = null)

/** Which part of a row the finger is over. */
enum class Edge { TOP, BOTTOM, CHILD }

/** Where the insertion line or chip is drawn: on a row's edge, as its child, or after its block. */
enum class LineEdge { TOP, BOTTOM, CHILD, AFTER }

/** The drop indicator: on row [rowId] at [edge]. */
data class DropLine(val rowId: String, val edge: LineEdge)

/**
 * The TalkBack moves that apply to a row (null or false: not offered). [up]/[down] are drops for
 * DropTask; [nestUnder] is the parent for NestTask; [unnest] calls UnnestTask.
 */
data class RowMoves(val up: Drop?, val down: Drop?, val nestUnder: String?, val unnest: Boolean)

/**
 * order.ts dragDrop: reads row [rowId]'s [edge] into a drop point for dragged task [id] and where its
 * line goes; null for a row that isn't shown or a nest [nestable] doesn't allow (no line, nothing sent).
 */
fun dragDrop(
    visible: List<DropRow>,
    id: String,
    rowId: String,
    edge: Edge,
    nestable: (parentId: String) -> Boolean,
): Pair<Drop, DropLine>? = null

/** order.ts keyboardDrop / siblingDrop: the drop point of a one-row move of [id]; null where nothing moves. */
fun keyboardDrop(visible: List<DropRow>, id: String, up: Boolean, viewDay: LocalDate): Drop? = null

/**
 * tree.ts mayNest (a presentation mirror of the core's checkParent/checkSeries): [task] may go under
 * [parent] when it already is its subtask, or the parent is a top-level task that is not done and
 * not [task] itself and [task] isn't pinned.
 */
fun mayNest(task: DropRow, parent: DropRow?): Boolean = false

/** The TalkBack moves for row [id] in the view of [viewDay]. */
fun rowMoves(visible: List<DropRow>, id: String, viewDay: LocalDate): RowMoves =
    RowMoves(up = null, down = null, nestUnder = null, unnest = false)

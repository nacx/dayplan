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
// cases in test/fixtures/drops.json keep the ports in step with order.ts. dropInPlace mirrors
// planMove's no-op check (order.ts, "null when the task is already there") for presentation only
// (android-polish): a drag shows no landing where nothing would change.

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
 * A top-level row's CHILD edge is its last subtask; a subtask row's edges are gaps between its
 * parent's subtasks; a top-level row's edges are top-level gaps, except the bottom edge of a parent
 * whose subtasks show, which is the gap before its first subtask when the task may nest there, and
 * otherwise the end of its block.
 */
fun dragDrop(
    visible: List<DropRow>,
    id: String,
    rowId: String,
    edge: Edge,
    nestable: (parentId: String) -> Boolean,
): Pair<Drop, DropLine>? {
    val shown = visible.filter { it.id != id }
    val i = shown.indexOfFirst { it.id == rowId }
    if (i < 0) return null
    val row = shown[i]
    if (edge == Edge.CHILD) {
        if (row.depth == 1 || !nestable(row.id)) return null
        return Drop(parent = row.id) to DropLine(row.id, LineEdge.CHILD)
    }
    val top = edge == Edge.TOP
    val line = DropLine(rowId, if (top) LineEdge.TOP else LineEdge.BOTTOM)
    if (row.depth == 1) {
        val parent = row.parentId ?: return null
        if (!nestable(parent)) return null
        val siblings = shown.filter { it.depth == 1 && it.parentId == parent }
        val j = siblings.indexOf(row)
        val drop = if (top) {
            Drop(above = siblings.getOrNull(j - 1)?.id, below = row.id, parent = parent)
        } else {
            Drop(above = row.id, below = siblings.getOrNull(j + 1)?.id, parent = parent)
        }
        return drop to line
    }
    val tops = shown.filter { it.depth == 0 }
    val j = tops.indexOf(row)
    if (top) return Drop(above = tops.getOrNull(j - 1)?.id, below = row.id, parent = "") to line
    val first = shown.getOrNull(i + 1)?.takeIf { it.depth == 1 }
    if (first != null && nestable(row.id)) {
        return Drop(below = first.id, parent = row.id) to DropLine(first.id, LineEdge.TOP)
    }
    val drop = Drop(above = row.id, below = tops.getOrNull(j + 1)?.id, parent = "")
    if (first == null) return drop to line
    var end = i + 1
    while (shown.getOrNull(end + 1)?.depth == 1) end++
    return drop to DropLine(shown[end].id, LineEdge.AFTER)
}

/**
 * In Week (android-calendar): the drop point over the section of [day] ([rows]: its rows) for
 * [task], lifted from the section of [liftedDay]: over row [rowId]'s [edge], read as [dragDrop]
 * reads it; over the section's heading or add row ([rowId] null), the end of [day] (a drop naming
 * no row). A completed task has no target outside [liftedDay]: it never changes day. The line's row
 * is the agenda item to draw it against (weekRowKey, or the add row's key).
 */
fun weekDrop(rows: List<DropRow>, day: LocalDate, liftedDay: LocalDate, task: DropRow, rowId: String?, edge: Edge?): Pair<Drop, DropLine>? {
    if (task.done && day != liftedDay) return null
    if (rowId == null || edge == null) return Drop() to DropLine("a:$day", LineEdge.TOP)
    return dragDrop(rows, task.id, rowId, edge) { p -> mayNest(task, rows.firstOrNull { it.id == p }) }
        ?.let { (drop, line) -> drop to line.copy(rowId = weekRowKey(day, line.rowId)) }
}

/**
 * order.ts keyboardDrop: the drop point of a one-row move of [id] over the visible rows; null where
 * nothing moves. A subtask passes the next visible sibling and stops at the first and last one (it
 * never leaves its parent). A top-level task steps over whole blocks and passes the next top-level
 * row; when that row belongs to another day's group, the drop names only the row crossed into (the
 * core then adopts the viewed day or keeps the near end of the task's group).
 */
fun keyboardDrop(visible: List<DropRow>, id: String, up: Boolean, viewDay: LocalDate): Drop? {
    val row = visible.firstOrNull { it.id == id } ?: return null
    if (row.depth == 1) return siblingDrop(visible, row, up)
    val top = visible.filter { it.depth == 0 }
    val i = top.indexOf(row)
    if (!up) {
        val next = top.getOrNull(i + 1) ?: return null
        if (next.day != row.day) return Drop(below = next.id)
        return Drop(above = next.id, below = top.getOrNull(i + 2)?.id)
    }
    val prev = top.getOrNull(i - 1) ?: return null
    if (prev.day != row.day) return Drop(above = prev.id)
    return Drop(above = top.getOrNull(i - 2)?.id, below = prev.id)
}

/** order.ts siblingDrop: a subtask one visible sibling up or down; null at the first/last sibling. */
private fun siblingDrop(visible: List<DropRow>, row: DropRow, up: Boolean): Drop? {
    val parent = row.parentId
    val siblings = visible.filter { it.depth == 1 && it.parentId == parent }
    val i = siblings.indexOf(row)
    fun sib(j: Int) = siblings.getOrNull(j)?.id
    if (!up) {
        if (sib(i + 1) == null) return null
        return Drop(above = sib(i + 1), below = sib(i + 2), parent = parent)
    }
    if (i == 0) return null
    return Drop(above = sib(i - 2), below = sib(i - 1), parent = parent)
}

/**
 * tree.ts mayNest (a presentation mirror of the core's checkParent/checkSeries): [task] may go under
 * [parent] when it already is its subtask, or the parent is a top-level task that is not done and
 * not [task] itself and [task] isn't pinned.
 */
fun mayNest(task: DropRow, parent: DropRow?): Boolean {
    if (parent == null || parent.id == task.id || parent.depth != 0) return false
    if (task.parentId == parent.id) return true
    return !parent.done && !task.pinned
}

/**
 * The TalkBack moves for row [id] in the view of [viewDay]: Move up/down as keyboardDrop; Make
 * subtask of the top-level row above when mayNest; Move out of parent on a subtask. A presentation
 * heuristic (ADR 0043): a top-level row whose previous top-level row is in another group gets no
 * Move up, since the core keeps it at the near end of its own section, where it already is.
 */
fun rowMoves(visible: List<DropRow>, id: String, viewDay: LocalDate): RowMoves {
    val row = visible.firstOrNull { it.id == id } ?: return RowMoves(null, null, null, false)
    if (row.depth == 1) {
        return RowMoves(
            up = keyboardDrop(visible, id, up = true, viewDay = viewDay),
            down = keyboardDrop(visible, id, up = false, viewDay = viewDay),
            nestUnder = null,
            unnest = true,
        )
    }
    val top = visible.filter { it.depth == 0 }
    val i = top.indexOf(row)
    val prev = top.getOrNull(i - 1)
    val up = if (prev != null && prev.day != row.day) null else keyboardDrop(visible, id, up = true, viewDay = viewDay)
    return RowMoves(
        up = up,
        down = keyboardDrop(visible, id, up = false, viewDay = viewDay),
        nestUnder = prev?.takeIf { mayNest(row, it) }?.id,
        unnest = false,
    )
}

/**
 * True when [drop] would leave task [id] where it is (android-polish AC-10): a presentation mirror of
 * planMove's no-op check (ui/src/lib/order.ts). The task's block is removed from [visible], [drop] is
 * applied, and the shown order and parent are compared with the current ones; parent "" and null both
 * mean top level. Drop() (the end of a day in Week) is in place only when the block is already last
 * among its day's top-level rows. False whenever it can't tell (carried rows of different groups), so
 * a real move never loses its indicator.
 */
fun dropInPlace(visible: List<DropRow>, id: String, drop: Drop): Boolean {
    val i = visible.indexOfFirst { it.id == id }
    if (i < 0) return false
    val row = visible[i]
    val block = if (row.depth == 0) 1 + visible.drop(i + 1).takeWhile { it.depth == 1 }.size else 1
    val rest = visible.filterIndexed { k, _ -> k < i || k >= i + block }
    val parent = drop.parent?.takeIf { it.isNotEmpty() }
    if (row.depth == 1) {
        if (parent != row.parentId) return false
        val siblings = rest.filter { it.depth == 1 && it.parentId == row.parentId }
        val before = visible.subList(0, i).filter { it.depth == 1 && it.parentId == row.parentId }
        val above = before.lastOrNull()?.id
        val below = siblings.getOrNull(before.size)?.id
        // Drop(parent = P) alone (dragDrop's CHILD of P) is the end of P's subtasks.
        if (drop.above == null && drop.below == null) return below == null
        return drop.above == above && drop.below == below
    }
    val tops = rest.filter { it.depth == 0 }
    val before = visible.subList(0, i).filter { it.depth == 0 }
    val above = before.lastOrNull()
    val below = tops.getOrNull(before.size)
    // Carried rows of another group around it: the core decides where the task lands (ADR 0043).
    if (above != null && above.day != row.day || below != null && below.day != row.day) return false
    if (drop.above == null && drop.below == null && drop.parent == null) return below == null
    if (parent != null) return false
    return drop.above == above?.id && drop.below == below?.id
}

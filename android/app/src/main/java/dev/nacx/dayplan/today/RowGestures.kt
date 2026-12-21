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

import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import kotlin.math.abs

/** What the list's gestures report (android-gestures). Positions are in the gesture area's coordinates. */
class ListGestureCallbacks(
    /** The row under [at], or null (no gesture starts there). */
    val rowAt: (at: Offset) -> String?,
    /** A long-press lifted [rowId] for a drag, the finger at [at]. */
    val onLift: (rowId: String, at: Offset) -> Unit = { _, _ -> },
    /** The lifted row's finger moved to [at]. */
    val onDrag: (at: Offset) -> Unit = {},
    /** The lifted row was released: [moved] past the touch slop since the lift, or [cancelled]. */
    val onRelease: (moved: Boolean, cancelled: Boolean) -> Unit = { _, _ -> },
    /** A horizontal swipe of [rowId] is at [dx] from where it started. */
    val onSwipe: (rowId: String, dx: Float) -> Unit = { _, _ -> },
    /** The swipe of [rowId] ended at [dx] ([cancelled]: the gesture was cancelled). */
    val onSwipeEnd: (rowId: String, dx: Float, cancelled: Boolean) -> Unit = { _, _, _ -> },
)

/**
 * The list's one gesture detector (option B's drag, option A's swipes): a long-press on a row lifts
 * it for a drag (its moves no longer scroll the list); a horizontal move past the touch slop before
 * the long-press swipes the row; a vertical move before it, or one the list consumes, is left to
 * the list's scroll; a tap is left to the row's click. One detector for the whole list, not one per
 * row, so a drag survives its row scrolling out of the list's composition (autoscroll).
 */
fun Modifier.listGestures(enabled: Boolean, callbacks: () -> ListGestureCallbacks): Modifier {
    if (!enabled) return this
    return pointerInput(Unit) {
        awaitEachGesture {
            val cb = callbacks()
            // The row's click consumes the down: that's fine, only a consumed move (the list
            // scrolling) hands the gesture to someone else.
            val down = awaitFirstDown(requireUnconsumed = false)
            val row = cb.rowAt(down.position) ?: return@awaitEachGesture
            val slop = viewConfiguration.touchSlop
            var swipe = false
            // Before the long-press: a tap, a scroll or a swipe decides; none of them is consumed here.
            val decided = withTimeoutOrNull(LONG_PRESS_MS) {
                var done = false
                while (!done) {
                    val ev = awaitPointerEvent(PointerEventPass.Main)
                    val ch = ev.changes.firstOrNull { it.id == down.id }
                    val d = ch?.let { it.position - down.position } ?: Offset.Zero
                    when {
                        ch == null || !ch.pressed || (ch.isConsumed && ch.position != ch.previousPosition) -> done = true
                        abs(d.x) > slop && abs(d.x) > abs(d.y) -> { swipe = true; done = true }
                        abs(d.y) > slop -> done = true
                    }
                }
                true
            }
            if (swipe) {
                var dx = 0f
                while (true) {
                    val ev = awaitPointerEvent(PointerEventPass.Initial)
                    val ch = ev.changes.firstOrNull { it.id == down.id }
                    if (ch == null) {
                        cb.onSwipeEnd(row, dx, true)
                        return@awaitEachGesture
                    }
                    ch.consume()
                    dx = ch.position.x - down.position.x
                    if (!ch.pressed) {
                        cb.onSwipeEnd(row, dx, false)
                        return@awaitEachGesture
                    }
                    cb.onSwipe(row, dx)
                }
            }
            if (decided != null) return@awaitEachGesture
            // Lifted: every move is the drag's, so the list doesn't scroll and the row isn't clicked.
            cb.onLift(row, down.position)
            var moved = false
            while (true) {
                val ev = awaitPointerEvent(PointerEventPass.Initial)
                val ch = ev.changes.firstOrNull { it.id == down.id }
                if (ch == null) {
                    cb.onRelease(moved, true)
                    return@awaitEachGesture
                }
                ch.consume()
                if ((ch.position - down.position).getDistance() > slop) moved = true
                if (!ch.pressed) {
                    cb.onRelease(moved, false)
                    return@awaitEachGesture
                }
                cb.onDrag(ch.position)
            }
        }
    }
}

/** How long a press lasts before it lifts the row (design: 400 ms). */
const val LONG_PRESS_MS = 400L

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

import androidx.compose.ui.Modifier

/** What a row's gestures report (android-gestures). */
class RowGestureCallbacks(
    /** A tap, or a long-press released without moving: opens the action sheet. */
    val onOpen: () -> Unit = {},
    /** The long-press lifted the row: the drag starts at [y] (px, in the list's viewport). */
    val onLift: (y: Float) -> Unit = {},
    /** The lifted row moved to ([x], [y]). */
    val onDrag: (x: Float, y: Float) -> Unit = { _, _ -> },
    /** The lifted row was released ([cancelled]: the gesture was cancelled). */
    val onRelease: (cancelled: Boolean) -> Unit = {},
    /** A horizontal swipe committed past the threshold: right ([toEnd]) or left. */
    val onSwipe: (toEnd: Boolean) -> Unit = {},
)

/**
 * One gesture detector per row: a tap opens the sheet; a long-press lifts the row for a drag (and
 * opens the sheet when released without moving); a horizontal swipe past a third of the row's width
 * commits Done (right) or Delete (left); a vertical move before the long-press is left to the list.
 */
fun Modifier.rowGestures(enabled: Boolean, callbacks: RowGestureCallbacks): Modifier = this

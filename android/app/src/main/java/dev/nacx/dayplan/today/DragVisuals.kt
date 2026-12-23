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

import androidx.compose.foundation.layout.Box
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

/** The landing gap's height (android-ui-tweaks D-C): the rows after it slide down this far. */
internal val GAP_HEIGHT = 36.dp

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
internal fun gapShift(order: List<Any>, after: Any?, block: Set<Any>): Set<Any> = emptySet()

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

    fun retarget(shifted: Set<Any>) {}

    suspend fun run() {}

    fun shiftOf(key: Any): Float = 0f
}

/** The lifted task: its title on one line and, for a parent, "+N subtasks". Invisible to TalkBack. Tag DRAG_FLOAT. */
@Composable
internal fun LiftedChip(title: String, subtasks: Int, modifier: Modifier = Modifier) {
    Box(modifier)
}

/** The dashed landing gap; [label] ("→ Subtask of X") for a nest, [indent] for a subtask list. Tag DROP_LINE. */
@Composable
internal fun LandingGap(label: String?, indent: Dp, modifier: Modifier = Modifier) {
    Box(modifier)
}

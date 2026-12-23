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
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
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
 * The drag's landing (android-polish D-A): the target is read this far above the finger, so its
 * indicator (line and dot included) ends above the 48 dp thumb zone with ≥ 4 dp to spare.
 */
internal val READ_GAP = 32.dp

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
    val accent = MaterialTheme.colorScheme.primary
    Surface(
        shape = RoundedCornerShape(10.dp),
        shadowElevation = 8.dp,
        color = MaterialTheme.colorScheme.surface,
        modifier = modifier
            .alpha(0.92f)
            .testTag(TodayTags.DRAG_FLOAT)
            // A picture of the task: TalkBack reads the rows themselves (tests read its texts).
            .semantics { invisibleToUser() },
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.heightIn(min = 52.dp).padding(start = 14.dp, end = 10.dp)) {
            Text(
                text = title,
                fontSize = 16.sp,
                color = MaterialTheme.colorScheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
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

/** The dashed landing gap; [label] ("→ Subtask of X") for a nest, [indent] for a subtask list. Tag DROP_LINE. */
@Composable
internal fun LandingGap(label: String?, indent: Dp, modifier: Modifier = Modifier) {
    Box(modifier)
}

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

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedback
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch
import kotlin.math.abs

// Row swipes (android-gestures option A), shared by Day, Week and the detail's subtasks (ADR 0045):
// right toggles Done, left deletes, past a third of the row's width.

/** How long a released row slides back into place. */
internal const val SWIPE_BACK_MS = 160

/** A row swipe in progress: which row, how far, and whether it is past the threshold. */
@Stable
internal class SwipeState {
    var rowId by mutableStateOf<String?>(null)
        private set
    var dx by mutableFloatStateOf(0f)
    var armed by mutableStateOf(false)

    /** The commit threshold in px: a third of the row's width. */
    var threshold = Float.MAX_VALUE

    fun start(id: String) {
        rowId = id
        armed = false
    }

    fun end() {
        rowId = null
        dx = 0f
        armed = false
    }
}

/**
 * What a swipe reveals behind the row (option A): a full-width green layer with ✓ Done (↺ Not done
 * on a done task) when swiping right, red with Delete when swiping left; the icon pops past the
 * threshold.
 */
@Composable
internal fun SwipeBackground(swipe: SwipeState, done: Boolean, modifier: Modifier = Modifier) {
    val right = swipe.dx > 0
    // On-colours from the theme: ≥ 4.5:1 in both themes (white on these fills isn't).
    val color = if (right) MaterialTheme.extras.swipeDone else MaterialTheme.colorScheme.error
    val onColor = if (right) MaterialTheme.extras.onSwipeDone else MaterialTheme.colorScheme.onError
    val scale by animateFloatAsState(if (swipe.armed) 1.25f else 1f, label = "swipe-icon")
    val label = stringResource(if (!right) R.string.delete_task else if (done) R.string.swipe_not_done else R.string.swipe_done)
    val icon = if (!right) Glyphs.Trash else if (done) Glyphs.Reopen else Glyphs.Tick
    Row(
        modifier = modifier
            .background(color)
            .padding(horizontal = 22.dp)
            .testTag(if (right) TodayTags.SWIPE_DONE else TodayTags.SWIPE_DELETE),
        horizontalArrangement = if (right) Arrangement.Start else Arrangement.End,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        val content = @Composable {
            Icon(icon, contentDescription = null, tint = onColor, modifier = Modifier.size(20.dp).graphicsLayer { scaleX = scale; scaleY = scale })
        }
        if (right) content()
        Text(label, color = onColor, fontSize = 14.sp, fontWeight = FontWeight.Medium, modifier = Modifier.padding(horizontal = 8.dp))
        if (!right) content()
    }
}

/**
 * Follows a swipe of row [id] to [dx] across a row [width] px wide: the threshold is a third of
 * it, and crossing it ticks once.
 */
internal fun SwipeState.follow(id: String, dx: Float, width: Float, haptics: HapticFeedback) {
    threshold = width / 3f
    if (rowId != id) start(id)
    this.dx = dx
    val past = abs(dx) > threshold
    if (past && !armed) HapticTrace.perform(haptics, HapticFeedbackType.GestureThresholdActivate)
    armed = past
}

/**
 * Ends a swipe released at [dx]: past the threshold (and not [cancelled]) it commits at once, with
 * [onCommit] told whether it went right (its result shows the next frame); the row slides back.
 */
internal fun SwipeState.finish(scope: CoroutineScope, dx: Float, cancelled: Boolean, onCommit: (right: Boolean) -> Unit) {
    if (!cancelled && abs(dx) > threshold) {
        EditTiming.released()
        onCommit(dx > 0)
    }
    scope.launch {
        val back = Animatable(dx)
        back.animateTo(0f, tween(SWIPE_BACK_MS)) { this@finish.dx = value }
        end()
    }
}

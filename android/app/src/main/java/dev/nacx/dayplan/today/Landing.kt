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

import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import dev.nacx.dayplan.R
import java.time.LocalDate
import java.time.format.TextStyle

// The pinned landing label (android-polish D-D): while a row is dragged, the header's counts line
// names where it would land ("→ Thu 24 Dec · after P · Wrap the presents"). The lists own the drag
// (DragState is per list), so they publish the landing here and the header reads only this.

/** The landing the lists publish for the header: written on lift, release and target changes, not per move. */
@Stable
class LandingState {
    var dragging by mutableStateOf(false)
    var target by mutableStateOf<LandingTarget?>(null)
}

/** Where a drag would land, in the words' terms. */
sealed interface LandingTarget {
    /** A gap in [day]: after [afterTitle] (null: first), among subtasks when [subtask]; [crossDay]: another day than the lifted one. */
    data class Gap(val day: LocalDate, val crossDay: Boolean, val afterTitle: String?, val subtask: Boolean, val movedTitle: String) : LandingTarget
    data class Child(val parentTitle: String, val movedTitle: String) : LandingTarget
    data class EndOfDay(val day: LocalDate) : LandingTarget
    data class Cell(val day: LocalDate) : LandingTarget
}

/**
 * Pure: the landing of a drag ([drop] and its [line], in [targetDay], lifted from [fromDay]; or the end
 * of a day; or a month [cell], which wins). Null: no target ("Release: no change").
 */
fun landingTarget(
    drop: Drop?,
    line: DropLine?,
    targetDay: LocalDate?,
    fromDay: LocalDate,
    endOfDay: Boolean,
    cell: LocalDate?,
    movedTitle: String,
    titleOf: (String) -> String?,
): LandingTarget? {
    if (cell != null) return LandingTarget.Cell(cell)
    if (drop == null || line == null) return null
    val day = targetDay ?: fromDay
    if (endOfDay) return LandingTarget.EndOfDay(day)
    val parent = drop.parent?.takeIf { it.isNotEmpty() }
    if (line.edge == LineEdge.CHILD && parent != null) return LandingTarget.Child(titleOf(parent).orEmpty(), movedTitle)
    return LandingTarget.Gap(day, crossDay = day != fromDay, afterTitle = drop.above?.let(titleOf), subtask = parent != null, movedTitle = movedTitle)
}

/** The label's words for [target] (resolved here, in the composable, from strings.xml). */
@Composable
fun landingText(target: LandingTarget?, today: LocalDate): String {
    val locale = LocalConfiguration.current.locales[0]
    val dayName = { d: LocalDate -> "${d.dayOfWeek.getDisplayName(TextStyle.SHORT, locale)} ${shortDayDate(d, today, locale)}" }
    return when (target) {
        null -> stringResource(R.string.release_no_change)
        is LandingTarget.Cell -> stringResource(R.string.landing_cell, dayDate(target.day, today, locale))
        is LandingTarget.EndOfDay -> stringResource(R.string.landing_end, dayName(target.day))
        is LandingTarget.Child -> stringResource(R.string.landing_child, target.parentTitle, target.movedTitle)
        is LandingTarget.Gap -> when {
            target.afterTitle == null && target.crossDay -> stringResource(R.string.landing_first_day, dayName(target.day), target.movedTitle)
            target.afterTitle == null -> stringResource(R.string.landing_first, target.movedTitle)
            target.crossDay -> stringResource(R.string.landing_gap_day, dayName(target.day), target.afterTitle, target.movedTitle)
            else -> stringResource(R.string.landing_gap, target.afterTitle, target.movedTitle)
        }
    }
}

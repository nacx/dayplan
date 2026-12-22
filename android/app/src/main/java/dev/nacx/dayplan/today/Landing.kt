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
import androidx.compose.ui.res.stringResource
import dev.nacx.dayplan.R
import java.time.LocalDate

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
): LandingTarget? = null

/** The label's words for [target] (resolved here, in the composable, from strings.xml). */
@Composable
fun landingText(target: LandingTarget?, today: LocalDate): String = stringResource(R.string.release_no_change)

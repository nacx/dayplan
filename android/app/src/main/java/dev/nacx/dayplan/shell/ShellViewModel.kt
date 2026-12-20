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


package dev.nacx.dayplan.shell

import androidx.lifecycle.ViewModel
import dev.nacx.dayplan.core.CoreHolder
import kotlinx.coroutines.flow.StateFlow
import java.time.Clock
import java.time.LocalDate

/**
 * What the shell shows: today's [date], the pending [count] (null until known) and, when the core
 * couldn't open, the [failure] reason.
 */
data class ShellUiState(val date: LocalDate, val count: Int?, val failure: String?)

/** Follows the core's state and today's pending count (WatchPendingCount), resubscribing when it ends. */
class ShellViewModel(
    private val holder: CoreHolder,
    private val clock: Clock = Clock.systemDefaultZone(),
) : ViewModel() {
    /** The screen's state; the count stream runs only while it is collected. */
    val state: StateFlow<ShellUiState> get() = TODO()

    /** Recomputes today's date (the screen resumed). */
    fun onResume() {
        TODO()
    }
}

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

import androidx.lifecycle.ViewModel
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.prefs.LocalPrefs
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.time.Clock
import java.time.LocalDate

/** Follows the core's day view (WatchDay) and the local preferences into the Today screen's state. */
@Suppress("UnusedPrivateProperty", "unused") // contract stub
class TodayViewModel(
    private val holder: CoreHolder,
    private val prefs: LocalPrefs,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
) : ViewModel() {
    /** The screen's state. */
    val state: StateFlow<TodayUiState> = MutableStateFlow(TodayUiState.Starting(LocalDate.now(clock)))

    /** Collapses or expands parent [id]'s subtasks at once, and stores it through the core. */
    fun toggleCollapsed(id: String): Unit = throw NotImplementedError("toggleCollapsed")

    /** Shows or hides completed tasks, and stores the choice. */
    fun toggleShowCompleted(): Unit = throw NotImplementedError("toggleShowCompleted")
}

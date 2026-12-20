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

import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.ui.theme.DayplanTheme
import dev.nacx.dayplan.watchDayFirst
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate

/** Screen states the core can't cheaply stage on a device, and the core's day on the phone. */
@RunWith(AndroidJUnit4::class)
class TodayScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private fun row(id: String) = RowUi(
        id = id, depth = 0, title = "Task $id", status = Status.TODO, priority = Priority.NONE, carriedOver = false,
        blockedByPrerequisite = false, linked = false, hasNotes = false, statusNote = null, cadence = null,
        reminder = null, progress = null,
    )

    // AC-24: a day over the view's cap ends the list with "N more tasks not shown"; the counts
    // cover every task.
    @Test
    fun ac24_aCappedDayEndsWithTheOmittedLine() {
        val state = TodayUiState.Ready(
            day = LocalDate.now(), counts = Counts(open = 5, inProgress = 0, done = 0), showCompleted = false,
            rows = listOf(row("1"), row("2")), omitted = 3,
        )
        compose.setContent { DayplanTheme { TodayScreen(state, {}, {}) } }
        compose.onNodeWithText("3 more tasks not shown").assertExists()
        compose.onNodeWithText("Task 2").assertExists()
    }

    // Go's local zone is UTC on Android: the core's today must be the phone's (the bridge takes
    // the device's zone, ADR 0039).
    @Test
    fun theCoresDayIsThePhonesDay() {
        val day = runBlocking { awaitReady().planner.watchDayFirst().day }
        assertEquals(LocalDate.now(), LocalDate.of(day.year, day.month, day.day))
    }
}

/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan.today

import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate

/**
 * Regression tests of android-calendar's review round 1: in Week, a row of a day other than the
 * shown one can be deleted (with Undo) and moved by TalkBack within its own day.
 */
@RunWith(AndroidJUnit4::class)
class CalendarReviewTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    /** Next week's days other than its shown one (today + 7, where › lands): a day of a non-shown section. */
    private fun otherDayNextWeek(): LocalDate {
        val shown = today().plusWeeks(1)
        return (0L..6L).map { mondayOf(shown).plusDays(it) }.first { it != shown }
    }

    private fun showNextWeek() {
        compose.waitFor("the screen") { runCatching { compose.dateLabel() }.isSuccess }
        compose.showMode(ViewMode.WEEK)
        compose.waitForLabel(weekRange(mondayOf(today())))
        compose.tapNextDay()
        compose.waitForLabel(weekRange(mondayOf(today()).plusWeeks(1)))
    }

    // FX-1: a swipe left deletes a row of another day's section, and Undo brings it back.
    @Test
    fun aRowOfAnotherDaysSectionDeletesWithUndo() {
        val day = otherDayNextWeek()
        val known = listOf("Victor", "Whiskey")
        val v = runBlocking { planner.addOnDay("Victor", day).id }
        runBlocking { planner.addOnDay("Whiskey", day) }
        ActivityScenario.launch(MainActivity::class.java).use {
            showNextWeek()
            compose.waitInSection("Victor", day)
            compose.swipeRow("Victor", known, toEnd = false, fraction = 0.6f)
            compose.waitFor("Victor deleted") { runBlocking { planner.stored(v) } == null }
            compose.waitFor("the Undo snackbar") { compose.hasTag(TodayTags.UNDO) }
            compose.tapUndo()
            compose.waitFor("Victor back") { runBlocking { planner.stored(v) } != null }
            compose.waitInSection("Victor", day)
        }
    }

    // FX-3: TalkBack's Move up on a row of another day's section reorders it within that day.
    @Test
    fun aRowOfAnotherDaysSectionOffersTalkBackMoves() {
        val day = otherDayNextWeek()
        runBlocking {
            planner.addOnDay("Alpha", day)
            planner.addOnDay("Bravo", day)
        }
        ActivityScenario.launch(MainActivity::class.java).use {
            showNextWeek()
            compose.waitInSection("Bravo", day)
            val row = compose.onAllNodes(hasText("Bravo", substring = true)).fetchSemanticsNodes().first()
            val actions = row.config.getOrNull(SemanticsActions.CustomActions).orEmpty()
            val labels = actions.map { it.label }
            assertTrue("Bravo offers no Move up in Week: $labels", labels.any { it == "Move up" })
            assertTrue("Bravo offers no Make subtask of in Week: $labels", labels.any { it.startsWith("Make subtask of") })
            compose.runOnUiThread { actions.first { it.label == "Move up" }.action() }
            compose.waitFor("Bravo above Alpha on $day (stored ${runBlocking { planner.titlesOn(day) }})") {
                runBlocking { planner.titlesOn(day) } == listOf("Bravo", "Alpha")
            }
        }
    }
}

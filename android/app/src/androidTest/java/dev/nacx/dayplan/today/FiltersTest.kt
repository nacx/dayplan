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

import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.day
import dev.nacx.dayplan.link
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.remind.ReminderNote
import dev.nacx.dayplan.remind.SystemUi
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.waitShown
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * The unified filters on the device (README: test/acceptance/unified-filters), against the app's
 * real core: the filter button on the count line, its sheet (Show completed, priority and status
 * chips, Clear), the summary chips under the counts, and "No matching tasks" in Day and in each
 * Week section. Controls are found by their [TodayTags]; rows by their visible title.
 */
@RunWith(AndroidJUnit4::class)
class FiltersTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        grantNotifications()
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
        clearNotifications()
    }

    @After
    fun tearDown() {
        finishActivities()
        clearNotifications()
        clearPrefs()
    }

    private fun showToday(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    /** Matches the node tagged [tag] or a node inside it. */
    private fun inTag(tag: String) = hasTestTag(tag) or hasAnyAncestor(hasTestTag(tag))

    /** The nodes tagged [tag] (unmerged tree). */
    private fun tagged(tag: String): List<SemanticsNode> =
        compose.onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes()

    private fun shown(tag: String): Boolean = tagged(tag).isNotEmpty()

    /** Taps (by its click action) the clickable node tagged [tag], or inside it, once it shows. */
    private fun tap(tag: String) {
        compose.waitFor("$tag shown") { shown(tag) }
        val clickable = compose.onAllNodes(inTag(tag) and SemanticsMatcher.keyIsDefined(SemanticsActions.OnClick), useUnmergedTree = true)
            .fetchSemanticsNodes().firstOrNull()
            ?: throw AssertionError("nothing clickable tagged $tag; the screen reads \"${compose.screenText()}\"")
        compose.onNode(SemanticsMatcher("clickable $tag") { it.id == clickable.id }, useUnmergedTree = true)
            .performSemanticsAction(SemanticsActions.OnClick)
        compose.waitForIdle()
    }

    /** Whether the chip or switch tagged [tag] (or its toggleable inside) is on; null when it says nothing. */
    private fun chosen(tag: String): Boolean? {
        val nodes = compose.onAllNodes(inTag(tag), useUnmergedTree = true).fetchSemanticsNodes()
        for (n in nodes) {
            n.config.getOrNull(SemanticsProperties.ToggleableState)?.let { return it == ToggleableState.On }
            n.config.getOrNull(SemanticsProperties.Selected)?.let { return it }
        }
        return null
    }

    /** Everything the node tagged [tag] and its insides say (texts, descriptions), normalized. */
    private fun says(tag: String): String = norm(
        compose.onAllNodes(inTag(tag), useUnmergedTree = true).fetchSemanticsNodes().flatMap { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
                n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
                listOfNotNull(n.config.getOrNull(SemanticsProperties.StateDescription))
        }.joinToString(" · "),
    )

    /** Opens the filter sheet from the count line's filter button. */
    private fun openFilters() {
        tap(TodayTags.FILTER_BUTTON)
        compose.waitFor("the filter sheet open") { shown(TodayTags.FILTER_SHEET) }
    }

    /** Closes the filter sheet with Back and waits until it is gone. */
    private fun closeFilters() {
        compose.waitForIdle()
        pressBack()
        compose.waitFor("the filter sheet closed") { !shown(TodayTags.FILTER_SHEET) }
    }

    /** Chooses [priorities] and [statuses] in the sheet (each one tap), then closes it. */
    private fun choose(priorities: List<Priority> = emptyList(), statuses: List<Status> = emptyList()) {
        openFilters()
        for (p in priorities) tap(TodayTags.filterPriority(p))
        for (s in statuses) tap(TodayTags.filterStatus(s))
        closeFilters()
    }

    /** Waits until the rows titled [titles] show and those titled [hidden] don't. */
    private fun waitForRows(titles: List<String>, hidden: List<String>) =
        compose.waitFor("rows $titles shown, $hidden hidden") { titles.all { compose.shows(it) } && hidden.none { compose.shows(it) } }

    // AC-15: high shows only the high task; with high deselected, "none" shows only the task without
    // a priority.
    @Test
    fun ac15_thePriorityFilter() {
        runBlocking {
            planner.add("High task", day(), ProtoPriority.PRIORITY_HIGH)
            planner.add("Low task", day(), ProtoPriority.PRIORITY_LOW)
            planner.add("Plain task")
        }
        showToday {
            compose.waitForRow("Plain task")
            choose(priorities = listOf(Priority.HIGH))
            waitForRows(listOf("High task"), listOf("Low task", "Plain task"))

            openFilters()
            tap(TodayTags.filterPriority(Priority.HIGH))
            tap(TodayTags.filterPriority(Priority.NONE))
            assertEquals("high still chosen", false, chosen(TodayTags.filterPriority(Priority.HIGH)))
            assertEquals("none not chosen", true, chosen(TodayTags.filterPriority(Priority.NONE)))
            closeFilters()
            waitForRows(listOf("Plain task"), listOf("High task", "Low task"))
        }
    }

    // AC-16: Waiting for review shows only the review task.
    @Test
    fun ac16_theStatusFilter() {
        runBlocking {
            planner.add("Todo task")
            planner.setPhase(planner.add("Review task").id, Phase.PHASE_WAITING_FOR_REVIEW)
            planner.setPhase(planner.add("Blocked task").id, Phase.PHASE_BLOCKED)
        }
        showToday {
            compose.waitForRow("Blocked task")
            choose(statuses = listOf(Status.REVIEW))
            waitForRows(listOf("Review task"), listOf("Todo task", "Blocked task"))
        }
    }

    // AC-17: the sheet holds Show completed, the four priorities and the seven statuses; with high
    // and Blocked chosen, Day and Week show the summary chips and the button's badge without opening
    // anything.
    @Test
    fun ac17_theFiltersAreInOnePlaceAndVisible() {
        runBlocking {
            planner.setPhase(planner.add("High blocked", day(), ProtoPriority.PRIORITY_HIGH).id, Phase.PHASE_BLOCKED)
            planner.add("Low task", day(), ProtoPriority.PRIORITY_LOW)
        }
        showToday {
            compose.waitForRow("Low task")
            assertFalse("a summary chip shows with no filter", shown(TodayTags.summaryPriority(Priority.HIGH)))
            openFilters()
            assertTrue("no Show completed in the sheet", shown(TodayTags.FILTER_SHOW_COMPLETED))
            for (p in Priority.entries) assertTrue("no $p chip in the sheet", shown(TodayTags.filterPriority(p)))
            for (s in Status.entries) assertTrue("no $s chip in the sheet", shown(TodayTags.filterStatus(s)))
            tap(TodayTags.filterPriority(Priority.HIGH))
            tap(TodayTags.filterStatus(Status.BLOCKED))
            closeFilters()

            waitForRows(listOf("High blocked"), listOf("Low task"))
            compose.waitFor("Day's summary chips") {
                shown(TodayTags.summaryPriority(Priority.HIGH)) && shown(TodayTags.summaryStatus(Status.BLOCKED))
            }
            assertTrue("the filter button's badge doesn't count 2: \"${says(TodayTags.FILTER_BUTTON)}\"", Regex("(^|\\D)2(\\D|$)").containsMatchIn(says(TodayTags.FILTER_BUTTON)))

            compose.showMode(ViewMode.WEEK)
            compose.waitFor("Week's summary chips") {
                shown(TodayTags.summaryPriority(Priority.HIGH)) && shown(TodayTags.summaryStatus(Status.BLOCKED))
            }
            assertTrue("no filter button in Week", shown(TodayTags.FILTER_BUTTON))
        }
    }

    // AC-18: with high, Blocked and show completed on, Clear leaves no filter and show completed on.
    @Test
    fun ac18_oneActionClearsTheFilters() {
        runBlocking {
            planner.setPhase(planner.add("High blocked", day(), ProtoPriority.PRIORITY_HIGH).id, Phase.PHASE_BLOCKED)
            planner.add("Low task", day(), ProtoPriority.PRIORITY_LOW)
            planner.complete(planner.add("Done task").id)
        }
        showToday {
            compose.waitForRow("Low task")
            openFilters()
            tap(TodayTags.FILTER_SHOW_COMPLETED)
            compose.waitFor("show completed on") { chosen(TodayTags.FILTER_SHOW_COMPLETED) == true }
            tap(TodayTags.filterPriority(Priority.HIGH))
            tap(TodayTags.filterStatus(Status.BLOCKED))
            tap(TodayTags.FILTER_CLEAR)
            compose.waitFor("nothing chosen") {
                chosen(TodayTags.filterPriority(Priority.HIGH)) == false && chosen(TodayTags.filterStatus(Status.BLOCKED)) == false
            }
            assertEquals("show completed after Clear", true, chosen(TodayTags.FILTER_SHOW_COMPLETED))
            closeFilters()
            waitForRows(listOf("High blocked", "Low task", "Done task"), emptyList())
            assertFalse("a summary chip after Clear", shown(TodayTags.summaryPriority(Priority.HIGH)) || shown(TodayTags.summaryStatus(Status.BLOCKED)))
        }
    }

    // AC-18: a summary chip's ✕ drops its value; the other stays.
    @Test
    fun ac18_aSummaryChipDropsItsValue() {
        runBlocking {
            planner.setPhase(planner.add("High blocked", day(), ProtoPriority.PRIORITY_HIGH).id, Phase.PHASE_BLOCKED)
            planner.add("High task", day(), ProtoPriority.PRIORITY_HIGH)
            planner.add("Low task", day(), ProtoPriority.PRIORITY_LOW)
        }
        showToday {
            compose.waitForRow("Low task")
            choose(listOf(Priority.HIGH), listOf(Status.BLOCKED))
            waitForRows(listOf("High blocked"), listOf("High task", "Low task"))

            tap(TodayTags.summaryStatus(Status.BLOCKED))
            waitForRows(listOf("High blocked", "High task"), listOf("Low task"))
            assertTrue("the high chip went too", shown(TodayTags.summaryPriority(Priority.HIGH)))
            assertFalse("the Blocked chip stayed", shown(TodayTags.summaryStatus(Status.BLOCKED)))
        }
    }

    // AC-19: under high, the week agenda shows only high tasks and a day with none reads
    // "No matching tasks".
    @Test
    fun ac19_theWeekAgendaFiltersEachDay() {
        runBlocking {
            planner.add("High today", day(), ProtoPriority.PRIORITY_HIGH)
            planner.add("Low today", day(), ProtoPriority.PRIORITY_LOW)
        }
        showToday {
            compose.waitForRow("Low today")
            choose(priorities = listOf(Priority.HIGH))
            compose.showMode(ViewMode.WEEK)
            waitForRows(listOf("High today"), listOf("Low today"))
            compose.waitFor("a day reading \"No matching tasks\"") {
                compose.onAllNodes(hasText("No matching tasks"), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
            }
        }
    }

    // AC-23: with no task matching, Day reads "No matching tasks".
    @Test
    fun ac23_anEmptyResultReadsNoMatchingTasks() {
        runBlocking { planner.add("Todo task") }
        showToday {
            compose.waitForRow("Todo task")
            choose(statuses = listOf(Status.BLOCKED))
            compose.waitForRow("Todo task", shown = false)
            compose.waitFor("Day's \"No matching tasks\"") { shown(TodayTags.NO_MATCHES) }
            assertTrue("the line doesn't read \"No matching tasks\": \"${says(TodayTags.NO_MATCHES)}\"", says(TodayTags.NO_MATCHES).contains("no matching tasks"))
        }
    }

    // AC-7 (on screen): each chip shows its count: Blocked 2 (one by a link), To do 2.
    @Test
    fun ac7_theChipsShowTheirCounts() {
        runBlocking {
            val a = planner.add("Write report").id
            val b = planner.add("Get the data").id
            planner.link(a, b)
            planner.setPhase(planner.add("Deploy").id, Phase.PHASE_BLOCKED)
        }
        showToday {
            compose.waitForRow("Deploy")
            openFilters()
            compose.waitFor("Blocked's count 2: \"${says(TodayTags.filterStatus(Status.BLOCKED))}\"") {
                Regex("(^|\\D)2(\\D|$)").containsMatchIn(says(TodayTags.filterStatus(Status.BLOCKED)))
            }
            assertTrue("To do's count isn't 2: \"${says(TodayTags.filterStatus(Status.TODO))}\"", Regex("(^|\\D)2(\\D|$)").containsMatchIn(says(TodayTags.filterStatus(Status.TODO))))
            tap(TodayTags.filterStatus(Status.BLOCKED))
            closeFilters()
            waitForRows(listOf("Write report", "Deploy"), listOf("Get the data"))
        }
    }

    // AC-21 (on screen): under Blocked, the To do parent shows with only its Blocked subtask.
    @Test
    fun ac21_aContextParentWithItsMatchingSubtask() {
        runBlocking {
            val p = planner.add("Release").id
            planner.setPhase(planner.addSub(p, "Tag build").id, Phase.PHASE_BLOCKED)
            planner.addSub(p, "Write notes")
            planner.add("Budget")
        }
        showToday {
            compose.waitForRow("Write notes")
            choose(statuses = listOf(Status.BLOCKED))
            waitForRows(listOf("Release", "Tag build"), listOf("Write notes", "Budget"))
            compose.showMode(ViewMode.WEEK)
            waitForRows(listOf("Release", "Tag build"), listOf("Write notes", "Budget"))
        }
    }

    // AC-14: high, Blocked and show completed on; the next launch has no filter and show completed on.
    @Test
    fun ac14_theFiltersAreNotKeptShowCompletedIs() {
        runBlocking {
            planner.setPhase(planner.add("High blocked", day(), ProtoPriority.PRIORITY_HIGH).id, Phase.PHASE_BLOCKED)
            planner.add("Low task", day(), ProtoPriority.PRIORITY_LOW)
            planner.complete(planner.add("Done task").id)
        }
        showToday {
            compose.waitForRow("Low task")
            openFilters()
            tap(TodayTags.FILTER_SHOW_COMPLETED)
            tap(TodayTags.filterPriority(Priority.HIGH))
            tap(TodayTags.filterStatus(Status.BLOCKED))
            closeFilters()
            waitForRows(listOf("High blocked"), listOf("Low task", "Done task"))
        }
        finishActivities()
        showToday {
            waitForRows(listOf("High blocked", "Low task", "Done task"), emptyList())
            assertFalse("a summary chip after the restart", shown(TodayTags.summaryPriority(Priority.HIGH)) || shown(TodayTags.summaryStatus(Status.BLOCKED)))
            openFilters()
            assertEquals("show completed after the restart", true, chosen(TodayTags.FILTER_SHOW_COMPLETED))
            assertEquals("high after the restart", false, chosen(TodayTags.filterPriority(Priority.HIGH)))
        }
    }

    // AC-24: under Blocked, a tap on To do task T's reminder clears the filters and T shows.
    @Test
    fun ac24_aReminderTapClearsHidingFilters() {
        val id = runBlocking {
            planner.setPhase(planner.add("Blocked task").id, Phase.PHASE_BLOCKED)
            planner.add("Call the bank").id
        }
        showToday {
            compose.waitForRow("Call the bank")
            choose(statuses = listOf(Status.BLOCKED))
            compose.waitForRow("Call the bank", shown = false)

            app().notifications.post(
                ReminderNote(id, "Call the bank", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false),
                Instant.now(),
            )
            waitShown("the notification", id)
            SystemUi.tapNotification("Call the bank")
            compose.waitForRow("Call the bank")
            compose.waitFor("the filters cleared") { !shown(TodayTags.summaryStatus(Status.BLOCKED)) }
            compose.waitForRow("Blocked task") // every filter cleared, not only the one hiding T
        }
    }
}

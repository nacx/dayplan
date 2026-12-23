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

import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.YearMonth

/**
 * TalkBack semantics and motion of the Android calendar (README: test/acceptance/android-calendar):
 * what an accessibility service reads and runs (the view switch, the date button, ‹ › in Week and
 * over the grid, Week headings, month cells, the rows' "Move to day…" action, the polite period
 * announcements), and the screen with Android's "Remove animations" on. TalkBack itself (focus,
 * speech) is a human check on the AVD. An a11y assertion reads the node's own description where
 * TalkBack gets it (the merged node of a control).
 */
@RunWith(AndroidJUnit4::class)
class CalendarA11yTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun launch(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    private val today: LocalDate get() = today()
    private val monday: LocalDate get() = mondayOf(today())

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    /** What the merged control tagged [tag] says: its description, texts, state and click label. */
    private fun control(tag: String): String = compose.onNode(hasTestTag(tag)).fetchSemanticsNode().said()

    /** Whether the node is stated selected (the Selected property, or a state description saying so). */
    private fun SemanticsNode.isSelected(): Boolean? =
        config.getOrNull(SemanticsProperties.Selected)
            ?: config.getOrNull(SemanticsProperties.StateDescription)?.let { norm(it) }?.let { if (it.contains("not selected")) false else if (it.contains("selected")) true else null }

    /** What every polite live region on screen says (merged tree). */
    private fun politeTexts(): List<String> =
        compose.onAllNodes(SemanticsMatcher.expectValue(SemanticsProperties.LiveRegion, LiveRegionMode.Polite)).fetchSemanticsNodes().map { it.said() }

    /** The merged row node of [title] (one TalkBack item, with the row's actions). */
    private fun rowNode(title: String): SemanticsNode =
        compose.onAllNodes(hasText(title) and SemanticsMatcher.keyIsDefined(SemanticsActions.CustomActions)).fetchSemanticsNodes().singleOrNull()
            ?: throw AssertionError("no single row \"$title\" with custom actions in the merged tree")

    private fun actions(title: String): List<CustomAccessibilityAction> = rowNode(title).config.getOrNull(SemanticsActions.CustomActions).orEmpty()

    private fun labels(title: String): List<String> = actions(title).map { norm(it.label) }

    // AC-22: the view switch reads "Day view" / "Week view" with the selected one stated; the date
    // reads as a button "Show month", then "Hide month" once the grid shows.
    @Test
    fun ac22_theSwitchAndTheDateAreNamed() {
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            val day = compose.tabNode(ViewMode.DAY)
            val week = compose.tabNode(ViewMode.WEEK)
            assertTrue("the Day option says \"${day.said()}\"", day.said().contains("day view"))
            assertTrue("the Week option says \"${week.said()}\"", week.said().contains("week view"))
            assertEquals("the Day option's selection in Day", true, day.isSelected())
            assertEquals("the Week option's selection in Day", false, week.isSelected())
            compose.showMode(ViewMode.WEEK)
            compose.waitFor("the Week option selected") { compose.tabNode(ViewMode.WEEK).isSelected() == true }
            assertEquals("the Day option's selection in Week", false, compose.tabNode(ViewMode.DAY).isSelected())

            val date = compose.onNode(dateButton).fetchSemanticsNode()
            assertEquals("the date's role", Role.Button, date.config.getOrNull(SemanticsProperties.Role))
            assertTrue("the folded date says \"${date.said()}\"", date.said().contains("show month"))
            compose.tapDate()
            compose.waitFor("the date says Hide month") { compose.onNode(dateButton).fetchSemanticsNode().said().contains("hide month") }
        }
    }

    // AC-22: in Week, ‹ › read "Previous week" / "Next week", and with the grid open "Previous
    // month" / "Next month"; a week change and a month change are announced politely by name.
    @Test
    fun ac22_stepsAreNamedAndAnnounced() {
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            compose.showMode(ViewMode.WEEK)
            compose.waitForLabel(weekRange(monday))
            assertTrue("‹ in Week: \"${control(TodayTags.PREV_DAY)}\"", control(TodayTags.PREV_DAY).contains("previous week"))
            assertTrue("› in Week: \"${control(TodayTags.NEXT_DAY)}\"", control(TodayTags.NEXT_DAY).contains("next week"))

            compose.tapNextDay()
            val next = norm(weekRange(monday.plusWeeks(1)))
            compose.waitFor("a polite announcement of the next week \"$next\" (live regions: ${politeTexts()})") { politeTexts().any { it.contains(next) } }

            compose.tapDate()
            compose.waitFor("the grid") { compose.anyGrid() }
            assertTrue("‹ over the grid: \"${control(TodayTags.PREV_DAY)}\"", control(TodayTags.PREV_DAY).contains("previous month"))
            assertTrue("› over the grid: \"${control(TodayTags.NEXT_DAY)}\"", control(TodayTags.NEXT_DAY).contains("next month"))
            val shownMonth = YearMonth.from(monday.plusWeeks(1))
            compose.tapNextDay()
            val name = norm(monthLabel(shownMonth.plusMonths(1), locale))
            compose.waitFor("a polite announcement of \"$name\" (live regions: ${politeTexts()})") { politeTexts().any { it.contains(name) } }
        }
    }

    // AC-22: Week day headings are headings that read their weekday, date, "today" on today and
    // the open count; a month cell reads e.g. "Wednesday 23 December, 2 unfinished tasks", plus
    // "today" or "selected".
    @Test
    fun ac22_headingsAndCellsRead() {
        // A later day: Bravo and Charlie on an earlier one would also count under today (carried).
        val later = laterDaysThisWeek()
        assumeTrue("needs a day after today in this week (today is Sunday)", later.isNotEmpty())
        val other = later.last()
        add("Alpha")
        add("Bravo", other)
        val c = add("Charlie", other)
        runBlocking { planner.setPhase(c, Phase.PHASE_DOING) }
        launch {
            compose.waitForRow("Alpha")
            compose.showMode(ViewMode.WEEK)
            compose.waitForLabel(weekRange(monday))
            for (d in listOf(today, other)) {
                compose.scrollToHeading(d)
                val heading = compose.onAllNodes(SemanticsMatcher.keyIsDefined(SemanticsProperties.Heading)).fetchSemanticsNodes()
                    .firstOrNull { namesDay(it.said(), d) } ?: throw AssertionError("no heading node naming $d")
                val says = heading.said()
                assertEquals("the heading of $d says today: \"$says\"", d == today, mentions(says, "today"))
                val open = if (d == today) 1 else 2
                assertTrue("the heading of $d doesn't read \"$open open\": \"$says\"", says.contains("$open open"))
            }

            compose.tapDate()
            compose.waitFor("the grid") { compose.cellShown(other) }
            val cell = norm(longDay(other, locale))
            val says = compose.cellSays(other)
            assertTrue("the cell of $other reads \"$says\", want \"$cell, 2 unfinished tasks\"", says.startsWith("$cell, 2 unfinished tasks"))
            assertTrue("today's cell doesn't say today: \"${compose.cellSays(today)}\"", mentions(compose.cellSays(today), "today"))
            assertTrue("today's cell (the shown day) doesn't say selected: \"${compose.cellSays(today)}\"", mentions(compose.cellSays(today), "selected"))
            assertTrue("today's cell doesn't read 1 unfinished task: \"${compose.cellSays(today)}\"", compose.cellSays(today).contains("1 unfinished task"))
        }
    }

    // AC-22: each open row offers the custom action "Move to day…" (a completed one doesn't); run,
    // it shows the month grid, and a picked day moves the task.
    @Test
    fun ac22_openRowsOfferMoveToDay() {
        val target = monthGrid(YearMonth.now()).last { it != today }
        val a = add("Alpha")
        runBlocking { planner.addSub(a, "Alpha one") }
        add("Kilo").also { runBlocking { planner.complete(it) } }
        launch {
            compose.waitForRow("Alpha")
            compose.tapDone()
            compose.waitForRow("Kilo")
            for (t in listOf("Alpha", "Alpha one")) {
                assertTrue("\"$t\" offers no Move to day…: ${labels(t)}", labels(t).any { it.startsWith("move to day") })
            }
            assertFalse("the completed Kilo offers Move to day…: ${labels("Kilo")}", labels("Kilo").any { it.startsWith("move to day") })

            val action = actions("Alpha").first { norm(it.label).startsWith("move to day") }
            compose.runOnUiThread { action.action() }
            compose.waitFor("the month grid of Move to day…") { compose.cellShown(target) }
            compose.tapCell(target)
            compose.waitFor("Alpha moved to $target") { runBlocking { planner.stored(a) }?.day == dev.nacx.dayplan.day(offsetOf(target)) }
        }
    }

    // AC-23: with Android's animations off, the grid unfolds and folds, a week and a month step,
    // and Day ↔ Week switch with no motion: on the first frame the result shows, it is already
    // where it settles.
    @Test
    fun ac23_withAnimationsOffChangesAreInstant() {
        add("Alpha")
        add("Next week one", monday.plusWeeks(1).plusDays(2))
        val scales = listOf("animator_duration_scale", "transition_animation_scale", "window_animation_scale")
        val saved = scales.associateWith { shell("settings get global $it").trim() }
        try {
            for (s in scales) shell("settings put global $s 0")
            launch {
                compose.waitForRow("Alpha")
                compose.mainClock.autoAdvance = false
                try {
                    // The grid unfolds and folds.
                    compose.tapDate()
                    firstFrame("the grid") { compose.cellShown(today) }
                    stillAfterASecond(listOf("Alpha")) { compose.cell(today).boundsInRoot }
                    compose.tapDate()
                    firstFrame("the grid folded") { !compose.cellShown(today) }
                    stillAfterASecond(listOf("Alpha"))

                    // Day → Week.
                    compose.showMode(ViewMode.WEEK)
                    firstFrame("the week") { compose.heading(today) != null }
                    stillAfterASecond(listOf("Alpha")) { compose.heading(today)!!.boundsInRoot }

                    // A week step.
                    compose.tapNextDay()
                    firstFrame("the next week") { compose.shows("Next week one") }
                    assertFalse("this week's row still drawn with the next week's", compose.shows("Alpha"))
                    stillAfterASecond(listOf("Next week one"))
                    compose.tapPreviousDay()
                    firstFrame("this week again") { compose.shows("Alpha") }

                    // A month step.
                    compose.tapDate()
                    firstFrame("the grid in Week") { compose.cellShown(today) }
                    val next = YearMonth.now().plusMonths(1).atDay(15)
                    compose.tapNextDay()
                    firstFrame("the next month") { compose.cellShown(next) }
                    assertFalse("this month's cells still drawn with the next month's", compose.cellShown(YearMonth.now().atDay(15)))
                    stillAfterASecond(emptyList()) { compose.cell(next).boundsInRoot }
                    compose.tapDate()
                    firstFrame("the grid folded in Week") { !compose.cellShown(next) }

                    // Week → Day.
                    compose.showMode(ViewMode.DAY)
                    firstFrame("Day") { compose.heading(today) == null && compose.shows("Alpha") }
                    stillAfterASecond(listOf("Alpha"))
                } finally {
                    compose.mainClock.autoAdvance = true
                }
            }
        } finally {
            for ((s, v) in saved) shell(if (v == "null" || v.isEmpty()) "settings delete global $s" else "settings put global $s $v")
        }
    }

    /** Advances the paused test clock one frame at a time until [ok] (real-time bound for the core's answer). */
    private fun firstFrame(what: String, timeoutMs: Long = 10_000, ok: () -> Boolean) {
        val deadline = System.currentTimeMillis() + timeoutMs
        while (!ok()) {
            assertTrue("$what never drawn within $timeoutMs ms", System.currentTimeMillis() < deadline)
            compose.mainClock.advanceTimeByFrame()
            Thread.sleep(5)
        }
    }

    /** Fails unless the rows [titles] (and [extra]'s bounds) are at the same place after a second of frames (no motion left). */
    private fun stillAfterASecond(titles: List<String>, extra: (() -> androidx.compose.ui.geometry.Rect)? = null) {
        val before = titles.map { compose.titleNode(it)?.boundsInRoot } to extra?.invoke()
        assertTrue("rows not drawn at the first frame: ${titles.zip(before.first)}", before.first.all { it != null })
        compose.mainClock.advanceTimeBy(1_000)
        val after = titles.map { compose.titleNode(it)?.boundsInRoot } to extra?.invoke()
        assertEquals("the places at the first frame vs a second later (motion with animations off)", before, after)
    }
}

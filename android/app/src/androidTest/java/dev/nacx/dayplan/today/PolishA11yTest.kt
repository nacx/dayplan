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

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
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
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.YearMonth
import java.time.format.TextStyle

/**
 * TalkBack semantics and motion of android-polish (README: test/acceptance/android-polish): what an
 * accessibility service reads (the merged tree: the date button's full spoken date, the view
 * switch's two named options with their selection, the "Go to today" button, the rows' move actions
 * during a drag, and the drag's landing label as a polite live region), and the screen with Android's
 * "Remove animations" on (the lift, a target change, the view switch and the Today control's
 * appearance show with no motion). TalkBack itself (focus, speech) is a human check on the AVD.
 */
@RunWith(AndroidJUnit4::class)
class PolishA11yTest {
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

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    /** Whether the node is stated selected (the Selected property, or a state description saying so). */
    private fun SemanticsNode.isSelected(): Boolean? =
        config.getOrNull(SemanticsProperties.Selected)
            ?: config.getOrNull(SemanticsProperties.StateDescription)?.let { norm(it) }?.let { if (it.contains("not selected")) false else if (it.contains("selected")) true else null }

    /** The merged row node of [title] (one TalkBack item, with the row's actions). */
    private fun rowNode(title: String): SemanticsNode =
        compose.onAllNodes(hasText(title) and SemanticsMatcher.keyIsDefined(SemanticsActions.CustomActions)).fetchSemanticsNodes().singleOrNull()
            ?: throw AssertionError("no single row \"$title\" with custom actions in the merged tree")

    private fun actions(title: String): List<CustomAccessibilityAction> = rowNode(title).config.getOrNull(SemanticsActions.CustomActions).orEmpty()

    private fun labels(title: String): List<String> = actions(title).map { norm(it.label) }

    // AC-4: at 360 dp and font scale 1.5, Day on a day of another year whose visible date is a shorter
    // form: the date button's spoken label has the full weekday, day, month and year, and still reads
    // "Show month", then "Hide month" once the grid shows.
    @Test
    fun ac4_theDatesSpokenLabelIsComplete() {
        val day = LocalDate.of(today.year + 1, 9, 27)
        add("Alpha")
        withScreen(360, 1.5f) {
            launch {
                compose.waitForRow("Alpha")
                compose.tapDate()
                compose.waitFor("the grid") { compose.dateSays().contains("hide month") }
                repeat(30) {
                    if (compose.gridShows(YearMonth.from(day))) return@repeat
                    compose.tapNextDay()
                    compose.waitForIdle()
                }
                compose.waitForGrid(YearMonth.from(day))
                compose.tapCell(day)
                compose.waitForDateNamed(day)
                val visible = compose.dateLabel()
                assertNotEquals("the visible date isn't a shorter form at 360 dp / 1.5", norm(dayDate(day, today, locale)), visible)
                val said = compose.dateSays()
                val weekday = norm(day.dayOfWeek.getDisplayName(TextStyle.FULL, locale))
                val month = norm(day.month.getDisplayName(TextStyle.FULL, locale))
                assertTrue("the date says \"$said\": no full weekday $weekday", mentions(said, weekday))
                assertTrue("the date says \"$said\": no day ${day.dayOfMonth}", Regex("(^|\\D)${day.dayOfMonth}(\\D|$)").containsMatchIn(said))
                assertTrue("the date says \"$said\": no full month $month", mentions(said, month))
                assertTrue("the date says \"$said\": no year ${day.year}", said.contains("${day.year}"))
                assertTrue("the folded date says \"$said\", not Show month", said.contains("show month"))
                compose.tapDate()
                compose.waitFor("the date says Hide month") { compose.dateSays().contains("hide month") }
                assertTrue("the open date lost its full label: \"${compose.dateSays()}\"", mentions(compose.dateSays(), month) && compose.dateSays().contains("${day.year}"))
            }
        }
    }

    // AC-15: the switch is two options read "Day view" / "Week view" with the selected one stated
    // (android-calendar AC-22); the Today control reads as a button "Go to today".
    @Test
    fun ac15_theSwitchAndTodayAreNamed() {
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            assertEquals("Day view options", 1, compose.onAllNodes(viewTab(ViewMode.DAY)).fetchSemanticsNodes().size)
            assertEquals("Week view options", 1, compose.onAllNodes(viewTab(ViewMode.WEEK)).fetchSemanticsNodes().size)
            val day = compose.onNode(hasTestTag(TodayTags.VIEW_DAY)).fetchSemanticsNode()
            val week = compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).fetchSemanticsNode()
            assertTrue("the Day option says \"${day.said()}\"", day.said().contains("day view"))
            assertTrue("the Week option says \"${week.said()}\"", week.said().contains("week view"))
            assertEquals("the Day option's selection in Day", true, day.isSelected())
            assertEquals("the Week option's selection in Day", false, week.isSelected())
            compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).performClick()
            compose.waitFor("the Week option selected") { compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).fetchSemanticsNode().isSelected() == true }
            assertEquals("the Day option's selection in Week", false, compose.onNode(hasTestTag(TodayTags.VIEW_DAY)).fetchSemanticsNode().isSelected())

            compose.tapNextDay()
            compose.waitFor("the Today control") { compose.todayPillShown() }
            val control = compose.onNode(hasTestTag(TodayTags.TODAY_PILL)).fetchSemanticsNode()
            assertEquals("the Today control's role", Role.Button, control.config.getOrNull(SemanticsProperties.Role))
            assertTrue("the Today control says \"${control.said()}\"", control.said().contains("go to today"))
        }
    }

    // AC-15: during a drag, the rows' TalkBack move actions are unchanged, and they still move rows
    // after it.
    @Test
    fun ac15_moveActionsAreUnchangedDuringADrag() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        for (t in known) add(t)
        launch {
            compose.waitForRow("Charlie")
            val before = known.associateWith { labels(it) }
            assertTrue("Alpha offers no Move down: ${before["Alpha"]}", before.getValue("Alpha").any { it.startsWith("move down") })
            val ra = compose.rowBounds("Alpha", known)
            val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
            FrameDrag(compose).run {
                lift(compose.grabPoint("Bravo"))
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 12)
                hold(10)
                for (t in listOf("Alpha", "Charlie")) assertEquals("$t's actions during a drag", before.getValue(t), labels(t))
                moveTo(header, 12)
                hold(4)
            }
            compose.waitFor("the drag ended") { !compose.hasTag(TodayTags.DRAG_FLOAT) }
            for (t in known) assertEquals("$t's actions after the drag", before.getValue(t), labels(t))
            val down = actions("Alpha").first { norm(it.label).startsWith("move down") }
            compose.runOnUiThread { down.action() }
            compose.waitFor("Alpha moved down") { runBlocking { planner.todayTitles() } == listOf("Bravo", "Alpha", "Charlie") }
        }
    }

    /** The landing label (TodayTags.LANDING, merged), or null when it isn't shown. */
    private fun landing(): SemanticsNode? = compose.onAllNodes(hasTestTag(TodayTags.LANDING)).fetchSemanticsNodes().firstOrNull()

    // AC-15 (design: the pinned landing label): during a drag the counts line names the landing in words
    // as a polite live region ("→ Subtask of Alpha · Bravo", "→ first · Bravo", "Release: no change"),
    // and the counts come back after the release.
    @Test
    fun ac15_theLandingIsNamedPolitely() {
        val known = listOf("Alpha", "Bravo")
        for (t in known) add(t)
        launch {
            compose.waitForRow("Bravo")
            val ra = compose.rowBounds("Alpha", known)
            val rb = compose.rowBounds("Bravo", known)
            val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
            fun says(what: String, text: String) {
                val node = landing() ?: throw AssertionError("$what: no landing label: \"${compose.screenText()}\"")
                assertEquals("$what: the landing label's live region", LiveRegionMode.Polite, node.config.getOrNull(SemanticsProperties.LiveRegion))
                assertEquals("$what: the landing label", norm(text), node.said())
            }
            FrameDrag(compose).run {
                lift(compose.grabPoint("Bravo"))
                moveTo(compose.fingerFor(Offset(rb.left + rb.width * 0.85f, rb.top + rb.height * 0.3f)), 12)
                hold(10)
                says("over Alpha's nest zone", "→ Subtask of Alpha · Bravo")
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 12)
                hold(10)
                says("over the first gap", "→ first · Bravo")
                moveTo(header, 12)
                hold(10)
                says("over the header", "Release: no change")
                assertTrue("the counts show during the drag", compose.counts() == null)
            }
            compose.waitFor("the landing label gone after the release") { landing() == null }
            compose.waitForCounts(2, 0, 0)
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

    /** Fails unless [area] ([what]) is at the same place and drawn the same after a second of frames (no motion, no fade). */
    private fun stillAfterASecond(what: String, area: () -> Rect) {
        val bounds = area()
        val colour = compose.meanColor(bounds)
        compose.mainClock.advanceTimeBy(1_000)
        assertEquals("$what's place at its first frame vs a second later (motion with animations off)", bounds, area())
        val later = compose.meanColor(bounds)
        assertTrue("$what drawn differently at its first frame and a second later (${colour.toList()} vs ${later.toList()}): it animates with animations off", colorDistance(colour, later) <= 1.5f)
    }

    private fun tagBounds(tag: String): Rect = compose.onNodeWithTagUnmerged(tag).fetchSemanticsNode().boundsInRoot

    // AC-16: with Android's animations off, the Today control's appearance, the Day/Week switch, a lift
    // (the card at its place) and a target change (the line, and the card making room) show with no
    // animation: on the first frame they show, they are already where and as they settle.
    @Test
    fun ac16_withAnimationsOffChangesAreInstant() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        for (t in known) add(t)
        val scales = listOf("animator_duration_scale", "transition_animation_scale", "window_animation_scale")
        val saved = scales.associateWith { shell("settings get global $it").trim() }
        try {
            for (s in scales) shell("settings put global $s 0")
            launch {
                compose.waitForRow("Charlie")
                compose.mainClock.autoAdvance = false
                try {
                    // The Today control appears.
                    compose.tapNextDay()
                    firstFrame("the Today control") { compose.todayPillShown() }
                    stillAfterASecond("the Today control") { tagBounds(TodayTags.TODAY_PILL) }
                    compose.tapToday()
                    firstFrame("today again") { !compose.todayPillShown() && compose.shows("Charlie") }

                    // Day → Week and back: the switch's selection.
                    val switch = { tagBounds(TodayTags.VIEW_DAY).let { d -> tagBounds(TodayTags.VIEW_WEEK).let { w -> Rect(minOf(d.left, w.left), minOf(d.top, w.top), maxOf(d.right, w.right), maxOf(d.bottom, w.bottom)) } } }
                    compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).performClick()
                    firstFrame("Week selected") { compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).fetchSemanticsNode().config.getOrNull(SemanticsProperties.Selected) == true && compose.heading(today) != null }
                    stillAfterASecond("the switch in Week", switch)
                    compose.onNode(hasTestTag(TodayTags.VIEW_DAY)).performClick()
                    firstFrame("Day selected") { compose.onNode(hasTestTag(TodayTags.VIEW_DAY)).fetchSemanticsNode().config.getOrNull(SemanticsProperties.Selected) == true && compose.heading(today) == null }
                    stillAfterASecond("the switch in Day", switch)
                } finally {
                    compose.mainClock.autoAdvance = true
                }

                // The lift and a target change.
                compose.waitForRow("Charlie")
                val list = compose.onNodeWithTagUnmerged(TodayTags.LIST)
                val origin = compose.listBounds().topLeft
                val grab = compose.grabPoint("Charlie")
                val ra = compose.rowBounds("Alpha", known)
                val gap = compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f))
                compose.mainClock.autoAdvance = false
                try {
                    list.performTouchInput { down(grab - origin) }
                    firstFrame("the lifted card") { compose.cardBounds() != null }
                    stillAfterASecond("the lifted card") { compose.cardBounds()!! }
                    list.performTouchInput { moveTo(gap - origin) }
                    firstFrame("the insertion line") { compose.lineBounds() != null }
                    val card = compose.cardBounds()!!
                    stillAfterASecond("the insertion line") { compose.lineBounds()!! }
                    assertEquals("the card's place at the target change vs a second later", card, compose.cardBounds())
                    val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
                    list.performTouchInput { moveTo(header - origin); up() }
                    compose.mainClock.advanceTimeByFrame()
                } finally {
                    compose.mainClock.autoAdvance = true
                }
                compose.waitFor("the drag ended") { !compose.hasTag(TodayTags.DRAG_FLOAT) }
                assertEquals("the order after a release over the header", known, runBlocking { planner.todayTitles() })
            }
        } finally {
            for ((s, v) in saved) shell(if (v == "null" || v.isEmpty()) "settings delete global $s" else "settings put global $s $v")
        }
    }
}

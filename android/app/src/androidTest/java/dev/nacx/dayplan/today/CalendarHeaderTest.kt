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

import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.text.TextLayoutResult
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.sync.SyncTags
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.DayOfWeek
import java.time.temporal.ChronoUnit

/**
 * AC-20 on the device (README: test/acceptance/android-calendar): the header's date or range label
 * is fully readable and covered by nothing, on a 360 dp wide screen at font scale 1.5, in each
 * header state (Day on today; Day on a weekday away, with the Today control; Week on another week,
 * with the Today control; the grid open), with the sync glyph shown. The display size and font
 * scale are set through the shell for the class and restored after it.
 */
@RunWith(AndroidJUnit4::class)
class CalendarHeaderTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface
    private var savedFont = ""

    @Before
    fun narrowAndLarge() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
        savedFont = shell("settings get system font_scale").trim()
        val dpi = Regex("(\\d+)").findAll(shell("wm density")).map { it.value.toInt() }.last()
        val height = Regex("(\\d+)x(\\d+)").find(shell("wm size"))!!.groupValues[2].toInt()
        shell("wm size ${360 * dpi / 160}x$height")
        shell("settings put system font_scale 1.5")
    }

    @After
    fun restore() {
        shell("wm size reset")
        shell(if (savedFont == "null" || savedFont.isEmpty()) "settings put system font_scale 1.0" else "settings put system font_scale $savedFont")
        clearPrefs()
    }

    /** The header's controls that must not cover the label: ‹ ›, Today, the view switch, the sync glyph, the date button's other parts aside. */
    private fun controls(): List<Pair<String, Rect>> {
        val tagged = listOf(TodayTags.PREV_DAY, TodayTags.NEXT_DAY, TodayTags.TODAY_PILL, SyncTags.ENTRY).flatMap { tag ->
            compose.onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().map { tag to it.boundsInRoot }
        }
        val tabs = ViewMode.entries.flatMap { m -> compose.onAllNodes(viewTab(m)).fetchSemanticsNodes().map { "${m.name} tab" to it.boundsInRoot } }
        return tagged + tabs
    }

    /** The label's text layout, from its semantics (laid out on the UI thread). */
    private fun labelLayout(): TextLayoutResult {
        val node = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode()
        val results = mutableListOf<TextLayoutResult>()
        compose.runOnUiThread { node.config[SemanticsActions.GetTextLayoutResult].action?.invoke(results) }
        return results.firstOrNull() ?: throw AssertionError("no text layout for the header label")
    }

    /** Fails unless the label shows in full (no ellipsis, never broken mid-word) and no header control overlaps it. */
    private fun checkLabel(state: String) {
        compose.waitForIdle()
        assertTrue("$state: no sync glyph", compose.hasTag(SyncTags.ENTRY))
        val node = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode()
        val text = node.config.getOrNull(SemanticsProperties.Text).orEmpty().joinToString("") { it.text }
        val layout = labelLayout()
        for (i in 0 until layout.lineCount) {
            assertFalse("$state: line $i of \"$text\" is ellipsized", layout.isLineEllipsized(i))
        }
        assertEquals("$state: \"$text\" isn't laid out in full", text.length, layout.getLineEnd(layout.lineCount - 1, visibleEnd = true))
        for (i in 0 until layout.lineCount - 1) {
            val end = layout.getLineEnd(i)
            val atSpace = text.getOrNull(end - 1)?.isWhitespace() == true || text.getOrNull(end)?.isWhitespace() == true
            assertTrue("$state: \"$text\" wraps mid-word after \"${text.substring(0, end)}\"", atSpace)
        }
        assertFalse("$state: the label is wider than its box", layout.didOverflowWidth)
        val label = node.boundsInRoot
        val textBox = Rect(label.left, label.top, label.left + layout.size.width, label.top + layout.size.height)
        for ((name, bounds) in controls()) {
            assertFalse("$state: $name $bounds overlaps the label \"$text\" $textBox", textBox.overlapsStrictly(bounds))
        }
    }

    /** Waits until the date button's spoken label names the week from [monday]. */
    private fun waitForWeek(monday: java.time.LocalDate) {
        val range = norm(weekRange(monday))
        compose.waitFor("the date says $range") { runCatching { compose.onNode(dateButton).fetchSemanticsNode().said() }.getOrDefault("").contains(range) }
    }

    // AC-20: at 360 dp and font scale 1.5, the label is fully readable and covered by nothing in
    // Day on today, Day on a weekday away from today, Week on another week, and with the grid open
    // (in Day and in Week).
    @Test
    fun ac20_theHeaderDateIsNeverCovered() {
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the header") { runCatching { compose.dateLabel() }.isSuccess && compose.hasTag(SyncTags.ENTRY) }
            checkLabel("Day on today")

            // A Wednesday at least two days away (its label is a weekday and a date, not Tomorrow).
            var away = today().with(DayOfWeek.WEDNESDAY)
            while (ChronoUnit.DAYS.between(today(), away) < 2) away = away.plusWeeks(1)
            repeat(ChronoUnit.DAYS.between(today(), away).toInt()) {
                val before = compose.dateLabel()
                compose.tapNextDay()
                compose.waitFor("the next day") { compose.dateLabel() != before }
            }
            compose.waitFor("the Today control") { compose.todayPillShown() }
            checkLabel("Day on $away")

            compose.tapDate()
            compose.waitFor("the grid") { compose.anyGrid() }
            checkLabel("Day on $away with the grid open")
            compose.tapDate()
            compose.waitFor("the grid folded") { !compose.anyGrid() }

            compose.showMode(ViewMode.WEEK)
            // The visible label may take a shorter ladder form (android-polish); the date's spoken
            // label always names the full range.
            waitForWeek(mondayOf(away))
            if (mondayOf(away) == mondayOf(today())) {
                compose.tapNextDay()
                waitForWeek(mondayOf(away).plusWeeks(1))
            }
            compose.waitFor("the Today control in Week") { compose.todayPillShown() }
            checkLabel("Week on another week")

            compose.tapDate()
            compose.waitFor("the grid in Week") { compose.anyGrid() }
            checkLabel("Week with the grid open")
        }
    }
}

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
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performClick
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell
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

/**
 * TalkBack semantics and motion of Android gestures (README: test/acceptance/android-gestures):
 * what an accessibility service reads and runs (the merged tree: each row's custom actions, the
 * header's named controls and its polite announcement), and the screen with Android's "Remove
 * animations" on. TalkBack itself (focus, speech) is a human check on the AVD.
 */
@RunWith(AndroidJUnit4::class)
class GesturesA11yTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun showToday(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    /** The merged row node of [title] (one TalkBack item, with the row's actions). */
    private fun rowNode(title: String): SemanticsNode =
        compose.onAllNodes(hasText(title) and SemanticsMatcher.keyIsDefined(SemanticsActions.CustomActions)).fetchSemanticsNodes().singleOrNull()
            ?: throw AssertionError("no single row \"$title\" with custom actions in the merged tree")

    /** The custom actions of [title]'s row. */
    private fun actions(title: String): List<CustomAccessibilityAction> =
        rowNode(title).config.getOrNull(SemanticsActions.CustomActions).orEmpty()

    /** The normalized labels of [title]'s row's custom actions. */
    private fun labels(title: String): List<String> = actions(title).map { norm(it.label) }

    /** Whether [title]'s row offers an action whose label starts with [prefix]. */
    private fun offers(title: String, prefix: String): Boolean = labels(title).any { it.startsWith(prefix) }

    /** Runs [title]'s action whose label starts with [prefix] (on the UI thread, as TalkBack does). */
    private fun run(title: String, prefix: String) {
        val action = actions(title).firstOrNull { norm(it.label).startsWith(prefix) }
            ?: throw AssertionError("\"$title\" offers no \"$prefix…\" action: ${labels(title)}")
        compose.runOnUiThread { action.action() }
    }

    private fun waitTodayOrder(vararg titles: String) =
        compose.waitFor("today's stored order ${titles.toList()}") { runBlocking { planner.todayTitles() } == titles.toList() }

    // AC-27: each row offers only the actions that apply: Move up (unless first), Move down (unless
    // last), Make subtask of the task above (when nesting is allowed: not for a parent), Mark done,
    // Delete; a subtask offers Move out of parent (and no Move up/down as the only sibling); a Done
    // row offers Mark not done.
    @Test
    fun ac27_rowsOfferTheActionsThatApply() {
        runBlocking {
            planner.add("Alpha")
            planner.addSub(planner.add("Bravo").id, "Bravo kid")
            planner.add("Charlie")
            planner.add("Finished").id.also { planner.complete(it) }
        }
        showToday {
            compose.waitForRow("Charlie")
            compose.tapDone()
            compose.waitForRow("Finished")
            val want = mapOf(
                "Alpha" to mapOf("move up" to false, "move down" to true, "make subtask of" to false, "move out of" to false, "mark done" to true, "delete" to true),
                "Bravo" to mapOf("move up" to true, "move down" to true, "make subtask of" to false, "move out of" to false, "mark done" to true, "delete" to true),
                "Bravo kid" to mapOf("move up" to false, "move down" to false, "make subtask of" to false, "move out of" to true, "mark done" to true, "delete" to true),
                "Charlie" to mapOf("move up" to true, "move down" to true, "make subtask of" to true, "move out of" to false, "mark done" to true, "delete" to true),
                "Finished" to mapOf("move up" to true, "move down" to false, "mark not done" to true, "delete" to true),
            )
            for ((title, offered) in want) {
                for ((prefix, yes) in offered) {
                    assertEquals("\"$title\" offers \"$prefix…\" (actions ${labels(title)})", yes, offers(title, prefix))
                }
            }
            assertFalse("Finished offers Mark done: ${labels("Finished")}", labels("Finished").any { it.startsWith("mark done") })
            assertTrue("Charlie's Make subtask doesn't name Bravo: ${labels("Charlie")}", labels("Charlie").any { it.startsWith("make subtask of") && it.contains("bravo") })
        }
    }

    // AC-27: each action does what its gesture or sheet equivalent does: Move up/down by one
    // visible sibling, Make subtask of the task above, Move out of parent (right after it), Mark
    // done, Delete (with the Undo snackbar).
    @Test
    fun ac27_eachActionDoesWhatItsGestureDoes() {
        val ids = runBlocking {
            val a = planner.add("Alpha").id
            val b = planner.add("Bravo").id
            val k = planner.addSub(b, "Bravo kid").id
            val c = planner.add("Charlie").id
            mapOf("Alpha" to a, "Bravo" to b, "Bravo kid" to k, "Charlie" to c)
        }
        showToday {
            compose.waitForRow("Charlie")
            run("Charlie", "move up")
            waitTodayOrder("Alpha", "Charlie", "Bravo", "Bravo kid")
            compose.waitFor("Charlie drawn above Bravo") { compose.topOf("Charlie") < compose.topOf("Bravo") }

            run("Alpha", "move down")
            waitTodayOrder("Charlie", "Alpha", "Bravo", "Bravo kid")

            compose.waitFor("Alpha's Make subtask offered") { offers("Alpha", "make subtask of") }
            run("Alpha", "make subtask of")
            compose.waitFor("Alpha stored under Charlie") { runBlocking { planner.stored(ids.getValue("Alpha"))?.parentId } == ids.getValue("Charlie") }
            waitTodayOrder("Charlie", "Alpha", "Bravo", "Bravo kid")

            compose.waitFor("Bravo kid's Move out offered") { offers("Bravo kid", "move out of") }
            run("Bravo kid", "move out of")
            compose.waitFor("Bravo kid stored top-level") { runBlocking { planner.stored(ids.getValue("Bravo kid"))?.parentId } == "" }
            waitTodayOrder("Charlie", "Alpha", "Bravo", "Bravo kid")

            run("Bravo kid", "mark done")
            compose.waitFor("Bravo kid stored done") { runBlocking { planner.stored(ids.getValue("Bravo kid"))?.phase } == Phase.PHASE_DONE }

            run("Bravo", "delete")
            compose.waitFor("Bravo deleted") { runBlocking { planner.stored(ids.getValue("Bravo")) } == null }
            compose.waitFor("the delete snackbar with Undo") { compose.snackbarShown() && compose.hasTag(TodayTags.UNDO) }
        }
    }

    // AC-28: the header's controls are named "Previous day" and "Next day", and "Today" away from
    // today (absent on today); a day change is announced politely with the day's name.
    @Test
    fun ac28_theHeaderIsNamedAndAnnouncesTheDay() {
        runBlocking { planner.add("Alpha"); planner.add("Tomorrow one", day(1)) }
        showToday {
            compose.waitForRow("Alpha")
            assertTrue("Previous day: \"${control(TodayTags.PREV_DAY)}\"", control(TodayTags.PREV_DAY).contains("previous day"))
            assertTrue("Next day: \"${control(TodayTags.NEXT_DAY)}\"", control(TodayTags.NEXT_DAY).contains("next day"))
            assertFalse("a Today control on today", compose.todayPillShown())

            compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performClick()
            compose.waitForRow("Tomorrow one")
            compose.waitFor("a polite announcement naming Tomorrow (live regions: ${politeTexts()})") { politeTexts().any { mentions(it, "tomorrow") } }
            compose.waitFor("the Today control") { compose.todayPillShown() }
            assertTrue("Today: \"${control(TodayTags.TODAY_PILL)}\"", mentions(control(TodayTags.TODAY_PILL), "today"))

            compose.onNodeWithTagUnmerged(TodayTags.PREV_DAY).performClick()
            compose.waitForRow("Alpha")
            compose.waitFor("a polite announcement naming Today (live regions: ${politeTexts()})") { politeTexts().any { mentions(it, "today") } }
        }
    }

    /** What the merged control tagged [tag] says: its description, texts and click label. */
    private fun control(tag: String): String {
        val node = compose.onNode(hasTestTag(tag)).fetchSemanticsNode()
        return norm(node.spoken() + " " + node.config.getOrNull(SemanticsActions.OnClick)?.label.orEmpty())
    }

    /** What every polite live region on screen says (merged tree). */
    private fun politeTexts(): List<String> =
        compose.onAllNodes(SemanticsMatcher.expectValue(SemanticsProperties.LiveRegion, LiveRegionMode.Polite)).fetchSemanticsNodes().map { it.spoken() }

    // AC-29: with Android's animations off, a day change, a drop and a committed swipe show their
    // result without motion: on the first frame the result shows, the rows are already where they
    // settle (nothing slides or makes room) and the old day's rows are gone.
    @Test
    fun ac29_withAnimationsOffChangesAreInstant() {
        val known = listOf("Alpha", "Bravo", "Charlie", "Delta")
        runBlocking {
            for (t in known) planner.add(t)
            planner.add("Tomorrow one", day(1))
        }
        val scales = listOf("animator_duration_scale", "transition_animation_scale", "window_animation_scale")
        val saved = scales.associateWith { shell("settings get global $it").trim() }
        try {
            for (s in scales) shell("settings put global $s 0")
            showToday {
                compose.waitForRow("Delta")
                compose.mainClock.autoAdvance = false
                try {
                    // A day change.
                    compose.tapNextDay()
                    firstFrame("tomorrow's row") { compose.shows("Tomorrow one") }
                    assertFalse("today's rows still drawn with tomorrow's", compose.shows("Alpha"))
                    stillAfterASecond("Tomorrow one")
                    compose.tapPreviousDay()
                    firstFrame("today's rows") { compose.shows("Delta") }
                    stillAfterASecond("Alpha", "Bravo", "Charlie", "Delta")

                    // A drop: Delta between Alpha and Bravo.
                    compose.drag(compose.grabPoint("Delta"), compose.gapAbove("Bravo", known))
                    firstFrame("the drop's order") { compose.topOf("Delta") < compose.topOf("Bravo") }
                    stillAfterASecond("Alpha", "Delta", "Bravo", "Charlie")

                    // A committed swipe: Bravo deleted.
                    compose.swipeRow("Bravo", known, toEnd = false, fraction = 0.6f)
                    firstFrame("Bravo gone") { !compose.shows("Bravo") }
                    stillAfterASecond("Alpha", "Delta", "Charlie")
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

    /** Fails unless the rows [titles] are at the same place after a second of frames (no motion left). */
    private fun stillAfterASecond(vararg titles: String) {
        val before = titles.map { compose.titleNode(it)?.boundsInRoot }
        assertTrue("rows not drawn at the first frame: ${titles.zip(before)}", before.all { it != null })
        compose.mainClock.advanceTimeBy(1_000)
        val after = titles.map { compose.titleNode(it)?.boundsInRoot }
        assertEquals("the rows' places at the first frame vs a second later (motion with animations off)", titles.zip(before), titles.zip(after))
    }
}

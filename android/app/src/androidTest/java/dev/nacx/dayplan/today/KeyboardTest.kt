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

import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performClick
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The keyboard on returning to the app (README: test/acceptance/android-alarms, AC-15): leaving the
 * foreground drops the entry bar's focus, so coming back never opens the keyboard; inside the app
 * nothing changes (the bar keeps focus after an add, the status-note field autofocuses).
 */
@RunWith(AndroidJUnit4::class)
class KeyboardTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun showToday(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    /** Whether the soft keyboard shows over the activity (the IME insets are visible). */
    private fun ActivityScenario<MainActivity>.imeShown(): Boolean {
        var shown = false
        onActivity { a -> shown = ViewCompat.getRootWindowInsets(a.window.decorView)?.isVisible(WindowInsetsCompat.Type.ime()) == true }
        return shown
    }

    private fun ActivityScenario<MainActivity>.waitState(state: Lifecycle.State, what: String) {
        val deadline = System.currentTimeMillis() + 10_000
        while (this.state != state) {
            if (System.currentTimeMillis() > deadline) throw AssertionError("$what: the activity is ${this.state}, want $state")
            Thread.sleep(50)
        }
    }

    /** Home, then back to the app from the launcher, as a user does. */
    private fun ActivityScenario<MainActivity>.homeAndBack() {
        shell("input keyevent KEYCODE_HOME")
        waitState(Lifecycle.State.CREATED, "after Home")
        reopen()
    }

    /** The app switcher, then back to the app's task. */
    private fun ActivityScenario<MainActivity>.switcherAndBack() {
        shell("input keyevent KEYCODE_APP_SWITCH")
        Thread.sleep(1_500)
        reopen()
    }

    private fun ActivityScenario<MainActivity>.reopen() {
        val component = "${context.packageName}/${MainActivity::class.java.name}"
        shell("am start -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -n $component")
        waitState(Lifecycle.State.RESUMED, "back in the app")
        compose.waitForIdle()
        Thread.sleep(1_500) // the keyboard would animate in by now
    }

    private fun waitForEntry() =
        compose.waitFor("the entry bar") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }

    // AC-15: with the entry bar focused and the keyboard open, Home and back (and the app switcher and back) neither shows the keyboard nor focuses the field.
    @Test
    fun ac15_theKeyboardStaysClosedOnReturn() {
        // AC-15: keyboard open when leaving → closed and the field unfocused on return.
        showToday { scenario ->
            waitForEntry()
            compose.entry().performClick()
            compose.waitFor("the keyboard open on tapping the field") { scenario.imeShown() }
            assertTrue("the field isn't focused after a tap", compose.entryFocused())

            scenario.homeAndBack()
            assertFalse("the keyboard opened by itself after Home and back", scenario.imeShown())
            assertFalse("the field is focused after Home and back", compose.entryFocused())

            compose.entry().performClick()
            compose.waitFor("the keyboard open on tapping the field again") { scenario.imeShown() }
            scenario.switcherAndBack()
            assertFalse("the keyboard opened by itself after the app switcher", scenario.imeShown())
            assertFalse("the field is focused after the app switcher", compose.entryFocused())
        }
    }

    // AC-15: with the field focused but the keyboard closed by the user (Back), returning doesn't open it either; a tap on the field opens it.
    @Test
    fun ac15_aFocusedFieldWithTheKeyboardClosedStaysClosed() {
        // AC-15: focus kept, keyboard closed by the user → still closed and unfocused on return; a tap opens it.
        showToday { scenario ->
            waitForEntry()
            compose.entry().performClick()
            compose.waitFor("the keyboard open") { scenario.imeShown() }
            pressBack()
            compose.waitFor("the keyboard closed by Back") { !scenario.imeShown() }
            assertTrue("Back took the focus too (the fixture wants it kept)", compose.entryFocused())

            scenario.homeAndBack()
            assertFalse("the keyboard opened by itself", scenario.imeShown())
            assertFalse("the field is focused", compose.entryFocused())

            compose.entry().performClick()
            compose.waitFor("a tap on the field opens the keyboard") { scenario.imeShown() }
        }
    }

    // AC-15: inside the app nothing changes: the bar keeps the focus after an add, and the sheet's status-note field autofocuses (android-editing AC-10).
    @Test
    fun ac15_focusInsideTheAppIsUnchanged() {
        // AC-15: the entry bar keeps focus after adding; the status-note field still autofocuses.
        runBlocking { planner.add("Bravo") }
        showToday { scenario ->
            waitForRow("Bravo")
            compose.addFromEntry("Kilo")
            waitForRow("Kilo")
            assertTrue("the field lost the focus after an add", compose.entryFocused())
            assertTrue("the keyboard closed after an add", scenario.imeShown())

            pressBack()
            compose.waitFor("the keyboard closed") { !scenario.imeShown() }
            compose.openSheet("Bravo", listOf("Bravo", "Kilo"))
            compose.pickStatus(Status.FEEDBACK)
            compose.waitFor("the note field autofocused") {
                compose.onAllNodes(hasTestTag(TodayTags.NOTE_FIELD), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() &&
                    compose.noteField().fetchSemanticsNode().config.getOrNull(SemanticsProperties.Focused) == true
            }
            compose.backOutOfSheet()
        }
    }

    private fun waitForRow(title: String) = compose.waitForRow(title)
}

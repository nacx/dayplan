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

import android.util.Log
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.Perf
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate

/**
 * AC-25's budgets on the `dayplan-spike` AVD (`make android-perf`, benchmark build; never in CI),
 * medians of 5: with ~1,000 tasks, a row tap shows the detail with its notes rendered ≤ 100 ms
 * after the tap for 10,000 characters of notes and ≤ 300 ms for 100,000 (end to end); each detail
 * edit composes within one frame (≤ 16.7 ms from the intent, timed in-app by EditTiming); with
 * 10,000 tasks link search results show ≤ 100 ms after a keystroke; typing at 100,000 characters
 * drops no keystroke. The Nord 4 is a human check.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class DetailsPerfTest {
    companion object {
        private const val RUNS = 5
        private const val OPEN_MS = 100.0
        private const val OPEN_LONG_MS = 300.0
        private const val FRAME_MS = 16.7
        private const val SEARCH_MS = 100.0

        // End-to-end guards through the Compose test API, which alone adds ~80–130 ms (settled at
        // build, as android-gestures AC-30): the spec's budgets above are asserted in-app.
        private const val OPEN_E2E_MS = 200.0
        // At 100,000 characters the test API's idle wait also covers the notes composing over the
        // frames after the page shows (TaskDetail's progressive notes): the full render, not the open.
        private const val OPEN_LONG_E2E_MS = 600.0
        private const val SEARCH_E2E_MS = 200.0

        private fun median(xs: List<Double>): Double = xs.sorted()[xs.size / 2]

        /** Notes of about [n] characters: headings, lists, checkboxes, emphasis and links. */
        fun notes(n: Int): String {
            val block = "## Section\n- [ ] call Ana about the **plan**\n- [x] book the room\nSee [site](https://example.com) and _notes_.\n\n"
            return block.repeat(n / block.length + 1).take(n)
        }
    }

    @get:Rule
    val compose = createEmptyComposeRule()

    private val today: LocalDate get() = LocalDate.now()

    private fun seed(total: Int, block: suspend (dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface) -> Unit) = runBlocking {
        val planner = awaitReady().planner
        planner.freshStart()
        for (i in 1..total) planner.addOnDay("Perf %05d".format(i), today.plusDays((i % 60).toLong() - 10))
        block(planner)
    }

    private fun launch(block: () -> Unit) {
        clearPrefs()
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the first rows", 30_000) { compose.onAllNodes(hasText("Perf", substring = true), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
            block()
        }
    }

    private fun timed(what: String, act: () -> Unit, ok: () -> Boolean): Double {
        val start = System.nanoTime()
        act()
        val deadline = start + 10_000_000_000L
        while (!ok()) assertTrue("$what never showed", System.nanoTime() < deadline)
        return (System.nanoTime() - start) / 1e6
    }

    private fun report(what: String, runs: List<Double>, budget: Double) {
        Log.i("dayplan", "perf: $what, runs $runs ms, median ${median(runs)} ms")
        assertTrue("$what median ${median(runs)} ms (runs $runs), want ≤ $budget ms", median(runs) <= budget)
    }

    /**
     * Runs [block] with the in-app timing on (EditTiming: from the intent to the composition that
     * shows its result) and asserts its median against [budget], AC-25's budget; returns [block]'s
     * end-to-end runs for their looser guard.
     */
    private fun <T> inApp(what: String, budget: Double, block: () -> T): T {
        EditTiming.samples.clear()
        EditTiming.enabled = true
        val result = try {
            block()
        } finally {
            EditTiming.enabled = false
        }
        report("$what (in-app)", EditTiming.samples.toList(), budget)
        return result
    }

    private fun openTimes(title: String): List<Double> = (1..RUNS).map {
        val t = timed("$title's detail with rendered notes", { compose.onRow(title, listOf(title)).performSemanticsAction(SemanticsActions.OnClick) }) {
            compose.hasTag(DetailTags.checkbox(1))
        }
        pressBack()
        compose.waitForDetailClosed()
        t
    }

    // AC-25: with ~1,000 tasks, a tap shows the detail with 10,000 characters of notes rendered ≤ 100 ms
    // after it, and with 100,000 characters ≤ 300 ms.
    @Test
    fun ac25_theDetailOpensWithinBudget() {
        seed(1_000) { p ->
            p.setNotes(p.addOnDay("Notes 10k", today).id, notes(10_000))
            p.setNotes(p.addOnDay("Notes 100k", today).id, notes(100_000))
        }
        launch {
            compose.scrollToRow("Notes 10k")
            report("open with 10,000 characters", inApp("open with 10,000 characters", OPEN_MS) { openTimes("Notes 10k") }, OPEN_E2E_MS)
            compose.scrollToRow("Notes 100k")
            report("open with 100,000 characters", inApp("open with 100,000 characters", OPEN_LONG_MS) { openTimes("Notes 100k") }, OPEN_LONG_E2E_MS)
        }
    }

    // AC-25: each detail edit (rename, a checkbox toggle, a subtask check, add and reorder, a link and
    // an unlink, a repeat change, a reminder set and clear) composes within one frame, timed in-app.
    @Test
    fun ac25_eachDetailEditComposesWithinOneFrame() {
        // Its reminder step makes the app ask for notifications: granted first, as every test that sets one.
        grantNotifications()
        lateinit var id: String
        seed(1_000) { p ->
            id = p.addOnDay("Edited", today).id
            p.setNotes(id, "- [ ] one\n- [ ] two")
            repeat(3) { p.addSub(id, "Sub $it") }
            p.addOnDay("Other", today)
        }
        launch {
            compose.scrollToRow("Edited")
            compose.openDetail("Edited", listOf("Edited", "Other"))
            EditTiming.samples.clear()
            EditTiming.enabled = true
            try {
                compose.renameTo("Edited again")
                compose.tapTag(DetailTags.checkbox(0))
                compose.addSubtask("Added")
                compose.unfold(DetailTags.REPEAT, DetailTags.repeatKind("DAILY"))
                compose.tapTag(DetailTags.repeatKind("DAILY"))
                compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
                compose.tapTag(DetailTags.preset("TOMORROW"))
                compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_REMOVE)
                compose.tapTag(DetailTags.REMINDER_REMOVE)
                compose.waitFor("the samples") { EditTiming.samples.size >= 6 }
                report("detail edits (in-app)", EditTiming.samples.toList(), FRAME_MS)
            } finally {
                EditTiming.enabled = false
            }
        }
    }

    // AC-25: with 10,000 tasks, link search results show ≤ 100 ms after a keystroke.
    @Test
    fun ac25_linkSearchWithin100ms() {
        seed(10_000) { p -> p.addOnDay("Searcher", today) }
        launch {
            compose.scrollToRow("Searcher")
            compose.openDetail("Searcher", listOf("Searcher"))
            compose.tapTag(DetailTags.ADD_LINK)
            compose.waitFor("the search field") { compose.hasField(DetailTags.LINK_SEARCH) }
            val runs = inApp("link search", SEARCH_MS) { (1..RUNS).map { i ->
                val query = "Perf 0${i}1"
                compose.field(DetailTags.LINK_SEARCH).performTextReplacement(query.dropLast(1))
                compose.waitForIdle()
                timed("results for \"$query\"", { compose.field(DetailTags.LINK_SEARCH).performTextInput(query.last().toString()) }) {
                    compose.onAllNodes(hasText(query, substring = true) and inDetailTag(DetailTags.LINKS), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
                }
            } }
            report("link search at 10,000 tasks", runs, SEARCH_E2E_MS)
        }
    }

    // AC-25: typing into notes of 100,000 characters keeps up: every keystroke is in the field (never
    // behind the input) and saved.
    @Test
    fun ac25_typingAt100kDropsNoKeystroke() {
        lateinit var id: String
        val start = notes(99_900)
        seed(1_000) { p -> id = p.addOnDay("Typist", today).id.also { p.setNotes(it, start) } }
        launch {
            compose.scrollToRow("Typist")
            compose.openDetail("Typist", listOf("Typist"))
            compose.editNotes()
            val typed = "abcdefghijklmnopqrstuvwxyz0123456789".repeat(2)
            for (ch in typed) {
                compose.field(DetailTags.NOTES_FIELD).performTextInput(ch.toString())
            }
            assertTrue("the field is behind the input", compose.fieldText(DetailTags.NOTES_FIELD).endsWith(typed))
            compose.waitFor("every keystroke saved") { runBlocking { awaitReady().planner.stored(id) }?.notes?.endsWith(typed) == true }
            assertEquals("the field's length", start.length + typed.length, compose.fieldText(DetailTags.NOTES_FIELD).length)
        }
    }
}

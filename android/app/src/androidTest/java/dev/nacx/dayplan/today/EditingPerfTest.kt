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
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.ME
import dev.nacx.dayplan.Perf
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.watchDayFirst
import kotlinx.coroutines.runBlocking
import org.junit.AfterClass
import org.junit.Assert.assertTrue
import org.junit.BeforeClass
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/**
 * AC-22's editing budget on the `dayplan-spike` AVD (`make android-perf`, benchmark build; never in
 * CI), medians of 5: with the android-today perf data (10,000 tasks, ~500 rows today), a check tap
 * and a priority picked in the sheet are drawn within 100 ms end to end, timed from the action to
 * the first poll of the semantics tree that shows the change (a regression guard; the one-frame
 * budget is a human check, settled at build). android-today's own budgets
 * (first screen, scroll, remote change) are TodayPerfTest's, re-run in the same `make android-perf`.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class EditingPerfTest {
    companion object {
        private const val TASKS = 10_000
        private const val TODAY = 450
        private const val CARRIED = 50
        private const val RUNS = 5
        // Settled at build: the test API's own overhead (it waits for idle on every poll) puts an
        // end-to-end tap at ~50 ms on the AVD while the app draws it in ~8 ms (in-app timing), so
        // this is a regression guard (as TodayPerfTest's remote change); the one-frame budget is a
        // human check at review.
        private const val BUDGET_MS = 100.0

        private suspend fun PlannerServiceClientInterface.addOn(title: String, days: Long): String =
            addTask(AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setDay(day(days)).build()).getOrThrow().task.id

        /** Seeds the app's database as TodayPerfTest does: carried-over tasks, today's, and the rest on later days. */
        @JvmStatic
        @BeforeClass
        fun seed() = runBlocking {
            val planner = awaitReady().planner
            planner.freshStart()
            for (i in 1..CARRIED) planner.addOn("Perf carried %04d".format(i), -1L - i % 10)
            for (i in 1..TODAY) planner.addOn("Perf today %04d".format(i), 0)
            for (i in 1..TASKS - TODAY - CARRIED) planner.addOn("Perf later %05d".format(i), 1L + i % 190)
        }

        @JvmStatic
        @AfterClass
        fun clean() = runBlocking { awaitReady().planner.freshStart() }

        private fun median(xs: List<Double>): Double = xs.sorted()[xs.size / 2]
    }

    @get:Rule
    val compose = createEmptyComposeRule()

    /** The first [n] rows of today's view (ID, title). */
    private fun firstRows(n: Int): List<Pair<String, String>> =
        runBlocking { awaitReady().planner.watchDayFirst() }.tasksList.take(n).map { it.task.id to it.task.title }

    /** What the check of [id] says (its description and state). */
    private fun checkSays(id: String): String {
        val c = compose.onNode(hasTestTag(TodayTags.check(id)), useUnmergedTree = true).fetchSemanticsNode().config
        return norm((c.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + listOfNotNull(c.getOrNull(SemanticsProperties.StateDescription))).joinToString(" "))
    }

    /** What the list row of [title] says in the merged tree (outside the sheet, which shows the title too). */
    private fun rowSays(title: String): String =
        compose.onAllNodes(hasText(title, substring = true) and !hasAnyAncestor(hasTestTag(TodayTags.SHEET)) and !hasTestTag(TodayTags.SHEET))
            .fetchSemanticsNodes().joinToString(" · ") { n ->
                norm((n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text }).joinToString(" "))
            }

    // AC-22: a check tap (To do → In progress) is drawn quickly: ≤ 100 ms end to end through the
    // test API, median of 5 (the one-frame budget is a human check, settled at build).
    @Test
    fun ac22_aCheckTapIsDrawnWithinOneFrame() {
        val rows = firstRows(RUNS)
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForRow(rows.first().second)
            val runs = rows.map { (id, _) ->
                val before = checkSays(id)
                val start = System.nanoTime()
                compose.onNode(hasTestTag(TodayTags.check(id)), useUnmergedTree = true).performSemanticsAction(SemanticsActions.OnClick)
                val deadline = start + 5_000_000_000L
                while (checkSays(id) == before) assertTrue("the tap on $id never showed", System.nanoTime() < deadline)
                (System.nanoTime() - start) / 1e6
            }
            Log.i("dayplan", "perf: check tap to drawn, runs $runs ms, median ${median(runs)} ms")
            assertTrue("check tap median ${median(runs)} ms (runs $runs), want ≤ $BUDGET_MS ms", median(runs) <= BUDGET_MS)
        }
    }

    // AC-22: a priority picked in the sheet is drawn on the row quickly: ≤ 100 ms end to end, median
    // of 5 (the one-frame budget is a human check, settled at build).
    @Test
    fun ac22_aPriorityIsDrawnWithinOneFrame() {
        val rows = firstRows(RUNS + 5).drop(5)
        val known = rows.map { it.second }
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForRow(rows.first().second)
            val runs = rows.map { (_, title) ->
                compose.openSheet(title, known)
                val start = System.nanoTime()
                compose.onNode(hasTestTag(TodayTags.sheetPriority(Priority.HIGH)), useUnmergedTree = true)
                    .performSemanticsAction(SemanticsActions.OnClick)
                val deadline = start + 5_000_000_000L
                while (!mentions(rowSays(title), "high")) assertTrue("the priority on \"$title\" never showed", System.nanoTime() < deadline)
                val ms = (System.nanoTime() - start) / 1e6
                compose.waitForSheetClosed()
                ms
            }
            Log.i("dayplan", "perf: priority to drawn, runs $runs ms, median ${median(runs)} ms")
            assertTrue("priority median ${median(runs)} ms (runs $runs), want ≤ $BUDGET_MS ms", median(runs) <= BUDGET_MS)
        }
    }
}

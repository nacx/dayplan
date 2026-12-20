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

import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import android.view.FrameMetrics
import android.view.Window
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasScrollAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performScrollToIndex
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeUp
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.ME
import dev.nacx.dayplan.Perf
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.day
import dev.nacx.dayplan.link
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.showsDate
import dev.nacx.dayplan.watchDayFirst
import kotlinx.coroutines.runBlocking
import org.junit.AfterClass
import org.junit.Assert.assertTrue
import org.junit.BeforeClass
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.concurrent.atomic.AtomicInteger

/**
 * AC-22's budgets on the `dayplan-spike` AVD (`make android-perf`; never in CI), medians of 5:
 * with 10,000 tasks and ~500 top-level rows today (carried over included, 100 with long notes,
 * 200 links), the first rows show ≤ 100 ms after the core is ready, a full scroll drops ≤ 1% of
 * frames at 60 Hz, and a change committed by another client shows ≤ 100 ms after the commit.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class TodayPerfTest {
    companion object {
        private const val TASKS = 10_000
        private const val TODAY = 450
        private const val CARRIED = 50
        private const val RUNS = 5
        private const val FRAME_NS = 1_000_000_000L / 60

        /** The last row of the day: today's last task by rank. */
        private val lastRow = "Perf today %04d".format(TODAY)

        private suspend fun PlannerServiceClientInterface.addOn(title: String, days: Long): String =
            addTask(AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setDay(day(days)).build()).getOrThrow().task.id

        /** Seeds the app's database: carried-over tasks, today's, and the rest on later days. */
        @JvmStatic
        @BeforeClass
        fun seed() = runBlocking {
            val planner = awaitReady().planner
            planner.freshStart()
            for (i in 1..CARRIED) planner.addOn("Perf carried %04d".format(i), -1L - i % 10)
            val today = (1..TODAY).map { planner.addOn("Perf today %04d".format(it), 0) }
            for (i in 1..TASKS - TODAY - CARRIED) planner.addOn("Perf later %05d".format(i), 1L + i % 190)
            val notes = "Long notes for the budget. ".repeat(400)
            for (id in today.take(100)) planner.setNotes(id, notes)
            for (i in 0 until 200) planner.link(today[i], today[i + 200])
        }

        @JvmStatic
        @AfterClass
        fun clean() = runBlocking { awaitReady().planner.freshStart() }

        private fun median(xs: List<Double>): Double = xs.sorted()[xs.size / 2]
    }

    @get:Rule
    val compose = createEmptyComposeRule()

    private val anyRow = hasText("Perf ", substring = true)

    // AC-22: the first screen of rows shows ≤ 100 ms after the core is ready (the core is open
    // before the screen starts, so this is measured from the header's first frame to the rows').
    @Test
    fun ac22_firstRowsWithin100ms() {
        val runs = (1..RUNS).map {
            ActivityScenario.launch(MainActivity::class.java).use {
                var dateAt = 0L
                var rowsAt = 0L
                val deadline = System.nanoTime() + 15_000_000_000L
                while (rowsAt == 0L && System.nanoTime() < deadline) {
                    val now = System.nanoTime()
                    if (dateAt == 0L && showsDate(compose.screenText())) dateAt = now
                    if (compose.onAllNodes(anyRow, useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()) rowsAt = now
                }
                assertTrue("no rows within 15 s", rowsAt != 0L && dateAt != 0L)
                (rowsAt - dateAt) / 1e6
            }
        }
        Log.i("dayplan", "perf: first rows after the header, runs $runs ms, median ${median(runs)} ms")
        assertTrue("first rows median ${median(runs)} ms (runs $runs), want ≤ 100 ms", median(runs) <= 100.0)
    }

    // AC-22: scrolling the whole list end to end drops ≤ 1% of frames at 60 Hz.
    @Test
    fun ac22_fullScrollDropsAtMostOnePercent() {
        val frames = AtomicInteger()
        val dropped = AtomicInteger()
        val thread = HandlerThread("frame-metrics").also { it.start() }
        val listener = Window.OnFrameMetricsAvailableListener { _, metrics, _ ->
            frames.incrementAndGet()
            if (metrics.getMetric(FrameMetrics.TOTAL_DURATION) > FRAME_NS) dropped.incrementAndGet()
        }
        try {
            ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                compose.waitForRow("Perf carried 0001")
                scenario.onActivity { it.window.addOnFrameMetricsAvailableListener(listener, Handler(thread.looper)) }
                val list = compose.onNode(hasScrollAction() and SemanticsMatcher.keyIsDefined(SemanticsProperties.IndexForKey))
                val runs = (1..RUNS).map {
                    list.performScrollToIndex(0)
                    compose.waitForIdle()
                    frames.set(0)
                    dropped.set(0)
                    var swipes = 0
                    while (!compose.shows(lastRow)) {
                        assertTrue("the end of the list not reached after $swipes swipes", swipes++ < 1_000)
                        list.performTouchInput { swipeUp(durationMillis = 250) }
                    }
                    compose.waitForIdle()
                    100.0 * dropped.get() / maxOf(frames.get(), 1)
                }
                scenario.onActivity { it.window.removeOnFrameMetricsAvailableListener(listener) }
                Log.i("dayplan", "perf: full scroll, dropped frames $runs %, median ${median(runs)} %")
                assertTrue("full scroll drops a median ${median(runs)} % of frames (runs $runs), want ≤ 1 %", median(runs) <= 1.0)
            }
        } finally {
            thread.quitSafely()
        }
    }

    // AC-22: a change committed by another client shows ≤ 100 ms after the commit.
    @Test
    fun ac22_remoteChangeWithin100ms() {
        val planner = runBlocking { awaitReady().planner }
        val first = runBlocking { planner.watchDayFirstTask() }
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForRow(first.second)
            val runs = (1..RUNS).map { run ->
                val title = "Perf renamed $run"
                runBlocking { planner.rename(first.first, title) }
                val committed = System.nanoTime()
                val deadline = committed + 15_000_000_000L
                while (!compose.shows(title)) {
                    assertTrue("the rename never showed: \"${compose.screenText().take(200)}\"", System.nanoTime() < deadline)
                }
                (System.nanoTime() - committed) / 1e6
            }
            Log.i("dayplan", "perf: remote change, runs $runs ms, median ${median(runs)} ms")
            assertTrue("remote change median ${median(runs)} ms (runs $runs), want ≤ 100 ms", median(runs) <= 100.0)
        }
    }

    /** The ID and title of the first row of today's view. */
    private suspend fun PlannerServiceClientInterface.watchDayFirstTask(): Pair<String, String> =
        watchDayFirst().tasksList.first().task.let { it.id to it.title }
}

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

import android.os.SystemClock
import android.util.Log
import android.view.InputDevice
import android.view.MotionEvent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import dev.nacx.dayplan.Perf
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.shell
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
 * AC-17's budgets on the `dayplan-spike` AVD (`make android-perf`, benchmark build; never in CI),
 * medians of 5, with ~1,000 tasks of which ~500 carry into today (as android-calendar's AC-24): a
 * drag through the current week's ~500 rows with autoscroll (the offset card, the probe and the
 * landing label on) drops ≤ 3 % of frames (real-time injected touches and gfxinfo's legacy janky
 * count); a drop aimed at the probe composes its result within the next frame (≤ 16.7 ms, timed
 * in-app by EditTiming); switching Day ↔ Week with the new switch shows its result ≤ 100 ms after
 * the tap. The same drag ≤ 1 % on the Nord 4 is a human check.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class PolishPerfTest {
    companion object {
        private const val CARRIED = 500
        private const val TODAY = 100
        private const val LATER = 400
        private const val RUNS = 5
        private const val BUDGET_MS = 100.0
        private const val FRAME_MS = 16.7
        private const val JANK_PERCENT = 3.0

        /** Seeds ~1,000 tasks: 500 carried into today (from 1–10 days ago), today's own, the rest on later weeks. */
        @JvmStatic
        @BeforeClass
        fun seed() = runBlocking {
            val planner = awaitReady().planner
            planner.freshStart()
            for (i in 1..CARRIED) planner.addOnDay("Perf carried %04d".format(i), today().minusDays(1L + i % 10))
            for (i in 1..TODAY) planner.addOnDay("Perf today %04d".format(i), today())
            for (i in 1..LATER) planner.addOnDay("Perf later %04d".format(i), mondayOf(today()).plusWeeks(2).plusDays(i % 40L))
        }

        @JvmStatic
        @AfterClass
        fun clean() = runBlocking { awaitReady().planner.freshStart() }

        private fun median(xs: List<Double>): Double = xs.sorted()[xs.size / 2]
    }

    @get:Rule
    val compose = createEmptyComposeRule()

    /** Times from [act] to the first poll of the semantics tree where [ok] holds, in ms. */
    private fun timed(what: String, act: () -> Unit, ok: () -> Boolean): Double {
        val start = System.nanoTime()
        act()
        val deadline = start + 5_000_000_000L
        while (!ok()) assertTrue("$what never showed", System.nanoTime() < deadline)
        return (System.nanoTime() - start) / 1e6
    }

    private fun tap(tag: String) = compose.onNode(hasTestTag(tag)).performSemanticsAction(SemanticsActions.OnClick)

    private fun launch(block: () -> Unit) {
        clearPrefs()
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the first rows", 30_000) {
                compose.onAllNodes(hasText("Perf ", substring = true), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
            }
            block()
        }
    }

    private fun report(what: String, runs: List<Double>, budget: Double) {
        Log.i("dayplan", "perf: $what, runs $runs ms, median ${median(runs)} ms")
        assertTrue("$what median ${median(runs)} ms (runs $runs), want ≤ $budget ms", median(runs) <= budget)
    }

    // AC-17: switching Day → Week and Week → Day with the switch shows the new view ≤ 100 ms after the tap.
    @Test
    fun ac17_switchingDayAndWeekWithin100ms() = launch {
        val runs = (1..RUNS).flatMap {
            val week = timed("Week", { tap(TodayTags.VIEW_WEEK) }) { compose.heading(today()) != null }
            val day = timed("Day", { tap(TodayTags.VIEW_DAY) }) { compose.heading(today()) == null }
            listOf(week, day)
        }
        report("Day ↔ Week with the switch", runs, BUDGET_MS)
    }

    // AC-17: a drop aimed at the probe (the finger READ_GAP below the gap) composes its result within
    // the next frame (≤ 16.7 ms from the release, timed in-app by EditTiming), median of 5: today's own
    // rows moved one by one into the gap above the second of them.
    @Test
    fun ac17_aDropComposesWithinOneFrameInApp() = launch {
        val view = runBlocking { awaitReady().planner.watchDayFirst() }
        val first = view.tasksList.indexOfFirst { !it.carriedOver }
        compose.onNodeWithTagUnmerged(TodayTags.LIST).performSemanticsAction(SemanticsActions.ScrollToIndex) { it(first) }
        EditTiming.samples.clear()
        EditTiming.enabled = true
        try {
            repeat(RUNS) { run ->
                val own = runBlocking { awaitReady().planner.watchDayFirst() }.tasksList.filter { !it.carriedOver }.take(12).map { it.task.title }
                val moved = own[run + 2]
                val target = own[1]
                compose.waitForRow(moved)
                compose.waitForRow(target)
                val r = compose.rowBounds(target, own)
                // drag() puts the finger READ_GAP below each reading point.
                compose.drag(compose.grabPoint(moved), Offset(r.left + r.width * 0.3f, r.top + r.height * 0.8f))
                compose.waitFor("\"$moved\" above \"$target\"") { compose.shows(moved) && compose.topOf(moved) < compose.topOf(target) }
            }
            val drops = EditTiming.samples.toList()
            assertTrue("drops timed ${drops.size}, want $RUNS", drops.size == RUNS)
            report("drop composed in-app", drops, FRAME_MS)
        } finally {
            EditTiming.enabled = false
        }
    }

    // AC-17: in Week, a drag held at the list's bottom edge autoscrolls through the current week's ~500
    // rows (carried into today) dropping ≤ 3 % of frames, and is released outside the list.
    @Test
    fun ac17_aDragThroughTheWeekDropsAtMost3Percent() = launch {
        val pkg = context.packageName
        val monday = mondayOf(today())
        val sunday = monday.plusDays(6)
        tap(TodayTags.VIEW_WEEK)
        compose.waitFor("the week") { compose.heading(today()) != null }
        val runs = (1..RUNS).map {
            compose.onNodeWithTagUnmerged(TodayTags.LIST).performSemanticsAction(SemanticsActions.ScrollToIndex) { it(0) }
            compose.waitFor("the week's top") { compose.heading(monday) != null }
            val first = compose.onAllNodes(hasText("Perf ", substring = true), useUnmergedTree = true).fetchSemanticsNodes().first()
            val list = compose.listBounds()
            val node = compose.onNodeWithTagUnmerged(TodayTags.LIST).fetchSemanticsNode()
            val toScreen = node.positionOnScreen - node.positionInRoot
            val from = first.boundsInRoot.center + toScreen
            val edge = Offset(from.x, list.bottom - 12f) + Offset(0f, toScreen.y)
            val outside = Offset(from.x, list.top - 80f) + Offset(0f, toScreen.y)
            shell("dumpsys gfxinfo $pkg reset")
            val down = SystemClock.uptimeMillis()
            inject(down, MotionEvent.ACTION_DOWN, from)
            Thread.sleep(700)
            for (i in 1..20) {
                inject(down, MotionEvent.ACTION_MOVE, from + (edge - from) * (i / 20f))
                Thread.sleep(16)
            }
            val deadline = SystemClock.uptimeMillis() + 60_000
            var jitter = 0
            while (compose.heading(sunday) == null) {
                assertTrue("Sunday not reached by autoscroll within 60 s", SystemClock.uptimeMillis() < deadline)
                inject(down, MotionEvent.ACTION_MOVE, edge + Offset(0f, if (jitter++ % 2 == 0) 1f else 0f))
                Thread.sleep(16)
            }
            inject(down, MotionEvent.ACTION_MOVE, outside)
            inject(down, MotionEvent.ACTION_UP, outside)
            val stats = shell("dumpsys gfxinfo $pkg")
            val total = Regex("Total frames rendered: (\\d+)").find(stats)?.groupValues?.get(1)?.toInt() ?: 0
            val janky = Regex("Janky frames \\(legacy\\): (\\d+)").find(stats)?.groupValues?.get(1)?.toInt() ?: 0
            assertTrue("no frames rendered while dragging: $stats", total > 0)
            100.0 * janky / total
        }
        Log.i("dayplan", "perf: week drag with the offset card and autoscroll, janky frames $runs %, median ${median(runs)} %")
        assertTrue("week drag drops a median ${median(runs)} % of frames (runs $runs), want ≤ $JANK_PERCENT % on the AVD", median(runs) <= JANK_PERCENT)
    }

    /** Injects one real-time touch event at [at] (screen coordinates) of the gesture started at [down]. */
    private fun inject(down: Long, action: Int, at: Offset) {
        val e = MotionEvent.obtain(down, SystemClock.uptimeMillis(), action, at.x, at.y, 0).apply { source = InputDevice.SOURCE_TOUCHSCREEN }
        InstrumentationRegistry.getInstrumentation().uiAutomation.injectInputEvent(e, true)
        e.recycle()
    }
}

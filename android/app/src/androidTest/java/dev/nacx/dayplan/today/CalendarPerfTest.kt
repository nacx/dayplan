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
import androidx.compose.ui.unit.dp
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import dev.nacx.dayplan.Perf
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.AfterClass
import org.junit.Assert.assertTrue
import org.junit.BeforeClass
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.YearMonth

/**
 * AC-24's budgets on the `dayplan-spike` AVD (`make android-perf`, benchmark build; never in CI),
 * medians of 5, with ~1,000 tasks of which ~500 carry into today: switching Day ↔ Week, stepping a
 * week, opening the grid, paging a month and picking a day each show their result ≤ 100 ms after
 * the tap (end to end, as android-gestures' AC-29/30); a cross-day drop composes its result within
 * one frame (≤ 16.7 ms, timed in-app by EditTiming); a drag through the current week's ~500 rows
 * with autoscroll drops ≤ 3 % of frames (real-time injected touches and gfxinfo's legacy janky
 * count). The same drag ≤ 1 % on the Nord 4 is a human check.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class CalendarPerfTest {
    companion object {
        private const val CARRIED = 500
        private const val TODAY = 100
        private const val LATER = 400
        private const val RUNS = 5
        private const val BUDGET_MS = 100.0
        private const val FRAME_MS = 16.7
        private const val JANK_PERCENT = 3.0

        /** The picked day's only task (the day after next week's Wednesday). */
        private val picked: LocalDate get() = mondayOf(today()).plusWeeks(1).plusDays(3)

        /** Seeds ~1,000 tasks: 500 carried into today (from 1–10 days ago), today's own, the rest on the coming days. */
        @JvmStatic
        @BeforeClass
        fun seed() = runBlocking {
            val planner = awaitReady().planner
            planner.freshStart()
            for (i in 1..CARRIED) planner.addOnDay("Perf carried %04d".format(i), today().minusDays(1L + i % 10))
            for (i in 1..TODAY) planner.addOnDay("Perf today %04d".format(i), today())
            // Later tasks skip next week, which holds only the picked day's task and the ones the drop test moves.
            for (i in 1..LATER) planner.addOnDay("Perf later %04d".format(i), mondayOf(today()).plusWeeks(2).plusDays(i % 40L))
            planner.addOnDay("Perf picked", picked)
            for (i in 1..RUNS) planner.addOnDay("Perf move $i", mondayOf(today()).plusWeeks(1).plusDays(1))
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

    private fun click(matcher: androidx.compose.ui.test.SemanticsMatcher) = compose.onNode(matcher).performSemanticsAction(SemanticsActions.OnClick)

    private fun launch(block: () -> Unit) {
        clearPrefs()
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the first rows", 30_000) {
                compose.onAllNodes(androidx.compose.ui.test.hasText("Perf ", substring = true), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
            }
            block()
        }
    }

    private fun report(what: String, runs: List<Double>, budget: Double = BUDGET_MS) {
        Log.i("dayplan", "perf: $what, runs $runs ms, median ${median(runs)} ms")
        assertTrue("$what median ${median(runs)} ms (runs $runs), want ≤ $budget ms", median(runs) <= budget)
    }

    // AC-24: switching Day → Week and Week → Day shows the new view ≤ 100 ms after the tap.
    @Test
    fun ac24_switchingDayAndWeekWithin100ms() = launch {
        val runs = (1..RUNS).flatMap {
            val week = timed("Week", { click(viewTab(ViewMode.WEEK)) }) { compose.heading(today()) != null }
            val day = timed("Day", { click(viewTab(ViewMode.DAY)) }) { compose.heading(today()) == null }
            listOf(week, day)
        }
        report("Day ↔ Week", runs)
    }

    // AC-24: in Week, › and ‹ show the next and previous week ≤ 100 ms after the tap.
    @Test
    fun ac24_steppingAWeekWithin100ms() = launch {
        click(viewTab(ViewMode.WEEK))
        compose.waitFor("the week") { compose.heading(today()) != null }
        val runs = (1..RUNS).flatMap {
            val next = timed("the next week", { compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performSemanticsAction(SemanticsActions.OnClick) }) {
                compose.heading(today().plusWeeks(1)) != null
            }
            val back = timed("this week", { compose.onNodeWithTagUnmerged(TodayTags.PREV_DAY).performSemanticsAction(SemanticsActions.OnClick) }) {
                compose.heading(today()) != null
            }
            listOf(next, back)
        }
        report("week step", runs)
    }

    // AC-24: the date tap shows the grid ≤ 100 ms after it; with the grid open, › shows the next
    // month ≤ 100 ms after the tap.
    @Test
    fun ac24_openingTheGridAndPagingAMonthWithin100ms() = launch {
        val opens = mutableListOf<Double>()
        val pages = mutableListOf<Double>()
        val month = YearMonth.now()
        repeat(RUNS) {
            opens += timed("the grid", { click(dateButton) }) { compose.cellShown(month.atDay(15)) }
            pages += timed("the next month", { compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performSemanticsAction(SemanticsActions.OnClick) }) {
                compose.cellShown(month.plusMonths(1).atDay(15))
            }
            click(dateButton)
            compose.waitFor("the grid folded") { !compose.anyGrid() }
        }
        report("grid open", opens)
        report("month page", pages)
    }

    // AC-24: a day picked in the grid shows its list ≤ 100 ms after the tap.
    @Test
    fun ac24_pickingADayWithin100ms() = launch {
        val runs = (1..RUNS).map {
            click(dateButton)
            compose.waitFor("the grid") { compose.anyGrid() }
            if (!compose.cellShown(picked)) {
                compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performSemanticsAction(SemanticsActions.OnClick)
                compose.waitFor("the picked day's month") { compose.cellShown(picked) }
            }
            val t = timed("the picked day", { compose.tapCell(picked) }) { compose.shows("Perf picked") }
            compose.onNodeWithTagUnmerged(TodayTags.TODAY_PILL).performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("today again") { !compose.shows("Perf picked") }
            t
        }
        report("pick a day", runs)
    }

    // AC-24: a cross-day drop in Week composes its result within one frame (≤ 16.7 ms from the
    // release, timed in-app by EditTiming), median of 5: next week's Tuesday tasks dropped one by
    // one on Monday's heading.
    @Test
    fun ac24_aCrossDayDropComposesWithinOneFrameInApp() = launch {
        val monday = mondayOf(today()).plusWeeks(1)
        click(viewTab(ViewMode.WEEK))
        compose.waitFor("the week") { compose.heading(today()) != null }
        compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performSemanticsAction(SemanticsActions.OnClick)
        // Week steps to the shown day's section (next week's), with next Monday above it.
        compose.waitFor("next week") { compose.heading(today().plusWeeks(1)) != null }
        EditTiming.samples.clear()
        EditTiming.enabled = true
        try {
            for (i in 1..RUNS) {
                val title = "Perf move $i"
                compose.scrollToHeading(monday)
                compose.waitForRow(title)
                compose.drag(compose.grabPoint(title), compose.heading(monday)!!.boundsInRoot.let { Offset(it.center.x, it.bottom + compose.px(12.dp)) })
                compose.waitInSection(title, monday)
            }
            val drops = EditTiming.samples.toList()
            assertTrue("drops timed ${drops.size}, want $RUNS", drops.size == RUNS)
            report("cross-day drop composed in-app", drops, FRAME_MS)
        } finally {
            EditTiming.enabled = false
        }
    }

    // AC-24: in Week, a drag held at the list's bottom edge autoscrolls through the current week's
    // ~500 rows (carried into today) dropping ≤ 3 % of frames, and is released outside the list.
    @Test
    fun ac24_aDragThroughTheWeekDropsAtMost3Percent() = launch {
        val pkg = context.packageName
        val monday = mondayOf(today())
        val sunday = monday.plusDays(6)
        click(viewTab(ViewMode.WEEK))
        // Week opens on today's section; each run scrolls to the week's top first.
        compose.waitFor("the week") { compose.heading(today()) != null }
        val runs = (1..RUNS).map {
            compose.onNodeWithTagUnmerged(TodayTags.LIST).performSemanticsAction(SemanticsActions.ScrollToIndex) { it(0) }
            compose.waitFor("the week's top") { compose.heading(monday) != null }
            val first = compose.onAllNodes(androidx.compose.ui.test.hasText("Perf ", substring = true), useUnmergedTree = true).fetchSemanticsNodes().first()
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
        Log.i("dayplan", "perf: week drag with autoscroll, janky frames $runs %, median ${median(runs)} %")
        assertTrue("week drag with autoscroll drops a median ${median(runs)} % of frames (runs $runs), want ≤ $JANK_PERCENT % on the AVD", median(runs) <= JANK_PERCENT)
    }

    /** Injects one real-time touch event at [at] (screen coordinates) of the gesture started at [down]. */
    private fun inject(down: Long, action: Int, at: Offset) {
        val e = MotionEvent.obtain(down, SystemClock.uptimeMillis(), action, at.x, at.y, 0).apply { source = InputDevice.SOURCE_TOUCHSCREEN }
        InstrumentationRegistry.getInstrumentation().uiAutomation.injectInputEvent(e, true)
        e.recycle()
    }
}

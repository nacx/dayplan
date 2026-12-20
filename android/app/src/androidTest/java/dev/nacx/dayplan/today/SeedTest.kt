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

import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.SOON_MS
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.watchDayFirst
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/** The debug build's sample day (AC-21). The release build's absence of the seed is checked by check-apk.sh. */
@RunWith(AndroidJUnit4::class)
class SeedTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    /**
     * The seed command as `android/README.md` documents it, run as the adb shell user (which holds
     * DUMP, the receiver's permission). Keep the two in step.
     */
    private val seedCommand get() = "am broadcast -n ${context.packageName}/dev.nacx.dayplan.debug.SeedReceiver"

    @Before
    fun emptyDatabase() = runBlocking { awaitReady().planner.freshStart() }

    @After
    fun clean() = runBlocking { awaitReady().planner.freshStart() }

    private fun all(v: WatchDayResponse): List<DayTask> = v.tasksList + v.tasksList.flatMap { it.subtasksList }

    /** Today's view once the seed has written it: tasks present and unchanged for a second. */
    private fun seededView(): WatchDayResponse {
        val planner = runBlocking { awaitReady().planner }
        var last = -1
        var stableSince = System.currentTimeMillis()
        val deadline = System.currentTimeMillis() + SOON_MS
        while (System.currentTimeMillis() < deadline) {
            val n = runBlocking { planner.everything().size }
            if (n != last) {
                last = n
                stableSince = System.currentTimeMillis()
            } else if (n > 0 && System.currentTimeMillis() - stableSince >= 1_000) {
                return runBlocking { planner.watchDayFirst() }
            }
            Thread.sleep(100)
        }
        throw AssertionError("the seed wrote no tasks (or never settled) within $SOON_MS ms: $last tasks")
    }

    // AC-21: on an empty debug database the documented command fills today with a sample day that
    // covers every row signal, which the Today screen shows; running it again adds nothing and logs
    // that it skipped.
    @Test
    fun ac21_theSeedFillsASampleDayOnceAndSkipsAfter() {
        shell(seedCommand)
        val v = seededView()
        val tasks = all(v)
        val now = Instant.now()
        val series = v.seriesList.map { it.id }.toSet()
        val signals = mapOf(
            "a carried-over task" to v.tasksList.any { it.carriedOver },
            "a parent with done and open subtasks" to v.tasksList.any { p ->
                p.subtasksList.any { it.task.phase == Phase.PHASE_DONE } && p.subtasksList.any { it.task.phase != Phase.PHASE_DONE }
            },
            "a collapsed parent" to v.tasksList.any { it.task.collapsed && it.subtasksCount > 0 },
            "an expanded parent" to v.tasksList.any { !it.task.collapsed && it.subtasksCount > 0 },
            "a status note" to tasks.any { it.task.statusNote.isNotEmpty() },
            "notes" to tasks.any { it.hasNotes },
            "a task blocked by a prerequisite" to tasks.any { it.blockedByPrerequisite },
            "a linked task" to tasks.any { it.task.linksCount > 0 && !it.blockedByPrerequisite },
            "a series occurrence" to v.tasksList.any { it.task.seriesId in series },
            "a reminder due within the hour" to tasks.any {
                it.task.hasRemindAt() && Instant.ofEpochSecond(it.task.remindAt.seconds).let { at -> at.isAfter(now) && !at.isAfter(now.plusSeconds(3_600)) }
            },
            "a later reminder" to tasks.any { it.task.hasRemindAt() && Instant.ofEpochSecond(it.task.remindAt.seconds).isAfter(now.plusSeconds(3_600)) },
            "a task completed today" to v.tasksList.any {
                it.task.phase == Phase.PHASE_DONE &&
                    Instant.ofEpochSecond(it.task.completedAt.seconds).atZone(ZoneId.systemDefault()).toLocalDate() == LocalDate.now()
            },
        )
        val missing = signals.filterValues { !it }.keys
        assertTrue("the sample day lacks: $missing", missing.isEmpty())
        val phases = tasks.map { it.task.phase }.toSet()
        val wantPhases = Phase.entries.filter { it != Phase.PHASE_UNSPECIFIED && it != Phase.UNRECOGNIZED }.toSet()
        assertTrue("the sample day lacks the statuses ${wantPhases - phases}", phases.containsAll(wantPhases))
        val priorities = tasks.map { it.task.priority }.toSet()
        val wantPriorities = Priority.entries.filter { it != Priority.UNRECOGNIZED }.toSet()
        assertTrue("the sample day lacks the priorities ${wantPriorities - priorities}", priorities.containsAll(wantPriorities))

        val shown = v.tasksList.first { it.task.phase != Phase.PHASE_DONE }.task.title
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the sample day on screen (\"$shown\")") {
                compose.onAllNodes(hasText(shown, substring = true), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
            }
            assertTrue("the screen says nothing is planned", !compose.screenText().contains("Nothing planned for today."))
        }

        val before = runBlocking { awaitReady().planner.everything().size }
        shell("logcat -c")
        shell(seedCommand)
        val deadline = System.currentTimeMillis() + SOON_MS
        while (!norm(shell("logcat -d -s dayplan")).let { it.contains("seed") && it.contains("skip") }) {
            if (System.currentTimeMillis() > deadline) throw AssertionError("no log line that the seed skipped within $SOON_MS ms")
            Thread.sleep(100)
        }
        assertEquals("tasks after seeding again", before, runBlocking { awaitReady().planner.everything().size })
    }
}

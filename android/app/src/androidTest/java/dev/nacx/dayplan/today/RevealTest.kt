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

import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.remind.ReminderNote
import dev.nacx.dayplan.remind.SystemUi
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.resumedActivities
import dev.nacx.dayplan.remind.task
import dev.nacx.dayplan.remind.waitGone
import dev.nacx.dayplan.remind.waitShown
import dev.nacx.dayplan.remind.waitUntil
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setCollapsed
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit

/**
 * A tap on a reminder notification (README: test/acceptance/android-alarms, AC-10): the app opens
 * on Today with the task's row (or its collapsed parent's) scrolled into view, and the notification
 * goes. The notification is posted by the app's own notifications and tapped in the shade, as a
 * user does, with no activity open before.
 */
@RunWith(AndroidJUnit4::class)
class RevealTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun setUp() {
        grantNotifications()
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
        clearNotifications()
    }

    @After
    fun tearDown() {
        finishActivities()
        clearNotifications()
        clearPrefs()
    }

    /** Adds [n] tasks "Row 01".."Row n" for today and returns their IDs. */
    private fun rows(n: Int): List<String> = runBlocking { (1..n).map { planner.add("Row %02d".format(it)).id } }

    private fun post(id: String, title: String, day: LocalDate? = LocalDate.now()) =
        app().notifications.post(ReminderNote(id, title, day, Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())

    /** Waits until Today shows in an activity the tap opened. */
    private fun waitForToday() {
        waitUntil("the app opened by the tap", 10_000) { resumedActivities().isNotEmpty() }
        compose.waitFor("Today's list") { compose.onAllNodes(hasTestTag(TodayTags.LIST), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
    }

    /** Whether the row titled [title] is composed and inside the list's visible bounds. */
    private fun inView(title: String): Boolean {
        val node = compose.titleNode(title) ?: return false
        val list = compose.onAllNodes(hasTestTag(TodayTags.LIST), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull() ?: return false
        val r = node.boundsInRoot
        val l = list.boundsInRoot
        return r.top >= l.top - 1 && r.bottom <= l.bottom + 1
    }

    // AC-10: a tap on the notification of a task far down Today opens the app on Today with that row in view, and removes the notification.
    @Test
    fun ac10_aTapOpensTodayAtTheTask() {
        // AC-10: Today opens with the task's row scrolled into view; the notification is removed.
        val ids = rows(40)
        val target = ids[35]
        post(target, "Row 36")
        waitShown("the notification", target)
        assertTrue("an activity is open before the tap", resumedActivities().isEmpty())

        SystemUi.tapNotification("Row 36")
        waitForToday()
        compose.waitFor("Row 36 in view") { inView("Row 36") }
        assertFalse("Row 01 still in view: the list didn't scroll", inView("Row 01"))
        waitGone("the tapped notification", target, 10_000)
    }

    // AC-10: for a subtask of a collapsed parent the parent's row comes into view, and the parent stays collapsed.
    @Test
    fun ac10_aSubtaskOfACollapsedParentRevealsTheParent() {
        // AC-10: the parent's row in view, the collapse unchanged.
        rows(34)
        val (parent, child) = runBlocking {
            val p = planner.add("Parent 35").id
            val c = planner.addSub(p, "Child of 35").id
            planner.setCollapsed(p, true)
            p to c
        }
        rows(5).size
        post(child, "Child of 35")
        waitShown("the notification", child)

        SystemUi.tapNotification("Child of 35")
        waitForToday()
        compose.waitFor("the parent's row in view") { inView("Parent 35") }
        assertFalse("the subtask shows: the collapse changed", compose.shows("Child of 35"))
        assertEquals("the stored collapse", true, runBlocking { planner.task(parent)?.collapsed })
        waitGone("the tapped notification", child, 10_000)
    }

    // AC-10: a task that isn't on Today (planned for tomorrow) opens Today as it is: no scroll, no error, the notification removed.
    @Test
    fun ac10_aTaskNotOnTodayOpensTodayAsItIs() {
        // AC-10: not on Today → Today opens without scrolling and without an error.
        rows(40)
        val tomorrow = runBlocking { planner.add("Tomorrow Tango", day(1)).id }
        post(tomorrow, "Tomorrow Tango", LocalDate.now().plusDays(1))
        waitShown("the notification", tomorrow)

        SystemUi.tapNotification("Tomorrow Tango")
        waitForToday()
        compose.waitFor("Today's first row") { inView("Row 01") }
        Thread.sleep(1_000)
        assertTrue("Today scrolled away from the top", inView("Row 01"))
        assertFalse("an error shows: ${compose.screenText()}", compose.onAllNodes(hasTestTag(TodayTags.FAILURE), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty())
        waitGone("the tapped notification", tomorrow, 10_000)
    }
}

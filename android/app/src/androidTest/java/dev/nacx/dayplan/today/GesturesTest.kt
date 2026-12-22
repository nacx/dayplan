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

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import androidx.compose.ui.test.swipeUp
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.day
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.remind.ReminderNote
import dev.nacx.dayplan.remind.SystemUi
import dev.nacx.dayplan.sync.SyncTags
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.waitShown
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
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import dev.nacx.dayplan.proto.dayplan.v1.Task as ProtoTask

/**
 * Android gestures on the device (README: test/acceptance/android-gestures), against the app's real
 * core (one shared database: each test starts from none): the day header (‹ › Today and the swipe
 * on the date row), drags (long-press, move, release on the test clock) and row swipes. What the
 * core stores is read through the API; what the screen shows, from its semantics. Tasks completed
 * on another day can't be seeded on the device (the core's clock is the device's): those cases are
 * the Go acceptance tests'.
 */
@RunWith(AndroidJUnit4::class)
class GesturesTest {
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

    private fun facts(title: String, known: Collection<String>) = compose.facts(title, known)

    /** Waits until the stored task [id] satisfies [ok]. */
    private fun waitStored(what: String, id: String, ok: (ProtoTask?) -> Boolean) =
        compose.waitFor(what) { runBlocking { ok(planner.stored(id)) } }

    /** Waits until today's view (top-level tasks, each followed by its subtasks) reads [titles]. */
    private fun waitTodayOrder(vararg titles: String) =
        compose.waitFor("today's stored order ${titles.toList()}") { runBlocking { planner.todayTitles() } == titles.toList() }

    /** Whether the rows [titles] are drawn top to bottom in that order. */
    private fun drawnInOrder(vararg titles: String): Boolean =
        titles.all { compose.shows(it) } && titles.toList().zipWithNext().all { (a, b) -> compose.topOf(a) < compose.topOf(b) }

    // ---- Day header and navigation ----

    // AC-1: when the screen opens on today, the header reads "Today" with Previous day and Next day
    // controls and no Today control.
    @Test
    fun ac1_theHeaderNamesToday() {
        runBlocking { planner.add("Alpha") }
        showToday {
            compose.waitForRow("Alpha")
            compose.waitForDay("today")
            assertTrue("no Previous day control", compose.hasTag(TodayTags.PREV_DAY))
            assertTrue("no Next day control", compose.hasTag(TodayTags.NEXT_DAY))
            assertFalse("a Today control on today", compose.todayPillShown())
        }
    }

    // AC-2: Next day shows "Tomorrow" with only tomorrow's planned tasks; Previous day twice shows
    // "Yesterday" with yesterday's planned tasks (the open one carried into today included), and a
    // Today control.
    @Test
    fun ac2_nextAndPreviousDayByControl() {
        runBlocking {
            planner.add("Yesterday open", day(-1))
            planner.add("Today one")
            planner.add("Tomorrow one", day(1))
        }
        showToday {
            compose.waitForRow("Today one")
            compose.tapNextDay()
            compose.waitForDay("tomorrow")
            compose.waitForRow("Tomorrow one")
            assertFalse("today's task shows on tomorrow", compose.shows("Today one"))
            assertFalse("the carried task shows on tomorrow", compose.shows("Yesterday open"))
            assertTrue("no Today control away from today", compose.todayPillShown())

            compose.tapPreviousDay()
            compose.waitForDay("today")
            compose.waitForRow("Today one")
            compose.tapPreviousDay()
            compose.waitForDay("yesterday")
            compose.waitForRow("Yesterday open")
            assertFalse("today's task shows on yesterday", compose.shows("Today one"))
            assertFalse("tomorrow's task shows on yesterday", compose.shows("Tomorrow one"))
            assertTrue("no Today control on yesterday", compose.todayPillShown())
        }
    }

    // AC-3: from a day 3 days ahead, Today shows today's list (with the carried-over task) and the
    // Today control disappears.
    @Test
    fun ac3_theTodayControlReturns() {
        runBlocking {
            planner.add("Carried", day(-1))
            planner.add("Today one")
            planner.add("In three days", day(3))
        }
        showToday {
            compose.waitForRow("Today one")
            repeat(3) {
                compose.tapNextDay()
                compose.waitFor("the next day shown") { !mentions(compose.headerDay(), "today") }
            }
            compose.waitForRow("In three days")
            compose.tapToday()
            compose.waitForDay("today")
            compose.waitForRow("Carried")
            compose.waitForRow("Today one")
            assertTrue("the carried task doesn't say carried over: ${facts("Carried", listOf("Carried", "Today one"))}", mentions(facts("Carried", listOf("Carried", "Today one")), "carried"))
            compose.waitFor("the Today control gone") { !compose.todayPillShown() }
        }
    }

    // AC-4 (retired by android-calendar AC-19, ADR 0044): the header no longer pages days by
    // swipe; a long fast swipe on the header's date row, either way, leaves today shown.
    @Test
    fun ac4_aHeaderSwipeNoLongerPages() {
        runBlocking {
            planner.add("Today one")
            planner.add("Tomorrow one", day(1))
            planner.add("Yesterday one", day(-1))
        }
        showToday {
            compose.waitForRow("Today one")
            val row = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW)
            row.performTouchInput { swipe(Offset(width * 0.6f, centerY), Offset(width * 0.02f, centerY), 80) }
            Thread.sleep(500)
            assertTrue("the header left today: \"${compose.headerDay()}\"", mentions(compose.headerDay(), "today"))
            assertFalse("tomorrow shown", compose.shows("Tomorrow one"))
            row.performTouchInput { swipe(Offset(width * 0.02f, centerY), Offset(width * 0.6f, centerY), 80) }
            Thread.sleep(500)
            assertTrue("the header left today: \"${compose.headerDay()}\"", mentions(compose.headerDay(), "today"))
            assertTrue("today's task gone", compose.shows("Today one"))
        }
    }

    // AC-5: a horizontal swipe on an empty part of the list doesn't change the day (nor any task);
    // a vertical swipe on the list scrolls it, on the same day.
    @Test
    fun ac5_listSwipesDontPage() {
        val alpha = runBlocking { planner.add("Alpha").id.also { planner.add("Bravo") } }
        val before = runBlocking { planner.storedState(alpha) }
        showToday {
            compose.waitForRow("Bravo")
            // The Desk-list card wraps its rows: the list's empty part is the room below the card,
            // above the entry bar (settled at build).
            val empty = compose.listBounds().bottom + 60f
            val entryTop = compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().first().boundsInRoot.top
            assertTrue("fixture: no empty part below the rows", empty < entryTop - 20f)
            compose.onRoot().performTouchInput {
                swipe(Offset(width * 0.9f, empty), Offset(width * 0.05f, empty), 120)
            }
            Thread.sleep(800)
            assertTrue("the day changed: \"${compose.headerDay()}\"", mentions(compose.headerDay(), "today"))
            assertTrue("Alpha left the list", compose.shows("Alpha") && compose.shows("Bravo"))
            assertEquals("Alpha as stored", before, runBlocking { planner.storedState(alpha) })
        }
    }

    // AC-5: a vertical swipe on the list scrolls it and keeps the day.
    @Test
    fun ac5_aVerticalSwipeScrollsTheList() {
        runBlocking { for (i in 1..40) planner.add("Row %02d".format(i)) }
        showToday {
            compose.waitForRow("Row 01")
            // Starts inside the rows: swipeUp() begins in the card's bottom padding, which doesn't scroll.
            compose.onNodeWithTagUnmerged(TodayTags.LIST).performTouchInput {
                swipe(Offset(centerX, height * 0.8f), Offset(centerX, height * 0.1f), 300)
            }
            compose.waitFor("Row 01 scrolled away") { !inView("Row 01") }
            assertTrue("the day changed: \"${compose.headerDay()}\"", mentions(compose.headerDay(), "today"))
        }
    }

    // AC-7: with tomorrow shown, a task another client adds for tomorrow appears without any user
    // action.
    @Test
    fun ac7_anotherDayIsLive() {
        runBlocking { planner.add("Tomorrow one", day(1)) }
        showToday {
            compose.tapNextDay()
            compose.waitForRow("Tomorrow one")
            runBlocking { planner.addOn("From the Mac", 1) }
            compose.waitForRow("From the Mac")
            compose.waitForDay("tomorrow")
        }
    }

    // AC-8: on tomorrow, a title in the New task bar is added at the end of tomorrow; a check tap
    // on a tomorrow task is saved.
    @Test
    fun ac8_anotherDayIsEditable() {
        val t1 = runBlocking { planner.add("Tomorrow one", day(1)).id }
        showToday {
            compose.tapNextDay()
            compose.waitForRow("Tomorrow one")
            compose.addFromEntry("Buy milk")
            compose.waitForRow("Buy milk")
            assertTrue("\"Buy milk\" isn't drawn after Tomorrow one", compose.topOf("Buy milk") > compose.topOf("Tomorrow one"))
            compose.waitFor("Buy milk stored for tomorrow") {
                runBlocking { planner.everything().firstOrNull { it.title == "Buy milk" }?.day } == day(1)
            }
            assertEquals("tomorrow's order", listOf("Tomorrow one", "Buy milk"), runBlocking { planner.dayTitles(1) })

            compose.tapCheck(t1)
            waitStored("Tomorrow one stored in progress", t1) { it?.phase == Phase.PHASE_DOING }
        }
    }

    // AC-9: with yesterday shown, going to the background and back shows today.
    @Test
    fun ac9_theForegroundShowsToday() {
        runBlocking { planner.add("Yesterday open", day(-1)); planner.add("Today one") }
        showToday { scenario ->
            compose.waitForRow("Today one")
            compose.tapPreviousDay()
            compose.waitForDay("yesterday")
            scenario.moveToState(Lifecycle.State.CREATED)
            Thread.sleep(1_000)
            scenario.moveToState(Lifecycle.State.RESUMED)
            compose.waitForDay("today")
            compose.waitForRow("Today one")
        }
    }

    // AC-9 (review r1 PRAC-1): only a return to the foreground shows today; coming back from the
    // Sync screen and a rotation (the activity recreated) keep the day shown.
    @Test
    fun ac9_syncAndRotationKeepTheDay() {
        runBlocking { planner.addOn("Tomorrow one", 1); planner.add("Today one") }
        showToday { scenario ->
            compose.waitForRow("Today one")
            compose.onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performSemanticsAction(SemanticsActions.OnClick)
            compose.waitForDay("tomorrow")
            compose.waitUntil(10_000) { compose.hasTag(SyncTags.ENTRY) }
            compose.onNodeWithTagUnmerged(SyncTags.ENTRY).performSemanticsAction(SemanticsActions.OnClick)
            compose.waitUntil(10_000) { compose.hasTag(SyncTags.PAGE) }
            scenario.onActivity { it.onBackPressedDispatcher.onBackPressed() }
            compose.waitForDay("tomorrow")
            compose.waitForRow("Tomorrow one")
            scenario.recreate()
            compose.waitForDay("tomorrow")
            compose.waitForRow("Tomorrow one")
        }
    }

    // AC-9: with tomorrow shown, a tap on a reminder notification of a task far down today shows
    // today, scrolled to the task (as in android-alarms).
    @Test
    fun ac9_aReminderTapShowsToday() {
        grantNotifications()
        clearNotifications()
        val ids = runBlocking { (1..40).map { planner.add("Row %02d".format(it)).id } }
        runBlocking { planner.add("Tomorrow one", day(1)) }
        try {
            showToday {
                compose.waitForRow("Row 01")
                compose.tapNextDay()
                compose.waitForRow("Tomorrow one")
                app().notifications.post(ReminderNote(ids[35], "Row 36", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
                waitShown("the notification", ids[35])
                SystemUi.tapNotification("Row 36")
                compose.waitForDay("today")
                compose.waitFor("Row 36 in view") { inView("Row 36") }
            }
        } finally {
            finishActivities()
            clearNotifications()
        }
    }

    // ---- Drag ----

    // AC-10: a row long-pressed and released without moving opens the action sheet, and the order
    // is unchanged.
    @Test
    fun ac10_aLongPressWithoutMovingOpensTheSheet() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        runBlocking { for (t in known) planner.add(t) }
        showToday {
            compose.waitForRow("Charlie")
            compose.longPressWithoutMoving("Bravo", known)
            compose.waitFor("the sheet open") { compose.sheetShown() }
            assertTrue("the sheet isn't Bravo's", compose.sheetShowsText("Bravo"))
            assertFalse("a lifted row still floats", compose.hasTag(TodayTags.DRAG_FLOAT))
            assertEquals("today's order", known, runBlocking { planner.todayTitles() })
        }
    }

    // AC-11: C long-pressed and dropped between A and B reads A, C, B on screen and in the core,
    // and still A, C, B when the app opens again.
    @Test
    fun ac11_aDragReorders() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        runBlocking { for (t in known) planner.add(t) }
        showToday {
            compose.waitForRow("Charlie")
            compose.drag(compose.grabPoint("Charlie"), compose.gapAbove("Bravo", known))
            compose.waitFor("Alpha, Charlie, Bravo drawn") { drawnInOrder("Alpha", "Charlie", "Bravo") }
            waitTodayOrder("Alpha", "Charlie", "Bravo")
        }
        showToday {
            compose.waitForRow("Bravo")
            compose.waitFor("Alpha, Charlie, Bravo after the app opens again") { drawnInOrder("Alpha", "Charlie", "Bravo") }
        }
    }

    // AC-12: B dropped on the right part of A (both top-level, no subtasks) shows as A's subtask.
    @Test
    fun ac12_aDragMakesASubtask() {
        val known = listOf("Alpha", "Bravo")
        val (a, b) = runBlocking { planner.add("Alpha").id to planner.add("Bravo").id }
        showToday {
            compose.waitForRow("Bravo")
            compose.drag(compose.grabPoint("Bravo"), compose.rightPartOf("Alpha", known))
            waitStored("Bravo stored under Alpha", b) { it?.parentId == a }
            compose.waitFor("Bravo drawn indented under Alpha") {
                compose.shows("Bravo") && compose.topOf("Bravo") > compose.topOf("Alpha") && compose.leftOf("Bravo") > compose.leftOf("Alpha")
            }
        }
    }

    // AC-14: subtask A1 dropped in the top-level gap after A (above B) is top-level right after A.
    @Test
    fun ac14_aDragUnnests() {
        val known = listOf("Alpha", "Alpha one", "Bravo")
        val a1 = runBlocking { planner.addSub(planner.add("Alpha").id, "Alpha one").id.also { planner.add("Bravo") } }
        showToday {
            compose.waitForRow("Bravo")
            compose.drag(compose.grabPoint("Alpha one"), compose.gapAbove("Bravo", known))
            waitStored("Alpha one stored top-level", a1) { it?.parentId == "" }
            waitTodayOrder("Alpha", "Alpha one", "Bravo")
            compose.waitFor("Alpha one drawn unindented between Alpha and Bravo") {
                drawnInOrder("Alpha", "Alpha one", "Bravo") && compose.leftOf("Alpha one") == compose.leftOf("Alpha")
            }
        }
    }

    // AC-20: a lifted row released outside the list (over the header), or back on its starting
    // place, saves nothing and keeps the order (and opens no sheet).
    @Test
    fun ac20_anInvalidDropChangesNothing() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        val ids = runBlocking { known.map { planner.add(it).id } }
        val before = runBlocking { ids.map { planner.storedState(it) } }
        showToday {
            compose.waitForRow("Charlie")
            val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
            val start = compose.grabPoint("Bravo")
            for ((how, path) in listOf(
                "outside the list" to listOf(header),
                "on its starting place" to listOf(compose.grabPoint("Charlie"), start),
            )) {
                compose.drag(start, path)
                Thread.sleep(800)
                assertEquals("today's order after a release $how", known, runBlocking { planner.todayTitles() })
                assertEquals("the stored tasks after a release $how", before, runBlocking { ids.map { planner.storedState(it) } })
                assertTrue("the rows aren't drawn in order after a release $how", drawnInOrder(*known.toTypedArray()))
                assertFalse("a sheet opened after a release $how", compose.sheetShown())
                assertFalse("a lifted row still floats after a release $how", compose.hasTag(TodayTags.DRAG_FLOAT))
            }
        }
    }

    // ---- Row swipes ----

    // AC-22: a To do task swiped right past the threshold shows Done, stays 2 s, then hides
    // (completed hidden), stored done; with completed shown, a Done task swiped right is To do.
    @Test
    fun ac22_aSwipeRightTogglesDone() {
        val known = listOf("Tango", "Uniform")
        val t = runBlocking { planner.add("Tango").id.also { planner.add("Uniform") } }
        showToday {
            compose.waitForRow("Uniform")
            val swiped = System.nanoTime()
            compose.swipeRow("Tango", known, toEnd = true, fraction = 0.6f)
            compose.waitFor("Tango shown done", timeoutMs = 1_000) { mentions(facts("Tango", known), "done") }
            Thread.sleep((1_000 - (System.nanoTime() - swiped) / 1_000_000).coerceAtLeast(0))
            assertTrue("Tango left before the grace period ended", compose.shows("Tango"))
            compose.waitForRow("Tango", shown = false, timeoutMs = 5_000)
            val goneMs = (System.nanoTime() - swiped) / 1_000_000
            assertTrue("Tango left $goneMs ms after the swipe, want about 2 s (1.5..3.5 s)", goneMs in 1_500..3_500)
            waitStored("Tango stored done", t) { it?.phase == Phase.PHASE_DONE }

            compose.tapDone()
            compose.waitForRow("Tango")
            compose.swipeRow("Tango", known, toEnd = true, fraction = 0.6f)
            waitStored("Tango stored To do", t) { it?.phase == Phase.PHASE_TODO }
            compose.waitFor("Tango shown To do") { mentions(facts("Tango", known), "to do") }
        }
    }

    // AC-24: a parent swiped left past the threshold disappears with its subtasks (deleted in the
    // core) and the snackbar offers Undo; Undo brings it and its subtasks back in place.
    @Test
    fun ac24_aSwipeLeftDeletesWithUndo() {
        val known = listOf("Papa", "Sub one", "Sub two", "Xray")
        val (p, s1, s2) = runBlocking {
            val p = planner.add("Papa").id
            Triple(p, planner.addSub(p, "Sub one").id, planner.addSub(p, "Sub two").id).also { planner.add("Xray") }
        }
        val before = runBlocking { listOf(p, s1, s2).map { planner.storedState(it) } }
        showToday {
            compose.waitForRow("Xray")
            val order = runBlocking { planner.todayTitles() }
            compose.swipeRow("Papa", known, toEnd = false, fraction = 0.6f)
            for (t in listOf("Papa", "Sub one", "Sub two")) compose.waitForRow(t, shown = false)
            for (id in listOf(p, s1, s2)) waitStored("task $id deleted", id) { it == null }
            compose.waitFor("the delete snackbar") { compose.snackbarText()?.contains("deleted \"papa\" and 2 subtasks") == true }
            assertTrue("the snackbar has no Undo", compose.hasTag(TodayTags.UNDO))

            compose.tapUndo()
            for (t in listOf("Papa", "Sub one", "Sub two")) compose.waitForRow(t)
            compose.waitFor("Papa back in the core") { runBlocking { planner.stored(p) != null } }
            assertEquals("Papa and its subtasks as before", before, runBlocking { listOf(p, s1, s2).map { planner.storedState(it) } })
            assertEquals("today's order", order, runBlocking { planner.todayTitles() })
        }
    }

    // AC-25: a swipe either way shorter than the threshold snaps back: nothing changes.
    @Test
    fun ac25_aShortSwipeSnapsBack() {
        val known = listOf("Tango", "Uniform")
        val t = runBlocking { planner.add("Tango").id.also { planner.add("Uniform") } }
        val before = runBlocking { planner.storedState(t) }
        showToday {
            compose.waitForRow("Uniform")
            for (toEnd in listOf(true, false)) {
                compose.swipeRow("Tango", known, toEnd = toEnd, fraction = 0.15f)
                Thread.sleep(800)
                val way = if (toEnd) "right" else "left"
                assertTrue("Tango left the list after a short swipe $way", compose.shows("Tango"))
                assertEquals("Tango as stored after a short swipe $way", before, runBlocking { planner.storedState(t) })
                assertFalse("a snackbar after a short swipe $way", compose.snackbarShown())
                assertTrue("Tango isn't To do after a short swipe $way", mentions(facts("Tango", known), "to do"))
            }
        }
    }

    // AC-26: on a long list, a mostly vertical gesture starting on a row scrolls the list and the
    // row doesn't swipe (nothing deleted or completed).
    @Test
    fun ac26_verticalGesturesScroll() {
        runBlocking { for (i in 1..40) planner.add("Row %02d".format(i)) }
        showToday {
            compose.waitForRow("Row 03")
            val known = (1..40).map { "Row %02d".format(it) }
            compose.onRow("Row 03", known).performTouchInput {
                swipe(Offset(width * 0.5f, centerY), Offset(width * 0.5f + 60f, centerY - 900f), 300)
            }
            compose.waitFor("Row 01 scrolled away") { !inView("Row 01") }
            Thread.sleep(500)
            val stored = runBlocking { planner.everything() }
            assertEquals("tasks stored after the gesture", 40, stored.size)
            assertTrue("a task changed status: ${stored.filter { it.phase != Phase.PHASE_TODO }.map { it.title }}", stored.all { it.phase == Phase.PHASE_TODO })
            assertFalse("a snackbar after the gesture", compose.snackbarShown())
        }
    }

    /** Whether the row titled [title] is composed and inside the list's visible bounds. */
    private fun inView(title: String): Boolean {
        val node = compose.titleNode(title) ?: return false
        val l = compose.listBounds()
        val r = node.boundsInRoot
        return r.top >= l.top - 1 && r.bottom <= l.bottom + 1
    }

    /** Adds [title] for the day [days] after today as another client. */
    private suspend fun PlannerServiceClientInterface.addOn(title: String, days: Long) {
        addTask(
            dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest.newBuilder().setClientId(OTHER).setTitle(title).setDay(day(days)).build(),
        ).getOrThrow()
    }
}

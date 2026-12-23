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
import androidx.compose.ui.unit.dp
import androidx.compose.ui.geometry.lerp
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.remind.ReminderNote
import dev.nacx.dayplan.remind.SystemUi
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.waitShown
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.DayOfWeek
import java.time.Instant
import java.time.LocalDate
import java.time.YearMonth
import java.time.temporal.ChronoUnit
import dev.nacx.dayplan.proto.dayplan.v1.Task as ProtoTask

/**
 * The Android calendar on the device (README: test/acceptance/android-calendar), against the app's
 * real core (one shared database: each test starts from no tasks and no stored view): Day · Week,
 * the week agenda (its sections, rows, drags across days), the month grid unfolded from the date
 * (paging, picking, drops on its cells), "Move to day…", the header without its day swipe, and
 * the nesting hint. Dates are the device's: today is LocalDate.now(), and fixtures that need
 * days without carry-over use next week. What the core stores is read through the API; what the
 * screen shows, from its semantics.
 */
@RunWith(AndroidJUnit4::class)
class CalendarViewsTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun launch(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private val today: LocalDate get() = today()
    private val monday: LocalDate get() = mondayOf(today())
    private val nextMonday: LocalDate get() = monday.plusWeeks(1)

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    private fun sub(parent: String, title: String): String = runBlocking { planner.addSub(parent, title).id }

    private fun titlesOn(day: LocalDate): List<String> = runBlocking { planner.titlesOn(day) }

    private fun stored(id: String): ProtoTask? = runBlocking { planner.stored(id) }

    /** Waits until [day]'s view (each top-level task followed by its subtasks) reads [titles]. */
    private fun waitOrder(day: LocalDate, vararg titles: String) =
        compose.waitFor("the stored order of $day ${titles.toList()} (it is ${titlesOn(day)})") { titlesOn(day) == titles.toList() }

    /** Waits until the stored task [id] satisfies [ok]. */
    private fun waitStored(what: String, id: String, ok: (ProtoTask?) -> Boolean) =
        compose.waitFor(what) { ok(stored(id)) }

    /** Chooses Week and waits for the week of [day]. */
    private fun showWeek(day: LocalDate = today) {
        compose.showMode(ViewMode.WEEK)
        compose.waitForLabel(weekRange(mondayOf(day)))
    }

    /** Taps › and waits for the next week (in Week). */
    private fun nextWeek(from: LocalDate) {
        compose.tapNextDay()
        compose.waitForLabel(weekRange(mondayOf(from).plusWeeks(1)))
    }

    /** Whether the rows [titles] are drawn top to bottom in that order. */
    private fun drawnInOrder(vararg titles: String): Boolean =
        titles.all { compose.shows(it) } && titles.toList().zipWithNext().all { (a, b) -> compose.topOf(a) < compose.topOf(b) }

    /** The middle of the Week heading of [day] (scrolled into view). */
    private fun headingPoint(day: LocalDate): Offset {
        compose.scrollToHeading(day)
        // Read just under the heading (android-polish snap rule: the end of a day is read below its heading).
        val b = (compose.heading(day) ?: throw AssertionError("no heading of $day")).boundsInRoot
        return Offset(b.center.x, b.bottom + compose.px(12.dp))
    }

    // ---- Views and switching ----

    // AC-1: from Day on today, Week lists Monday to Sunday of today's week in order, each with its
    // heading; only today's heading is marked today, and the header reads the week's range.
    @Test
    fun ac1_weekShowsTheShownDaysWeek() {
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            showWeek()
            var previous: LocalDate? = null
            for (d in (0L..6L).map { monday.plusDays(it) }) {
                compose.scrollToHeading(d)
                val h = compose.heading(d)
                assertNotNull("no heading of $d in Week: \"${compose.screenText()}\"", h)
                val above = previous?.let { compose.heading(it) }
                if (above != null) assertTrue("the heading of $d isn't below $previous's", h!!.boundsInRoot.top > above.boundsInRoot.top)
                previous = d
                val facts = compose.headingFacts(d, listOf("Alpha"))
                assertEquals("the heading of $d says today: \"$facts\"", d == today, mentions(facts, "today"))
            }
            compose.waitInSection("Alpha", today)
        }
    }

    // AC-3: from Day on a day in a later week, Week shows that day's week scrolled so its section
    // is at the top, and Day then shows that day again.
    @Test
    fun ac3_switchingKeepsTheShownDay() {
        val shown = today.plusDays(10).let { if (it.dayOfWeek == DayOfWeek.MONDAY) it.plusDays(1) else it }
        val first = mondayOf(shown)
        for (i in 1..14) add("Filler %02d".format(i), first)
        add("Shown one", shown)
        launch {
            compose.waitFor("today's header") { runCatching { compose.dateLabel() }.isSuccess }
            repeat(ChronoUnit.DAYS.between(today, shown).toInt()) {
                val before = compose.dateLabel()
                compose.tapNextDay()
                compose.waitFor("the next day") { compose.dateLabel() != before }
            }
            compose.waitForRow("Shown one")

            compose.showMode(ViewMode.WEEK)
            compose.waitForLabel(weekRange(first))
            compose.waitFor("the shown day's section at the top of the list") {
                val h = compose.heading(shown) ?: return@waitFor false
                val list = compose.listBounds()
                h.boundsInRoot.top >= list.top - 1 && h.boundsInRoot.top < list.top + list.height * 0.25f
            }
            assertTrue("Shown one isn't in its section", compose.sectionOf("Shown one", first) == shown)

            compose.showMode(ViewMode.DAY)
            compose.waitForRow("Shown one")
            compose.waitFor("Day without the week's other rows") { !compose.shows("Filler 01") }
            assertTrue("the Day label doesn't name ${shown}: \"${compose.dateLabel()}\"", namesDayLoosely(compose.dateLabel(), shown))
        }
    }

    /** Whether a Day label names [day] (its day of the month), or is "today"/"tomorrow"/"yesterday" for those days. */
    private fun namesDayLoosely(label: String, day: LocalDate): Boolean = Regex("(^|\\D)${day.dayOfMonth}(\\D|$)").containsMatchIn(label)

    // AC-4: in Week on the current week, › shows the next week with a Today control; Today shows
    // the current week again and the control disappears.
    @Test
    fun ac4_weekPagingAndToday() {
        add("Alpha")
        add("Next week one", nextMonday.plusDays(2))
        launch {
            compose.waitForRow("Alpha")
            showWeek()
            assertFalse("a Today control on the current week", compose.todayPillShown())
            nextWeek(today)
            compose.waitInSection("Next week one", nextMonday.plusDays(2))
            compose.waitFor("the Today control") { compose.todayPillShown() }

            compose.tapToday()
            compose.waitForLabel(weekRange(monday))
            compose.waitInSection("Alpha", today)
            compose.waitFor("the Today control gone") { !compose.todayPillShown() }
        }
    }

    // AC-5: Week chosen and a later week shown, the next launch opens in Week on the current week;
    // Week on a later week with the grid open, a return from the background shows the current week
    // with the grid folded.
    @Test
    fun ac5_viewRememberedAndForegroundShowsToday() {
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            showWeek()
            nextWeek(today)
        }
        launch { scenario ->
            compose.waitForLabel(weekRange(monday))
            compose.waitInSection("Alpha", today)

            nextWeek(today)
            compose.tapDate()
            compose.waitFor("the grid open") { compose.anyGrid() }
            scenario.moveToState(Lifecycle.State.CREATED)
            Thread.sleep(1_000)
            scenario.moveToState(Lifecycle.State.RESUMED)
            compose.waitForLabel(weekRange(monday))
            compose.waitFor("the grid folded") { !compose.anyGrid() }
            compose.waitInSection("Alpha", today)
        }
    }

    // AC-5: in Week on a later week, a tap on a reminder notification of a task far down today
    // shows the current week in Week, scrolled to the task (as in android-alarms).
    @Test
    fun ac5_aReminderTapInWeekShowsTheCurrentWeek() {
        grantNotifications()
        clearNotifications()
        val ids = (1..30).map { add("Row %02d".format(it)) }
        try {
            launch {
                compose.waitForRow("Row 01")
                showWeek()
                nextWeek(today)
                app().notifications.post(ReminderNote(ids[25], "Row 26", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
                waitShown("the notification", ids[25])
                SystemUi.tapNotification("Row 26")
                compose.waitForLabel(weekRange(monday))
                compose.waitFor("Row 26 in view") {
                    val n = compose.titleNode("Row 26") ?: return@waitFor false
                    val l = compose.listBounds()
                    n.boundsInRoot.top >= l.top - 1 && n.boundsInRoot.bottom <= l.bottom + 1
                }
            }
        } finally {
            finishActivities()
            clearNotifications()
        }
    }

    // ---- Drag across days ----

    // AC-6: next week, Alpha dropped between Charlie and Delta in Wednesday's section reads
    // Wednesday Charlie, Alpha, Delta and Monday Bravo, on screen and in the core, and the same
    // when the app opens again.
    @Test
    fun ac6_dragAcrossDaysInTheWeek() {
        val mon = nextMonday
        val wed = nextMonday.plusDays(2)
        val known = listOf("Alpha", "Bravo", "Charlie", "Delta")
        add("Alpha", mon)
        add("Bravo", mon)
        add("Charlie", wed)
        add("Delta", wed)
        launch {
            compose.waitFor("the screen") { runCatching { compose.dateLabel() }.isSuccess }
            showWeek()
            nextWeek(today)
            compose.waitInSection("Delta", wed)
            compose.scrollToRow("Alpha")
            compose.drag(compose.grabPoint("Alpha"), compose.gapAbove("Delta", known))
            waitOrder(wed, "Charlie", "Alpha", "Delta")
            waitOrder(mon, "Bravo")
            compose.waitInSection("Alpha", wed)
            compose.waitFor("Charlie, Alpha, Delta drawn") { drawnInOrder("Charlie", "Alpha", "Delta") }
        }
        launch {
            compose.waitForLabel(weekRange(monday))
            nextWeek(today)
            compose.waitInSection("Alpha", wed)
            compose.waitFor("Charlie, Alpha, Delta after the app opens again") { drawnInOrder("Charlie", "Alpha", "Delta") }
            compose.waitInSection("Bravo", mon)
        }
    }

    // AC-7: next week, Xray dropped on Thursday's empty area is Thursday's only task; Yankee dropped
    // on Friday's heading lands after Echo.
    @Test
    fun ac7_aDropOnAnEmptyDayOrAHeadingLandsAtTheEnd() {
        val mon = nextMonday
        val thu = nextMonday.plusDays(3)
        val fri = nextMonday.plusDays(4)
        add("Xray", mon)
        add("Yankee", mon)
        add("Echo", fri)
        launch {
            compose.waitFor("the screen") { runCatching { compose.dateLabel() }.isSuccess }
            showWeek()
            nextWeek(today)
            compose.waitInSection("Xray", mon)
            compose.scrollToRow("Xray")
            val empty = compose.addRow(thu)?.boundsInRoot?.center ?: throw AssertionError("Xray and Thursday's empty area not both on screen")
            compose.drag(compose.grabPoint("Xray"), empty)
            waitOrder(thu, "Xray")
            compose.waitInSection("Xray", thu)

            compose.scrollToRow("Yankee")
            compose.drag(compose.grabPoint("Yankee"), headingPoint(fri))
            waitOrder(fri, "Echo", "Yankee")
            compose.waitInSection("Yankee", fri)
            assertEquals("Monday after both drops", emptyList<String>(), titlesOn(mon))
        }
    }

    // AC-8: A (subtasks A1, A2) dropped on Wednesday's heading moves with its subtasks; B1 (B's
    // subtask) dropped in a top-level gap of Tuesday is top-level there and B has no subtasks.
    @Test
    fun ac8_crossDayDropsCarrySubtasksAndUnnest() {
        val mon = nextMonday
        val tue = nextMonday.plusDays(1)
        val wed = nextMonday.plusDays(2)
        val known = listOf("Papa", "Papa one", "Papa two", "Bravo", "Bravo one", "Tango", "Uniform")
        val p = add("Papa", mon)
        sub(p, "Papa one")
        sub(p, "Papa two")
        val b = add("Bravo", mon)
        val b1 = sub(b, "Bravo one")
        add("Tango", tue)
        add("Uniform", tue)
        launch {
            compose.waitFor("the screen") { runCatching { compose.dateLabel() }.isSuccess }
            showWeek()
            nextWeek(today)
            compose.waitInSection("Papa", mon)
            compose.scrollToRow("Papa")
            compose.drag(compose.grabPoint("Papa"), headingPoint(wed))
            waitOrder(wed, "Papa", "Papa one", "Papa two")
            compose.waitInSection("Papa two", wed)

            compose.scrollToRow("Bravo one")
            compose.drag(compose.grabPoint("Bravo one"), compose.gapAbove("Uniform", known))
            waitOrder(tue, "Tango", "Bravo one", "Uniform")
            waitStored("Bravo one stored top-level", b1) { it?.parentId == "" }
            waitOrder(mon, "Bravo")
            compose.waitInSection("Bravo one", tue)
            assertEquals("Bravo one's indent (top-level)", compose.leftOf("Tango"), compose.leftOf("Bravo one"))
        }
    }

    /** A day of the current week that is neither [a] nor today, latest first. */
    private fun otherDay(a: LocalDate): LocalDate = (6L downTo 0L).map { monday.plusDays(it) }.first { it != a && it != today }

    // AC-9: unfinished X from earlier this week shows under its day and, carried, under today;
    // either copy dropped on another day's heading leaves X only under that day. The other day is
    // a later one: X dropped on an earlier day would be carried into today again.
    @Test
    fun ac9_aCarriedTaskDroppedOnAnotherDayTakesIt() {
        assumeTrue("needs a day before today in this week (today is Monday)", today.dayOfWeek != DayOfWeek.MONDAY)
        val later = laterDaysThisWeek()
        assumeTrue("needs a day after today in this week to drop on (today is Sunday)", later.isNotEmpty())
        val own = today.minusDays(1)
        for (copy in listOf("its own day's", "today's carried")) {
            runBlocking { planner.freshStart() }
            val x = add("Xray", own)
            add("Alpha")
            launch {
                compose.waitForRow("Alpha")
                showWeek()
                val from = if (copy == "today's carried") today else own
                compose.waitFor("Xray under $own") { runCatching { compose.scrollToHeading(own) }.isSuccess && grabIn("Xray", own) != null }
                // Both points are read after the last scroll: the copy in [from]'s section and a later day's heading.
                val (grab, drop) = onScreenWith("Xray", from, targets = later)
                val (target, to) = drop
                compose.drag(grab, to)
                waitStored("Xray stored on $target ($copy copy)", x) { it?.day == dev.nacx.dayplan.day(offsetOf(target)) }
                compose.waitInSection("Xray", target)
                compose.waitFor("Xray drawn once ($copy copy)") {
                    compose.onAllNodes(androidx.compose.ui.test.hasText("Xray"), useUnmergedTree = true).fetchSemanticsNodes().size == 1
                }
            }
        }
    }

    /** The grab point of the copy of [title] drawn in [day]'s section, inside the list's visible bounds, or null. */
    private fun grabIn(title: String, day: LocalDate): Offset? {
        val list = compose.listBounds()
        val headingTop = compose.heading(day)?.boundsInRoot?.top ?: return null
        val nextTop = compose.heading(day.plusDays(1))?.boundsInRoot?.top ?: Float.POSITIVE_INFINITY
        val node = compose.onAllNodes(androidx.compose.ui.test.hasText(title), useUnmergedTree = true).fetchSemanticsNodes()
            .filter { it.boundsInRoot.top > headingTop && it.boundsInRoot.top < nextTop }.minByOrNull { it.boundsInRoot.top }
            ?: return null
        val r = node.boundsInRoot
        return r.center.takeIf { r.top >= list.top && r.bottom <= list.bottom }
    }

    /**
     * Scrolls the list so that the copy of [title] in [from]'s section and the heading of one of
     * [targets] (days of this week, the first on screen wins) are both on screen, and returns the
     * grab point and that day with its heading's middle, all read after the last scroll.
     */
    private fun onScreenWith(title: String, from: LocalDate, targets: List<LocalDate>): Pair<Offset, Pair<LocalDate, Offset>> {
        val week = (0L..6L).map { monday.plusDays(it) }
        for (anchor in listOf(from, from.minusDays(1), from.minusDays(2)).filter { it in week }) {
            compose.scrollToHeading(anchor)
            compose.waitForIdle()
            val grab = grabIn(title, from) ?: continue
            val list = compose.listBounds()
            val target = targets.filter { it != from }.firstNotNullOfOrNull { d ->
                // Read just under the heading (android-polish snap rule), with the finger still in the list.
                compose.heading(d)?.boundsInRoot
                    ?.takeIf { it.top >= list.top && it.bottom + compose.px(12.dp) + compose.px(READ_GAP) <= list.bottom - compose.px(AUTOSCROLL_EDGE) }
                    ?.let { d to Offset(it.center.x, it.bottom + compose.px(12.dp)) }
            } ?: continue
            return grab to target
        }
        throw AssertionError("no heading of $targets on screen with \"$title\" under $from: \"${compose.screenText()}\"")
    }

    // AC-9: a completed task dragged over another day's section shows no drop line, and released
    // there stays on its day.
    @Test
    fun ac9_aCompletedTaskCantBeDroppedOnAnotherDay() {
        val k = add("Kilo")
        add("Lima", otherDay(today))
        runBlocking { planner.complete(k) }
        launch {
            compose.waitFor("the screen") { runCatching { compose.dateLabel() }.isSuccess }
            compose.tapDone()
            showWeek()
            compose.scrollToRow("Kilo")
            compose.waitInSection("Kilo", today)
            val list = compose.onNodeWithTagUnmerged(TodayTags.LIST)
            // Both points are read after the last scroll.
            val (from, drop) = onScreenWith("Kilo", today, targets = (0L..6L).map { monday.plusDays(it) }.filter { it != today })
            val to = drop.second
            val origin = compose.listBounds().topLeft
            list.performTouchInput {
                down(from - origin)
                advanceEventTime(700)
                for (i in 1..12) moveTo(lerp(from, to, i / 12f) - origin, delayMillis = 16)
            }
            compose.waitForIdle()
            assertFalse("a drop line over another day for a completed task", compose.hasTag(TodayTags.DROP_LINE))
            list.performTouchInput { up() }
            Thread.sleep(800)
            assertEquals("Kilo's stored day", dev.nacx.dayplan.day(0), stored(k)?.day)
            assertEquals("Kilo's stored phase", Phase.PHASE_DONE, stored(k)?.phase)
        }
    }

    // ---- Week rows ----

    // AC-10: in Week, a check tap, a swipe right, a swipe left with Undo, a reorder and a nest
    // within a day, and an add to a day's section are each saved and show in Day for that date.
    @Test
    fun ac10_weekRowsAreFullyEditable() {
        // A later day: Foxtrot added on an earlier one would also show on today's Day (carried).
        val later = laterDaysThisWeek()
        assumeTrue("needs a day after today in this week to add to (today is Sunday)", later.isNotEmpty())
        val addDay = later.last()
        val known = listOf("Alpha", "Bravo", "Charlie", "Delta", "Echo")
        val ids = known.associateWith { add(it) }
        launch {
            compose.waitForRow("Echo")
            showWeek()
            compose.waitInSection("Echo", today)

            compose.tapCheck(ids.getValue("Alpha"))
            waitStored("Alpha in progress", ids.getValue("Alpha")) { it?.phase == Phase.PHASE_DOING }

            compose.swipeRow("Bravo", known, toEnd = true, fraction = 0.6f)
            waitStored("Bravo done", ids.getValue("Bravo")) { it?.phase == Phase.PHASE_DONE }

            compose.swipeRow("Charlie", known, toEnd = false, fraction = 0.6f)
            waitStored("Charlie deleted", ids.getValue("Charlie")) { it == null }
            compose.waitFor("the Undo snackbar") { compose.hasTag(TodayTags.UNDO) }
            compose.tapUndo()
            waitStored("Charlie back", ids.getValue("Charlie")) { it != null }

            compose.waitForRow("Echo")
            compose.drag(compose.grabPoint("Echo"), compose.gapAbove("Delta", known))
            compose.waitFor("Echo above Delta in the core") { titlesOn(today).let { it.indexOf("Echo") in 0 until it.indexOf("Delta") } }
            compose.waitForRow("Delta")
            compose.drag(compose.grabPoint("Delta"), compose.rightPartOf("Echo", known))
            waitStored("Delta under Echo", ids.getValue("Delta")) { it?.parentId == ids.getValue("Echo") }

            compose.scrollToAddRow(addDay)
            val addId = compose.addRow(addDay)!!.id
            compose.onNode(androidx.compose.ui.test.SemanticsMatcher("the add row") { it.id == addId }, useUnmergedTree = true)
                .performSemanticsAction(SemanticsActions.OnClick)
            val line = compose.onNode(hasSetTextAction() and hasAnyAncestor(hasTestTag(TodayTags.LIST)), useUnmergedTree = true)
            compose.waitFor("the inline New task line") { runCatching { line.fetchSemanticsNode() }.isSuccess }
            line.performTextInput("Foxtrot")
            line.performImeAction()
            compose.waitFor("Foxtrot stored on $addDay") { titlesOn(addDay) == listOf("Foxtrot") }
            compose.waitInSection("Foxtrot", addDay)

            compose.showMode(ViewMode.DAY)
            compose.waitForRow("Echo")
            compose.waitFor("Delta under Echo in Day") { compose.shows("Delta") && compose.leftOf("Delta") > compose.leftOf("Echo") }
            assertFalse("Foxtrot shows on today's Day", compose.shows("Foxtrot"))
        }
    }

    // AC-11: with Week on the current week, a task another client adds for a day of the week
    // appears in that day's section without any user action, and its heading's count goes up.
    @Test
    fun ac11_weekIsLive() {
        val day = otherDay(today)
        add("Alpha")
        launch {
            compose.waitForRow("Alpha")
            showWeek()
            compose.scrollToHeading(day)
            assertTrue("the heading of $day counts open tasks before: \"${compose.headingFacts(day, listOf("Alpha"))}\"", !mentions(compose.headingFacts(day, listOf("Alpha")), "1 open"))
            runBlocking { planner.addOnDay("From the Mac", day, OTHER) }
            compose.waitInSection("From the Mac", day)
            compose.scrollToHeading(day)
            compose.waitFor("the heading of $day reads 1 open") { compose.headingFacts(day, listOf("Alpha", "From the Mac")).contains("1 open") }
        }
    }

    // ---- Month grid ----

    // AC-13: on Day on today, the date tap unfolds this month's grid under the header: Monday
    // first, neighbouring months' days shown, today and the shown day marked, the list below it;
    // a second tap folds it.
    @Test
    fun ac13_theDateTapUnfoldsTheMonthGrid() {
        add("Alpha")
        val month = YearMonth.now()
        launch {
            compose.waitForRow("Alpha")
            compose.tapDate()
            compose.waitForGrid(month)
            val first = month.atDay(1)
            val gridStart = mondayOf(first)
            assertTrue("no cell of the grid's first Monday $gridStart", compose.cellShown(gridStart))
            if (gridStart != first) {
                val a = compose.cell(gridStart).boundsInRoot
                val b = compose.cell(first).boundsInRoot
                assertTrue("the neighbouring month's $gridStart isn't on the 1st's row, left of it", a.left < b.left && kotlin.math.abs(a.top - b.top) < 2f)
            }
            assertTrue("today's cell doesn't say today: \"${compose.cellSays(today)}\"", mentions(compose.cellSays(today), "today"))
            assertTrue("today's cell doesn't say selected: \"${compose.cellSays(today)}\"", mentions(compose.cellSays(today), "selected"))
            assertTrue("the list isn't below the grid", compose.topOf("Alpha") > compose.gridBounds(month).bottom)

            compose.tapDate()
            compose.waitFor("the grid folded") { !compose.anyGrid() }
            compose.waitForRow("Alpha")
        }
    }

    // AC-15: with the grid open, › shows the next month, a right swipe on the grid the month
    // before; › twice and Today show this month again, with the grid still open. The day shown
    // doesn't change.
    @Test
    fun ac15_monthPaging() {
        add("Alpha")
        val month = YearMonth.now()
        launch {
            compose.waitForRow("Alpha")
            compose.tapDate()
            compose.waitForGrid(month)
            compose.tapNextDay()
            compose.waitForGrid(month.plusMonths(1))
            compose.swipeGrid(month.plusMonths(1), toRight = true)
            compose.waitForGrid(month)
            Thread.sleep(500)
            assertTrue("a swipe paged more than one month", compose.gridShows(month))
            compose.tapNextDay()
            compose.waitForGrid(month.plusMonths(1))
            compose.tapNextDay()
            compose.waitForGrid(month.plusMonths(2))
            compose.tapToday()
            compose.waitForGrid(month)
            assertTrue("the shown day changed while paging", compose.shows("Alpha"))
            assertTrue("today's cell isn't the selected one", mentions(compose.cellSays(today), "selected"))
        }
    }

    // AC-16: in Day with the grid open, the 5th of the month after next picked folds the grid and
    // shows that day; in Week, a picked day folds the grid and shows its week scrolled to it.
    @Test
    fun ac16_pickingADay() {
        val picked = YearMonth.now().plusMonths(2).atDay(5)
        add("Alpha")
        add("Picked one", picked)
        val inWeek = today.plusDays(16)
        add("Week pick", inWeek)
        launch {
            compose.waitForRow("Alpha")
            compose.tapDate()
            compose.waitForGrid(YearMonth.now())
            compose.tapNextDay()
            compose.tapNextDay()
            compose.waitForGrid(YearMonth.from(picked))
            compose.tapCell(picked)
            compose.waitForRow("Picked one")
            compose.waitFor("the grid folded") { !compose.anyGrid() }
            assertFalse("today's row on the picked day", compose.shows("Alpha"))

            compose.tapToday()
            compose.waitForRow("Alpha")
            showWeek()
            compose.tapDate()
            compose.waitFor("the grid in Week") { compose.anyGrid() }
            if (!compose.cellShown(inWeek)) {
                compose.tapNextDay()
                compose.waitForGrid(YearMonth.from(inWeek))
            }
            compose.tapCell(inWeek)
            compose.waitForLabel(weekRange(mondayOf(inWeek)))
            compose.waitFor("the grid folded in Week") { !compose.anyGrid() }
            compose.waitFor("the picked day's section at the top") {
                val h = compose.heading(inWeek) ?: return@waitFor false
                val list = compose.listBounds()
                h.boundsInRoot.top >= list.top - 1 && h.boundsInRoot.top < list.top + list.height * 0.25f
            }
            compose.waitInSection("Week pick", inWeek)
        }
    }

    /** A day of this month's grid other than today, near its end. */
    private fun cellDay(): LocalDate = monthGrid(YearMonth.now()).last { it != today }

    // AC-17: in Day on today with the grid open, Alpha long-pressed and dropped on another day's
    // cell leaves today's list at once and lands after that day's Zulu; the cells' counts follow.
    // Dropped on today's own cell, a task changes nothing; a completed task can't be dropped on a
    // cell.
    @Test
    fun ac17_aDropOnAMonthCell() {
        val target = cellDay()
        add("Alpha")
        val b = add("Bravo")
        val k = add("Kilo")
        runBlocking { planner.complete(k) }
        add("Zulu", target)
        val before = runBlocking { listOf(b, k).map { planner.storedState(it) } }
        launch {
            compose.waitForRow("Alpha")
            compose.tapDone()
            compose.waitForRow("Kilo")
            compose.tapDate()
            compose.waitForGrid(YearMonth.now())
            assertTrue("the target's cell doesn't count Zulu: \"${compose.cellSays(target)}\"", compose.cellSays(target).contains("1 unfinished"))

            compose.drag(compose.grabPoint("Alpha"), compose.cellRead(target))
            compose.waitForRow("Alpha", shown = false)
            waitOrder(target, "Zulu", "Alpha")
            compose.waitFor("the target's cell counts 2") { compose.cellSays(target).contains("2 unfinished") }

            compose.drag(compose.grabPoint("Bravo"), compose.cellRead(today))
            compose.drag(compose.grabPoint("Kilo"), compose.cellRead(target))
            Thread.sleep(800)
            assertEquals("Bravo and Kilo after drops on today's cell and of a completed task", before, runBlocking { listOf(b, k).map { planner.storedState(it) } })
            waitOrder(target, "Zulu", "Alpha")
        }
    }

    // AC-18: "Move to day…" in Tango's sheet (subtask Tango one) and a day picked move both to the
    // end of that day and Tango leaves today's list; a subtask moved this way is top-level there; a
    // completed task's sheet has no "Move to day…"; picking the task's own day or dismissing
    // changes nothing.
    @Test
    fun ac18_moveToDayFromTheSheet() {
        val target = cellDay()
        val known = listOf("Tango", "Tango one", "Sierra", "Sierra one", "Kilo", "Uniform")
        val t = add("Tango")
        val t1 = sub(t, "Tango one")
        val s = add("Sierra")
        val s1 = sub(s, "Sierra one")
        val k = add("Kilo")
        runBlocking { planner.complete(k) }
        val u = add("Uniform")
        add("Zulu", target)
        launch {
            compose.waitForRow("Uniform")
            compose.tapDone()
            compose.waitForRow("Kilo")

            compose.openSheet("Kilo", known)
            assertFalse("a completed task's sheet offers Move to day…", compose.sheetOffersMoveToDay())
            compose.backOutOfSheet()

            val uBefore = runBlocking { planner.storedState(u) }
            compose.openSheet("Uniform", known)
            compose.moveToDayItem().performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("the sheet's month grid") { compose.cellShown(today) }
            compose.tapCell(today)
            Thread.sleep(800)
            if (compose.sheetShown()) compose.backOutOfSheet()
            compose.openSheet("Uniform", known)
            compose.moveToDayItem().performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("the sheet's month grid") { compose.cellShown(today) }
            compose.backOutOfSheet()
            compose.waitForSheetClosed()
            assertEquals("Uniform after its own day and a dismissal", uBefore, runBlocking { planner.storedState(u) })

            compose.openSheet("Tango", known)
            compose.moveToDayItem().performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("the sheet's month grid") { compose.cellShown(target) }
            compose.tapCell(target)
            compose.waitForRow("Tango", shown = false)
            waitOrder(target, "Zulu", "Tango", "Tango one")
            waitStored("Tango one on the target day", t1) { it?.day == dev.nacx.dayplan.day(offsetOf(target)) }

            compose.waitForSheetClosed()
            compose.openSheet("Sierra one", known)
            compose.moveToDayItem().performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("the sheet's month grid") { compose.cellShown(target) }
            compose.tapCell(target)
            waitStored("Sierra one top-level on the target day", s1) { it?.parentId == "" && it.day == dev.nacx.dayplan.day(offsetOf(target)) }
            waitOrder(target, "Zulu", "Tango", "Tango one", "Sierra one")
        }
    }

    // ---- Header ----

    // AC-19: a long fast horizontal swipe on the header, either way, doesn't change the day shown.
    @Test
    fun ac19_noHeaderSwipe() {
        add("Alpha")
        add("Tomorrow one", today.plusDays(1))
        add("Yesterday one", today.minusDays(1))
        launch {
            compose.waitForRow("Alpha")
            val label = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode().boundsInRoot
            val y = label.center.y
            compose.onRoot().performTouchInput { swipe(Offset(width * 0.9f, y), Offset(width * 0.02f, y), 80) }
            Thread.sleep(800)
            assertTrue("today's row left after a left swipe on the header", compose.shows("Alpha"))
            assertFalse("tomorrow shown after a left swipe on the header", compose.shows("Tomorrow one"))
            compose.onRoot().performTouchInput { swipe(Offset(width * 0.02f, y), Offset(width * 0.9f, y), 80) }
            Thread.sleep(800)
            assertTrue("today's row left after a right swipe on the header", compose.shows("Alpha"))
            assertFalse("yesterday shown after a right swipe on the header", compose.shows("Yesterday one") && !compose.shows("Alpha"))
            assertFalse("a Today control after the swipes (the day changed)", compose.todayPillShown())
        }
    }

    // ---- Nesting hint ----

    // AC-21: with Bravo lifted and held over Alpha's right part, in Day and in Week, the "Subtask of
    // Alpha" hint shows on every frame while the zone is active, never under the lifted row nor
    // under the finger; back over a gap, the hint is gone.
    @Test
    fun ac21_theNestHintStaysVisibleDuringTheDrag() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        for (t in known) add(t)
        launch {
            compose.waitForRow("Charlie")
            checkNestHint(known, "Day")
            showWeek()
            compose.waitInSection("Charlie", today)
            checkNestHint(known, "Week")
        }
    }

    private fun checkNestHint(known: List<String>, where: String) {
        val list = compose.onNodeWithTagUnmerged(TodayTags.LIST)
        val origin = compose.listBounds().topLeft
        val from = compose.grabPoint("Bravo")
        // Where the finger goes for the target to be read at the zone and the gap (android-polish: READ_GAP above it).
        val zone = compose.fingerFor(compose.rightPartOf("Alpha", known))
        val gap = compose.fingerFor(compose.gapAbove("Alpha", known))
        list.performTouchInput {
            down(from - origin)
            advanceEventTime(700)
            for (i in 1..12) moveTo(lerp(from, zone, i / 12f) - origin, delayMillis = 16)
        }
        compose.waitFor("the nest hint ($where)") { hint() != null }
        compose.mainClock.autoAdvance = false
        try {
            for (frame in 0 until 30) {
                val finger = zone + Offset(if (frame % 2 == 0) 4f else -4f, 0f)
                list.performTouchInput { moveTo(finger - origin) }
                compose.mainClock.advanceTimeByFrame()
                val h = hint() ?: throw AssertionError("$where: no \"Subtask of Alpha\" hint at frame $frame")
                val float = compose.onNodeWithTagUnmerged(TodayTags.DRAG_FLOAT).fetchSemanticsNode().boundsInRoot
                assertFalse("$where: the hint $h is under the lifted row $float at frame $frame", h.overlapsStrictly(float))
                assertFalse("$where: the hint $h is under the finger $finger at frame $frame", h.contains(finger))
            }
        } finally {
            compose.mainClock.autoAdvance = true
        }
        list.performTouchInput { moveTo(gap - origin) }
        compose.waitFor("the hint gone over a gap ($where)") { hint() == null }
        val outside = Offset(gap.x, compose.listBounds().top - 80f)
        list.performTouchInput { moveTo(outside - origin); up() }
        Thread.sleep(500)
    }

    /** The bounds of the "Subtask of Alpha" hint, or null when it isn't shown. */
    private fun hint() = compose.onAllNodes(androidx.compose.ui.test.hasText("Subtask of Alpha", substring = true), useUnmergedTree = true)
        .fetchSemanticsNodes().firstOrNull()?.boundsInRoot
}

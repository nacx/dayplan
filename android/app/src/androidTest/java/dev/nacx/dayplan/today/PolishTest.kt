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
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.assertTouchHeightIsEqualTo
import androidx.compose.ui.test.assertTouchWidthIsEqualTo
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.pinch
import androidx.compose.ui.test.swipe
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.height
import androidx.compose.ui.unit.width
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.sync.SyncTags
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.YearMonth
import java.time.temporal.ChronoUnit
import kotlin.math.abs
import dev.nacx.dayplan.proto.dayplan.v1.Task as ProtoTask

/**
 * Android polish on the device (README: test/acceptance/android-polish), against the app's real
 * core (one shared database: each run starts from no tasks and no stored view): the header that never
 * grows (measured on 360 dp at font scale 1.5 and 411 dp at 1.0), the Today control, the Day/Week
 * switch, and the drag landing. Drags run one frame at a time on the paused test clock (FrameDrag)
 * and check, on every frame from the lift to the release, that each landing indicator on screen is
 * clear of the lifted card and of the thumb zone (a 48 dp circle around the finger). A drag aims
 * where the target is read: the finger goes READ_GAP below the reading point (design "Drag": the
 * target is read at a probe READ_GAP above the finger, from an item wholly above it). Dates are the
 * device's; Week fixtures that need days without carry-over use next week.
 */
@RunWith(AndroidJUnit4::class)
class PolishTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forget() {
        HapticTrace.enabled = false
        HapticTrace.events.clear()
        clearPrefs()
    }

    private fun launch(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    /** Starts again from no tasks and no stored view (for a test with several runs). */
    private fun fresh() {
        runBlocking { planner.freshStart() }
        clearPrefs()
    }

    private val today: LocalDate get() = today()
    private val nextMonday: LocalDate get() = mondayOf(today()).plusWeeks(1)

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    private fun sub(parent: String, title: String): String = runBlocking { planner.addSub(parent, title).id }

    private fun titlesOn(day: LocalDate): List<String> = runBlocking { planner.titlesOn(day) }

    private fun stored(id: String): ProtoTask? = runBlocking { planner.stored(id) }

    private fun storedStates(ids: List<String>) = runBlocking { ids.map { planner.storedState(it) } }

    /** Waits until [day]'s view (each top-level task followed by its subtasks) reads [titles]. */
    private fun waitOrder(day: LocalDate, titles: List<String>) =
        compose.waitFor("the stored order of $day $titles (it is ${titlesOn(day)})") { titlesOn(day) == titles }

    private fun waitStored(what: String, id: String, ok: (ProtoTask?) -> Boolean) = compose.waitFor(what) { ok(stored(id)) }

    /** Whether the rows [titles] are drawn top to bottom in that order. */
    private fun drawnInOrder(titles: List<String>): Boolean =
        titles.all { compose.shows(it) } && titles.zipWithNext().all { (a, b) -> compose.topOf(a) < compose.topOf(b) }

    /** Steps the shown day (Day) or week (Week) [n] times with › (‹ when negative), waiting for each step. */
    private fun step(n: Int) = repeat(abs(n)) {
        val before = compose.dateSays()
        if (n > 0) compose.tapNextDay() else compose.tapPreviousDay()
        compose.waitFor("the header to step from \"$before\"") { runCatching { compose.dateSays() }.getOrNull().let { it != null && it != before } }
    }

    /** Chooses Week and waits for the section of [day]. */
    private fun showWeekOf(day: LocalDate) {
        compose.showMode(ViewMode.WEEK)
        compose.waitFor("Week on the week of $day") { compose.modeSelected(ViewMode.WEEK) == true && compose.heading(day) != null }
    }

    /** Chooses Day and waits for it (no Week heading of [day]). */
    private fun showDayOf(day: LocalDate) {
        compose.showMode(ViewMode.DAY)
        compose.waitFor("Day on $day") { compose.modeSelected(ViewMode.DAY) == true && compose.heading(day) == null && compose.dateNames(day) }
    }

    /** Whether the date button says the grid is open. */
    private fun gridOpen(): Boolean = runCatching { compose.dateSays() }.getOrNull()?.contains("hide month") == true

    /** Taps › until the open grid shows [month] (at most 30 months ahead). */
    private fun pageGridTo(month: YearMonth) {
        repeat(30) {
            if (compose.gridShows(month)) return
            compose.tapNextDay()
            compose.waitForIdle()
        }
        compose.waitForGrid(month)
    }

    // ---- Header ----

    /**
     * Walks the header through every state of AC-1, calling [check] in each with the view shown and
     * whether the Today control should show. Day on today comes first. Needs a task "Alpha" today.
     */
    private fun walkHeaderStates(where: String, check: (state: String, mode: ViewMode, todayShown: Boolean) -> Unit) {
        compose.waitFor("$where: the header with the sync entry") {
            runCatching { compose.dateSays() }.isSuccess && compose.hasTag(SyncTags.ENTRY)
        }
        // The view is remembered across launches: a previous walk may end in Week.
        if (compose.modeSelected(ViewMode.DAY) != true) showDayOf(today)
        compose.waitFor("$where: Alpha") { compose.shows("Alpha") }
        check("$where, Day on today", ViewMode.DAY, false)

        // Day on a weekday away from today, in the same year (the Today control shows).
        val away = (2L..6L).map { today.plusDays(it) }.firstOrNull { it.year == today.year }
            ?: (2L..6L).map { today.minusDays(it) }.first { it.year == today.year }
        step(ChronoUnit.DAYS.between(today, away).toInt())
        compose.waitForDateNamed(away)
        check("$where, Day on $away", ViewMode.DAY, true)

        // Day on a date in another year: 5 February next year, picked in the grid.
        val other = LocalDate.of(today.year + 1, 2, 5)
        compose.tapDate()
        compose.waitFor("the grid open") { gridOpen() }
        pageGridTo(YearMonth.from(other))
        compose.tapCell(other)
        compose.waitForDateNamed(other)
        compose.waitFor("the grid folded") { !gridOpen() }
        check("$where, Day on $other", ViewMode.DAY, true)

        // Week on this week.
        compose.tapToday()
        compose.waitForDateNamed(today)
        showWeekOf(today)
        compose.waitFor("no Today control on this week") { !compose.todayPillShown() }
        check("$where, Week on this week", ViewMode.WEEK, false)

        // Week on next week.
        step(1)
        compose.waitFor("next week") { compose.heading(today.plusWeeks(1)) != null }
        check("$where, Week on next week", ViewMode.WEEK, true)

        // The cross-year week (28 Dec – 3 Jan), picked in the grid: the week of the next 1 January that isn't a Monday.
        val jan1 = generateSequence(LocalDate.of(today.year + 1, 1, 1)) { it.plusYears(1) }.first { it.dayOfWeek != DayOfWeek.MONDAY }
        compose.tapDate()
        compose.waitFor("the grid open in Week") { gridOpen() }
        pageGridTo(YearMonth.from(jan1))
        compose.tapCell(jan1)
        compose.waitFor("the week of $jan1") { compose.heading(jan1) != null && !gridOpen() }
        check("$where, Week on the cross-year week of $jan1", ViewMode.WEEK, true)

        // Day with the grid open on today's month.
        compose.tapToday()
        compose.waitFor("this week") { compose.heading(today) != null && !compose.todayPillShown() }
        showDayOf(today)
        compose.tapDate()
        compose.waitForGrid(YearMonth.now())
        check("$where, Day with the grid open on today's month", ViewMode.DAY, false)

        // Day with the grid paged to another month.
        compose.tapNextDay()
        compose.waitForGrid(YearMonth.now().plusMonths(1))
        compose.waitFor("the Today control") { compose.todayPillShown() }
        check("$where, Day with the grid paged to next month", ViewMode.DAY, true)

        // Week with the grid paged to another month.
        compose.tapToday()
        compose.waitForGrid(YearMonth.now())
        compose.tapDate()
        compose.waitFor("the grid folded") { !gridOpen() }
        showWeekOf(today)
        compose.tapDate()
        compose.waitForGrid(YearMonth.now())
        compose.tapNextDay()
        compose.waitForGrid(YearMonth.now().plusMonths(1))
        compose.waitFor("the Today control") { compose.todayPillShown() }
        check("$where, Week with the grid paged to next month", ViewMode.WEEK, true)
    }

    // AC-1: at 360 dp and font scale 1.5 with the sync entry shown, no header state is taller than Day
    // on today (within 1 dp): Day away from today and in another year, Week on this week, next week
    // and the cross-year week, the grid open on today's month, and the grid paged in Day and in Week;
    // the same at 411 dp and the default font scale. The Today control shows when it does today, and
    // (AC-13) the switch shows which view is current in every state.
    @Test
    fun ac1_theHeaderNeverGrows() {
        add("Alpha")
        for ((width, font) in listOf(360 to 1.5f, 411 to 1.0f)) {
            withScreen(width, font) {
                launch {
                    var reference = 0f
                    walkHeaderStates("$width dp, font $font") { state, mode, todayShown ->
                        compose.waitForIdle()
                        val height = compose.headerHeightDp()
                        if (reference == 0f) {
                            reference = height
                        } else {
                            assertTrue("$state: the header is $height dp, taller than Day on today's $reference dp", height <= reference + 1f)
                        }
                        assertEquals("$state: the Today control shown", todayShown, compose.todayPillShown())
                        assertEquals("$state: the Day option selected (AC-13)", mode == ViewMode.DAY, compose.modeSelected(ViewMode.DAY))
                        assertEquals("$state: the Week option selected (AC-13)", mode == ViewMode.WEEK, compose.modeSelected(ViewMode.WEEK))
                    }
                }
            }
        }
    }

    /** The label's text layout, from its semantics (laid out on the UI thread). */
    private fun labelLayout(): TextLayoutResult {
        val node = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode()
        val results = mutableListOf<TextLayoutResult>()
        compose.runOnUiThread { node.config[SemanticsActions.GetTextLayoutResult].action?.invoke(results) }
        return results.firstOrNull() ?: throw AssertionError("no text layout for the header label")
    }

    /** The header's controls the label must not overlap: ‹ ›, Today, the sync entry, the switch's options and the counts. */
    private fun headerControls(): List<Pair<String, Rect>> {
        val tagged = listOf(TodayTags.PREV_DAY, TodayTags.NEXT_DAY, TodayTags.TODAY_PILL, SyncTags.ENTRY, TodayTags.VIEW_DAY, TodayTags.VIEW_WEEK).flatMap { tag ->
            compose.onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().map { tag to it.boundsInRoot }
        }
        val counts = compose.onAllNodes(hasAnyAncestor(hasTestTag(TodayTags.HEADER)), useUnmergedTree = true).fetchSemanticsNodes().filter { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { Regex("\\d+ (open|in progress|done)").containsMatchIn(norm(it.text)) }
        }.map { "the counts" to it.boundsInRoot }
        val done = compose.onAllNodes(doneToggle).fetchSemanticsNodes().map { "the done count" to it.boundsInRoot }
        return tagged + counts + done
    }

    /** Fails unless the label shows in full (no ellipsis, no mid-word break, not clipped) and no header control overlaps it. */
    private fun checkLabel(state: String) {
        val node = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode()
        val text = node.config.getOrNull(SemanticsProperties.Text).orEmpty().joinToString("") { it.text }
        val layout = labelLayout()
        for (i in 0 until layout.lineCount) assertFalse("$state: line $i of \"$text\" is ellipsized", layout.isLineEllipsized(i))
        assertEquals("$state: \"$text\" isn't laid out in full", text.length, layout.getLineEnd(layout.lineCount - 1, visibleEnd = true))
        for (i in 0 until layout.lineCount - 1) {
            val end = layout.getLineEnd(i)
            val atSpace = text.getOrNull(end - 1)?.isWhitespace() == true || text.getOrNull(end)?.isWhitespace() == true
            assertTrue("$state: \"$text\" wraps mid-word after \"${text.substring(0, end)}\"", atSpace)
        }
        assertFalse("$state: \"$text\" is wider than its box", layout.didOverflowWidth)
        assertFalse("$state: \"$text\" is taller than its box", layout.didOverflowHeight)
        val label = node.boundsInRoot
        val textBox = Rect(label.left, label.top, label.left + layout.size.width, label.top + layout.size.height)
        val header = compose.onNodeWithTagUnmerged(TodayTags.HEADER).fetchSemanticsNode().boundsInRoot
        assertTrue("$state: \"$text\" $textBox is clipped by the header $header", textBox.left >= header.left - 1 && textBox.right <= header.right + 1 && textBox.top >= header.top - 1 && textBox.bottom <= header.bottom + 1)
        for ((name, bounds) in headerControls()) {
            assertFalse("$state: $name $bounds overlaps the label \"$text\" $textBox", textBox.overlapsStrictly(bounds))
        }
    }

    /** Fails unless [node] ([name]) takes touches over at least 48 × 48 dp: its own size, or Compose's minimum touch target around it. */
    private fun assertTarget(state: String, name: String, node: SemanticsNodeInteraction) {
        val b = node.getUnclippedBoundsInRoot()
        val wide = b.width >= 47.5.dp || runCatching { node.assertTouchWidthIsEqualTo(48.dp, 0.5.dp) }.isSuccess
        val tall = b.height >= 47.5.dp || runCatching { node.assertTouchHeightIsEqualTo(48.dp, 0.5.dp) }.isSuccess
        assertTrue("$state: $name's touch target is ${b.width} × ${b.height}, under 48 × 48 dp", wide && tall)
    }

    /** Fails unless every tappable header control has a touch target of at least 48 × 48 dp. */
    private fun checkTargets(state: String) {
        val tags = listOf(TodayTags.PREV_DAY, TodayTags.NEXT_DAY, TodayTags.TODAY_PILL, SyncTags.ENTRY, TodayTags.VIEW_DAY, TodayTags.VIEW_WEEK, TodayTags.DATE_BUTTON)
        for (tag in tags.filter { compose.hasTag(it) }) assertTarget(state, tag, compose.onNode(hasTestTag(tag)))
        if (compose.onAllNodes(doneToggle).fetchSemanticsNodes().isNotEmpty()) assertTarget(state, "the done count", compose.onNode(doneToggle))
    }

    // AC-2: in every state of AC-1 (360 dp at 1.5 and 411 dp at 1.0), the date or range label shows its
    // full text (not ellipsized, broken mid-word or clipped), overlaps no other header control, and
    // every tappable header control has a 48 × 48 dp touch target.
    @Test
    fun ac2_theDateLabelIsWholeAndUncovered() {
        add("Alpha")
        for ((width, font) in listOf(360 to 1.5f, 411 to 1.0f)) {
            withScreen(width, font) {
                launch {
                    walkHeaderStates("$width dp, font $font") { state, _, _ ->
                        compose.waitForIdle()
                        checkLabel(state)
                        checkTargets(state)
                    }
                }
            }
        }
    }

    // AC-3: on Day 8 days ahead, a tap on the Today control (a button "Go to today") shows today and the
    // control is gone; on Week on another week it shows this week; with the grid paged two months
    // ahead it shows today's month, the grid still open.
    @Test
    fun ac3_theTodayControlWorksAndIsNamed() {
        add("Alpha")
        add("Later one", today.plusDays(8))
        launch {
            compose.waitForRow("Alpha")
            step(8)
            compose.waitForRow("Later one")
            compose.waitFor("the Today control") { compose.todayPillShown() }
            val control = compose.onNode(hasTestTag(TodayTags.TODAY_PILL)).fetchSemanticsNode()
            assertEquals("the Today control's role", androidx.compose.ui.semantics.Role.Button, control.config.getOrNull(SemanticsProperties.Role))
            assertTrue("the Today control says \"${control.said()}\"", control.said().contains("go to today"))
            compose.onNode(hasTestTag(TodayTags.TODAY_PILL)).performClick()
            compose.waitForRow("Alpha")
            compose.waitForDateNamed(today)
            compose.waitFor("the Today control gone in Day") { !compose.todayPillShown() }

            showWeekOf(today)
            step(1)
            compose.waitFor("the Today control on next week") { compose.todayPillShown() }
            compose.onNode(hasTestTag(TodayTags.TODAY_PILL)).performClick()
            compose.waitFor("this week again") { compose.heading(today) != null && compose.sectionOf("Alpha", mondayOf(today)) == today }
            compose.waitFor("the Today control gone in Week") { !compose.todayPillShown() }

            showDayOf(today)
            compose.tapDate()
            compose.waitForGrid(YearMonth.now())
            compose.tapNextDay()
            compose.waitForGrid(YearMonth.now().plusMonths(1))
            compose.tapNextDay()
            compose.waitForGrid(YearMonth.now().plusMonths(2))
            compose.waitFor("the Today control with the grid paged") { compose.todayPillShown() }
            compose.onNode(hasTestTag(TodayTags.TODAY_PILL)).performClick()
            compose.waitForGrid(YearMonth.now())
            compose.waitFor("the Today control gone with the grid back") { !compose.todayPillShown() }
            assertTrue("the grid isn't open after Today", gridOpen())
        }
    }

    // ---- Drag landing ----

    /** The reading point for the gap above [title]'s row, at [x]: its lower part (the row's top edge, never a nest). */
    private fun gapAbove(title: String, known: Collection<String>, x: Float): Offset {
        val r = compose.rowBounds(title, known)
        return Offset(x, r.top + r.height * 0.8f)
    }

    /**
     * Fails unless the landing gap opens at the edge [y] (within 4 dp; android-ui-tweaks D-C replaced the
     * line). [y] is read from the rows as they show now, and the row below the gap has slid down by it,
     * so the gap's bottom sits on that row's top; with nothing below ([slid] false) its top is at [y].
     */
    private fun assertLineAt(where: String, y: Float, slid: Boolean = true) {
        val line = compose.lineBounds() ?: throw AssertionError("$where: no landing gap: \"${compose.screenText()}\"")
        val at = if (slid) line.bottom else line.top
        assertTrue("$where: the gap (${line.top}..${line.bottom}) isn't at y $y", abs(at - y) <= compose.px(4.dp))
    }

    /**
     * Brings [title]'s row on screen during the drag, well above the list's bottom edge: when it isn't,
     * holds the finger at the bottom edge until autoscroll shows it, then moves away from the edge.
     */
    private fun FrameDrag.reach(title: String, known: Collection<String>) {
        val list = compose.listBounds()
        val margin = compose.px(112.dp)
        fun ready() = compose.shows(title) && compose.rowBounds(title, known).let { it.top >= list.top && it.bottom <= list.bottom - margin }
        if (ready()) return
        moveTo(Offset(finger.x, list.bottom - compose.px(12.dp)), 12)
        holdUntil("\"$title\" scrolled into view by autoscroll") { ready() }
        moveTo(Offset(finger.x, list.center.y), 8)
        hold(6)
    }

    // AC-5: with A, B, C, D, D lifted and held for 1 s where the target is the gap between A and B shows
    // the insertion line there, and on every frame from the lift to the release the line is clear of
    // the lifted card and the thumb zone; released, the order is A, D, B, C. The same for A moved down
    // to the gap between C and D, and for touches near the list's left edge and near its right edge
    // (grabbed near the right edge, where the nest zone is).
    @Test
    fun ac5_theInsertionLineIsVisibleAndIsWhereItLands() {
        val known = listOf("Alpha", "Bravo", "Charlie", "Delta")
        val cases = listOf(
            Triple("Delta", "Bravo", listOf("Alpha", "Delta", "Bravo", "Charlie")),
            Triple("Alpha", "Delta", listOf("Bravo", "Charlie", "Alpha", "Delta")),
        )
        for ((moved, below, order) in cases) for (rightEdge in listOf(false, true)) {
            val where = "$moved to the gap above $below, near the ${if (rightEdge) "right" else "left"} edge"
            fresh()
            for (t in known) add(t)
            launch {
                compose.waitForRow("Delta")
                val list = compose.listBounds()
                val x = if (rightEdge) list.right - compose.px(16.dp) else list.left + compose.px(16.dp)
                val m = compose.rowBounds(moved, known)
                val grab = if (rightEdge) Offset(m.right - compose.px(24.dp), m.center.y) else compose.grabPoint(moved)
                val read = gapAbove(below, known, x)
                FrameDrag(compose, compose.indicatorsClear(where)).run {
                    lift(grab)
                    moveTo(compose.fingerFor(read), 24)
                    hold(60)
                    assertLineAt(where, compose.rowBounds(below, known).top)
                }
                waitOrder(today, order)
                compose.waitFor("$where: $order drawn") { drawnInOrder(order) }
            }
        }
    }

    // AC-6: with A and B top-level, B lifted and held over A's nest zone, in Day and in Week, shows the
    // "Subtask of A" hint and A's nesting tint; on every frame neither the hint nor A's tinted row is
    // under the lifted card or in the thumb zone; back over a gap the hint is gone; released over the
    // zone, B is A's subtask. Supersedes android-calendar AC-21.
    @Test
    fun ac6_theNestHintAndTheTargetAreVisible() {
        val known = listOf("Alpha", "Bravo")
        for (mode in ViewMode.entries) {
            fresh()
            val a = add("Alpha")
            val b = add("Bravo")
            launch {
                compose.waitForRow("Bravo")
                if (mode == ViewMode.WEEK) {
                    showWeekOf(today)
                    compose.waitInSection("Bravo", today)
                }
                val ra = compose.rowBounds("Alpha", known)
                val rb = compose.rowBounds("Bravo", known)
                // B's own (lifted) space on its right part: the nest zone of the row above it, A.
                val zone = compose.fingerFor(Offset(rb.left + rb.width * 0.85f, rb.top + rb.height * 0.3f))
                val gap = compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.8f))
                FrameDrag(compose, compose.indicatorsClear("$mode, nesting", nestRow = "Alpha", known = known)).run {
                    lift(compose.grabPoint("Bravo"))
                    moveTo(zone, 16)
                    hold(60)
                    val hint = compose.hintBounds() ?: throw AssertionError("$mode: no nest hint over Alpha's zone: \"${compose.screenText()}\"")
                    assertTrue("$mode: the hint doesn't name Alpha", compose.onAllNodes(androidx.compose.ui.test.hasText("Subtask of Alpha", substring = true), useUnmergedTree = true).fetchSemanticsNodes().any { it.boundsInRoot == hint })
                    // android-ui-tweaks D-C: the nest shows as an indented, labelled gap under Alpha (no row tint).
                    val gapBox = compose.lineBounds() ?: throw AssertionError("$mode: no landing gap for the nest")
                    assertTrue("$mode: the hint $hint isn't inside the gap $gapBox", gapBox.contains(hint.center))
                    assertTrue("$mode: the nest gap $gapBox isn't under Alpha ${ra}", gapBox.top >= ra.bottom - 2f)
                    moveTo(gap, 12)
                    hold(20)
                    assertNull("$mode: the hint still shows over a gap", compose.hintBounds())
                    moveTo(zone, 12)
                    hold(30)
                    assertTrue("$mode: no hint back over the zone", compose.hintBounds() != null)
                }
                waitStored("$mode: Bravo stored under Alpha", b) { it?.parentId == a }
            }
        }
    }

    // AC-7: in Week (next week), with Thursday holding P, Q and Monday's M lifted, the target on the gap
    // between P and Q shows that gap's line, and on Friday's heading (the end of Friday) Friday's end
    // indicator; on every frame the indicator is clear of the lifted card and the thumb zone. Released
    // on the gap, Thursday reads P, M, Q; released on Friday's heading, M is last on Friday.
    @Test
    fun ac7_anotherDaysLandingIsVisible() {
        val mon = nextMonday
        val thu = nextMonday.plusDays(3)
        val fri = nextMonday.plusDays(4)
        val known = listOf("Mike", "Papa", "Quebec", "Foxtrot")
        for (endOfFriday in listOf(false, true)) {
            val where = if (endOfFriday) "Week, the end of Friday" else "Week, the gap between P and Q"
            fresh()
            add("Mike", mon)
            add("Papa", thu)
            add("Quebec", thu)
            add("Foxtrot", fri)
            launch {
                compose.waitFor("the screen") { runCatching { compose.dateSays() }.isSuccess }
                showWeekOf(today)
                step(1)
                compose.waitInSection("Mike", mon)
                compose.scrollToHeading(mon)
                compose.waitForIdle()
                val list = compose.listBounds()
                val x = list.left + list.width * 0.3f
                FrameDrag(compose, compose.indicatorsClear(where, known = known)).run {
                    lift(compose.grabPoint("Mike"))
                    reach("Quebec", known)
                    moveTo(compose.fingerFor(gapAbove("Quebec", known, x)), 20)
                    hold(30)
                    assertLineAt("$where: the gap between P and Q", compose.rowBounds("Quebec", known).top)
                    if (endOfFriday) {
                        reach("Foxtrot", known)
                        // The target is read from the rows' laid-out places: an open gap above Foxtrot has
                        // slid it down on screen by its height (android-ui-tweaks D-C).
                        val shown = compose.rowBounds("Foxtrot", known)
                        val slid = compose.lineBounds()?.takeIf { it.bottom <= shown.top + 1f }?.height ?: 0f
                        val f = shown.translate(0f, -slid)
                        moveTo(compose.fingerFor(Offset(x, f.top + f.height * 0.25f)), 20)
                        hold(30)
                        val head = compose.dropHeadBounds() ?: throw AssertionError("$where: no end-of-day indicator on Friday's heading: \"${compose.screenText()}\"")
                        val friday = compose.heading(fri)?.boundsInRoot ?: throw AssertionError("$where: Friday's heading isn't on screen")
                        assertTrue("$where: the end indicator $head isn't on Friday's heading $friday", head.overlapsStrictly(friday))
                        // Its gap, when it clears the thumb, opens under Friday's last row (Foxtrot).
                        compose.lineBounds()?.let { g ->
                            assertTrue("$where: the end of Friday's gap $g isn't under Foxtrot $f", abs(g.top - f.bottom) <= compose.px(4.dp))
                        }
                    }
                }
                if (endOfFriday) {
                    waitOrder(fri, listOf("Foxtrot", "Mike"))
                    compose.waitInSection("Mike", fri)
                } else {
                    waitOrder(thu, listOf("Papa", "Mike", "Quebec"))
                    compose.waitInSection("Mike", thu)
                }
                assertEquals("$where: Monday after the drop", emptyList<String>(), titlesOn(mon))
            }
        }
    }

    // AC-8: in Day on today with the grid open, A lifted and moved so the target is the 30th's cell (or
    // a cell of the grid's top row) highlights that cell; on every frame while it is the target the cell
    // is clear of the lifted card and the thumb zone; released, A is on that day (android-calendar AC-17).
    @Test
    fun ac8_theHighlightedCellIsVisible() {
        val month = YearMonth.now()
        val thirtieth = month.atDay(minOf(30, month.lengthOfMonth())).let { if (it == today) month.atDay(28) else it }
        val topRow = monthGrid(month).take(7).first { it != today }
        for (target in listOf(thirtieth, topRow)) {
            val where = "the cell of $target"
            fresh()
            val a = add("Alpha")
            add("Bravo")
            launch {
                compose.waitForRow("Bravo")
                compose.tapDate()
                compose.waitForGrid(month)
                val c = compose.cell(target).boundsInRoot
                val inner = Rect(c.left + c.width * 0.1f, c.top + c.height * 0.1f, c.right - c.width * 0.1f, c.bottom - c.height * 0.1f)
                val plain = compose.meanColor(inner)
                // The probe just under the cell: the cell above the probe, in its column.
                val finger = compose.fingerFor(Offset(c.center.x, c.bottom + compose.px(6.dp)))
                var hovering = false
                val check = compose.indicatorsClear(where) { if (hovering) listOf("the highlighted cell" to c) else emptyList() }
                FrameDrag(compose, check).run {
                    lift(compose.grabPoint("Alpha"))
                    moveTo(finger, 24)
                    hovering = true
                    hold(2)
                    assertTrue("$where: the cell isn't highlighted", colorDistance(plain, compose.meanColor(inner)) > 4f)
                    hold(60)
                    assertTrue("$where: the cell isn't highlighted after 1 s", colorDistance(plain, compose.meanColor(inner)) > 4f)
                }
                waitStored("$where: Alpha stored on $target", a) { it?.day == dev.nacx.dayplan.day(offsetOf(target)) }
                // An unfinished task dropped on a past day carries back into today (android-calendar edge cases).
                compose.waitForRow("Alpha", shown = target < today)
            }
        }
    }

    /** The pinned landing label's text, normalized ("" when it isn't shown). */
    private fun landingLabel(): String =
        compose.onAllNodes(hasTestTag(TodayTags.LANDING), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()
            ?.config?.getOrNull(SemanticsProperties.Text).orEmpty().joinToString("") { norm(it.text) }

    // AC-8 (review r1 FX-2): with the grid open and the list scrolled, a finger held at the list's top
    // edge autoscrolls while the probe sits within the grid's slack: on every frame at most one indicator
    // shows (an insertion line, or a month cell named by the label, never both), and the release does
    // what the last frame showed.
    @Test
    fun ac8_oneIndicatorWhileAutoscrollingUnderTheGrid() {
        val titles = (1..40).map { "Row %02d".format(it) }
        val ids = titles.map { add(it) }
        val moved = "Row 30"
        launch {
            compose.waitForRow("Row 01")
            compose.tapDate()
            compose.waitForGrid(YearMonth.now())
            compose.scrollToRow(moved)
            compose.waitForIdle()
            val list = compose.listBounds()
            val x = list.left + list.width * 0.3f
            val cellLabel = Regex("^→ \\d+ \\p{L}+( \\d{4})?$")
            var lastLine = false
            var lastCell = false
            var sawCell = false
            FrameDrag(compose, { frame, _ ->
                val line = compose.lineBounds() != null
                val cell = cellLabel.matches(landingLabel())
                assertFalse("frame $frame: a line and a month cell both show (label \"${landingLabel()}\")", line && cell)
                lastLine = line
                lastCell = cell
                sawCell = sawCell || cell
            }).run {
                lift(compose.grabPoint(moved))
                // The finger in the autoscroll edge (< 48 dp), the probe (32 dp above) just inside the
                // list's top, within the grid's 24 dp slack: a cell and a list target both reachable.
                moveTo(Offset(x, list.top + compose.px(40.dp)), 20)
                hold(90)
            }
            // The setup must reach the case under test: a hovered cell while the list could show a line.
            assertTrue("no frame hovered a month cell: the probe never reached the grid's slack", sawCell)
            val i = titles.indexOf(moved)
            when {
                lastCell -> waitStored("Row 30 moved to the hovered cell's day", ids[i]) { it?.day != dev.nacx.dayplan.day(0) }
                lastLine -> waitStored("Row 30 stayed today (a reorder)", ids[i]) { it?.day == dev.nacx.dayplan.day(0) }
                else -> waitStored("Row 30 unchanged", ids[i]) { it?.day == dev.nacx.dayplan.day(0) }
            }
        }
    }

    // AC-9: in Day with 40 tasks, a task dragged to the list's bottom edge autoscrolls the list; released
    // in the last gap it is last, and dragged back up (autoscrolling) and released in the first gap it
    // is first; on every frame, scrolling ones included, the indicator is clear of the lifted card and
    // the thumb zone.
    @Test
    fun ac9_edgesAndAutoscrollKeepTheLandingVisible() {
        val titles = (1..40).map { "Row %02d".format(it) }
        for (t in titles) add(t)
        val moved = "Row 05"
        launch {
            compose.waitForRow("Row 01")
            val list = compose.listBounds()
            val x = list.left + list.width * 0.3f
            FrameDrag(compose, compose.indicatorsClear("Day, to the last gap")).run {
                lift(compose.grabPoint(moved))
                moveTo(Offset(x, list.bottom - compose.px(12.dp)), 20)
                holdUntil("the list autoscrolled to Row 40") { compose.shows("Row 40") && compose.rowBounds("Row 40", titles).bottom <= list.bottom + 1 }
                hold(30)
                val last = compose.rowBounds("Row 40", titles)
                moveTo(compose.fingerFor(Offset(x, last.bottom + compose.px(4.dp))), 12)
                hold(30)
                assertLineAt("Day, the last gap", compose.rowBounds("Row 40", titles).bottom, slid = false)
            }
            waitOrder(today, titles.filter { it != moved } + moved)

            compose.scrollToRow(moved)
            compose.waitForIdle()
            FrameDrag(compose, compose.indicatorsClear("Day, to the first gap")).run {
                lift(compose.grabPoint(moved))
                moveTo(Offset(x, list.top + compose.px(12.dp)), 20)
                holdUntil("the list autoscrolled back to Row 01") { compose.shows("Row 01") && compose.rowBounds("Row 01", titles).top >= list.top - 1 }
                hold(30)
                val first = compose.rowBounds("Row 01", titles)
                moveTo(compose.fingerFor(Offset(x, first.top + first.height * 0.3f)), 12)
                hold(30)
                assertLineAt("Day, the first gap", compose.rowBounds("Row 01", titles).top)
            }
            waitOrder(today, listOf(moved) + titles.filter { it != moved })
        }
    }

    /** Fails if any landing indicator shows. */
    private fun assertNoIndicator(where: String) =
        assertEquals("$where: an indicator shows", emptyList<Pair<String, Rect>>(), compose.landingIndicators())

    // AC-10: released where no indicator shows, nothing changes: outside the list (over the header),
    // over the task's own place, a completed task over another day in Week, and a task over today's own
    // month cell; no sheet opens and nothing floats after the release.
    @Test
    fun ac10_noIndicatorMeansNoChange() {
        val known = listOf("Alpha", "Bravo", "Charlie", "Kilo", "Oscar")
        val ids = listOf("Alpha", "Bravo", "Charlie").map { add(it) }
        val k = add("Kilo")
        runBlocking { planner.complete(k) }
        val other = if (today.dayOfWeek != DayOfWeek.SUNDAY) today.plusDays(1) else today.minusDays(1)
        val o = add("Oscar", other)
        val all = ids + k + o
        val before = storedStates(all)
        val order = titlesOn(today)
        // Count the drops the app sends (EditTiming.releases) instead of sleeping and hoping none came.
        EditTiming.enabled = true
        val sentBefore = EditTiming.releases.get()
        fun unchanged(how: String) {
            // The release ran on the main thread: once idle, a drop would have been sent (and counted).
            compose.waitForIdle()
            assertEquals("a drop was sent after a release $how", sentBefore, EditTiming.releases.get())
            assertEquals("the stored tasks after a release $how", before, storedStates(all))
            assertEquals("today's order after a release $how", order, titlesOn(today))
            assertFalse("a sheet opened after a release $how", compose.sheetShown())
            assertFalse("a lifted row still floats after a release $how", compose.hasTag(TodayTags.DRAG_FLOAT))
        }
        try {
            launch {
                compose.waitForRow("Charlie")
                val list = compose.listBounds()
                val x = list.left + list.width * 0.3f

                // Outside the list: over the header.
                val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
                FrameDrag(compose, compose.indicatorsClear("outside the list", known = known)).run {
                    lift(compose.grabPoint("Bravo"))
                    moveTo(header, 16)
                    hold(30)
                    assertNoIndicator("over the header")
                }
                unchanged("outside the list")

                // Over its own place: Bravo's own space, after Alpha.
                val rb = compose.rowBounds("Bravo", known)
                FrameDrag(compose, compose.indicatorsClear("its own place", known = known)).run {
                    lift(compose.grabPoint("Bravo"))
                    moveTo(compose.grabPoint("Charlie"), 12)
                    moveTo(compose.fingerFor(Offset(x, rb.top + rb.height * 0.3f)), 12)
                    hold(30)
                    assertNoIndicator("over its own place")
                }
                unchanged("over its own place")

                // Over today's own month cell.
                compose.tapDate()
                compose.waitForGrid(YearMonth.now())
                val own = compose.cell(today).boundsInRoot
                FrameDrag(compose, compose.indicatorsClear("today's cell", known = known)).run {
                    lift(compose.grabPoint("Bravo"))
                    moveTo(compose.fingerFor(Offset(own.center.x, own.bottom + compose.px(6.dp))), 20)
                    hold(30)
                    assertNoIndicator("over today's own cell")
                }
                unchanged("over today's own cell")
                compose.tapDate()
                compose.waitFor("the grid folded") { !gridOpen() }

                // A completed task over another day in Week.
                compose.tapDone()
                compose.waitForRow("Kilo")
                showWeekOf(today)
                compose.scrollToHeading(minOf(other, today))
                compose.waitForIdle()
                compose.waitFor("Kilo and Oscar on screen") { compose.shows("Kilo") && compose.shows("Oscar") }
                val ro = compose.rowBounds("Oscar", known)
                FrameDrag(compose, compose.indicatorsClear("a completed task over $other", known = known)).run {
                    lift(compose.grabPoint("Kilo"))
                    moveTo(compose.fingerFor(Offset(x, ro.top + ro.height * 0.25f)), 16)
                    hold(20)
                    assertNoIndicator("a completed task over the end of $other")
                    moveTo(compose.fingerFor(Offset(x, ro.top + ro.height * 0.8f)), 8)
                    hold(20)
                    assertNoIndicator("a completed task over a gap of $other")
                }
                unchanged("of a completed task over another day")
                assertEquals("Kilo's phase", Phase.PHASE_DONE, stored(k)?.phase)
            }
        } finally {
            EditTiming.enabled = false
        }
    }

    /** The texts and descriptions of the lifted card (its subtree) and of its "+N subtasks" chip, normalized. */
    private fun cardTexts(): List<String> {
        val card = compose.onAllNodes(hasTestTag(TodayTags.DRAG_FLOAT), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()
            ?: throw AssertionError("no lifted card")
        fun all(n: SemanticsNode): List<SemanticsNode> = listOf(n) + n.children.flatMap { all(it) }
        val chips = compose.onAllNodes(hasTestTag(TodayTags.DRAG_CARD_MORE), useUnmergedTree = true).fetchSemanticsNodes()
        return (all(card) + chips.flatMap { all(it) }).flatMap { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } + n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        }.map(::norm)
    }

    /** How many characters of the card's title text starting with [start] are laid out visibly on its first line. */
    private fun visibleTitleChars(start: String): Int {
        val card = compose.onAllNodes(hasTestTag(TodayTags.DRAG_FLOAT), useUnmergedTree = true).fetchSemanticsNodes().first()
        fun all(n: SemanticsNode): List<SemanticsNode> = listOf(n) + n.children.flatMap { all(it) }
        val node = all(card).firstOrNull { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { it.text.startsWith(start) } }
            ?: throw AssertionError("the lifted card shows no text starting \"$start\": ${cardTexts()}")
        val action = node.config.getOrNull(SemanticsActions.GetTextLayoutResult)?.action ?: return Int.MAX_VALUE
        val results = mutableListOf<TextLayoutResult>()
        compose.runOnUiThread { action(results) }
        return results.firstOrNull()?.getLineEnd(0, visibleEnd = true) ?: Int.MAX_VALUE
    }

    // AC-11: T, "Call the dentist about the appointment" with subtasks T1 and T2, lifted: the card shows
    // the start of T's title and, when the subtask rows aren't on it, that 2 subtasks move with it;
    // dropped in the first gap, T1 and T2 move with it. A task with 8 subtasks (a tall block) keeps the
    // landing clear and moves them all.
    @Test
    fun ac11_theLiftedCardSaysWhatMoves() {
        val title = "Call the dentist about the appointment"
        add("Alpha")
        add("Bravo")
        val t = add(title)
        sub(t, "Ask about the bill")
        sub(t, "Bring the forms")
        val known = listOf("Alpha", "Bravo", title, "Ask about the bill", "Bring the forms")
        launch {
            compose.waitForRow("Bring the forms")
            val ra = compose.rowBounds("Alpha", known)
            FrameDrag(compose, compose.indicatorsClear("the dentist's card", known = known)).run {
                lift(compose.grabPoint(title))
                hold(10)
                val texts = cardTexts()
                assertTrue("the card doesn't show the start of the title: $texts", texts.any { it.startsWith("call the") })
                assertTrue("the card shows under \"Call the\" of the title", visibleTitleChars("Call the") >= "Call the".length)
                val rowsOnCard = texts.any { it.contains("ask about the bill") } && texts.any { it.contains("bring the forms") }
                if (!rowsOnCard) assertTrue("the card says nothing of the 2 subtasks moving: $texts", texts.any { it.contains("2 subtasks") })
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 16)
                hold(20)
                assertLineAt("the dentist to the first gap", compose.rowBounds("Alpha", known).top)
            }
            waitOrder(today, listOf(title, "Ask about the bill", "Bring the forms", "Alpha", "Bravo"))
        }

        fresh()
        add("Alpha")
        val p = add("Pack for the trip")
        val subs = (1..8).map { "Pack item $it" }
        for (s in subs) sub(p, s)
        val known8 = listOf("Alpha", "Pack for the trip") + subs
        launch {
            compose.waitForRow("Pack for the trip")
            val ra = compose.rowBounds("Alpha", known8)
            FrameDrag(compose, compose.indicatorsClear("the tall block", known = known8)).run {
                lift(compose.grabPoint("Pack for the trip"))
                hold(10)
                val texts = cardTexts()
                assertTrue("the card doesn't show the start of the title: $texts", texts.any { it.startsWith("pack for the trip") })
                if (subs.any { s -> texts.none { it.contains(norm(s)) } }) {
                    assertTrue("the card says nothing of the 8 subtasks moving: $texts", texts.any { it.contains("8 subtasks") })
                }
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 16)
                hold(30)
                assertLineAt("the tall block to the first gap", compose.rowBounds("Alpha", known8).top)
            }
            waitOrder(today, listOf("Pack for the trip") + subs + "Alpha")
        }
        // A collapsed parent (review r1 FX-1): its subtasks aren't rows, yet the card says they move.
        fresh()
        add("Alpha")
        val c = add("Clean the garage")
        val sweep = sub(c, "Sweep the floor")
        sub(c, "Sort the tools")
        val knownC = listOf("Alpha", "Clean the garage", "Sweep the floor", "Sort the tools")
        launch {
            compose.waitForRow("Sweep the floor")
            compose.tapChevron("Clean the garage", knownC)
            compose.waitForRow("Sweep the floor", shown = false)
            val ra = compose.rowBounds("Alpha", knownC)
            FrameDrag(compose, compose.indicatorsClear("the collapsed parent's card", known = knownC)).run {
                lift(compose.grabPoint("Clean the garage"))
                hold(10)
                val texts = cardTexts()
                assertTrue("the collapsed parent's card says nothing of the 2 subtasks moving: $texts", texts.any { it.contains("2 subtasks") })
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 16)
                hold(20)
                assertLineAt("the collapsed parent to the first gap", compose.rowBounds("Alpha", knownC).top)
            }
            waitStored("the subtasks moved with their collapsed parent", sweep) { it?.parentId == c }
            waitOrder(today, listOf("Clean the garage", "Sweep the floor", "Sort the tools", "Alpha"))
        }
    }

    // AC-12: with touch feedback on, a lift vibrates once (LongPress); target changes during the drag
    // (a gap, a nest, a month cell; another day in Week) vibrate nothing; a row swipe past its action
    // point gives the existing tick (GestureThresholdActivate).
    @Test
    fun ac12_vibrationIsUnchanged() {
        val known = listOf("Alpha", "Bravo", "Charlie", "Oscar")
        add("Alpha")
        add("Bravo")
        add("Charlie")
        val other = if (today.dayOfWeek != DayOfWeek.SUNDAY) today.plusDays(1) else today.minusDays(1)
        add("Oscar", other)
        val saved = shell("settings get system haptic_feedback_enabled").trim()
        shell("settings put system haptic_feedback_enabled 1")
        HapticTrace.events.clear()
        HapticTrace.enabled = true
        try {
            launch {
                compose.waitForRow("Charlie")
                compose.tapDate()
                compose.waitForGrid(YearMonth.now())
                val list = compose.listBounds()
                val x = list.left + list.width * 0.3f
                val ra = compose.rowBounds("Alpha", known)
                val rb = compose.rowBounds("Bravo", known)
                val cellDay = monthGrid(YearMonth.now()).last { it != today }
                val c = compose.cell(cellDay).boundsInRoot
                val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
                FrameDrag(compose).run {
                    lift(compose.grabPoint("Bravo"))
                    hold(4)
                    assertEquals("the lift's vibrations", listOf(HapticFeedbackType.LongPress), HapticTrace.events.toList())
                    moveTo(compose.fingerFor(Offset(x, ra.top + ra.height * 0.3f)), 12)
                    hold(10)
                    assertTrue("no line over the first gap", compose.lineBounds() != null)
                    moveTo(compose.fingerFor(Offset(rb.left + rb.width * 0.85f, rb.top + rb.height * 0.3f)), 12)
                    hold(10)
                    assertTrue("no nest hint over Alpha's zone", compose.hintBounds() != null)
                    moveTo(compose.fingerFor(Offset(c.center.x, c.bottom + compose.px(6.dp))), 16)
                    hold(10)
                    moveTo(header, 12)
                    hold(10)
                }
                assertEquals("vibrations of a drag through a gap, a nest and a cell", listOf(HapticFeedbackType.LongPress), HapticTrace.events.toList())
                compose.tapDate()
                compose.waitFor("the grid folded") { !gridOpen() }

                HapticTrace.events.clear()
                showWeekOf(today)
                compose.scrollToHeading(minOf(other, today))
                compose.waitForIdle()
                compose.waitFor("Bravo and Oscar on screen") { compose.shows("Bravo") && compose.shows("Oscar") }
                val ro = compose.rowBounds("Oscar", known)
                val weekHeader = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
                FrameDrag(compose).run {
                    lift(compose.grabPoint("Bravo"))
                    moveTo(compose.fingerFor(Offset(x, ro.top + ro.height * 0.8f)), 16)
                    hold(10)
                    assertTrue("no indicator over $other", compose.landingIndicators().isNotEmpty())
                    moveTo(compose.fingerFor(Offset(x, ro.top + ro.height * 0.25f)), 8)
                    hold(10)
                    moveTo(weekHeader, 12)
                    hold(10)
                }
                assertEquals("vibrations of a drag over another day", listOf(HapticFeedbackType.LongPress), HapticTrace.events.toList())

                showDayOf(today)
                compose.waitForRow("Charlie")
                HapticTrace.events.clear()
                compose.swipeRow("Charlie", known, toEnd = true, fraction = 0.6f)
                compose.waitFor("the swipe's tick") { HapticTrace.events.isNotEmpty() }
                // The swipe's input is all dispatched once idle: no later vibration can come from it.
                compose.waitForIdle()
                assertEquals("a swipe's vibrations", listOf(HapticFeedbackType.GestureThresholdActivate), HapticTrace.events.toList())
            }
        } finally {
            HapticTrace.enabled = false
            shell(if (saved == "null" || saved.isEmpty()) "settings put system haptic_feedback_enabled 1" else "settings put system haptic_feedback_enabled $saved")
        }
    }

    // ---- Day/Week switch ----

    // AC-13: on Day 8 days ahead, one tap on the switch's Week option shows that day's week (the day's
    // section); one tap on Day shows that day again; the switch shows which view is current.
    @Test
    fun ac13_aVisibleOneTapSwitch() {
        val shown = today.plusDays(8)
        add("Alpha")
        add("Shown one", shown)
        launch {
            compose.waitForRow("Alpha")
            step(8)
            compose.waitForRow("Shown one")
            assertEquals("the Day option selected in Day", true, compose.modeSelected(ViewMode.DAY))
            assertEquals("the Week option selected in Day", false, compose.modeSelected(ViewMode.WEEK))

            compose.onNode(hasTestTag(TodayTags.VIEW_WEEK)).performClick()
            compose.waitFor("the week of $shown") { compose.modeSelected(ViewMode.WEEK) == true && compose.heading(shown) != null }
            compose.waitInSection("Shown one", shown)
            assertEquals("the Day option selected in Week", false, compose.modeSelected(ViewMode.DAY))
            assertTrue("the range doesn't name ${mondayOf(shown)}'s week: \"${compose.dateSays()}\"", compose.dateSays().contains(norm(weekRange(mondayOf(shown)))))

            compose.onNode(hasTestTag(TodayTags.VIEW_DAY)).performClick()
            compose.waitFor("Day on $shown") { compose.modeSelected(ViewMode.DAY) == true && compose.heading(shown) == null }
            compose.waitForRow("Shown one")
            compose.waitForDateNamed(shown)
            assertFalse("today's row in Day on $shown", compose.shows("Alpha"))
        }
    }

    // AC-14: in Day, a pinch on the list (in and out) or a long fast horizontal swipe on the header
    // (either way) leaves the view on Day and the shown day unchanged (android-calendar AC-19 holds).
    @Test
    fun ac14_noGestureSwitchesTheView() {
        add("Alpha")
        add("Tomorrow one", today.plusDays(1))
        add("Yesterday one", today.minusDays(1))
        launch {
            compose.waitForRow("Alpha")
            val before = compose.dateSays()
            fun stillDayOnToday(after: String) {
                // Gestures and a view switch are handled on the main thread: once idle, any switch has shown.
                compose.waitForIdle()
                assertEquals("the Day option selected after $after", true, compose.modeSelected(ViewMode.DAY))
                assertNull("a Week heading after $after", compose.heading(today))
                assertEquals("the date after $after", before, compose.dateSays())
                assertTrue("today's row gone after $after", compose.shows("Alpha"))
                assertFalse("tomorrow shown after $after", compose.shows("Tomorrow one"))
            }
            // Vertical pinches in the list's middle (local coordinates): no row is swiped.
            val list = compose.listBounds()
            val o = list.center - list.topLeft
            val far = compose.px(120.dp)
            val near = compose.px(16.dp)
            compose.onNodeWithTagUnmerged(TodayTags.LIST).performTouchInput {
                pinch(o - Offset(0f, far), o - Offset(0f, near), o + Offset(0f, far), o + Offset(0f, near), 300)
            }
            stillDayOnToday("a pinch in")
            compose.onNodeWithTagUnmerged(TodayTags.LIST).performTouchInput {
                pinch(o - Offset(0f, near), o - Offset(0f, far), o + Offset(0f, near), o + Offset(0f, far), 300)
            }
            stillDayOnToday("a pinch out")
            val y = compose.onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode().boundsInRoot.center.y
            compose.onRoot().performTouchInput { swipe(Offset(width * 0.9f, y), Offset(width * 0.02f, y), 80) }
            stillDayOnToday("a left swipe on the header")
            compose.onRoot().performTouchInput { swipe(Offset(width * 0.02f, y), Offset(width * 0.9f, y), 80) }
            stillDayOnToday("a right swipe on the header")
        }
    }
}

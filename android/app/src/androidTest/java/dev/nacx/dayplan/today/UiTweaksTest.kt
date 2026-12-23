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
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.assertTouchHeightIsEqualTo
import androidx.compose.ui.test.assertTouchWidthIsEqualTo
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.height
import androidx.compose.ui.unit.sp
import androidx.compose.ui.unit.width
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setCollapsed
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.sync.SyncTags
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.DayOfWeek
import java.time.LocalDate
import kotlin.math.abs
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority
import dev.nacx.dayplan.proto.dayplan.v1.Task as ProtoTask

/**
 * Android UI tweaks on the device (README: test/acceptance/android-ui-tweaks), against the app's
 * real core (one shared database: each test starts from no tasks and no stored view). The priority
 * scale is read from its semantics by `TodayTags.sheetPriority(p)` (each label's text layout, the
 * cell's spoken name and selection); the Day/Week switch by `VIEW_DAY` / `VIEW_WEEK`; the Week
 * heading's pill by `WEEK_TODAY_BADGE` (its shape from a capture of the screen). Drags run one frame
 * at a time on the paused test clock (`FrameDrag`), and every frame checks that the landing gap
 * (`DROP_LINE`) and the nest label are clear of the lifted chip (`DRAG_FLOAT`) and of the thumb zone
 * (`indicatorsClear`). A drag aims where the target is read: the finger goes `READ_GAP` below the
 * reading point (`fingerFor`). Rows slid down by the gap are read from their bounds, which include
 * the slide (a placement offset on the list's rows, a graphics layer on the subtasks). Dates are the
 * device's.
 */
@RunWith(AndroidJUnit4::class)
class UiTweaksTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forget() = clearPrefs()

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

    private fun stored(id: String): ProtoTask? = runBlocking { planner.stored(id) }

    private fun titlesOn(day: LocalDate): List<String> = runBlocking { planner.titlesOn(day) }

    private fun waitStored(what: String, id: String, ok: (ProtoTask?) -> Boolean) = compose.waitFor(what) { ok(stored(id)) }

    /** Waits until [day]'s view (each top-level task followed by its subtasks) reads [titles]. */
    private fun waitOrder(day: LocalDate, titles: List<String>) =
        compose.waitFor("the stored order of $day $titles (it is ${titlesOn(day)})") { titlesOn(day) == titles }

    /** The stored subtasks of [parent], in order. */
    private fun storedSubtasks(parent: String): List<String> =
        runBlocking { planner.everything() }.filter { it.parentId == parent }.sortedBy { it.rank }.map { it.title }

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

    /** Fails unless [node] ([name]) takes touches over at least 48 × 48 dp: its own size, or Compose's minimum touch target around it. */
    private fun assertTarget(where: String, name: String, node: SemanticsNodeInteraction) {
        val b = node.getUnclippedBoundsInRoot()
        val wide = b.width >= 47.5.dp || runCatching { node.assertTouchWidthIsEqualTo(48.dp, 0.5.dp) }.isSuccess
        val tall = b.height >= 47.5.dp || runCatching { node.assertTouchHeightIsEqualTo(48.dp, 0.5.dp) }.isSuccess
        assertTrue("$where: $name's touch target is ${b.width} × ${b.height}, under 48 × 48 dp", wide && tall)
    }

    /** The text layout of [node] (laid out on the UI thread). */
    private fun layoutOf(node: SemanticsNode, what: String): TextLayoutResult {
        val action = node.config.getOrNull(SemanticsActions.GetTextLayoutResult)?.action
            ?: throw AssertionError("$what has no text layout")
        val results = mutableListOf<TextLayoutResult>()
        compose.runOnUiThread { action(results) }
        return results.firstOrNull() ?: throw AssertionError("no text layout for $what")
    }

    private fun SemanticsNode.allNodes(): List<SemanticsNode> = listOf(this) + children.flatMap { it.allNodes() }

    private fun SemanticsNode.texts(): List<String> = config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text }

    // ---- Priority scale (AC-1 to AC-3) ----

    private val priorities = listOf(Priority.NONE, Priority.LOW, Priority.MEDIUM, Priority.HIGH)

    private fun fullName(p: Priority): String = context.getString(priorityName(p))

    private fun shortName(p: Priority): String = context.getString(priorityShort(p))

    /** The priority cell of [p] (merged: what TalkBack reads), scrolled into view. */
    private fun cell(p: Priority): SemanticsNode {
        runCatching { compose.onNode(hasTestTag(TodayTags.sheetPriority(p)), useUnmergedTree = true).performScrollTo() }
        return compose.onNode(hasTestTag(TodayTags.sheetPriority(p))).fetchSemanticsNode()
    }

    /** The label text node of [p]'s cell (unmerged): the one inside it with a text layout. */
    private fun label(p: Priority): SemanticsNode {
        val root = compose.onNode(hasTestTag(TodayTags.sheetPriority(p)), useUnmergedTree = true).fetchSemanticsNode()
        return root.allNodes().firstOrNull { it.config.contains(SemanticsActions.GetTextLayoutResult) && it.texts().isNotEmpty() }
            ?: throw AssertionError("the $p cell has no label text in its semantics: \"${compose.screenText()}\"")
    }

    /** What [p]'s cell is named to TalkBack: its own description when it has one, else its text. */
    private fun spokenName(p: Priority): String {
        val c = cell(p).config
        val desc = c.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        return norm((desc.ifEmpty { c.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }).joinToString(" "))
    }

    /**
     * Fails unless each label is one text line, not ellipsized, laid out in full, not wider than its
     * cell, and reads its full word ([fullOnly]) or its short form; the four cells sit in one row, in
     * order, side by side within the screen.
     */
    private fun checkPriorityLabels(where: String, fullOnly: Boolean) {
        val root = compose.onRoot(useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val cells = priorities.map { p -> p to cell(p).boundsInRoot }
        for (p in priorities) {
            val node = label(p)
            val text = node.texts().joinToString("")
            val layout = layoutOf(node, "the $p label")
            val allowed = if (fullOnly) setOf(fullName(p)) else setOf(fullName(p), shortName(p))
            assertTrue("$where: the $p label reads \"$text\", want one of $allowed", text in allowed)
            assertEquals("$where: the $p label \"$text\" lines", 1, layout.lineCount)
            assertFalse("$where: the $p label \"$text\" is ellipsized", layout.isLineEllipsized(0))
            assertEquals("$where: the $p label \"$text\" isn't laid out in full", text.length, layout.getLineEnd(0, visibleEnd = true))
            assertFalse("$where: the $p label \"$text\" is wider than its box", layout.didOverflowWidth)
            assertFalse("$where: the $p label \"$text\" is taller than its box", layout.didOverflowHeight)
            val box = cells.first { it.first == p }.second
            assertTrue("$where: the $p label \"$text\" (${layout.size.width} px) is wider than its cell $box", layout.size.width <= box.width + 1f)
            val at = node.boundsInRoot
            assertTrue("$where: the $p label $at sticks out of its cell $box", at.left >= box.left - 1f && at.left + layout.size.width <= box.right + 1f)
        }
        val tol = compose.px(2.dp)
        for ((a, b) in cells.zipWithNext()) {
            assertTrue("$where: ${b.first} ${b.second} isn't in the row of ${a.first} ${a.second}", abs(a.second.center.y - b.second.center.y) <= tol)
            assertTrue("$where: ${b.first} isn't right of ${a.first}", b.second.left >= a.second.right - 1f)
        }
        assertTrue("$where: the scale ${cells.first().second.left}..${cells.last().second.right} leaves the screen $root", cells.first().second.left >= root.left - 1f && cells.last().second.right <= root.right + 1f)
    }

    /** Fails unless each cell is named with its full priority name and states its selection ([selected] only). */
    private fun checkPriorityNames(where: String, selected: Priority) {
        for (p in priorities) {
            val name = spokenName(p)
            assertTrue("$where: the $p cell is named \"$name\", not \"${fullName(p)}\"", mentions(name, fullName(p)))
            assertEquals("$where: the $p cell's selected state", p == selected, cell(p).config.getOrNull(SemanticsProperties.Selected))
        }
    }

    /** Opens Alpha's detail and waits for its priority scale. */
    private fun openAlpha() {
        compose.waitForRow("Alpha")
        compose.openDetail("Alpha", listOf("Alpha"))
        compose.waitFor("the priority scale") { priorities.all { compose.hasTag(TodayTags.sheetPriority(it)) } }
        compose.waitForIdle()
    }

    // AC-1: in the task detail at the Nord4's 393 dp and font scale 1.0, 1.15 and 1.3, None, Low,
    // Medium and High each show their full word on one text line, not ellipsized or cut, and the
    // four cells sit in one row.
    @Test
    fun ac1_priorityLabelsFitAtTheNord4sWidth() {
        add("Alpha")
        for (font in listOf(1.0f, 1.15f, 1.3f)) {
            withScreen(393, font) {
                launch {
                    openAlpha()
                    checkPriorityLabels("393 dp, font $font", fullOnly = true)
                }
            }
        }
    }

    // AC-2: at 393 dp and font scale 1.5 or 2.0, and at 360 dp (a larger display size) at every font
    // scale, every label is one text line, not cut (it may be the short form), the four cells sit in
    // one row, and each cell is named with its full priority name and its selected state (None).
    @Test
    fun ac2_priorityLabelsNeverWrapAtLargeFont() {
        add("Alpha")
        val screens = listOf(393 to 1.5f, 393 to 2.0f) + listOf(1.0f, 1.15f, 1.3f, 1.5f, 2.0f).map { 360 to it }
        for ((width, font) in screens) {
            withScreen(width, font) {
                launch {
                    openAlpha()
                    checkPriorityLabels("$width dp, font $font", fullOnly = false)
                    checkPriorityNames("$width dp, font $font", Priority.NONE)
                }
            }
        }
    }

    // AC-3: in the detail of a task with priority None, a tap on Medium (found by its full spoken
    // name) selects it: Medium is the selected cell, the core stores Medium, and the list row shows it.
    @Test
    fun ac3_choosingAPriorityStillWorks() {
        val a = add("Alpha")
        launch {
            openAlpha()
            checkPriorityNames("before the tap", Priority.NONE)
            val medium = SemanticsMatcher("the cell named Medium") { n ->
                val c = n.config
                val name = c.getOrNull(SemanticsProperties.ContentDescription).orEmpty().ifEmpty { c.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }
                c.contains(SemanticsActions.OnClick) && mentions(norm(name.joinToString(" ")), fullName(Priority.MEDIUM))
            } and inPage
            runCatching { compose.onNode(medium).performScrollTo() }
            compose.onNode(medium).performClick()
            waitStored("Alpha stored with priority Medium", a) { it?.priority == ProtoPriority.PRIORITY_MEDIUM }
            compose.waitFor("Medium selected") { cell(Priority.MEDIUM).config.getOrNull(SemanticsProperties.Selected) == true }
            checkPriorityNames("after the tap", Priority.MEDIUM)
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("the row shows priority Medium") { mentions(compose.facts("Alpha", listOf("Alpha")), "medium") }
        }
    }

    // ---- Day/Week switch (AC-4, AC-5) ----

    /** The switch's segment tagged [tag] (unmerged: its own semantics). */
    private fun segment(tag: String): SemanticsNode = compose.onNode(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNode()

    /** Fails unless the two segments are named "Day view" / "Week view" on their own, state their selection and take 48 × 48 dp touches. */
    private fun checkSegments(where: String, week: Boolean) {
        for ((tag, name, selected) in listOf(Triple(TodayTags.VIEW_DAY, "day view", !week), Triple(TodayTags.VIEW_WEEK, "week view", week))) {
            val own = segment(tag).config
            val desc = norm(own.getOrNull(SemanticsProperties.ContentDescription).orEmpty().joinToString(" "))
            assertEquals("$where: the $tag segment's own name", name, desc)
            assertEquals("$where: the $tag segment's selected state", selected, own.getOrNull(SemanticsProperties.Selected))
            val merged = compose.onNode(hasTestTag(tag)).fetchSemanticsNode().config
            val letters = merged.getOrNull(SemanticsProperties.Text).orEmpty().map { norm(it.text) }.filter { it.length == 1 }
            assertEquals("$where: the $tag segment reads its letter to TalkBack", emptyList<String>(), letters)
            assertTarget(where, tag, compose.onNode(hasTestTag(tag), useUnmergedTree = true))
        }
    }

    // AC-4: on Day 8 days ahead, one tap on the Week segment shows that day's week (its section, the
    // week's range); one tap on the Day segment returns to Day on the same date; the segments are
    // named "Day view" / "Week view" with their selection and each takes 48 × 48 dp touches.
    /**
     * Fails unless the switch's thumb sits inside its track (the switch less 4 dp at each end), 2 dp in
     * from the track's ends, and under the selected segment's letter (review r1 FX-2).
     */
    private fun checkThumb(where: String, week: Boolean) {
        compose.waitForIdle()
        val box = compose.onNode(hasTestTag(TodayTags.VIEW_SWITCH), useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val thumb = compose.onNode(hasTestTag(TodayTags.VIEW_THUMB), useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val inset = compose.px(6.dp) - 1f
        assertTrue("$where: the thumb $thumb leaves the track's left end in $box", thumb.left >= box.left + inset)
        assertTrue("$where: the thumb $thumb leaves the track's right end in $box", thumb.right <= box.right - inset)
        val letter = segment(if (week) TodayTags.VIEW_WEEK else TodayTags.VIEW_DAY).boundsInRoot
        assertTrue("$where: the thumb $thumb isn't centred on its segment $letter", abs(thumb.center.x - letter.center.x) <= compose.px(1.dp))
    }

    @Test
    fun ac4_theSwitchIsOneTapAndNamed() {
        val shown = today.plusDays(8)
        add("Alpha")
        add("Shown one", shown)
        launch {
            compose.waitForRow("Alpha")
            step(8)
            compose.waitForRow("Shown one")
            compose.waitForDateNamed(shown)
            checkSegments("Day on $shown", week = false)
            checkThumb("Day on $shown", week = false)

            compose.onNode(hasTestTag(TodayTags.VIEW_WEEK), useUnmergedTree = true).performClick()
            compose.waitFor("the week of $shown") { compose.modeSelected(ViewMode.WEEK) == true && compose.heading(shown) != null }
            compose.waitInSection("Shown one", shown)
            assertTrue("the range doesn't name ${mondayOf(shown)}'s week: \"${compose.dateSays()}\"", compose.dateSays().contains(norm(weekRange(mondayOf(shown)))))
            checkSegments("Week of $shown", week = true)
            checkThumb("Week of $shown", week = true)

            compose.onNode(hasTestTag(TodayTags.VIEW_DAY), useUnmergedTree = true).performClick()
            compose.waitFor("Day on $shown") { compose.modeSelected(ViewMode.DAY) == true && compose.heading(shown) == null }
            compose.waitForRow("Shown one")
            compose.waitForDateNamed(shown)
            assertFalse("today's row in Day on $shown", compose.shows("Alpha"))
            checkSegments("Day on $shown again", week = false)
        }
    }

    // AC-5: at 360 dp and font scale 1.5 with the sync entry shown, the header is no taller than Day
    // on today (within 1 dp) in Day on another day, Week on this week and Week on another week. (The
    // full walk of every header state is android-polish AC-1, PolishTest.ac1_theHeaderNeverGrows.)
    @Test
    fun ac5_theSwitchKeepsTheHeadersHeight() {
        add("Alpha")
        withScreen(360, 1.5f) {
            launch {
                compose.waitFor("the header with the sync entry") { runCatching { compose.dateSays() }.isSuccess && compose.hasTag(SyncTags.ENTRY) }
                if (compose.modeSelected(ViewMode.DAY) != true) showDayOf(today)
                compose.waitForRow("Alpha")
                compose.waitForIdle()
                val reference = compose.headerHeightDp()
                fun check(state: String) {
                    compose.waitForIdle()
                    val h = compose.headerHeightDp()
                    assertTrue("$state: the header is $h dp, taller than Day on today's $reference dp", h <= reference + 1f)
                }
                step(2)
                check("Day two days ahead")
                compose.tapToday()
                compose.waitForDateNamed(today)
                showWeekOf(today)
                check("Week on this week")
                step(1)
                compose.waitFor("the Today control") { compose.todayPillShown() }
                check("Week on next week")
                step(-2)
                check("Week on last week")
            }
        }
    }

    // ---- Today pill (AC-7) ----

    /** The Week heading's Today pills on screen (unmerged). */
    private fun badges(): List<SemanticsNode> =
        compose.onAllNodes(hasTestTag(TodayTags.WEEK_TODAY_BADGE), useUnmergedTree = true).fetchSemanticsNodes()

    /** From [day]'s heading text to its empty section's add row: grows with the heading's height. */
    private fun headingSpan(day: LocalDate): Float {
        val head = compose.heading(day) ?: throw AssertionError("no Week heading of $day: \"${compose.screenText()}\"")
        val add = compose.addRow(day) ?: throw AssertionError("no add row of $day: \"${compose.screenText()}\"")
        return add.boundsInRoot.top - head.boundsInRoot.top
    }

    /** Fails unless the Today pill is on today's heading only, smaller than the old chip, fully rounded, and the heading no taller. */
    private fun checkPill(where: String) {
        val other = if (today.dayOfWeek != DayOfWeek.SUNDAY) today.plusDays(1) else today.minusDays(1)
        compose.scrollToHeading(today)
        compose.waitFor("$where: today's and $other's add rows") { compose.addRow(today) != null && compose.addRow(other) != null && badges().isNotEmpty() }
        compose.waitForIdle()
        val all = badges()
        assertEquals("$where: Today pills on screen", 1, all.size)
        val pill = all.single()
        val b = pill.boundsInRoot
        val texts = pill.allNodes().flatMap { it.texts() }
        assertTrue("$where: the pill reads $texts", texts.any { norm(it) == "today" })

        val head = compose.heading(today)!!.boundsInRoot
        val nextHead = (1L..6L).map { today.plusDays(it) }.firstOrNull { mondayOf(it) == mondayOf(today) }?.let { compose.heading(it)?.boundsInRoot }
        assertTrue("$where: the pill $b isn't level with today's heading $head", b.center.y >= head.top && b.center.y <= head.bottom)
        if (nextHead != null) assertTrue("$where: the pill $b is under the next day's heading $nextHead", b.bottom <= nextHead.top)

        val textNode = pill.allNodes().first { n -> n.texts().any { norm(it) == "today" } }
        val style = layoutOf(textNode, "the pill's text").layoutInput.style
        assertTrue("$where: the pill's text is ${style.fontSize}, not under 12 sp", style.fontSize.isSp && style.fontSize.value < 12f)
        val density = compose.listDensity()
        val oldChip = with(density) { 24.sp.toPx() + 4.dp.toPx() }
        assertTrue("$where: the pill is ${b.height} px tall, not under the old chip's $oldChip px", b.height < oldChip)

        assertTrue("$where: today's heading is taller than $other's", headingSpan(today) <= headingSpan(other) + compose.px(0.5.dp))

        // Fully rounded ends: a point near each corner, outside a half-height radius but inside any
        // radius under ~0.38 of the height, shows the heading's background, not the pill's fill.
        val h = b.height
        val px = compose.px(1.dp).coerceAtLeast(1f)
        fun spot(x: Float, y: Float) = Rect(x - px / 2, y - px / 2, x + px / 2, y + px / 2)
        val fill = compose.meanColor(spot(b.left + h * 0.15f, b.center.y))
        val outside = compose.meanColor(spot(b.center.x, b.top - 3 * px))
        assertTrue("$where: the pill's fill doesn't stand out from the heading", colorDistance(fill, outside) > 24f)
        val t = h * 0.11f
        for ((name, at) in listOf("top-left" to Offset(b.left + t, b.top + t), "bottom-right" to Offset(b.right - t, b.bottom - t))) {
            val c = compose.meanColor(spot(at.x, at.y))
            assertTrue("$where: the pill's $name corner is filled (not fully rounded)", colorDistance(c, outside) < colorDistance(c, fill))
        }
    }

    // AC-7: in Week on the current week, in light and dark themes, today's heading shows one "Today"
    // pill: text under 12 sp, lower than the old chip (12 sp text in a 24 sp line + 2 dp padding),
    // fully rounded ends; no other heading shows it, and today's heading is no taller than another's.
    @Test
    fun ac7_theTodayPillIsSmallerAndFullyRounded() {
        val nightBefore = if (shell("cmd uimode night").contains("yes")) "yes" else "no"
        try {
            for (night in listOf("no", "yes")) {
                shell("cmd uimode night $night")
                fresh()
                launch {
                    compose.waitFor("the screen") { runCatching { compose.dateSays() }.isSuccess }
                    showWeekOf(today)
                    checkPill(if (night == "yes") "dark" else "light")
                    step(1)
                    compose.waitFor("next week") { compose.heading(today) == null && compose.heading(today.plusWeeks(1)) != null }
                    compose.waitForIdle()
                    assertEquals("Today pills on next week", 0, badges().size)
                }
            }
        } finally {
            shell("cmd uimode night $nightBefore")
        }
    }

    // ---- The list's drag (AC-8) ----

    /** The landing gap's bounds (DROP_LINE), or null when none shows. */
    private fun gap(): Rect? =
        compose.onAllNodes(hasTestTag(TodayTags.DROP_LINE), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()?.boundsInRoot

    /** The texts and descriptions on the lifted chip, normalized. */
    private fun chipTexts(): List<String> {
        val chip = compose.onAllNodes(hasTestTag(TodayTags.DRAG_FLOAT), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()
            ?: throw AssertionError("no lifted chip")
        val more = compose.onAllNodes(hasTestTag(TodayTags.DRAG_CARD_MORE), useUnmergedTree = true).fetchSemanticsNodes()
        return (chip.allNodes() + more.flatMap { it.allNodes() }).flatMap { n ->
            n.texts() + n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        }.map(::norm)
    }

    /** The reading point for the gap above [title]'s row (its lower part, never a nest), at [x]. */
    private fun gapAbove(title: String, known: Collection<String>, x: Float): Offset {
        val r = compose.rowBounds(title, known)
        return Offset(x, r.top + r.height * 0.8f)
    }

    /**
     * Fails unless the landing gap shows between [above] and [below] (both measured before the drag):
     * a gap about GAP_HEIGHT tall opens at [above]'s bottom, [below] slides down below it by the gap's
     * height and [above] stays where it was.
     */
    private fun assertGapBetween(where: String, above: Pair<String, Rect>, below: Pair<String, Rect>, known: Collection<String>): Rect {
        val g = gap() ?: throw AssertionError("$where: no landing gap: \"${compose.screenText()}\"")
        val tol = compose.px(4.dp)
        assertTrue("$where: the gap is ${g.height} px tall, not about GAP_HEIGHT", abs(g.height - compose.px(GAP_HEIGHT)) <= tol)
        assertTrue("$where: the gap's top ${g.top} isn't at ${above.first}'s bottom ${above.second.bottom}", abs(g.top - above.second.bottom) <= tol)
        val nowAbove = compose.rowBounds(above.first, known)
        assertTrue("$where: ${above.first} moved (${above.second.top} → ${nowAbove.top})", abs(nowAbove.top - above.second.top) <= compose.px(1.dp))
        val nowBelow = compose.rowBounds(below.first, known)
        assertTrue("$where: ${below.first} didn't slide down by the gap (${below.second.top} → ${nowBelow.top})", abs(nowBelow.top - (below.second.top + g.height)) <= tol)
        assertTrue("$where: ${below.first} ${nowBelow.top} is over the gap $g", nowBelow.top >= g.bottom - tol)
        return g
    }

    /** Holds the finger still [frames] frames and fails if the gap or [rows] moved meanwhile. */
    private fun FrameDrag.holdStill(where: String, rows: Collection<String>, known: Collection<String>, frames: Int = 30) {
        val g = gap()
        val before = rows.associateWith { compose.rowBounds(it, known).top }
        hold(frames)
        val after = gap()
        assertEquals("$where: the gap shows after holding still", g != null, after != null)
        if (g != null && after != null) assertTrue("$where: the gap moved while the finger held still ($g → $after)", abs(g.top - after.top) <= 1f && abs(g.bottom - after.bottom) <= 1f)
        for (r in rows) assertTrue("$where: $r moved while the finger held still", abs(compose.rowBounds(r, known).top - before.getValue(r)) <= 1f)
    }

    // AC-8: in Day, Delta lifted and held where the target is the gap between Alpha and Bravo: the gap
    // opens there (Bravo and Charlie slide down by it, Alpha stays), it holds still while the finger
    // does, the chip shows Delta's title, and on every frame the gap is clear of the chip and the thumb
    // zone; released, the order is Alpha, Delta, Bravo, Charlie and no gap or chip is left.
    @Test
    fun ac8_dayGapOpensWhereItLands() {
        val known = listOf("Alpha", "Bravo", "Charlie", "Delta")
        for (t in known) add(t)
        launch {
            compose.waitForRow("Delta")
            val list = compose.listBounds()
            val x = list.left + list.width * 0.3f
            val a = compose.rowBounds("Alpha", known)
            val b = compose.rowBounds("Bravo", known)
            val c = compose.rowBounds("Charlie", known)
            val read = gapAbove("Bravo", known, x)
            FrameDrag(compose, compose.indicatorsClear("Day, Delta to the gap above Bravo", known = known)).run {
                lift(compose.grabPoint("Delta"))
                hold(4)
                assertTrue("the chip doesn't show Delta's title: ${chipTexts()}", chipTexts().any { it.startsWith("delta") })
                moveTo(compose.fingerFor(read), 24)
                hold(30)
                assertGapBetween("Day, the gap above Bravo", "Alpha" to a, "Bravo" to b, known)
                assertTrue("Charlie didn't slide down with Bravo", abs(compose.rowBounds("Charlie", known).top - (c.top + (gap()?.height ?: 0f))) <= compose.px(4.dp))
                holdStill("Day, holding over the gap above Bravo", listOf("Alpha", "Bravo", "Charlie"), known)
                // Review r1 FX-1: Charlie's divider slides with it, so nothing crosses the slid Bravo where
                // the divider was laid out (Bravo's old bottom): that strip reads as Bravo's background.
                val stray = Rect(b.left + b.width * 0.7f, b.bottom - 1f, b.left + b.width * 0.9f, b.bottom + 2f)
                val plain = Rect(stray.left, stray.top - compose.px(5.dp), stray.right, stray.bottom - compose.px(5.dp))
                assertTrue("a divider crosses the slid Bravo at y ${b.bottom}", colorDistance(compose.meanColor(stray), compose.meanColor(plain)) <= 4f)
                val g = gap()!!
                assertTrue("a reorder's gap is indented (${g.left} vs the list's ${list.left})", g.left < list.left + compose.px(GAP_INDENT) / 2)
            }
            waitOrder(today, listOf("Alpha", "Delta", "Bravo", "Charlie"))
            compose.waitForIdle()
            assertNull("a gap is left after the drop", gap())
            assertFalse("a chip is left after the drop", compose.hasTag(TodayTags.DRAG_FLOAT))
        }
    }

    // AC-8: in Week (next week), Monday's Mike lifted to the gap between Tuesday's Papa and Quebec: the
    // gap opens there and Quebec slides down by it, holding still keeps it put, every frame keeps the
    // gap clear of the chip and the thumb zone; released, Tuesday reads Papa, Mike, Quebec.
    @Test
    fun ac8_weekGapOpensOnAnotherDay() {
        val mon = nextMonday
        val tue = nextMonday.plusDays(1)
        val known = listOf("Mike", "Papa", "Quebec")
        add("Mike", mon)
        add("Papa", tue)
        add("Quebec", tue)
        launch {
            compose.waitFor("the screen") { runCatching { compose.dateSays() }.isSuccess }
            showWeekOf(today)
            step(1)
            compose.waitInSection("Mike", mon)
            compose.scrollToHeading(mon)
            compose.waitForIdle()
            val list = compose.listBounds()
            compose.waitFor("Mike, Papa and Quebec on screen, Quebec well above the list's bottom") {
                known.all { compose.shows(it) } && compose.rowBounds("Quebec", known).bottom <= list.bottom - compose.px(112.dp)
            }
            val x = list.left + list.width * 0.3f
            val p = compose.rowBounds("Papa", known)
            val q = compose.rowBounds("Quebec", known)
            FrameDrag(compose, compose.indicatorsClear("Week, Mike to the gap between Papa and Quebec", known = known)).run {
                lift(compose.grabPoint("Mike"))
                moveTo(compose.fingerFor(gapAbove("Quebec", known, x)), 24)
                hold(30)
                assertGapBetween("Week, the gap between Papa and Quebec", "Papa" to p, "Quebec" to q, known)
                holdStill("Week, holding over the gap between Papa and Quebec", listOf("Papa", "Quebec"), known)
            }
            waitOrder(tue, listOf("Papa", "Mike", "Quebec"))
            assertEquals("Monday after the drop", emptyList<String>(), titlesOn(mon))
        }
    }

    // AC-8: in Day and in Week, Bravo lifted and moved through its own space on the right part (the
    // nest zone of Alpha above it): the gap opens under Alpha, indented and labelled "Subtask of
    // Alpha" inside it; every frame keeps the gap and its label clear of the chip and the thumb zone;
    // released there, Bravo is Alpha's subtask.
    @Test
    fun ac8_theNestGapIsIndentedAndLabelled() {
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
                FrameDrag(compose, compose.indicatorsClear("$mode, nesting", known = known)).run {
                    lift(compose.grabPoint("Bravo"))
                    // Down through Bravo's own space on the right part until the nest reads.
                    var f = 0.1f
                    while (compose.hintBounds() == null && f <= 0.9f) {
                        moveTo(compose.fingerFor(Offset(rb.left + rb.width * 0.85f, rb.top + rb.height * f)), 3)
                        hold(4)
                        f += 0.05f
                    }
                    val hint = compose.hintBounds() ?: throw AssertionError("$mode: no \"Subtask of Alpha\" in Bravo's own space: \"${compose.screenText()}\"")
                    hold(20)
                    assertTrue("$mode: the label doesn't name Alpha", compose.onAllNodes(androidx.compose.ui.test.hasText("Subtask of Alpha", substring = true), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty())
                    val g = gap() ?: throw AssertionError("$mode: the nest shows no gap")
                    val tol = compose.px(4.dp)
                    assertTrue("$mode: the nest gap's top ${g.top} isn't under Alpha (${ra.bottom})", abs(g.top - ra.bottom) <= tol)
                    assertTrue("$mode: the nest gap ${g.left} isn't indented GAP_INDENT from Alpha's ${ra.left}", g.left >= ra.left + compose.px(GAP_INDENT) - tol)
                    val h = compose.hintBounds() ?: hint
                    assertTrue("$mode: the label $h isn't inside the gap $g", h.top >= g.top - 1f && h.bottom <= g.bottom + 1f)
                }
                waitStored("$mode: Bravo stored under Alpha", b) { it?.parentId == a }
            }
        }
    }

    // AC-8: released where no gap shows (over the header, over its own place), nothing changes: the
    // rows are back in their places while the finger holds there, and no chip is left after.
    @Test
    fun ac8_noGapMeansNoChangeAndNoSlide() {
        val known = listOf("Alpha", "Bravo", "Charlie")
        for (t in known) add(t)
        launch {
            compose.waitForRow("Charlie")
            val list = compose.listBounds()
            val x = list.left + list.width * 0.3f
            val tops = listOf("Alpha", "Charlie").associateWith { compose.rowBounds(it, known).top }
            /** Fails if a row is off its place once the finger has held still where no gap shows. */
            fun noSlide(where: String) {
                for ((t, top) in tops) assertTrue("$where: $t slid with no gap shown", abs(compose.rowBounds(t, known).top - top) <= 1f)
            }
            val header = compose.onNodeWithTagUnmerged(TodayTags.DAY_ROW).fetchSemanticsNode().boundsInRoot.center
            FrameDrag(compose, compose.indicatorsClear("over the header", known = known)).run {
                lift(compose.grabPoint("Bravo"))
                moveTo(header, 16)
                hold(30)
                assertNull("a gap over the header", gap())
                noSlide("over the header")
            }
            compose.waitForIdle()
            assertEquals("the order after a release over the header", known, titlesOn(today))
            val rb = compose.rowBounds("Bravo", known)
            FrameDrag(compose, compose.indicatorsClear("over its own place", known = known)).run {
                lift(compose.grabPoint("Bravo"))
                moveTo(compose.grabPoint("Charlie"), 12)
                moveTo(compose.fingerFor(Offset(x, rb.top + rb.height * 0.3f)), 12)
                hold(30)
                assertNull("a gap over Bravo's own place", gap())
                noSlide("over its own place")
            }
            compose.waitForIdle()
            assertEquals("the order after a release over its own place", known, titlesOn(today))
            assertFalse("a chip is left after the release", compose.hasTag(TodayTags.DRAG_FLOAT))
        }
    }

    // AC-8 (edge case): a parent with collapsed subtasks lifted in the list: the chip shows its title
    // and that 2 subtasks move with it; dropped in the first gap, they move along.
    @Test
    fun ac8_theChipOfACollapsedParentCountsItsSubtasks() {
        add("Alpha")
        val c = add("Clean the garage")
        val sweep = sub(c, "Sweep the floor")
        sub(c, "Sort the tools")
        runBlocking { planner.setCollapsed(c, true) }
        val known = listOf("Alpha", "Clean the garage", "Sweep the floor", "Sort the tools")
        launch {
            compose.waitForRow("Clean the garage")
            compose.waitForRow("Sweep the floor", shown = false)
            val ra = compose.rowBounds("Alpha", known)
            FrameDrag(compose, compose.indicatorsClear("the collapsed parent's chip", known = known)).run {
                lift(compose.grabPoint("Clean the garage"))
                hold(10)
                val texts = chipTexts()
                assertTrue("the chip doesn't show the title: $texts", texts.any { it.startsWith("clean the") })
                assertTrue("the chip says nothing of the 2 subtasks moving: $texts", texts.any { it.contains("2 subtasks") })
                moveTo(compose.fingerFor(Offset(ra.left + ra.width * 0.3f, ra.top + ra.height * 0.3f)), 16)
                hold(20)
                assertNotNull("no gap at the first gap", gap())
            }
            waitStored("the subtasks moved with their collapsed parent", sweep) { it?.parentId == c }
            waitOrder(today, listOf("Clean the garage", "Sweep the floor", "Sort the tools", "Alpha"))
        }
    }

    // AC-8, AC-9 (edge case): with animations off, a drag still shows the chip and the gap, and the
    // rows after the gap are down by it at once (no glide), in the list and in the detail's subtasks.
    @Test
    fun ac8_ac9_reducedMotionStillShowsTheChipAndTheGap() {
        val scales = listOf("animator_duration_scale", "transition_animation_scale", "window_animation_scale")
        val saved = scales.associateWith { shell("settings get global $it").trim() }
        try {
            for (s in scales) shell("settings put global $s 0")
            val known = listOf("Alpha", "Bravo", "Charlie", "Papa", "Ay", "Be", "Ce")
            add("Alpha")
            add("Bravo")
            add("Charlie")
            val p = add("Papa")
            val ids = linkedMapOf("Ay" to sub(p, "Ay"), "Be" to sub(p, "Be"), "Ce" to sub(p, "Ce"))
            launch {
                compose.waitForRow("Ce")
                val list = compose.listBounds()
                val x = list.left + list.width * 0.3f
                val a = compose.rowBounds("Alpha", known)
                val b = compose.rowBounds("Bravo", known)
                FrameDrag(compose, compose.indicatorsClear("animations off, the list", known = known)).run {
                    lift(compose.grabPoint("Charlie"))
                    assertTrue("no chip with animations off", compose.hasTag(TodayTags.DRAG_FLOAT))
                    moveTo(compose.fingerFor(gapAbove("Bravo", known, x)), 12)
                    hold(3)
                    assertGapBetween("animations off, the list", "Alpha" to a, "Bravo" to b, known)
                }
                waitOrder(today, listOf("Alpha", "Charlie", "Bravo", "Papa", "Ay", "Be", "Ce"))

                compose.openDetail("Papa", known)
                compose.waitFor("the subtasks") { ids.values.all { compose.hasTag(DetailTags.subtask(it)) } }
                runCatching { compose.onNode(hasTestTag(DetailTags.subtask(ids.getValue("Ce"))), useUnmergedTree = true).performScrollTo() }
                compose.waitForIdle()
                val sa = subtaskBox(ids.getValue("Ay"))
                val sb = subtaskBox(ids.getValue("Be"))
                FrameDrag(compose, compose.indicatorsClear("animations off, the subtasks")).run {
                    lift(subtaskBox(ids.getValue("Ce")).center)
                    assertTrue("no subtask chip with animations off", compose.hasTag(TodayTags.DRAG_FLOAT))
                    moveTo(compose.fingerFor(Offset(sb.center.x, sb.top + sb.height * 0.8f)), 12)
                    hold(3)
                    val g = gap() ?: throw AssertionError("no subtask gap with animations off")
                    assertTrue("the subtask gap isn't under Ay", abs(g.top - sa.bottom) <= compose.px(4.dp))
                    assertTrue("Be didn't slide down by the gap at once", abs(subtaskBox(ids.getValue("Be")).top - (sb.top + g.height)) <= compose.px(4.dp))
                }
                compose.waitFor("Ay, Ce, Be stored") { storedSubtasks(p) == listOf("Ay", "Ce", "Be") }
            }
        } finally {
            for ((s, v) in saved) shell(if (v == "null" || v.isEmpty()) "settings put global $s 1" else "settings put global $s $v")
        }
    }

    // ---- The subtask drag (AC-9) ----

    /** The bounds of the subtask row [id] in the detail (unmerged; a slid subtask includes its graphics layer). */
    private fun subtaskBox(id: String): Rect = compose.onNodeWithTagUnmerged(DetailTags.subtask(id)).fetchSemanticsNode().boundsInRoot

    /** Opens [parent]'s detail and waits for its subtasks [ids], scrolled into view. */
    private fun openSubtasks(parent: String, known: Collection<String>, ids: Map<String, String>) {
        compose.openDetail(parent, known)
        compose.waitFor("the subtasks") { ids.values.all { compose.hasTag(DetailTags.subtask(it)) } }
        runCatching { compose.onNode(hasTestTag(DetailTags.subtask(ids.values.last())), useUnmergedTree = true).performScrollTo() }
        compose.waitForIdle()
    }

    // AC-9: with P's subtasks Alpha step, Bravo step, Charlie step in its detail, Charlie step lifted and
    // held where the target is the gap between the other two: the chip shows its title and has the
    // list's chip height, the gap opens under Alpha step with the list's gap height and Bravo step slides
    // down by it, holding still keeps it put, and on every frame the gap is clear of the chip and the
    // thumb zone; released, the detail and the core read Alpha, Charlie, Bravo step.
    @Test
    fun ac9_theSubtaskDragMatchesTheListsDrag() {
        val p = add("Papa")
        val ids = linkedMapOf("Alpha step" to sub(p, "Alpha step"), "Bravo step" to sub(p, "Bravo step"), "Charlie step" to sub(p, "Charlie step"))
        add("Quebec")
        val known = listOf("Papa", "Quebec") + ids.keys
        launch {
            compose.waitForRow("Quebec")
            // The list's chip and gap, for comparison: Quebec to the gap above Papa.
            val list = compose.listBounds()
            var listChip = 0f
            var listGap = 0f
            FrameDrag(compose).run {
                lift(compose.grabPoint("Quebec"))
                moveTo(compose.fingerFor(gapAbove("Papa", known, list.left + list.width * 0.3f)), 16)
                hold(30)
                listChip = compose.cardBounds()?.height ?: throw AssertionError("no chip in the list")
                listGap = gap()?.height ?: throw AssertionError("no gap in the list")
            }
            waitOrder(today, listOf("Quebec", "Papa") + ids.keys)

            openSubtasks("Papa", known, ids)
            val a = subtaskBox(ids.getValue("Alpha step"))
            val b = subtaskBox(ids.getValue("Bravo step"))
            val tol = compose.px(2.dp)
            FrameDrag(compose, compose.indicatorsClear("the subtasks, Charlie step between the others")).run {
                lift(subtaskBox(ids.getValue("Charlie step")).center)
                hold(4)
                assertTrue("the subtask chip doesn't show its title: ${chipTexts()}", chipTexts().any { it.startsWith("charlie") })
                val chip = compose.cardBounds()!!
                assertTrue("the subtask chip is ${chip.height} px tall, the list's $listChip px", abs(chip.height - listChip) <= tol)
                moveTo(compose.fingerFor(Offset(b.center.x, b.top + b.height * 0.8f)), 24)
                hold(30)
                val g = gap() ?: throw AssertionError("no gap between the subtasks: \"${compose.screenText()}\"")
                assertTrue("the subtask gap is ${g.height} px tall, the list's $listGap px", abs(g.height - listGap) <= tol)
                assertTrue("the subtask gap's top ${g.top} isn't under Alpha step (${a.bottom})", abs(g.top - a.bottom) <= compose.px(4.dp))
                assertTrue("Alpha step moved", abs(subtaskBox(ids.getValue("Alpha step")).top - a.top) <= compose.px(1.dp))
                assertTrue("Bravo step didn't slide down by the gap", abs(subtaskBox(ids.getValue("Bravo step")).top - (b.top + g.height)) <= compose.px(4.dp))
                assertNull("a nest label in a subtask list", compose.hintBounds())
                val bTop = subtaskBox(ids.getValue("Bravo step")).top
                hold(30)
                val held = gap()
                assertTrue("the subtask gap moved while the finger held still ($g → $held)", held != null && abs(held.top - g.top) <= 1f)
                assertTrue("Bravo step moved while the finger held still", abs(subtaskBox(ids.getValue("Bravo step")).top - bTop) <= 1f)
            }
            compose.waitFor("Alpha, Charlie, Bravo step in the detail") { compose.subtaskOrder(ids) == listOf("Alpha step", "Charlie step", "Bravo step") }
            compose.waitFor("Alpha, Charlie, Bravo step stored") { storedSubtasks(p) == listOf("Alpha step", "Charlie step", "Bravo step") }
            compose.waitForIdle()
            assertNull("a gap is left after the drop", gap())
        }
    }

    // AC-9: released with no gap shown (over the subtask's own place), the order doesn't change, and
    // no gap shows on any frame there.
    @Test
    fun ac9_releasedWithNoGapTheOrderStays() {
        val p = add("Papa")
        val ids = linkedMapOf("Alpha step" to sub(p, "Alpha step"), "Bravo step" to sub(p, "Bravo step"), "Charlie step" to sub(p, "Charlie step"))
        val known = listOf("Papa") + ids.keys
        launch {
            compose.waitForRow("Charlie step")
            openSubtasks("Papa", known, ids)
            val b = subtaskBox(ids.getValue("Bravo step"))
            val c = subtaskBox(ids.getValue("Charlie step"))
            FrameDrag(compose, compose.indicatorsClear("the subtasks, Bravo step over its own place")).run {
                lift(b.center)
                moveTo(compose.fingerFor(Offset(b.center.x, b.top + b.height * 0.3f)), 12)
                hold(30)
                assertNull("a gap over Bravo step's own place (top part)", gap())
                moveTo(compose.fingerFor(Offset(c.center.x, c.top + c.height * 0.3f)), 8)
                hold(30)
                assertNull("a gap over Bravo step's own place (Charlie step's top part)", gap())
            }
            compose.waitForIdle()
            assertEquals("the detail's order", listOf("Alpha step", "Bravo step", "Charlie step"), compose.subtaskOrder(ids))
            assertEquals("the stored order", listOf("Alpha step", "Bravo step", "Charlie step"), storedSubtasks(p))
        }
    }

    // AC-9 (edge case): a subtask list of one: the drag has no other position, so no gap shows on any
    // frame, and the release changes nothing.
    @Test
    fun ac9_aSingleSubtaskHasNowhereToGo() {
        val p = add("Papa")
        val only = sub(p, "Only step")
        val ids = linkedMapOf("Only step" to only)
        val known = listOf("Papa", "Only step")
        launch {
            compose.waitForRow("Only step")
            openSubtasks("Papa", known, ids)
            val s = subtaskBox(only)
            val clear = compose.indicatorsClear("the only subtask")
            val noGap: (Int, Offset) -> Unit = { frame, finger ->
                clear(frame, finger)
                assertNull("frame $frame: a gap with a single subtask", gap())
            }
            FrameDrag(compose, noGap).run {
                lift(s.center)
                moveTo(compose.fingerFor(Offset(s.center.x, s.top + s.height * 0.3f)), 8)
                hold(10)
                moveTo(compose.fingerFor(Offset(s.center.x, s.bottom + s.height * 0.5f)), 8)
                hold(10)
                moveTo(compose.fingerFor(Offset(s.center.x, s.top - s.height * 0.5f)), 8)
                hold(10)
            }
            compose.waitForIdle()
            assertEquals("Only step's parent", p, stored(only)?.parentId)
            assertEquals("Papa's subtasks", listOf("Only step"), storedSubtasks(p))
        }
    }
}

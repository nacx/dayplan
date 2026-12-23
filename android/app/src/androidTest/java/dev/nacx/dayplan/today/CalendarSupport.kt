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
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.graphics.toPixelMap
import dev.nacx.dayplan.shell
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.ME
import dev.nacx.dayplan.SOON_MS
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.screenText
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.YearMonth
import java.time.format.TextStyle
import java.time.temporal.ChronoUnit
import java.util.Locale

// Helpers of the calendar instrumented tests (README: test/acceptance/android-calendar). The
// spec's dates are the device's: "today" is LocalDate.now() and weeks start on Monday. Controls
// are found the way TalkBack reads them, since the contracts add no test tags: the view switch by
// "Day view" / "Week view" (or its visible "Day" / "Week"), the date button by "Show month" /
// "Hide month", month cells by their description ("Wednesday 23 December, …"), "Move to day…" by
// its text; ‹ ›, Today and the date label keep their TodayTags. A Week section is found by its
// heading's text (its weekday and day of the month, inside the list) and a row's section by the
// last heading drawn above it.

/** The device's locale. */
val locale: Locale get() = Locale.getDefault()

/** The device's today. */
fun today(): LocalDate = LocalDate.now()

/** The Monday of [day]'s week. */
fun mondayOf(day: LocalDate): LocalDate = day.with(DayOfWeek.MONDAY)

/**
 * The days of today's week after today, nearest first (none on Sunday). An unfinished task on an
 * earlier day also shows under today (carried); on one of these it shows only in its own section.
 */
fun laterDaysThisWeek(): List<LocalDate> = today().let { t -> (1L..6L).map { t.plusDays(it) }.filter { mondayOf(it) == mondayOf(t) } }

/** The days from today to [day] (negative in the past), for the `day(n)` fixtures. */
fun offsetOf(day: LocalDate): Long = ChronoUnit.DAYS.between(today(), day)

/** Adds [title] for [day] as [client] and returns it. */
suspend fun PlannerServiceClientInterface.addOnDay(title: String, day: LocalDate, client: String = ME): Task =
    addTask(AddTaskRequest.newBuilder().setClientId(client).setTitle(title).setDay(dev.nacx.dayplan.day(offsetOf(day))).build()).getOrThrow().task

/** The titles of [day]'s view, each top-level task followed by its subtasks. */
suspend fun PlannerServiceClientInterface.titlesOn(day: LocalDate): List<String> = dayTitles(offsetOf(day))

/** Everything a node says: content description, texts, state description and click label, normalized. */
fun SemanticsNode.said(): String = norm(
    (config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
        config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
        listOfNotNull(config.getOrNull(SemanticsProperties.StateDescription), config.getOrNull(SemanticsActions.OnClick)?.label))
        .joinToString(" "),
)

/** Matches the view switch's option for [mode]: described "Day view" / "Week view", or showing exactly "Day" / "Week", and selectable or clickable. */
fun viewTab(mode: ViewMode): SemanticsMatcher {
    val name = if (mode == ViewMode.DAY) "day" else "week"
    return SemanticsMatcher("the $name view option") { n ->
        val control = n.config.contains(SemanticsActions.OnClick) || n.config.contains(SemanticsProperties.Selected)
        val desc = n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty().map(::norm)
        val text = n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { norm(it.text) }
        control && ("$name view" in desc || name in text)
    }
}

/** Chooses [mode] in the view switch (its click action, as TalkBack would). */
fun ComposeTestRule.showMode(mode: ViewMode) = onNode(viewTab(mode)).performSemanticsAction(SemanticsActions.OnClick)

/** The view switch's option for [mode] (merged tree). */
fun ComposeTestRule.tabNode(mode: ViewMode): SemanticsNode = onNode(viewTab(mode)).fetchSemanticsNode()

/** Matches the header's date button: a clickable node that says "Show month" or "Hide month". */
val dateButton = SemanticsMatcher("the date button (Show month / Hide month)") { n ->
    n.config.contains(SemanticsActions.OnClick) && n.said().let { it.contains("show month") || it.contains("hide month") }
}

/** Taps the header's date (unfolds or folds the month grid). */
fun ComposeTestRule.tapDate() = onNode(dateButton).performSemanticsAction(SemanticsActions.OnClick)

/** The header's date label (the TodayTags.DATE text), normalized. */
fun ComposeTestRule.dateLabel(): String =
    norm(onNodeWithTagUnmerged(TodayTags.DATE).fetchSemanticsNode().config.getOrNull(SemanticsProperties.Text).orEmpty().joinToString(" ") { it.text })

/**
 * Waits until the header's date label reads [label] (both normalized): on screen, or in the date
 * button's spoken label when the header shows a shorter ladder form (android-polish).
 */
fun ComposeTestRule.waitForLabel(label: String, timeoutMs: Long = SOON_MS) =
    waitFor("the header label reads \"$label\" (it reads \"${runCatching { dateLabel() }.getOrDefault("?")}\")", timeoutMs) {
        runCatching { dateLabel() }.getOrNull() == norm(label) || runCatching { dateSays() }.getOrDefault("").contains(norm(label))
    }

/** The week's range in the header for the week from [monday]. */
fun weekRange(monday: LocalDate): String = weekLabel(monday, locale)

/** Matches a month cell of [day]: its description starts with the day's long name ("Wednesday 23 December"). */
fun cellOf(day: LocalDate): SemanticsMatcher {
    val name = norm(longDay(day, locale))
    return SemanticsMatcher("the month cell of $day") { n ->
        n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty().any { norm(it).startsWith(name) }
    }
}

/** Whether a month grid shows a cell of [day]. */
fun ComposeTestRule.cellShown(day: LocalDate): Boolean = onAllNodes(cellOf(day)).fetchSemanticsNodes().isNotEmpty()

/** The month cell of [day] (merged tree; the first when two grids show it). */
fun ComposeTestRule.cell(day: LocalDate): SemanticsNode =
    onAllNodes(cellOf(day)).fetchSemanticsNodes().firstOrNull() ?: throw AssertionError("no month cell of $day: \"${screenText()}\"")

/** What the month cell of [day] says, normalized. */
fun ComposeTestRule.cellSays(day: LocalDate): String = cell(day).said()

/** Taps the month cell of [day]. */
fun ComposeTestRule.tapCell(day: LocalDate) {
    val id = cell(day).id
    onNode(SemanticsMatcher("semantics id $id") { it.id == id }).performSemanticsAction(SemanticsActions.OnClick)
}

/** Whether the month grid of [month] shows (its name on screen and its 15th's cell). */
fun ComposeTestRule.gridShows(month: YearMonth): Boolean =
    norm(screenText()).contains(norm(monthLabel(month, locale))) && cellShown(month.atDay(15))

/** Waits until the month grid of [month] shows. */
fun ComposeTestRule.waitForGrid(month: YearMonth, timeoutMs: Long = SOON_MS) =
    waitFor("the month grid of $month", timeoutMs) { gridShows(month) }

/** Whether any month grid shows (a cell of today's month or the neighbouring ones). */
fun ComposeTestRule.anyGrid(): Boolean = (-3L..3L).any { cellShown(today().plusMonths(it).withDayOfMonth(15)) }

/** The bounds of the month grid on screen: every cell of [month] (merged tree). */
fun ComposeTestRule.gridBounds(month: YearMonth): Rect =
    (1..month.lengthOfMonth()).map { cell(month.atDay(it)).boundsInRoot }.reduce { a, b ->
        Rect(minOf(a.left, b.left), minOf(a.top, b.top), maxOf(a.right, b.right), maxOf(a.bottom, b.bottom))
    }

/** Swipes horizontally across the middle of [month]'s grid: right ([toRight]) or left. */
fun ComposeTestRule.swipeGrid(month: YearMonth, toRight: Boolean, durationMs: Long = 200) {
    val g = gridBounds(month)
    val y = g.center.y
    val (from, to) = if (toRight) g.left + g.width * 0.1f to g.left + g.width * 0.9f else g.left + g.width * 0.9f to g.left + g.width * 0.1f
    onRoot().performTouchInput { swipe(Offset(from, y), Offset(to, y), durationMs) }
}

/** The short and full weekday names of [day] in the device's locale, normalized. */
private fun weekdayNames(day: LocalDate): List<String> =
    listOf(TextStyle.FULL, TextStyle.SHORT, TextStyle.FULL_STANDALONE, TextStyle.SHORT_STANDALONE)
        .map { norm(day.dayOfWeek.getDisplayName(it, locale).trimEnd('.')) }.distinct()

/** Whether [text] names [day]: its weekday and its day of the month as a whole number. */
fun namesDay(text: String, day: LocalDate): Boolean {
    val t = norm(text)
    return weekdayNames(day).any { mentions(t, it) } && Regex("(^|\\D)${day.dayOfMonth}(\\D|$)").containsMatchIn(t)
}

/** Matches the Week heading of [day]: a text inside the list naming its weekday and day of the month. */
fun headingOf(day: LocalDate): SemanticsMatcher =
    SemanticsMatcher("the Week heading of $day") { n ->
        n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { namesDay(it.text, day) }
    } and hasAnyAncestor(hasTestTag(TodayTags.LIST))

/** The Week heading text node of [day] (unmerged tree), or null when it isn't composed. */
fun ComposeTestRule.heading(day: LocalDate): SemanticsNode? =
    onAllNodes(headingOf(day), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()

/** Scrolls the list until the Week heading of [day] is composed. */
fun ComposeTestRule.scrollToHeading(day: LocalDate) {
    onNodeWithTagUnmerged(TodayTags.LIST).performScrollToNode(headingOf(day))
}

/** The heading row of [day]: the widest ancestor of its heading text inside one list item that holds no other heading nor any of [titles]. */
fun ComposeTestRule.headingRow(day: LocalDate, titles: Collection<String>): SemanticsNode {
    var node = heading(day) ?: throw AssertionError("no Week heading of $day on screen: \"${screenText()}\"")
    while (true) {
        val parent = node.parent ?: break
        val isList = parent.config.contains(SemanticsActions.ScrollBy) || parent.config.contains(SemanticsProperties.CollectionInfo)
        val texts = parent.subtreeTexts()
        if (isList || texts.any { it in titles } || texts.any { t -> (0L..6L).map { mondayOf(day).plusDays(it) }.any { d -> d != day && namesDay(t, d) } }) break
        node = parent
    }
    return node
}

/** Everything the heading row of [day] says (texts, descriptions, states), normalized. */
fun ComposeTestRule.headingFacts(day: LocalDate, titles: Collection<String>): String =
    norm(headingRow(day, titles).subtree().flatMap { n -> sequenceOf(n.said()) }.joinToString(" · "))

private fun SemanticsNode.subtree(): Sequence<SemanticsNode> = sequence {
    yield(this@subtree)
    for (c in children) yieldAll(c.subtree())
}

private fun SemanticsNode.subtreeTexts(): List<String> =
    subtree().flatMap { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }.toList()

/**
 * The day whose Week section the row of [title] is drawn in: the day of the last heading drawn
 * above it among the week of [monday] (null when none is composed above it).
 */
fun ComposeTestRule.sectionOf(title: String, monday: LocalDate): LocalDate? {
    val top = titleNode(title)?.boundsInRoot?.top ?: return null
    return (0L..6L).map { monday.plusDays(it) }
        .mapNotNull { d -> heading(d)?.let { d to it.boundsInRoot.top } }
        .filter { it.second < top }
        .maxByOrNull { it.second }?.first
}

/** Waits until the row of [title] is drawn in [day]'s Week section (scrolling to it). */
fun ComposeTestRule.waitInSection(title: String, day: LocalDate, timeoutMs: Long = SOON_MS) =
    waitFor("\"$title\" drawn in the section of $day", timeoutMs) {
        runCatching { scrollToRow(title) }
        shows(title) && sectionOf(title, mondayOf(day)) == day
    }

/** The section's "+ Add to <day>" row of [day] (its text), or null when it isn't composed. */
fun ComposeTestRule.addRow(day: LocalDate): SemanticsNode? {
    val names = weekdayNames(day)
    return onAllNodes(hasAnyAncestor(hasTestTag(TodayTags.LIST)), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull { n ->
        n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { t -> norm(t.text).let { s -> s.contains("add to") && names.any { mentions(s, it) } } }
    }
}

/** Scrolls the list until the add row of [day] is composed and returns it. */
fun ComposeTestRule.scrollToAddRow(day: LocalDate): SemanticsNode {
    val names = weekdayNames(day)
    onNodeWithTagUnmerged(TodayTags.LIST).performScrollToNode(
        SemanticsMatcher("the add row of $day") { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { t -> norm(t.text).let { s -> s.contains("add to") && names.any { mentions(s, it) } } }
        },
    )
    return addRow(day) ?: throw AssertionError("no add row of $day: \"${screenText()}\"")
}

/** The "Move to day…" item of the open sheet. */
fun ComposeTestRule.moveToDayItem(): SemanticsNodeInteraction =
    onNode(
        SemanticsMatcher("the sheet's Move to day…") { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { norm(it.text).startsWith("move to day") }
        } and hasAnyAncestor(hasTestTag(DetailTags.PAGE)),
        useUnmergedTree = true,
    )

/** Whether the open sheet offers "Move to day…". */
fun ComposeTestRule.sheetOffersMoveToDay(): Boolean =
    onAllNodes(
        SemanticsMatcher("Move to day…") { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { norm(it.text).startsWith("move to day") } },
        useUnmergedTree = true,
    ).fetchSemanticsNodes().isNotEmpty()

/** Whether two rectangles overlap (touching edges don't). */
fun Rect.overlapsStrictly(o: Rect): Boolean = left < o.right - 0.5f && o.left < right - 0.5f && top < o.bottom - 0.5f && o.top < bottom - 0.5f

// ---- android-polish (README: test/acceptance/android-polish): the header's size, the screen it is
// measured on, what the date button says, and colours read from a capture of the screen ----

/**
 * Runs [block] on a screen [widthDp] wide at font scale [fontScale] (set through the shell, as
 * CalendarHeaderTest does), restoring the device's size and font scale after it. Launch the
 * activity inside [block].
 */
fun withScreen(widthDp: Int, fontScale: Float, block: () -> Unit) {
    val savedFont = shell("settings get system font_scale").trim()
    try {
        val dpi = Regex("(\\d+)").findAll(shell("wm density")).map { it.value.toInt() }.last()
        val height = Regex("(\\d+)x(\\d+)").find(shell("wm size"))!!.groupValues[2].toInt()
        shell("wm size ${widthDp * dpi / 160}x$height")
        shell("settings put system font_scale $fontScale")
        block()
    } finally {
        shell("wm size reset")
        shell(if (savedFont == "null" || savedFont.isEmpty()) "settings put system font_scale 1.0" else "settings put system font_scale $savedFont")
    }
}

/** The header's height (TodayTags.HEADER: context line, date row and counts line), in dp. */
fun ComposeTestRule.headerHeightDp(): Float {
    val node = onNodeWithTagUnmerged(TodayTags.HEADER).fetchSemanticsNode()
    return node.boundsInRoot.height / node.layoutInfo.density.density
}

/** What the header's date button says (its spoken label and Show month / Hide month), normalized. */
fun ComposeTestRule.dateSays(): String = onNode(dateButton).fetchSemanticsNode().said()

/** Whether the date button's spoken label names [day]: its day of the month and its month's full name. */
fun ComposeTestRule.dateNames(day: LocalDate): Boolean = runCatching { dateSays() }.getOrNull()?.let { s ->
    Regex("(^|\\D)${day.dayOfMonth}(\\D|$)").containsMatchIn(s) && s.contains(norm(day.month.getDisplayName(TextStyle.FULL, locale)))
} == true

/** Waits until the date button names [day] (whatever form the visible label takes). */
fun ComposeTestRule.waitForDateNamed(day: LocalDate, timeoutMs: Long = SOON_MS) =
    waitFor("the date button naming $day (it says \"${runCatching { dateSays() }.getOrDefault("?")}\")", timeoutMs) { dateNames(day) }

/** Whether the view switch's option for [mode] is stated selected. */
fun ComposeTestRule.modeSelected(mode: ViewMode): Boolean? = tabNode(mode).config.getOrNull(SemanticsProperties.Selected)

/** The mean colour (red, green, blue in 0–255) of [area] (root px) in a capture of the screen. */
fun ComposeTestRule.meanColor(area: Rect): FloatArray {
    val pixels = onRoot().captureToImage().toPixelMap()
    val l = area.left.toInt().coerceIn(0, pixels.width - 1)
    val r = area.right.toInt().coerceIn(l + 1, pixels.width)
    val t = area.top.toInt().coerceIn(0, pixels.height - 1)
    val b = area.bottom.toInt().coerceIn(t + 1, pixels.height)
    val sum = FloatArray(3)
    for (y in t until b) for (x in l until r) {
        val c = pixels[x, y]
        sum[0] += c.red * 255f
        sum[1] += c.green * 255f
        sum[2] += c.blue * 255f
    }
    val n = ((r - l) * (b - t)).toFloat()
    return floatArrayOf(sum[0] / n, sum[1] / n, sum[2] / n)
}

/** The largest per-channel difference of two mean colours (0–255). */
fun colorDistance(a: FloatArray, b: FloatArray): Float = a.indices.maxOf { kotlin.math.abs(a[it] - b[it]) }

/** Where to read [day]'s month cell (android-polish snap rule: the cell just above the probe): just under it. */
fun ComposeTestRule.cellRead(day: LocalDate): Offset = cell(day).boundsInRoot.let { Offset(it.center.x, it.bottom + px(3.dp)) }

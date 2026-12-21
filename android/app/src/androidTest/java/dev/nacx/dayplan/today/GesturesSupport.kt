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
import androidx.compose.ui.geometry.lerp
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import dev.nacx.dayplan.SOON_MS
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.withTimeout

// Helpers of the gestures instrumented tests (README: test/acceptance/android-gestures). The
// header's controls are found by the TodayTags test tags (DAY_ROW, PREV_DAY, NEXT_DAY, TODAY_PILL);
// rows by their visible title, as in TodaySupport.kt; drags and swipes are touch input on the list
// and on a row (on the Compose test clock).

/** Matches the node tagged [tag] or any node inside it. */
private fun inTag(tag: String) = hasTestTag(tag) or hasAnyAncestor(hasTestTag(tag))

/**
 * The header's day label: the texts of the date row (and content descriptions where it has no
 * text) outside its controls (Previous day, Next day, the Today pill), normalized.
 */
fun ComposeTestRule.headerDay(): String {
    val controls = inTag(TodayTags.PREV_DAY) or inTag(TodayTags.NEXT_DAY) or inTag(TodayTags.TODAY_PILL)
    val nodes = onAllNodes(inTag(TodayTags.DAY_ROW) and !controls, useUnmergedTree = true).fetchSemanticsNodes()
    return norm(nodes.flatMap { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }.joinToString(" "))
}

/** Waits until the header's day label reads [label] (normalized: "today", "tomorrow", …). */
fun ComposeTestRule.waitForDay(label: String, timeoutMs: Long = SOON_MS) =
    waitFor("the header reads \"$label\" (it reads \"${headerDay()}\")", timeoutMs) { mentions(headerDay(), label) }

/** Taps the header's Next day control. */
fun ComposeTestRule.tapNextDay() = onNodeWithTagUnmerged(TodayTags.NEXT_DAY).performClick()

/** Taps the header's Previous day control. */
fun ComposeTestRule.tapPreviousDay() = onNodeWithTagUnmerged(TodayTags.PREV_DAY).performClick()

/** Taps the header's Today control. */
fun ComposeTestRule.tapToday() = onNodeWithTagUnmerged(TodayTags.TODAY_PILL).performClick()

/** Whether the header shows its Today control. */
fun ComposeTestRule.todayPillShown(): Boolean = hasTag(TodayTags.TODAY_PILL)

/** The list's bounds in the root. */
fun ComposeTestRule.listBounds(): Rect = onNodeWithTagUnmerged(TodayTags.LIST).fetchSemanticsNode().boundsInRoot

/** The row of [title]'s bounds in the root (unmerged tree). */
fun ComposeTestRule.rowBounds(title: String, known: Collection<String>): Rect = row(title, known).boundsInRoot

/** The left edge of [title]'s text on screen (its indent). */
fun ComposeTestRule.leftOf(title: String): Float =
    (titleNode(title) ?: throw AssertionError("no row \"$title\" on screen")).boundsInRoot.left

/** A point inside the row of [title]: [fx] of its width from the left, [fy] of its height from the top. */
fun ComposeTestRule.pointIn(title: String, known: Collection<String>, fx: Float, fy: Float): Offset {
    val r = rowBounds(title, known)
    return Offset(r.left + r.width * fx, r.top + r.height * fy)
}

/** Where a press lifts the row of [title]: on its title's text (away from the check and the right edge). */
fun ComposeTestRule.grabPoint(title: String): Offset =
    (titleNode(title) ?: throw AssertionError("no row \"$title\" on screen")).boundsInRoot.center

/** The top-level gap above the row of [title]: its top part, on the left. */
fun ComposeTestRule.gapAbove(title: String, known: Collection<String>): Offset = pointIn(title, known, 0.3f, 0.12f)

/** The nest zone of the row of [title]: the middle of its height, on its right part. */
fun ComposeTestRule.rightPartOf(title: String, known: Collection<String>): Offset = pointIn(title, known, 0.85f, 0.5f)

/** Long-presses [from] (root coordinates), moves to [to] and releases: a drag on the list on the Compose test clock. */
fun ComposeTestRule.drag(from: Offset, to: Offset, holdMs: Long = 700) = drag(from, listOf(to), holdMs)

/**
 * Long-presses [from] (root coordinates) for [holdMs], moves to each point of [path] in [steps]
 * steps each, and releases: a drag on the list on the Compose test clock.
 */
fun ComposeTestRule.drag(from: Offset, path: List<Offset>, holdMs: Long = 700, steps: Int = 12) {
    val list = onNodeWithTagUnmerged(TodayTags.LIST)
    val origin = list.fetchSemanticsNode().boundsInRoot.topLeft
    list.performTouchInput {
        down(from - origin)
        advanceEventTime(holdMs)
        var at = from
        for (to in path) {
            for (i in 1..steps) moveTo(lerp(at, to, i / steps.toFloat()) - origin, delayMillis = 16)
            at = to
        }
        up()
    }
}

/** Long-presses the row of [title] and releases it without moving. */
fun ComposeTestRule.longPressWithoutMoving(title: String, known: Collection<String>, holdMs: Long = 700) {
    val r = rowBounds(title, known)
    val at = grabPoint(title)
    onRow(title, known).performTouchInput {
        down(at - r.topLeft)
        advanceEventTime(holdMs)
        up()
    }
}

/**
 * Swipes the row of [title] horizontally by [fraction] of its width, right ([toEnd]) or left,
 * starting away from the check (right) or from the right part (left), over [durationMs].
 */
fun ComposeTestRule.swipeRow(title: String, known: Collection<String>, toEnd: Boolean, fraction: Float, durationMs: Long = 250) {
    val r = rowBounds(title, known)
    val y = r.height / 2
    val start = if (toEnd) 0.3f else 0.9f
    val end = if (toEnd) start + fraction else start - fraction
    onRow(title, known).performTouchInput {
        swipe(Offset(r.width * start, y), Offset(r.width * end, y), durationMs)
    }
}

/** The first (current) view of the day [days] after today; the stream is closed after it. */
suspend fun PlannerServiceClientInterface.watchDayOf(days: Long): WatchDayResponse {
    val stream = watchDay()
    try {
        stream.sendAndClose(WatchDayRequest.newBuilder().setDay(day(days)).build())
        return withTimeout(SOON_MS) { stream.responseChannel().receive() }
    } finally {
        stream.receiveClose()
    }
}

/** The titles of the view of the day [days] after today, in order (top-level tasks with their subtasks after each). */
suspend fun PlannerServiceClientInterface.dayTitles(days: Long): List<String> =
    watchDayOf(days).tasksList.flatMap { e -> listOf(e.task.title) + e.subtasksList.map { it.task.title } }

/** What a node says to TalkBack: its content description, texts and state description, normalized. */
fun SemanticsNode.spoken(): String = norm(
    (config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
        config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
        listOfNotNull(config.getOrNull(SemanticsProperties.StateDescription))).joinToString(" · "),
)


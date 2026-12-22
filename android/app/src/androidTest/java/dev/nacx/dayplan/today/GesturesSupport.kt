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
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import dev.nacx.dayplan.screenText
import org.junit.Assert.assertFalse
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

/**
 * Where to read a nest under the row of [title] (android-polish snap rule): just under it, in the
 * top part of the next item (or the lifted space), on the right part.
 */
fun ComposeTestRule.rightPartOf(title: String, known: Collection<String>): Offset {
    val r = rowBounds(title, known)
    return Offset(r.left + r.width * 0.85f, r.bottom + r.height * 0.25f)
}

/** Long-presses [from] (root coordinates), moves to [to] and releases: a drag on the list on the Compose test clock. */
fun ComposeTestRule.drag(from: Offset, to: Offset, holdMs: Long = 700) = drag(from, listOf(to), holdMs)

/**
 * Long-presses [from] (root coordinates) for [holdMs], moves so the target is read at each point of
 * [path] (the finger READ_GAP below it) in [steps] steps each, and releases: a drag on the list on
 * the Compose test clock.
 */
fun ComposeTestRule.drag(from: Offset, path: List<Offset>, holdMs: Long = 700, steps: Int = 12) {
    val list = onNodeWithTagUnmerged(TodayTags.LIST)
    val origin = list.fetchSemanticsNode().boundsInRoot.topLeft
    list.performTouchInput {
        down(from - origin)
        advanceEventTime(holdMs)
        var at = from
        for (point in path) {
            // The path's points are where the target is read (android-polish): the finger goes READ_GAP below.
            val to = fingerFor(point)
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


// ---- android-polish (README: test/acceptance/android-polish): the probe, the thumb zone, the
// landing indicators and drags driven one frame at a time ----

/** The list's density (the device's). */
fun ComposeTestRule.listDensity(): Density = onNodeWithTagUnmerged(TodayTags.LIST).fetchSemanticsNode().layoutInfo.density

/** [dp] in px on the device. */
fun ComposeTestRule.px(dp: Dp): Float = with(listDensity()) { dp.toPx() }

/**
 * Where the finger goes for the drag's target to be read at [point] (root coordinates): READ_GAP
 * below it, since the target is read at a probe READ_GAP above the finger (design "Drag").
 */
fun ComposeTestRule.fingerFor(point: Offset): Offset = point + Offset(0f, px(READ_GAP))

/** The thumb zone's radius: the zone is a 48 dp circle centred on the touch point (spec "Drag landing"). */
fun ComposeTestRule.thumbRadius(): Float = px(24.dp)

/** Whether this rectangle reaches into the circle of [radius] around [center] (touching doesn't count). */
fun Rect.reachesCircle(center: Offset, radius: Float): Boolean {
    val dx = center.x - center.x.coerceIn(left, right)
    val dy = center.y - center.y.coerceIn(top, bottom)
    val r = (radius - 0.5f).coerceAtLeast(0f)
    return dx * dx + dy * dy < r * r
}

/** The lifted card's bounds, or null when no row is lifted. */
fun ComposeTestRule.cardBounds(): Rect? =
    onAllNodes(hasTestTag(TodayTags.DRAG_FLOAT), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()?.boundsInRoot

/** The insertion line with its dot (8 dp, at the line's start), or null when none is shown. */
fun ComposeTestRule.lineBounds(): Rect? =
    onAllNodes(hasTestTag(TodayTags.DROP_LINE), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()?.boundsInRoot?.let { l ->
        val dot = px(4.dp)
        Rect(l.left - dot, minOf(l.top, l.center.y - dot), l.right, maxOf(l.bottom, l.center.y + dot))
    }

/** Matches the nest hint ("→ Subtask of …") in the list's overlay; the header's landing label aside. */
private val nestHint = SemanticsMatcher("the nest hint") { n ->
    n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { norm(it.text).contains("subtask of") }
} and !hasTestTag(TodayTags.LANDING) and !hasAnyAncestor(hasTestTag(TodayTags.LANDING)) and !hasAnyAncestor(hasTestTag(TodayTags.HEADER))

/** The nest hint's bounds, or null when it isn't shown. */
fun ComposeTestRule.hintBounds(): Rect? = onAllNodes(nestHint, useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()?.boundsInRoot

/** The highlighted heading of Week's end of a day, or null. */
fun ComposeTestRule.dropHeadBounds(): Rect? =
    onAllNodes(hasTestTag(TodayTags.DROP_HEAD), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull()?.boundsInRoot

/**
 * Every landing indicator on screen now, by name: the insertion line with its dot, the nest hint
 * with its target row's tinted area (the row of [nestRow] among [known]), and Week's highlighted
 * heading. The month cell has no semantics of its own: its tests add it.
 */
fun ComposeTestRule.landingIndicators(nestRow: String? = null, known: Collection<String> = emptyList()): List<Pair<String, Rect>> {
    val hint = hintBounds()
    return listOfNotNull(
        lineBounds()?.let { "the insertion line" to it },
        hint?.let { "the nest hint" to it },
        if (hint != null && nestRow != null) "the tinted row \"$nestRow\"" to rowBounds(nestRow, known) else null,
        dropHeadBounds()?.let { "the highlighted heading" to it },
    )
}

/**
 * A per-frame check (spec AC-5 to AC-9): every landing indicator on screen (plus [extra]) is clear
 * of the lifted card and of the thumb zone around the finger.
 */
fun ComposeTestRule.indicatorsClear(
    where: String,
    nestRow: String? = null,
    known: Collection<String> = emptyList(),
    extra: () -> List<Pair<String, Rect>> = { emptyList() },
): (Int, Offset) -> Unit = { frame, finger ->
    val card = cardBounds()
    val radius = thumbRadius()
    for ((name, r) in landingIndicators(nestRow, known) + extra()) {
        if (card != null) assertFalse("$where, frame $frame: $name $r is under the lifted card $card", r.overlapsStrictly(card))
        assertFalse("$where, frame $frame: $name $r is in the thumb zone (48 dp) around the finger $finger", r.reachesCircle(finger, radius))
    }
}

/**
 * A drag on the list driven one frame at a time on the paused test clock: [check] runs after every
 * frame from the press to the release, with the finger (root coordinates). [lift] pauses the clock
 * and holds the press until the row lifts (400 ms); [release] lifts the finger and restarts the clock.
 */
class FrameDrag(private val compose: ComposeTestRule, private val check: (frame: Int, finger: Offset) -> Unit = { _, _ -> }) {
    private val list = compose.onNodeWithTagUnmerged(TodayTags.LIST)
    private val origin = compose.listBounds().topLeft
    private var down = false

    /** The finger, in root coordinates. */
    var finger = Offset.Zero
        private set

    /** Frames advanced so far. */
    var frame = 0
        private set

    private fun next() {
        compose.mainClock.advanceTimeByFrame()
        frame++
        check(frame, finger)
    }

    /** Presses [at] and holds it still, frame by frame, until the row lifts. */
    fun lift(at: Offset, maxFrames: Int = 120) {
        compose.mainClock.autoAdvance = false
        finger = at
        list.performTouchInput { down(at - origin) }
        down = true
        var n = 0
        while (!compose.hasTag(TodayTags.DRAG_FLOAT)) {
            if (n++ >= maxFrames) throw AssertionError("the row at $at didn't lift within $maxFrames frames: \"${compose.screenText()}\"")
            next()
        }
    }

    /** Moves the finger to [to] in [frames] steps, one frame each. */
    fun moveTo(to: Offset, frames: Int = 12) {
        val start = finger
        for (i in 1..frames) {
            finger = lerp(start, to, i / frames.toFloat())
            list.performTouchInput { moveTo(finger - origin) }
            next()
        }
    }

    /** Holds the finger still for [frames] frames. */
    fun hold(frames: Int) = repeat(frames) { next() }

    /** Holds the finger still until [ok], at most [maxFrames] frames. */
    fun holdUntil(what: String, maxFrames: Int = 900, ok: () -> Boolean) {
        var n = 0
        while (!ok()) {
            if (n++ >= maxFrames) throw AssertionError("$what: not within $maxFrames frames: \"${compose.screenText()}\"")
            next()
        }
    }

    /** Lifts the finger where it is and restarts the clock. */
    fun release() {
        try {
            if (down) {
                down = false
                list.performTouchInput { up() }
                compose.mainClock.advanceTimeByFrame()
            }
        } finally {
            compose.mainClock.autoAdvance = true
        }
    }

    /** Runs [block] and releases the finger after it, even when it fails. */
    fun run(block: FrameDrag.() -> Unit) {
        try {
            block()
        } finally {
            release()
        }
    }
}

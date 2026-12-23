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

import android.animation.ValueAnimator
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.text.AnnotatedString
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.core.app.ActivityScenario
import dev.nacx.dayplan.SOON_MS
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.shell.MainActivity

// Helpers of the search device tests (README: test/acceptance/mobile-search). The overlay's parts
// are found by SearchTags; a result row is the node tagged SearchTags.RESULT (one TalkBack item)
// that shows a given title; what it says is read from its merged semantics.

/** Matches a node tagged [tag] or inside one. */
private fun inTag(tag: String) = hasTestTag(tag) or hasAnyAncestor(hasTestTag(tag))

/** Whether the search overlay shows (its query field is on screen). */
fun ComposeTestRule.searchShown(): Boolean = hasTag(SearchTags.FIELD)

/** Opens search with the entry bar's magnifier and waits for its field. */
fun ComposeTestRule.openSearch() {
    onNode(hasTestTag(SearchTags.OPEN), useUnmergedTree = true).performSemanticsAction(SemanticsActions.OnClick)
    waitFor("the search field") { searchShown() }
}

/** Closes search with its close control and waits until it is gone. */
fun ComposeTestRule.closeSearch() {
    clickTag(SearchTags.CLOSE)
    waitForSearchClosed()
}

/** Waits until the search overlay is gone. */
fun ComposeTestRule.waitForSearchClosed(timeoutMs: Long = SOON_MS) = waitFor("search closed", timeoutMs) { !searchShown() }

/** Clicks (by its click action) the clickable node tagged [tag], or inside it. */
fun ComposeTestRule.clickTag(tag: String) {
    val node = onAllNodes(inTag(tag) and SemanticsMatcher.keyIsDefined(SemanticsActions.OnClick), useUnmergedTree = true)
        .fetchSemanticsNodes().firstOrNull()
        ?: throw AssertionError("nothing clickable tagged $tag; the screen reads \"${screenText()}\"")
    onNode(SemanticsMatcher("clickable $tag") { it.id == node.id }, useUnmergedTree = true).performSemanticsAction(SemanticsActions.OnClick)
}

/** The search query field (the editable node tagged SearchTags.FIELD, or inside it). */
fun ComposeTestRule.searchField(): SemanticsNodeInteraction = onNode(inTag(SearchTags.FIELD) and hasSetTextAction(), useUnmergedTree = true)

/** The query the field shows. */
fun ComposeTestRule.searchQuery(): String =
    searchField().fetchSemanticsNode().config.getOrNull(SemanticsProperties.EditableText)?.text.orEmpty()

/** Whether the query field has the input focus. */
fun ComposeTestRule.searchFocused(): Boolean =
    searchField().fetchSemanticsNode().config.getOrNull(SemanticsProperties.Focused) == true

/** Replaces the query with [q]. */
fun ComposeTestRule.search(q: String) = searchField().performTextReplacement(q)

/** Types [text] one character at a time, as quick keystrokes, without submitting. */
fun ComposeTestRule.typeQuickly(text: String) {
    for (c in text) searchField().performTextInput(c.toString())
}

/** Every text and description inside the node tagged [tag], normalized; "" when there's none. */
fun ComposeTestRule.textOf(tag: String): String =
    norm(
        onAllNodes(inTag(tag), useUnmergedTree = true).fetchSemanticsNodes().flatMap { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
                n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        }.distinct().joinToString(" · "),
    )

/** The result rows composed now (merged: one node per row), top to bottom. */
fun ComposeTestRule.resultNodes(): List<SemanticsNode> =
    onAllNodes(hasTestTag(SearchTags.RESULT)).fetchSemanticsNodes().sortedBy { it.boundsInRoot.top }

private fun SemanticsNode.texts(): List<AnnotatedString> = config.getOrNull(SemanticsProperties.Text).orEmpty()

/** The titles of the composed result rows, top to bottom: for each row, its text among [known]. */
fun ComposeTestRule.resultTitles(known: Collection<String>): List<String> =
    resultNodes().mapNotNull { n -> n.texts().map { it.text }.firstOrNull { it in known } }

/** The result row (merged) showing [title], or null when none is composed. */
fun ComposeTestRule.resultNode(title: String): SemanticsNode? =
    resultNodes().firstOrNull { n -> n.texts().any { it.text == title } }

/** Scrolls the result list until the row of [title] is composed. */
fun ComposeTestRule.scrollToResult(title: String) {
    // In the unmerged tree the row's tag and its title's text are on different nodes.
    runCatching { onNode(hasTestTag(SearchTags.LIST), useUnmergedTree = true).performScrollToNode(hasTestTag(SearchTags.RESULT) and hasAnyDescendant(hasText(title))) }
}

/** Waits until a result row shows [title] ([shown]) or none does. */
fun ComposeTestRule.waitForResult(title: String, shown: Boolean = true, timeoutMs: Long = SOON_MS) =
    waitFor(if (shown) "the result \"$title\"" else "no result \"$title\"", timeoutMs) {
        if (shown) scrollToResult(title)
        (resultNode(title) != null) == shown
    }

/** Everything the result row of [title] says (texts, content and state descriptions), normalized. */
fun ComposeTestRule.resultFacts(title: String): String {
    scrollToResult(title)
    val n = resultNode(title) ?: throw AssertionError("no result \"$title\": the screen reads \"${screenText()}\"")
    return norm(
        (n.texts().map { it.text } + n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + listOfNotNull(n.config.getOrNull(SemanticsProperties.StateDescription)))
            .joinToString(" · "),
    )
}

/** The text (unmerged tree, under the result row of [title]) that contains [contains], with its styles. */
fun ComposeTestRule.resultText(title: String, contains: String): AnnotatedString {
    scrollToResult(title)
    val row = resultNode(title) ?: throw AssertionError("no result \"$title\"")
    val inRow = SemanticsMatcher("the row of \"$title\"") { it.id == row.id }
    return onAllNodes(inRow or hasAnyAncestor(inRow), useUnmergedTree = true)
        .fetchSemanticsNodes().flatMap { it.texts() }.firstOrNull { it.text.contains(contains) }
        ?: throw AssertionError("the result \"$title\" shows no text containing \"$contains\"")
}

/** The highlighted parts of the result row's text that contains [contains]: the substrings a style span covers. */
fun ComposeTestRule.highlightedIn(title: String, contains: String): List<String> {
    val text = resultText(title, contains)
    return text.spanStyles.filter { it.item.background != Color.Unspecified || it.item.fontWeight != null || it.item.color != Color.Unspecified }
        .map { text.text.substring(it.start, it.end) }
}

/** Taps the result row of [title] (scrolled into view first). */
fun ComposeTestRule.tapResult(title: String) {
    scrollToResult(title)
    val n = resultNode(title) ?: throw AssertionError("no result \"$title\": the screen reads \"${screenText()}\"")
    onNode(SemanticsMatcher("the result \"$title\"") { it.id == n.id }).performSemanticsAction(SemanticsActions.OnClick)
}

/** Whether the row titled [title] is composed and inside the Today list's visible bounds. */
fun ComposeTestRule.inList(title: String): Boolean {
    val node = titleNode(title) ?: return false
    val list = onAllNodes(hasTestTag(TodayTags.LIST), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull() ?: return false
    val r = node.boundsInRoot
    val l = list.boundsInRoot
    return r.top >= l.top - 1 && r.bottom <= l.bottom + 1
}

/**
 * Runs [tap] (choosing a result) on a paused test clock and checks the outcome frame by frame: search
 * closes, the view shows what [on] expects (the task's day or week), the Today row of [title] comes
 * into the list's view and flashes (its colour, sampled over the frames
 * right after it settles, differs from its resting colour once the flash is long over). With
 * animations off the tint isn't drawn (Compose scales it away), so only the row in view is checked.
 */
fun ComposeTestRule.tapAndSeeFlash(title: String, known: Collection<String>, on: () -> Boolean = { true }, tap: () -> Unit) {
    mainClock.autoAdvance = false
    try {
        tap()
        val deadline = System.currentTimeMillis() + SOON_MS
        var last: Rect? = null
        while (true) {
            mainClock.advanceTimeByFrame()
            val now = if (!searchShown() && on() && inList(title)) rowBounds(title, known) else null
            if (now != null && now == last) break
            last = now
            if (System.currentTimeMillis() > deadline) {
                throw AssertionError("the row \"$title\" never settled in view; the screen reads \"${screenText()}\"")
            }
            Thread.sleep(16)
        }
        if (!ValueAnimator.areAnimatorsEnabled()) return
        val area = rowBounds(title, known)
        val samples = (0 until 12).map {
            mainClock.advanceTimeByFrame()
            meanColor(area)
        }
        // The flash lasts 1200 ms: well past it, the row is at rest.
        mainClock.advanceTimeBy(3_000)
        val rest = meanColor(area)
        val most = samples.maxOf { colorDistance(it, rest) }
        if (most <= 4f) throw AssertionError("the row \"$title\" didn't flash: its colour moved at most $most from rest")
    } finally {
        mainClock.autoAdvance = true
    }
}

/** Whether the soft keyboard shows over the activity (the IME insets are visible). */
fun ActivityScenario<MainActivity>.imeShown(): Boolean {
    var shown = false
    onActivity { a -> shown = ViewCompat.getRootWindowInsets(a.window.decorView)?.isVisible(WindowInsetsCompat.Type.ime()) == true }
    return shown
}

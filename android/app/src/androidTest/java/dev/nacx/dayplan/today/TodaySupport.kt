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

import android.content.Context
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.text.TextLayoutResult
import com.connectrpc.getOrThrow
import com.google.protobuf.FieldMask
import dev.nacx.dayplan.ME
import dev.nacx.dayplan.SOON_MS
import dev.nacx.dayplan.context
import dev.nacx.dayplan.day
import dev.nacx.dayplan.deleteEverything
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.MoveTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.StopRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import dev.nacx.dayplan.screenText
import java.io.File

// Helpers of the Today instrumented tests (README: test/acceptance/android-today). Rows are found
// by their visible title; what a row shows is read from its semantics (text, content and state
// descriptions), the way TalkBack reads it, since the design names no test tags.

/** The client ID of "another API client" (changes the screen must pick up live). */
const val OTHER = "android-today-other"

/**
 * Starts from no tasks and no stored preferences ("fresh install" for show-completed): stops
 * every live series (so no occurrence comes back), deletes every task, and clears every
 * SharedPreferences file of the app.
 */
suspend fun PlannerServiceClientInterface.freshStart() {
    for (t in everything().filter { it.seriesId.isNotEmpty() && it.phase != Phase.PHASE_DONE }) {
        stopRecurrence(StopRecurrenceRequest.newBuilder().setClientId(ME).setTaskId(t.id).build())
    }
    deleteEverything()
    clearPrefs()
}

/** Clears every SharedPreferences file of the app (through the API, so the process cache agrees). */
fun clearPrefs() {
    val dir = File(context.dataDir, "shared_prefs")
    for (f in dir.listFiles().orEmpty().filter { it.name.endsWith(".xml") }) {
        context.getSharedPreferences(f.name.removeSuffix(".xml"), Context.MODE_PRIVATE).edit().clear().commit()
    }
}

/** Adds a subtask titled [title] under [parent], right after its subtask [after]. */
suspend fun PlannerServiceClientInterface.addSubAfter(parent: String, title: String, after: String): Task =
    addTask(
        AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setParentTaskId(parent).setAfterTaskId(after).build(),
    ).getOrThrow().task

/** Renames task [id] as [client]. */
suspend fun PlannerServiceClientInterface.rename(id: String, title: String, client: String = OTHER) {
    updateTask(
        UpdateTaskRequest.newBuilder().setClientId(client)
            .setTask(Task.newBuilder().setId(id).setTitle(title))
            .setUpdateMask(FieldMask.newBuilder().addPaths("title"))
            .build(),
    ).getOrThrow()
}

/** Moves task [id] to [days] after today as [client]. */
suspend fun PlannerServiceClientInterface.moveTo(id: String, days: Long, client: String = OTHER) {
    moveTask(MoveTaskRequest.newBuilder().setClientId(client).setTaskId(id).setDay(day(days)).build()).getOrThrow()
}

/** Deletes task [id] as [client]. */
suspend fun PlannerServiceClientInterface.delete(id: String, client: String = OTHER) {
    deleteTask(DeleteTaskRequest.newBuilder().setClientId(client).setTaskId(id).build()).getOrThrow()
}

/** The stored task [id] (the API has no GetTask: a snapshot read). */
suspend fun PlannerServiceClientInterface.stored(id: String): Task? = everything().firstOrNull { it.id == id }

/** Lower-cases [s] and makes its white space (incl. narrow no-break spaces) and apostrophes plain. */
fun norm(s: String): String = s.replace('’', '\'').replace(Regex("[\\s\\u00a0\\u202f]+"), " ").trim().lowercase()

/** Waits until [ok], failing with [what] and the screen's text after [timeoutMs]. */
fun ComposeTestRule.waitFor(what: String, timeoutMs: Long = SOON_MS, ok: () -> Boolean) {
    try {
        waitUntil(timeoutMs) { ok() }
    } catch (e: Throwable) {
        throw AssertionError("$what: not within $timeoutMs ms; the screen reads \"${screenText()}\"", e)
    }
}

/** The header counts on screen (open, in progress, done), or null. */
fun ComposeTestRule.counts(): Triple<Int, Int, Int>? {
    val text = norm(screenText()).replace("·", " ").replace(Regex(" +"), " ")
    val m = Regex("(\\d+) open (\\d+) in progress (\\d+) done").find(text) ?: return null
    return Triple(m.groupValues[1].toInt(), m.groupValues[2].toInt(), m.groupValues[3].toInt())
}

/** Waits until the header counts read "[open] open · [inProgress] in progress · [done] done". */
fun ComposeTestRule.waitForCounts(open: Int, inProgress: Int, done: Int, timeoutMs: Long = SOON_MS) =
    waitFor("the counts \"$open open · $inProgress in progress · $done done\"", timeoutMs) { counts() == Triple(open, inProgress, done) }

/** The node (unmerged tree) showing exactly [title] as text, or null when it isn't on screen. */
fun ComposeTestRule.titleNode(title: String): SemanticsNode? =
    onAllNodes(hasText(title), useUnmergedTree = true).fetchSemanticsNodes().firstOrNull { node ->
        node.config.getOrNull(SemanticsProperties.Text).orEmpty().any { it.text == title }
    }

/** Whether a row titled [title] is on screen. */
fun ComposeTestRule.shows(title: String): Boolean = titleNode(title) != null

/** Waits until the row titled [title] shows ([shown]) or is gone. */
/** Scrolls the list until the row titled [title] is composed (rows below the fold aren't). */
fun ComposeTestRule.scrollToRow(title: String) {
    onNodeWithTag(TodayTags.LIST).performScrollToNode(hasText(title))
}

fun ComposeTestRule.waitForRow(title: String, shown: Boolean = true, timeoutMs: Long = SOON_MS) =
    waitFor(if (shown) "the row \"$title\" shown" else "the row \"$title\" gone", timeoutMs) { shows(title) == shown }

private fun SemanticsNode.texts(): List<String> =
    config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text }

private fun SemanticsNode.subtree(): Sequence<SemanticsNode> = sequence {
    yield(this@subtree)
    for (c in children) yieldAll(c.subtree())
}

private fun SemanticsNode.isList(): Boolean =
    config.contains(SemanticsActions.ScrollBy) || config.contains(SemanticsProperties.CollectionInfo) ||
        config.contains(SemanticsProperties.IndexForKey)

/**
 * The row of [title] (unmerged tree): the widest ancestor of its title that holds no other row
 * title of [known] and is inside the list.
 */
fun ComposeTestRule.row(title: String, known: Collection<String>): SemanticsNode {
    var node = titleNode(title) ?: throw AssertionError("no row \"$title\" on screen: \"${screenText()}\"")
    val others = known.filter { it != title }.toSet()
    while (true) {
        val parent = node.parent ?: break
        if (parent.isList() || parent.subtree().any { n -> n.texts().any { it in others } }) break
        node = parent
    }
    return node
}

/** Everything a row says (visible text, content and state descriptions), normalized. */
fun ComposeTestRule.facts(title: String, known: Collection<String>): String =
    norm(
        row(title, known).subtree().flatMap { n ->
            n.texts() + n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
                listOfNotNull(n.config.getOrNull(SemanticsProperties.StateDescription))
        }.joinToString(" · "),
    )

/** The visible texts of a row (no descriptions). */
fun ComposeTestRule.rowTexts(title: String, known: Collection<String>): List<String> =
    row(title, known).subtree().flatMap { it.texts() }.toList()

/** Whether [facts] mention [word] as a whole word. */
fun mentions(facts: String, word: String): Boolean = Regex("(^|[^a-z])${Regex.escape(word.lowercase())}($|[^a-z])").containsMatchIn(facts)

private fun SemanticsNode.isChevron(): Boolean {
    val c = config
    if (c.contains(SemanticsActions.Expand) || c.contains(SemanticsActions.Collapse)) return true
    if (!c.contains(SemanticsActions.OnClick)) return false
    val words = norm(
        (c.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + listOfNotNull(c[SemanticsActions.OnClick].label, c.getOrNull(SemanticsProperties.StateDescription)))
            .joinToString(" "),
    )
    return words.contains("expand") || words.contains("collapse")
}

/** The chevron of the parent row [title] (unmerged tree), or null when the row has none. */
fun ComposeTestRule.chevron(title: String, known: Collection<String>): SemanticsNode? =
    row(title, known).subtree().firstOrNull { it.isChevron() }

/** Whether a chevron shows its parent expanded (true) or collapsed (false); null when it doesn't say. */
fun expanded(chevron: SemanticsNode): Boolean? {
    val c = chevron.config
    val state = c.getOrNull(SemanticsProperties.StateDescription)?.let(::norm)
    if (state != null && state.contains("collapsed")) return false
    if (state != null && state.contains("expanded")) return true
    val canExpand = c.contains(SemanticsActions.Expand)
    val canCollapse = c.contains(SemanticsActions.Collapse)
    if (canExpand != canCollapse) return canCollapse
    val words = norm((c.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + listOfNotNull(c.getOrNull(SemanticsActions.OnClick)?.label)).joinToString(" "))
    if (words.contains("collapse")) return true
    if (words.contains("expand")) return false
    return null
}

/** The chevron's interaction, by its node ID. */
fun ComposeTestRule.onChevron(title: String, known: Collection<String>): SemanticsNodeInteraction {
    val id = (chevron(title, known) ?: throw AssertionError("the row \"$title\" has no chevron (expand/collapse control)")).id
    return onNode(SemanticsMatcher("semantics id $id") { it.id == id }, useUnmergedTree = true)
}

/** Taps the chevron of parent [title]: a click, or its expand/collapse action. */
fun ComposeTestRule.tapChevron(title: String, known: Collection<String>) {
    val node = chevron(title, known) ?: throw AssertionError("the row \"$title\" has no chevron")
    val target = onChevron(title, known)
    when {
        node.config.contains(SemanticsActions.OnClick) -> target.performClick()
        node.config.contains(SemanticsActions.Collapse) -> target.performSemanticsAction(SemanticsActions.Collapse)
        else -> target.performSemanticsAction(SemanticsActions.Expand)
    }
}

/** The show-completed switch: in the filter sheet since unified-filters (the header's "K done" is plain text). */
val doneToggle = SemanticsMatcher("the show completed switch") { node ->
    node.config.getOrNull(SemanticsProperties.TestTag) == TodayTags.FILTER_SHOW_COMPLETED &&
        node.config.contains(SemanticsProperties.ToggleableState)
}

/** Opens the filter sheet from the count line's filter button and waits for it. */
fun ComposeTestRule.openFilterSheet() {
    onNodeWithTag(TodayTags.FILTER_BUTTON).performClick()
    waitUntil(5_000) { onAllNodes(doneToggle).fetchSemanticsNodes().isNotEmpty() }
}

/** Closes the filter sheet with Back and waits until it is gone. */
fun ComposeTestRule.closeFilterSheet() {
    waitForIdle()
    pressBack()
    waitUntil(5_000) { onAllNodes(hasTestTag(TodayTags.FILTER_SHEET)).fetchSemanticsNodes().isEmpty() }
}

/** Toggles show completed: the filter sheet's switch (open, tap, close). */
fun ComposeTestRule.tapDone() {
    openFilterSheet()
    onNode(doneToggle).performClick()
    closeFilterSheet()
}

/** The show-completed switch's state (read in the filter sheet). */
fun ComposeTestRule.doneState(): ToggleableState? {
    openFilterSheet()
    val state = onNode(doneToggle).fetchSemanticsNode().config.getOrNull(SemanticsProperties.ToggleableState)
    closeFilterSheet()
    return state
}

/** The layout of the text node whose text contains [text] (unmerged tree). */
fun ComposeTestRule.layoutOf(text: String): TextLayoutResult {
    val node = onAllNodes(hasText(text, substring = true), useUnmergedTree = true).fetchSemanticsNodes()
        .firstOrNull { it.config.contains(SemanticsActions.GetTextLayoutResult) }
        ?: throw AssertionError("no text \"$text\" on screen")
    val results = mutableListOf<TextLayoutResult>()
    // On the UI thread: the action may lay the text out, and Compose lays out on one thread only.
    runOnUiThread { node.config[SemanticsActions.GetTextLayoutResult].action?.invoke(results) }
    return results.firstOrNull() ?: throw AssertionError("no text layout for \"$text\"")
}

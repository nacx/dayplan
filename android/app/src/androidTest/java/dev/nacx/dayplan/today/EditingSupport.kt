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

import android.view.KeyEvent
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.performScrollTo
import androidx.test.platform.app.InstrumentationRegistry
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.context
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.watchDayFirst

// Helpers of the editing instrumented tests (README: test/acceptance/android-editing). Controls are
// found by the TodayTags test tags (the check per task ID, the entry bar, the sheet and its items,
// the snackbar and its Undo); rows by their visible title, as in TodaySupport.kt.

/** Matches the node tagged [tag] or any node inside it. */
private fun inTag(tag: String) = hasTestTag(tag) or hasAnyAncestor(hasTestTag(tag))

/** The entry bar's text field: the editable node tagged [TodayTags.ENTRY], or inside it. */
fun ComposeTestRule.entry(): SemanticsNodeInteraction = onNode(inTag(TodayTags.ENTRY) and hasSetTextAction(), useUnmergedTree = true)

/** The entry bar's text. */
fun ComposeTestRule.entryText(): String =
    entry().fetchSemanticsNode().config.getOrNull(SemanticsProperties.EditableText)?.text.orEmpty()

/** Whether the entry bar's field has the input focus. */
fun ComposeTestRule.entryFocused(): Boolean =
    entry().fetchSemanticsNode().config.getOrNull(SemanticsProperties.Focused) == true

/** Types [text] into the entry bar (one input, as a paste) and presses the keyboard's action. */
fun ComposeTestRule.addFromEntry(text: String) {
    entry().performTextInput(text)
    entry().performImeAction()
}

/** The status check of task [id]. */
fun ComposeTestRule.check(id: String): SemanticsNodeInteraction = onNodeWithTagUnmerged(TodayTags.check(id))

/** Taps task [id]'s status check. */
fun ComposeTestRule.tapCheck(id: String) = check(id).performClick()

/** The node tagged [tag] in the unmerged tree. */
fun ComposeTestRule.onNodeWithTagUnmerged(tag: String): SemanticsNodeInteraction = onNode(hasTestTag(tag), useUnmergedTree = true)

/** Whether a node tagged [tag] is on screen. */
fun ComposeTestRule.hasTag(tag: String): Boolean = onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()

/** The row of [title], by its node ID (unmerged tree). */
fun ComposeTestRule.onRow(title: String, known: Collection<String>): SemanticsNodeInteraction {
    val id = row(title, known).id
    return onNode(SemanticsMatcher("the row \"$title\"") { it.id == id }, useUnmergedTree = true)
}

/**
 * Opens what the action sheet was, the task's detail (android-details: the detail replaced the
 * sheet, its controls unchanged), by a tap on its row (outside the check and the chevron) or a
 * long-press, with its status list unfolded as the sheet showed it.
 */
fun ComposeTestRule.openSheet(title: String, known: Collection<String>, longPress: Boolean = false) {
    val r = onRow(title, known)
    if (longPress) r.performTouchInput { longClick() } else r.performClick()
    waitFor("the detail of \"$title\" open") { sheetShown() }
    unfoldStatuses()
}

/** Unfolds the detail's status list (its chip) unless it shows. */
fun ComposeTestRule.unfoldStatuses() {
    if (Status.entries.none { hasTag(TodayTags.sheetStatus(it)) }) onNodeWithTagUnmerged(DetailTags.STATUS_CHIP).performClick()
    waitFor("the status list") { Status.entries.all { hasTag(TodayTags.sheetStatus(it)) } }
}

/** Whether the action sheet (now the task's detail page) shows. */
fun ComposeTestRule.sheetShown(): Boolean = hasTag(DetailTags.PAGE)

/** Waits until the action sheet is gone. */
fun ComposeTestRule.waitForSheetClosed() {
    // The sheet closed on a choice; the detail that replaced it stays open (android-details AC-2):
    // leaving it with its Back is the user's next step either way.
    if (sheetShown()) runCatching { onNodeWithTagUnmerged(DetailTags.BACK).performClick() }
    waitFor("the sheet closed") { !sheetShown() }
}

/** Whether the sheet shows [text] (exactly, as a text of a node inside it). */
fun ComposeTestRule.sheetShowsText(text: String): Boolean =
    onAllNodes(hasText(text) and hasAnyAncestor(hasTestTag(DetailTags.PAGE)), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()

/** The node of a selectable sheet item tagged [tag], merged (what TalkBack reads). */
fun ComposeTestRule.sheetItem(tag: String): SemanticsNode = onNode(hasTestTag(tag)).fetchSemanticsNode()

/** Whether the sheet item tagged [tag] is marked selected; null when it says nothing. */
fun ComposeTestRule.selected(tag: String): Boolean? = sheetItem(tag).config.getOrNull(SemanticsProperties.Selected)

/** The sheet's status items marked selected. */
fun ComposeTestRule.selectedStatuses(): List<Status> = Status.entries.filter { selected(TodayTags.sheetStatus(it)) == true }

/** The sheet's priority items marked selected. */
fun ComposeTestRule.selectedPriorities(): List<Priority> = Priority.entries.filter { selected(TodayTags.sheetPriority(it)) == true }

/** Picks [status] in the open detail's status list (unfolding it first). */
fun ComposeTestRule.pickStatus(status: Status) {
    unfoldStatuses()
    onNodeWithTagUnmerged(TodayTags.sheetStatus(status)).performClick()
}

/** Picks [priority] in the open sheet. */
fun ComposeTestRule.pickPriority(priority: Priority) = onNodeWithTagUnmerged(TodayTags.sheetPriority(priority)).performClick()

/** Picks Delete in the open sheet. */
fun ComposeTestRule.pickDelete() {
    onNodeWithTagUnmerged(DetailTags.DELETE).performScrollTo()
    onNodeWithTagUnmerged(DetailTags.DELETE).performClick()
}

/** The sheet's note field (the editable node tagged [TodayTags.NOTE_FIELD], or inside it). */
fun ComposeTestRule.noteField(): SemanticsNodeInteraction = onNode(inTag(TodayTags.NOTE_FIELD) and hasSetTextAction(), useUnmergedTree = true)

/** The note field's text. */
fun ComposeTestRule.noteText(): String =
    noteField().fetchSemanticsNode().config.getOrNull(SemanticsProperties.EditableText)?.text.orEmpty()

/** Types [note] into the sheet's note field and confirms it. */
fun ComposeTestRule.confirmNote(note: String) {
    waitFor("the note field") { onAllNodes(inTag(TodayTags.NOTE_FIELD) and hasSetTextAction(), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
    if (note.isNotEmpty()) noteField().performTextInput(note)
    onNodeWithTagUnmerged(TodayTags.NOTE_SET).performClick()
}

/** Closes the open sheet with the system back action. */
fun pressBack() = InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)

/**
 * Leaves the sheet with Back as a user does: the note field's keyboard takes the first Back
 * (settled at build), so a second one closes the sheet when it is still open.
 */
fun ComposeTestRule.backOutOfSheet() {
    pressBack()
    waitForIdle()
    Thread.sleep(300)
    if (hasTag(DetailTags.PAGE)) pressBack()
}

/** Closes the open sheet (the detail page) with the page's own Back, as a swipe down closed the sheet. */
fun ComposeTestRule.swipeSheetDown() = onNodeWithTagUnmerged(DetailTags.BACK).performClick()

/** Closes the open sheet (the detail page, a full page: nothing is outside it) with its Back. */
fun ComposeTestRule.tapOutsideSheet() = onNodeWithTagUnmerged(DetailTags.BACK).performClick()

/** Every text of the snackbar (unmerged tree), normalized (typographic quotes made plain); null when none shows. */
fun ComposeTestRule.snackbarText(): String? {
    val nodes = onAllNodes(inTag(TodayTags.SNACKBAR), useUnmergedTree = true).fetchSemanticsNodes()
    if (nodes.isEmpty()) return null
    return norm(nodes.flatMap { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }.distinct().joinToString(" "))
        .replace('“', '"').replace('”', '"')
}

/** Whether a snackbar shows. */
fun ComposeTestRule.snackbarShown(): Boolean = hasTag(TodayTags.SNACKBAR)

/** Taps the snackbar's Undo. */
/**
 * Taps the snackbar's Undo through its click action: a touch can miss while the bar still moves
 * with a closing keyboard (adjustResize).
 */
fun ComposeTestRule.tapUndo() = onNodeWithTagUnmerged(TodayTags.UNDO).performSemanticsAction(SemanticsActions.OnClick)

/** The ID of the stored task titled [title], failing when there is none. */
suspend fun PlannerServiceClientInterface.idOf(title: String): String =
    everything().firstOrNull { it.title == title }?.id ?: throw AssertionError("no stored task \"$title\"")

/** Sets task [id]'s priority as [client] (another API client by default). */
suspend fun PlannerServiceClientInterface.setPriorityAs(
    id: String,
    priority: dev.nacx.dayplan.proto.dayplan.v1.Priority,
    client: String = OTHER,
) {
    setPriority(SetPriorityRequest.newBuilder().setClientId(client).setTaskId(id).setPriority(priority).build()).getOrThrow()
}

/** Task [id] as stored, without its update time (to compare "nothing written"); null when deleted. */
suspend fun PlannerServiceClientInterface.storedState(id: String): Task? = stored(id)?.toBuilder()?.clearUpdatedAt()?.build()

/** Today's view's titles, in order (top-level tasks with their subtasks after each). */
suspend fun PlannerServiceClientInterface.todayTitles(): List<String> =
    watchDayFirst().tasksList.flatMap { e -> listOf(e.task.title) + e.subtasksList.map { it.task.title } }

/** The top of [title]'s text on screen (unmerged tree), to compare the order rows are drawn in. */
fun ComposeTestRule.topOf(title: String): Float =
    (titleNode(title) ?: throw AssertionError("no row \"$title\" on screen: \"${screenText()}\"")).boundsInRoot.top

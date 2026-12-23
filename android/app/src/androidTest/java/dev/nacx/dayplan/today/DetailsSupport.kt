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
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.proto.dayplan.v1.Task

// Helpers of the task detail's instrumented tests (README: test/acceptance/android-details). The
// page and its controls are found by DetailTags; the status, priority and note controls keep the
// sheet's TodayTags (moved unchanged into TaskControls); rows by their visible title, as in
// TodaySupport.kt.

/** Matches the node tagged [tag] or any node inside it. */
fun inDetailTag(tag: String) = hasTestTag(tag) or hasAnyAncestor(hasTestTag(tag))

/** Matches a node inside the detail page. */
val inPage = hasAnyAncestor(hasTestTag(DetailTags.PAGE))

/** Whether the detail page shows. */
fun ComposeTestRule.detailShown(): Boolean = hasTag(DetailTags.PAGE)

/** The editable node tagged [tag] (or inside it). */
fun ComposeTestRule.field(tag: String): SemanticsNodeInteraction = onNode(inDetailTag(tag) and hasSetTextAction(), useUnmergedTree = true)

/** Whether an editable node tagged [tag] (or inside it) is on screen. */
fun ComposeTestRule.hasField(tag: String): Boolean =
    onAllNodes(inDetailTag(tag) and hasSetTextAction(), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()

/** The text of the editable node tagged [tag]. */
fun ComposeTestRule.fieldText(tag: String): String =
    field(tag).fetchSemanticsNode().config.getOrNull(SemanticsProperties.EditableText)?.text.orEmpty()

/** Whether the editable node tagged [tag] has the input focus. */
fun ComposeTestRule.fieldFocused(tag: String): Boolean =
    field(tag).fetchSemanticsNode().config.getOrNull(SemanticsProperties.Focused) == true

/** The detail's title, as its field reads. */
fun ComposeTestRule.detailTitle(): String = fieldText(DetailTags.TITLE)

/** Every text (and description) inside the node tagged [tag], normalized (TodaySupport's [norm]). */
fun ComposeTestRule.textIn(tag: String): String =
    norm(
        onAllNodes(inDetailTag(tag), useUnmergedTree = true).fetchSemanticsNodes().flatMap { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
                n.config.getOrNull(SemanticsProperties.EditableText).let { listOfNotNull(it?.text) } +
                n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        }.distinct().joinToString(" · "),
    )

/** Every text of the detail page, normalized. */
fun ComposeTestRule.pageText(): String = textIn(DetailTags.PAGE)

/** Waits until the detail of [title] shows (its title field reads it). */
fun ComposeTestRule.waitForDetail(title: String) =
    waitFor("the detail of \"$title\"") { detailShown() && runCatching { detailTitle() }.getOrNull() == title }

/** Waits until no detail shows. */
fun ComposeTestRule.waitForDetailClosed() = waitFor("the detail closed") { !detailShown() }

/** Opens the detail of [title] by a tap on its row (outside the check and the chevron), or a long-press released without moving. */
fun ComposeTestRule.openDetail(title: String, known: Collection<String>, longPress: Boolean = false) {
    // The row is the title's nearest clickable ancestor: in Week a section's only row would
    // otherwise climb to its day's card (row() stops at the first ancestor holding another title).
    var node = titleNode(title) ?: throw AssertionError("no row \"$title\" on screen: \"${screenText()}\"")
    while (!node.config.contains(SemanticsActions.OnClick)) node = node.parent ?: break
    val id = if (node.config.contains(SemanticsActions.OnClick)) node.id else row(title, known).id
    val r = onNode(SemanticsMatcher("the row \"$title\"") { it.id == id }, useUnmergedTree = true)
    if (longPress) {
        r.performTouchInput { longClick() }
    } else {
        r.performSemanticsAction(SemanticsActions.OnClick)
    }
    waitForDetail(title)
}

/** Taps (by its click action) the node tagged [tag], scrolled into view first when it can be. */
fun ComposeTestRule.tapTag(tag: String) {
    val node = onNode(hasTestTag(tag), useUnmergedTree = true)
    runCatching { node.performScrollTo() }
    val clickable = onAllNodes(inDetailTag(tag) and SemanticsMatcher.keyIsDefined(SemanticsActions.OnClick), useUnmergedTree = true)
        .fetchSemanticsNodes().firstOrNull()
        ?: throw AssertionError("nothing clickable tagged $tag; the page reads \"${pageText()}\"")
    onNode(SemanticsMatcher("clickable $tag") { it.id == clickable.id }, useUnmergedTree = true).performSemanticsAction(SemanticsActions.OnClick)
}

/** The detail's own Back control. */
fun ComposeTestRule.tapDetailBack() = tapTag(DetailTags.BACK)

/** Renames the shown task: replaces the title field's text with [title] and presses Done. */
fun ComposeTestRule.renameTo(title: String) {
    field(DetailTags.TITLE).performTextReplacement(title)
    field(DetailTags.TITLE).performImeAction()
}

/** Opens the notes' raw text field (a tap on the rendered notes or on "Add notes"). */
fun ComposeTestRule.editNotes() {
    if (!hasField(DetailTags.NOTES_FIELD)) tapTag(DetailTags.NOTES)
    waitFor("the notes field") { hasField(DetailTags.NOTES_FIELD) }
}

/** Opens the status list (the chip) and picks [status], with [note] for the statuses that take one. */
fun ComposeTestRule.pickDetailStatus(status: Status, note: String? = null) {
    if (!hasTag(TodayTags.sheetStatus(status))) tapTag(DetailTags.STATUS_CHIP)
    waitFor("the status list") { hasTag(TodayTags.sheetStatus(status)) }
    tapTag(TodayTags.sheetStatus(status))
    if (note != null) confirmNote(note)
}

/** Unfolds the card tagged [card] unless the control tagged [control] already shows. */
fun ComposeTestRule.unfold(card: String, control: String) {
    if (!hasTag(control)) tapTag(card)
    waitFor("$control in the unfolded $card") { hasTag(control) }
}

/** The Add subtask line's field (tapping the line first when it isn't a field yet). */
fun ComposeTestRule.addSubtaskField(): SemanticsNodeInteraction {
    if (!hasField(DetailTags.ADD_SUBTASK)) tapTag(DetailTags.ADD_SUBTASK)
    waitFor("the Add subtask field") { hasField(DetailTags.ADD_SUBTASK) }
    return field(DetailTags.ADD_SUBTASK)
}

/** Types [title] in the Add subtask line and presses Enter. */
fun ComposeTestRule.addSubtask(title: String) {
    val f = addSubtaskField()
    f.performTextInput(title)
    f.performImeAction()
}

/** The subtask titles the detail lists, top to bottom. */
fun ComposeTestRule.subtaskOrder(ids: Map<String, String>): List<String> =
    ids.entries.filter { hasTag(DetailTags.subtask(it.value)) }
        .sortedBy { onNode(hasTestTag(DetailTags.subtask(it.value)), useUnmergedTree = true).fetchSemanticsNode().boundsInRoot.top }
        .map { it.key }

/** The node tagged [tag], merged (what TalkBack reads). */
fun ComposeTestRule.merged(tag: String): SemanticsNode = onNode(hasTestTag(tag)).fetchSemanticsNode()

/** Whether the node tagged [tag] is enabled (merged tree). */
fun ComposeTestRule.enabled(tag: String): Boolean = !merged(tag).config.contains(SemanticsProperties.Disabled)

/** A HH:MM time in the text of the node tagged [tag], or null. */
fun ComposeTestRule.timeIn(tag: String): String? = Regex("\\b([01]\\d|2[0-3]):[0-5]\\d\\b").find(textIn(tag))?.value

/** Whether a node with exactly [text] shows inside the page. */
fun ComposeTestRule.pageShows(text: String): Boolean =
    onAllNodes(hasText(text) and inPage, useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()

/** The stored task [id], or a failure naming it. */
suspend fun PlannerServiceClientInterface.mustStored(id: String): Task = stored(id) ?: throw AssertionError("task $id isn't stored")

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
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isDialog
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/**
 * TalkBack semantics of editing (AC-21; README: test/acceptance/android-editing): what an
 * accessibility service reads (the merged tree, a node's own description). Focus moving into the
 * sheet and back to the row is TalkBack's own traversal and is checked by hand on the AVD.
 */
@RunWith(AndroidJUnit4::class)
class EditingA11yTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun showToday(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    private fun SemanticsNode.spoken(): String = norm(
        (config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
            config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
            listOfNotNull(config.getOrNull(SemanticsProperties.EditableText)?.text) +
            listOfNotNull(config.getOrNull(SemanticsProperties.StateDescription))).joinToString(" · "),
    )

    /** The merged node tagged [tag] (what TalkBack reads as one item). */
    private fun merged(tag: String): SemanticsNode = compose.onNode(hasTestTag(tag)).fetchSemanticsNode()

    // AC-21: each status check is its own control: its own description says the task's status,
    // and its click action is labelled with what a tap does ("Start", "Complete", "Reopen").
    @Test
    fun ac21_theCheckSaysItsStatusAndWhatATapDoes() {
        val ids = runBlocking {
            linkedMapOf(
                planner.add("Todo").id to ("to do" to "Start"),
                planner.add("Doing").id.also { planner.setPhase(it, Phase.PHASE_DOING) } to ("in progress" to "Complete"),
                planner.add("Finished").id.also { planner.complete(it) } to ("done" to "Reopen"),
                planner.add("Waiting").id.also { planner.setPhase(it, Phase.PHASE_WAITING_FOR_FEEDBACK) } to ("feedback" to "Start"),
            )
        }
        showToday {
            compose.waitForRow("Waiting")
            compose.tapDone()
            compose.waitForRow("Finished")
            for ((id, want) in ids) {
                val (status, action) = want
                val node = merged(TodayTags.check(id))
                val own = norm(node.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty().joinToString(" · ") +
                    " · " + node.config.getOrNull(SemanticsProperties.StateDescription).orEmpty())
                assertTrue("the check of $id doesn't say \"$status\": \"$own\"", mentions(own.replace("follow up", "follow-up"), status))
                val click = node.config.getOrNull(SemanticsActions.OnClick)
                assertNotNull("the check of $id has no click action", click)
                assertEquals("the check of $id's action label", action, click!!.label)
            }
        }
    }

    // AC-21: the row (one node with its facts) offers the action that opens its editor: the detail,
    // read "Open details" since android-details (its AC-23), as the sheet's "Edit task" was.
    @Test
    fun ac21_theRowOffersEditTask() {
        runBlocking { planner.add("Write report") }
        showToday {
            compose.waitForRow("Write report")
            val rows = compose.onAllNodes(hasText("Write report", substring = true)).fetchSemanticsNodes()
            assertEquals("nodes holding the title in the merged tree (want one TalkBack item)", 1, rows.size)
            val row = rows.single()
            val click = row.config.getOrNull(SemanticsActions.OnClick)
            val custom = row.config.getOrNull(SemanticsActions.CustomActions).orEmpty().firstOrNull { it.label == OPEN_LABEL }
            assertTrue(
                "the row offers no \"$OPEN_LABEL\" action (click label \"${click?.label}\", custom ${row.config.getOrNull(SemanticsActions.CustomActions)?.map { it.label }})",
                click?.label == OPEN_LABEL || custom != null,
            )
            val target = compose.onNode(SemanticsMatcher("the row") { it.id == row.id })
            if (click?.label == OPEN_LABEL) target.performSemanticsAction(SemanticsActions.OnClick) else compose.runOnUiThread { custom!!.action() }
            compose.waitFor("the sheet open") { compose.sheetShown() }
        }
    }

    // AC-21: the sheet is a pane TalkBack enters; its status and priority items announce their name
    // and selected state; the note field and its confirm button are labelled.
    @Test
    fun ac21_theSheetItemsAnnounceTheirNameAndSelection() {
        val known = listOf("Report")
        runBlocking { planner.add("Report").id.also { planner.setPhase(it, Phase.PHASE_WAITING_FOR_REVIEW) } }
        val names = mapOf(
            Status.TODO to "to do", Status.DOING to "in progress", Status.FEEDBACK to "feedback", Status.REVIEW to "review",
            Status.FOLLOW_UP to "follow-up", Status.BLOCKED to "blocked", Status.DONE to "done",
        )
        val priorities = mapOf(Priority.NONE to "none", Priority.LOW to "low", Priority.MEDIUM to "medium", Priority.HIGH to "high")
        showToday {
            compose.waitForRow("Report")
            compose.openSheet("Report", known)
            val pane = compose.onAllNodes(isDialog()).fetchSemanticsNodes().isNotEmpty() ||
                compose.onAllNodes(SemanticsMatcher.keyIsDefined(SemanticsProperties.PaneTitle), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty()
            assertTrue("the sheet is neither a dialog nor a pane (TalkBack wouldn't move into it)", pane)

            for ((s, name) in names) {
                val node = merged(TodayTags.sheetStatus(s))
                assertTrue("the status item $s doesn't announce \"$name\": \"${node.spoken()}\"", mentions(node.spoken().replace("follow up", "follow-up"), name))
                assertEquals("the status item $s's selected state", s == Status.REVIEW, node.config.getOrNull(SemanticsProperties.Selected))
            }
            for ((p, name) in priorities) {
                val node = merged(TodayTags.sheetPriority(p))
                assertTrue("the priority item $p doesn't announce \"$name\": \"${node.spoken()}\"", mentions(node.spoken(), name))
                assertEquals("the priority item $p's selected state", p == Priority.NONE, node.config.getOrNull(SemanticsProperties.Selected))
            }

            compose.pickStatus(Status.BLOCKED)
            compose.waitFor("the note field") { compose.hasTag(TodayTags.NOTE_FIELD) }
            val field = merged(TodayTags.NOTE_FIELD)
            assertTrue("the note field isn't labelled \"What is it blocked on?\": \"${field.spoken()}\"", field.spoken().contains("what is it blocked on"))
            val set = merged(TodayTags.NOTE_SET)
            assertTrue("the note's confirm button has no label", set.spoken().isNotBlank())
            assertTrue("the note's confirm button has no click action", set.config.contains(SemanticsActions.OnClick))
        }
    }

    // AC-21: the entry bar is labelled "New task", and an add is announced ("Added <title>") by a
    // polite live region.
    @Test
    fun ac21_theEntryBarIsLabelledAndAnAddIsAnnounced() {
        runBlocking { planner.add("Alpha") }
        showToday {
            compose.waitForRow("Alpha")
            val entry = merged(TodayTags.ENTRY)
            assertTrue("the entry bar isn't labelled \"New task\": \"${entry.spoken()}\"", entry.spoken().contains("new task"))

            compose.addFromEntry("Milk run")
            compose.waitFor("\"Added Milk run\" in a polite live region") {
                compose.onAllNodes(hasLiveRegion, useUnmergedTree = true).fetchSemanticsNodes()
                    .any { n -> n.subtreeTexts().contains("added milk run") }
            }
        }
    }

    // AC-21: the delete snackbar is announced (a live region) and its Undo is a reachable control.
    @Test
    fun ac21_theDeleteSnackbarIsAnnouncedAndItsUndoReachable() {
        val known = listOf("Tango", "Xray")
        runBlocking { planner.add("Tango"); planner.add("Xray") }
        showToday {
            compose.waitForRow("Xray")
            compose.openSheet("Tango", known)
            compose.pickDelete()
            compose.waitFor("the snackbar") { compose.snackbarShown() }
            val announced = compose.onAllNodes(hasLiveRegion, useUnmergedTree = true).fetchSemanticsNodes()
                .any { it.subtreeTexts().contains("deleted") }
            assertTrue("no live region announces the delete snackbar (\"${compose.screenText()}\")", announced)
            val undo = merged(TodayTags.UNDO)
            assertTrue("Undo has no click action", undo.config.contains(SemanticsActions.OnClick))
            assertFalse("Undo is hidden from accessibility", undo.config.contains(SemanticsProperties.HideFromAccessibility))
            assertTrue("Undo isn't labelled \"Undo\": \"${undo.spoken()}\"", mentions(undo.spoken(), "undo"))
        }
    }

    // AC-21: with the system's accessibility timeout set (what TalkBack users set), the delete
    // snackbar stays past 8 s, until dismissed or replaced.
    @Test
    fun ac21_withAnAccessibilityTimeoutTheSnackbarStays() {
        val known = listOf("Tango", "Xray")
        runBlocking { planner.add("Tango"); planner.add("Xray") }
        shell("settings put secure accessibility_interactive_ui_timeout_ms 120000")
        shell("settings put secure accessibility_non_interactive_ui_timeout_ms 120000")
        try {
            showToday {
                compose.waitForRow("Xray")
                compose.openSheet("Tango", known)
                compose.pickDelete()
                compose.waitFor("the snackbar") { compose.snackbarShown() }
                Thread.sleep(11_000)
                assertTrue("the snackbar left within 11 s despite the accessibility timeout", compose.snackbarShown())
            }
        } finally {
            shell("settings delete secure accessibility_interactive_ui_timeout_ms")
            shell("settings delete secure accessibility_non_interactive_ui_timeout_ms")
        }
    }

    /** Every text and description in [this] node's subtree (unmerged), normalized. */
    private fun SemanticsNode.subtreeTexts(): String {
        fun all(n: SemanticsNode): Sequence<SemanticsNode> = sequenceOf(n) + n.children.asSequence().flatMap { all(it) }
        return norm(all(this).flatMap { n ->
            n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
                n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
        }.joinToString(" "))
    }

    private companion object {
        val hasLiveRegion = SemanticsMatcher.keyIsDefined(SemanticsProperties.LiveRegion)
    }
}

/** The row's click label: it opens the task's detail (android-details AC-23; was the sheet's "Edit task"). */
private const val OPEN_LABEL = "Open details"

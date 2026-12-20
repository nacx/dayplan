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

import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsNode
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performClick
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

/** TalkBack semantics of the Today screen (merged tree: what an accessibility service reads). */
@RunWith(AndroidJUnit4::class)
class TodayA11yTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun freshStart() = runBlocking { awaitReady().planner.freshStart() }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun SemanticsNode.spoken(): String = norm(
        (config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() +
            config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } +
            listOfNotNull(config.getOrNull(SemanticsProperties.StateDescription))).joinToString(" · "),
    )

    // AC-20: the row "Write report" (In progress, high priority, carried over, 1/3 subtasks,
    // reminder at 14:30) is one node whose description holds each fact; its chevron is a separate
    // node with an expand/collapse action and state; the counts line is a polite live region; the
    // done count is a toggle with its state.
    @Test
    fun ac20_talkBackReadsEachRowAndTheHeaderControls() {
        val reminder = LocalDate.now().atTime(LocalTime.of(14, 30)).atZone(ZoneId.systemDefault()).toInstant()
        runBlocking {
            val planner = awaitReady().planner
            val p = planner.add("Write report", day(-1), Priority.PRIORITY_HIGH).id
            planner.setPhase(p, Phase.PHASE_DOING)
            planner.complete(planner.addSub(p, "Outline").id)
            planner.addSub(p, "Draft")
            planner.addSub(p, "Proofread")
            planner.setReminder(p, reminder)
            planner.complete(planner.add("Done task").id)
        }
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForRow("Draft")

            val rows = compose.onAllNodes(hasText("Write report", substring = true)).fetchSemanticsNodes()
            assertEquals("nodes holding the title in the merged tree (want one TalkBack item)", 1, rows.size)
            val row = rows.single()
            // What TalkBack reads: a node with a content description is spoken by it alone (its
            // texts and children aren't), so the row's own (unmerged) description must hold it all.
            val own = compose.onNode(androidx.compose.ui.test.SemanticsMatcher("the row's own node") { it.id == row.id }, useUnmergedTree = true)
                .fetchSemanticsNode().config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
            val spoken = norm(own.joinToString(" · "))
            val time = listOf("14:30", norm(DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT).format(LocalTime.of(14, 30))))
            for ((fact, ok) in listOf(
                "title" to spoken.contains("write report"),
                "status in progress" to spoken.contains("in progress"),
                "high priority" to mentions(spoken, "high"),
                "carried over" to spoken.contains("carried over"),
                "subtasks 1 of 3 done" to spoken.contains("1 of 3"),
                "reminder at 14:30" to time.any { spoken.contains(it) },
            )) {
                assertTrue("the row's description lacks $fact: \"$spoken\"", ok)
            }

            val chevrons = compose.onAllNodes(hasExpandOrCollapse).fetchSemanticsNodes()
                .filter { it.id != row.id && row.boundsInRoot.contains(it.boundsInRoot.center) }
            assertEquals("chevron nodes in the row (want one, separate from the row)", 1, chevrons.size)
            val chevron = chevrons.single()
            assertNotNull("the chevron has no state description", chevron.config.getOrNull(SemanticsProperties.StateDescription))
            assertEquals("the chevron's state", true, expanded(chevron))

            val live = compose.onAllNodes(hasLiveRegion).fetchSemanticsNodes()
                .filter { n -> Regex("\\d+ open").containsMatchIn(n.spoken()) && Regex("\\d+ in progress").containsMatchIn(n.spoken()) }
            assertEquals("polite live regions holding the counts (\"${compose.screenText()}\")", 1, live.size)

            val toggle = compose.onAllNodes(hasToggleState).fetchSemanticsNodes().filter { Regex("\\d+ done").containsMatchIn(it.spoken()) }
            assertEquals("toggles holding the done count", 1, toggle.size)
            assertEquals("the done toggle's state", ToggleableState.Off, toggle.single().config[SemanticsProperties.ToggleableState])
            compose.onNode(doneToggle).performClick()
            compose.waitFor("the done toggle on") {
                compose.onAllNodes(hasToggleState).fetchSemanticsNodes()
                    .any { Regex("\\d+ done").containsMatchIn(it.spoken()) && it.config[SemanticsProperties.ToggleableState] == ToggleableState.On }
            }
        }
    }

    private companion object {
        val hasExpandOrCollapse = androidx.compose.ui.test.SemanticsMatcher("an expand/collapse control") {
            val c = it.config
            c.contains(SemanticsActions.Expand) || c.contains(SemanticsActions.Collapse) ||
                (c.contains(SemanticsActions.OnClick) && norm(
                    (c.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + listOfNotNull(c[SemanticsActions.OnClick].label)).joinToString(" "),
                ).let { w -> w.contains("expand") || w.contains("collapse") })
        }
        val hasLiveRegion = androidx.compose.ui.test.SemanticsMatcher("a polite live region") {
            it.config.getOrNull(SemanticsProperties.LiveRegion) == LiveRegionMode.Polite
        }
        val hasToggleState = androidx.compose.ui.test.SemanticsMatcher.keyIsDefined(SemanticsProperties.ToggleableState)
    }
}

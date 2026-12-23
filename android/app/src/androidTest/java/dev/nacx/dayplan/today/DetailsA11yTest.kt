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

import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.link
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.ZoneId

/**
 * The task detail with TalkBack's eyes and with "Remove animations" on (README:
 * test/acceptance/android-details, AC-23 and AC-24): what each node reads, its actions and its
 * state, from the merged semantics tree. TalkBack itself (speech, focus order) is a human check.
 */
@RunWith(AndroidJUnit4::class)
class DetailsA11yTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface
    private val today: LocalDate get() = LocalDate.now()

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun launch(block: () -> Unit) = ActivityScenario.launch(MainActivity::class.java).use { block() }

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    /** What the merged node tagged [tag] reads: its texts, descriptions and state. */
    private fun reads(tag: String): String = compose.merged(tag).spoken()

    /** The custom actions of the merged node tagged [tag]. */
    private fun actions(tag: String): List<CustomAccessibilityAction> =
        compose.merged(tag).config.getOrNull(SemanticsActions.CustomActions).orEmpty()

    // AC-23: a row's click action reads "Open details" (its custom actions stay).
    @Test
    fun ac23_aRowsClickReadsOpenDetails() {
        add("Write report")
        launch {
            compose.waitForRow("Write report")
            val row = compose.onAllNodes(hasText("Write report", substring = true)).fetchSemanticsNodes().single()
            assertEquals("the row's click label", "Open details", row.config.getOrNull(SemanticsActions.OnClick)?.label)
            assertTrue("the row lost its custom actions", row.config.getOrNull(SemanticsActions.CustomActions).orEmpty().isNotEmpty())
        }
    }

    // AC-23: the section names Notes, Subtasks, Links, Repeat and Reminder are headings.
    @Test
    fun ac23_sectionNamesAreHeadings() {
        add("T")
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.waitFor("the Reminder card") { compose.hasTag(DetailTags.REMINDER) }
            val headings = compose.onAllNodes(SemanticsMatcher.keyIsDefined(SemanticsProperties.Heading) and inPage)
                .fetchSemanticsNodes().map { it.spoken() }
            for (name in listOf("notes", "subtasks", "links", "repeat", "reminder")) {
                assertTrue("\"$name\" isn't a heading; headings: $headings", headings.any { it.contains(name) })
            }
        }
    }

    // AC-23: a link reads its group, title, status and day ("Blocked by: Buy paint, open, Thursday");
    // its unlink control reads "Unlink Buy paint" and opening it "Open Buy paint".
    @Test
    fun ac23_linksRead() {
        val day = today.plusDays(2)
        val t = add("T")
        val u = add("Buy paint", day)
        runBlocking { planner.link(t, u) }
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.waitFor("the link") { compose.hasTag(DetailTags.link(u)) }
            val said = reads(DetailTags.link(u))
            assertTrue("the link doesn't read its group: $said", said.contains("blocked by"))
            assertTrue("the link doesn't read its title: $said", said.contains("buy paint"))
            assertTrue("the link doesn't read its status: $said", mentions(said, "open") || mentions(said, "to do"))
            assertTrue("the link doesn't read its day: $said", namesDay(said, day))
            val open = compose.merged(DetailTags.link(u)).config.getOrNull(SemanticsActions.OnClick)?.label
            assertEquals("the link's open action", "Open Buy paint", open)
            assertTrue("the unlink control reads \"${reads(DetailTags.unlink(u))}\"", reads(DetailTags.unlink(u)).contains("unlink buy paint"))
        }
    }

    // AC-23: a subtask offers Rename, Delete, Move up and Move down; Move down reorders it.
    @Test
    fun ac23_subtasksOfferTheirActions() {
        val p = add("P")
        val a = runBlocking { planner.addSub(p, "A").id }
        val b = runBlocking { planner.addSub(p, "B").id }
        launch {
            compose.waitForRow("B")
            compose.openDetail("P", listOf("P", "A", "B"))
            compose.waitFor("the subtasks") { compose.hasTag(DetailTags.subtask(a)) }
            val labels = actions(DetailTags.subtask(a)).map { norm(it.label) }
            for (want in listOf("rename", "delete", "move down")) assertTrue("A offers no \"$want\": $labels", labels.any { it.startsWith(want) })
            assertTrue("B offers no Move up: ${actions(DetailTags.subtask(b)).map { it.label }}", actions(DetailTags.subtask(b)).any { norm(it.label).startsWith("move up") })
            val down = actions(DetailTags.subtask(a)).first { norm(it.label).startsWith("move down") }
            compose.runOnUiThread { down.action() }
            compose.waitFor("B, A stored") {
                runBlocking { planner.everything() }.filter { it.parentId == p }.sortedBy { it.rank }.map { it.title } == listOf("B", "A")
            }
        }
    }

    // AC-23: a notes checkbox reads its line's text and its checked state, and its action toggles it.
    @Test
    fun ac23_notesCheckboxesRead() {
        val id = add("T")
        runBlocking { planner.setNotes(id, "- [ ] call Ana\n- [x] book room") }
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.waitFor("the checkbox") { compose.hasTag(DetailTags.checkbox(0)) }
            val node = compose.merged(DetailTags.checkbox(0))
            assertTrue("the checkbox doesn't read its line: ${node.spoken()}", node.spoken().contains("call ana"))
            assertEquals(ToggleableState.Off, node.config.getOrNull(SemanticsProperties.ToggleableState))
            assertEquals(ToggleableState.On, compose.merged(DetailTags.checkbox(1)).config.getOrNull(SemanticsProperties.ToggleableState))
            compose.onNode(hasTestTag(DetailTags.checkbox(0))).performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("call Ana checked") { runBlocking { planner.stored(id) }?.notes == "- [x] call Ana\n- [x] book room" }
            val notesActions = compose.onAllNodes(inDetailTag(DetailTags.NOTES)).fetchSemanticsNodes()
                .flatMap { n -> n.config.getOrNull(SemanticsActions.CustomActions).orEmpty().map { norm(it.label) } + listOfNotNull(n.config.getOrNull(SemanticsActions.OnClick)?.label?.let(::norm)) }
            assertTrue("the notes block offers no \"Edit notes\": $notesActions", notesActions.any { it == "edit notes" })
        }
    }

    // AC-23: a reminder preset reads its label and time ("Tomorrow, 09:00").
    @Test
    fun ac23_presetsReadTheirTime() {
        add("T")
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            val said = reads(DetailTags.preset("TOMORROW"))
            assertTrue("Tomorrow reads \"$said\"", said.contains("tomorrow") && said.contains("09:00"))
            val hour = runBlocking { awaitReady() }.handle.reminderPresets(System.currentTimeMillis(), ZoneId.systemDefault().id).hour!!
            val time = java.time.Instant.ofEpochMilli(hour).atZone(ZoneId.systemDefault()).toLocalTime().toString().take(5)
            assertTrue("In 1 hour reads \"${reads(DetailTags.preset("HOUR"))}\"", reads(DetailTags.preset("HOUR")).let { it.contains("1 hour") && it.contains(time) })
        }
    }

    // AC-23: a link candidate that would create a cycle reads as disabled, with its reason.
    @Test
    fun ac23_aCycleCandidateReadsDisabledWithItsReason() {
        val a = add("Alpha")
        val b = add("Bravo")
        val c = add("Charlie")
        runBlocking {
            planner.link(a, b)
            planner.link(b, c)
        }
        launch {
            compose.waitForRow("Charlie")
            compose.openDetail("Charlie", listOf("Alpha", "Bravo", "Charlie"))
            compose.tapTag(DetailTags.ADD_LINK)
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.waitFor("Alpha listed") { compose.hasTag(DetailTags.candidate(a)) }
            val node = compose.merged(DetailTags.candidate(a))
            assertTrue("Alpha isn't disabled", node.config.contains(SemanticsProperties.Disabled))
            assertTrue("Alpha doesn't read its reason: ${node.spoken()}", node.spoken().contains("would create a loop"))
        }
    }

    // AC-24: with "Remove animations" on, the detail opens, a link is followed, Back returns and the
    // detail closes with no motion: on the first frame it shows, it is where it settles.
    @Test
    fun ac24_withAnimationsOffTheDetailIsInstant() {
        val t = add("T")
        val u = add("U")
        runBlocking { planner.link(t, u) }
        val scales = listOf("animator_duration_scale", "transition_animation_scale", "window_animation_scale")
        val saved = scales.associateWith { shell("settings get global $it").trim() }
        try {
            for (s in scales) shell("settings put global $s 0")
            launch {
                compose.waitForRow("U")
                compose.mainClock.autoAdvance = false
                try {
                    compose.onRow("T", listOf("T", "U")).performSemanticsAction(SemanticsActions.OnClick)
                    firstFrame("the detail") { compose.detailShown() }
                    still { compose.merged(DetailTags.PAGE).boundsInRoot }

                    compose.onNode(hasTestTag(DetailTags.link(u))).performSemanticsAction(SemanticsActions.OnClick)
                    firstFrame("U's detail") { runCatching { compose.detailTitle() }.getOrNull() == "U" }
                    still { compose.merged(DetailTags.PAGE).boundsInRoot }

                    pressBack()
                    firstFrame("T's detail again") { runCatching { compose.detailTitle() }.getOrNull() == "T" }
                    still { compose.merged(DetailTags.PAGE).boundsInRoot }

                    pressBack()
                    firstFrame("the detail closed") { !compose.detailShown() }
                    still { compose.titleNode("T")!!.boundsInRoot }
                } finally {
                    compose.mainClock.autoAdvance = true
                }
            }
        } finally {
            for ((s, v) in saved) shell(if (v == "null" || v.isEmpty()) "settings delete global $s" else "settings put global $s $v")
        }
    }

    private fun firstFrame(what: String, timeoutMs: Long = 10_000, ok: () -> Boolean) {
        val deadline = System.currentTimeMillis() + timeoutMs
        while (!ok()) {
            assertTrue("$what never drawn within $timeoutMs ms", System.currentTimeMillis() < deadline)
            compose.mainClock.advanceTimeByFrame()
            Thread.sleep(5)
        }
    }

    /** Fails unless [bounds] are the same a second of frames later (no motion left). */
    private fun still(bounds: () -> Rect) {
        val before = bounds()
        compose.mainClock.advanceTimeBy(1_000)
        assertEquals("the place at the first frame vs a second later (motion with animations off)", before, bounds())
    }
}

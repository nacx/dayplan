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

import android.app.Instrumentation
import android.content.Intent
import android.content.IntentFilter
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.onRoot
import org.junit.Assert.assertNotNull
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performScrollToIndex
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeLeft
import androidx.compose.ui.test.click
import androidx.compose.ui.text.LinkAnnotation
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.link
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkRole
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.setRecurrence
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.watchDayFirst
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.shell.MainActivity
import com.google.protobuf.FieldMask
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import com.google.type.DayOfWeek as ProtoDayOfWeek
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * The task detail on the device (README: test/acceptance/android-details), against the app's real
 * core (one shared database: each test starts from none). What the core stores is read through
 * the API; what the page shows, from its semantics by DetailTags.
 */
@RunWith(AndroidJUnit4::class)
class DetailsTest {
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

    private fun launch(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    private fun sub(parent: String, title: String): String = runBlocking { planner.addSub(parent, title).id }

    private fun stored(id: String): Task? = runBlocking { planner.stored(id) }

    /** Waits until the stored task [id] satisfies [ok]. */
    private fun waitStored(what: String, id: String, ok: (Task?) -> Boolean) = compose.waitFor(what) { ok(stored(id)) }

    // ---- AC-1 ----

    // AC-1: a tap on T's row opens its detail with every section (title, status, priority, notes,
    // subtasks, links, repeat, reminder, Move to day… and Delete); Back (the system's, then the
    // page's own control) shows the list again at the same scroll position.
    @Test
    fun ac1_tapOpensTheDetail() {
        val titles = (1..30).map { "Row %02d".format(it) }
        for (t in titles) add(t)
        launch {
            compose.waitForRow("Row 01")
            compose.onNodeWithTag(TodayTags.LIST).performScrollToIndex(20)
            compose.waitForIdle()
            val title = titles.first { compose.shows(it) && compose.titleNode(it)!!.boundsInRoot.top > compose.listBounds().top + 10 }
            val top = compose.titleNode(title)!!.boundsInRoot.top

            compose.openDetail(title, titles)
            for (tag in listOf(DetailTags.STATUS_CHIP, DetailTags.NOTES, DetailTags.SUBTASKS, DetailTags.LINKS, DetailTags.REPEAT, DetailTags.REMINDER, DetailTags.MOVE, DetailTags.DELETE)) {
                compose.waitFor("$tag on the page") { compose.hasTag(tag) }
            }
            assertTrue("no priority control on the page", Priority.entries.any { compose.hasTag(TodayTags.sheetPriority(it)) })

            pressBack()
            compose.waitForDetailClosed()
            compose.waitForRow(title)
            assertEquals("the list's scroll position after Back", top, compose.titleNode(title)!!.boundsInRoot.top, 2f)

            compose.openDetail(title, titles)
            compose.tapDetailBack()
            compose.waitForDetailClosed()
            assertEquals("the list's scroll position after the page's Back", top, compose.titleNode(title)!!.boundsInRoot.top, 2f)
        }
    }

    // AC-1: a row of Week opens its detail too, and so does a long-press released without moving.
    @Test
    fun ac1_weekRowAndLongPressOpenIt() {
        add("Alpha")
        add("Bravo", today.plusDays(1))
        val known = listOf("Alpha", "Bravo")
        launch {
            compose.waitForRow("Alpha")
            compose.openDetail("Alpha", known, longPress = true)
            pressBack()
            compose.waitForDetailClosed()

            compose.showMode(ViewMode.WEEK)
            compose.waitForRow("Bravo")
            compose.openDetail("Bravo", known)
            pressBack()
            compose.waitForDetailClosed()
        }
    }

    // AC-1: the status check still cycles the status, and the chevron still collapses, without
    // opening the detail.
    @Test
    fun ac1_checkAndChevronDontOpenIt() {
        val p = add("Parent")
        sub(p, "Child")
        val known = listOf("Parent", "Child")
        launch {
            compose.waitForRow("Child")
            compose.tapCheck(p)
            waitStored("Parent in progress", p) { it?.phase == Phase.PHASE_DOING }
            compose.tapChevron("Parent", known)
            compose.waitForRow("Child", shown = false)
            compose.waitForIdle()
            assertFalse("a check or chevron tap opened the detail", compose.detailShown())
        }
    }

    // ---- AC-2 ----

    // AC-2: through the detail, Blocked with "waiting on Ana", a priority, Move to day… (a later
    // day) and Delete (on fresh tasks) have the sheet's results; Delete closes the detail and Undo
    // brings the task back.
    @Test
    fun ac2_theDetailDoesWhatTheSheetDid() {
        val target = today.plusDays(2)
        val a = add("Alpha")
        val b = add("Bravo")
        val c = add("Charlie")
        val known = listOf("Alpha", "Bravo", "Charlie")
        launch {
            compose.waitForRow("Charlie")
            compose.openDetail("Alpha", known)
            compose.pickDetailStatus(Status.BLOCKED, "waiting on Ana")
            waitStored("Alpha blocked with its note", a) { it?.phase == Phase.PHASE_BLOCKED && it.statusNote == "waiting on Ana" }
            compose.tapTag(TodayTags.sheetPriority(Priority.HIGH))
            waitStored("Alpha high", a) { it?.priority == ProtoPriority.PRIORITY_HIGH }
            assertTrue("the detail closed after a status or priority pick", compose.detailShown())
            pressBack()
            compose.waitForDetailClosed()

            compose.openDetail("Bravo", known)
            compose.tapTag(DetailTags.MOVE)
            compose.waitFor("the month grid") { compose.cellShown(target) }
            compose.tapCell(target)
            waitStored("Bravo on the target day", b) { it?.day == dev.nacx.dayplan.day(offsetOf(target)) }
            if (compose.detailShown()) pressBack()
            compose.waitForRow("Bravo", shown = false)

            compose.openDetail("Charlie", known)
            compose.tapTag(DetailTags.DELETE)
            compose.waitForDetailClosed()
            waitStored("Charlie deleted", c) { it == null }
            compose.waitFor("the Undo snackbar") { compose.snackbarShown() }
            compose.tapUndo()
            waitStored("Charlie back", c) { it != null }
            compose.waitForRow("Charlie")
        }
    }

    // ---- AC-3 ----

    // AC-3: "Buy pant" renamed "Buy paint" with Done reads on the row at once and after a restart;
    // cleared and left, the title reverts and nothing is saved; the field takes at most 1,000
    // characters and no newline.
    @Test
    fun ac3_rename() {
        val id = add("Buy pant")
        launch {
            compose.waitForRow("Buy pant")
            compose.openDetail("Buy pant", listOf("Buy pant"))
            compose.renameTo("Buy paint")
            waitStored("the stored title", id) { it?.title == "Buy paint" }
            assertEquals("Buy paint", compose.detailTitle())

            val before = runBlocking { planner.storedState(id) }
            compose.field(DetailTags.TITLE).performTextReplacement("")
            compose.field(DetailTags.TITLE).performImeAction()
            compose.waitFor("the title reverted") { compose.detailTitle() == "Buy paint" }
            assertEquals("a cleared title saved something", before, runBlocking { planner.storedState(id) })

            compose.field(DetailTags.TITLE).performTextReplacement("x".repeat(1_200))
            assertEquals("the title field's length", 1_000, compose.detailTitle().length)
            compose.field(DetailTags.TITLE).performTextReplacement("Buy\npaint")
            assertFalse("the title field holds a newline", compose.detailTitle().contains('\n'))
            compose.field(DetailTags.TITLE).performTextReplacement("Buy paint")
            compose.field(DetailTags.TITLE).performImeAction()
            pressBack()
            if (compose.detailShown()) pressBack()
            compose.waitForDetailClosed()
            compose.waitForRow("Buy paint")
        }
        launch { compose.waitForRow("Buy paint") }
    }

    // ---- AC-4..AC-6: notes ----

    private val planNotes = "# Plan\n- [ ] call\n- [x] book\n**bold** [site](https://example.com)"

    // AC-4: notes set from another client show rendered: the heading, two checkboxes (one checked),
    // bold text and the link, never the raw Markdown; a task with no notes shows "Add notes".
    @Test
    fun ac4_notesAreRendered() {
        val id = add("Planned")
        add("Bare")
        runBlocking { planner.setNotes(id, planNotes) }
        val known = listOf("Planned", "Bare")
        launch {
            compose.waitForRow("Bare")
            compose.openDetail("Planned", known)
            compose.waitFor("the rendered notes") { compose.textIn(DetailTags.NOTES).contains("plan") }
            val notes = compose.textIn(DetailTags.NOTES)
            for (word in listOf("plan", "call", "book", "bold", "site")) assertTrue("\"$word\" isn't in the notes: $notes", notes.contains(word))
            for (markup in listOf("# plan", "**", "[ ]", "[x]", "](https")) assertFalse("the notes show \"$markup\": $notes", notes.contains(markup))
            assertTrue("no checkbox for \"call\"", compose.hasTag(DetailTags.checkbox(1)))
            assertTrue("no checkbox for \"book\"", compose.hasTag(DetailTags.checkbox(2)))
            assertEquals("call's state", androidx.compose.ui.state.ToggleableState.Off, compose.merged(DetailTags.checkbox(1)).config.getOrNull(SemanticsProperties.ToggleableState))
            assertEquals("book's state", androidx.compose.ui.state.ToggleableState.On, compose.merged(DetailTags.checkbox(2)).config.getOrNull(SemanticsProperties.ToggleableState))
            assertFalse("the notes field is open on arrival", compose.hasField(DetailTags.NOTES_FIELD))
            pressBack()
            compose.waitForDetailClosed()

            compose.openDetail("Bare", known)
            compose.waitFor("\"Add notes\"") { compose.textIn(DetailTags.NOTES).contains("add notes") }
        }
    }

    // AC-5: a tap on the notes opens the raw text; "Line one" typed is saved with no save action (the
    // API reads it while the field is open, and after a restart); leaving shows the rendered notes;
    // cleared notes take the row's notes glyph away.
    @Test
    fun ac5_notesAutosave() {
        val id = add("Meeting")
        launch {
            compose.waitForRow("Meeting")
            compose.openDetail("Meeting", listOf("Meeting"))
            compose.editNotes()
            compose.field(DetailTags.NOTES_FIELD).performTextInput("Line one")
            assertEquals("the raw text in the field", "Line one", compose.fieldText(DetailTags.NOTES_FIELD))
            waitStored("the notes saved while the field is open", id) { it?.notes == "Line one" }
            assertTrue("the field closed while saving", compose.hasField(DetailTags.NOTES_FIELD))

            pressBack() // the keyboard
            compose.waitForIdle()
            if (compose.hasField(DetailTags.NOTES_FIELD)) pressBack()
            compose.waitFor("the rendered notes after leaving the field") {
                !compose.hasField(DetailTags.NOTES_FIELD) && compose.textIn(DetailTags.NOTES).contains("line one")
            }
            assertTrue("leaving the notes field closed the detail", compose.detailShown())
        }
        launch {
            compose.waitForRow("Meeting")
            assertTrue("the row has no notes glyph", mentions(compose.facts("Meeting", listOf("Meeting")), "notes"))
            compose.openDetail("Meeting", listOf("Meeting"))
            compose.waitFor("the notes after a restart") { compose.textIn(DetailTags.NOTES).contains("line one") }
            compose.editNotes()
            compose.field(DetailTags.NOTES_FIELD).performTextReplacement("")
            waitStored("the notes cleared", id) { it?.notes == "" }
            pressBack()
            compose.waitForIdle()
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("the row's notes glyph gone") { !mentions(compose.facts("Meeting", listOf("Meeting")), "notes") }
        }
    }

    // AC-6: a tap on the "call" checkbox stores "- [x] call" and the notes stay rendered; a tap on
    // "site" sends an intent to view https://example.com outside the app; a javascript: or file: link
    // isn't tappable.
    @Test
    fun ac6_checkboxToggleAndLinks() {
        val id = add("Planned")
        runBlocking { planner.setNotes(id, "$planNotes\n[bad](javascript:alert(1)) [disk](file:///etc/hosts)") }
        val monitor: Instrumentation.ActivityMonitor = InstrumentationRegistry.getInstrumentation().addMonitor(
            // The link goes out as a browsable VIEW (design; review r1 FX-6): the filter takes that category.
            IntentFilter(Intent.ACTION_VIEW).apply {
                addDataScheme("https")
                addCategory(Intent.CATEGORY_BROWSABLE)
            },
            null,
            true,
        )
        try {
            launch {
                compose.waitForRow("Planned")
                compose.openDetail("Planned", listOf("Planned"))
                compose.waitFor("the call checkbox") { compose.hasTag(DetailTags.checkbox(1)) }
                compose.tapTag(DetailTags.checkbox(1))
                waitStored("call checked", id) { it?.notes?.startsWith("# Plan\n- [x] call\n- [x] book\n") == true }
                assertFalse("the checkbox tap opened the raw text", compose.hasField(DetailTags.NOTES_FIELD))

                val links = compose.onAllNodes(inDetailTag(DetailTags.NOTES), useUnmergedTree = true).fetchSemanticsNodes()
                    .flatMap { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty() }
                    .flatMap { t -> t.getLinkAnnotations(0, t.length).mapNotNull { (it.item as? LinkAnnotation.Url)?.url } }
                assertEquals("the tappable links", listOf("https://example.com"), links)
                val site = compose.onAllNodes(inDetailTag(DetailTags.NOTES) and SemanticsMatcher("text with the site link") { n ->
                    n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { it.text.contains("site") }
                }, useUnmergedTree = true).fetchSemanticsNodes().first()
                val word = site.config.getOrNull(SemanticsProperties.Text)!!.first { it.text.contains("site") }
                val layout = compose.layoutOf("site")
                val box = layout.getBoundingBox(word.text.indexOf("site") + 1)
                compose.onNode(SemanticsMatcher("the site link") { it.id == site.id }, useUnmergedTree = true)
                    .performTouchInput { click(Offset(box.center.x, box.center.y)) }
                compose.waitFor("the view intent for https://example.com") { monitor.hits > 0 }
            }
        } finally {
            InstrumentationRegistry.getInstrumentation().removeMonitor(monitor)
        }
    }

    // ---- AC-7..AC-9: subtasks ----

    // AC-7: "Add subtask" A, Enter, B, Enter adds A then B in order, keeps the line open, and the
    // list shows P with 0/2; A renamed A1 reads A1; a completed P offers no "Add subtask".
    @Test
    fun ac7_subtasksAddAndRename() {
        val p = add("P")
        val done = add("Done parent")
        runBlocking { planner.complete(done) }
        val known = listOf("P", "A", "B", "A1", "Done parent")
        launch {
            compose.waitForRow("P")
            compose.openDetail("P", known)
            compose.addSubtask("A")
            compose.addSubtask("B")
            compose.waitFor("A and B stored under P in order") {
                runBlocking { planner.everything() }.filter { it.parentId == p }.sortedBy { it.rank }.map { it.title } == listOf("A", "B")
            }
            assertTrue("the Add subtask line closed after Enter", compose.hasField(DetailTags.ADD_SUBTASK))
            assertTrue("the line still holds text", compose.fieldText(DetailTags.ADD_SUBTASK).isEmpty())

            val a = runBlocking { planner.idOf("A") }
            compose.tapTag(DetailTags.subtaskRename(a))
            compose.waitFor("A's rename field") { compose.hasField(DetailTags.subtask(a)) }
            compose.field(DetailTags.subtask(a)).performTextReplacement("A1")
            compose.field(DetailTags.subtask(a)).performImeAction()
            waitStored("A renamed A1", a) { it?.title == "A1" }

            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("P's 0/2") { compose.facts("P", known).contains("0/2") || compose.facts("P", known).contains("0 of 2") }

            compose.tapDone()
            compose.waitForRow("Done parent")
            compose.openDetail("Done parent", known)
            compose.waitFor("the Subtasks card") { compose.hasTag(DetailTags.SUBTASKS) }
            assertFalse("a completed parent offers Add subtask", compose.hasTag(DetailTags.ADD_SUBTASK))
        }
    }

    // AC-8: in P's detail with A, B, C: A's check tapped twice is Done (P reads 1/3); C dragged above
    // B reads A, C, B in the detail and the list; B swiped left is deleted and Undo restores it in
    // place; a drag outside the subtasks keeps P's subtasks.
    @Test
    fun ac8_subtasksCompleteReorderDelete() {
        val p = add("P")
        val ids = linkedMapOf("A" to sub(p, "A"), "B" to sub(p, "B"), "C" to sub(p, "C"))
        val known = listOf("P", "A", "B", "C")
        launch {
            compose.waitForRow("C")
            // Completed tasks shown (AC-8 as amended at build: the detail, like the list, follows the
            // list's "show completed" choice), so A stays listed once done.
            compose.tapDone()
            compose.openDetail("P", known)
            compose.waitFor("the subtasks") { ids.values.all { compose.hasTag(DetailTags.subtask(it)) } }

            compose.tapTag(DetailTags.subtaskCheck(ids.getValue("A")))
            waitStored("A in progress", ids.getValue("A")) { it?.phase == Phase.PHASE_DOING }
            compose.tapTag(DetailTags.subtaskCheck(ids.getValue("A")))
            waitStored("A done", ids.getValue("A")) { it?.phase == Phase.PHASE_DONE }

            val bBox = compose.onNodeWithTagUnmerged(DetailTags.subtask(ids.getValue("B"))).fetchSemanticsNode().boundsInRoot
            val cBox = compose.onNodeWithTagUnmerged(DetailTags.subtask(ids.getValue("C"))).fetchSemanticsNode().boundsInRoot
            compose.drag(Offset(cBox.center.x, cBox.center.y), Offset(bBox.center.x, bBox.top + bBox.height * 0.15f))
            compose.waitFor("A, C, B in the detail") { compose.subtaskOrder(ids) == listOf("A", "C", "B") }
            compose.waitFor("A, C, B stored") {
                runBlocking { planner.everything() }.filter { it.parentId == p }.sortedBy { it.rank }.map { it.title } == listOf("A", "C", "B")
            }

            compose.onNodeWithTagUnmerged(DetailTags.subtask(ids.getValue("B"))).performTouchInput { swipeLeft() }
            waitStored("B deleted", ids.getValue("B")) { it == null }
            compose.waitFor("the Undo snackbar") { compose.snackbarShown() }
            compose.tapUndo()
            compose.waitFor("B back in place") { compose.subtaskOrder(ids) == listOf("A", "C", "B") }

            val aBox = compose.onNodeWithTagUnmerged(DetailTags.subtask(ids.getValue("A"))).fetchSemanticsNode().boundsInRoot
            compose.drag(Offset(aBox.center.x, aBox.center.y), Offset(aBox.center.x, compose.onNodeWithTagUnmerged(DetailTags.DELETE).fetchSemanticsNode().boundsInRoot.center.y))
            compose.waitForIdle()
            Thread.sleep(500)
            assertEquals("a drag outside the subtasks took A out of P", p, stored(ids.getValue("A"))?.parentId)

            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("P's 1/3 in the list") { compose.facts("P", known).let { it.contains("1/3") || it.contains("1 of 3") } }
            compose.waitFor("A, C, B in the list") { compose.topOf("A") < compose.topOf("C") && compose.topOf("C") < compose.topOf("B") }
        }
    }

    // AC-9: a subtask's detail, opened from the list or from its parent's detail, has no Subtasks and
    // no Repeat section.
    @Test
    fun ac9_subtaskDetail() {
        val p = add("P")
        val a = sub(p, "A")
        val known = listOf("P", "A")
        launch {
            compose.waitForRow("A")
            compose.openDetail("A", known)
            compose.waitFor("A's Reminder card") { compose.hasTag(DetailTags.REMINDER) }
            assertFalse("a subtask's detail has a Subtasks section", compose.hasTag(DetailTags.SUBTASKS))
            assertFalse("a subtask's detail has a Repeat section", compose.hasTag(DetailTags.REPEAT))
            pressBack()
            compose.waitForDetailClosed()

            compose.openDetail("P", known)
            compose.tapTag(DetailTags.subtask(a))
            compose.waitForDetail("A")
            assertFalse("a subtask's detail has a Subtasks section", compose.hasTag(DetailTags.SUBTASKS))
            assertFalse("a subtask's detail has a Repeat section", compose.hasTag(DetailTags.REPEAT))
        }
    }

    // ---- AC-10..AC-13: links ----

    // AC-10: T blocked by unfinished U (two days on), blocking V, depending on completed W and needed
    // by X shows the four groups in order with U's day; a task with no links shows no group and
    // offers "Add link".
    @Test
    fun ac10_linksAreListedInTheirGroups() {
        val uDay = today.plusDays(2)
        val t = add("T")
        val u = add("U", uDay)
        val v = add("V")
        val w = add("W")
        val x = add("X")
        add("Lone")
        runBlocking {
            planner.link(t, u)
            planner.link(v, t)
            planner.link(t, w, LinkKind.LINK_KIND_DEPENDS_ON)
            planner.link(x, t, LinkKind.LINK_KIND_DEPENDS_ON)
            planner.complete(w)
        }
        val known = listOf("T", "V", "W", "X", "Lone")
        launch {
            compose.waitForRow("Lone")
            compose.openDetail("T", known)
            compose.waitFor("the four links") { listOf(u, v, w, x).all { compose.hasTag(DetailTags.link(it)) } }
            val links = compose.textIn(DetailTags.LINKS)
            val order = listOf("blocked by", "blocks", "depends on", "needed by").map { links.indexOf(it) }
            assertTrue("the groups' order in \"$links\"", order.all { it >= 0 } && order == order.sorted())
            assertTrue("U's link doesn't name its day", namesDay(compose.textIn(DetailTags.link(u)), uDay))
            assertFalse("V's link names a day (it's the shown day)", namesDay(compose.textIn(DetailTags.link(v)), today))
            pressBack()
            compose.waitForDetailClosed()

            compose.openDetail("Lone", known)
            compose.waitFor("Add link") { compose.hasTag(DetailTags.ADD_LINK) }
            assertFalse("a task with no links shows a group", Regex("blocked by|blocks|depends on|needed by").containsMatchIn(compose.textIn(DetailTags.LINKS).replace("add link", "")))
        }
    }

    // AC-11: with T and U today and Y in three days: the picker's empty query lists today's tasks
    // but not T; Y searched and picked (Blocked by) blocks T, the picker stays open and T's row shows
    // the blocked glyph; U picked with Depends on links it; Y picked again unlinks it; an unlink
    // control removes a link at once and for good.
    @Test
    fun ac11_addAndRemoveLinks() {
        val t = add("T")
        val u = add("U")
        val y = add("Yankee", today.plusDays(3))
        val known = listOf("T", "U")
        launch {
            compose.waitForRow("U")
            compose.openDetail("T", known)
            compose.tapTag(DetailTags.ADD_LINK)
            compose.waitFor("U listed for the empty query") { compose.hasTag(DetailTags.candidate(u)) }
            assertFalse("T lists itself", compose.hasTag(DetailTags.candidate(t)))

            compose.field(DetailTags.LINK_SEARCH).performTextInput("Yankee")
            compose.waitFor("Yankee found") { compose.hasTag(DetailTags.candidate(y)) }
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.tapTag(DetailTags.candidate(y))
            waitStored("T blocked by Yankee", t) { task -> task?.linksList?.any { it.taskId == y && it.role == LinkRole.LINK_ROLE_BLOCKED_BY } == true }
            assertTrue("the picker closed after a pick", compose.hasField(DetailTags.LINK_SEARCH))

            compose.field(DetailTags.LINK_SEARCH).performTextReplacement("")
            compose.waitFor("U listed again") { compose.hasTag(DetailTags.candidate(u)) }
            compose.tapTag(DetailTags.LINK_KIND_DEPENDS)
            compose.tapTag(DetailTags.candidate(u))
            waitStored("T depends on U", t) { task -> task?.linksList?.any { it.taskId == u && it.role == LinkRole.LINK_ROLE_DEPENDS_ON } == true }

            compose.field(DetailTags.LINK_SEARCH).performTextReplacement("Yankee")
            compose.waitFor("Yankee found again") { compose.hasTag(DetailTags.candidate(y)) }
            // Picking it again with its own kind unlinks it (spec; with the other kind it would replace it).
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.tapTag(DetailTags.candidate(y))
            waitStored("the link to Yankee removed", t) { task -> task?.linksList?.none { it.taskId == y } == true }

            pressBack() // the keyboard or the picker
            compose.waitForIdle()
            if (compose.hasField(DetailTags.LINK_SEARCH)) pressBack()
            compose.waitFor("U's unlink control") { compose.hasTag(DetailTags.unlink(u)) }
            compose.tapTag(DetailTags.unlink(u))
            compose.waitFor("U's link gone at once") { !compose.hasTag(DetailTags.link(u)) }
            waitStored("no links stored", t) { it?.linksCount == 0 }
        }
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", known)
            compose.waitFor("the Links card") { compose.hasTag(DetailTags.LINKS) }
            assertFalse("U's link came back after a restart", compose.hasTag(DetailTags.link(u)))
        }
    }

    // AC-11: T's row shows the blocked glyph once T is blocked by an unfinished task from its detail.
    @Test
    fun ac11_theRowShowsTheBlockedGlyph() {
        val t = add("T")
        val u = add("U")
        val known = listOf("T", "U")
        launch {
            compose.waitForRow("U")
            compose.openDetail("T", known)
            compose.tapTag(DetailTags.ADD_LINK)
            compose.waitFor("U listed") { compose.hasTag(DetailTags.candidate(u)) }
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.tapTag(DetailTags.candidate(u))
            waitStored("T blocked by U", t) { it?.linksCount == 1 }
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("T's blocked glyph") { mentions(compose.facts("T", known), "blocked") }
        }
    }

    // AC-12: with A blocked by B and B blocked by C, C's picker searching "A" (Blocked by) lists A
    // disabled with "would create a loop", and picking it does nothing.
    @Test
    fun ac12_cyclesAreRefusedInThePicker() {
        val a = add("Alpha")
        val b = add("Bravo")
        val c = add("Charlie")
        runBlocking {
            planner.link(a, b)
            planner.link(b, c)
        }
        val known = listOf("Alpha", "Bravo", "Charlie")
        launch {
            compose.waitForRow("Charlie")
            compose.openDetail("Charlie", known)
            compose.tapTag(DetailTags.ADD_LINK)
            compose.waitFor("the search field") { compose.hasField(DetailTags.LINK_SEARCH) }
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.field(DetailTags.LINK_SEARCH).performTextInput("Alpha")
            compose.waitFor("Alpha listed") { compose.hasTag(DetailTags.candidate(a)) }
            assertFalse("Alpha is enabled", compose.enabled(DetailTags.candidate(a)))
            assertTrue("no \"would create a loop\": ${compose.textIn(DetailTags.candidate(a))}", compose.textIn(DetailTags.candidate(a)).contains("would create a loop"))

            val before = runBlocking { planner.storedState(c) }
            runCatching { compose.onNodeWithTagUnmerged(DetailTags.candidate(a)).performTouchInput { click() } }
            compose.waitForIdle()
            Thread.sleep(500)
            assertEquals("picking a cycle candidate changed Charlie", before, runBlocking { planner.storedState(c) })
        }
    }

    // AC-13: T blocked by U and U blocked by V: tapping U in T's detail shows U's, V there shows V's;
    // Back shows U, Back shows T, Back closes the detail.
    @Test
    fun ac13_followingLinks() {
        val t = add("T")
        val u = add("U", today.plusDays(1))
        val v = add("V", today.plusDays(2))
        runBlocking {
            planner.link(t, u)
            planner.link(u, v)
        }
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.waitFor("U's link") { compose.hasTag(DetailTags.link(u)) }
            compose.tapTag(DetailTags.link(u))
            compose.waitForDetail("U")
            compose.waitFor("V's link") { compose.hasTag(DetailTags.link(v)) }
            compose.tapTag(DetailTags.link(v))
            compose.waitForDetail("V")

            pressBack()
            compose.waitForDetail("U")
            pressBack()
            compose.waitForDetail("T")
            pressBack()
            compose.waitForDetailClosed()
            compose.waitForRow("T")
        }
    }

    // ---- AC-14 ----

    // AC-14: Daily reads "↻" with the cadence in the detail and on the row; Every N days with 3 and
    // Weekly on Mon and Thu read their cadences; Stop repeating reads "Doesn't repeat" and the row
    // has none; 0 or 366 days, 53 weeks and no weekday can't be set; a completed repeating task reads
    // its cadence, read-only.
    @Test
    fun ac14_repeatSetChangeStop() {
        val id = add("Water plants")
        val done = add("Done repeating")
        runBlocking {
            planner.setRecurrence(done, Recurrence.newBuilder().setEveryNDays(Recurrence.EveryNDays.newBuilder().setN(3)).build())
            planner.complete(done)
        }
        val known = listOf("Water plants", "Done repeating")
        launch {
            compose.waitForRow("Water plants")
            compose.openDetail("Water plants", known)
            compose.waitFor("\"Doesn't repeat\"") { compose.textIn(DetailTags.REPEAT).contains("doesn't repeat") }

            compose.unfold(DetailTags.REPEAT, DetailTags.repeatKind("DAILY"))
            compose.tapTag(DetailTags.repeatKind("DAILY"))
            waitStored("daily", id) { it?.seriesId?.isNotEmpty() == true }
            compose.waitFor("the daily cadence in the detail") { compose.textIn(DetailTags.REPEAT).contains("daily") }

            compose.unfold(DetailTags.REPEAT, DetailTags.repeatKind("DAYS"))
            compose.tapTag(DetailTags.repeatKind("DAYS"))
            compose.waitFor("the N field") { compose.hasField(DetailTags.REPEAT_N) }
            for (bad in listOf("0", "366")) {
                compose.field(DetailTags.REPEAT_N).performTextReplacement(bad)
                compose.waitForIdle()
                val shown = compose.fieldText(DetailTags.REPEAT_N)
                assertTrue("every $bad days can be set (field \"$shown\")", shown != bad || !compose.enabled(DetailTags.REPEAT_SET))
            }
            compose.field(DetailTags.REPEAT_N).performTextReplacement("3")
            compose.tapTag(DetailTags.REPEAT_SET)
            compose.waitFor("every 3 days in the detail") { compose.textIn(DetailTags.REPEAT).contains("3") }

            compose.unfold(DetailTags.REPEAT, DetailTags.repeatKind("WEEKS"))
            compose.tapTag(DetailTags.repeatKind("WEEKS"))
            compose.waitFor("the N field") { compose.hasField(DetailTags.REPEAT_N) }
            compose.field(DetailTags.REPEAT_N).performTextReplacement("53")
            compose.waitForIdle()
            assertTrue("every 53 weeks can be set", compose.fieldText(DetailTags.REPEAT_N) != "53" || !compose.enabled(DetailTags.REPEAT_SET))

            compose.tapTag(DetailTags.repeatKind("WEEKLY"))
            compose.waitFor("the weekday toggles") { compose.hasTag(DetailTags.weekday(1)) }
            for (d in 1..7) {
                if (compose.merged(DetailTags.weekday(d)).config.getOrNull(SemanticsProperties.ToggleableState) == androidx.compose.ui.state.ToggleableState.On) compose.tapTag(DetailTags.weekday(d))
            }
            compose.waitForIdle()
            assertFalse("weekly on no day can be set", compose.enabled(DetailTags.REPEAT_SET))
            compose.tapTag(DetailTags.weekday(1))
            compose.tapTag(DetailTags.weekday(4))
            compose.tapTag(DetailTags.REPEAT_SET)
            compose.waitFor("Mon Thu in the detail") { compose.textIn(DetailTags.REPEAT).let { it.contains("mon") && it.contains("thu") } }
            val series = runBlocking { planner.watchDayFirst() }.seriesList
            assertTrue(
                "the stored cadence isn't weekly on Mon and Thu: $series",
                series.any { it.recurrence.weekly.daysList.toSet() == setOf(ProtoDayOfWeek.MONDAY, ProtoDayOfWeek.THURSDAY) },
            )

            compose.unfold(DetailTags.REPEAT, DetailTags.REPEAT_STOP)
            compose.tapTag(DetailTags.REPEAT_STOP)
            compose.waitFor("\"Doesn't repeat\" after Stop") { compose.textIn(DetailTags.REPEAT).contains("doesn't repeat") }
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("no cadence on the row") { !compose.facts("Water plants", known).contains(REPEAT_GLYPH) }

            compose.tapDone()
            compose.waitForRow("Done repeating")
            compose.openDetail("Done repeating", known)
            compose.waitFor("the completed task's cadence") { compose.textIn(DetailTags.REPEAT).contains("3") }
            runCatching { compose.tapTag(DetailTags.REPEAT) }
            compose.waitForIdle()
            assertFalse("a completed task's Repeat unfolds its editor", compose.hasTag(DetailTags.repeatKind("DAILY")) || compose.hasTag(DetailTags.REPEAT_STOP))
        }
    }

    // ---- AC-19..AC-22 ----

    // AC-19: with T's detail open, another client's rename, new subtask and reminder show with no user
    // action.
    @Test
    fun ac19_liveUpdatesWhileOpen() {
        // Another client's reminder makes the app ask for notifications: granted first, as every test that sets one.
        grantNotifications()
        val id = add("Water plants")
        val at = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(26, ChronoUnit.HOURS)
        launch {
            compose.waitForRow("Water plants")
            compose.openDetail("Water plants", listOf("Water plants"))
            runBlocking {
                planner.rename(id, "Water the plants")
                planner.addSub(id, "Balcony")
                planner.setReminder(id, at)
            }
            compose.waitForDetail("Water the plants")
            compose.waitFor("the new subtask") { compose.textIn(DetailTags.SUBTASKS).contains("balcony") }
            compose.waitFor("the reminder") { !compose.textIn(DetailTags.REMINDER).contains("no reminder") }
        }
    }

    // AC-19: with the caret in T's notes and unsaved typing, another client's notes change doesn't
    // replace the field's text, and the next keystroke saves the user's text (last write wins).
    @Test
    fun ac19_theFocusedNotesFieldKeepsTheUsersText() {
        val id = add("Meeting")
        launch {
            compose.waitForRow("Meeting")
            compose.openDetail("Meeting", listOf("Meeting"))
            compose.editNotes()
            compose.field(DetailTags.NOTES_FIELD).performTextInput("Mine")
            runBlocking {
                planner.updateTask(
                    UpdateTaskRequest.newBuilder().setClientId(OTHER)
                        .setTask(Task.newBuilder().setId(id).setNotes("Theirs"))
                        .setUpdateMask(FieldMask.newBuilder().addPaths("notes")).build(),
                ).getOrThrow()
            }
            Thread.sleep(800)
            compose.waitForIdle()
            assertEquals("the field's text after another client's change", "Mine", compose.fieldText(DetailTags.NOTES_FIELD))
            compose.field(DetailTags.NOTES_FIELD).performTextInput("!")
            waitStored("the user's text saved last", id) { it?.notes == "Mine!" }
        }
    }

    // AC-20: T deleted by another client while its detail is open closes it with "This task was
    // deleted"; T completed elsewhere keeps it open, with Repeat and Reminder read-only.
    @Test
    fun ac20_taskDeletedOrCompletedElsewhere() {
        // A reminder makes the app ask for notifications: granted first, as every test that sets one.
        grantNotifications()
        val gone = add("Gone")
        val done = add("Finished")
        runBlocking {
            planner.setRecurrence(done)
            planner.setReminder(done, Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(3, ChronoUnit.HOURS))
        }
        val known = listOf("Gone", "Finished")
        launch {
            compose.waitForRow("Finished")
            compose.openDetail("Gone", known)
            runBlocking { planner.delete(gone) }
            compose.waitForDetailClosed()
            compose.waitFor("the deleted notice") { compose.snackbarText()?.contains("this task was deleted") == true }

            compose.openDetail("Finished", known)
            runBlocking { planner.complete(done) }
            compose.waitFor("the completed task's status") { mentions(compose.textIn(DetailTags.STATUS_CHIP), "done") }
            assertTrue("the detail closed on a completion", compose.detailShown())
            runCatching { compose.tapTag(DetailTags.REPEAT) }
            runCatching { compose.tapTag(DetailTags.REMINDER) }
            compose.waitForIdle()
            assertFalse("Repeat is editable", compose.hasTag(DetailTags.repeatKind("DAILY")) || compose.hasTag(DetailTags.REPEAT_STOP))
            assertFalse("Reminder is editable", listOf("HOUR", "LATER", "TOMORROW", "WEEK").any { compose.hasTag(DetailTags.preset(it)) } || compose.hasTag(DetailTags.REMINDER_REMOVE))
        }
    }

    // AC-21: a link the core refuses (a cycle another client made meanwhile) leaves the detail at the
    // core's state with "Couldn't save: <reason>".
    @Test
    fun ac21_aRefusedLinkShowsTheCoresStateAndANotice() {
        val t = add("T")
        val u = add("U")
        val v = add("V")
        val known = listOf("T", "U", "V")
        launch {
            compose.waitForRow("V")
            compose.openDetail("T", known)
            compose.tapTag(DetailTags.ADD_LINK)
            compose.waitFor("U listed") { compose.hasTag(DetailTags.candidate(u)) }
            runBlocking {
                planner.link(u, v) // meanwhile, elsewhere: U ← V ← T
                planner.link(v, t)
            }
            compose.tapTag(DetailTags.LINK_KIND_BLOCKED)
            compose.tapTag(DetailTags.candidate(u))
            compose.waitFor("\"Couldn't save\"") { compose.snackbarText()?.contains("couldn't save") == true }
            compose.waitFor("no link to U in the detail") { !compose.hasTag(DetailTags.link(u)) }
            assertTrue("T was linked to U", stored(t)!!.linksList.none { it.taskId == u })
        }
    }

    // AC-22: T's detail stays open when the app goes to the background and comes back.
    @Test
    fun ac22_theDetailSurvivesTheBackground() {
        add("T")
        launch { scenario ->
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            scenario.moveToState(Lifecycle.State.CREATED)
            scenario.moveToState(Lifecycle.State.RESUMED)
            compose.waitForDetail("T")
        }
    }

    /** Asserts two floats are within [delta]. */
    private fun assertEquals(what: String, want: Float, got: Float, delta: Float) =
        org.junit.Assert.assertEquals(what, want.toDouble(), got.toDouble(), delta.toDouble())

    // ---- Review round 1 (FX-1, FX-2, FX-6) ----

    // AC-8/AC-21 (review r1 FX-1): with a detail open, the snackbar is drawn above the page: a real
    // touch on Undo's spot (not a semantics action, which ignores what covers it) restores the
    // swiped-away subtask.
    @Test
    fun r1_theSnackbarShowsAboveAnOpenDetail() {
        val p = add("P")
        val a = sub(p, "A")
        val b = sub(p, "B")
        launch {
            compose.waitForRow("B")
            compose.openDetail("P", listOf("P", "A", "B"))
            compose.waitFor("the subtasks") { compose.hasTag(DetailTags.subtask(b)) }
            compose.onNodeWithTagUnmerged(DetailTags.subtask(b)).performTouchInput { swipeLeft() }
            waitStored("B deleted", b) { it == null }
            compose.waitFor("the Undo snackbar") { compose.snackbarShown() }
            val undo = compose.onNodeWithTagUnmerged(TodayTags.UNDO).fetchSemanticsNode().boundsInRoot
            compose.onRoot().performTouchInput { click(Offset(undo.center.x, undo.center.y)) }
            waitStored("B back after a real tap on Undo (the snackbar isn't covered)", b) { it != null }
            assertTrue("the detail closed", compose.detailShown())
            assertNotNull("A was touched", stored(a))
        }
    }

    // AC-3 (review r1 FX-2): a title typed and left with Back, without Done, is saved to its own task.
    @Test
    fun r1_aTitleLeftWithoutDoneIsSaved() {
        val id = add("Buy pant")
        launch {
            compose.waitForRow("Buy pant")
            compose.openDetail("Buy pant", listOf("Buy pant"))
            compose.field(DetailTags.TITLE).performTextReplacement("Buy paint")
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            waitStored("the title saved without Done", id) { it?.title == "Buy paint" }
        }
    }

    // AC-6 (review r1 FX-6): a notes link opens as an explicit browsable VIEW intent in a new task.
    @Test
    fun r1_aNotesLinkOpensAsABrowsableIntent() {
        val id = add("Planned")
        runBlocking { planner.setNotes(id, "[site](https://example.com)") }
        val seen = java.util.concurrent.atomic.AtomicReference<Intent?>(null)
        val monitor = object : Instrumentation.ActivityMonitor() {
            override fun onStartActivity(intent: Intent): Instrumentation.ActivityResult? {
                if (intent.action == Intent.ACTION_VIEW && intent.dataString == "https://example.com") {
                    seen.set(intent)
                    return Instrumentation.ActivityResult(0, null) // don't leave the app
                }
                return null
            }
        }
        InstrumentationRegistry.getInstrumentation().addMonitor(monitor)
        try {
            launch {
                compose.waitForRow("Planned")
                compose.openDetail("Planned", listOf("Planned"))
                val site = compose.onAllNodes(inDetailTag(DetailTags.NOTES) and SemanticsMatcher("text with the site link") { n ->
                    n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { it.text.contains("site") }
                }, useUnmergedTree = true).fetchSemanticsNodes().first()
                val word = site.config.getOrNull(SemanticsProperties.Text)!!.first { it.text.contains("site") }
                val box = compose.layoutOf("site").getBoundingBox(word.text.indexOf("site") + 1)
                compose.onNode(SemanticsMatcher("the site link") { it.id == site.id }, useUnmergedTree = true)
                    .performTouchInput { click(Offset(box.center.x, box.center.y)) }
                compose.waitFor("the link's intent") { seen.get() != null }
                val intent = seen.get()!!
                assertTrue("not browsable: ${intent.categories}", intent.hasCategory(Intent.CATEGORY_BROWSABLE))
                assertTrue("not a new task", intent.flags and Intent.FLAG_ACTIVITY_NEW_TASK != 0)
            }
        } finally {
            InstrumentationRegistry.getInstrumentation().removeMonitor(monitor)
        }
    }

}

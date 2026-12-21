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

import android.os.StrictMode
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.isDialog
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performTextInput
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.day
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * Editing on the Today screen on the device (README: test/acceptance/android-editing), against the
 * app's real core (one shared database: each test starts from none). What the core stores is read
 * through the API; what the screen shows, from its semantics.
 */
@RunWith(AndroidJUnit4::class)
class EditingTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
    }

    @After
    fun forgetPrefs() = clearPrefs()

    private fun showToday(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private fun facts(title: String, known: Collection<String>) = compose.facts(title, known)

    /** Waits until the stored task [id] satisfies [ok]. */
    private fun waitStored(what: String, id: String, ok: (dev.nacx.dayplan.proto.dayplan.v1.Task?) -> Boolean) =
        compose.waitFor(what) { runBlocking { ok(planner.stored(id)) } }

    // AC-1: "  Buy milk " typed in the entry bar and Enter add a top-level task "Buy milk" at the
    // end of today's tasks planned for today (after the carried-over one and today's), shown at
    // once above the bar; the core stores it for today with no priority and no parent; the field
    // is empty and keeps the focus.
    @Test
    fun ac1_addFromTheEntryBar() {
        runBlocking {
            planner.add("Carried", day(-1))
            planner.add("Alpha")
            planner.add("Bravo")
        }
        showToday {
            compose.waitForRow("Bravo")
            compose.addFromEntry("  Buy milk ")
            compose.waitForRow("Buy milk")
            assertTrue("\"Buy milk\" isn't drawn after Bravo", compose.topOf("Buy milk") > compose.topOf("Bravo"))
            val bar = compose.entry().fetchSemanticsNode().boundsInRoot
            assertTrue(
                "the new row isn't visible above the bar (row bottom vs bar top)",
                compose.titleNode("Buy milk")!!.boundsInRoot.bottom <= bar.top + 1,
            )
            assertEquals("the field after the add", "", compose.entryText())
            assertTrue("the field lost the focus", compose.entryFocused())

            runBlocking {
                val stored = planner.everything().single { it.title == "Buy milk" }
                assertEquals("the stored day", day(), stored.day)
                assertEquals("the stored parent", "", stored.parentId)
                assertEquals("the stored priority", ProtoPriority.PRIORITY_UNSPECIFIED, stored.priority)
                assertEquals("today's order", listOf("Carried", "Alpha", "Bravo", "Buy milk"), planner.todayTitles())
            }
        }
    }

    // AC-2: Enter on an empty or whitespace-only entry bar adds nothing, and the field keeps its
    // contents and the focus.
    @Test
    fun ac2_aBlankTitleAddsNothing() {
        runBlocking { planner.add("Alpha") }
        showToday {
            compose.waitForRow("Alpha")
            for (blank in listOf("", "   ")) {
                compose.addFromEntry(blank)
                Thread.sleep(500)
                assertEquals("the field after Enter on \"$blank\"", blank, compose.entryText())
                assertTrue("the field lost the focus after Enter on \"$blank\"", compose.entryFocused())
                assertEquals("stored tasks after Enter on \"$blank\"", listOf("Alpha"), runBlocking { planner.everything().map { it.title } })
            }
        }
    }

    // AC-3: 1,200 characters entered (one input, as a paste) leave the first 1,000 in the field,
    // typing more changes nothing, and Enter adds a task with that 1,000-character title.
    @Test
    fun ac3_theTitleIsCappedAt1000Characters() {
        val long = (0 until 1_200).map { 'a' + it % 26 }.joinToString("")
        showToday {
            compose.waitFor("the entry bar") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
            compose.entry().performTextInput(long)
            assertEquals("the field's text", long.take(1_000), compose.entryText())
            compose.entry().performTextInput("more")
            assertEquals("the field's text after typing more", long.take(1_000), compose.entryText())
            compose.entry().performImeAction()
            compose.waitFor("the task stored") { runBlocking { planner.everything().isNotEmpty() } }
            assertEquals("the stored title", long.take(1_000), runBlocking { planner.everything().single().title })
        }
    }

    // AC-4: "a", "b" and "c" added in quick succession on an empty today show in that order, and
    // the core stores them in that order.
    @Test
    fun ac4_repeatedAddsKeepTheirOrder() {
        showToday {
            compose.waitFor("the entry bar") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
            for (t in listOf("a", "b", "c")) compose.addFromEntry(t)
            compose.waitForRow("c")
            assertTrue("a, b, c aren't drawn in order", compose.topOf("a") < compose.topOf("b") && compose.topOf("b") < compose.topOf("c"))
            compose.waitFor("three tasks stored") { runBlocking { planner.everything().size == 3 } }
            assertEquals("today's stored order", listOf("a", "b", "c"), runBlocking { planner.todayTitles() })
        }
    }

    // AC-5: with completed tasks shown, a check tap on To do, In progress, Done (completed from
    // Review), Feedback and Blocked makes them In progress, Done, Review, In progress and In progress,
    // on screen and in the core.
    @Test
    fun ac5_theCheckCyclesTheStatus() {
        val known = listOf("Todo", "Doing", "Reviewed", "Feedback", "Blocked")
        val ids = runBlocking {
            val todo = planner.add("Todo").id
            val doing = planner.add("Doing").id.also { planner.setPhase(it, Phase.PHASE_DOING) }
            val reviewed = planner.add("Reviewed").id.also { planner.setPhase(it, Phase.PHASE_WAITING_FOR_REVIEW); planner.complete(it) }
            val feedback = planner.add("Feedback").id.also { planner.setPhase(it, Phase.PHASE_WAITING_FOR_FEEDBACK) }
            val blocked = planner.add("Blocked").id.also { planner.setPhase(it, Phase.PHASE_BLOCKED) }
            listOf(todo, doing, reviewed, feedback, blocked)
        }
        val want = listOf(Phase.PHASE_DOING, Phase.PHASE_DONE, Phase.PHASE_WAITING_FOR_REVIEW, Phase.PHASE_DOING, Phase.PHASE_DOING)
        val words = listOf("in progress", "done", "review", "in progress", "in progress")
        showToday {
            compose.waitForRow("Blocked")
            compose.tapDone()
            compose.waitForRow("Reviewed")
            for (id in ids) compose.tapCheck(id)
            for (i in ids.indices) {
                compose.waitFor("\"${known[i]}\" shows ${words[i]}") { mentions(facts(known[i], known), words[i]) }
                waitStored("\"${known[i]}\" stored ${want[i]}", ids[i]) { it?.phase == want[i] }
            }
        }
    }

    // AC-6: with completed shown, two check taps on a parent with two open subtasks (To do → In
    // progress → Done) show the parent and both subtasks done, as the core stores them.
    @Test
    fun ac6_completingAParentCompletesItsSubtasks() {
        val known = listOf("Parent", "Sub one", "Sub two")
        val (p, s1, s2) = runBlocking {
            val p = planner.add("Parent").id
            Triple(p, planner.addSub(p, "Sub one").id, planner.addSub(p, "Sub two").id)
        }
        showToday {
            compose.waitForRow("Sub two")
            compose.tapDone()
            compose.tapCheck(p)
            compose.waitFor("the parent in progress") { mentions(facts("Parent", known), "in progress") }
            compose.tapCheck(p)
            for (t in known) compose.waitFor("\"$t\" shows done") { mentions(facts(t, known), "done") }
            for (id in listOf(p, s1, s2)) waitStored("task $id stored done", id) { it?.phase == Phase.PHASE_DONE }
        }
    }

    // AC-7: with completed hidden, a check tap completing In progress task T keeps T in place,
    // shown done, and T leaves the list about 2 s later.
    @Test
    fun ac7_aCompletedTaskStaysForTheGracePeriodThenLeaves() {
        val known = listOf("Tango", "Uniform")
        val t = runBlocking { planner.add("Tango").id.also { planner.setPhase(it, Phase.PHASE_DOING); planner.add("Uniform") } }
        showToday {
            compose.waitForRow("Uniform")
            val tapped = System.nanoTime()
            compose.tapCheck(t)
            compose.waitFor("Tango shown done", timeoutMs = 1_000) { mentions(facts("Tango", known), "done") }
            Thread.sleep((1_000 - (System.nanoTime() - tapped) / 1_000_000).coerceAtLeast(0))
            assertTrue("Tango left before the grace period ended", compose.shows("Tango"))
            assertTrue("Tango isn't drawn above Uniform (in place)", compose.topOf("Tango") < compose.topOf("Uniform"))
            compose.waitForRow("Tango", shown = false, timeoutMs = 5_000)
            val goneMs = (System.nanoTime() - tapped) / 1_000_000
            assertTrue("Tango left $goneMs ms after the tap, want about 2 s (1.5..3.5 s)", goneMs in 1_500..3_500)
            waitStored("Tango stored done", t) { it?.phase == Phase.PHASE_DONE }
        }
    }

    // AC-7: a second check tap within the grace period reopens T to In progress, and T stays.
    @Test
    fun ac7_aTapWithinTheGracePeriodReopensAndKeepsTheTask() {
        val known = listOf("Tango", "Uniform")
        val t = runBlocking { planner.add("Tango").id.also { planner.setPhase(it, Phase.PHASE_DOING); planner.add("Uniform") } }
        showToday {
            compose.waitForRow("Uniform")
            compose.tapCheck(t)
            compose.waitFor("Tango shown done", timeoutMs = 1_000) { mentions(facts("Tango", known), "done") }
            Thread.sleep(500)
            compose.tapCheck(t)
            compose.waitFor("Tango back in progress", timeoutMs = 1_000) { mentions(facts("Tango", known), "in progress") }
            Thread.sleep(3_000)
            assertTrue("Tango left the list", compose.shows("Tango"))
            assertTrue("Tango isn't in progress: ${facts("Tango", known)}", mentions(facts("Tango", known), "in progress"))
            waitStored("Tango stored in progress", t) { it?.phase == Phase.PHASE_DOING }
        }
    }

    // AC-8: a tap on a top-level row (outside the check and the chevron) opens its sheet: its title,
    // the seven statuses with the current one marked, None/Low/Medium/High with the current
    // priority marked, and Delete. Back, a tap outside and a swipe down each close it with nothing
    // written. A long-press opens it too.
    @Test
    fun ac8_theSheetOpensFromTheRowAndClosesWithNothingWritten() {
        val known = listOf("Report", "Other")
        val id = runBlocking {
            planner.add("Report", day(), ProtoPriority.PRIORITY_MEDIUM).id.also {
                planner.setPhase(it, Phase.PHASE_WAITING_FOR_FEEDBACK)
                planner.add("Other")
            }
        }
        val before = runBlocking { planner.storedState(id) }
        showToday {
            compose.waitForRow("Other")
            compose.openSheet("Report", known)
            assertTrue("the sheet doesn't show the title", compose.sheetShowsText("Report"))
            for (s in Status.entries) assertTrue("the sheet lacks status $s", compose.hasTag(TodayTags.sheetStatus(s)))
            for (p in Priority.entries) assertTrue("the sheet lacks priority $p", compose.hasTag(TodayTags.sheetPriority(p)))
            assertTrue("the sheet lacks Delete", compose.hasTag(TodayTags.SHEET_DELETE))
            assertEquals("the statuses marked", listOf(Status.FEEDBACK), compose.selectedStatuses())
            assertEquals("the priorities marked", listOf(Priority.MEDIUM), compose.selectedPriorities())

            val closers = linkedMapOf<String, () -> Unit>(
                "back" to { pressBack() },
                "a tap outside" to { tapOutsideSheet() },
                "a swipe down" to { compose.swipeSheetDown() },
            )
            for ((how, close) in closers) {
                if (!compose.sheetShown()) compose.openSheet("Report", known)
                close()
                compose.waitForSheetClosed()
                assertEquals("the stored task after closing the sheet with $how", before, runBlocking { planner.storedState(id) })
            }

            compose.openSheet("Report", known, longPress = true)
            assertTrue("the long-pressed sheet doesn't show the title", compose.sheetShowsText("Report"))
            pressBack()
            compose.waitForSheetClosed()
        }
    }

    // AC-8: the sheet opens on a subtask too: its title, the seven statuses with its current one
    // marked, and Delete. (The priority group is the design's call for subtasks: see README.)
    @Test
    fun ac8_theSheetOpensOnASubtask() {
        val known = listOf("Parent", "Child")
        runBlocking { planner.addSub(planner.add("Parent").id, "Child").id.also { planner.setPhase(it, Phase.PHASE_DOING) } }
        showToday {
            compose.waitForRow("Child")
            compose.openSheet("Child", known)
            assertTrue("the sheet doesn't show the subtask's title", compose.sheetShowsText("Child"))
            for (s in Status.entries) assertTrue("the sheet lacks status $s", compose.hasTag(TodayTags.sheetStatus(s)))
            assertTrue("the sheet lacks Delete", compose.hasTag(TodayTags.SHEET_DELETE))
            // Settled at build: a subtask's sheet offers the priority too.
            for (p in Priority.entries) assertTrue("the sheet lacks priority $p", compose.hasTag(TodayTags.sheetPriority(p)))
            assertEquals("the statuses marked", listOf(Status.DOING), compose.selectedStatuses())
            pressBack()
            compose.waitForSheetClosed()
        }
    }

    // AC-9: picking In progress in a To do task's sheet closes it, and the task shows and is
    // stored In progress; Done and To do work the same way.
    @Test
    fun ac9_aStatusFromTheSheet() {
        val known = listOf("Task", "Other")
        val id = runBlocking { planner.add("Task").id.also { planner.add("Other") } }
        showToday {
            compose.waitForRow("Other")
            compose.tapDone() // completed shown: the row stays once done
            for ((status, phase, word) in listOf(
                Triple(Status.DOING, Phase.PHASE_DOING, "in progress"),
                Triple(Status.DONE, Phase.PHASE_DONE, "done"),
                Triple(Status.TODO, Phase.PHASE_TODO, "to do"),
            )) {
                compose.openSheet("Task", known)
                compose.pickStatus(status)
                compose.waitForSheetClosed()
                compose.waitFor("the row shows $word") { mentions(facts("Task", known), word) }
                waitStored("stored $phase", id) { it?.phase == phase }
            }
        }
    }

    // AC-10: Blocked with "waiting on Ana" confirmed stores Blocked with that note and the row shows
    // the Blocked tag and the note; Review with the note left empty stores Review with no note;
    // Feedback then a dismissed sheet changes nothing; an existing note shows pre-filled.
    @Test
    fun ac10_waitingStatusesAndBlockedTakeAnOptionalNote() {
        val known = listOf("Bravo", "Romeo", "Foxtrot", "Whiskey")
        val (b, r, f, w) = runBlocking {
            listOf(
                planner.add("Bravo").id,
                planner.add("Romeo").id,
                planner.add("Foxtrot").id,
                planner.add("Whiskey").id.also { planner.setPhase(it, Phase.PHASE_BLOCKED, "vendor reply") },
            )
        }
        showToday {
            compose.waitForRow("Whiskey")

            compose.openSheet("Bravo", known)
            compose.pickStatus(Status.BLOCKED)
            compose.waitFor("the Blocked note prompt") { compose.screenText().contains("What is it blocked on?") }
            compose.confirmNote("waiting on Ana")
            compose.waitForSheetClosed()
            waitStored("Bravo stored Blocked with the note", b) { it?.phase == Phase.PHASE_BLOCKED && it.statusNote == "waiting on Ana" }
            compose.waitFor("Bravo shows the Blocked tag and the note") {
                compose.rowTexts("Bravo", known).contains("Blocked") && facts("Bravo", known).contains("waiting on ana")
            }

            compose.openSheet("Romeo", known)
            compose.pickStatus(Status.REVIEW)
            compose.confirmNote("")
            compose.waitForSheetClosed()
            waitStored("Romeo stored Review with no note", r) { it?.phase == Phase.PHASE_WAITING_FOR_REVIEW && it.statusNote.isEmpty() }

            val foxtrot = runBlocking { planner.storedState(f) }
            compose.openSheet("Foxtrot", known)
            compose.pickStatus(Status.FEEDBACK)
            compose.waitFor("the note field") { compose.hasTag(TodayTags.NOTE_FIELD) }
            compose.backOutOfSheet()
            compose.waitForSheetClosed()
            Thread.sleep(500)
            assertEquals("Foxtrot after a dismissed Feedback", foxtrot, runBlocking { planner.storedState(f) })

            compose.openSheet("Whiskey", known)
            compose.pickStatus(Status.FOLLOW_UP)
            compose.waitFor("the note field") { compose.hasTag(TodayTags.NOTE_FIELD) }
            assertEquals("Whiskey's note pre-filled", "vendor reply", compose.noteText())
            compose.backOutOfSheet()
            compose.waitForSheetClosed()
            assertEquals("Whiskey's stored status", Phase.PHASE_BLOCKED, runBlocking { planner.stored(w)?.phase })
        }
    }

    // AC-11: picking High in a task's sheet closes it, and the row shows the high priority dot, as
    // the core stores it; picking None clears it.
    @Test
    fun ac11_setThePriority() {
        val known = listOf("Task", "Other")
        val id = runBlocking { planner.add("Task").id.also { planner.add("Other") } }
        showToday {
            compose.waitForRow("Other")
            compose.openSheet("Task", known)
            compose.pickPriority(Priority.HIGH)
            compose.waitForSheetClosed()
            compose.waitFor("the row shows high priority") { mentions(facts("Task", known), "high") }
            waitStored("stored High", id) { it?.priority == ProtoPriority.PRIORITY_HIGH }

            compose.openSheet("Task", known)
            compose.pickPriority(Priority.NONE)
            compose.waitForSheetClosed()
            compose.waitFor("the row shows no priority") { facts("Task", known).let { f -> !mentions(f, "high") && (f.contains("no priority") || mentions(f, "none")) } }
            waitStored("stored no priority", id) { it?.priority == ProtoPriority.PRIORITY_UNSPECIFIED }
        }
    }

    // AC-12: after the phone completed Q, Delete in parent P's sheet removes P and its two subtasks
    // at once (and in the core) and shows "Deleted "P" and 2 subtasks" with Undo; Undo brings P and
    // both subtasks back in their place with their state, and Q stays completed.
    @Test
    fun ac12_deleteAndUndoRestoresExactlyThatTask() {
        val known = listOf("Quebec", "Papa", "Sub one", "Sub two", "Xray")
        val (q, p, s1, s2) = runBlocking {
            val q = planner.add("Quebec").id.also { planner.setPhase(it, Phase.PHASE_DOING) }
            val p = planner.add("Papa").id
            val s1 = planner.addSub(p, "Sub one").id
            val s2 = planner.addSub(p, "Sub two").id.also { planner.setPhase(it, Phase.PHASE_DOING) }
            planner.add("Xray")
            listOf(q, p, s1, s2)
        }
        showToday {
            compose.waitForRow("Xray")
            compose.tapDone()
            compose.tapCheck(q)
            waitStored("Quebec completed by the phone", q) { it?.phase == Phase.PHASE_DONE }
            val before = runBlocking { listOf(p, s1, s2).map { planner.storedState(it) } }
            val order = runBlocking { planner.todayTitles() }

            compose.openSheet("Papa", known)
            compose.pickDelete()
            compose.waitForSheetClosed()
            for (t in listOf("Papa", "Sub one", "Sub two")) compose.waitForRow(t, shown = false)
            for (id in listOf(p, s1, s2)) waitStored("task $id deleted", id) { it == null }
            compose.waitFor("the delete snackbar") { compose.snackbarText()?.contains("deleted \"papa\" and 2 subtasks") == true }
            assertTrue("the snackbar has no Undo", compose.hasTag(TodayTags.UNDO))

            compose.tapUndo()
            for (t in listOf("Papa", "Sub one", "Sub two")) compose.waitForRow(t)
            compose.waitFor("Papa and its subtasks back in the core") { runBlocking { planner.stored(p) != null } }
            assertEquals("Papa and its subtasks as before", before, runBlocking { listOf(p, s1, s2).map { planner.storedState(it) } })
            assertEquals("today's order", order, runBlocking { planner.todayTitles() })
            assertEquals("Quebec after the undo", Phase.PHASE_DONE, runBlocking { planner.stored(q)?.phase })
            assertTrue("Sub two isn't in progress on screen", mentions(facts("Sub two", known), "in progress"))
        }
    }

    // AC-14: the delete snackbar disappears after 8 s.
    @Test
    fun ac14_theDeleteSnackbarEndsAfter8Seconds() {
        val known = listOf("Tango", "Xray")
        runBlocking { planner.add("Tango"); planner.add("Xray") }
        showToday {
            compose.waitForRow("Xray")
            compose.openSheet("Tango", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("the snackbar") { compose.snackbarShown() }
            val shownAt = System.nanoTime()
            Thread.sleep(6_000)
            assertTrue("the snackbar left before 8 s", compose.snackbarShown())
            compose.waitFor("the snackbar gone", timeoutMs = 6_000) { !compose.snackbarShown() }
            val ms = (System.nanoTime() - shownAt) / 1_000_000
            assertTrue("the snackbar left after $ms ms, want about 8 s", ms in 7_000..11_000)
        }
    }

    // AC-14: the delete snackbar disappears at once when another edit is made on the phone (a check
    // tap), and when the app leaves the foreground; nothing then offers Undo.
    @Test
    fun ac14_theDeleteSnackbarEndsOnAnotherEditOrTheBackground() {
        val known = listOf("Tango", "Uniform", "Xray")
        val x = runBlocking { planner.add("Tango"); planner.add("Uniform"); planner.add("Xray").id }
        showToday { scenario ->
            compose.waitForRow("Xray")
            compose.openSheet("Tango", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("the snackbar") { compose.snackbarShown() }
            compose.tapCheck(x)
            compose.waitFor("the snackbar gone after another edit", timeoutMs = 2_000) { !compose.snackbarShown() }

            compose.openSheet("Uniform", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("the second snackbar") { compose.snackbarShown() }
            scenario.moveToState(Lifecycle.State.CREATED)
            Thread.sleep(1_000)
            scenario.moveToState(Lifecycle.State.RESUMED)
            compose.waitFor("the snackbar gone after the background", timeoutMs = 2_000) { !compose.snackbarShown() }
            assertFalse("Undo is still offered", compose.hasTag(TodayTags.UNDO))
        }
    }

    // AC-14: a second delete replaces the snackbar with one for the newer task, whose Undo restores
    // only the newer task.
    @Test
    fun ac14_aSecondDeleteReplacesTheSnackbar() {
        val known = listOf("Tango", "Uniform", "Xray")
        val (t, u) = runBlocking { listOf(planner.add("Tango").id, planner.add("Uniform").id).also { planner.add("Xray") } }
        showToday {
            compose.waitForRow("Xray")
            compose.openSheet("Tango", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("Tango's snackbar") { compose.snackbarText()?.contains("deleted \"tango\"") == true }
            compose.openSheet("Uniform", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("Uniform's snackbar") { compose.snackbarText()?.contains("deleted \"uniform\"") == true }
            assertFalse("Tango's snackbar still shows", compose.snackbarText().orEmpty().contains("tango"))

            compose.tapUndo()
            compose.waitForRow("Uniform")
            waitStored("Uniform restored", u) { it != null }
            Thread.sleep(500)
            assertFalse("Tango came back", compose.shows("Tango"))
            assertNull("Tango is stored again", runBlocking { planner.stored(t) })
        }
    }

    // AC-15: adding, a check tap, and a status and a priority from the sheet show no snackbar.
    @Test
    fun ac15_noSnackbarForOtherEdits() {
        val known = listOf("Alpha", "Bravo")
        val a = runBlocking { planner.add("Alpha").id.also { planner.add("Bravo") } }
        showToday {
            compose.waitForRow("Bravo")
            val edits = linkedMapOf<String, () -> Unit>(
                "an add" to { compose.addFromEntry("Charlie"); compose.waitForRow("Charlie") },
                "a check tap" to { compose.tapCheck(a) },
                "a status from the sheet" to { compose.openSheet("Bravo", known); compose.pickStatus(Status.DOING); compose.waitForSheetClosed() },
                "a priority from the sheet" to { compose.openSheet("Bravo", known); compose.pickPriority(Priority.LOW); compose.waitForSheetClosed() },
            )
            for ((what, edit) in edits) {
                edit()
                assertFalse("a snackbar shows right after $what: \"${compose.snackbarText()}\"", compose.snackbarShown())
                Thread.sleep(500)
                assertFalse("a snackbar shows after $what: \"${compose.snackbarText()}\"", compose.snackbarShown())
            }
        }
    }

    // AC-16: while T's sheet is open, another client's priority change moves the sheet's mark, and
    // another client's delete closes the sheet with nothing written.
    @Test
    fun ac16_theSheetFollowsTheLiveView() {
        val known = listOf("Tango", "Xray")
        val t = runBlocking { planner.add("Tango").id.also { planner.add("Xray") } }
        showToday {
            compose.waitForRow("Xray")
            compose.openSheet("Tango", known)
            assertEquals("the priority marked", listOf(Priority.NONE), compose.selectedPriorities())

            runBlocking { planner.setPriorityAs(t, ProtoPriority.PRIORITY_HIGH) }
            compose.waitFor("the sheet's mark on High") { compose.selectedPriorities() == listOf(Priority.HIGH) }

            runBlocking { planner.delete(t) }
            compose.waitForSheetClosed()
            compose.waitForRow("Tango", shown = false)
            Thread.sleep(500)
            assertNull("Tango was written back", runBlocking { planner.stored(t) })
            assertEquals("stored tasks", listOf("Xray"), runBlocking { planner.everything().map { it.title } })
        }
    }

    // AC-19: a check tap on a task another client just deleted ends on the core's state (the task
    // gone), with no dialog; when the phone's write lost the race, the snackbar says "Couldn't
    // save:" with a reason. (The race can't be forced on the device: JVM EditingAcceptanceTest
    // checks the notice and the failed add deterministically.)
    @Test
    fun ac19_anEditOnATaskDeletedElsewhereEndsOnTheCoreState() {
        val t = runBlocking { planner.add("Tango").id.also { planner.add("Xray") } }
        showToday {
            compose.waitForRow("Xray")
            runBlocking { planner.delete(t) }
            try {
                compose.tapCheck(t)
            } catch (_: AssertionError) {
                // The deletion reached the screen first: nothing left to tap.
            }
            compose.waitForRow("Tango", shown = false)
            assertTrue("a dialog shows", compose.onAllNodes(isDialog()).fetchSemanticsNodes().isEmpty())
            compose.snackbarText()?.let { assertTrue("the snackbar says \"$it\", want \"couldn't save: <reason>\"", Regex("couldn't save: \\S").containsMatchIn(it)) }
            assertNull("Tango was written back", runBlocking { planner.stored(t) })
        }
    }

    // AC-23: under the debug StrictMode thread policy (penalty death), every edit in the spec (add,
    // check tap, status with a note, priority, delete and Undo) runs without killing the app: no
    // core call on the main thread.
    @Test
    fun ac23_noCoreCallOnTheMainThread() {
        var policy = ""
        InstrumentationRegistry.getInstrumentation().runOnMainSync { policy = StrictMode.getThreadPolicy().toString() }
        assertNotEquals("no StrictMode thread policy on the main thread", StrictMode.ThreadPolicy.LAX.toString(), policy)
        val known = listOf("Alpha", "Bravo", "Charlie", "New")
        val a = runBlocking { planner.add("Alpha").id.also { planner.add("Bravo"); planner.add("Charlie") } }
        showToday { scenario ->
            compose.waitForRow("Charlie")
            compose.addFromEntry("New")
            compose.waitForRow("New")
            compose.tapCheck(a)
            compose.openSheet("Bravo", known)
            compose.pickStatus(Status.BLOCKED)
            compose.confirmNote("on hold")
            compose.waitForSheetClosed()
            compose.openSheet("Bravo", known)
            compose.pickPriority(Priority.HIGH)
            compose.waitForSheetClosed()
            compose.openSheet("Charlie", known)
            compose.pickDelete()
            compose.waitForSheetClosed() // a tap while its window animates out goes to the sheet
            compose.waitFor("the snackbar") { compose.snackbarShown() }
            compose.tapUndo()
            compose.waitForRow("Charlie")
            assertTrue("the activity died", scenario.state.isAtLeast(Lifecycle.State.RESUMED))
            compose.waitFor("every edit stored") {
                runBlocking {
                    val all = planner.everything().associateBy { it.title }
                    all["New"] != null && all["Alpha"]?.phase == Phase.PHASE_DOING &&
                        all["Bravo"]?.phase == Phase.PHASE_BLOCKED && all["Bravo"]?.priority == ProtoPriority.PRIORITY_HIGH &&
                        all["Charlie"] != null
                }
            }
        }
    }
}

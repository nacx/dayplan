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

import android.content.res.Configuration
import android.os.StrictMode
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.isDialog
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.context
import dev.nacx.dayplan.day
import dev.nacx.dayplan.link
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setCollapsed
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.setRecurrence
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.namesToday
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.temporal.ChronoUnit
import java.util.Locale
import kotlin.math.abs

/** The Today screen on the device, against the app's real core (one shared database: each test starts from none). */
@RunWith(AndroidJUnit4::class)
class TodayTest {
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

    private fun facts(title: String, known: Collection<String>) = compose.facts(title, known)

    // AC-1: the heading is today's date and the counts read "4 open · 1 in progress · 2 done" over
    // today's top-level tasks (one carried from yesterday, one done hidden), subtasks not counted.
    @Test
    fun ac1_headerShowsTheDateAndTheCounts() {
        runBlocking {
            val todo = planner.add("To do today")
            planner.add("To do carried", day(-1))
            val doing = planner.add("Doing").id.also { planner.setPhase(it, Phase.PHASE_DOING) }
            planner.setPhase(planner.add("Feedback").id, Phase.PHASE_WAITING_FOR_FEEDBACK)
            planner.setPhase(planner.add("Blocked").id, Phase.PHASE_BLOCKED)
            planner.complete(planner.add("Done today").id)
            planner.complete(planner.add("Done carried", day(-1)).id)
            planner.setPhase(planner.addSub(doing, "Sub doing").id, Phase.PHASE_DOING)
            planner.complete(planner.addSub(doing, "Sub done").id)
            planner.addSub(todo.id, "Sub to do")
        }
        showToday {
            compose.waitForCounts(4, 1, 2)
            // android-gestures AC-1: the header names the day ("Today"), no longer its calendar date.
            assertTrue("the heading doesn't name today: \"${compose.screenText()}\"", namesToday(compose.screenText()))
        }
    }

    // AC-3: on a fresh install completed tasks are hidden (a parent's done subtask still counts in
    // its "1/1"); tapping "done" shows them marked done; tapping again hides them.
    @Test
    fun ac3_completedHiddenByDefaultAndToggledByTheDoneCount() {
        val known = listOf("Open task", "Done task", "Parent", "Done sub")
        runBlocking {
            planner.add("Open task")
            planner.complete(planner.add("Done task").id)
            val p = planner.add("Parent").id
            planner.complete(planner.addSub(p, "Done sub").id)
        }
        showToday {
            compose.waitForRow("Parent")
            compose.waitForCounts(2, 0, 1)
            assertFalse("the done task shows by default", compose.shows("Done task"))
            assertFalse("the done subtask shows by default", compose.shows("Done sub"))
            assertTrue("the parent's progress isn't 1/1: ${facts("Parent", known)}", facts("Parent", known).contains("1/1"))
            compose.doneState()?.let { assertEquals("the done toggle's state by default", ToggleableState.Off, it) }

            compose.tapDone()
            compose.waitForRow("Done task")
            compose.waitForRow("Done sub")
            for (t in listOf("Done task", "Done sub")) {
                assertTrue("\"$t\" isn't marked done: ${facts(t, known)}", mentions(facts(t, known), "done"))
            }
            compose.doneState()?.let { assertEquals("the done toggle's state when shown", ToggleableState.On, it) }

            compose.tapDone()
            compose.waitForRow("Done task", shown = false)
            compose.waitForRow("Done sub", shown = false)
        }
    }

    // AC-4: the show-completed choice survives a restart of the screen (a new activity and view model).
    @Test
    fun ac4_showCompletedPersists() {
        runBlocking {
            planner.add("Open task")
            planner.complete(planner.add("Done task").id)
        }
        showToday {
            compose.waitForRow("Open task")
            compose.tapDone()
            compose.waitForRow("Done task")
        }
        showToday {
            compose.waitForRow("Done task")
        }
    }

    // AC-5: with completed hidden, an expanded parent's 2 open subtasks follow it in rank order
    // (not creation order), indented, and the parent shows "1/3".
    @Test
    fun ac5_subtasksFollowTheirParentInRankOrder() {
        val known = listOf("Parent", "First sub", "Second sub", "Third sub")
        runBlocking {
            val p = planner.add("Parent").id
            val s1 = planner.addSub(p, "First sub").id
            val s2 = planner.addSub(p, "Second sub").id
            planner.addSubAfter(p, "Third sub", s1)
            planner.complete(s2)
        }
        showToday {
            compose.waitForRow("Third sub")
            assertFalse("the done subtask shows", compose.shows("Second sub"))
            val top = { t: String -> compose.titleNode(t)!!.boundsInRoot.top }
            val left = { t: String -> compose.titleNode(t)!!.boundsInRoot.left }
            assertTrue("rows not in order Parent, First sub, Third sub", top("Parent") < top("First sub") && top("First sub") < top("Third sub"))
            assertTrue("subtasks aren't indented", left("First sub") > left("Parent") && left("Third sub") > left("Parent"))
            assertTrue("the parent's progress isn't 1/3: ${facts("Parent", known)}", facts("Parent", known).contains("1/3"))
        }
    }

    // AC-6: a parent stored as collapsed shows no subtasks and its chevron shows collapsed.
    @Test
    fun ac6_storedCollapseIsHonored() {
        val known = listOf("Parent", "Hidden sub")
        runBlocking {
            val p = planner.add("Parent").id
            planner.addSub(p, "Hidden sub")
            planner.setCollapsed(p, true)
        }
        showToday {
            compose.waitForRow("Parent")
            assertFalse("a collapsed parent's subtask shows", compose.shows("Hidden sub"))
            assertEquals("the chevron's state", false, expanded(compose.chevron("Parent", known) ?: throw AssertionError("no chevron")))
        }
    }

    // AC-7: tapping the chevron hides the subtasks at once and stores the collapse in the core;
    // tapping again shows them and stores expanded.
    @Test
    fun ac7_theChevronTogglesAndStoresTheCollapse() {
        val known = listOf("Parent", "Sub")
        val p = runBlocking { planner.add("Parent").id.also { planner.addSub(it, "Sub") } }
        showToday {
            compose.waitForRow("Sub")
            compose.tapChevron("Parent", known)
            compose.waitForRow("Sub", shown = false, timeoutMs = 1_000)
            compose.waitFor("the core stores the parent collapsed") { runBlocking { planner.stored(p)?.collapsed } == true }
            assertEquals("the chevron's state after collapsing", false, expanded(compose.chevron("Parent", known)!!))

            compose.tapChevron("Parent", known)
            compose.waitForRow("Sub", timeoutMs = 1_000)
            compose.waitFor("the core stores the parent expanded") { runBlocking { planner.stored(p)?.collapsed } == false }
            assertEquals("the chevron's state after expanding", true, expanded(compose.chevron("Parent", known)!!))
        }
    }

    // AC-8: when the parent was deleted by another client just before the chevron tap lands, the
    // screen ends on the core's state (the parent gone), with no dialog and no error screen.
    @Test
    fun ac8_aCollapseOnADeletedParentEndsOnTheCoreState() {
        val known = listOf("Parent", "Sub", "Other")
        val p = runBlocking { planner.add("Parent").id.also { planner.addSub(it, "Sub"); planner.add("Other") } }
        showToday {
            compose.waitForRow("Sub")
            runBlocking { planner.delete(p) }
            try {
                compose.tapChevron("Parent", known)
            } catch (_: AssertionError) {
                // The deletion reached the screen first: nothing left to tap.
            }
            compose.waitForRow("Parent", shown = false)
            compose.waitForRow("Sub", shown = false)
            assertTrue("a dialog shows", compose.onAllNodes(isDialog()).fetchSemanticsNodes().isEmpty())
            assertTrue("the rest of the day is gone", compose.shows("Other"))
            assertFalse("an error shows: \"${compose.screenText()}\"", norm(compose.screenText()).contains("couldn't"))
        }
    }

    // AC-9: each status's check is distinguishable, the tags read "In progress", "Feedback",
    // "Review", "Follow-up", "Blocked" on their rows (none on To do and Done), and the status note
    // shows on one line.
    @Test
    fun ac9_statusCheckTagAndNote() {
        val note = "Waiting on the vendor to reply with the signed contract and the final price list for the " +
            "second quarter of next year before we go ahead with the order"
        val rows = linkedMapOf(
            "Alpha" to Phase.PHASE_TODO,
            "Bravo" to Phase.PHASE_DOING,
            "Charlie" to Phase.PHASE_WAITING_FOR_FEEDBACK,
            "Delta" to Phase.PHASE_WAITING_FOR_REVIEW,
            "Echo" to Phase.PHASE_NEEDS_FOLLOW_UP,
            "Foxtrot" to Phase.PHASE_BLOCKED,
            "Golf" to Phase.PHASE_DONE,
        )
        val words = mapOf(
            Phase.PHASE_TODO to "to do", Phase.PHASE_DOING to "in progress", Phase.PHASE_WAITING_FOR_FEEDBACK to "feedback",
            Phase.PHASE_WAITING_FOR_REVIEW to "review", Phase.PHASE_NEEDS_FOLLOW_UP to "follow-up",
            Phase.PHASE_BLOCKED to "blocked", Phase.PHASE_DONE to "done",
        )
        val tags = mapOf(
            Phase.PHASE_DOING to "In progress", Phase.PHASE_WAITING_FOR_FEEDBACK to "Feedback",
            Phase.PHASE_WAITING_FOR_REVIEW to "Review", Phase.PHASE_NEEDS_FOLLOW_UP to "Follow-up", Phase.PHASE_BLOCKED to "Blocked",
        )
        runBlocking {
            for ((title, phase) in rows) {
                val id = planner.add(title).id
                when (phase) {
                    Phase.PHASE_TODO -> {}
                    Phase.PHASE_DONE -> planner.complete(id)
                    Phase.PHASE_WAITING_FOR_FEEDBACK -> planner.setPhase(id, phase, note)
                    else -> planner.setPhase(id, phase)
                }
            }
        }
        showToday {
            compose.waitForRow("Alpha")
            compose.tapDone()
            // The entry bar leaves less room: the last rows may be below the fold (settled at
            // android-editing's build), so each row is scrolled into view before it is read.
            compose.scrollToRow("Golf")
            compose.waitForRow("Golf")
            for ((title, phase) in rows) {
                compose.scrollToRow(title)
                val facts = facts(title, rows.keys)
                val own = words.getValue(phase)
                assertTrue("\"$title\" doesn't say its status \"$own\": $facts", mentions(facts.replace("follow up", "follow-up"), own))
                val others = words.values.filter { it != own && mentions(facts.replace("follow up", "follow-up"), it) }
                assertTrue("\"$title\" ($own) also says $others: $facts", others.isEmpty())
                val shownTags = compose.rowTexts(title, rows.keys).filter { it in tags.values }
                assertEquals("\"$title\"'s tag", listOfNotNull(tags[phase]), shownTags)
            }
            compose.scrollToRow("Charlie")
            assertEquals("the status note's lines", 1, compose.layoutOf(note.take(40)).lineCount)
        }
    }

    // AC-10: each row's priority dot exposes its level: none (the empty ring), low, medium, high.
    @Test
    fun ac10_priorityDots() {
        val rows = linkedMapOf("Kilo" to Priority.PRIORITY_UNSPECIFIED, "Lima" to Priority.PRIORITY_LOW, "Mike" to Priority.PRIORITY_MEDIUM, "Oscar" to Priority.PRIORITY_HIGH)
        runBlocking { for ((title, p) in rows) planner.add(title, day(), p) }
        showToday {
            compose.waitForRow("Oscar")
            for ((title, p) in rows) {
                val facts = facts(title, rows.keys)
                val levels = mapOf("high" to mentions(facts, "high"), "medium" to mentions(facts, "medium"), "low" to mentions(facts, "low"),
                    "none" to (facts.contains("no priority") || mentions(facts, "none")))
                val want = when (p) {
                    Priority.PRIORITY_HIGH -> "high"
                    Priority.PRIORITY_MEDIUM -> "medium"
                    Priority.PRIORITY_LOW -> "low"
                    else -> "none"
                }
                assertEquals("\"$title\"'s priority levels said: $facts", setOf(want), levels.filterValues { it }.keys)
            }
        }
    }

    // AC-11: an unfinished task planned yesterday shows the carried-over glyph; today's doesn't.
    @Test
    fun ac11_carriedOver() {
        val known = listOf("From yesterday", "For today")
        runBlocking {
            planner.add("From yesterday", day(-1))
            planner.add("For today")
        }
        showToday {
            compose.waitForRow("For today")
            assertTrue("yesterday's task isn't carried over: ${facts("From yesterday", known)}", facts("From yesterday", known).contains("carried"))
            assertFalse("today's task is carried over: ${facts("For today", known)}", facts("For today", known).contains("carried"))
        }
    }

    // AC-12: a task with notes shows the notes glyph, a daily series occurrence its cadence, a plain
    // task neither.
    @Test
    fun ac12_notesAndSeries() {
        val known = listOf("Papa", "Quebec", "Romeo")
        runBlocking {
            planner.setNotes(planner.add("Papa").id, "Remember the agenda")
            planner.setRecurrence(planner.add("Quebec").id)
            planner.add("Romeo")
        }
        showToday {
            compose.waitForRow("Romeo")
            val papa = facts("Papa", known)
            val quebec = facts("Quebec", known)
            val romeo = facts("Romeo", known)
            assertTrue("Papa shows no notes glyph: $papa", mentions(papa, "notes") || mentions(papa, "note"))
            assertFalse("Papa shows a cadence: $papa", mentions(papa, "daily"))
            assertTrue("Quebec shows no daily cadence: $quebec", mentions(quebec, "daily"))
            assertFalse("Quebec shows a notes glyph: $quebec", mentions(quebec, "notes"))
            assertFalse("Romeo shows notes or a cadence: $romeo", mentions(romeo, "notes") || mentions(romeo, "note") || mentions(romeo, "daily"))
        }
    }

    // AC-13: A blocked by B (open, planned tomorrow) shows the blocked glyph; C blocked by D (done)
    // and E linked to F show the linked glyph; G none; when another client completes B, A changes
    // to the linked glyph without user action.
    @Test
    fun ac13_linksAndBlockedLive() {
        val known = listOf("Sierra", "Uniform", "Whiskey", "Xray", "Yankee")
        val b = runBlocking {
            val a = planner.add("Sierra").id
            val b = planner.add("Tango", day(1)).id
            planner.link(a, b)
            val c = planner.add("Uniform").id
            val d = planner.add("Victor").id
            planner.link(c, d)
            planner.complete(d)
            planner.link(planner.add("Whiskey").id, planner.add("Xray").id, LinkKind.LINK_KIND_DEPENDS_ON)
            planner.add("Yankee")
            b
        }
        showToday {
            compose.waitForRow("Yankee")
            val sierra = facts("Sierra", known)
            assertTrue("A (Sierra) isn't blocked: $sierra", mentions(sierra, "blocked"))
            for (t in listOf("Uniform", "Whiskey")) {
                val f = facts(t, known)
                assertTrue("$t isn't linked: $f", mentions(f, "linked"))
                assertFalse("$t is blocked: $f", mentions(f, "blocked"))
            }
            val yankee = facts("Yankee", known)
            assertFalse("G (Yankee) shows a link glyph: $yankee", mentions(yankee, "linked") || mentions(yankee, "blocked"))

            runBlocking { planner.complete(b) }
            compose.waitFor("A (Sierra) linked once B is done") {
                val f = facts("Sierra", known)
                mentions(f, "linked") && !mentions(f, "blocked")
            }
        }
    }

    /** The label parts a reminder at [at] must show: its time, and its day when it isn't today. */
    private fun labelParts(at: Instant): List<String> {
        val local = at.atZone(ZoneId.systemDefault())
        val time = DateTimeFormatter.ofPattern("HH:mm").format(local)
        if (local.toLocalDate() == LocalDate.now()) return listOf(time)
        return listOf(DateTimeFormatter.ofPattern("EEE", Locale.getDefault()).format(local).trimEnd('.'), time)
    }

    private fun accent(): Int {
        val night = context.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
        return if (night) 0xFFFF7A45.toInt() else 0xFFF2541B.toInt() // tokens.css --accent (dark, light)
    }

    private fun near(a: Int, b: Int, tolerance: Int = 24): Boolean =
        listOf(16, 8, 0).all { shift -> abs((a shr shift and 0xFF) - (b shr shift and 0xFF)) <= tolerance }

    /** How many of the pixels of the row [title]'s text containing [label] are in the accent color. */
    private fun accentPixels(title: String, label: String, known: Collection<String>): Int {
        val node = compose.row(title, known).let { row ->
            generateSequence(listOf(row)) { level -> level.flatMap { it.children }.takeIf { it.isNotEmpty() } }.flatten()
                .firstOrNull { n -> n.config.getOrNull(SemanticsProperties.Text).orEmpty().any { it.text.contains(label) } }
        } ?: throw AssertionError("the row \"$title\" has no text with \"$label\"")
        val bitmap = compose.onNode(SemanticsMatcher("semantics id ${node.id}") { it.id == node.id }, useUnmergedTree = true)
            .captureToImage().asAndroidBitmap()
        val px = IntArray(bitmap.width * bitmap.height).also { bitmap.getPixels(it, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height) }
        return px.count { near(it, accent()) }
    }

    // AC-14: R1 (in 30 minutes) shows its time accented, R2 (in 3 hours) its time not accented,
    // R3 (tomorrow) its day and time. (The accent turning on as time passes: JVM, controllable clock.)
    @Test
    fun ac14_reminderChips() {
        val now = Instant.now().truncatedTo(ChronoUnit.MINUTES)
        val at = linkedMapOf(
            "Romeo" to now.plus(30, ChronoUnit.MINUTES),
            "Hotel" to now.plus(3, ChronoUnit.HOURS),
            "India" to LocalDate.now().plusDays(1).atTime(LocalTime.of(9, 0)).atZone(ZoneId.systemDefault()).toInstant(),
        )
        runBlocking { for ((title, t) in at) planner.setReminder(planner.add(title).id, t) }
        showToday {
            compose.waitForRow("India")
            for ((title, t) in at) {
                val facts = facts(title, at.keys)
                for (part in labelParts(t)) assertTrue("\"$title\"'s chip lacks \"$part\": $facts", facts.contains(part.lowercase()))
            }
            val time = { t: Instant -> labelParts(t).last() }
            assertTrue("R1's chip isn't accented", accentPixels("Romeo", time(at.getValue("Romeo")), at.keys) >= 3)
            assertEquals("R2's chip is accented", 0, accentPixels("Hotel", time(at.getValue("Hotel")), at.keys))
            assertEquals("R3's chip is accented", 0, accentPixels("India", time(at.getValue("India")), at.keys))
        }
    }

    // AC-15: changes made by another API client while Today is shown (add, rename, status,
    // complete (hidden), move to tomorrow, delete, add a subtask) appear without user action, and
    // the counts follow.
    @Test
    fun ac15_liveChanges() {
        val ids = runBlocking {
            listOf("Rename me", "Start me", "Complete me", "Move me", "Delete me").associateWith { planner.add(it).id }
        }
        showToday {
            compose.waitForRow("Delete me")
            compose.waitForCounts(5, 0, 0)

            runBlocking { planner.add("Added elsewhere") }
            compose.waitForRow("Added elsewhere")
            compose.waitForCounts(6, 0, 0)

            runBlocking { planner.rename(ids.getValue("Rename me"), "Renamed elsewhere") }
            compose.waitForRow("Renamed elsewhere")
            compose.waitForRow("Rename me", shown = false)

            runBlocking { planner.setPhase(ids.getValue("Start me"), Phase.PHASE_DOING) }
            compose.waitForCounts(5, 1, 0)
            compose.waitFor("\"Start me\" tagged in progress") { compose.rowTexts("Start me", listOf("Renamed elsewhere", "Added elsewhere", "Complete me", "Move me", "Delete me")).contains("In progress") }

            runBlocking { planner.complete(ids.getValue("Complete me")) }
            compose.waitForRow("Complete me", shown = false)
            compose.waitForCounts(4, 1, 1)

            runBlocking { planner.moveTo(ids.getValue("Move me"), 1) }
            compose.waitForRow("Move me", shown = false)
            compose.waitForCounts(3, 1, 1)

            runBlocking { planner.delete(ids.getValue("Delete me")) }
            compose.waitForRow("Delete me", shown = false)
            compose.waitForCounts(2, 1, 1)

            runBlocking { planner.addSub(ids.getValue("Rename me"), "Sub elsewhere") }
            compose.waitForRow("Sub elsewhere")
            compose.waitForCounts(2, 1, 1)
        }
    }

    // AC-17: with no tasks the list area reads "Nothing planned for today." under "0 open · 0 in
    // progress · 0 done"; with only a completed task (hidden) it still does, counting "1 done".
    @Test
    fun ac17_emptyState() {
        showToday {
            compose.waitForCounts(0, 0, 0)
            assertTrue("no empty text: \"${compose.screenText()}\"", compose.screenText().contains("Nothing planned for today."))

            runBlocking { planner.complete(planner.add("Done already").id) }
            compose.waitForCounts(0, 0, 1)
            assertTrue("no empty text with only a hidden done task: \"${compose.screenText()}\"", compose.screenText().contains("Nothing planned for today."))
            assertFalse("the hidden done task shows", compose.shows("Done already"))
        }
    }

    // AC-18: under the debug StrictMode thread policy (penalty death), launching with tasks and
    // following a change never shows a progress indicator, never kills the app, and never shows
    // the list before the header date.
    @Test
    fun ac18_neverWait() {
        var policy = ""
        InstrumentationRegistry.getInstrumentation().runOnMainSync { policy = StrictMode.getThreadPolicy().toString() }
        assertNotEquals("no StrictMode thread policy on the main thread", StrictMode.ThreadPolicy.LAX.toString(), policy)
        runBlocking { (1..3).forEach { planner.add("Task $it") } }

        val progress = SemanticsMatcher.keyIsDefined(SemanticsProperties.ProgressBarRangeInfo)
        var dateSeen = false
        showToday {
            compose.waitFor("the rows") {
                assertTrue("a progress indicator shows", compose.onAllNodes(progress, useUnmergedTree = true).fetchSemanticsNodes().isEmpty())
                val text = compose.screenText()
                val rows = compose.shows("Task 1")
                if (namesToday(text)) dateSeen = true
                assertFalse("the list shows before the header date: \"$text\"", rows && !dateSeen)
                rows
            }
            runBlocking { planner.add("Under StrictMode") }
            compose.waitForRow("Under StrictMode")
            assertTrue("a progress indicator shows", compose.onAllNodes(progress, useUnmergedTree = true).fetchSemanticsNodes().isEmpty())
        }
    }
}

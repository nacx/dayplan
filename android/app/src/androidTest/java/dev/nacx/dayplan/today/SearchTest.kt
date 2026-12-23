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

import androidx.compose.ui.semantics.SemanticsProperties
import dev.nacx.dayplan.everything
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.MoveTaskRequest
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performScrollToIndex
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.context
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.screenText
import dev.nacx.dayplan.setCollapsed
import dev.nacx.dayplan.setNotes
import dev.nacx.dayplan.setPhase
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.time.LocalDate
import dev.nacx.dayplan.proto.dayplan.v1.Priority as ProtoPriority

/**
 * Phone task search on the device (README: test/acceptance/mobile-search), against the app's real
 * core (one shared database: each test starts from none, and from no kept query). The overlay is
 * found by SearchTags, the Today rows by their titles; what the core stores is read through the API.
 * What matches and the order are tested at the API (Go acceptance), the model on the JVM.
 */
@RunWith(AndroidJUnit4::class)
class SearchTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface
    private val today: LocalDate get() = LocalDate.now()

    @Before
    fun freshStart() {
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
        app().lastSearch.query = ""
    }

    @After
    fun forget() {
        clearPrefs()
        app().lastSearch.query = ""
    }

    private fun launch(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private fun add(title: String, day: LocalDate = today): String = runBlocking { planner.addOnDay(title, day).id }

    private fun sub(parent: String, title: String): String = runBlocking { planner.addSub(parent, title).id }

    /** Adds [n] tasks "[prefix] 01".."[prefix] n" on [day] and returns their titles. */
    private fun fill(prefix: String, n: Int, day: LocalDate): List<String> = (1..n).map { "$prefix %02d".format(it) }.onEach { add(it, day) }

    /** Waits until Today's screen is ready (its counts show; an empty day composes no list). */
    private fun waitForList() = compose.waitFor("Today's screen") { compose.counts() != null }

    private fun tapToday(tag: String) = compose.onNodeWithTagUnmerged(tag).performSemanticsAction(SemanticsActions.OnClick)

    /** Whether the header shows the week from [monday]. */
    private fun weekShown(monday: LocalDate): Boolean {
        val label = norm(weekRange(monday))
        return runCatching { compose.dateLabel() }.getOrNull() == label || runCatching { compose.dateSays() }.getOrDefault("").contains(label)
    }

    /** Checks the empty search screen: the field empty and focused, the keyboard up, the hint. */
    private fun assertEmptySearch(scenario: ActivityScenario<MainActivity>, where: String) {
        assertEquals("$where: the query", "", compose.searchQuery())
        compose.waitFor("$where: the field focused") { compose.searchFocused() }
        compose.waitFor("$where: the keyboard up") { scenario.imeShown() }
        compose.waitFor("$where: the hint") { compose.hasTag(SearchTags.HINT) }
        assertTrue("$where: the hint says what search finds: \"${compose.textOf(SearchTags.HINT)}\"", compose.textOf(SearchTags.HINT).isNotBlank())
        assertTrue("$where: result rows on the empty search", compose.resultNodes().isEmpty())
    }

    // ---- Opening and closing ----

    // AC-1: from the day view, the search control opens search with an empty, focused field, the
    // keyboard up and the hint.
    @Test
    fun ac1_opensFromTheDayView() {
        add("Call Dentist")
        launch { scenario ->
            compose.waitForRow("Call Dentist")
            compose.openSearch()
            assertEmptySearch(scenario, "from the day view")
        }
    }

    // AC-1: from the week view, the search control opens search with an empty, focused field, the
    // keyboard up and the hint.
    @Test
    fun ac1_opensFromTheWeekView() {
        add("Call Dentist")
        launch { scenario ->
            compose.waitForRow("Call Dentist")
            compose.showMode(ViewMode.WEEK)
            compose.waitFor("the week view") { weekShown(mondayOf(today)) }
            compose.openSearch()
            assertEmptySearch(scenario, "from the week view")
        }
    }

    /** Shows the day view on today + 2 scrolled down, and returns that day, a title in view and its top. */
    private fun awayAndScrolled(titles: List<String>): Triple<LocalDate, String, Float> {
        val day = today.plusDays(2)
        waitForList()
        tapToday(TodayTags.NEXT_DAY)
        compose.waitForDateNamed(today.plusDays(1))
        tapToday(TodayTags.NEXT_DAY)
        compose.waitForDateNamed(day)
        compose.waitForRow(titles.first())
        compose.onNodeWithTag(TodayTags.LIST).performScrollToIndex(20)
        compose.waitForIdle()
        val title = titles.first { compose.shows(it) && compose.titleNode(it)!!.boundsInRoot.top > compose.listBounds().top + 10 }
        return Triple(day, title, compose.titleNode(title)!!.boundsInRoot.top)
    }

    /** Checks the day view shows [day] at the scroll position where [title]'s top was [top]. */
    private fun assertUnchanged(how: String, day: LocalDate, title: String, top: Float) {
        compose.waitForDateNamed(day)
        compose.waitFor("$how: the list back at its position") { compose.titleNode(title)?.boundsInRoot?.top?.let { kotlin.math.abs(it - top) <= 2f } == true }
        assertEquals("$how: the view", true, compose.modeSelected(ViewMode.DAY) != false)
    }

    // AC-2: closing search with its close control, having chosen nothing, shows the same view, day
    // and scroll position as before it opened.
    @Test
    fun ac2_closeControlReturnsUnchanged() {
        val titles = fill("Row", 30, today.plusDays(2))
        launch {
            val (day, title, top) = awayAndScrolled(titles)
            compose.openSearch()
            compose.search("row 1")
            compose.waitForResult("Row 10")
            compose.closeSearch()
            assertUnchanged("after the close control", day, title, top)
        }
    }

    // AC-2: closing search with the system Back gesture (a first Back may only hide the keyboard),
    // having chosen nothing, shows the same view, day and scroll position.
    @Test
    fun ac2_backReturnsUnchanged() {
        val titles = fill("Row", 30, today.plusDays(2))
        launch { scenario ->
            val (day, title, top) = awayAndScrolled(titles)
            compose.openSearch()
            compose.waitFor("the keyboard up") { scenario.imeShown() }
            pressBack()
            compose.waitForIdle()
            if (compose.searchShown()) {
                // The keyboard took the first Back: one more, once it has gone.
                compose.waitFor("the keyboard hidden by Back") { !scenario.imeShown() }
                pressBack()
            }
            compose.waitForSearchClosed()
            assertUnchanged("after Back", day, title, top)
        }
    }

    // ---- Results ----

    // AC-8: 120 matches show "120 results", the first 50 rows and a "Show more" row; two taps on
    // it show all 120, the last one included, and no "Show more" row any more.
    @Test
    fun ac8_countAndShowMore() {
        val titles = (1..120).map { "item %03d".format(it) }
        runBlocking { for (t in titles) planner.addOnDay(t, today) }
        launch {
            waitForList()
            compose.openSearch()
            compose.search("item")
            compose.waitFor("the count \"120 results\"") { compose.textOf(SearchTags.COUNT).contains("120 results") }

            val list = compose.onNode(hasTestTag(SearchTags.LIST), useUnmergedTree = true)
            list.performScrollToNode(hasTestTag(SearchTags.MORE))
            compose.waitFor("the Show more row") { compose.hasTag(SearchTags.MORE) }
            assertTrue("the 50th match before Show more", compose.resultNode("item 050") != null)
            assertTrue("the 51st match shows before Show more", compose.resultNode("item 051") == null)

            compose.clickTag(SearchTags.MORE)
            compose.waitForResult("item 100")
            list.performScrollToNode(hasTestTag(SearchTags.MORE))
            compose.clickTag(SearchTags.MORE)
            compose.waitForResult("item 120")
            compose.waitForIdle()
            assertFalse("a Show more row after all 120: \"${compose.screenText()}\"", compose.hasTag(SearchTags.MORE))
            assertTrue("the count after Show more: \"${compose.textOf(SearchTags.COUNT)}\"", compose.textOf(SearchTags.COUNT).contains("120 results"))
        }
    }

    // AC-9: a query nothing matches shows "No tasks match “zzqx”" and no result rows.
    @Test
    fun ac9_noMatches() {
        add("Call Dentist")
        launch {
            compose.waitForRow("Call Dentist")
            compose.openSearch()
            compose.search("zzqx")
            compose.waitFor("the no-match message") { compose.hasTag(SearchTags.NO_MATCH) }
            assertTrue("the no-match message: \"${compose.textOf(SearchTags.NO_MATCH)}\"", compose.textOf(SearchTags.NO_MATCH).contains("no tasks match “zzqx”"))
            assertTrue("result rows with no match", compose.resultNodes().isEmpty())
            assertFalse("the hint with no match", compose.hasTag(SearchTags.HINT))
        }
    }

    // AC-10: the subtask's row shows its title with "dentist" highlighted, "Tomorrow", its high
    // priority, in-progress phase and its parent; the done task of last year is done and shows its
    // date with the year; the notes-only match shows a weekday-and-date without the year and a
    // notes excerpt with "dentist" highlighted.
    @Test
    fun ac10_resultRowContent() {
        val paperwork = add("Paperwork", today.plusDays(1))
        val form = sub(paperwork, "dentist form")
        val lastYear = today.minusYears(1).withDayOfMonth(10)
        val near = today.minusDays(5).takeIf { it.year == today.year } ?: today.plusDays(5)
        runBlocking {
            planner.setPriorityAs(form, ProtoPriority.PRIORITY_HIGH)
            planner.setPhase(form, Phase.PHASE_DOING)
            planner.complete(planner.addOnDay("Call dentist", lastYear).id)
            planner.setNotes(planner.addOnDay("Pay rent", near).id, "Bills\nRemember to ask the dentist about the bill")
        }
        launch {
            waitForList()
            compose.openSearch()
            compose.search("dentist")
            for (t in listOf("dentist form", "Call dentist", "Pay rent")) compose.waitForResult(t)

            val f = compose.resultFacts("dentist form")
            assertTrue("the subtask's day: \"$f\"", mentions(f, "tomorrow"))
            assertTrue("the subtask's priority: \"$f\"", mentions(f, "high"))
            assertTrue("the subtask's phase: \"$f\"", f.contains("in progress"))
            assertTrue("the subtask's parent: \"$f\"", mentions(f, "paperwork"))
            assertTrue("the subtask's title highlight", compose.highlightedIn("dentist form", "dentist form").any { it.equals("dentist", ignoreCase = true) })

            val d = compose.resultFacts("Call dentist")
            assertTrue("the done task is marked done: \"$d\"", mentions(d, "done"))
            assertTrue("last year's day shows the year: \"$d\"", d.contains(lastYear.year.toString()))
            assertTrue("last year's day shows the date: \"$d\"", Regex("(^|\\D)10(\\D|$)").containsMatchIn(d))
            assertTrue("the done task's title highlight", compose.highlightedIn("Call dentist", "Call dentist").any { it.equals("dentist", ignoreCase = true) })

            val r = compose.resultFacts("Pay rent")
            assertTrue("this year's day shows its date: \"$r\"", Regex("(^|\\D)${near.dayOfMonth}(\\D|$)").containsMatchIn(r))
            assertFalse("this year's day shows the year: \"$r\"", r.contains(today.year.toString()))
            assertFalse("a near day reads as a relative word: \"$r\"", mentions(r, "today") || mentions(r, "tomorrow") || mentions(r, "yesterday"))
            assertTrue("the notes excerpt: \"$r\"", r.contains("ask the dentist"))
            val excerpt = compose.resultText("Pay rent", "ask the dentist").text
            assertFalse("the excerpt isn't one line: \"$excerpt\"", excerpt.contains('\n'))
            assertTrue("the excerpt's highlight", compose.highlightedIn("Pay rent", "the dentist").any { it.equals("dentist", ignoreCase = true) })
        }
    }

    // ---- Choosing a result ----

    // AC-11: from the day view on today, choosing a result 20 days ago closes search, shows that
    // day with the task's row in view, flashing.
    @Test
    fun ac11_chooseFromTheDayView() {
        val day = today.minusDays(20)
        val titles = fill("Before", 30, day) + "Dentist long ago"
        add("Dentist long ago", day)
        add("Today task")
        launch {
            // The open tasks of 20 days ago carry over to today, above "Today task": wait for the screen.
            waitForList()
            compose.openSearch()
            compose.search("dentist long")
            compose.waitForResult("Dentist long ago")
            compose.tapAndSeeFlash("Dentist long ago", titles, on = { compose.dateNames(day) }) { compose.tapResult("Dentist long ago") }
            assertFalse("search still open", compose.searchShown())
            compose.waitForDateNamed(day)
            assertEquals("the view", true, compose.modeSelected(ViewMode.DAY))
        }
    }

    // AC-12: from the week view on this week, choosing a result 5 weeks ahead closes search and
    // shows the week of that day, with the task's row in view in its day's section, flashing.
    @Test
    fun ac12_chooseFromTheWeekView() {
        val day = today.plusWeeks(5)
        val titles = fill("Later", 25, day) + "Dentist in five weeks"
        add("Dentist in five weeks", day)
        add("Today task")
        launch {
            compose.waitForRow("Today task")
            compose.showMode(ViewMode.WEEK)
            compose.waitFor("this week") { weekShown(mondayOf(today)) }
            compose.openSearch()
            compose.search("dentist in five")
            compose.waitForResult("Dentist in five weeks")
            compose.tapAndSeeFlash("Dentist in five weeks", titles, on = { weekShown(mondayOf(day)) }) { compose.tapResult("Dentist in five weeks") }
            assertFalse("search still open", compose.searchShown())
            assertEquals("the view", true, compose.modeSelected(ViewMode.WEEK))
            // In its day's section: the agenda's item for (day, task) exists (the section heading may be
            // scrolled off above a row deep in a long section, so it isn't read from the headings).
            val id = runBlocking { planner.everything().first { it.title == "Dentist in five weeks" }.id }
            val indexOf = compose.onNodeWithTagUnmerged(TodayTags.LIST).fetchSemanticsNode().config[SemanticsProperties.IndexForKey]
            assertTrue("the row's section is $day", indexOf(weekRowKey(day, id)) >= 0)
        }
    }

    // AC-13: with "show completed" off, choosing a done task shows and flashes its row while the
    // day's other done task stays hidden and the setting stays off; reopening search and choosing
    // a subtask of a collapsed parent shows it under its parent, flashing, with the parent's other
    // subtask hidden and its stored collapse unchanged; leaving the days and returning hides both.
    @Test
    fun ac13_revealsAHiddenDoneTaskAndACollapsedSubtask() {
        val d1 = today.plusDays(3)
        val d2 = today.plusDays(5)
        val (parent, known1, known2) = runBlocking {
            planner.addOnDay("Open one", d1)
            planner.complete(planner.addOnDay("Dentist done", d1).id)
            planner.complete(planner.addOnDay("Other done", d1).id)
            val p = planner.addOnDay("Paperwork", d2).id
            planner.addSub(p, "dentist form")
            planner.addSub(p, "tax form")
            planner.setCollapsed(p, true)
            Triple(p, listOf("Open one", "Dentist done", "Other done"), listOf("Paperwork", "dentist form", "tax form"))
        }
        add("Today task")
        launch {
            compose.waitForRow("Today task")
            val doneToggle = runCatching { compose.doneState() }.getOrNull()
            compose.openSearch()
            compose.search("dentist")
            compose.waitForResult("Dentist done")
            compose.tapAndSeeFlash("Dentist done", known1, on = { compose.dateNames(d1) }) { compose.tapResult("Dentist done") }
            compose.waitForRow("Open one")
            assertFalse("the day's other done task shows", compose.shows("Other done"))
            assertEquals("show completed", doneToggle, runCatching { compose.doneState() }.getOrNull())

            compose.openSearch()
            assertEquals("the kept query", "dentist", compose.searchQuery())
            compose.waitForResult("dentist form")
            compose.tapAndSeeFlash("dentist form", known2, on = { compose.dateNames(d2) }) { compose.tapResult("dentist form") }
            assertTrue("the parent shows", compose.shows("Paperwork"))
            assertFalse("the parent's other subtask shows", compose.shows("tax form"))
            assertEquals("the stored collapse", true, runBlocking { planner.stored(parent)?.collapsed })

            tapToday(TodayTags.NEXT_DAY)
            compose.waitForDateNamed(d2.plusDays(1))
            tapToday(TodayTags.PREV_DAY)
            compose.waitForDateNamed(d2)
            compose.waitForRow("Paperwork")
            compose.waitForIdle()
            assertFalse("back on the day: the subtask still shows", compose.shows("dentist form"))
            tapToday(TodayTags.PREV_DAY)
            compose.waitForDateNamed(d2.minusDays(1))
            tapToday(TodayTags.PREV_DAY)
            compose.waitForDateNamed(d1)
            compose.waitForRow("Open one")
            compose.waitForIdle()
            assertFalse("back on the day: the done task still shows", compose.shows("Dentist done"))
        }
    }

    // AC-16: a tap on the row a result revealed opens its task detail.
    @Test
    fun ac16_revealedRowOpensItsDetail() {
        val day = today.plusDays(7)
        val titles = fill("Filler", 20, day) + "Dentist row"
        add("Dentist row", day)
        launch {
            waitForList()
            compose.openSearch()
            compose.search("dentist row")
            compose.waitForResult("Dentist row")
            compose.tapAndSeeFlash("Dentist row", titles, on = { compose.dateNames(day) }) { compose.tapResult("Dentist row") }
            compose.openDetail("Dentist row", titles)
        }
    }

    // ---- Reopening ----

    // AC-14: after choosing a result, completing another match and adding "rent car", reopening
    // search shows "rent" again with the current results: "rent car" listed, the completed task in
    // the done section after the open ones.
    @Test
    fun ac14_reopenKeepsTheQueryRefreshed() {
        add("Pay rent")
        val van = add("Rent a van", today.plusDays(2))
        val known = listOf("Pay rent", "Rent a van", "rent car")
        launch {
            compose.waitForRow("Pay rent")
            compose.openSearch()
            compose.search("rent")
            compose.waitForResult("Rent a van")
            compose.tapResult("Pay rent")
            compose.waitForSearchClosed()

            runBlocking {
                planner.complete(van)
                planner.addOnDay("rent car", today.plusDays(1))
            }
            compose.openSearch()
            assertEquals("the reopened query", "rent", compose.searchQuery())
            compose.waitForResult("rent car")
            compose.waitFor("the completed task in the done section") { compose.resultTitles(known) == listOf("Pay rent", "rent car", "Rent a van") }
            assertTrue("the completed task's row is done: \"${compose.resultFacts("Rent a van")}\"", mentions(compose.resultFacts("Rent a van"), "done"))
        }
    }

    // AC-15: clearing the field shows the hint, and search opens empty afterwards.
    @Test
    fun ac15_clearShowsTheHint() {
        add("Pay rent")
        launch {
            compose.waitForRow("Pay rent")
            compose.openSearch()
            compose.search("rent")
            compose.waitForResult("Pay rent")
            compose.clickTag(SearchTags.CLEAR)
            compose.waitFor("the hint after clearing") { compose.hasTag(SearchTags.HINT) }
            assertEquals("the query after clearing", "", compose.searchQuery())
            assertTrue("result rows after clearing", compose.resultNodes().isEmpty())
            compose.closeSearch()
            compose.openSearch()
            assertEquals("the query reopened after clearing", "", compose.searchQuery())
            compose.waitFor("the hint reopened after clearing") { compose.hasTag(SearchTags.HINT) }
        }
    }

    // AC-15: the query is kept while the app runs (a new activity shows it) but nowhere a restart
    // would read it back: no preferences file holds it, and a new process (whose kept query starts
    // empty) opens search empty.
    @Test
    fun ac15_restartStartsEmpty() {
        add("Pay rentkept")
        launch {
            compose.waitForRow("Pay rentkept")
            compose.openSearch()
            compose.search("rentkept")
            compose.waitForResult("Pay rentkept")
            compose.closeSearch()
        }
        launch {
            compose.waitForRow("Pay rentkept")
            compose.openSearch()
            assertEquals("the query in a new activity of the same process", "rentkept", compose.searchQuery())
        }
        val prefs = File(context.dataDir, "shared_prefs").listFiles().orEmpty().filter { it.readText().contains("rentkept") }
        assertTrue("the query is stored in ${prefs.map { it.name }}", prefs.isEmpty())

        // A restart is a new process: its kept query starts empty.
        app().lastSearch.query = ""
        launch {
            compose.waitForRow("Pay rentkept")
            compose.openSearch()
            assertEquals("the query after a restart", "", compose.searchQuery())
            compose.waitFor("the hint after a restart") { compose.hasTag(SearchTags.HINT) }
        }
    }

    // ---- Gone or moved ----

    // AC-17: a result whose task was deleted (by another client) before the tap shows "Task no
    // longer exists", search stays open and the refreshed results no longer list it.
    @Test
    fun ac17_goneTaskStaysInSearch() {
        val x = add("Rent the van", today.plusDays(4))
        add("Rent a bike", today.plusDays(2))
        launch {
            waitForList()
            compose.openSearch()
            compose.search("rent")
            compose.waitForResult("Rent the van")
            compose.waitForResult("Rent a bike")
            runBlocking { planner.delete(x) }
            compose.tapResult("Rent the van")
            compose.waitFor("the message \"Task no longer exists\"") { norm(compose.screenText()).contains("task no longer exists") }
            assertTrue("search closed on a gone result", compose.searchShown())
            compose.waitForResult("Rent the van", shown = false)
            compose.waitForResult("Rent a bike")
        }
    }

    // AC-17: a result whose task moved to another day (by another client) before the tap shows the
    // task on its current day, flashing.
    @Test
    fun ac17_movedTaskShowsOnItsCurrentDay() {
        val y = add("Rent a bike", today.plusDays(2))
        val moved = today.plusDays(6)
        val titles = fill("Other", 20, moved) + "Rent a bike"
        val last = runBlocking { planner.everything().first { it.title == titles[19] }.id }
        launch {
            waitForList()
            compose.openSearch()
            compose.search("rent a bike")
            compose.waitForResult("Rent a bike")
            // Moved by another client to the end of that day (a move onto a day with tasks names its neighbour).
            runBlocking {
                planner.moveTask(MoveTaskRequest.newBuilder().setClientId(OTHER).setTaskId(y).setDay(day(6)).setAfterTaskId(last).build()).getOrThrow()
            }
            compose.tapAndSeeFlash("Rent a bike", titles, on = { compose.dateNames(moved) }) { compose.tapResult("Rent a bike") }
            assertFalse("search still open", compose.searchShown())
        }
    }
}

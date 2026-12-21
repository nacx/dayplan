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

import androidx.lifecycle.viewModelScope
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.core.ReminderNoteKind.MAY_BE_LATE
import dev.nacx.dayplan.core.ReminderNoteKind.NOTIFICATIONS_OFF
import dev.nacx.dayplan.core.ReminderStatus
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.DayCounts
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import dev.nacx.dayplan.shell.shouldAskNotifications
import dev.nacx.dayplan.ui.lateText
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.DayOfWeek
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.TextStyle
import java.util.Collections
import java.util.Locale
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * Acceptance tests of Today's side of reminders on the JVM (README: test/acceptance/android-alarms):
 * the quiet notes (which shows, and the "once per condition" dismissal), the notification
 * permission rule, the late text, and where a tapped reminder scrolls to.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class ReminderNoteTest {
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val vms = mutableListOf<TodayViewModel>()
    private val collectors = mutableListOf<Job>()

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        collectors.forEach { it.cancel() }
        vms.forEach { it.viewModelScope.cancel() }
        scope.cancel()
        runBlocking(main) {}
        Dispatchers.resetMain()
        main.close()
    }

    private val t: Instant = Instant.parse("2026-12-01T15:04:00Z")
    private val none = emptySet<ReminderNoteKind>()

    // ---- AC-12, AC-13: which note shows ----

    // AC-12: notifications off with an active reminder → the "won't notify" note; with no active reminder, none.
    @Test
    fun ac12_theNotificationsOffNote() {
        assertEquals(NOTIFICATIONS_OFF, noteFor(t, notificationsOn = false, canExact = true, dismissed = none))
        assertNull("no active reminder, no note", noteFor(null, notificationsOn = false, canExact = true, dismissed = none))
        assertNull("allowed, exact: no note", noteFor(t, notificationsOn = true, canExact = true, dismissed = none))
    }

    // AC-13: exact wake-ups not allowed (notifications allowed) with an active reminder → the "may be late" note; none without one.
    @Test
    fun ac13_theMayBeLateNote() {
        assertEquals(MAY_BE_LATE, noteFor(t, notificationsOn = true, canExact = false, dismissed = none))
        assertNull("no active reminder, no note", noteFor(null, notificationsOn = true, canExact = false, dismissed = none))
    }

    // AC-12, AC-13: when both apply, "won't notify" wins (a late notification can't help if none shows).
    @Test
    fun ac12_notificationsOffWinsOverMayBeLate() {
        assertEquals(NOTIFICATIONS_OFF, noteFor(t, notificationsOn = false, canExact = false, dismissed = none))
    }

    // AC-12, AC-13: a dismissed note stays hidden while its condition holds (shown once).
    @Test
    fun ac12_aDismissedNoteStaysHidden() {
        assertNull(noteFor(t, notificationsOn = false, canExact = true, dismissed = setOf(NOTIFICATIONS_OFF)))
        assertNull(noteFor(t, notificationsOn = true, canExact = false, dismissed = setOf(MAY_BE_LATE)))
    }

    // AC-12, AC-13: a dismissal is cleared once its problem clears (so the note returns if the problem does); one whose problem holds is kept.
    @Test
    fun ac12_dismissalsClearWithTheirProblem() {
        val both = setOf(NOTIFICATIONS_OFF, MAY_BE_LATE)
        assertEquals("notifications back on, exact still off", setOf(NOTIFICATIONS_OFF), clearedDismissals(t, notificationsOn = true, canExact = false, dismissed = both))
        assertEquals("exact access back, notifications still off", setOf(MAY_BE_LATE), clearedDismissals(t, notificationsOn = false, canExact = true, dismissed = both))
        assertEquals("both fixed", both, clearedDismissals(t, notificationsOn = true, canExact = true, dismissed = both))
        assertEquals("both problems hold", none, clearedDismissals(t, notificationsOn = false, canExact = false, dismissed = both))
        assertEquals("nothing dismissed", none, clearedDismissals(t, notificationsOn = true, canExact = true, dismissed = none))
    }

    // ---- AC-11: the notification permission prompt ----

    // AC-11: asked only on Android 13+, not granted, never asked before, and once the core has an active reminder.
    @Test
    fun ac11_shouldAskNotifications() {
        assertTrue("13+, never asked, a reminder", shouldAskNotifications(sdk = 33, granted = false, asked = false, next = t))
        assertTrue("on 37 too", shouldAskNotifications(sdk = 37, granted = false, asked = false, next = t))
        assertFalse("no active reminder", shouldAskNotifications(sdk = 33, granted = false, asked = false, next = null))
        assertFalse("asked before (denied): never again", shouldAskNotifications(sdk = 33, granted = false, asked = true, next = t))
        assertFalse("already granted", shouldAskNotifications(sdk = 33, granted = true, asked = false, next = t))
        assertFalse("Android 12 asks nothing", shouldAskNotifications(sdk = 32, granted = false, asked = false, next = t))
        assertFalse("Android 8 asks nothing", shouldAskNotifications(sdk = 26, granted = false, asked = false, next = t))
    }

    // ---- AC-6: the late text ----

    // AC-6: empty when on time; "Was due HH:MM" when late on the same local day; "Was due Ddd HH:MM" when late from an earlier day (24 h, the locale's weekday).
    @Test
    fun ac6_lateText() {
        val utc = ZoneOffset.UTC
        val en = Locale.ENGLISH
        val remindAt = Instant.parse("2026-12-07T15:04:00Z") // a Monday
        assertEquals("on time", "", lateText(remindAt, late = false, now = remindAt, zone = utc, locale = en))
        assertEquals("not late, even later", "", lateText(remindAt, late = false, now = remindAt.plusSeconds(30), zone = utc, locale = en))
        assertEquals("late today", "Was due 15:04", lateText(remindAt, late = true, now = Instant.parse("2026-12-07T18:00:00Z"), zone = utc, locale = en))
        assertEquals("late from yesterday", "Was due Mon 15:04", lateText(remindAt, late = true, now = Instant.parse("2026-12-08T08:00:00Z"), zone = utc, locale = en))
        assertEquals("late from last week", "Was due Mon 15:04", lateText(remindAt, late = true, now = Instant.parse("2026-12-14T08:00:00Z"), zone = utc, locale = en))
        assertEquals("24 h, two digits", "Was due 09:05", lateText(Instant.parse("2026-12-07T09:05:00Z"), late = true, now = Instant.parse("2026-12-07T10:00:00Z"), zone = utc, locale = en))
    }

    // AC-6 (time-zone change): "today" and the time are read in the zone at that moment.
    @Test
    fun ac6_lateTextUsesTheZoneNow() {
        val remindAt = Instant.parse("2026-12-07T23:30:00Z") // Mon 23:30 UTC, Tue 00:30 in Madrid
        val now = Instant.parse("2026-12-08T00:10:00Z") // Tue 00:10 UTC, Tue 01:10 in Madrid
        assertEquals("Was due Mon 23:30", lateText(remindAt, late = true, now = now, zone = ZoneOffset.UTC, locale = Locale.ENGLISH))
        assertEquals("Was due 00:30", lateText(remindAt, late = true, now = now, zone = ZoneId.of("Europe/Madrid"), locale = Locale.ENGLISH))
    }

    // AC-6: an earlier day's weekday is the locale's short name.
    @Test
    fun ac6_lateTextWeekdayFollowsTheLocale() {
        val es = Locale.forLanguageTag("es-ES")
        val remindAt = Instant.parse("2026-12-07T15:04:00Z")
        val text = lateText(remindAt, late = true, now = Instant.parse("2026-12-08T08:00:00Z"), zone = ZoneOffset.UTC, locale = es)
        val weekday = DayOfWeek.MONDAY.getDisplayName(TextStyle.SHORT, es).trimEnd('.')
        assertTrue("\"$text\" lacks Spanish Monday \"$weekday\" and 15:04", text.contains(weekday) && text.endsWith("15:04"))
        assertFalse("\"$text\" uses the English weekday", text.contains("Mon"))
    }

    // ---- The Today view model: the note in the state, and the reveal index ----

    /** A [ReminderStatus] the test sets. */
    private class Status(next: Instant?, @Volatile var on: Boolean, @Volatile var exact: Boolean) : ReminderStatus {
        override val next = MutableStateFlow(next)
        override fun notificationsOn(): Boolean = on
        override fun canExact(): Boolean = exact
    }

    /** One WatchDay stream: the test sends views. */
    private class DayStream(private val listener: TransportListener) {
        private val headersSent = CountDownLatch(1)

        init {
            Thread {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
            }.start()
        }

        fun send(view: WatchDayResponse) {
            headersSent.await(5, TimeUnit.SECONDS)
            listener.onData(envelope(view))
        }
    }

    private class FakeCore {
        val streams: MutableList<DayStream> = Collections.synchronizedList(mutableListOf())
        val transport = FakeTransport(stream = { path, l ->
            if (path.endsWith("/WatchDay")) streams += DayStream(l)
            StreamHandle {}
        })

        /** The [n]th WatchDay stream (1-based), once open. */
        fun stream(n: Int = 1): DayStream {
            val deadline = System.currentTimeMillis() + 10_000
            while (streams.size < n) {
                if (System.currentTimeMillis() > deadline) fail("WatchDay stream $n never opened")
                Thread.sleep(5)
            }
            return streams[n - 1]
        }
    }

    private val dec1 = LocalDate.of(2026, 12, 1)
    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)

    private fun vm(core: FakeCore, status: ReminderStatus, prefs: FakePrefs = FakePrefs()): TodayViewModel {
        val holder = CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, FakeHandle()) }
            .also { it.ensureOpen() }
        val vm = TodayViewModel(holder, prefs, fixed, status = status).also { vms += it }
        collectors += scope.launch { vm.state.collect {} }
        return vm
    }

    private suspend fun TodayViewModel.await(what: String, timeoutMs: Long = 10_000, ok: (TodayUiState.Ready) -> Boolean): TodayUiState.Ready =
        try {
            withTimeout(timeoutMs) { state.first { it is TodayUiState.Ready && ok(it) } } as TodayUiState.Ready
        } catch (e: Exception) {
            throw AssertionError("$what: never reached; the state is ${state.value}", e)
        }

    private fun task(id: String, collapsed: Boolean = false, parent: String = "") =
        Task.newBuilder().setId(id).setTitle(id).setCollapsed(collapsed).setParentId(parent).build()

    private fun entry(t: Task, subs: List<Task> = emptyList()) =
        DayTask.newBuilder().setTask(t).addAllSubtasks(subs.map { DayTask.newBuilder().setTask(it).build() }).build()

    private fun view(vararg entries: DayTask) =
        WatchDayResponse.newBuilder()
            .setDay(com.google.type.Date.newBuilder().setYear(dec1.year).setMonth(dec1.monthValue).setDay(dec1.dayOfMonth))
            .setRevision(1).addAllTasks(entries.toList()).setCounts(DayCounts.newBuilder().setOpen(entries.size)).build()

    // AC-12: with notifications off and an active reminder, Today's state carries the "won't notify" note; dismissing hides it and stores the dismissal; it stays hidden while notifications are off.
    @Test
    fun ac12_todayShowsTheNoteOnceUntilDismissed() = runBlocking<Unit> {
        val core = FakeCore()
        val status = Status(t, on = false, exact = true)
        val prefs = FakePrefs()
        val vm = vm(core, status, prefs)
        core.stream().send(view(entry(task("A"))))
        vm.await("the note shows") { it.reminderNote == NOTIFICATIONS_OFF }

        vm.dismissReminderNote()
        vm.await("the note hides once dismissed") { it.reminderNote == null }
        withTimeout(5_000) { prefs.dismissed.first { NOTIFICATIONS_OFF in it } }

        core.stream().send(view(entry(task("A")), entry(task("B"))))
        vm.await("a new view, still no note") { s -> s.rows.size == 2 && s.reminderNote == null }
        val again = vm(core, status, prefs)
        core.stream(2).send(view(entry(task("A"))))
        again.await("a new screen (relaunch)") { s -> s.rows.size == 1 }
        Thread.sleep(300)
        assertNull("a relaunch shows the dismissed note again", (again.state.value as TodayUiState.Ready).reminderNote)
    }

    // AC-12: allowed again (re-read on resume) → no note and the dismissal is cleared, so turning notifications off again shows the note again.
    @Test
    fun ac12_theNoteReturnsWhenTheProblemReturns() = runBlocking<Unit> {
        val core = FakeCore()
        val status = Status(t, on = false, exact = true)
        val prefs = FakePrefs()
        prefs.dismissed.value = setOf(NOTIFICATIONS_OFF)
        val vm = vm(core, status, prefs)
        core.stream().send(view(entry(task("A"))))
        vm.await("dismissed: no note") { it.reminderNote == null }

        status.on = true
        vm.refreshAccess()
        withTimeout(5_000) { prefs.dismissed.first { NOTIFICATIONS_OFF !in it } }
        status.on = false
        vm.refreshAccess()
        vm.await("off again: the note returns") { it.reminderNote == NOTIFICATIONS_OFF }
    }

    // AC-12: the note follows the core's next reminder: none while there is no active reminder, shown once one appears.
    @Test
    fun ac12_theNoteNeedsAnActiveReminder() = runBlocking<Unit> {
        val core = FakeCore()
        val status = Status(null, on = false, exact = true)
        val vm = vm(core, status)
        core.stream().send(view(entry(task("A"))))
        vm.await("no reminder: no note") { it.rows.size == 1 && it.reminderNote == null }
        status.next.value = t
        vm.await("a reminder appears: the note") { it.reminderNote == NOTIFICATIONS_OFF }
    }

    // AC-13: exact wake-ups not allowed → the "may be late" note in Today's state; dismissible once.
    @Test
    fun ac13_todayShowsTheMayBeLateNote() = runBlocking<Unit> {
        val core = FakeCore()
        val prefs = FakePrefs()
        val vm = vm(core, Status(t, on = true, exact = false), prefs)
        core.stream().send(view(entry(task("A"))))
        vm.await("the note shows") { it.reminderNote == MAY_BE_LATE }
        vm.dismissReminderNote()
        vm.await("dismissed") { it.reminderNote == null }
        withTimeout(5_000) { prefs.dismissed.first { MAY_BE_LATE in it } }
    }

    // AC-10: a tapped reminder scrolls to its row's index; to its parent's row for a subtask of a collapsed parent; a visible subtask to its own row; a task not on Today to nothing.
    @Test
    fun ac10_revealIndex() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core, Status(null, on = true, exact = true))
        core.stream().send(
            view(
                entry(task("A")),
                entry(task("B")),
                entry(task("P", collapsed = true), listOf(task("S1", parent = "P"))),
                entry(task("Q"), listOf(task("S2", parent = "Q"))),
                entry(task("C")),
            ),
        )
        val s = vm.await("the rows") { it.rows.map { r -> r.id } == listOf("A", "B", "P", "Q", "S2", "C") }
        val index = s.rows.map { it.id }
        assertEquals("a top-level row", index.indexOf("C"), vm.revealIndex("C"))
        assertEquals("the first row", 0, vm.revealIndex("A"))
        assertEquals("a visible subtask's own row", index.indexOf("S2"), vm.revealIndex("S2"))
        assertEquals("a subtask of a collapsed parent: the parent's row", index.indexOf("P"), vm.revealIndex("S1"))
        assertNull("not on Today", vm.revealIndex("Z"))
        assertEquals("the collapse is unchanged", listOf("A", "B", "P", "Q", "S2", "C"), vm.state.value.let { (it as TodayUiState.Ready).rows.map { r -> r.id } })
    }
}

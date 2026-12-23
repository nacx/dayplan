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

import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performTextReplacement
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.remind.SystemUi
import dev.nacx.dayplan.remind.armed
import dev.nacx.dayplan.remind.clearNotifications
import dev.nacx.dayplan.remind.finishActivities
import dev.nacx.dayplan.remind.grantNotifications
import dev.nacx.dayplan.remind.minuteAhead
import dev.nacx.dayplan.remind.reminderOf
import dev.nacx.dayplan.remind.shown
import dev.nacx.dayplan.remind.sleepUntil
import dev.nacx.dayplan.remind.waitArmed
import dev.nacx.dayplan.remind.waitShown
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.temporal.ChronoUnit

/**
 * The detail's Reminder section on the device (README: test/acceptance/android-details): presets,
 * the custom date and time, removal, the wake-up and notification it arms, and a notification tap
 * over an open detail. Notifications are granted (the denied path is remind/AccessDetailsTest).
 * Times are the device's: the presets' instants come from the bridge (Go's rule, checked with the
 * spec's clock in the Go acceptance tests).
 */
@RunWith(AndroidJUnit4::class)
class DetailsReminderTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface
    private val zone: ZoneId get() = ZoneId.systemDefault()

    @Before
    fun setUp() {
        grantNotifications()
        planner = runBlocking { awaitReady().planner.also { it.freshStart() } }
        clearNotifications()
    }

    @After
    fun tearDown() {
        finishActivities()
        clearNotifications()
        clearPrefs()
    }

    private fun launch(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private fun add(title: String): String = runBlocking { planner.addOnDay(title, LocalDate.now()).id }

    private fun reminder(id: String): Instant? = runBlocking { planner.reminderOf(id) }

    private fun hhmm(at: Instant): String = at.atZone(zone).toLocalTime().toString().take(5)

    // AC-15: the Reminder editor offers In 1 hour, Later today (only before 17:00), Tomorrow and Next
    // week, each with its time (the bridge's instants); Tomorrow picked sets tomorrow 09:00, the
    // detail reads it, the row shows its chip, and the editor closes.
    @Test
    fun ac15_reminderPresets() {
        val id = add("T")
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.waitFor("\"No reminder\"") { compose.textIn(DetailTags.REMINDER).contains("no reminder") }
            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            val presets = runBlocking { awaitReady() }.handle.reminderPresets(System.currentTimeMillis(), zone.id)
            val offered = mapOf("HOUR" to presets.hour, "LATER" to presets.laterToday, "TOMORROW" to presets.tomorrow, "WEEK" to presets.nextWeek)
            for ((kind, ms) in offered) {
                if (ms == null) {
                    assertFalse("$kind is offered though Go's rule leaves it out", compose.hasTag(DetailTags.preset(kind)))
                } else {
                    assertTrue("$kind isn't offered", compose.hasTag(DetailTags.preset(kind)))
                    val time = hhmm(Instant.ofEpochMilli(ms))
                    assertTrue("$kind doesn't show $time: ${compose.textIn(DetailTags.preset(kind))}", compose.textIn(DetailTags.preset(kind)).contains(time))
                }
            }
            val beforeFive = LocalTime.now(zone).isBefore(LocalTime.of(17, 0))
            assertEquals("Later today offered (now ${LocalTime.now(zone)})", beforeFive, compose.hasTag(DetailTags.preset("LATER")))

            compose.tapTag(DetailTags.preset("TOMORROW"))
            val tomorrow = LocalDate.now(zone).plusDays(1).atTime(9, 0).atZone(zone).toInstant()
            compose.waitFor("the reminder stored at tomorrow 09:00") { reminder(id) == tomorrow }
            compose.waitFor("the editor closed") { !compose.hasTag(DetailTags.preset("TOMORROW")) }
            compose.waitFor("the detail reads 09:00") { compose.textIn(DetailTags.REMINDER).contains("09:00") }
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("the row's reminder chip") { compose.facts("T", listOf("T")).contains("09:00") }
        }
    }

    // AC-16: with a reminder tomorrow at 09:00 the custom time starts at 09:00; +15 then Set changes
    // it to 09:15; a time before now today keeps Set disabled with the "time is in the past" hint;
    // Remove reminder clears it and the row's chip; a completed task's Reminder is read-only.
    @Test
    fun ac16_customReminderChangeAndRemove() {
        val id = add("T")
        val done = add("Done")
        val tomorrow = LocalDate.now(zone).plusDays(1)
        runBlocking {
            planner.setReminder(id, tomorrow.atTime(9, 0).atZone(zone).toInstant())
            planner.complete(done)
        }
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_TIME)
            assertEquals("the custom time's start", "09:00", compose.timeIn(DetailTags.REMINDER_TIME))
            compose.tapTag(DetailTags.REMINDER_LATER)
            compose.waitFor("09:15") { compose.timeIn(DetailTags.REMINDER_TIME) == "09:15" }
            if (compose.cellShown(tomorrow)) compose.tapCell(tomorrow)
            assertTrue("Set is disabled for a future time", compose.enabled(DetailTags.REMINDER_SET))
            compose.tapTag(DetailTags.REMINDER_SET)
            compose.waitFor("the reminder at 09:15 tomorrow") { reminder(id) == tomorrow.atTime(9, 15).atZone(zone).toInstant() }

            val now = LocalTime.now(zone)
            if (now.isAfter(LocalTime.of(0, 20))) {
                compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_TIME)
                compose.waitFor("today in the grid") { compose.cellShown(LocalDate.now(zone)) }
                compose.tapCell(LocalDate.now(zone))
                repeat(100) { if (compose.timeIn(DetailTags.REMINDER_TIME) != "00:00") compose.tapTag(DetailTags.REMINDER_EARLIER) }
                assertEquals("the time stepped down to 00:00", "00:00", compose.timeIn(DetailTags.REMINDER_TIME))
                assertFalse("Set is enabled for a past time", compose.enabled(DetailTags.REMINDER_SET))
                assertTrue("no \"time is in the past\" hint", compose.hasTag(DetailTags.REMINDER_PAST))
            }

            compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_REMOVE)
            compose.tapTag(DetailTags.REMINDER_REMOVE)
            compose.waitFor("no reminder stored") { reminder(id) == null }
            compose.waitFor("\"No reminder\"") { compose.textIn(DetailTags.REMINDER).contains("no reminder") }
            while (compose.detailShown()) {
                pressBack()
                compose.waitForIdle()
            }
            compose.waitFor("the row's chip gone") { !compose.facts("T", listOf("T")).contains("09:15") }

            compose.tapDone()
            compose.waitForRow("Done")
            compose.openDetail("Done", listOf("T", "Done"))
            runCatching { compose.tapTag(DetailTags.REMINDER) }
            compose.waitForIdle()
            assertFalse(
                "a completed task's Reminder is editable",
                listOf("HOUR", "LATER", "TOMORROW", "WEEK").any { compose.hasTag(DetailTags.preset(it)) } || compose.hasTag(DetailTags.REMINDER_SET),
            )
        }
    }

    // AC-17: with notifications already granted, setting a reminder in the detail shows no prompt.
    @Test
    fun ac17_noPromptWhenGranted() {
        add("T")
        launch {
            compose.waitForRow("T")
            compose.openDetail("T", listOf("T"))
            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            compose.tapTag(DetailTags.preset("TOMORROW"))
            val deadline = System.currentTimeMillis() + 3_000
            while (System.currentTimeMillis() < deadline) {
                compose.waitForIdle()
                assertFalse("the notification prompt showed with notifications granted", SystemUi.permissionDialogShown())
                Thread.sleep(200)
            }
        }
    }

    // AC-18: a reminder set two minutes ahead in the detail (the custom time; the next reachable
    // quarter hour when the time only steps by 15 minutes) re-arms the wake-up for it and its
    // notification shows at that minute.
    @Test
    fun ac18_aReminderSetInTheDetailNotifies() {
        val id = add("Notify me")
        lateinit var at: Instant
        launch {
            compose.waitForRow("Notify me")
            compose.openDetail("Notify me", listOf("Notify me"))
            compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_TIME)
            at = reachableAhead(compose.hasField(DetailTags.REMINDER_TIME))
            assumeTrue("the reminder minute is tomorrow", at.atZone(zone).toLocalDate() == LocalDate.now(zone))
            setCustom(at)
            compose.waitFor("the reminder stored") { reminder(id) == at }
            waitArmed("the wake-up re-armed for it") { it != null && it.at == at }
        }
        sleepUntil(at)
        waitShown("the notification at its minute", id, 60_000)
    }

    // AC-18: a reminder removed before its minute arms nothing for it and never notifies.
    @Test
    fun ac18_aRemovedReminderDoesntNotify() {
        val id = add("Never mind")
        val at = minuteAhead()
        runBlocking { planner.setReminder(id, at) }
        waitArmed("armed for the reminder") { it != null && it.at == at }
        launch {
            compose.waitForRow("Never mind")
            compose.openDetail("Never mind", listOf("Never mind"))
            compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_REMOVE)
            compose.tapTag(DetailTags.REMINDER_REMOVE)
            compose.waitFor("no reminder stored") { reminder(id) == null }
            waitArmed("nothing armed for it") { it == null || it.at != at }
        }
        sleepUntil(at.plusSeconds(65))
        assertNull("a removed reminder notified", shown(id))
        assertNull("still armed", armed()?.takeIf { it.at == at })
    }

    // AC-22: with T's detail open, a tap on S's reminder notification closes the detail and reveals S
    // on Today.
    @Test
    fun ac22_aNotificationTapClosesTheDetail() {
        add("T")
        val s = add("Sierra")
        val at = minuteAhead()
        runBlocking { planner.setReminder(s, at) }
        launch {
            compose.waitForRow("Sierra")
            compose.openDetail("T", listOf("T", "Sierra"))
            sleepUntil(at)
            waitShown("Sierra's notification", s, 60_000)
            SystemUi.tapNotification("Sierra")
            compose.waitForDetailClosed()
            compose.waitForRow("Sierra")
        }
    }

    /**
     * Sets a custom reminder at [at] (today) in the open detail: the date cell, then the time, then
     * Set. The time is typed when the field takes text; otherwise it is reached by ±15 steps, so
     * [at] must then be on a quarter hour.
     */
    private fun setCustom(at: Instant) {
        val local = at.atZone(zone)
        compose.unfold(DetailTags.REMINDER, DetailTags.REMINDER_TIME)
        if (compose.cellShown(local.toLocalDate())) compose.tapCell(local.toLocalDate())
        val want = local.toLocalTime().truncatedTo(ChronoUnit.MINUTES).toString().take(5)
        if (compose.hasField(DetailTags.REMINDER_TIME)) {
            compose.field(DetailTags.REMINDER_TIME).performTextReplacement(want)
        } else {
            repeat(96) {
                val shown = compose.timeIn(DetailTags.REMINDER_TIME) ?: throw AssertionError("the custom time shows no HH:MM")
                if (shown == want) return@repeat
                compose.tapTag(if (shown < want) DetailTags.REMINDER_LATER else DetailTags.REMINDER_EARLIER)
                compose.waitForIdle()
            }
        }
        compose.waitFor("the custom time $want") { compose.timeIn(DetailTags.REMINDER_TIME) == want }
        compose.tapTag(DetailTags.REMINDER_SET)
    }

    /**
     * The next reminder minute at least 2 minutes ahead that the custom time can reach: [minuteAhead]
     * when the time field takes text, else the next quarter hour from then (up to 17 minutes ahead).
     */
    private fun reachableAhead(typed: Boolean): Instant {
        val at = minuteAhead()
        if (typed) return at
        val local = at.atZone(zone)
        val q = (local.minute + 14) / 15 * 15
        return local.withMinute(0).plusMinutes(q.toLong()).toInstant()
    }
}

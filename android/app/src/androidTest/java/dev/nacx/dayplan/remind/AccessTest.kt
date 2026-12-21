/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan.remind

import android.os.Build
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.add
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.TodayTags
import dev.nacx.dayplan.today.clearPrefs
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.hasTag
import dev.nacx.dayplan.today.norm
import dev.nacx.dayplan.today.onNodeWithTagUnmerged
import dev.nacx.dayplan.today.waitFor
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.FixMethodOrder
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.junit.runners.MethodSorters
import java.time.Instant
import java.time.temporal.ChronoUnit
import java.util.UUID

/**
 * Notification and exact-alarm access on the device (README: test/acceptance/android-alarms,
 * AC-11, AC-12, AC-13): the notification prompt asked once when a reminder matters, and the quiet
 * notes when reminders can't notify or may be late.
 *
 * Revoking a runtime permission kills the app's process (and so the instrumentation), so these
 * tests need notifications **not granted** when they start: a fresh install, before any test
 * grants them. The class is named to sort first in `remind/` (instrumentation runs classes in dex
 * order, alphabetical), and its methods run in name order: AC-11 denies the prompt, AC-12 starts
 * from that denial and ends by granting, AC-13 needs them granted. Run it alone with
 * `-Pandroid.testInstrumentationRunnerArguments.class=dev.nacx.dayplan.remind.AccessTest` after a
 * reinstall if another test granted notifications first.
 */
@RunWith(AndroidJUnit4::class)
@FixMethodOrder(MethodSorters.NAME_ASCENDING)
class AccessTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun setUp() {
        planner = runBlocking {
            val ready = awaitReady()
            ready.sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
            ready.planner.also { it.freshStart() }
        }
        clearNotifications()
    }

    @After
    fun tearDown() {
        finishActivities()
        clearNotifications()
        clearPrefs()
    }

    private fun unique(prefix: String) = prefix + " " + UUID.randomUUID().toString().take(6)

    private fun showToday(block: (ActivityScenario<MainActivity>) -> Unit) =
        ActivityScenario.launch(MainActivity::class.java).use { block(it) }

    private fun waitForToday() =
        compose.waitFor("Today") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }

    /**
     * Waits for Today, denying the notification prompt if it shows (fresh prefs mean "never asked",
     * so the app asks when a reminder is active; the system dialog covers Today until answered).
     */
    private fun waitForTodayDenyingThePrompt() {
        val deadline = System.currentTimeMillis() + 15_000
        while (true) {
            if (SystemUi.permissionDialogShown()) SystemUi.denyPermission()
            val shown = runCatching { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
            if (shown && !SystemUi.permissionDialogShown()) return
            if (System.currentTimeMillis() > deadline) throw AssertionError("Today didn't show within 15 s (prompt showing: ${SystemUi.permissionDialogShown()})")
            Thread.sleep(200)
        }
    }

    /** Fails unless notifications are not granted (see the class comment). */
    private fun wantNotGranted() {
        assertFalse(
            "fixture: notifications are already granted; revoking them would kill the instrumentation. Run AccessTest on a fresh install, before any test grants notifications",
            notificationsGranted(),
        )
    }

    /**
     * Polls [ok] every 100 ms while letting Compose run (the empty rule's frame clock only moves when
     * the test syncs with it, so the app's effects, like the prompt, wouldn't run in a sleep loop).
     */
    private fun uiWaitUntil(what: String, timeoutMs: Long, ok: () -> Boolean) {
        val deadline = System.currentTimeMillis() + timeoutMs
        while (true) {
            compose.waitForIdle()
            if (ok()) return
            if (System.currentTimeMillis() > deadline) throw AssertionError("$what (waited $timeoutMs ms)")
            Thread.sleep(100)
        }
    }

    /** No permission prompt shows for [ms], with Compose running meanwhile. */
    private fun noPromptFor(what: String, ms: Long = 3_000) {
        val deadline = System.currentTimeMillis() + ms
        while (System.currentTimeMillis() < deadline) {
            compose.waitForIdle()
            assertFalse("$what: the notification prompt showed", SystemUi.permissionDialogShown())
            Thread.sleep(200)
        }
    }

    /** Every text of the reminder note card, normalized; null when no card shows. */
    private fun noteText(): String? {
        val nodes = compose.onAllNodes(hasTestTag(TodayTags.REMINDER_NOTE) or hasAnyAncestor(hasTestTag(TodayTags.REMINDER_NOTE)), useUnmergedTree = true)
            .fetchSemanticsNodes()
        if (nodes.isEmpty()) return null
        return norm(
            nodes.flatMap { n ->
                n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { t -> t.text } +
                    n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty()
            }.distinct().joinToString(" "),
        )
    }

    // AC-11: on Android 13+, with notifications never asked: nothing is asked while the core has no
    // active reminder; when one appears the system prompt shows once; after a denial it never shows
    // again (another reminder, a later launch). On Android 12 and below nothing is asked.
    @Test
    fun ac11_theNotificationPromptIsAskedOnceWhenAReminderMatters() {
        // AC-11: asked once, in the foreground, when a reminder first matters; never again after a denial.
        val id = runBlocking { planner.add(unique("Prompt")).id }
        val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(1, ChronoUnit.HOURS)
        if (Build.VERSION.SDK_INT < 33) {
            runBlocking { planner.setReminder(id, t) }
            showToday {
                waitForToday()
                noPromptFor("Android ${Build.VERSION.SDK_INT}")
            }
            return
        }
        wantNotGranted()
        // Never asked, for the system too (a denial from an earlier run would hide the prompt).
        shell("pm clear-permission-flags ${context.packageName} android.permission.POST_NOTIFICATIONS user-set user-fixed")
        showToday {
            waitForToday()
            noPromptFor("no active reminder")

            runBlocking { planner.setReminder(id, t) }
            uiWaitUntil("the notification prompt when a reminder appears", 10_000) { SystemUi.permissionDialogShown() }
            SystemUi.denyPermission()
            uiWaitUntil("the prompt gone after the denial", 5_000) { !SystemUi.permissionDialogShown() }
            assertTrue("the app didn't record that it asked", runBlocking { app().prefs.notificationsAsked.first() })

            val other = runBlocking { planner.add(unique("Another")).id }
            runBlocking { planner.setReminder(other, t.plus(1, ChronoUnit.HOURS)) }
            noPromptFor("another reminder after the denial")
        }
        showToday {
            waitForToday()
            noPromptFor("a later launch after the denial")
        }
    }

    // AC-12: with notifications not allowed and a reminder at T: Today shows the "won't notify" note
    // once, with Settings opening the app's notification settings; nothing is armed; when T passes
    // nothing shows and the reminder isn't consumed. Allowed again and the app runs: the wake-up is
    // armed and the overdue reminder shows as late.
    @Test
    fun ac12_notificationsOffArmNothingConsumeNothingAndShowOneNote() {
        // AC-12: denied → no notification, not consumed, one quiet note with a way to the settings; allowed again → shown late.
        assumeTrue("Android 12 and below turn notifications off only in Settings (a human check)", Build.VERSION.SDK_INT >= 33)
        wantNotGranted()
        val t = minuteAhead()
        val id = runBlocking { planner.add(unique("Muted")).id.also { planner.setReminder(it, t) } }

        showToday {
            waitForTodayDenyingThePrompt()
            compose.waitFor("the \"won't notify\" note") { noteText()?.contains("reminders won't notify here") == true }
            assertTrue("the note's action reads Settings: ${noteText()}", noteText()!!.contains("settings"))
            waitArmed("nothing armed with notifications off") { it == null }

            compose.onNodeWithTagUnmerged(TodayTags.NOTE_ACTION).performSemanticsAction(SemanticsActions.OnClick)
            waitUntil("the app's notification settings open", 10_000) { topResumedPackage()?.contains("settings") == true }
            // Back from another app's window: the instrumentation can't inject into it, the shell can.
            val deadline = System.currentTimeMillis() + 10_000
            while (topResumedPackage() != context.packageName) {
                if (System.currentTimeMillis() > deadline) throw AssertionError("back in the app: ${topResumedPackage()} is on top")
                shell("input keyevent KEYCODE_BACK")
                // One Back at a time: wait for it to land before sending another, which would leave the app.
                val landed = System.currentTimeMillis() + 3_000
                while (topResumedPackage()?.contains("settings") == true && System.currentTimeMillis() < landed) Thread.sleep(200)
            }

            compose.waitFor("the note after Settings") { compose.hasTag(TodayTags.REMINDER_NOTE) }
            compose.onNodeWithTagUnmerged(TodayTags.NOTE_DISMISS).performSemanticsAction(SemanticsActions.OnClick)
            compose.waitFor("the note dismissed") { !compose.hasTag(TodayTags.REMINDER_NOTE) }
        }
        showToday {
            waitForToday()
            Thread.sleep(2_000)
            assertNull("the dismissed note came back on a later launch", noteText())
        }

        sleepUntil(t.plusSeconds(65))
        assertNull("a notification showed with notifications off", shown(id))
        assertEquals("the reminder was consumed (another device's core would no longer see it)", t, runBlocking { planner.reminderOf(id) })
        assertNull("armed with notifications off", armed())

        grantNotifications()
        showToday {
            waitForToday()
            val n = waitShown("the overdue reminder once allowed again", id, 20_000)
            assertEquals("Was due ${hhmm(t)}", n.text())
            compose.waitFor("no note once allowed") { !compose.hasTag(TodayTags.REMINDER_NOTE) }
        }
        planner.waitReminder("consumed once shown", id) { it == null }
    }

    // AC-13: on Android 13+ exact wake-ups need no prompt or settings step: the wake-up is exact and
    // no "may be late" note shows. (Android 12 with "Alarms & reminders" off arms inexact with the
    // note: revoking that access stops the app, so it is a human check on an API 31/32 device.)
    @Test
    fun ac13_exactWakeUpsNeedNoStepOnAndroid13() {
        // AC-13: exact on 13+ with no step; inexact + one note on Android 12 without access (human check).
        assumeTrue("exact-alarm access on Android 12 is a human check (revoking it stops the app)", Build.VERSION.SDK_INT >= 33 || Build.VERSION.SDK_INT < 31)
        grantNotifications()
        assertTrue("exact wake-ups not allowed", app().wakeUps.canExact())
        val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(1, ChronoUnit.HOURS)
        runBlocking { planner.setReminder(planner.add(unique("Exact")).id, t) }
        showToday {
            waitForToday()
            val armed = waitArmed("armed at T") { it?.at == t }
            assertTrue("the wake-up isn't exact: $armed", armed!!.exact)
            Thread.sleep(1_000)
            assertNull("a note shows: ${noteText()}", noteText())
            assertEquals("something else opened (a settings step)", context.packageName, topResumedPackage())
        }
    }
}

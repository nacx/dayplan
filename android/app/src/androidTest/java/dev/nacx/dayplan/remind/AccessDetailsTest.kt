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
package dev.nacx.dayplan.remind

import android.os.Build
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.DetailTags
import dev.nacx.dayplan.today.TodayTags
import dev.nacx.dayplan.today.addOnDay
import dev.nacx.dayplan.today.clearPrefs
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.hasTag
import dev.nacx.dayplan.today.openDetail
import dev.nacx.dayplan.today.tapTag
import dev.nacx.dayplan.today.unfold
import dev.nacx.dayplan.today.waitFor
import dev.nacx.dayplan.today.waitForRow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate

/**
 * AC-17 of android-details (README: test/acceptance/android-details): setting a reminder in the
 * detail asks for notification permission, once, when it was never asked; denied, the reminder is
 * still saved and the Reminder section shows the quiet note with its Settings action.
 *
 * Like [AccessTest], it needs notifications **not granted** when it starts (revoking them kills the
 * instrumentation), so it is named to sort before AccessTest (which ends by granting them), and it
 * only denies. The granted case ("no prompt") is `today/DetailsReminderTest.ac17_noPromptWhenGranted`.
 */
@RunWith(AndroidJUnit4::class)
class AccessDetailsTest {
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

    // AC-17: on Android 13+ with notifications never asked, a reminder set from the detail shows the
    // system prompt once; denied, the reminder is still saved and the Reminder section shows the
    // quiet "won't notify" note with its Settings action; another reminder asks no more.
    @Test
    fun ac17_settingAReminderAsksOnce() {
        assumeTrue("Android 12 and below ask nothing", Build.VERSION.SDK_INT >= 33)
        assertFalse(
            "fixture: notifications are already granted; run AccessDetailsTest on a fresh install, before any test grants them",
            notificationsGranted(),
        )
        shell("pm clear-permission-flags ${context.packageName} android.permission.POST_NOTIFICATIONS user-set user-fixed")
        val id = runBlocking { planner.addOnDay("Remind me", LocalDate.now()).id }
        val other = runBlocking { planner.addOnDay("Remind me too", LocalDate.now()).id }
        val known = listOf("Remind me", "Remind me too")
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForRow("Remind me too")
            assertFalse("the prompt showed before any reminder", SystemUi.permissionDialogShown())
            compose.openDetail("Remind me", known)
            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            compose.tapTag(DetailTags.preset("TOMORROW"))
            waitUntil("the notification prompt", 10_000) {
                compose.waitForIdle()
                SystemUi.permissionDialogShown()
            }
            SystemUi.denyPermission()
            waitUntil("the prompt gone", 5_000) { !SystemUi.permissionDialogShown() }
            assertTrue("the app didn't record that it asked", runBlocking { app().prefs.notificationsAsked.first() })
            waitUntil("the reminder saved despite the denial", 10_000) { runBlocking { planner.reminderOf(id) } != null }
            compose.waitFor("the quiet note in the Reminder section") { compose.hasTag(TodayTags.REMINDER_NOTE) }
            assertTrue("the note has no Settings action", compose.hasTag(TodayTags.NOTE_ACTION))

            compose.tapTag(DetailTags.BACK)
            compose.openDetail("Remind me too", known)
            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            compose.tapTag(DetailTags.preset("TOMORROW"))
            waitUntil("the second reminder saved", 10_000) { runBlocking { planner.reminderOf(other) } != null }
            val deadline = System.currentTimeMillis() + 3_000
            while (System.currentTimeMillis() < deadline) {
                compose.waitForIdle()
                assertFalse("the prompt showed a second time", SystemUi.permissionDialogShown())
                Thread.sleep(200)
            }
        }
    }
}

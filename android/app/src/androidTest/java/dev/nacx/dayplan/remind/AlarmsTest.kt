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

import android.Manifest
import android.app.AlarmManager
import android.app.NotificationManager
import android.content.Intent
import android.content.pm.PackageManager
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.add
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.context
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.setReminder
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.clearPrefs
import dev.nacx.dayplan.today.delete
import dev.nacx.dayplan.today.freshStart
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.Instant
import java.time.LocalDate
import java.time.temporal.ChronoUnit
import java.util.UUID

/**
 * Reminder delivery on the device with real alarms (README: test/acceptance/android-alarms), on an
 * unpaired phone: the wake-up armed in AlarmManager, the notifications NotificationManager shows,
 * the snooze actions, and the re-arm receiver. "The app is not running" means no activity and no
 * foreground follower: the instrumentation shares the app's process, so it is never dead (the
 * process-death case is a human check). Real-minute waits are grouped: one pair of minutes serves
 * AC-1, AC-2 and AC-3; one late case serves AC-6.
 */
@RunWith(AndroidJUnit4::class)
class AlarmsTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private lateinit var planner: PlannerServiceClientInterface

    @Before
    fun setUp() {
        grantNotifications()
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

    /** Opens the app until the foreground follower has armed what [ok] wants, then leaves it. */
    private fun openUntilArmed(what: String, ok: (Armed?) -> Boolean): Armed? =
        ActivityScenario.launch(MainActivity::class.java).use { waitArmed(what, ok = ok) }

    // AC-1, AC-2, AC-3: two reminders at T1 and one at T2 = T1 + 1 min, app closed. At T1 one
    // notification per task shows within a few seconds (title, empty text, time T1, on the
    // Reminders channel with the three snoozes) and both are consumed; T2's isn't, and the exact
    // wake-up is re-armed at T2. A later reminder for one of them (T2) replaces its notification.
    @Test
    fun ac1_ac2_ac3_aWakeUpPostsEachDueReminderAndArmsTheNext() {
        // AC-1: notification at the reminder's time with the app not running; AC-2: one per due reminder; AC-3: the next re-armed.
        val t1 = minuteAhead()
        val t2 = t1.plus(1, ChronoUnit.MINUTES)
        val alpha = unique("Alpha")
        val (a, b, c) = runBlocking {
            listOf(planner.add(alpha).id, planner.add(unique("Bravo")).id, planner.add(unique("Charlie")).id).also { (a, b, c) ->
                planner.setReminder(a, t1)
                planner.setReminder(b, t1)
                planner.setReminder(c, t2)
            }
        }
        val armed = openUntilArmed("armed at T1") { it?.at == t1 }
        assertTrue("the wake-up at T1 isn't exact: $armed", armed!!.exact)

        sleepUntil(t1)
        assertTrue("an activity is open at T1: ${resumedActivities()}", resumedActivities().isEmpty())
        val na = waitShown("Alpha at T1", a, 10_000)
        waitShown("Bravo at T1", b, 5_000)
        val late = System.currentTimeMillis() - t1.toEpochMilli()
        assertTrue("shown $late ms after T1, want within a few seconds", late <= 10_000)
        assertEquals("title", alpha, na.title())
        assertEquals("text when on time", "", na.text())
        assertEquals("the notification's time", t1.toEpochMilli(), na.notification.`when`)
        assertEquals("actions", SNOOZES, na.actionLabels())
        val channel = notificationManager.getNotificationChannel(na.notification.channelId)
        assertEquals("channel", "Reminders", channel.name.toString())
        assertEquals("the channel pops up and makes sound", NotificationManager.IMPORTANCE_HIGH, channel.importance)
        assertNull("Charlie (T2) shown at T1", shown(c))

        planner.waitReminder("Alpha consumed", a) { it == null }
        planner.waitReminder("Bravo consumed", b) { it == null }
        assertEquals("Charlie not consumed at T1", t2, runBlocking { planner.reminderOf(c) })
        val next = waitArmed("re-armed at T2") { it?.at == t2 }
        assertTrue("the wake-up at T2 isn't exact: $next", next!!.exact)

        runBlocking { planner.setReminder(a, t2) }
        sleepUntil(t2)
        assertTrue("an activity is open at T2", resumedActivities().isEmpty())
        waitShown("Charlie at T2", c, 10_000)
        waitUntil("Alpha's later reminder replaced its notification (time T2)", 10_000) {
            shown(a)?.notification?.`when` == t2.toEpochMilli()
        }
        assertEquals("one notification for Alpha", 1, shownCount(a))
        assertEquals("one notification for Bravo", 1, shownCount(b))
    }

    // AC-1 (the app is open when it comes due), AC-9 (b): with Today open the reminders still show as
    // notifications; completing one task and deleting the other on the phone removes their notifications.
    @Test
    fun ac1_ac9_inTheForegroundRemindersNotifyAndFinishingWithdraws() {
        // AC-1: the foreground variant; AC-9: completed or deleted on the phone → removed.
        val t = minuteAhead()
        val (e, f) = runBlocking {
            listOf(planner.add(unique("Echo")).id, planner.add(unique("Foxtrot")).id).also { (e, f) ->
                planner.setReminder(e, t)
                planner.setReminder(f, t)
            }
        }
        ActivityScenario.launch(MainActivity::class.java).use {
            waitArmed("armed at T") { it?.at == t }
            sleepUntil(t)
            waitShown("Echo while Today is open", e, 10_000)
            waitShown("Foxtrot while Today is open", f, 5_000)

            runBlocking { planner.complete(e) }
            waitGone("Echo completed", e, 10_000)
            runBlocking { planner.delete(f) }
            waitGone("Foxtrot deleted", f, 10_000)
        }
    }

    // AC-1: a blank title reads "Untitled task".
    @Test
    fun ac1_aBlankTitleReadsUntitledTask() {
        // AC-1: title or "Untitled task" when blank (spec: The notification).
        val id = runBlocking { planner.add(unique("Untitled")).id }
        app().notifications.post(ReminderNote(id, "", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        assertEquals("Untitled task", waitShown("the notification", id).title())
    }

    // AC-5: the re-arm receiver is registered (exported) for boot, app update and exact-alarm access
    // changes, the app may receive the boot broadcast, and a delivery to it with no app open re-arms
    // the wake-up the reboot wiped. The system broadcasts are protected (only the system may send
    // them), so the delivery is an explicit broadcast to the receiver; a real reboot and update are
    // human checks.
    @Test
    fun ac5_theRearmReceiverReArmsAfterABootOrUpdate() {
        // AC-5: reboot and update re-arm without the app being opened.
        val pkg = context.packageName
        for (action in listOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED, AlarmManager.ACTION_SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED)) {
            val receivers = context.packageManager.queryBroadcastReceivers(Intent(action).setPackage(pkg), 0)
            assertTrue(
                "$action doesn't reach RearmReceiver: ${receivers.map { it.activityInfo.name }}",
                receivers.any { it.activityInfo.name == RearmReceiver::class.java.name && it.activityInfo.exported },
            )
        }
        assertEquals("RECEIVE_BOOT_COMPLETED", PackageManager.PERMISSION_GRANTED, context.checkSelfPermission(Manifest.permission.RECEIVE_BOOT_COMPLETED))

        val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(2, ChronoUnit.HOURS)
        runBlocking { planner.setReminder(planner.add(unique("After boot")).id, t) }
        phoneOff() // a reboot drops every alarm
        assertNull("still armed after the wipe", armed())
        context.sendBroadcast(Intent(context, RearmReceiver::class.java))
        val armed = waitArmed("re-armed at T with no app open") { it?.at == t }
        assertTrue("not exact: $armed", armed!!.exact)
        assertTrue("an activity opened", resumedActivities().isEmpty())
    }

    // AC-6: on an unpaired phone, a reminder whose wake-up couldn't fire (phone off) until after
    // T + 1 min shows at once when the wake-up fires, with "Was due HH:MM", and is consumed.
    @Test
    fun ac6_aLateReminderOnAnUnpairedPhoneShowsAtOnce() {
        // AC-6: late after downtime, unpaired → shown at once, "Was due HH:MM".
        val t = minuteAhead()
        val id = runBlocking { planner.add(unique("Lima")).id.also { planner.setReminder(it, t) } }
        phoneOff()
        sleepUntil(t.plusSeconds(65))
        assertNull("shown with no wake-up", shown(id))

        val fired = System.currentTimeMillis()
        fireNow()
        val n = waitShown("the late reminder", id, 10_000)
        val after = System.currentTimeMillis() - fired
        assertTrue("shown $after ms after the wake-up, want at once (≤ 5 s)", after <= 5_000)
        assertEquals("Was due ${hhmm(t)}", n.text())
        assertEquals("the notification's time is the reminder's", t.toEpochMilli(), n.notification.`when`)
        planner.waitReminder("consumed", id) { it == null }
    }

    // AC-8: each snooze action, with the app closed, removes the notification, doesn't open the app,
    // sets the reminder to now + 10 min / now + 1 h (minute) / tomorrow 09:00, and re-arms the
    // wake-up at the earliest (the 10-minute one).
    @Test
    fun ac8_snoozeActions() {
        // AC-8: 10 minutes / 1 hour / Until tomorrow → removed, app not opened, reminder set, re-armed.
        val ids = runBlocking { SNOOZES.map { planner.add(unique("Snooze")).id } }
        for (id in ids) app().notifications.post(ReminderNote(id, "Snooze", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        val ten = mutableListOf<Instant>()
        for ((id, label) in ids.zip(SNOOZES)) {
            val action = waitShown("the notification", id).action(label)
            val before = Instant.now()
            action.actionIntent.send()
            waitGone("after \"$label\"", id, 10_000)
            val after = Instant.now()
            val want = setOf(snoozed(label, before), snoozed(label, after))
            val got = planner.waitReminder("\"$label\" sets the reminder to one of $want", id) { it in want }
            if (label == "10 minutes") ten += got!!
            assertTrue("\"$label\" opened the app: ${resumedActivities()}", resumedActivities().isEmpty())
        }
        val armed = waitArmed("re-armed at the 10-minute snooze") { it?.at == ten.single() }
        assertTrue("not exact: $armed", armed!!.exact)
    }

    // AC-8 (edge: snooze tapped twice quickly): each applies once and the last one wins.
    @Test
    fun ac8_twoQuickSnoozesTheLastWins() {
        // AC-8: two snoozes on the same notification at once → the last wins.
        val id = runBlocking { planner.add(unique("Twice")).id }
        app().notifications.post(ReminderNote(id, "Twice", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        val n = waitShown("the notification", id)
        val hour = n.action("1 hour").actionIntent
        val ten = n.action("10 minutes").actionIntent
        val before = Instant.now()
        hour.send()
        ten.send()
        waitGone("after both snoozes", id, 10_000)
        val want = setOf(snoozed("10 minutes", before), snoozed("10 minutes", Instant.now()))
        planner.waitReminder("the last snooze (10 minutes) wins", id) { it in want }
        Thread.sleep(2_000)
        assertTrue("the reminder moved again", runBlocking { planner.reminderOf(id) } in want)
        assertNull("a notification came back", shown(id))
    }

    // AC-9 (a): a snooze on the notification of a task deleted meanwhile removes the notification and shows nothing else.
    @Test
    fun ac9_aSnoozeOfADeletedTaskShowsNothing() {
        // AC-9: snooze of a deleted task → removed, nothing else shows.
        val id = runBlocking { planner.add(unique("Deleted")).id }
        app().notifications.post(ReminderNote(id, "Deleted", LocalDate.now(), Instant.now().truncatedTo(ChronoUnit.MINUTES), late = false), Instant.now())
        val snooze = waitShown("the notification", id).action("1 hour").actionIntent
        runBlocking { planner.delete(id) }
        snooze.send()
        waitGone("after the snooze", id, 10_000)
        Thread.sleep(3_000)
        assertTrue("something else shows: ${notificationManager.activeNotifications.map { it.tag }}", notificationManager.activeNotifications.isEmpty())
        assertNull("the task came back", runBlocking { planner.task(id) })
        assertTrue("the app opened", resumedActivities().isEmpty())
    }

    // AC-14: with no active reminder nothing is armed: none set, then one set and cleared, then one set and its task completed.
    @Test
    fun ac14_noReminderNoWakeUp() {
        // AC-14: no active reminders → no wake-up.
        app().wakeUps.arm(Instant.now().plus(3, ChronoUnit.HOURS), exact = true) // left from an earlier run
        ActivityScenario.launch(MainActivity::class.java).use {
            waitArmed("nothing armed with no reminder") { it == null }
            val id = runBlocking { planner.add(unique("Cleared")).id }
            val t = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(1, ChronoUnit.HOURS)
            runBlocking { planner.setReminder(id, t) }
            waitArmed("armed for the reminder") { it?.at == t }
            runBlocking { planner.clearReminder(id) }
            waitArmed("nothing armed once cleared") { it == null }

            val done = runBlocking { planner.add(unique("Finished")).id }
            runBlocking { planner.setReminder(done, t) }
            waitArmed("armed again") { it?.at == t }
            runBlocking { planner.complete(done) }
            waitArmed("nothing armed once its task is completed") { it == null }
        }
        Thread.sleep(1_000)
        assertNull("armed after leaving the app", armed())
    }
}

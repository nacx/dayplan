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
import android.accessibilityservice.AccessibilityServiceInfo
import android.app.Activity
import android.app.Notification
import android.app.NotificationManager
import android.content.pm.PackageManager
import android.os.Build
import android.service.notification.StatusBarNotification
import android.view.accessibility.AccessibilityNodeInfo
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.ME
import dev.nacx.dayplan.app
import dev.nacx.dayplan.context
import dev.nacx.dayplan.everything
import dev.nacx.dayplan.proto.dayplan.v1.ClearReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.shell
import kotlinx.coroutines.runBlocking
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.temporal.ChronoUnit

// Helpers of the reminder instrumented tests (README: test/acceptance/android-alarms). What the OS
// holds is read from the OS: the armed wake-up from `dumpsys alarm` (through the UiAutomation
// shell), the shown notifications from NotificationManager (the tag is the task ID), and the system
// UI (the shade, the permission dialog) through UiAutomation's accessibility tree. The Go core runs
// on the real clock, so reminders are set at least a minute ahead and the tests wait real minutes.

/** The labels of a reminder notification's actions (spec: the Mac's three snoozes). */
val SNOOZES = listOf("10 minutes", "1 hour", "Until tomorrow")

/** Grants the notification permission (Android 13+; nothing to grant below). Granting doesn't kill the app; revoking does. */
fun grantNotifications() {
    if (Build.VERSION.SDK_INT < 33) return
    InstrumentationRegistry.getInstrumentation().uiAutomation
        .grantRuntimePermission(context.packageName, Manifest.permission.POST_NOTIFICATIONS)
}

/** Whether the app holds the notification permission (always below Android 13). */
fun notificationsGranted(): Boolean =
    Build.VERSION.SDK_INT < 33 || context.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

/** The app's NotificationManager. */
val notificationManager: NotificationManager get() = context.getSystemService(NotificationManager::class.java)

/** Removes every notification the app shows. */
fun clearNotifications() = notificationManager.cancelAll()

/** The notification shown for task [taskId] (tagged with its ID), or null. */
fun shown(taskId: String): StatusBarNotification? = notificationManager.activeNotifications.firstOrNull { it.tag == taskId }

/** How many notifications show for task [taskId]. */
fun shownCount(taskId: String): Int = notificationManager.activeNotifications.count { it.tag == taskId }

/** A notification's title. */
fun StatusBarNotification.title(): String = notification.extras.getCharSequence(Notification.EXTRA_TITLE)?.toString().orEmpty()

/** A notification's text ("" when it has none). */
fun StatusBarNotification.text(): String = notification.extras.getCharSequence(Notification.EXTRA_TEXT)?.toString().orEmpty()

/** A notification's action labels, in order. */
fun StatusBarNotification.actionLabels(): List<String> = notification.actions.orEmpty().map { it.title.toString() }

/** The action labelled [label], failing when the notification has none. */
fun StatusBarNotification.action(label: String): Notification.Action =
    notification.actions.orEmpty().firstOrNull { it.title.toString() == label }
        ?: throw AssertionError("the notification of $tag has no \"$label\" action: ${actionLabels()}")

/** Waits up to [timeoutMs] for task [taskId]'s notification, failing with [what]. */
fun waitShown(what: String, taskId: String, timeoutMs: Long = 15_000): StatusBarNotification {
    val deadline = System.currentTimeMillis() + timeoutMs
    while (true) {
        shown(taskId)?.let { return it }
        if (System.currentTimeMillis() > deadline) {
            throw AssertionError("$what: no notification for $taskId within $timeoutMs ms; showing ${notificationManager.activeNotifications.map { it.tag }}")
        }
        Thread.sleep(100)
    }
}

/** Waits up to [timeoutMs] until task [taskId]'s notification is gone. */
fun waitGone(what: String, taskId: String, timeoutMs: Long = 15_000) =
    waitUntil("$what: the notification of $taskId still shows", timeoutMs) { shown(taskId) == null }

/** Polls [ok] every 100 ms, failing with [what] after [timeoutMs]. */
fun waitUntil(what: String, timeoutMs: Long = 15_000, ok: () -> Boolean) {
    val deadline = System.currentTimeMillis() + timeoutMs
    while (!ok()) {
        if (System.currentTimeMillis() > deadline) throw AssertionError("$what (waited $timeoutMs ms)")
        Thread.sleep(100)
    }
}

/** The app's armed reminder wake-up as AlarmManager holds it. */
data class Armed(val at: Instant, val exact: Boolean)

private val alarmHeader = Regex("""^\s*(RTC_WAKEUP|RTC|ELAPSED_WAKEUP|ELAPSED) #\d+: Alarm\{.*\}\s*$""")

/**
 * The app's reminder wake-up in `dumpsys alarm`, or null when none is armed: an RTC alarm of this
 * package that isn't WorkManager's. Its instant is the header's origWhen (ms); exact is window=0.
 */
fun armed(): Armed? {
    val pkg = context.packageName
    val lines = shell("dumpsys alarm").lines()
    val blocks = mutableListOf<List<String>>()
    var i = 0
    while (i < lines.size) {
        if (alarmHeader.matches(lines[i])) {
            var j = i + 1
            while (j < lines.size && !alarmHeader.matches(lines[j]) && lines[j].startsWith("      ")) j++
            blocks += lines.subList(i, j)
            i = j
        } else {
            i++
        }
    }
    val ours = blocks.filter { b ->
        b[0].trimEnd().endsWith(" $pkg}") && b.none { it.contains("androidx.work") || it.contains("FORCE_STOP") }
    }
    val block = ours.firstOrNull { b -> b.any { it.contains("WakeReceiver") } } ?: ours.firstOrNull() ?: return null
    if (ours.size > 1) throw AssertionError("more than one wake-up armed for $pkg (want one):\n${ours.joinToString("\n") { it.joinToString("\n") }}")
    val header = block[0]
    if (!header.contains("RTC")) throw AssertionError("the wake-up isn't on the wall clock (RTC): $header")
    val ms = Regex("""origWhen (\d+)""").find(header)?.groupValues?.get(1)?.toLong()
        ?: throw AssertionError("can't read origWhen in: $header")
    val window = block.firstNotNullOfOrNull { Regex("""\bwindow=(\S+)""").find(it)?.groupValues?.get(1) }
        ?: throw AssertionError("can't read window in:\n${block.joinToString("\n")}")
    return Armed(Instant.ofEpochMilli(ms), window == "0")
}

/** Waits up to [timeoutMs] until the armed wake-up satisfies [ok]; returns it. */
fun waitArmed(what: String, timeoutMs: Long = 15_000, ok: (Armed?) -> Boolean): Armed? {
    val deadline = System.currentTimeMillis() + timeoutMs
    var last: Armed?
    while (true) {
        last = armed()
        if (ok(last)) return last
        if (System.currentTimeMillis() > deadline) throw AssertionError("$what: the armed wake-up is $last after $timeoutMs ms")
        Thread.sleep(200)
    }
}

/** A reminder instant on a minute boundary, 60–120 s ahead (the core keeps reminders to the minute). */
fun minuteAhead(minutes: Long = 0): Instant = Instant.now().truncatedTo(ChronoUnit.MINUTES).plus(2 + minutes, ChronoUnit.MINUTES)

/** Sleeps until [at] (real time: the core's clock can't be faked on the device). */
fun sleepUntil(at: Instant) {
    val ms = at.toEpochMilli() - System.currentTimeMillis()
    if (ms > 0) Thread.sleep(ms)
}

/** The phone was off over the reminder: no wake-up armed (as after a power-off past it). */
/**
 * The phone is off: no wake-up fires. A re-arm for the reminder the test just set may still be on its
 * way (the foreground follower runs while any activity of the process shows, the test's own
 * included), so it waits for that to land before cancelling.
 */
fun phoneOff() {
    Thread.sleep(PHONE_OFF_SETTLE_MS)
    app().wakeUps.cancel()
}

/** How long [phoneOff] lets a pending re-arm land. */
private const val PHONE_OFF_SETTLE_MS = 1_500L

/**
 * The wake-up fires (as when the phone comes back on, or a delayed alarm lands), as soon as
 * AlarmManager allows: it holds an app's alarm at least ~5 s after it is set (its minimum
 * futurity), so the alarm is armed [FIRE_AHEAD_MS] ahead. Returns the instant it fires, which is
 * what "after the wake-up" is measured from.
 */
fun fireNow(): Instant = Instant.now().plusMillis(FIRE_AHEAD_MS).also { app().wakeUps.arm(it, exact = true) }

/** How far ahead [fireNow] arms: beyond AlarmManager's minimum futurity for app alarms (5 s). */
const val FIRE_AHEAD_MS = 6_000L

/** "HH:MM" (24 h) of [at] in the phone's zone, as the late text shows it. */
fun hhmm(at: Instant): String {
    val t = at.atZone(ZoneId.systemDefault())
    return "%02d:%02d".format(t.hour, t.minute)
}

/** A snooze's instant from [now]: +10 min or +1 h truncated to the minute, or tomorrow 09:00 local. */
fun snoozed(label: String, now: Instant): Instant = when (label) {
    "10 minutes" -> now.plus(10, ChronoUnit.MINUTES).truncatedTo(ChronoUnit.MINUTES)
    "1 hour" -> now.plus(1, ChronoUnit.HOURS).truncatedTo(ChronoUnit.MINUTES)
    "Until tomorrow" -> LocalDate.now(ZoneId.systemDefault()).plusDays(1).atTime(LocalTime.of(9, 0)).atZone(ZoneId.systemDefault()).toInstant()
    else -> throw IllegalArgumentException(label)
}

/** The stored reminder of task [id], or null (none, consumed, or the task is gone). */
suspend fun PlannerServiceClientInterface.reminderOf(id: String): Instant? =
    everything().firstOrNull { it.id == id }?.takeIf { it.hasRemindAt() }?.remindAt?.let { Instant.ofEpochSecond(it.seconds, it.nanos.toLong()) }

/** Waits until task [id]'s stored reminder satisfies [ok]. */
fun PlannerServiceClientInterface.waitReminder(what: String, id: String, timeoutMs: Long = 15_000, ok: (Instant?) -> Boolean): Instant? {
    val deadline = System.currentTimeMillis() + timeoutMs
    while (true) {
        val r = runBlocking { reminderOf(id) }
        if (ok(r)) return r
        if (System.currentTimeMillis() > deadline) throw AssertionError("$what: task $id's reminder is $r after $timeoutMs ms")
        Thread.sleep(200)
    }
}

/** Clears task [id]'s reminder. */
suspend fun PlannerServiceClientInterface.clearReminder(id: String) {
    clearReminder(ClearReminderRequest.newBuilder().setClientId(ME).setTaskId(id).build()).getOrThrow()
}

/** The stored task [id], or null. */
suspend fun PlannerServiceClientInterface.task(id: String): Task? = everything().firstOrNull { it.id == id }

/** The activities of this process in [stages] (on the main thread, as the monitor requires). */
fun activitiesIn(vararg stages: Stage): List<Activity> {
    val out = mutableListOf<Activity>()
    InstrumentationRegistry.getInstrumentation().runOnMainSync {
        val monitor = ActivityLifecycleMonitorRegistry.getInstance()
        for (s in stages) out += monitor.getActivitiesInStage(s)
    }
    return out
}

/** The activities of this process in the foreground (resumed). */
fun resumedActivities(): List<Activity> = activitiesIn(Stage.RESUMED)

/** Finishes every live activity of this process (one opened by a notification, say) and waits. */
fun finishActivities() {
    val live = activitiesIn(Stage.PRE_ON_CREATE, Stage.CREATED, Stage.STARTED, Stage.RESUMED, Stage.PAUSED, Stage.STOPPED, Stage.RESTARTED)
    InstrumentationRegistry.getInstrumentation().runOnMainSync { live.forEach { it.finish() } }
    waitUntil("the activities finished", 10_000) { activitiesIn(Stage.CREATED, Stage.STARTED, Stage.RESUMED, Stage.PAUSED, Stage.STOPPED).isEmpty() }
}

/** The package of the activity on top (resumed), from `dumpsys activity activities`. */
fun topResumedPackage(): String? {
    val out = shell("dumpsys activity activities")
    val line = out.lines().firstOrNull { it.contains("topResumedActivity") || it.contains("mResumedActivity") } ?: return null
    return Regex("""\{\S+ \S+ ([\w.]+)/""").find(line)?.groupValues?.get(1)
}

/**
 * The system UI through UiAutomation's accessibility tree (no uiautomator dependency, and
 * `uiautomator dump` can't run while the instrumentation holds UiAutomation).
 */
object SystemUi {
    private val automation get() = InstrumentationRegistry.getInstrumentation().uiAutomation

    private const val FLAGS = AccessibilityServiceInfo.FLAG_RETRIEVE_INTERACTIVE_WINDOWS or
        AccessibilityServiceInfo.FLAG_INCLUDE_NOT_IMPORTANT_VIEWS or AccessibilityServiceInfo.FLAG_REPORT_VIEW_IDS

    /** Every window's root: interactive windows (the shade, dialogs) need the flags set first. */
    private fun roots(): List<AccessibilityNodeInfo> {
        val info = automation.serviceInfo
        if (info.flags and FLAGS != FLAGS) {
            info.flags = info.flags or FLAGS
            automation.serviceInfo = info
            Thread.sleep(300) // the new flags reach the window cache
        }
        return automation.windows.mapNotNull { it.root } + listOfNotNull(automation.rootInActiveWindow)
    }

    /** [root] and every node under it. */
    private fun tree(root: AccessibilityNodeInfo): Sequence<AccessibilityNodeInfo> = sequence {
        yield(root)
        for (i in 0 until root.childCount) root.getChild(i)?.let { yieldAll(tree(it)) }
    }

    private fun label(n: AccessibilityNodeInfo): String = listOfNotNull(n.text, n.contentDescription).joinToString(" ")

    private fun byId(vararg ids: String): AccessibilityNodeInfo? =
        roots().firstNotNullOfOrNull { r -> ids.firstNotNullOfOrNull { r.findAccessibilityNodeInfosByViewId(it).firstOrNull() } }

    /** The first node outside the app whose text or description contains [text] (case-insensitive). */
    private fun byText(text: String): AccessibilityNodeInfo? =
        roots().filter { it.packageName?.toString() != context.packageName }
            .firstNotNullOfOrNull { r -> tree(r).firstOrNull { label(it).contains(text, ignoreCase = true) } }

    /** What the system UI holds, for a failure message: each window's package and its labelled nodes. */
    private fun dump(): String = roots().joinToString("\n") { r ->
        "${r.packageName}: " + tree(r).map { label(it) }.filter { it.isNotBlank() }.take(40).joinToString(" | ")
    }

    private fun click(node: AccessibilityNodeInfo): Boolean {
        var n: AccessibilityNodeInfo? = node
        while (n != null && !n.isClickable) n = n.parent
        return n?.performAction(AccessibilityNodeInfo.ACTION_CLICK) == true
    }

    /** The deny button: the first prompt's, and the "don't ask again" one a later prompt shows. */
    private val denyIds = listOf("com.android.permissioncontroller", "com.google.android.permissioncontroller")
        .flatMap { listOf("$it:id/permission_deny_button", "$it:id/permission_deny_and_dont_ask_again_button") }
        .toTypedArray()

    /** Whether the system's runtime-permission dialog shows. */
    fun permissionDialogShown(): Boolean =
        roots().any { it.packageName?.toString().orEmpty().contains("permissioncontroller") } || byId(*denyIds) != null

    /** Taps the permission dialog's deny button ("Don't allow"). */
    fun denyPermission() {
        var deny: AccessibilityNodeInfo? = null
        val deadline = System.currentTimeMillis() + 5_000
        while (deny == null) {
            deny = byId(*denyIds) ?: byText("Don\u2019t allow") ?: byText("Don't allow")
            if (deny == null) {
                if (System.currentTimeMillis() > deadline) throw AssertionError("no permission dialog deny button on screen; it holds:\n${dump()}")
                Thread.sleep(200)
            }
        }
        if (!click(deny)) throw AssertionError("couldn't tap the permission dialog's deny button")
    }

    /** Opens the shade and taps the notification titled [title], as a user does; the shade is closed after. */
    fun tapNotification(title: String) {
        roots() // the flags first, so the shade's window is reported
        shell("cmd statusbar expand-notifications")
        try {
            var node: AccessibilityNodeInfo? = null
            val deadline = System.currentTimeMillis() + 10_000
            while (node == null) {
                if (System.currentTimeMillis() > deadline) {
                    throw AssertionError("the notification \"$title\" isn't in the shade's accessibility tree within 10 s; it holds:\n${dump()}")
                }
                Thread.sleep(200)
                node = byText(title)
            }
            if (!click(node)) throw AssertionError("couldn't tap the notification \"$title\" in the shade (no clickable ancestor)")
        } finally {
            Thread.sleep(500)
            shell("cmd statusbar collapse")
        }
    }
}

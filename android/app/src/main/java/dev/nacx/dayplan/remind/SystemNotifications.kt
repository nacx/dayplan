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

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import dev.nacx.dayplan.R
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.ui.lateText
import dev.nacx.dayplan.ui.shortTime
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/**
 * [ReminderNotifications] on NotificationManager (android-alarms option B): the Reminders channel
 * (heads-up, sound), one notification per task tagged with its ID, the dayplan check tinted with
 * the accent, "Reminder · HH:mm" as the sub-text, and the late text. A tap opens the task through
 * [openTask], which the app composes, so this package never names the activity.
 */
class SystemNotifications(
    private val context: Context,
    private val openTask: (taskId: String, day: LocalDate?) -> PendingIntent,
    private val zone: () -> ZoneId = { ZoneId.systemDefault() },
) : ReminderNotifications {
    private val manager: NotificationManagerCompat get() = NotificationManagerCompat.from(context)

    override fun enabled(): Boolean {
        val granted = Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
        val channel = manager.getNotificationChannel(CHANNEL)
        return granted && manager.areNotificationsEnabled() && (channel == null || channel.importance != NotificationManager.IMPORTANCE_NONE)
    }

    override fun post(note: ReminderNote, now: Instant) {
        channel()
        val z = zone()
        val title = note.title.ifBlank { context.getString(R.string.reminder_untitled) }
        val text = lateText(note.remindAt, note.late, now, z)
        val public = NotificationCompat.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_notify_check)
            .setColor(ContextCompat.getColor(context, R.color.reminder_accent))
            .setContentTitle(context.getString(R.string.reminder_public))
            .build()
        val n = NotificationCompat.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_notify_check)
            .setColor(ContextCompat.getColor(context, R.color.reminder_accent))
            .setContentTitle(title)
            .setSubText(context.getString(R.string.reminder_subtext, shortTime(note.remindAt, z)))
            .setWhen(note.remindAt.toEpochMilli())
            .setShowWhen(true)
            .setCategory(NotificationCompat.CATEGORY_REMINDER)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
            .setPublicVersion(public)
            .setContentIntent(openTask(note.taskId, note.day))
            .setAutoCancel(true)
        for (s in Snooze.entries) n.addAction(0, context.getString(s.label()), snoozeIntent(note.taskId, s))
        if (text.isNotEmpty()) n.setContentText(text)
        try {
            manager.notify(note.taskId, ID, n.build())
        } catch (e: SecurityException) {
            // The permission was revoked since enabled() was read.
            Log.w(LogcatSink.TAG, "reminder notification refused: ${note.taskId}: ${e.message}")
        }
    }

    override fun withdraw(taskId: String) {
        manager.cancel(taskId, ID)
    }

    /** A snooze action: an immutable broadcast to [SnoozeReceiver], one per task × choice. */
    private fun snoozeIntent(taskId: String, s: Snooze): PendingIntent = PendingIntent.getBroadcast(
        context,
        (taskId + s.action).hashCode(),
        Intent(context, SnoozeReceiver::class.java).setAction(s.action).putExtra(SnoozeReceiver.EXTRA_TASK, taskId),
        PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
    )

    private fun Snooze.label(): Int = when (this) {
        Snooze.TEN_MINUTES -> R.string.snooze_10m
        Snooze.ONE_HOUR -> R.string.snooze_1h
        Snooze.TOMORROW -> R.string.snooze_tomorrow
    }

    /** Creates the Reminders channel (a no-op once it exists; the user's changes to it are kept). */
    private fun channel() {
        val ch = NotificationChannel(CHANNEL, context.getString(R.string.reminders_channel), NotificationManager.IMPORTANCE_HIGH)
        ch.description = context.getString(R.string.reminders_channel_description)
        context.getSystemService(NotificationManager::class.java).createNotificationChannel(ch)
    }

    companion object {
        /** The Reminders channel's ID. */
        const val CHANNEL = "reminders"

        /** The notification ID; the tag (the task ID) tells them apart. */
        const val ID = 1
    }
}

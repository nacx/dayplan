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


package dev.nacx.dayplan

import android.app.Application
import android.app.PendingIntent
import android.content.Intent
import android.content.pm.ApplicationInfo
import android.os.Build
import android.os.StrictMode
import androidx.work.Configuration
import dev.nacx.dayplan.core.BackgroundHooks
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.EXTRA_REVEAL
import dev.nacx.dayplan.core.LastSearch
import dev.nacx.dayplan.core.NoHooks
import dev.nacx.dayplan.core.NSD_SERVICE_TYPE
import dev.nacx.dayplan.core.NSD_TXT_FINGERPRINT
import dev.nacx.dayplan.core.openGo
import dev.nacx.dayplan.core.ReminderStatus
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.prefs.SharedLocalPrefs
import dev.nacx.dayplan.remind.AlarmWakeUps
import dev.nacx.dayplan.remind.Rearm
import dev.nacx.dayplan.remind.RemindHooks
import dev.nacx.dayplan.remind.ReminderFollower
import dev.nacx.dayplan.remind.ReminderNotifications
import dev.nacx.dayplan.remind.SystemNotifications
import dev.nacx.dayplan.remind.WakeUps
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.sync.CameraQrSource
import dev.nacx.dayplan.sync.NsdBrowser
import dev.nacx.dayplan.sync.ProcessForeground
import dev.nacx.dayplan.sync.QrSource
import dev.nacx.dayplan.sync.SyncDriver
import dev.nacx.dayplan.sync.SyncJobs
import dev.nacx.dayplan.sync.WorkManagerJobs
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob

/** The process: installs the debug StrictMode policy, then opens the one core (ADR 0028). */
class DayplanApp : Application(), Configuration.Provider {
    /** The process's core. */
    lateinit var core: CoreHolder
        private set

    /** Whether the app is in the foreground (the sync driver and the background job read it). */
    lateinit var foreground: ProcessForeground
        private set

    /** Where the viewfinder's QR codes come from (the camera; tests replace it). */
    var qrSource: QrSource = CameraQrSource(this)

    /** The background sync job (WorkManager, initialized on first use off the main thread). */
    lateinit var syncJobs: SyncJobs
        private set

    /** The last search query, for the process's life (mobile-search). */
    val lastSearch = LastSearch()

    /** The phone's display preferences (read and written off the main thread). */
    lateinit var prefs: LocalPrefs
        private set

    /** The process's coroutines (receivers run their work here under goAsync). */
    lateinit var scope: CoroutineScope
        private set

    /** The one reminder wake-up (AlarmManager). */
    lateinit var wakeUps: WakeUps
        private set

    /** The reminder notifications. */
    lateinit var notifications: ReminderNotifications
        private set

    /** Arms the wake-up from the core's next reminder (one per process). */
    lateinit var rearm: Rearm
        private set

    /** What the screens read about reminders (the foreground follower). */
    lateinit var reminderStatus: ReminderStatus
        private set

    /** What runs around the background sync job's pass. */
    var backgroundHooks: BackgroundHooks = NoHooks
        private set

    override fun onCreate() {
        super.onCreate()
        // First, so it also covers what the process does at launch: in debug builds any disk or
        // network access on the main thread kills the app (tenet: never wait).
        if (applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0) {
            StrictMode.setThreadPolicy(
                StrictMode.ThreadPolicy.Builder().detectDiskReads().detectDiskWrites().detectNetwork()
                    .penaltyLog().penaltyDeath().build(),
            )
        }
        // The replica is never backed up or transferred: it holds the sync device token (ADR 0038).
        // noBackupFilesDir may create the directory, so it is resolved on the IO dispatcher.
        scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
        // The core looks for the hub with NsdManager when the addresses it knows fail.
        val nsd = NsdBrowser.create(this, { NSD_SERVICE_TYPE }, { NSD_TXT_FINGERPRINT })
        core = CoreHolder(
            dbDir = { noBackupFilesDir },
            deviceName = Build.MODEL ?: "",
            scope = scope,
            open = { path, name, zone -> openGo(path, name, zone, nsd) },
        )
        core.ensureOpen()
        prefs = SharedLocalPrefs(this)
        foreground = ProcessForeground()
        syncJobs = WorkManagerJobs(this)
        SyncDriver(core, foreground, syncJobs, scope).start()
        // Reminders (docs/adr/0042-android-reminder-delivery.md): a tap opens Today at the task.
        wakeUps = AlarmWakeUps(this)
        notifications = SystemNotifications(this, openTask = { taskId, _ -> openTask(taskId) })
        rearm = Rearm(wakeUps, notifications)
        reminderStatus = ReminderFollower(core, foreground, rearm, wakeUps, notifications, scope).also { it.start() }
        backgroundHooks = RemindHooks(notifications, rearm)
    }

    /** A reminder notification's tap: Today, scrolled to [taskId]. */
    private fun openTask(taskId: String): PendingIntent {
        val intent = Intent(this, MainActivity::class.java)
            .putExtra(EXTRA_REVEAL, taskId)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
        return PendingIntent.getActivity(this, taskId.hashCode(), intent, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
    }

    /** WorkManager initializes on demand (its startup initializer is removed in the manifest). */
    override val workManagerConfiguration: Configuration
        get() = Configuration.Builder().setMinimumLoggingLevel(android.util.Log.WARN).build()
}

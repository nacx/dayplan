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
import android.content.pm.ApplicationInfo
import android.os.Build
import android.os.StrictMode
import androidx.work.Configuration
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.NSD_SERVICE_TYPE
import dev.nacx.dayplan.core.NSD_TXT_FINGERPRINT
import dev.nacx.dayplan.core.openGo
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.prefs.SharedLocalPrefs
import dev.nacx.dayplan.sync.CameraQrSource
import dev.nacx.dayplan.sync.NsdBrowser
import dev.nacx.dayplan.sync.QrSource
import dev.nacx.dayplan.sync.ProcessForeground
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

    /** The phone's display preferences (read and written off the main thread). */
    lateinit var prefs: LocalPrefs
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
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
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
    }

    /** WorkManager initializes on demand (its startup initializer is removed in the manifest). */
    override val workManagerConfiguration: Configuration
        get() = Configuration.Builder().setMinimumLoggingLevel(android.util.Log.WARN).build()
}

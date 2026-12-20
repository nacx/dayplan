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
package dev.nacx.dayplan.sync

import android.content.Context
import android.util.Log
import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import dev.nacx.dayplan.core.LogcatSink
import java.util.concurrent.TimeUnit

/**
 * The background sync job: unique periodic work every [PERIOD_MINUTES] (the platform's minimum,
 * batched by Doze), only on a connected network. Schedule keeps a scheduled job as it is. Call off
 * the main thread (WorkManager opens its database on first use).
 */
class WorkManagerJobs(private val context: Context) : SyncJobs {
    override fun schedule() {
        val request = PeriodicWorkRequestBuilder<SyncWorker>(PERIOD_MINUTES, TimeUnit.MINUTES)
            .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
            .build()
        WorkManager.getInstance(context).enqueueUniquePeriodicWork(NAME, ExistingPeriodicWorkPolicy.KEEP, request)
        Log.i(LogcatSink.TAG, "background job scheduled")
    }

    override fun cancel() {
        WorkManager.getInstance(context).cancelUniqueWork(NAME)
        Log.i(LogcatSink.TAG, "background job cancelled")
    }

    companion object {
        /** The unique work's name. */
        const val NAME = "dayplan-sync"
        const val PERIOD_MINUTES = 15L
    }
}

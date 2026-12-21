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
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.UNAUTHORIZED_MESSAGE
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

/** What a background run does. */
enum class BackgroundRun { NOT_READY, IN_FOREGROUND, SYNC }

/** A background run syncs only with a ready core and the app out of the foreground (the loop covers it). */
fun backgroundRun(core: CoreState?, foreground: Boolean): BackgroundRun = when {
    core !is CoreState.Ready -> BackgroundRun.NOT_READY
    foreground -> BackgroundRun.IN_FOREGROUND
    else -> BackgroundRun.SYNC
}

/** Whether a run that ended with [error] (the bridge's message, null on success) cancels the job. */
fun cancelsTheJob(error: String?, unauthorized: String): Boolean = error == unauthorized

/**
 * The periodic background sync (docs/adr/0040): one bounded pass (the bridge's SyncNow, at most
 * [RUN_MS]) on the process's one core, then done. It always reports success, so an unreachable hub
 * never makes WorkManager retry in a loop; the sync status records the failure. A device the
 * worker removed cancels the job.
 */
class SyncWorker(context: Context, params: WorkerParameters) : CoroutineWorker(context, params) {
    override suspend fun doWork(): Result {
        val app = applicationContext as DayplanApp
        app.core.ensureOpen()
        val core = withTimeoutOrNull(OPEN_MS) { app.core.state.first { it !is CoreState.Starting } }
        when (backgroundRun(core, app.foreground.foreground.value)) {
            BackgroundRun.NOT_READY -> Log.i(LogcatSink.TAG, "background run: core not ready")
            BackgroundRun.IN_FOREGROUND -> Log.i(LogcatSink.TAG, "background run: skipped, in the foreground")
            BackgroundRun.SYNC -> {
                val ready = core as CoreState.Ready
                var error: String? = null
                // The app's hooks run around the pass (reminders: withdraw, then re-arm).
                app.backgroundHooks.aroundSync(ready) {
                    error = try {
                        withContext(Dispatchers.IO) { ready.handle.syncNow(RUN_MS) }
                        null
                    } catch (e: Exception) {
                        e.message ?: e.javaClass.simpleName
                    }
                }
                Log.i(LogcatSink.TAG, "background run: ${error ?: "ok"}")
                if (cancelsTheJob(error, UNAUTHORIZED_MESSAGE)) app.syncJobs.cancel()
            }
        }
        return Result.success()
    }

    companion object {
        /** The longest pass a background run makes. */
        const val RUN_MS = 60_000L

        /** How long a run waits for the core to open. */
        const val OPEN_MS = 10_000L
    }
}

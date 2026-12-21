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

import android.util.Log
import dev.nacx.dayplan.core.CoreHandle
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import dev.nacx.dayplan.proto.dayplan.v1.WatchSyncStatusRequest
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * When the phone syncs (docs/adr/0040-android-sync-triggers-and-discovery.md): while the app is in
 * the foreground and the core is ready, it follows the core's sync status; paired, the Go loop runs
 * (a pass at once, Watch, local writes pushed a moment later) and the background job is scheduled;
 * unpaired or removed, the loop stops and the job is cancelled. Leaving the foreground stops the
 * loop (work in flight is cancelled and retried at the next trigger) and the status stream; the
 * job stays as the last status left it. Nothing streams in the background (battery, ADR 0028).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class SyncDriver(
    private val holder: CoreHolder,
    private val foreground: ForegroundSource,
    private val jobs: SyncJobs,
    private val scope: CoroutineScope,
    private val io: CoroutineDispatcher = Dispatchers.IO,
) {
    /** The handle whose loop this driver started, or null when none runs. */
    @Volatile private var live: CoreHandle? = null

    /** Whether the job is scheduled (true), cancelled (false), or untouched since start (null). */
    @Volatile private var scheduled: Boolean? = null

    /** Starts following the foreground and the core. Call once per process. */
    fun start() {
        scope.launch {
            combine(foreground.foreground, holder.state) { fg, s -> if (fg) s as? CoreState.Ready else null }
                .distinctUntilChanged()
                .collectLatest { ready ->
                    if (ready == null) {
                        stopLive()
                        return@collectLatest
                    }
                    keptStream("sync driver", WatchSyncStatusRequest.getDefaultInstance()) { ready.sync.watchSyncStatus() }
                        .collect { follow(ready, it.status) }
                }
        }
    }

    private suspend fun follow(ready: CoreState.Ready, s: SyncStatus) {
        if (paired(s)) {
            if (live == null) {
                // Recorded before the call: if leaving the foreground cancels this block while Go's
                // Start runs, the next stopLive still stops the loop it started.
                live = ready.handle
                withContext(io + NonCancellable) { ready.handle.startSync() }
                Log.i(LogcatSink.TAG, "live sync started")
            }
            if (scheduled != true) {
                jobs.schedule()
                scheduled = true
            }
        } else {
            stopLive()
            if (scheduled != false) {
                jobs.cancel()
                scheduled = false
            }
        }
    }

    /** Stops the loop this driver started (StopSync takes up to a second: off the main thread). */
    private suspend fun stopLive() {
        val h = live ?: return
        live = null
        withContext(io + NonCancellable) { h.stopSync() }
        Log.i(LogcatSink.TAG, "live sync stopped")
    }

    private fun paired(s: SyncStatus) =
        s.role != SyncRole.SYNC_ROLE_OFF && s.role != SyncRole.SYNC_ROLE_UNSPECIFIED &&
            s.state != SyncState.SYNC_STATE_UNPAIRED && s.state != SyncState.SYNC_STATE_UNAUTHORIZED
}

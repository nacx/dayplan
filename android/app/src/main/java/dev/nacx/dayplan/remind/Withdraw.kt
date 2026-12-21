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

import android.util.Log
import com.connectrpc.ConnectException
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesResponse
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

/** The tasks of [change] whose reminder notification should go: removed, or completed (the Mac's rule). */
fun finishedOrRemoved(change: WatchChangesResponse): Set<String> =
    change.removedIdsList.toSet() + change.upsertedList.filter { it.phase == Phase.PHASE_DONE }.map { it.id }

/** Withdraws the notifications of the tasks [change] finished or removed. */
fun withdrawFinished(change: WatchChangesResponse, notes: ReminderNotifications) {
    for (id in finishedOrRemoved(change)) {
        notes.withdraw(id)
        Log.d(LogcatSink.TAG, "reminder notification withdrawn: $id")
    }
}

/**
 * Runs [block], withdrawing the notifications of tasks finished or removed meanwhile (the
 * background sync job's pass, a wake-up). The change stream is live before [block] starts (its
 * baseline arrived, or [LIVE_MS] passed); a stream that ends early only loses withdrawals.
 */
suspend fun <T> withdrawDuring(planner: PlannerServiceClientInterface, notes: ReminderNotifications, block: suspend () -> T): T = coroutineScope {
    val live = CompletableDeferred<Unit>()
    // On its own dispatcher: a block that blocks its thread (a sync pass) must not starve it.
    val watch = launch(Dispatchers.Default) {
        val stream = planner.watchChanges()
        try {
            stream.sendAndClose(WatchChangesRequest.getDefaultInstance())
            for (c in stream.responseChannel()) {
                live.complete(Unit)
                withdrawFinished(c, notes)
            }
        } catch (e: ConnectException) {
            Log.w(LogcatSink.TAG, "reminder withdraw: change stream ended: ${e.code}")
        } finally {
            live.complete(Unit)
            stream.receiveClose()
        }
    }
    withTimeoutOrNull(LIVE_MS) { live.await() }
    try {
        block()
    } finally {
        watch.cancel()
    }
}

/** How long [withdrawDuring] waits for the change stream's baseline. */
private const val LIVE_MS = 2_000L

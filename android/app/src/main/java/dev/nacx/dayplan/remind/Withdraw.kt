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
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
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
    // When the last change arrived: the block's changes reach this watcher after the block returns
    // (the bridge delivers a stream asynchronously), so the watch drains until the stream is quiet.
    val lastChange = java.util.concurrent.atomic.AtomicLong(System.currentTimeMillis())
    // On its own dispatcher: a block that blocks its thread (a sync pass) must not starve it.
    val watch = launch(Dispatchers.Default) {
        val stream = planner.watchChanges()
        try {
            stream.sendAndClose(WatchChangesRequest.getDefaultInstance())
            for (c in stream.responseChannel()) {
                live.complete(Unit)
                lastChange.set(System.currentTimeMillis())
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
        // Until quiet for DRAIN_MS, at most DRAIN_MAX_MS: changes the block made are still arriving.
        withContext(NonCancellable) {
            // Quiet is counted from the block's end at the earliest: its own changes come after it.
            lastChange.accumulateAndGet(System.currentTimeMillis(), ::maxOf)
            val end = System.currentTimeMillis() + DRAIN_MAX_MS
            while (watch.isActive && System.currentTimeMillis() < end && System.currentTimeMillis() - lastChange.get() < DRAIN_MS) delay(POLL_MS)
        }
        watch.cancel()
    }
}

/** How long the change stream must be quiet after the block before the watch ends. */
private const val DRAIN_MS = 500L

/** The longest the watch drains after the block. */
private const val DRAIN_MAX_MS = 3_000L

private const val POLL_MS = 50L

/** How long [withdrawDuring] waits for the change stream's baseline. */
private const val LIVE_MS = 2_000L

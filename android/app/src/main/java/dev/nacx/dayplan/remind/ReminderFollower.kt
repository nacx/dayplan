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
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.ReminderStatus
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.core.toInstant
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.time.Instant

/**
 * While the app is in the foreground and the core is ready (like the sync driver): follows the
 * next reminder, re-arming the wake-up on every change (a reminder moved or cleared by sync
 * included, spec AC-4), and withdraws the notifications of tasks completed or deleted (AC-9).
 * Nothing streams in the background: the sync job and the wake-ups re-arm there.
 */
class ReminderFollower(
    private val holder: CoreHolder,
    private val foreground: ForegroundSource,
    private val rearm: Rearm,
    private val wakeUps: WakeUps,
    private val notifications: ReminderNotifications,
    private val scope: CoroutineScope,
    private val io: CoroutineDispatcher = Dispatchers.IO,
) : ReminderStatus {
    private val nextState = MutableStateFlow<Instant?>(null)
    override val next: StateFlow<Instant?> get() = nextState

    override fun notificationsOn(): Boolean = notifications.enabled()

    override fun canExact(): Boolean = wakeUps.canExact()

    /** Starts following; call once. */
    @OptIn(ExperimentalCoroutinesApi::class)
    fun start() {
        scope.launch {
            combine(foreground.foreground, holder.state) { fg, s -> if (fg) s as? CoreState.Ready else null }
                .distinctUntilChanged()
                .collectLatest { ready ->
                    if (ready == null) {
                        nextState.value = null
                    } else {
                        follow(ready)
                    }
                }
        }
    }

    private suspend fun follow(ready: CoreState.Ready) = coroutineScope {
        launch {
            keptStream("next reminder", WatchNextReminderRequest.getDefaultInstance()) { ready.planner.watchNextReminder() }
                .collect { r ->
                    val at = if (r.hasRemindAt()) r.remindAt.toInstant() else null
                    nextState.value = at
                    try {
                        withContext(io) { rearm.apply(at) }
                    } catch (e: CancellationException) {
                        throw e
                    } catch (e: Exception) {
                        Log.w(LogcatSink.TAG, "reminder re-arm failed: ${e.javaClass.simpleName}: ${e.message}")
                    }
                }
        }
        launch {
            keptStream("reminder changes", WatchChangesRequest.getDefaultInstance()) { ready.planner.watchChanges() }
                .collect { c -> withContext(io) { withdrawFinished(c, notifications) } }
        }
    }
}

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

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log
import com.connectrpc.ConnectException
import com.connectrpc.getOrThrow
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.time.Clock
import java.util.UUID

/** A notification's snooze action: sets the reminder through the core, then re-arms. */
class SnoozeReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val snooze = Snooze.entries.firstOrNull { it.action == intent.action }
        val taskId = intent.getStringExtra(EXTRA_TASK)?.takeIf(::isTaskId)
        if (snooze == null || taskId == null) {
            Log.w(LogcatSink.TAG, "reminder snooze ignored: unknown action or task")
            return
        }
        onCore(context, "reminder snooze") { app, core ->
            app.notifications.withdraw(taskId)
            if (snoozeTask(core, taskId, snooze)) {
                pushQuietly(core)
                app.rearm(core.planner)
            }
        }
    }

    companion object {
        /** The extra naming the task to snooze. */
        const val EXTRA_TASK = "dev.nacx.dayplan.SNOOZE_TASK"
    }
}

/** Whether [id] is a task ID (a canonical UUID): anything else in an intent is ignored. */
fun isTaskId(id: String): Boolean = try {
    UUID.fromString(id).toString() == id.lowercase()
} catch (e: IllegalArgumentException) {
    false
}

/**
 * Sets [taskId]'s reminder to [snooze]'s instant from now (Go's rule, through the bridge). A failure
 * (the task was deleted or completed meanwhile, the core failed) is logged with the task ID only,
 * and shows nothing (spec AC-9). Returns whether the reminder was set.
 */
suspend fun snoozeTask(core: CoreState.Ready, taskId: String, snooze: Snooze, clock: Clock = Clock.systemDefaultZone()): Boolean = try {
    val at = core.handle.snoozeAt(snooze.choice, clock.millis(), clock.zone.id)
    val req = SetReminderRequest.newBuilder()
        .setClientId(REMINDER_CLIENT)
        .setTaskId(taskId)
        .setRemindAt(Timestamp.newBuilder().setSeconds(at / 1000).setNanos(((at % 1000) * 1_000_000).toInt()))
        .build()
    withContext(Dispatchers.IO) { core.planner.setReminder(req) }.getOrThrow()
    Log.d(LogcatSink.TAG, "reminder snoozed: $taskId (${snooze.choice})")
    true
} catch (e: CancellationException) {
    throw e
} catch (e: Exception) {
    val why = (e as? ConnectException)?.code?.toString() ?: e.javaClass.simpleName
    Log.w(LogcatSink.TAG, "reminder snooze failed: $taskId: $why")
    false
}

/** One short pass that pushes the snooze to the other devices; its failure is only logged. */
private suspend fun pushQuietly(core: CoreState.Ready) {
    try {
        withContext(Dispatchers.IO) { core.handle.syncNow(PUSH_MS) }
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        Log.d(LogcatSink.TAG, "reminder snooze push: ${e.message}")
    }
}

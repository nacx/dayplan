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
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.firstOf
import dev.nacx.dayplan.core.toInstant
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderRequest
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.time.Clock
import java.time.Instant
import kotlin.time.Duration

/**
 * The wake-up for the core's [next] reminder (null: none) at [now]. Notifications off → none: the
 * phone consumes nothing, so the other devices still show every reminder. A past [next] arms at
 * once, except right after a wake-up that didn't settle ([afterWake]): then [RETRY_MS] from now.
 */
fun arm(next: Instant?, now: Instant, notificationsOn: Boolean, canExact: Boolean, afterWake: Boolean): Arm = when {
    next == null || !notificationsOn -> Arm.None
    afterWake && !next.isAfter(now) -> Arm.At(now.plusMillis(RETRY_MS), canExact)
    else -> Arm.At(next, canExact)
}

/** A wake-up run is settled when nothing due or held remains: no next reminder, or one beyond [END_MARGIN_MS]. */
fun settled(next: Instant?, now: Instant): Boolean = next == null || next.isAfter(now.plusMillis(END_MARGIN_MS))

/** How a hold's sync pass ended, when it says whether a later pass can help. */
enum class SyncPassError { NOT_PAIRED, UNAUTHORIZED, OTHER }

/** Whether the hold loop runs another pass: still unsettled, paired and authorized, and time [left]. */
fun holdPass(settled: Boolean, lastError: SyncPassError?, left: Duration): Boolean =
    !settled && lastError != SyncPassError.NOT_PAIRED && lastError != SyncPassError.UNAUTHORIZED && left.isPositive()

/** A sync pass's error [message] (null: none) as a [SyncPassError], given the bridge's fixed messages. */
fun syncPassError(message: String?, notPaired: String, unauthorized: String): SyncPassError? = when (message) {
    null -> null
    notPaired -> SyncPassError.NOT_PAIRED
    unauthorized -> SyncPassError.UNAUTHORIZED
    else -> SyncPassError.OTHER
}

/** Arms the one wake-up from the core's next reminder. One per process: reads and arms under one lock. */
class Rearm(
    private val wakeUps: WakeUps,
    private val notifications: ReminderNotifications,
    private val clock: Clock = Clock.systemUTC(),
) {
    private val lock = Mutex()

    /** Reads WatchNextReminder's current value from [planner] and applies it. */
    suspend operator fun invoke(planner: PlannerServiceClientInterface, afterWake: Boolean = false): Arm = lock.withLock {
        val res = firstOf(WatchNextReminderRequest.getDefaultInstance()) { planner.watchNextReminder() }
        set(if (res.hasRemindAt()) res.remindAt.toInstant() else null, afterWake)
    }

    /** Applies a next reminder the caller already has. */
    suspend fun apply(next: Instant?, afterWake: Boolean = false): Arm = lock.withLock { set(next, afterWake) }

    private fun set(next: Instant?, afterWake: Boolean): Arm {
        val a = arm(next, clock.instant(), notifications.enabled(), wakeUps.canExact(), afterWake)
        when (a) {
            Arm.None -> {
                wakeUps.cancel()
                Log.d(LogcatSink.TAG, "reminder wake-up cancelled: ${if (next == null) "no reminder" else "notifications off"}")
            }
            is Arm.At -> {
                wakeUps.arm(a.at, a.exact)
                Log.d(LogcatSink.TAG, "reminder wake-up armed at ${a.at} (${if (a.exact) "exact" else "inexact"})")
            }
        }
        return a
    }
}

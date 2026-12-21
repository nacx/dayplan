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
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.toInstant
import dev.nacx.dayplan.proto.dayplan.v1.DueReminder
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchRemindersRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.time.Clock
import java.time.Instant
import java.time.LocalDate

/** What a wake-up did. */
data class WakeResult(val posted: Int, val settled: Boolean, val arm: Arm)

/**
 * One wake-up: watch the due reminders and the next instant until nothing due or held remains
 * (or [WAKE_MAX_MS]), post each due reminder, release a hold with sync passes, push the
 * consumption, and re-arm (docs/adr/0042-android-reminder-delivery.md).
 *
 * The core consumes a reminder when it sends it to the registered watchers, and it announces the
 * next instant before it delivers the reminder of the same instant. So the run never ends on the
 * next instant alone: it ends once the next reminder is beyond [END_MARGIN_MS] (or none) and the
 * due stream has been quiet for [DRAIN_QUIET_MS], checked again just before the streams close.
 */
class WakeRun(
    private val notifications: ReminderNotifications,
    private val rearm: Rearm,
    private val clock: Clock = Clock.systemDefaultZone(),
) {
    private sealed interface Event {
        class Due(val reminder: DueReminder) : Event
        class Next(val at: Instant?) : Event
    }

    /** Never throws; logs. */
    suspend fun run(ready: CoreState.Ready): WakeResult {
        Log.d(LogcatSink.TAG, "reminder wake-up fired")
        if (!notifications.enabled()) {
            // Consume nothing: the other devices still show every reminder (spec AC-12).
            return WakeResult(0, true, rearmSafely(ready, afterWake = false))
        }
        var posted = 0
        var next: Instant? = null
        var haveNext = false
        try {
            coroutineScope {
                val events = Channel<Event>(Channel.UNLIMITED)
                val streams = listOf(
                    launch { dueReminders(ready, events) },
                    launch { nextReminders(ready, events) },
                )
                val deadline = clock.millis() + WAKE_MAX_MS
                var quietSince = clock.millis()
                var wasSettled = false
                while (true) {
                    val now = clock.millis()
                    if (now >= deadline) break
                    val isSettled = haveNext && settled(next, Instant.ofEpochMilli(now))
                    if (isSettled && !wasSettled) quietSince = now
                    wasSettled = isSettled
                    if (isSettled && now - quietSince >= DRAIN_QUIET_MS) break
                    val wait = if (isSettled) DRAIN_QUIET_MS - (now - quietSince) else minOf(POLL_MS, deadline - now)
                    when (val ev = withTimeoutOrNull(wait) { events.receive() }) {
                        is Event.Due -> {
                            post(ev.reminder)
                            posted++
                            quietSince = clock.millis()
                        }
                        is Event.Next -> {
                            next = ev.at
                            haveNext = true
                        }
                        null -> {}
                    }
                }
                streams.forEach { it.cancel() }
                // Whatever arrived before the streams closed is consumed: show it.
                while (true) {
                    val ev = events.tryReceive().getOrNull() ?: break
                    if (ev is Event.Due) {
                        post(ev.reminder)
                        posted++
                    }
                }
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            Log.w(LogcatSink.TAG, "reminder wake-up failed: ${e.javaClass.simpleName}: ${e.message}")
        }
        val done = haveNext && settled(next, clock.instant())
        if (!done) Log.w(LogcatSink.TAG, "reminder wake-up ended unsettled (next $next)")
        return WakeResult(posted, done, rearmSafely(ready, afterWake = !done))
    }

    private suspend fun dueReminders(ready: CoreState.Ready, events: Channel<Event>) {
        val stream = ready.planner.watchReminders()
        try {
            stream.sendAndClose(WatchRemindersRequest.getDefaultInstance())
            for (r in stream.responseChannel()) if (r.hasReminder()) events.send(Event.Due(r.reminder))
        } catch (e: ConnectException) {
            Log.w(LogcatSink.TAG, "reminder wake-up: due stream ended: ${e.code}")
        } finally {
            stream.receiveClose()
        }
    }

    private suspend fun nextReminders(ready: CoreState.Ready, events: Channel<Event>) {
        val stream = ready.planner.watchNextReminder()
        try {
            stream.sendAndClose(WatchNextReminderRequest.getDefaultInstance())
            for (r in stream.responseChannel()) events.send(Event.Next(if (r.hasRemindAt()) r.remindAt.toInstant() else null))
        } catch (e: ConnectException) {
            Log.w(LogcatSink.TAG, "reminder wake-up: next stream ended: ${e.code}")
        } finally {
            stream.receiveClose()
        }
    }

    private fun post(r: DueReminder) {
        val day = if (r.hasDay()) LocalDate.of(r.day.year, r.day.month, r.day.day) else null
        notifications.post(ReminderNote(r.taskId, r.title, day, r.remindAt.toInstant(), r.late), clock.instant())
    }

    private suspend fun rearmSafely(ready: CoreState.Ready, afterWake: Boolean): Arm = try {
        rearm(ready.planner, afterWake)
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        Log.w(LogcatSink.TAG, "reminder re-arm failed: ${e.javaClass.simpleName}: ${e.message}")
        Arm.None
    }

    private companion object {
        /** How often an unsettled run re-reads the clock while nothing arrives. */
        const val POLL_MS = 250L
    }
}

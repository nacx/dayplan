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
import dev.nacx.dayplan.core.NOT_PAIRED_MESSAGE
import dev.nacx.dayplan.core.UNAUTHORIZED_MESSAGE
import dev.nacx.dayplan.core.toInstant
import dev.nacx.dayplan.proto.dayplan.v1.DueReminder
import dev.nacx.dayplan.proto.dayplan.v1.WatchNextReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchRemindersRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import kotlin.time.Duration.Companion.milliseconds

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
    /** A sync pass's error message as a [SyncPassError] (the bridge's messages; tests pass their own). */
    private val passError: (String?) -> SyncPassError? = { syncPassError(it, NOT_PAIRED_MESSAGE, UNAUTHORIZED_MESSAGE) },
    private val io: CoroutineDispatcher = Dispatchers.IO,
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
        // Written by the event loop, read by the hold loop.
        val nextSeen = MutableStateFlow<Instant?>(null)
        var next: Instant? = null
        var haveNext = false
        try {
            coroutineScope {
                val events = Channel<Event>(Channel.UNLIMITED)
                // A task finished or deleted (here or by the hold's sync) loses its notification.
                val streams = listOf(
                    launch { withdrawDuring(ready.planner, notifications) { awaitCancellation() } },
                    launch { dueReminders(ready, events) },
                    launch { nextReminders(ready, events) },
                )
                val deadline = clock.millis() + WAKE_MAX_MS
                // A reminder held late (ADR 0037) waits for a sync attempt that starts after it; the
                // loop is stopped in the background, so the run starts passes itself, paired only.
                val hold = launch { holdPasses(ready, nextSeen, deadline) }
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
                            nextSeen.value = ev.at
                        }
                        null -> {}
                    }
                }
                hold.cancel()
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
        // Push the consumption, so the other devices learn it before their own late hold ends.
        if (posted > 0) syncPass(ready, PUSH_MS)
        return WakeResult(posted, done, rearmSafely(ready, afterWake = !done))
    }

    /**
     * While the next reminder is a minute or more in the past (held: the core waits for a sync
     * attempt that starts after it), runs bounded sync passes, pausing [HOLD_PAUSE_MS] between them,
     * until it isn't, the phone turns out unpaired or unauthorized, or [deadline].
     */
    private suspend fun holdPasses(ready: CoreState.Ready, next: MutableStateFlow<Instant?>, deadline: Long) {
        var last: SyncPassError? = null
        while (true) {
            val now = clock.instant()
            val n = next.value
            val held = n != null && !n.isAfter(now.minusMillis(LATE_MS))
            if (held) {
                val left = (deadline - clock.millis()).milliseconds
                if (!holdPass(false, last, left)) return
                last = syncPass(ready, minOf(HOLD_PASS_MS, left.inWholeMilliseconds.coerceAtLeast(MIN_PASS_MS)))
                delay(HOLD_PAUSE_MS)
            } else {
                delay(POLL_MS)
            }
        }
    }

    /** One bounded sync pass (the bridge's SyncNow); its error, if any. */
    private suspend fun syncPass(ready: CoreState.Ready, timeoutMs: Long): SyncPassError? {
        val error = try {
            withContext(io) { ready.handle.syncNow(timeoutMs) }
            null
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            e.message ?: e.javaClass.simpleName
        }
        Log.d(LogcatSink.TAG, "reminder wake-up: sync pass ${error ?: "ok"}")
        return if (error == null) null else passError(error)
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
        Log.d(LogcatSink.TAG, "reminder notification posted: ${r.taskId} at ${r.remindAt.toInstant()}${if (r.late) " (late)" else ""}")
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

        /** A reminder this far overdue is late, so the core may hold it (ADR 0031: a minute). */
        const val LATE_MS = 60_000L

        /** The bridge clamps a pass to at least a second. */
        const val MIN_PASS_MS = 1_000L
    }
}

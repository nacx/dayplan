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
package dev.nacx.dayplan.core

import android.util.Log
import com.connectrpc.ConnectException
import com.connectrpc.ServerOnlyStreamInterface
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import java.time.Clock
import java.time.Instant
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds

/** The first wait before resubscribing to a dropped stream (the desktop's RESYNC_MIN_MS). */
val RESUBSCRIBE_MIN: Duration = 500.milliseconds

/** The longest wait between resubscribes (the desktop's RESYNC_MAX_MS). */
val RESUBSCRIBE_MAX: Duration = 30.seconds

private const val MINUTE_MS = 60_000L

/**
 * A core stream kept open: [open] is called again after the stream ends or fails, after a backoff
 * that doubles from [RESUBSCRIBE_MIN] to [RESUBSCRIBE_MAX] and restarts once a message arrives.
 * The logs say when the stream (named [label]) dropped and recovered. Collect it off the main
 * thread (the generated client works on the calling thread).
 */
fun <Req, Res> keptStream(label: String, request: Req, open: suspend () -> ServerOnlyStreamInterface<Req, Res>): Flow<Res> = flow {
    var backoff = RESUBSCRIBE_MIN
    var retries = 0
    var down = false
    while (true) {
        val stream = open()
        var reason = "ended"
        try {
            stream.sendAndClose(request)
            for (v in stream.responseChannel()) {
                if (down) Log.i(LogcatSink.TAG, "$label stream recovered after $retries retries")
                down = false
                retries = 0
                backoff = RESUBSCRIBE_MIN
                emit(v)
            }
        } catch (e: ConnectException) {
            reason = e.code.toString()
        } finally {
            stream.receiveClose()
        }
        if (!down) Log.w(LogcatSink.TAG, "$label stream dropped: $reason")
        down = true
        retries++
        delay(backoff)
        backoff = minOf(backoff * 2, RESUBSCRIBE_MAX)
    }
}

/**
 * The first message of a server stream opened with [open] for [request], then the stream is closed:
 * for latest-value streams that send their current value at once (WatchNextReminder). Off the main thread.
 */
suspend fun <Req, Res> firstOf(request: Req, open: suspend () -> ServerOnlyStreamInterface<Req, Res>): Res {
    val stream = open()
    try {
        stream.sendAndClose(request)
        return stream.responseChannel().receive()
    } finally {
        stream.receiveClose()
    }
}

/** [clock]'s instant now and at every minute boundary, for texts that age ("5 min ago", "soon"). */
fun minutes(clock: Clock): Flow<Instant> = flow {
    while (true) {
        val now = clock.instant()
        emit(now)
        delay(maxOf(1L, MINUTE_MS - now.toEpochMilli() % MINUTE_MS))
    }
}

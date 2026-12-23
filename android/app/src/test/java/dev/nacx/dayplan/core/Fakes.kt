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

import com.google.protobuf.MessageLite
import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer

/** A [Transport] answering unary calls with [unary] and streams with [stream], recording each call. */
class FakeTransport(
    var unary: (path: String, headers: String, body: ByteArray) -> TransportResponse = { _, _, _ -> TransportResponse(200, "", ByteArray(0)) },
    var stream: (path: String, listener: TransportListener) -> StreamHandle = { _, _ -> StreamHandle {} },
) : Transport {
    val threads = mutableListOf<String>()
    val paths = mutableListOf<String>()

    override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse {
        synchronized(this) {
            threads += Thread.currentThread().name
            paths += path
        }
        return unary(path, headers, body)
    }

    override fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle {
        synchronized(this) {
            threads += Thread.currentThread().name
            paths += path
        }
        return stream(path, listener)
    }
}

/** A [CoreHandle] counting its calls. */
class FakeHandle : CoreHandle {
    var closes = 0
    /** Every sync call, in order: "start", "stop", "once", "now:<timeoutMs>". */
    val syncCalls = java.util.concurrent.CopyOnWriteArrayList<String>()
    /** What syncNow does (default: returns); throw to fail it. */
    @Volatile var onSyncNow: (Long) -> Unit = {}
    /** What parseLink answers. */
    @Volatile var links: (String) -> LinkInfo? = { null }
    /** What startSync does after recording the call (default: returns). */
    @Volatile var onStartSync: () -> Unit = {}
    override fun startSync() {
        syncCalls += "start"
        onStartSync()
    }
    override fun stopSync() { syncCalls += "stop" }
    override fun syncOnce() { syncCalls += "once" }
    override fun syncNow(timeoutMs: Long) {
        syncCalls += "now:$timeoutMs"
        onSyncNow(timeoutMs)
    }
    override fun parseLink(text: String): LinkInfo? = links(text)
    /** Every snoozeAt call: "<choice>@<nowMs>@<zone>". */
    val snoozes = java.util.concurrent.CopyOnWriteArrayList<String>()
    /** What snoozeAt answers (default: [nowMs] + 10 minutes); throw to fail it. */
    @Volatile var onSnoozeAt: (String, Long, String) -> Long = { _, now, _ -> now + 600_000L }
    override fun snoozeAt(choice: String, nowMs: Long, zone: String): Long {
        snoozes += "$choice@$nowMs@$zone"
        return onSnoozeAt(choice, nowMs, zone)
    }
    /** What reminderPresets answers (default: none offered). */
    @Volatile var onReminderPresets: (Long, String) -> ReminderPresets = { _, _ -> ReminderPresets(null, null, null, null) }
    override fun reminderPresets(nowMs: Long, zone: String): ReminderPresets = onReminderPresets(nowMs, zone)
    /** What toggleTaskLine answers (default: the notes unchanged). */
    @Volatile var onToggleTaskLine: (String, Int) -> String = { md, _ -> md }
    override fun toggleTaskLine(md: String, line: Int): String = onToggleTaskLine(md, line)
    override fun close() {
        closes++
    }
}

/** A Connect envelope: flags, big-endian length, payload. */
fun envelope(payload: ByteArray, flags: Int = 0): ByteArray {
    val out = ByteArrayOutputStream()
    out.write(flags)
    out.write(ByteBuffer.allocate(4).putInt(payload.size).array())
    out.write(payload)
    return out.toByteArray()
}

/** A message envelope. */
fun envelope(m: MessageLite): ByteArray = envelope(m.toByteArray())

/** The end-of-stream envelope of a successful Connect stream. */
fun endOfStream(): ByteArray = envelope("{}".toByteArray(), flags = 2)

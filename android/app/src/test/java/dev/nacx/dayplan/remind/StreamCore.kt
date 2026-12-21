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

import com.google.protobuf.MessageLite
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.envelope
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.fail
import java.io.File
import java.time.Instant
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/** A fake core whose server streams the test drives by procedure name (WatchReminders, WatchNextReminder…). */
class StreamCore(scope: CoroutineScope) {
    /** One open stream: the test sends messages on it. */
    class Stream(private val l: TransportListener) {
        private val ready = CountDownLatch(1)
        @Volatile var cancelled = false

        init {
            Thread {
                l.onHeaders(200, "Content-Type: application/connect+proto\n")
                ready.countDown()
            }.start()
        }

        fun send(m: MessageLite) {
            ready.await(5, TimeUnit.SECONDS)
            l.onData(envelope(m))
        }
    }

    val handle = FakeHandle()
    val streams: MutableList<Pair<String, Stream>> = Collections.synchronizedList(mutableListOf())

    /** What a new stream gets at once, by procedure name (e.g. the primed next reminder). */
    @Volatile var onOpen: (String, Stream) -> Unit = { _, _ -> }

    val transport = FakeTransport(stream = { path, l ->
        val name = path.substringAfterLast('/')
        val s = Stream(l)
        streams += name to s
        onOpen(name, s)
        StreamHandle { s.cancelled = true }
    })

    val holder = CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(transport, handle) }

    /** The open core. */
    fun ready(): CoreState.Ready = runBlocking {
        holder.ensureOpen()
        holder.state.first { it is CoreState.Ready } as CoreState.Ready
    }

    /** The [n]th stream opened for [name] (1-based), waiting for it. */
    fun stream(name: String, n: Int = 1): Stream {
        waitFor("$name stream $n") { streams.count { it.first == name } >= n }
        return synchronized(streams) { streams.filter { it.first == name }[n - 1].second }
    }

    fun opened(name: String): Int = synchronized(streams) { streams.count { it.first == name } }

    companion object {
        fun waitFor(what: String, ok: () -> Boolean) {
            val deadline = System.currentTimeMillis() + 5_000
            while (!ok()) {
                if (System.currentTimeMillis() > deadline) fail(what)
                Thread.sleep(5)
            }
        }

        fun ts(at: Instant): Timestamp = Timestamp.newBuilder().setSeconds(at.epochSecond).setNanos(at.nano).build()
    }
}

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
package dev.nacx.dayplan.sync

import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import dev.nacx.dayplan.proto.dayplan.v1.WatchSyncStatusResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File
import java.util.Collections
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

/** The sync driver: the loop and the job follow foreground × paired (AC-16, AC-18, AC-20, AC-22). */
class SyncDriverTest {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @After
    fun tearDown() = scope.cancel()

    private class Fg : ForegroundSource {
        override val foreground = MutableStateFlow(false)
    }

    private class Jobs : SyncJobs {
        val calls = CopyOnWriteArrayList<String>()
        override fun schedule() { calls += "schedule" }
        override fun cancel() { calls += "cancel" }
    }

    private class Stream(private val l: TransportListener, private val open: AtomicInteger) {
        private val ready = CountDownLatch(1)

        init {
            open.incrementAndGet()
            Thread {
                l.onHeaders(200, "Content-Type: application/connect+proto\n")
                ready.countDown()
            }.start()
        }

        fun send(s: SyncStatus) {
            ready.await(5, TimeUnit.SECONDS)
            l.onData(envelope(WatchSyncStatusResponse.newBuilder().setStatus(s).build()))
        }

        fun cancelled() = open.decrementAndGet()
    }

    private class Core {
        val open = AtomicInteger()
        val streams: MutableList<Stream> = Collections.synchronizedList(mutableListOf())
        val handle = FakeHandle()
        val transport = FakeTransport(stream = { path, l ->
            if (path.endsWith("/WatchSyncStatus")) {
                val s = Stream(l, open)
                streams += s
                StreamHandle { s.cancelled() }
            } else {
                StreamHandle {}
            }
        })

        fun stream(n: Int): Stream {
            waitFor("status stream $n") { streams.size >= n }
            return streams[n - 1]
        }
    }

    private fun start(core: Core, fg: Fg, jobs: Jobs) {
        val holder = CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, core.handle) }
        holder.ensureOpen()
        SyncDriver(holder, fg, jobs, scope).start()
    }

    private fun status(state: SyncState) = SyncStatus.newBuilder().setState(state)
        .setRole(if (state == SyncState.SYNC_STATE_UNPAIRED) SyncRole.SYNC_ROLE_OFF else SyncRole.SYNC_ROLE_JOINED).build()

    // AC-16, AC-18, AC-20: paired in the foreground, the loop runs and the job is scheduled; the
    // background stops the loop and the stream and keeps the job; the foreground starts it again.
    @Test
    fun theLoopFollowsTheForeground() {
        val core = Core()
        val fg = Fg()
        val jobs = Jobs()
        start(core, fg, jobs)
        Thread.sleep(100)
        assertEquals("no stream in the background", 0, core.streams.size)
        fg.foreground.value = true
        core.stream(1).send(status(SyncState.SYNC_STATE_SYNCING))
        waitFor("the loop started") { core.handle.syncCalls == listOf("start") }
        assertEquals(listOf("schedule"), jobs.calls)
        core.stream(1).send(status(SyncState.SYNC_STATE_OFFLINE))
        Thread.sleep(50)
        assertEquals("one start, one schedule", listOf("start"), core.handle.syncCalls)
        assertEquals(listOf("schedule"), jobs.calls)

        fg.foreground.value = false
        waitFor("the loop stopped") { core.handle.syncCalls == listOf("start", "stop") }
        waitFor("the stream ended") { core.open.get() == 0 }
        assertEquals("the job stays", listOf("schedule"), jobs.calls)

        fg.foreground.value = true
        core.stream(2).send(status(SyncState.SYNC_STATE_SYNCING))
        waitFor("started again") { core.handle.syncCalls == listOf("start", "stop", "start") }
    }

    // AC-18 (review r1 FX-1): leaving the foreground while Go's Start is still running stops the
    // loop it started, once Start returns.
    @Test
    fun backgroundDuringStartStillStops() {
        val core = Core()
        val fg = Fg()
        val jobs = Jobs()
        val release = CountDownLatch(1)
        core.handle.onStartSync = { release.await(5, TimeUnit.SECONDS) }
        start(core, fg, jobs)
        fg.foreground.value = true
        core.stream(1).send(status(SyncState.SYNC_STATE_SYNCING))
        waitFor("Start called") { core.handle.syncCalls == listOf("start") }
        fg.foreground.value = false
        Thread.sleep(50)
        release.countDown()
        waitFor("the loop stopped after Start returned") { core.handle.syncCalls == listOf("start", "stop") }
    }

    // AC-22: unpaired, nothing starts and the job is cancelled.
    @Test
    fun unpairedNeverStarts() {
        val core = Core()
        val fg = Fg()
        val jobs = Jobs()
        start(core, fg, jobs)
        fg.foreground.value = true
        core.stream(1).send(status(SyncState.SYNC_STATE_UNPAIRED))
        waitFor("the job cancelled") { jobs.calls == listOf("cancel") }
        fg.foreground.value = false
        Thread.sleep(100)
        assertTrue("no sync call: ${core.handle.syncCalls}", core.handle.syncCalls.isEmpty())
    }

    // AC-20, AC-25, AC-27: unpairing or being removed stops the loop and cancels the job.
    @Test
    fun unpairOrRemovalStops() {
        for (end in listOf(SyncState.SYNC_STATE_UNPAIRED, SyncState.SYNC_STATE_UNAUTHORIZED)) {
            val core = Core()
            val fg = Fg()
            val jobs = Jobs()
            start(core, fg, jobs)
            fg.foreground.value = true
            core.stream(1).send(status(SyncState.SYNC_STATE_SYNCING))
            waitFor("started") { core.handle.syncCalls == listOf("start") }
            core.stream(1).send(status(end))
            waitFor("$end stops the loop") { core.handle.syncCalls == listOf("start", "stop") }
            waitFor("$end cancels the job") { jobs.calls == listOf("schedule", "cancel") }
        }
    }

    private companion object {
        fun waitFor(what: String, ok: () -> Boolean) {
            val deadline = System.currentTimeMillis() + 5_000
            while (!ok()) {
                if (System.currentTimeMillis() > deadline) fail(what)
                Thread.sleep(5)
            }
        }
    }
}

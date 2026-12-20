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


package dev.nacx.dayplan.shell

import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.endOfStream
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.proto.dayplan.v1.WatchPendingCountResponse
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.cancel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.flow.take
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZoneOffset
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger
import kotlin.time.Duration.Companion.milliseconds

@OptIn(ExperimentalCoroutinesApi::class)
class ShellViewModelTest {
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    @Before
    fun setUp() = Dispatchers.setMain(main)

    private val vms = mutableListOf<ShellViewModel>()

    private fun vm(holder: CoreHolder, clock: Clock, retry: kotlin.time.Duration = 1000.milliseconds) =
        ShellViewModel(holder, clock, retry).also { vms += it }

    @After
    fun tearDown() {
        // Stop the view models (their state keeps a 5 s subscription) and drain Main before
        // resetting it, or resetMain races their last dispatch.
        vms.forEach { it.viewModelScope.cancel() }
        scope.cancel()
        runBlocking(main) {}
        Dispatchers.resetMain()
        main.close()
    }

    /** A stream that sends [counts] then, unless [hold], ends. */
    private fun counts(listener: TransportListener, counts: List<Int>, hold: Boolean): StreamHandle {
        Thread {
            listener.onHeaders(200, "Content-Type: application/connect+proto\n")
            for (c in counts) listener.onData(envelope(WatchPendingCountResponse.newBuilder().setCount(c).build()))
            if (!hold) {
                listener.onData(endOfStream())
                listener.onEnd("", "")
            }
        }.start()
        return StreamHandle { }
    }

    private fun holder(t: FakeTransport, fail: String? = null) =
        CoreHolder({ File("/tmp") }, "", scope) { _, _, _ ->
            if (fail != null) throw Exception(fail)
            Opened(t, FakeHandle())
        }.also { it.ensureOpen() }

    private val fixed = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC)

    @Test
    fun followsThePendingCount() = runBlocking {
        val t = FakeTransport(stream = { _, l -> counts(l, listOf(0, 3), hold = true) })
        val vm = vm(holder(t), fixed)
        withTimeout(5_000) { vm.state.first { it.count == 3 } }
        assertEquals(LocalDate.of(2026, 12, 1), vm.state.value.date)
        assertNull(vm.state.value.failure)
    }

    @Test
    fun resubscribesWhenTheStreamEndsAndKeepsTheLastCount() = runBlocking {
        val opened = AtomicInteger()
        val t = FakeTransport(stream = { _, l ->
            if (opened.incrementAndGet() == 1) counts(l, listOf(2), hold = false) else counts(l, listOf(5), hold = true)
        })
        val vm = vm(holder(t), fixed, retry = 50.milliseconds)
        val seen = mutableListOf<Int?>()
        val job = launch(Dispatchers.Default) { vm.state.collect { seen += it.count } }
        withTimeout(5_000) { vm.state.first { it.count == 5 } }
        job.cancel()
        // Between the two streams the screen keeps 2: no null after the first count.
        val afterFirst = seen.dropWhile { it != 2 }
        assertEquals(listOf(2, 5), afterFirst.distinct())
        assertEquals(2, opened.get())
    }

    @Test
    fun aFailedCoreShowsItsReason() = runBlocking {
        val vm = vm(holder(FakeTransport(), fail = "file is not a database"), fixed)
        val s = withTimeout(5_000) { vm.state.first { it.failure != null } }
        assertEquals("file is not a database", s.failure)
        assertNull(s.count)
    }

    @Test
    fun theDateIsRecomputedOnResume() = runBlocking {
        var now = Instant.parse("2026-12-01T23:59:00Z")
        val clock = object : Clock() {
            override fun getZone(): ZoneId = ZoneOffset.UTC
            override fun withZone(zone: ZoneId?): Clock = this
            override fun instant(): Instant = now
        }
        val t = FakeTransport(stream = { _, l -> counts(l, listOf(1), hold = true) })
        val vm = vm(holder(t), clock)
        withTimeout(5_000) { vm.state.first { it.count == 1 } }
        now = Instant.parse("2026-12-02T00:01:00Z")
        vm.onResume()
        val s = withTimeout(5_000) { vm.state.first { it.date == LocalDate.of(2026, 12, 2) } }
        assertEquals(1, s.count)
    }
}

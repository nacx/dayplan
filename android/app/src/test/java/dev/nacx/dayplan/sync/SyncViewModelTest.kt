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

import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.core.FakeTransport
import dev.nacx.dayplan.core.LinkInfo
import dev.nacx.dayplan.core.LinkKind
import dev.nacx.dayplan.core.Opened
import dev.nacx.dayplan.core.StreamHandle
import dev.nacx.dayplan.core.TransportListener
import dev.nacx.dayplan.core.TransportResponse
import dev.nacx.dayplan.core.envelope
import dev.nacx.dayplan.core.resetMainAfter
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerResponse
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncResponse
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import dev.nacx.dayplan.proto.dayplan.v1.WatchSyncStatusResponse
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

/**
 * The sync view model over the real generated client and a [FakeTransport] playing the core's
 * SyncControlService (AC-1, AC-23..AC-27, JVM parts; README: test/acceptance/android-sync).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class SyncViewModelTest {
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val vms = mutableListOf<SyncViewModel>()
    private val collectors = mutableListOf<Job>()
    private val now = Instant.parse("2026-12-20T12:50:00Z")
    private val clock = Clock.fixed(now, ZoneOffset.UTC)

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() {
        collectors.forEach { it.cancel() }
        resetMainAfter(main, vms, scope)
    }

    /** One WatchSyncStatus stream the fake core opened. */
    private class StatusStream(private val listener: TransportListener) {
        private val headersSent = CountDownLatch(1)

        init {
            Thread {
                listener.onHeaders(200, "Content-Type: application/connect+proto\n")
                headersSent.countDown()
            }.start()
        }

        fun send(s: SyncStatus) {
            headersSent.await(5, TimeUnit.SECONDS)
            listener.onData(envelope(WatchSyncStatusResponse.newBuilder().setStatus(s).build()))
        }
    }

    /** The fake core: status streams in opening order, ResetSync calls counted. */
    private class FakeCore {
        val streams: MutableList<StatusStream> = Collections.synchronizedList(mutableListOf())
        val resets = AtomicInteger()
        val joins = AtomicInteger()
        val handle = FakeHandle().also { h ->
            h.links = { t -> if (t.trim().startsWith("dayplan://pair?")) LinkInfo(LinkKind.PAIR, listOf("192.168.1.20:7443")) else null }
        }

        /** JoinWorker's answer: null for success, else a Connect error code (JSON name). */
        @Volatile var joinError: String? = null

        val transport = FakeTransport(
            unary = { path, _, _ ->
                if (path.endsWith("/JoinWorker")) {
                    joins.incrementAndGet()
                    val code = joinError
                    if (code == null) {
                        TransportResponse(200, "Content-Type: application/proto\n", JoinWorkerResponse.getDefaultInstance().toByteArray())
                    } else {
                        TransportResponse(400, "Content-Type: application/json\n", """{"code":"$code","message":"x"}""".toByteArray())
                    }
                } else if (path.endsWith("/ResetSync")) {
                    resets.incrementAndGet()
                    TransportResponse(200, "Content-Type: application/proto\n", ResetSyncResponse.getDefaultInstance().toByteArray())
                } else {
                    TransportResponse(404, "Content-Type: application/json\n", """{"code":"unimplemented"}""".toByteArray())
                }
            },
            stream = { path, l ->
                if (path.endsWith("/WatchSyncStatus")) streams += StatusStream(l)
                StreamHandle {}
            },
        )

        fun stream(n: Int = 1): StatusStream {
            val deadline = System.currentTimeMillis() + 10_000
            while (streams.size < n) {
                if (System.currentTimeMillis() > deadline) fail("WatchSyncStatus stream $n never opened")
                Thread.sleep(5)
            }
            return streams[n - 1]
        }
    }

    private fun vm(core: FakeCore): SyncViewModel {
        val holder = CoreHolder({ File("/tmp") }, "", scope, Dispatchers.IO) { _, _, _ -> Opened(core.transport, core.handle) }
        holder.ensureOpen()
        return SyncViewModel(holder, clock).also { vm ->
            vms += vm
            collectors += scope.launch { vm.state.collect {} }
            collectors += scope.launch { vm.entry.collect {} }
        }
    }

    private suspend fun <T> StateFlow<T>.await(what: String, ok: (T) -> Boolean): T = try {
        withTimeout(10_000) { first(ok) }
    } catch (e: Exception) {
        throw AssertionError("$what: never reached; the state is $value", e)
    }

    private fun ts(i: Instant) = Timestamp.newBuilder().setSeconds(i.epochSecond).build()

    private fun status(state: SyncState, b: SyncStatus.Builder.() -> Unit = {}) =
        SyncStatus.newBuilder().setRole(if (state == SyncState.SYNC_STATE_UNPAIRED) SyncRole.SYNC_ROLE_OFF else SyncRole.SYNC_ROLE_JOINED)
            .setState(state).apply(b).build()

    private val synced = status(SyncState.SYNC_STATE_SYNCING) { lastSuccessAt = ts(now.minusSeconds(300)) }

    // AC-1: unpaired, the entry invites to set up sync (no mark) and the page shows the choices.
    @Test
    fun ac1_unpairedShowsTheChoices() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        val s = vm.state.await("unpaired") { it is SyncUiState.Unpaired } as SyncUiState.Unpaired
        assertEquals(Pairing.Mode.CHOICES, s.pairing.mode)
        val e = vm.entry.await("the entry") { it != null }!!
        assertEquals(SET_UP_SYNC, e.line)
        assertFalse(e.attention)
        vm.choose(Pairing.Mode.PASTE)
        vm.state.await("the paste field") { (it as? SyncUiState.Unpaired)?.pairing?.mode == Pairing.Mode.PASTE }
        assertTrue("Back closes the paste field", vm.back())
        vm.state.await("the choices again") { (it as? SyncUiState.Unpaired)?.pairing?.mode == Pairing.Mode.CHOICES }
        assertFalse("Back with nothing open leaves the page", vm.back())
    }

    // AC-23: the status follows the stream, on the page and in the entry, without user action.
    @Test
    fun ac23_theStatusFollowsTheCore() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(synced)
        vm.state.await("synced") { (it as? SyncUiState.Paired)?.status?.line == "Synced 5 min ago" }
        core.stream().send(status(SyncState.SYNC_STATE_SYNCING) { lastSuccessAt = ts(now); pendingChanges = 3 })
        val p = vm.state.await("waiting") { (it as? SyncUiState.Paired)?.status?.meta == "3 changes waiting" } as SyncUiState.Paired
        assertEquals(SyncTone.OK, p.status.tone)
        core.stream().send(status(SyncState.SYNC_STATE_OFFLINE) { lastSuccessAt = ts(now.minusSeconds(7200)) })
        val e = vm.entry.await("offline in the entry") { it?.line == "Offline · last synced 2 h ago" }!!
        assertEquals(SyncTone.WARN, e.tone)
        assertFalse(e.attention)
    }

    // AC-24: failing more than a day marks the entry; a later success clears it.
    @Test
    fun ac24_aDayOfFailuresNeedsAttention() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_OFFLINE) {
            lastSuccessAt = ts(Instant.parse("2026-12-18T09:00:00Z"))
            lastError = "Couldn't reach the hub"
            attention = true
        })
        val e = vm.entry.await("attention") { it?.attention == true }!!
        assertEquals("Not synced since Dec 18", e.line)
        assertEquals("Couldn't reach the hub.", e.meta)
        core.stream().send(synced)
        vm.entry.await("cleared after a success") { it?.attention == false && it.tone == SyncTone.OK }
    }

    // AC-25: removed from sync shows Pair again, which unpairs (ResetSync) and keeps tasks.
    @Test
    fun ac25_removedPairsAgain() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNAUTHORIZED) { attention = true })
        val r = vm.state.await("removed") { it is SyncUiState.Removed } as SyncUiState.Removed
        assertEquals("This device was removed from sync", r.status.line)
        // The entry is derived from the state on its own: it may not have caught up yet.
        vm.entry.await("the entry asks for attention") { it?.attention == true }
        vm.pairAgain()
        val deadline = System.currentTimeMillis() + 5_000
        while (core.resets.get() == 0 && System.currentTimeMillis() < deadline) Thread.sleep(5)
        assertEquals(1, core.resets.get())
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.state.await("the choices") { it is SyncUiState.Unpaired }
    }

    // AC-26: Sync now shows it runs, and a press while it runs doesn't start a second pass.
    @Test
    fun ac26_syncNowRunsOnePass() = runBlocking<Unit> {
        val core = FakeCore()
        val release = CountDownLatch(1)
        core.handle.onSyncNow = { release.await(5, TimeUnit.SECONDS) }
        val vm = vm(core)
        core.stream().send(synced)
        vm.state.await("paired") { it is SyncUiState.Paired }
        vm.syncNow()
        vm.state.await("in progress") { (it as? SyncUiState.Paired)?.syncing == true }
        vm.syncNow()
        vm.syncNow()
        release.countDown()
        vm.state.await("done") { (it as? SyncUiState.Paired)?.syncing == false }
        assertEquals(listOf("now:${SyncViewModel.SYNC_NOW_MS}"), core.handle.syncCalls.toList())
        // The failing pass is held until it shows: waiting for syncing == false right away could
        // read the state from before the press, and true then false can be conflated into no change.
        val fail = CountDownLatch(1)
        core.handle.onSyncNow = {
            fail.await(5, TimeUnit.SECONDS)
            throw Exception("sync pass timed out")
        }
        vm.syncNow()
        vm.state.await("the second pass in progress") { (it as? SyncUiState.Paired)?.syncing == true }
        fail.countDown()
        vm.state.await("a failed pass ends too") { (it as? SyncUiState.Paired)?.syncing == false }
        assertEquals(listOf("now:${SyncViewModel.SYNC_NOW_MS}", "now:${SyncViewModel.SYNC_NOW_MS}"), core.handle.syncCalls.toList())
    }

    // AC-27: Unpair asks in place; Cancel changes nothing; confirming calls ResetSync.
    @Test
    fun ac27_unpairConfirmsInPlace() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(synced)
        vm.state.await("paired") { it is SyncUiState.Paired }
        vm.askUnpair()
        vm.state.await("asking") { (it as? SyncUiState.Paired)?.confirmUnpair == true }
        vm.cancelUnpair()
        vm.state.await("cancelled") { (it as? SyncUiState.Paired)?.confirmUnpair == false }
        assertEquals(0, core.resets.get())
        vm.askUnpair()
        assertTrue("Back closes the confirmation", vm.back())
        vm.state.await("closed by Back") { (it as? SyncUiState.Paired)?.confirmUnpair == false }
        vm.askUnpair()
        vm.confirmUnpair()
        val deadline = System.currentTimeMillis() + 5_000
        while (core.resets.get() == 0 && System.currentTimeMillis() < deadline) Thread.sleep(5)
        assertEquals(1, core.resets.get())
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.entry.await("set up again") { it?.line == SET_UP_SYNC }
    }

    private val link = "dayplan://pair?v=1&f=x&c=y&a=192.168.1.20"

    private fun SyncUiState.pairing() = (this as? SyncUiState.Unpaired)?.pairing

    private fun waitFor(what: String, ok: () -> Boolean) {
        val deadline = System.currentTimeMillis() + 5_000
        while (!ok()) {
            if (System.currentTimeMillis() > deadline) fail(what)
            Thread.sleep(5)
        }
    }

    // AC-2 (VM part): pairing a pasted link (whitespace around it) calls JoinWorker and clears the
    // field (the sync driver starts the loop on the paired status).
    @Test
    fun ac2_pairingAPastedLink() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.state.await("unpaired") { it is SyncUiState.Unpaired }
        vm.choose(Pairing.Mode.PASTE)
        vm.setText("  $link\n")
        vm.pair()
        waitFor("JoinWorker called") { core.joins.get() == 1 }
        vm.state.await("the field cleared") { it.pairing()?.let { p -> p.text.isEmpty() && !p.joining && p.mode == Pairing.Mode.CHOICES } == true }
    }

    // AC-11 (wording): each JoinWorker failure is explained in place, the text kept.
    @Test
    fun ac11_joinFailuresInPlace() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.state.await("unpaired") { it is SyncUiState.Unpaired }
        vm.choose(Pairing.Mode.PASTE)
        vm.setText("hello")
        vm.pair()
        vm.state.await("not a link") { it.pairing()?.error == NOT_A_LINK }
        assertEquals("no JoinWorker for text that isn't a link", 0, core.joins.get())
        val cases = listOf(
            "permission_denied" to "This code expired or was already used. Ask for a new one on your Mac.",
            "unavailable" to "Couldn't reach the hub. Make sure this phone is on the same network as your Mac, then try again.",
            "invalid_argument" to NOT_A_LINK,
        )
        for ((code, want) in cases) {
            core.joinError = code
            vm.setText(link)
            vm.pair()
            val p = vm.state.await(code) { it.pairing()?.error == want }.pairing()!!
            assertEquals("the text stays", link, p.text)
            assertFalse(p.joining)
        }
    }

    // AC-8 (VM part) and AC-9: an opened link fills the field with the hub's addresses and waits
    // for Pair; while paired it changes nothing and says to unpair first.
    @Test
    fun ac8_ac9_openedLinks() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.state.await("unpaired") { it is SyncUiState.Unpaired }
        vm.fillFromLink(link)
        val p = vm.state.await("filled") { it.pairing()?.fromLink == true }.pairing()!!
        assertEquals(Pairing.Mode.PASTE, p.mode)
        assertEquals(link, p.text)
        assertEquals(listOf("192.168.1.20:7443"), p.link?.addresses)
        Thread.sleep(100)
        assertEquals("a link never pairs by itself", 0, core.joins.get())

        core.stream().send(synced)
        vm.state.await("paired") { it is SyncUiState.Paired }
        vm.fillFromLink(link)
        vm.state.await("the notice") { (it as? SyncUiState.Paired)?.alreadyPairedNotice == true }
        vm.pair(text = link)
        Thread.sleep(100)
        assertEquals("no join while paired", 0, core.joins.get())
    }

    // AC-4, AC-5 (VM part): a scanned pairing link closes the viewfinder and pairs; another QR
    // says so and keeps scanning, with no join.
    @Test
    fun ac4_ac5_scannedCodes() = runBlocking<Unit> {
        val core = FakeCore()
        val vm = vm(core)
        core.stream().send(status(SyncState.SYNC_STATE_UNPAIRED))
        vm.state.await("unpaired") { it is SyncUiState.Unpaired }
        vm.choose(Pairing.Mode.SCAN)
        vm.state.await("scanning") { it.pairing()?.mode == Pairing.Mode.SCAN }
        vm.scanned("https://example.com")
        val p = vm.state.await("the notice") { it.pairing()?.scanNotice == true }.pairing()!!
        assertEquals("still scanning", Pairing.Mode.SCAN, p.mode)
        Thread.sleep(50)
        assertEquals(0, core.joins.get())
        vm.scanned(link)
        vm.state.await("the viewfinder closed") { it.pairing()?.mode == Pairing.Mode.CHOICES }
        waitFor("JoinWorker called") { core.joins.get() == 1 }
    }
}

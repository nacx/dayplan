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

import android.util.Log
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.connectrpc.ConnectException
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.core.minutes
import dev.nacx.dayplan.proto.dayplan.v1.GetSyncStatusRequest
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import dev.nacx.dayplan.proto.dayplan.v1.WatchSyncStatusRequest
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.Clock
import java.util.concurrent.atomic.AtomicBoolean

/** What the sync screen keeps of its own, beside the core's status. */
private data class Local(
    val syncing: Boolean = false,
    val confirmUnpair: Boolean = false,
    val alreadyPairedNotice: Boolean = false,
    val lanDenied: Boolean = false,
)

/**
 * Follows the core's sync status (WatchSyncStatus) into the sync screen and the header entry, and
 * runs the screen's commands: Sync now (the bridge's SyncNow), Unpair and Pair again (ResetSync).
 * The status and its rules are the core's: this only formats and keeps the screen's own state.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class SyncViewModel(
    private val holder: CoreHolder,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
    private val io: CoroutineDispatcher = Dispatchers.IO,
) : ViewModel() {
    private val pairing = MutableStateFlow(Pairing())
    private val local = MutableStateFlow(Local())
    private val syncingNow = AtomicBoolean(false)

    @Volatile private var lastStatus: SyncStatus? = null

    // A restarted stream starts from the last status received; null only before the first one.
    private val statuses: Flow<SyncStatus?> = holder.state.flatMapLatest { s ->
        if (s is CoreState.Ready) {
            keptStream("sync status", WatchSyncStatusRequest.getDefaultInstance()) { s.sync.watchSyncStatus() }
                .map { r -> r.status as SyncStatus? }
                .onStart { emit(lastStatus) }
        } else {
            flowOf(null)
        }
    }.onEach { if (it != null) lastStatus = it }.flowOn(calls)

    /** The screen's state; the status stream runs only while collected (and 5 s after). */
    val state: StateFlow<SyncUiState> = combine(holder.state, statuses, pairing, local, minutes(clock)) { core, status, p, l, now ->
        when {
            core !is CoreState.Ready || status == null -> SyncUiState.Starting
            unpaired(status) -> SyncUiState.Unpaired(p)
            status.state == SyncState.SYNC_STATE_UNAUTHORIZED -> SyncUiState.Removed(statusLine(status, now, clock.zone))
            else -> SyncUiState.Paired(statusLine(status, now, clock.zone), l.syncing, l.confirmUnpair, l.lanDenied, l.alreadyPairedNotice)
        }
    }.flowOn(calls).stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), SyncUiState.Starting)

    /** The header entry's status: null until the core and its status are ready. */
    val entry: StateFlow<StatusLine?> = state.map { s ->
        when (s) {
            SyncUiState.Starting -> null
            is SyncUiState.Unpaired -> statusLine(null, clock.instant(), clock.zone)
            is SyncUiState.Paired -> s.status
            is SyncUiState.Removed -> s.status
        }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), null)

    /** Shows the pairing choice [mode] (the choices, the viewfinder or the paste field). */
    fun choose(mode: Pairing.Mode) {
        pairing.update { it.copy(mode = mode, error = null, errorOffersAllow = false, scanNotice = false) }
    }

    /**
     * Handles Back inside the screen: closes the viewfinder or paste field, or the unpair
     * confirmation. Returns false when there is nothing to close (Back leaves the screen).
     */
    fun back(): Boolean {
        if (local.value.confirmUnpair) {
            local.update { it.copy(confirmUnpair = false) }
            return true
        }
        if (pairing.value.mode != Pairing.Mode.CHOICES) {
            choose(Pairing.Mode.CHOICES)
            return true
        }
        return false
    }

    /** The screen was left: notices and the confirmation don't outlive it. */
    fun left() {
        local.update { it.copy(confirmUnpair = false, alreadyPairedNotice = false) }
    }

    /** The paste field's text changed. */
    fun setText(text: String) {
        pairing.update { it.copy(text = text, error = null, errorOffersAllow = false, link = if (it.fromLink) it.link else null) }
    }

    /**
     * A dayplan:// link was opened from another app: while unpaired, the paste field shows it
     * with the hub's addresses and waits for Pair (a link never pairs by itself); while paired,
     * the page says to unpair first and nothing changes.
     */
    fun fillFromLink(text: String) {
        viewModelScope.launch(calls) {
            // A link can start the app: wait for the core.
            val ready = holder.state.first { it !is CoreState.Starting } as? CoreState.Ready ?: return@launch
            if (currentStatus(ready)?.let { !unpaired(it) } == true) {
                Log.i(LogcatSink.TAG, "pairing link opened while paired: refused")
                local.update { it.copy(alreadyPairedNotice = true) }
                return@launch
            }
            val link = ready.handle.parseLink(text)
            pairing.value = Pairing(mode = Pairing.Mode.PASTE, text = text, link = link, fromLink = true)
        }
    }

    /**
     * Pairs with the link in the paste field (or a scanned one, [via] names which): text that isn't
     * a pairing link is refused in place without a call; JoinWorker's failure is explained in
     * place and the text kept. On success the field is cleared and sync takes over.
     */
    fun pair(via: String = "paste", text: String = pairing.value.text) {
        val ready = holder.state.value as? CoreState.Ready ?: return
        if (text.isBlank() || pairing.value.joining) return
        pairing.update { it.copy(joining = true, error = null, errorOffersAllow = false) }
        viewModelScope.launch(calls) {
            if (currentStatus(ready)?.let { !unpaired(it) } == true) {
                pairing.update { it.copy(joining = false) }
                local.update { it.copy(alreadyPairedNotice = true) }
                return@launch
            }
            if (ready.handle.parseLink(text) == null) {
                Log.i(LogcatSink.TAG, "pairing failed ($via): not a link")
                pairing.update { it.copy(joining = false, error = joinError(null, false)) }
                return@launch
            }
            Log.i(LogcatSink.TAG, "pairing started ($via)")
            try {
                ready.sync.joinWorker(JoinWorkerRequest.newBuilder().setLink(text).build()).getOrThrow()
                Log.i(LogcatSink.TAG, "pairing succeeded ($via)")
                pairing.value = Pairing() // the sync driver starts the loop on the paired status
            } catch (e: ConnectException) {
                Log.w(LogcatSink.TAG, "pairing failed ($via): ${e.code}")
                val lan = local.value.lanDenied
                pairing.update {
                    it.copy(
                        joining = false,
                        error = joinError(e.code, lan),
                        errorOffersAllow = lan && e.code == com.connectrpc.Code.UNAVAILABLE,
                    )
                }
            }
        }
    }

    /** The last status received, or the core's now when the stream hasn't answered yet. */
    private suspend fun currentStatus(ready: CoreState.Ready): SyncStatus? = lastStatus
        ?: try {
            ready.sync.getSyncStatus(GetSyncStatusRequest.getDefaultInstance()).getOrThrow().status
        } catch (e: ConnectException) {
            null
        }

    /** Runs one pass now; a press while one runs joins it (no second pass). */
    fun syncNow() {
        val handle = (holder.state.value as? CoreState.Ready)?.handle ?: return
        if (!syncingNow.compareAndSet(false, true)) return
        local.update { it.copy(syncing = true) }
        viewModelScope.launch(io) {
            try {
                handle.syncNow(SYNC_NOW_MS)
                Log.i(LogcatSink.TAG, "sync now: ok")
            } catch (e: Exception) {
                // The status stream shows the outcome; the log keeps the bridge's message.
                Log.i(LogcatSink.TAG, "sync now: ${e.message}")
            } finally {
                syncingNow.set(false)
                local.update { it.copy(syncing = false) }
            }
        }
    }

    /**
     * The viewfinder read [text]: a pairing link closes it (the camera is released) and pairs;
     * anything else says it isn't a dayplan code and keeps scanning.
     */
    fun scanned(text: String) {
        val ready = holder.state.value as? CoreState.Ready ?: return
        viewModelScope.launch(calls) {
            if (pairing.value.mode != Pairing.Mode.SCAN) return@launch
            if (ready.handle.parseLink(text) == null) {
                Log.i(LogcatSink.TAG, "qr read: not a dayplan pairing code")
                pairing.update { it.copy(scanNotice = true) }
                return@launch
            }
            pairing.update { it.copy(mode = Pairing.Mode.CHOICES, scanNotice = false) }
            pair("scan", text)
        }
    }

    /** Whether the camera can be used for scanning (null: it can). */
    fun setCameraDenied(denied: CameraDenied?) = pairing.update { it.copy(cameraDenied = denied) }

    /** Whether local network access is denied (Android 17+), as the screen last saw it. */
    fun setLanDenied(denied: Boolean) = local.update { it.copy(lanDenied = denied) }

    /** Asks to unpair (the in-place confirmation). */
    fun askUnpair() = local.update { it.copy(confirmUnpair = true) }

    /** Keeps the pairing. */
    fun cancelUnpair() = local.update { it.copy(confirmUnpair = false) }

    /** Unpairs: the core forgets the pairing, the token and the key, and keeps every task. */
    fun confirmUnpair() = reset("unpaired")

    /** After the device was removed: forget the dead pairing and show the pairing choices. */
    fun pairAgain() = reset("unpaired to pair again")

    private fun reset(what: String) {
        val sync = (holder.state.value as? CoreState.Ready)?.sync ?: return
        viewModelScope.launch(calls) {
            try {
                sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
                Log.i(LogcatSink.TAG, what)
                pairing.value = Pairing()
                local.update { it.copy(confirmUnpair = false, alreadyPairedNotice = false) }
            } catch (e: ConnectException) {
                Log.w(LogcatSink.TAG, "unpair failed: ${e.code}")
            }
        }
    }

    private fun unpaired(s: SyncStatus) =
        s.state == SyncState.SYNC_STATE_UNPAIRED || s.role == SyncRole.SYNC_ROLE_OFF || s.role == SyncRole.SYNC_ROLE_UNSPECIFIED

    companion object {
        /** How long Sync now waits for its pass. */
        const val SYNC_NOW_MS = 30_000L
    }
}

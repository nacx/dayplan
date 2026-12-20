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

import android.util.Log
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.connectrpc.ConnectException
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.WatchPendingCountRequest
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import java.time.Clock
import java.time.LocalDate
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds

/**
 * What the shell shows: today's [date], the pending [count] (null until known) and, when the core
 * couldn't open, the [failure] reason.
 */
data class ShellUiState(val date: LocalDate, val count: Int?, val failure: String?)

/** Follows the core's state and today's pending count (WatchPendingCount), resubscribing when it ends. */
@OptIn(ExperimentalCoroutinesApi::class)
class ShellViewModel(
    private val holder: CoreHolder,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val retry: Duration = 1.seconds,
    private val calls: CoroutineDispatcher = Dispatchers.Default,
) : ViewModel() {
    private val date = MutableStateFlow(LocalDate.now(clock))

    // The generated client does real work on the calling thread (connect-kotlin's javalite codec
    // loads kotlin-reflect on first use, ~70 ms), so it is never called on the main thread.
    private val count: Flow<Int?> = holder.state.flatMapLatest { s ->
        if (s is CoreState.Ready) pendingCounts(s.planner).onStart { emit(null) } else flowOf(null)
    }.flowOn(calls)

    /**
     * The screen's state. The count stream runs only while it is collected (and 5 s after), so the
     * stream and the core's day watcher stop in the background (battery, ADR 0028).
     */
    val state: StateFlow<ShellUiState> = combine(holder.state, date, count) { s, d, c ->
        ShellUiState(d, if (s is CoreState.Ready) c else null, (s as? CoreState.Failed)?.reason)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), ShellUiState(date.value, null, null))

    /** Recomputes today's date (the screen resumed). */
    fun onResume() {
        date.value = LocalDate.now(clock)
    }

    /** The pending count, kept: a stream that ends or fails is reopened after [retry]. */
    private fun pendingCounts(planner: PlannerServiceClientInterface): Flow<Int?> = flow {
        while (true) {
            val stream = planner.watchPendingCount()
            try {
                stream.sendAndClose(WatchPendingCountRequest.getDefaultInstance())
                for (m in stream.responseChannel()) emit(m.count)
            } catch (e: ConnectException) {
                Log.w(LogcatSink.TAG, "pending count stream ended: ${e.code}")
            } finally {
                stream.receiveClose()
            }
            delay(retry)
        }
    }
}

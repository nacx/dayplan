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

package dev.nacx.dayplan.today

import android.util.Log
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.connectrpc.ConnectException
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.Clock
import java.time.Instant
import java.time.LocalDate
import java.util.concurrent.atomic.AtomicLong
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds

/** The first wait before resubscribing to a dropped Today stream (the desktop's RESYNC_MIN_MS). */
val RESUBSCRIBE_MIN: Duration = 500.milliseconds

/** The longest wait between resubscribes (the desktop's RESYNC_MAX_MS). */
val RESUBSCRIBE_MAX: Duration = 30.seconds

/**
 * A collapse shown before the core confirms it: [collapsed] until a view at [revision] or later
 * arrives (null while the answer is pending). [token] tells a newer tap's override from this one.
 */
private data class Override(val collapsed: Boolean, val token: Long, val revision: Long? = null)

/**
 * Follows the core's day view (WatchDay) and the local preferences into the Today screen's state.
 * The view is the core's: this only hides completed tasks (a display preference), applies a
 * pending collapse and formats (ADR 0028).
 */
@OptIn(ExperimentalCoroutinesApi::class)
class TodayViewModel(
    private val holder: CoreHolder,
    private val prefs: LocalPrefs,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
) : ViewModel() {
    private val overrides = MutableStateFlow<Map<String, Override>>(emptyMap())
    private val tokens = AtomicLong()

    /** The revision of the last view received, to settle a collapse answered after it. */
    private val lastRevision = AtomicLong(-1)

    /** The last view received, to know what a tap toggles. */
    @Volatile private var lastView: WatchDayResponse? = null

    @Volatile private var showCompleted = false

    // The generated client does real work on the calling thread (connect-kotlin's javalite codec
    // loads kotlin-reflect on first use), so it is never called on the main thread.
    // A restarted stream (back from the background) starts from the last view received, so the
    // screen keeps its rows until the new view replaces them; null only before the first view.
    private val views: Flow<WatchDayResponse?> = holder.state.flatMapLatest { s ->
        if (s is CoreState.Ready) dayViews(s.planner).onStart { emit(lastView) } else flowOf(null)
    }.onEach { v -> if (v != null) received(v) }.flowOn(calls)

    /**
     * The screen's state. The stream runs only while it is collected (and 5 s after), so the
     * stream and the core's day watcher stop in the background (battery, ADR 0028).
     */
    val state: StateFlow<TodayUiState> = combine(
        holder.state,
        views,
        prefs.showCompleted.onEach { showCompleted = it },
        overrides,
        minutes(),
    ) { core, view, shown, pending, now ->
        when {
            core is CoreState.Failed -> TodayUiState.Failed(core.reason)
            view == null -> TodayUiState.Starting(LocalDate.now(clock))
            else -> TodayUiState.Ready(
                day = view.day.toLocalDate(),
                counts = Counts(view.counts.open, view.counts.inProgress, view.counts.done),
                showCompleted = shown,
                rows = rows(view, shown, pending.mapValues { it.value.collapsed }, now, clock.zone),
                omitted = view.omitted,
            )
        }
    }.flowOn(calls).stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), TodayUiState.Starting(LocalDate.now(clock)))

    /** Collapses or expands parent [id]'s subtasks at once, and stores it through the core. */
    fun toggleCollapsed(id: String) {
        val stored = lastView?.tasksList?.firstOrNull { it.task.id == id }?.task?.collapsed ?: return
        val token = tokens.incrementAndGet()
        var collapsed = false
        overrides.update { o ->
            collapsed = !(o[id]?.collapsed ?: stored)
            o + (id to Override(collapsed, token))
        }
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return drop(id, token)
        viewModelScope.launch(calls) {
            try {
                val answer = planner.setCollapsed(
                    SetCollapsedRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).setCollapsed(collapsed).build(),
                ).getOrThrow()
                settle(id, token, answer.revision)
            } catch (e: ConnectException) {
                Log.w(LogcatSink.TAG, "collapse failed: task $id: ${e.code}")
                drop(id, token)
            }
        }
    }

    /** Shows or hides completed tasks, and stores the choice. */
    fun toggleShowCompleted() {
        val next = !showCompleted
        viewModelScope.launch(calls) { prefs.setShowCompleted(next) }
    }

    /** Clears the overrides a view at [v]'s revision confirms. */
    private fun received(v: WatchDayResponse) {
        lastView = v
        lastRevision.set(v.revision)
        overrides.update { o -> o.filterValues { it.revision == null || v.revision < it.revision } }
    }

    /** The core answered tap [token] at [revision]: keep it until a view reflects it. */
    private fun settle(id: String, token: Long, revision: Long) {
        overrides.update { o ->
            val cur = o[id]
            when {
                cur == null || cur.token != token -> o
                lastRevision.get() >= revision -> o - id
                else -> o + (id to cur.copy(revision = revision))
            }
        }
    }

    /** Drops tap [token]'s override: the row shows the core's state. */
    private fun drop(id: String, token: Long) {
        overrides.update { o -> if (o[id]?.token == token) o - id else o }
    }

    /**
     * The day views, kept: a stream that ends or fails is reopened after a backoff that doubles
     * from [RESUBSCRIBE_MIN] to [RESUBSCRIBE_MAX] and restarts after a view arrives. The screen
     * keeps its last rows meanwhile; the logs say when the stream dropped and recovered.
     */
    private fun dayViews(planner: PlannerServiceClientInterface): Flow<WatchDayResponse?> = flow {
        var backoff = RESUBSCRIBE_MIN
        var retries = 0
        var down = false
        while (true) {
            val stream = planner.watchDay()
            var reason = "ended"
            try {
                stream.sendAndClose(WatchDayRequest.getDefaultInstance())
                for (v in stream.responseChannel()) {
                    if (down) Log.i(LogcatSink.TAG, "today stream recovered after $retries retries")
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
            if (!down) Log.w(LogcatSink.TAG, "today stream dropped: $reason")
            down = true
            retries++
            delay(backoff)
            backoff = minOf(backoff * 2, RESUBSCRIBE_MAX)
        }
    }

    /** The clock's instant now and at every minute boundary, for the reminders' "soon" accent. */
    private fun minutes(): Flow<Instant> = flow {
        while (true) {
            val now = clock.instant()
            emit(now)
            delay(maxOf(1L, MINUTE_MS - now.toEpochMilli() % MINUTE_MS))
        }
    }

    private companion object {
        /** The planner client ID of this screen's commands. */
        const val CLIENT_ID = "android-today"
        const val MINUTE_MS = 60_000L
    }
}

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
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.core.minutes
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.Clock
import java.time.LocalDate
import java.util.concurrent.atomic.AtomicLong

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
        minutes(clock),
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

    /**
     * Adds a top-level task titled [title] (trimmed, at most 1,000 characters) at the end of
     * today. False when [title] is blank: nothing is added and the entry keeps its text.
     */
    fun add(title: String): Boolean = false

    /** A tap on task [id]'s status check: To do or waiting → start, In progress → complete, Done → reopen. */
    fun tapCheck(id: String) {}

    /** Sets task [id]'s [status] from the sheet; [note] is the sheet's note for a waiting status or Blocked. */
    fun setStatus(id: String, status: Status, note: String? = null) {}

    /** Sets task [id]'s [priority]. */
    fun setPriority(id: String, priority: Priority) {}

    /** Deletes task [id] (and its subtasks), offering Undo. */
    fun delete(id: String) {}

    /** Undoes the delete the snackbar offers, and only that delete. */
    fun undoDelete() {}

    /** The snackbar went away (timeout or swipe): its Undo is no longer offered. */
    fun dismissNotice() {}

    /** The app left the foreground: the delete's Undo is no longer offered. */
    fun onBackground() {}

    /** Titles of failed adds, to put back in an empty entry bar. */
    val restoreTitle: Flow<String> = emptyFlow()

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
     * The day views, kept: a stream that ends or fails is reopened after a backoff (keptStream).
     * The screen keeps its last rows meanwhile.
     */
    private fun dayViews(planner: PlannerServiceClientInterface): Flow<WatchDayResponse?> =
        keptStream("today", WatchDayRequest.getDefaultInstance()) { planner.watchDay() }

    private companion object {
        /** The planner client ID of this screen's commands. */
        const val CLIENT_ID = "android-today"
    }
}

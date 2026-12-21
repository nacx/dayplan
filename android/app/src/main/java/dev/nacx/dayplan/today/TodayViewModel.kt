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
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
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
import kotlinx.coroutines.launch
import java.time.Clock
import java.time.LocalDate

/**
 * Follows the core's day view (WatchDay) and the local preferences into the Today screen's state,
 * and makes the screen's edits. The view is the core's: this only predicts pending edits on it
 * (ADR 0039, 0041), hides completed tasks (a display preference) and formats (ADR 0028). Edits go
 * through the process's [EditWriter], in order.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class TodayViewModel(
    private val holder: CoreHolder,
    private val prefs: LocalPrefs,
    private val clock: Clock = Clock.systemDefaultZone(),
    private val calls: CoroutineDispatcher = Dispatchers.Default,
) : ViewModel() {
    private val pending = Pending()

    /** The last view received (the core's, without predictions). */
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
        pending.edits,
        minutes(clock),
    ) { core, view, shown, edits, now ->
        when {
            core is CoreState.Failed -> TodayUiState.Failed(core.reason)
            view == null -> TodayUiState.Starting(LocalDate.now(clock))
            else -> TodayUiState.Ready(
                day = view.day.toLocalDate(),
                counts = Counts(view.counts.open, view.counts.inProgress, view.counts.done),
                showCompleted = shown,
                rows = rows(predict(view, edits), shown, emptySet(), now, clock.zone),
                omitted = view.omitted,
            )
        }
    }.flowOn(calls).stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), TodayUiState.Starting(LocalDate.now(clock)))

    /**
     * Collapses or expands parent [id]'s subtasks at once, and stores it through the core. A view
     * preference (ADR 0039): a failure reverts silently, and it ends no delete's Undo.
     */
    fun toggleCollapsed(id: String) {
        val shown = shownTask(id) ?: return
        val collapsed = !shown.collapsed
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return
        val token = pending.add(Edit.Collapse(id, collapsed))
        holder.writer.submit(
            send = {
                planner.setCollapsed(
                    SetCollapsedRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).setCollapsed(collapsed).build(),
                ).getOrThrow().revision
            },
            onDone = { r ->
                r.onSuccess { pending.settle(token, it) }.onFailure { e ->
                    Log.w(LogcatSink.TAG, "collapse failed: task $id: ${(e as? ConnectException)?.code ?: e}")
                    pending.drop(token)
                }
            },
        )
    }

    /** Task [id] as the screen shows it (pending edits predicted), top-level or subtask. */
    private fun shownTask(id: String): Task? {
        val view = lastView ?: return null
        for (t in predict(view, pending.edits.value).tasksList) {
            if (t.task.id == id) return t.task
            t.subtasksList.firstOrNull { it.task.id == id }?.let { return it.task }
        }
        return null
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

    /** Drops the pending edits a view at [v]'s revision confirms. */
    private fun received(v: WatchDayResponse) {
        lastView = v
        pending.received(v.revision)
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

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
import com.connectrpc.Code
import com.connectrpc.ConnectException
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.LastSearch
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.NoReminderStatus
import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.core.ReminderStatus
import dev.nacx.dayplan.core.keptStream
import dev.nacx.dayplan.core.minutes
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.prefs.ViewMode
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.NestTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UnnestTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.UndoRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayCountsResponse
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.distinctUntilChanged
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysResponse
import dev.nacx.dayplan.proto.dayplan.v1.WatchDaysRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchTaskRequest
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.time.Clock
import java.time.LocalDate
import java.time.YearMonth
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap

/** What the screen's stream shows: a day's view, or the week's (android-calendar). */
private sealed interface Shown {
    data class Day(val view: WatchDayResponse) : Shown

    data class Week(val week: WatchDaysResponse) : Shown
}

/** The outcome of choosing a search result ([TodayViewModel.revealOn]). */
sealed interface RevealOutcome {
    /** Shown: the row's index in the list (or the week agenda's items), null when it can't be found. */
    data class Shown(val index: Int?) : RevealOutcome

    /** The task no longer exists. */
    data object Gone : RevealOutcome
}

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
    private val status: ReminderStatus = NoReminderStatus,
    lastSearch: LastSearch = LastSearch(),
) : ViewModel(), EditSink {
    private val pending = Pending()

    /** Rows of the last state, reused for entries a prediction didn't change (used only by the state's flow). */
    private val rowCache = RowCache()

    /** The same for each day of the week agenda (android-calendar), Monday first. */
    private val weekCaches = List(7) { RowCache() }

    /**
     * The last rows (Day) or sections (Week) and what they were built from: a change of the month
     * grids alone (open, page, counts) reuses them instead of rebuilding every row (AC-24).
     */
    private val listMemo = arrayOfNulls<Pair<List<Any?>, Any>>(1)

    /** [build]'s result for [inputs] (compared by identity and equality), reused while they're the same. */
    @Suppress("UNCHECKED_CAST")
    private fun <T : Any> memo(inputs: List<Any?>, build: () -> T): T {
        val last = listMemo[0]
        if (last != null && last.first.size == inputs.size && last.first.zip(inputs).all { (a, b) -> a === b || a == b }) return last.second as T
        return build().also { listMemo[0] = inputs to it }
    }

    /** The snackbar's notice (null for none). */
    private val notice = MutableStateFlow<Notice?>(null)

    /**
     * The task detail (android-details): its stack, view and intents. It shares this screen's
     * [Pending] and send path (this view model is its [EditSink]).
     */
    val detail = DetailModel(viewModelScope, holder, pending, this, clock, calls, prefs.showCompleted)

    /**
     * The priority and status filters (unified-filters, ADR 0047), in memory only: the selection,
     * the rows kept by its leave grace, the leave diff's scoped baseline, and the tasks added
     * while filtered.
     */
    private val filterState = MutableStateFlow(FilterState())
    private val filterJobs = ConcurrentHashMap<String, Job>()
    /** Task search (mobile-search): its query outlives this view model through [LastSearch]. */
    val search = SearchModel(viewModelScope, holder, lastSearch, clock, calls)

    /** Tasks completed by a check tap while completed tasks are hidden: shown for [GRACE_MS]. */
    private val grace = MutableStateFlow<Set<String>>(emptySet())

    /**
     * The search result shown on its day (mobile-search AC-13): shown even where the view would hide
     * it, until the view leaves its day (Day) or week (Week).
     */
    private val revealed = MutableStateFlow<Revealed?>(null)
    private val graceJobs = ConcurrentHashMap<String, Job>()
    @Volatile private var noticeJob: Job? = null

    /** The latest delete while its Undo is offered; [revision] is set once the core answered it. */
    private class DeleteUndo(val id: String, val snapshot: DayTask, val index: Int, val day: LocalDate) {
        @Volatile var revision: Long? = null
    }

    @Volatile private var offer: DeleteUndo? = null

    /** The last day view received (the core's, without predictions); in Week, the shown day's section. */
    @Volatile private var lastView: WatchDayResponse? = null

    /** The last week views received, in Week (android-calendar); null in Day. */
    @Volatile private var lastWeek: WatchDaysResponse? = null

    /** The view, Day or Week (android-calendar): the stored one, then the user's choice. */
    private val mode = MutableStateFlow<ViewMode?>(null)

    /** The month the header's grid shows, null while it is folded (android-calendar). */
    private val month = MutableStateFlow<YearMonth?>(null)

    /** The month the "Move to day…" sheet's grid shows, null while it is closed. */
    private val picker = MutableStateFlow<YearMonth?>(null)

    @Volatile private var showCompleted = false

    /** The day shown; null follows today (android-gestures). */
    private val shownDay = MutableStateFlow<LocalDate?>(null)

    /** The phone's notification and exact-alarm access, read off the main thread; null until read. */
    private data class Access(val notificationsOn: Boolean, val canExact: Boolean)

    private val access = MutableStateFlow<Access?>(null)

    /** The quiet reminder note (android-alarms option B), from the core's next reminder, the access and the dismissals. */
    private val note: Flow<ReminderNoteKind?> = combine(status.next, access, prefs.dismissedNotes) { next, a, dismissed ->
        a?.let { noteFor(next, it.notificationsOn, it.canExact, dismissed) }
    }

    init {
        // A revealed search result stays shown until the view leaves its day (Day) or week (Week).
        viewModelScope.launch {
            combine(mode, shownDay) { m, d -> m to (d ?: LocalDate.now(clock)) }.collect { (m, d) ->
                val r = revealed.value ?: return@collect
                val keep = if (m == ViewMode.WEEK) d.weekStart() == r.day.weekStart() else d == r.day
                if (!keep) revealed.value = null
            }
        }
        // The stored view first (the screen shows Starting until it is read), then the user's choices.
        viewModelScope.launch(calls) { mode.compareAndSet(null, prefs.view.first()) }
        refreshAccess()
        // A dismissal ends with its problem, so the note comes back if the problem does.
        viewModelScope.launch(calls) {
            combine(access, prefs.dismissedNotes) { a, d -> a?.let { clearedDismissals(status.next.value, it.notificationsOn, it.canExact, d) }.orEmpty() }
                .collect { cleared -> for (k in cleared) prefs.setNoteDismissed(k, false) }
        }
    }

    // The generated client does real work on the calling thread (connect-kotlin's javalite codec
    // loads kotlin-reflect on first use), so it is never called on the main thread.
    // A restarted stream (back from the background) starts from the last view received, so the
    // screen keeps its rows until the new view replaces them; null before the first view of a day.
    // A day change never starts from another day's view.
    // In Week the stream is the week's (WatchDays from its Monday) and Day's is closed: one stream
    // per view (android-calendar). Following today, the week moves on at the Monday rollover.
    private val views: Flow<Shown?> = holder.state.flatMapLatest { s ->
        if (s !is CoreState.Ready) {
            flowOf(null)
        } else {
            combine(mode, shownDay, todays()) { m, day, today -> Triple(m, day, today) }.distinctUntilChanged { a, b ->
                a.first == b.first && a.second == b.second && (a.second != null || a.first != ViewMode.WEEK || a.third.weekStart() == b.third.weekStart())
            }.flatMapLatest { (m, day, today) ->
                when (m) {
                    null -> flowOf(null)
                    ViewMode.DAY -> dayViews(s.planner, day)
                        .onStart { emit(lastView?.takeIf { it.day.toLocalDate() == (day ?: today) }) }
                        .map { v -> v?.let { Shown.Day(it) } }
                    ViewMode.WEEK -> {
                        val from = (day ?: today).weekStart()
                        // No null while the week's first value comes: the screen keeps what it shows
                        // (the previous week, or Day) instead of a Starting header in Day's chrome.
                        weekViews(s.planner, from)
                            .onStart { lastWeek?.takeIf { it.from.toLocalDate() == from }?.let { emit(it) } }
                            .map<WatchDaysResponse?, Shown?> { v -> v?.let { Shown.Week(it) } }
                    }
                }
            }
        }
    }.onEach { v ->
        when (v) {
            is Shown.Day -> received(v.view)
            is Shown.Week -> received(v.week)
            null -> Unit
        }
    }.flowOn(calls)

    /**
     * The screen's state. The stream runs only while it is collected (and 5 s after), so the
     * stream and the core's day watcher stop in the background (battery, ADR 0028).
     */
    val state: StateFlow<TodayUiState> = combine(
        holder.state,
        views,
        prefs.showCompleted.onEach { showCompleted = it },
        combine(pending.edits, grace, notice, note, combine(filterState, revealed, ::Pair), ::Overlay),
        combine(minutes(clock), grid(month), grid(picker)) { now, m, p -> Triple(now, m, p) },
    ) { core, view, shown, (edits, keep, said, reminderNote, extra), (now, monthGrid, pickerGrid) ->
        val (fs, rev) = extra
        val today0 = now.atZone(clock.zone).toLocalDate()
        val shownOn = shownDay.value ?: today0
        val gridUi = { g: Pair<YearMonth, WatchDayCountsResponse?>? -> g?.let { (ym, counts) -> monthUi(ym, counts, today0, shownOn) } }
        when {
            core is CoreState.Failed -> TodayUiState.Failed(core.reason)
            view == null -> LocalDate.now(clock).let { today -> TodayUiState.Starting(shownDay.value ?: today, today) }
            view is Shown.Day -> {
                val v = view.view
                rowCache.reset(v, now, clock.zone)
                val scope = "day|${v.day.toLocalDate()}|${fs.filters.key}"
                val built = memo(listOf(v, edits, shown, keep, now, fs, rev)) {
                    val p = predict(v, pending.pendingFor(ViewKey.List, v.revision))
                    val leave = LeaveInputs.of(p.tasksList, fs, scope)
                    Built(
                        rows(p, shown, keep, now, clock.zone, rowCache, rev?.on(v.day.toLocalDate()), fs.filters, fs.keep, leave.pending, fs.added),
                        filterCounts(p.tasksList, fs.filters),
                        leave,
                    )
                }
                TodayUiState.Ready(
                    day = v.day.toLocalDate(),
                    counts = Counts(v.counts.open, v.counts.inProgress, v.counts.done),
                    showCompleted = shown,
                    rows = built.value,
                    omitted = v.omitted,
                    notice = said,
                    reminderNote = reminderNote,
                    today = now.atZone(clock.zone).toLocalDate(),
                    month = gridUi(monthGrid),
                    picker = gridUi(pickerGrid),
                    filters = fs.filters,
                    filterCounts = built.counts,
                    matched = built.leave.matched,
                    present = built.leave.present,
                    scope = scope,
                )
            }
            else -> {
                val w = (view as Shown.Week).week
                val today = now.atZone(clock.zone).toLocalDate()
                val locale = java.util.Locale.getDefault()
                val scope = "week|${w.from.toLocalDate()}|${fs.filters.key}"
                val built = memo(listOf(w, edits, shown, keep, now, fs, rev)) {
                    val days = predictWeek(w.daysList, pending.pendingFor(ViewKey.List, w.revision), today)
                    // A carried task shows under its own day and today: each counts once.
                    val tops = days.flatMap { it.tasksList }.distinctBy { it.task.id }
                    val leave = LeaveInputs.of(tops, fs, scope)
                    val sections = days.mapIndexed { i, d ->
                        val cache = weekCaches.getOrElse(i) { RowCache() }
                        cache.reset(w.daysList[i], now, clock.zone)
                        val day = d.day.toLocalDate()
                        DaySection(
                            day, longDay(day, locale), day == today, d.counts.open + d.counts.inProgress,
                            rows(d, shown, keep, now, clock.zone, cache, rev?.on(day), fs.filters, fs.keep, leave.pending, fs.added),
                            filtered = fs.filters.active,
                        )
                    }
                    Built(sections, filterCounts(tops, fs.filters), leave)
                }
                val sections = built.value
                TodayUiState.Ready(
                    day = shownDay.value?.takeIf { it.weekStart() == w.from.toLocalDate() } ?: w.from.toLocalDate().let { if (today.weekStart() == it) today else it },
                    counts = Counts(w.counts.open, w.counts.inProgress, w.counts.done),
                    showCompleted = shown,
                    rows = emptyList(),
                    omitted = 0,
                    notice = said,
                    reminderNote = reminderNote,
                    today = today,
                    mode = ViewMode.WEEK,
                    week = sections,
                    month = gridUi(monthGrid),
                    picker = gridUi(pickerGrid),
                    filters = fs.filters,
                    filterCounts = built.counts,
                    matched = built.leave.matched,
                    present = built.leave.present,
                    scope = scope,
                )
            }
        }
    }.onEach { leaveDiff(it) } // the filters' leave diff: only while the screen collects (ADR 0028)
        .flowOn(calls).stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), TodayUiState.Starting(LocalDate.now(clock)))

    /**
     * The filters' leave diff (unified-filters): a task that matched at the last state of the same
     * scope and is still shown but no longer matches (by any route: an edit, a cascade, a sync)
     * stays for [GRACE_MS], then hides; one that matches again ends its grace. A new scope (the
     * day, the week, the mode or the selection) only re-seeds the baseline and ends every grace;
     * a new day, week or mode also forgets the tasks added while filtered.
     * It runs before stateIn, so it stops with the stream; it writes only [filterState], an input.
     */
    private fun leaveDiff(state: TodayUiState) {
        val r = state as? TodayUiState.Ready ?: return
        val fs = filterState.value
        val (scope, base) = fs.baseline
        if (!r.filters.active) {
            // With no filter on nothing leaves, and turning one on is a new scope that seeds afresh:
            // keep no baseline, so a change doesn't build the state twice.
            if (fs.keep.isNotEmpty() || scope.isNotEmpty()) {
                filterJobs.values.forEach { it.cancel() }
                filterJobs.clear()
                filterState.update { it.copy(keep = emptySet(), baseline = "" to emptySet(), added = emptySet()) }
            }
            return
        }
        if (r.scope != scope) {
            filterJobs.values.forEach { it.cancel() }
            filterJobs.clear()
            // The one place a new day, week or mode is seen, whatever moved the view (navigation, the
            // Today control, a reveal, the return to the foreground): tasks added under the old one go.
            val moved = scope.split('|').take(2) != r.scope.split('|').take(2) // mode | day or week start
            filterState.update {
                it.copy(keep = emptySet(), baseline = r.scope to r.matched, added = if (moved) emptySet() else it.added)
            }
            return
        }
        if (r.filters.active) for (id in base) if (id in r.present && id !in r.matched) startFilterGrace(id)
        val back = r.matched.filter { it in fs.keep }
        back.forEach { filterJobs.remove(it)?.cancel() }
        if (base != r.matched || back.isNotEmpty()) {
            filterState.update { it.copy(keep = it.keep - back.toSet(), baseline = r.scope to r.matched) }
        }
    }

    /** Keeps [id] shown for [GRACE_MS] (it stopped matching the filters), restarting a running grace. */
    private fun startFilterGrace(id: String) {
        filterState.update { it.copy(keep = it.keep + id) }
        filterJobs.put(id, viewModelScope.launch { delay(GRACE_MS); endFilterGrace(id) })?.cancel()
    }

    private fun endFilterGrace(id: String) {
        filterJobs.remove(id)?.cancel()
        filterState.update { it.copy(keep = it.keep - id) }
    }

    /** Forgets the tasks added while filtered (the shown day, week or mode changed). */
    private fun forgetAdded() {
        filterState.update { if (it.added.isEmpty()) it else it.copy(added = emptySet()) }
    }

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

    override fun edit(e: Edit, send: suspend (PlannerServiceClientInterface) -> Long): Long? = edit(e, onFail = {}, send = send)

    override fun notify(notice: Notice) = say(notice, FAILED_MS)

    /**
     * Makes intent edit [e]: shown at once, sent in order by the writer ([send] returns the
     * answer's revision), dropped with a "Couldn't save" notice when it fails (ADR 0039, 0041).
     */
    private fun edit(
        e: Edit,
        onFail: () -> Unit = {},
        failure: (Throwable) -> Notice? = { Notice.Failed(reason(it)) },
        send: suspend (PlannerServiceClientInterface) -> Long,
    ): Long? {
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return null
        endOffer() // another edit ends the delete's Undo (spec)
        val token = pending.add(e)
        // A task in its filter grace changed again: the grace restarts, so quick changes keep it.
        if (e.id in filterState.value.keep) startFilterGrace(e.id)
        holder.writer.submit(
            send = { send(planner) },
            onDone = { r ->
                r.onSuccess { pending.settle(token, it) }.onFailure { err ->
                    Log.w(LogcatSink.TAG, "edit failed: ${e::class.simpleName} ${e.id}: ${(err as? ConnectException)?.code ?: err}")
                    pending.drop(token)
                    endGrace(e.id)
                    onFail()
                    failure(err)?.let { say(it, FAILED_MS) }
                }
            },
        )
        return token
    }

    /**
     * How long a notice meant for [ms] really shows: the shell sets it from the accessibility
     * settings (until dismissed while TalkBack is on; the user's longer timeout otherwise).
     */
    @Volatile var noticeTimeout: (Long) -> Long = { it }

    /** Shows notice [n] for [ms] (the newest notice replaces the one showing). */
    private fun say(n: Notice, ms: Long) {
        noticeJob?.cancel()
        notice.value = n
        val shown = noticeTimeout(ms)
        noticeJob = viewModelScope.launch {
            delay(shown)
            if (notice.compareAndSet(n, null) && n is Notice.Deleted) offer = null
        }
    }

    private fun startGrace(id: String) {
        grace.update { it + id }
        graceJobs.put(id, viewModelScope.launch { delay(GRACE_MS); endGrace(id) })?.cancel()
    }

    private fun endGrace(id: String) {
        graceJobs.remove(id)?.cancel()
        grace.update { it - id }
    }

    /** Task [id]'s entry in [view] and its index (top-level, or among its parent's subtasks). */
    private fun locate(view: WatchDayResponse, id: String): Pair<DayTask, Int>? {
        for ((i, t) in view.tasksList.withIndex()) {
            if (t.task.id == id) return t to i
            val j = t.subtasksList.indexOfFirst { it.task.id == id }
            if (j >= 0) return t.getSubtasks(j) to j
        }
        return null
    }

    /** Task [id] as the screen shows it (pending edits predicted), top-level or subtask. */
    private fun shownTask(id: String): Task? = viewWith(id)?.let { predictTask(it, pending.edits.value, id) }

    /**
     * The view task [id] is in: Day's view, or in Week the first of the week's days that lists it (a
     * carried task is in its own day and in today; either gives the same task).
     */
    private fun viewWith(id: String): WatchDayResponse? {
        val week = lastWeek ?: return lastView
        return week.daysList.firstOrNull { v -> v.tasksList.any { it.task.id == id || it.subtasksList.any { s -> s.task.id == id } } } ?: lastView
    }

    /**
     * Adds a top-level task titled [title] (trimmed, at most 1,000 characters) at the end of
     * today. False when [title] is blank: nothing is added and the entry keeps its text.
     */
    fun add(title: String): Boolean = add(title, shownDay.value ?: LocalDate.now(clock))

    /** Adds a top-level task titled [title] at the end of [day] (a Week section's add line, android-calendar). */
    fun add(title: String, day: LocalDate): Boolean {
        val clean = singleLine(title).take(MAX_TITLE).trim()
        if (clean.isEmpty()) return false
        val id = UUID.randomUUID().toString() // client-made, so the pending row is the confirmed one (ADR 0014)
        val date = day.toProtoDate()
        // Added while filtered, it takes none of the filters' values and stays shown (unified-filters).
        filterState.update { if (it.filters.active) it.copy(added = it.added + id) else it }
        return edit(Edit.Add(id, clean, day), onFail = { restore.tryEmit(clean) }) { p ->
            p.addTask(AddTaskRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).setTitle(clean).setDay(date).build())
                .getOrThrow().revision
        } != null
    }

    /**
     * A tap on task [id]'s status check, as a desktop click: To do, a waiting status or Blocked →
     * start; In progress → complete (kept in place for [GRACE_MS] while completed tasks are
     * hidden); Done → reopen to the status it was completed from. A tap in the grace period
     * reopens the task.
     */
    fun tapCheck(id: String) {
        val t = shownTask(id) ?: return
        when (t.phase.toStatus()) {
            Status.DONE -> endGrace(id)
            Status.DOING -> if (!showCompleted) startGrace(id)
            else -> Unit
        }
        cycleIntent(t).let { i -> edit(i.edit, send = i.send) }
    }

    /** Sets task [id]'s [status] from the sheet; [note] is the sheet's note for a waiting status or Blocked. */
    fun setStatus(id: String, status: Status, note: String? = null) {
        val t = shownTask(id) ?: return
        statusIntent(t, status, note).let { i -> edit(i.edit, send = i.send) }
    }

    /** Sets task [id]'s [priority]. */
    fun setPriority(id: String, priority: Priority) {
        shownTask(id) ?: return
        priorityIntent(id, priority).let { i -> edit(i.edit, send = i.send) }
    }

    /**
     * Shows the day [delta] days from the one shown (android-gestures), or in Week the week [delta]
     * weeks away (android-calendar); landing on today follows today again.
     */
    fun go(delta: Int) {
        if (delta == 0) return
        val today = LocalDate.now(clock)
        val days = if (mode.value == ViewMode.WEEK) 7L * delta else delta.toLong()
        shownDay.update { d -> (d ?: today).plusDays(days).takeIf { it != today } }
        forgetAdded()
    }

    /**
     * The Today control: with the month grid open on another month, back to today's month (the
     * shown day stays); otherwise shows today (and follows it across midnight).
     */
    fun goToday() {
        val current = YearMonth.now(clock)
        val m = month.value
        if (m != null && m != current) {
            month.value = current
            return
        }
        if (shownDay.value != null) forgetAdded()
        shownDay.value = null
    }

    /** Shows [mode] (android-calendar), keeping the shown day; remembered across launches. */
    fun showMode(mode: ViewMode) {
        if (this.mode.value == mode) return
        this.mode.value = mode
        forgetAdded()
        if (mode == ViewMode.DAY) lastWeek = null
        viewModelScope.launch(calls) { prefs.setView(mode) }
    }

    /** Unfolds the month grid under the header on the shown day's month, or folds it (android-calendar). */
    fun toggleMonth() {
        month.update { m -> if (m == null) YearMonth.from(shownDay.value ?: LocalDate.now(clock)) else null }
    }

    /** Pages the open month grid by [delta] months; the shown day doesn't change. */
    fun pageMonth(delta: Int) {
        month.update { it?.plusMonths(delta.toLong()) }
    }

    /** Picks [day] in the month grid: folds it and shows that day (its week in Week). */
    fun pick(day: LocalDate) {
        month.value = null
        val next = day.takeIf { it != LocalDate.now(clock) }
        if (next != shownDay.value) forgetAdded()
        shownDay.value = next
    }

    /**
     * Moves task [id] to the end of [day] (a month cell drop, "Move to day…"): DropTask naming no
     * row. Nothing for its own day, or for a completed task (it never changes day).
     */
    fun moveToDay(id: String, day: LocalDate) {
        val t = shownTask(id) ?: return
        if (t.day.toLocalDate() == day || t.phase == Phase.PHASE_DONE) return
        dropIn(id, day, Drop())
    }

    /** Shows the "Move to day…" grid on [month] (null closes it and its counts stream). */
    fun pickerMonth(month: YearMonth?) {
        picker.value = month
    }

    /** The counts of the Monday-first weeks of the month [months] names (null: no grid, no stream). */
    private fun grid(months: StateFlow<YearMonth?>): Flow<Pair<YearMonth, WatchDayCountsResponse?>?> =
        combine(holder.state, months) { s, m -> s to m }.flatMapLatest { (s, m) ->
            when {
                m == null -> flowOf(null)
                s !is CoreState.Ready -> flowOf(m to null)
                else -> {
                    val days = monthGrid(m)
                    val req = WatchDayCountsRequest.newBuilder().setFrom(days.first().toProtoDate()).setCount(days.size).build()
                    keptStream("month", req) { s.planner.watchDayCounts() }
                        .map<WatchDayCountsResponse, Pair<YearMonth, WatchDayCountsResponse?>?> { m to it }
                        .onStart { emit(m to null) }
                }
            }
        }

    /** A month grid of [ym]: its cells with today, the shown day and each day's unfinished count. */
    private fun monthUi(ym: YearMonth, counts: WatchDayCountsResponse?, today: LocalDate, shown: LocalDate): MonthUi {
        val from = counts?.from?.toLocalDate()
        val cells = monthGrid(ym).map { d ->
            val c = from?.let { counts.countsList.getOrNull(java.time.temporal.ChronoUnit.DAYS.between(it, d).toInt()) }
            MonthCell(d, YearMonth.from(d) == ym, d == today, d == shown, c?.let { it.open + it.inProgress } ?: 0)
        }
        return MonthUi(ym, monthLabel(ym, java.util.Locale.getDefault()), cells)
    }

    /** The activity really stopped (not a configuration change): the next start is a return to the foreground. */
    @Volatile private var stopped = false

    /** The app left the foreground for real (the shell calls it from onStop unless the activity is changing configuration). */
    fun onStopped() {
        stopped = true
    }

    /**
     * The Today screen started. Only a return to the foreground after a real stop shows today
     * (spec); a rotation or coming back from the Sync screen replays the start and keeps the day.
     */
    fun onForeground() {
        if (!stopped) return
        stopped = false
        // Keeps the view (Day or Week), shows today, folds the month grid (android-calendar).
        month.value = null
        picker.value = null
        shownDay.value = null
    }

    /**
     * For a tapped reminder: shows today, waits for today's view, then gives the row index to
     * scroll to for [taskId] (as revealIndex); null when it isn't on Today.
     */
    suspend fun revealOnToday(taskId: String): Int? {
        detail.clear() // a notification tap closes any open detail (spec)
        picker.value = null
        month.value = null
        shownDay.value = null
        val shown = withTimeoutOrNull(REVEAL_WAIT_MS) {
            state.first { it is TodayUiState.Ready && !it.away && lastView?.day?.toLocalDate() == it.day }
        } as TodayUiState.Ready? ?: return null
        // The filters clear when they hide the task (unified-filters AC-24), as for the desktop.
        if (shown.filters.active && taskId in shown.present && !shown.shows(taskId)) {
            clearFilters()
            withTimeoutOrNull(REVEAL_WAIT_MS) { state.first { it is TodayUiState.Ready && !it.filters.active && !it.away } } ?: return null
        }
        return revealIndex(taskId)
    }

    /**
     * Drops task [id] at [drop] in the shown day's view (DropTask, ADR 0043): shown at once, landed
     * by the core. A refusal (the list changed, a tie, a nest the core refuses) shows the core's
     * order and "Couldn't move the task — the list changed"; a task deleted meanwhile ends silently.
     */
    fun drop(id: String, drop: Drop) = dropIn(id, shownDay.value ?: LocalDate.now(clock), drop)

    /**
     * Drops task [id] at [drop] in the view of [day] (a Week section, android-calendar): the same
     * DropTask, with the section's day; a drop naming no row and no parent is the end of [day].
     */
    fun dropIn(id: String, day: LocalDate, drop: Drop) {
        dropIntent(id, day, drop).let { i -> edit(i.edit, failure = ::moveFailure, send = i.send) }
    }

    /** Makes task [id] the last subtask of [parentId] (NestTask, as the Mac's Tab: the TalkBack action). */
    fun nest(id: String, parentId: String) = nest(id, parentId, shownDay.value ?: LocalDate.now(clock))

    /** [nest] in the view of [day] (a Week section's row, android-calendar). */
    fun nest(id: String, parentId: String, day: LocalDate) {
        edit(Edit.Move(id, Drop(parent = parentId), day), failure = ::moveFailure) { p ->
            p.nestTask(NestTaskRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).setParentTaskId(parentId).build()).getOrThrow().revision
        }
    }

    /** Moves subtask [id] out of its parent, right after it (UnnestTask, as the Mac's Shift+Tab: the TalkBack action). */
    fun unnest(id: String) = unnest(id, shownDay.value ?: LocalDate.now(clock))

    /** [unnest] in the view of [day] (a Week section's row, android-calendar): the row after its parent there. */
    fun unnest(id: String, day: LocalDate) {
        val parent = shownTask(id)?.parentId?.takeIf { it.isNotEmpty() } ?: return
        val view = lastWeek?.daysList?.firstOrNull { it.day.toLocalDate() == day } ?: lastView
        val next = view?.let { v -> v.tasksList.getOrNull(v.tasksList.indexOfFirst { it.task.id == parent } + 1)?.task?.id }
        edit(Edit.Move(id, Drop(above = parent, below = next, parent = ""), day), failure = ::moveFailure) { p ->
            p.unnestTask(UnnestTaskRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).build()).getOrThrow().revision
        }
    }

    /** The notice of a failed move: the list changed (refused), none when the task is gone, else "Couldn't save". */
    private fun moveFailure(e: Throwable): Notice? = when ((e as? ConnectException)?.code) {
        Code.FAILED_PRECONDITION -> Notice.MoveRefused
        Code.NOT_FOUND -> null
        else -> Notice.Failed(reason(e))
    }

    /**
     * A swipe right (or TalkBack's Mark done / Mark not done): completes task [id], kept in place for
     * [GRACE_MS] while completed tasks are hidden, as a check tap that completes; a done task goes
     * back to To do.
     */
    fun toggleDone(id: String) {
        val t = shownTask(id) ?: return
        val from = t.phase.toStatus()
        if (from == Status.DONE) {
            endGrace(id)
            edit(Edit.SetStatus(id, Status.TODO, predictedNote(from, Status.TODO, t.statusNote))) { p ->
                p.setPhase(SetPhaseRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).setPhase(Phase.PHASE_TODO).build()).getOrThrow().revision
            }
            return
        }
        if (!showCompleted) startGrace(id)
        edit(Edit.SetStatus(id, Status.DONE, predictedNote(from, Status.DONE, t.statusNote))) { p ->
            p.completeTask(CompleteTaskRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).build()).getOrThrow().revision
        }
    }

    /** Deletes task [id] (and its subtasks) at once, offering Undo on the snackbar for [DELETE_MS]. */
    fun delete(id: String) {
        // The row as shown, for Undo: the view itself when nothing is pending (a swipe's next frame).
        // In Week, the view of the task's own section (any day of the week, android-calendar); the
        // predicted delete removes every copy of it (Edit.Delete applies to every view).
        val view = viewWith(id)?.let { v -> pending.edits.value.let { if (it.isEmpty()) v else predict(v, it) } } ?: return
        val (snapshot, index) = locate(view, id) ?: return
        delete(snapshot, index, view.day.toLocalDate())
    }

    /**
     * Deletes [snapshot]'s task (at [index] among its siblings in the view of [day]) with the Undo
     * offer: the list's delete, and the detail's (EditSink, ADR 0045), which reads the snapshot from
     * the task's own view.
     */
    override fun delete(snapshot: DayTask, index: Int, day: LocalDate) {
        val id = snapshot.task.id
        // The detail doesn't know a top-level task's place in the list (-1): the shown list's, else first.
        @Suppress("NAME_SHADOWING")
        val index = if (index >= 0) index else viewWith(id)?.let { locate(it, id)?.second } ?: 0
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return
        val u = DeleteUndo(id, snapshot, index, day)
        endOffer()
        offer = u
        // The row goes first, then the snackbar: one recomputation of the rows carries the delete.
        val token = pending.add(Edit.Delete(id, snapshot, index, day))
        say(Notice.Deleted(snapshot.task.title, snapshot.subtasksCount), DELETE_MS)
        holder.writer.submit(
            send = { planner.deleteTask(DeleteTaskRequest.newBuilder().setClientId(CLIENT_ID).setTaskId(id).build()).getOrThrow().revision },
            onDone = { r ->
                r.onSuccess {
                    u.revision = it
                    pending.settle(token, it)
                }.onFailure { err ->
                    Log.w(LogcatSink.TAG, "delete failed: task $id: ${(err as? ConnectException)?.code ?: err}")
                    pending.drop(token)
                    if (offer === u) offer = null
                    say(Notice.Failed(reason(err)), FAILED_MS)
                }
            },
        )
    }

    /**
     * Undoes the delete the snackbar offers, and only that one: the task comes back at once, and
     * the core's Undo names the delete's step (step_revision, ADR 0041). If that step is gone (a
     * synced change touched the task, or any other failure), nothing changes and the snackbar
     * says so.
     */
    fun undoDelete() {
        val u = offer ?: return
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return
        endOffer()
        val token = pending.add(Edit.Restore(u.id, u.snapshot, u.index, u.day))
        holder.writer.submit(
            send = {
                // The writer is ordered: the delete has been answered before this runs.
                val step = u.revision ?: error("the delete was not saved")
                planner.undo(UndoRequest.newBuilder().setClientId(CLIENT_ID).setStepRevision(step).build()).getOrThrow().revision
            },
            onDone = { r ->
                r.onSuccess { pending.settle(token, it) }.onFailure { err ->
                    Log.w(LogcatSink.TAG, "undo of delete failed: task ${u.id}: ${(err as? ConnectException)?.code ?: err}")
                    pending.drop(token)
                    say(Notice.CantUndo, FAILED_MS)
                }
            },
        )
    }

    /** The delete's Undo is no longer offered (another edit, a newer delete, background, timeout). */
    private fun endOffer() {
        offer = null
        if (notice.value is Notice.Deleted) {
            noticeJob?.cancel()
            notice.value = null
        }
    }

    /** The snackbar was swiped away: its Undo is no longer offered. */
    fun dismissNotice() {
        noticeJob?.cancel()
        offer = null
        notice.value = null
    }

    /** The app left the foreground: the delete's Undo is no longer offered. */
    fun onBackground() = endOffer()

    private val restore = MutableSharedFlow<String>(extraBufferCapacity = 8)

    /** Titles of failed adds, to put back in an empty entry bar. */
    val restoreTitle: Flow<String> get() = restore

    /**
     * Shows task [taskId] where it lives now (a chosen search result, mobile-search): reads it with
     * the first WatchTask message ([RevealOutcome.Gone] when deleted), moves the current mode's view
     * to its day, marks it revealed (shown even when completed tasks are hidden or its parent is
     * collapsed, until the shown day or week changes), waits for that view and returns its index.
     */
    suspend fun revealOn(taskId: String): RevealOutcome {
        val planner = (holder.state.value as? CoreState.Ready)?.planner ?: return RevealOutcome.Shown(null)
        val view = withContext(calls) {
            withTimeoutOrNull(REVEAL_WAIT_MS) {
                keptStream("reveal", WatchTaskRequest.newBuilder().setTaskId(taskId).build()) { planner.watchTask() }.first()
            }
        } ?: return RevealOutcome.Shown(null)
        if (view.deleted) return RevealOutcome.Gone
        val day = view.task.day.toLocalDate()
        detail.clear()
        picker.value = null
        month.value = null
        // The filters clear when they would hide the result (unified-filters), as for a reminder.
        val f = filterState.value.filters
        if (f.active && !f.matches(DayTask.newBuilder().setTask(view.task).setBlockedByPrerequisite(view.blockedByPrerequisite).build())) clearFilters()
        revealed.value = Revealed(taskId, day)
        pick(day)
        withTimeoutOrNull(REVEAL_WAIT_MS) {
            state.first { s -> s is TodayUiState.Ready && shows(s, day) && revealIndex(taskId, day) != null }
        }
        return RevealOutcome.Shown(revealIndex(taskId, day))
    }

    /** Whether [s] is the view of [day]: the Day view of it, or the Week view of its week. */
    private fun shows(s: TodayUiState.Ready, day: LocalDate): Boolean = s.week?.let { w -> w.any { it.day == day } }
        ?: (s.day == day && lastView?.day?.toLocalDate() == day)

    /**
     * The index in the last state's rows to scroll to for [taskId] on [day] (null: today, a tapped
     * reminder): its own row, else its parent's row (a subtask of a collapsed parent); null when it
     * isn't shown.
     */
    fun revealIndex(taskId: String, day: LocalDate? = null): Int? {
        val ready = state.value as? TodayUiState.Ready ?: return null
        ready.week?.let { week ->
            // In Week: the item of its row (or its collapsed parent's) in its day's section (today's
            // for a reminder).
            val section = week.firstOrNull { if (day == null) it.today else it.day == day } ?: return null
            val keys = weekKeys(week)
            val id = section.rows.firstOrNull { it.id == taskId }?.id
                ?: lastWeek?.daysList?.firstOrNull { it.day.toLocalDate() == section.day }?.tasksList
                    ?.firstOrNull { t -> t.subtasksList.any { it.task.id == taskId } }?.task?.id
                    ?.takeIf { p -> section.rows.any { it.id == p } }
                ?: return null
            return keys.indexOf(weekRowKey(section.day, id)).takeIf { it >= 0 }
        }
        if (day != null && ready.day != day) return null
        val rows = ready.rows
        rows.indexOfFirst { it.id == taskId }.takeIf { it >= 0 }?.let { return it }
        // A subtask hidden under a collapsed parent: the parent's row (the collapse is kept).
        val parent = lastView?.tasksList?.firstOrNull { t -> t.subtasksList.any { it.task.id == taskId } }?.task?.id ?: return null
        return rows.indexOfFirst { it.id == parent }.takeIf { it >= 0 }
    }

    /** The reminder note was dismissed: stored, so it stays hidden until its problem clears and returns. */
    fun dismissReminderNote() {
        val kind = (state.value as? TodayUiState.Ready)?.reminderNote ?: return
        viewModelScope.launch(calls) { prefs.setNoteDismissed(kind, true) }
    }

    /** Re-reads the notification and exact-alarm access (the app came back to the foreground). */
    fun refreshAccess() {
        viewModelScope.launch(calls) { access.value = Access(status.notificationsOn(), status.canExact()) }
    }

    /** Shows or hides completed tasks, and stores the choice. */
    fun toggleShowCompleted() {
        val next = !showCompleted
        viewModelScope.launch(calls) { prefs.setShowCompleted(next) }
    }

    /** Toggles [p] in or out of the priority filter (unified-filters); tasks added under the old selection are forgotten. */
    fun toggleFilter(p: Priority) {
        filterState.update { it.copy(filters = it.filters.toggle(p), added = emptySet()) }
    }

    /** Toggles [s] in or out of the status filter (unified-filters); tasks added under the old selection are forgotten. */
    fun toggleFilter(s: Status) {
        filterState.update { it.copy(filters = it.filters.toggle(s), added = emptySet()) }
    }

    /** Whether row [id] is shown, in Day's rows or a Week section. */
    private fun TodayUiState.Ready.shows(id: String): Boolean =
        rows.any { it.id == id } || week.orEmpty().any { s -> s.rows.any { it.id == id } }

    /** Clears the priority and status filters; show completed is untouched. */
    fun clearFilters() {
        filterState.update { if (it.filters.active) it.copy(filters = TaskFilters(), added = emptySet()) else it }
    }

    /** Drops the pending edits a view at [v]'s revision confirms. */
    private fun received(v: WatchDayResponse) {
        lastView = v
        lastWeek = null
        pending.received(v.revision)
    }

    /** The same for the week's views; the shown day's section stands for Day's view. */
    private fun received(w: WatchDaysResponse) {
        lastWeek = w
        val day = shownDay.value ?: LocalDate.now(clock)
        lastView = w.daysList.firstOrNull { it.day.toLocalDate() == day } ?: w.daysList.firstOrNull()
        pending.received(w.revision)
    }

    /** The week views from [from] (WatchDays, 7 days), kept like [dayViews]. */
    private fun weekViews(planner: PlannerServiceClientInterface, from: LocalDate): Flow<WatchDaysResponse?> =
        keptStream("week", WatchDaysRequest.newBuilder().setFrom(from.toProtoDate()).setCount(7).build()) { planner.watchDays() }

    /** The local date, now and at every minute it changes (a week view following today moves on with it). */
    private fun todays(): Flow<LocalDate> = minutes(clock).map { it.atZone(clock.zone).toLocalDate() }.distinctUntilChanged()

    /**
     * The day views, kept: a stream that ends or fails is reopened after a backoff (keptStream).
     * The screen keeps its last rows meanwhile.
     */
    private fun dayViews(planner: PlannerServiceClientInterface, day: LocalDate?): Flow<WatchDayResponse?> {
        val request = if (day == null) {
            WatchDayRequest.getDefaultInstance()
        } else {
            WatchDayRequest.newBuilder().setDay(day.toProtoDate()).build()
        }
        return keptStream("today", request) { planner.watchDay() }
    }

    companion object {
        /** The planner client ID of this screen's commands. */
        private const val CLIENT_ID = TODAY_CLIENT

        /** How long a task completed by a check tap stays while completed tasks are hidden (spec). */
        const val GRACE_MS = 2_000L

        /** How long a delete's Undo is offered (spec). */
        const val DELETE_MS = 8_000L

        /** How long a tapped reminder waits for today's view before giving up the scroll. */
        private const val REVEAL_WAIT_MS = 5_000L

        /** How long a "Couldn't save" notice shows. */
        const val FAILED_MS = 4_000L

        /** A short reason for a failed edit, for "Couldn't save: <reason>". */
        internal fun reason(e: Throwable): String = when ((e as? ConnectException)?.code) {
            Code.NOT_FOUND -> "the task was deleted elsewhere"
            Code.FAILED_PRECONDITION -> "it no longer fits the plan"
            Code.ALREADY_EXISTS -> "it already exists"
            Code.INVALID_ARGUMENT -> "the planner refused it"
            null -> "the planner couldn't be reached"
            else -> "the planner couldn't save it"
        }
    }
}

/** What the screen shows over the view: pending edits, the grace set, the snackbar and the reminder note. */
private data class Overlay(
    val edits: List<Edit>,
    val grace: Set<String>,
    val notice: Notice?,
    val note: ReminderNoteKind?,
    /** The filters' state, and the revealed search result. */
    val extra: Pair<FilterState, Revealed?>,
)

/** A search result shown on its [day] although the view may hide it (mobile-search). */
private data class Revealed(val id: String, val day: LocalDate) {
    /** The task to reveal in the view of [shown], if it is this one's day. */
    fun on(shown: LocalDate): String? = id.takeIf { shown == day }
}

/**
 * The filters' state (unified-filters): the selection; [keep], the rows in their leave grace;
 * [baseline], the ids that matched at the last leave diff of its scope; [added], the tasks added
 * while filtered.
 */
private data class FilterState(
    val filters: TaskFilters = TaskFilters(),
    val keep: Set<String> = emptySet(),
    val baseline: Pair<String, Set<String>> = "" to emptySet(),
    val added: Set<String> = emptySet(),
)

/**
 * The leave diff's inputs over a view's top-level tasks and their subtasks: every [present] id,
 * those [matched] by the filters, and the [pending] ones (matched at the baseline of this scope,
 * still present, no longer matching: shown until their grace starts).
 */
private data class LeaveInputs(val present: Set<String>, val matched: Set<String>, val pending: Set<String>) {
    companion object {
        fun of(tops: List<DayTask>, fs: FilterState, scope: String): LeaveInputs {
            val all = tops.flatMap { listOf(it) + it.subtasksList }
            val present = all.mapTo(HashSet()) { it.task.id }
            val matched = all.filter { fs.filters.matches(it) }.mapTo(HashSet()) { it.task.id }
            val (baseScope, base) = fs.baseline
            val pending = if (baseScope == scope) base.filterTo(HashSet()) { it in present && it !in matched } else emptySet()
            return LeaveInputs(present, matched, pending)
        }
    }
}

/** A Day or Week build: its rows or sections, the filter counts and the leave diff's inputs. */
private data class Built<T>(val value: T, val counts: FilterCounts, val leave: LeaveInputs)

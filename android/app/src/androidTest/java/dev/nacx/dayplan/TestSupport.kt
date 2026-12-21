/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan

import android.content.Context
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.test.core.app.ApplicationProvider
import androidx.test.platform.app.InstrumentationRegistry
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DeleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetPendingCountRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetStatusNoteRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import com.google.protobuf.FieldMask
import com.google.protobuf.Timestamp
import java.time.Instant
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withTimeout
import org.junit.Assert.fail
import java.io.FileInputStream
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.time.format.TextStyle
import java.util.Locale

// Shared helpers of the instrumented acceptance tests (README: test/acceptance/android-skeleton).

/** The planner client ID the tests' own commands use. */
const val ME = "android-skeleton-test"

/** Bounds every wait on the core (opening, streams). */
const val SOON_MS = 15_000L

/** The app's context. */
val context: Context get() = ApplicationProvider.getApplicationContext()

/** The process's Application. */
fun app(): DayplanApp = ApplicationProvider.getApplicationContext()

/** Waits until [holder] has opened its core, failing the test if it failed or never opens. */
suspend fun awaitReady(holder: CoreHolder = app().core): CoreState.Ready {
    val state = withTimeout(SOON_MS) { holder.state.first { it !is CoreState.Starting } }
    if (state is CoreState.Failed) fail("the core failed to open: ${state.reason}")
    return state as CoreState.Ready
}

/** Waits until [holder] has settled, failing the test unless the core failed to open. */
suspend fun awaitFailed(holder: CoreHolder): CoreState.Failed {
    val state = withTimeout(SOON_MS) { holder.state.first { it !is CoreState.Starting } }
    if (state !is CoreState.Failed) fail("the core opened, want a failure: $state")
    return state as CoreState.Failed
}

/** The proto date [days] after today. */
fun day(days: Long = 0): com.google.type.Date {
    val d = LocalDate.now().plusDays(days)
    return com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()
}

/** Adds a task titled [title] on [date] (today by default). */
suspend fun PlannerServiceClientInterface.add(title: String, date: com.google.type.Date = day()): Task =
    addTask(AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setDay(date).build()).getOrThrow().task

/** Adds a task titled [title] on [date] with [priority]. */
suspend fun PlannerServiceClientInterface.add(title: String, date: com.google.type.Date, priority: Priority): Task =
    addTask(
        AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setDay(date).setPriority(priority).build(),
    ).getOrThrow().task

/** Adds a subtask titled [title] under [parent]. */
suspend fun PlannerServiceClientInterface.addSub(parent: String, title: String): Task =
    addTask(AddTaskRequest.newBuilder().setClientId(ME).setTitle(title).setParentTaskId(parent).build()).getOrThrow().task

/** Sets task [id]'s phase, with an optional status [note]. */
suspend fun PlannerServiceClientInterface.setPhase(id: String, phase: Phase, note: String? = null) {
    val req = SetPhaseRequest.newBuilder().setClientId(ME).setTaskId(id).setPhase(phase)
    if (note != null) req.setNote(note)
    setPhase(req.build()).getOrThrow()
}

/** Sets task [id]'s status note. */
suspend fun PlannerServiceClientInterface.setStatusNote(id: String, note: String) {
    setStatusNote(SetStatusNoteRequest.newBuilder().setClientId(ME).setTaskId(id).setNote(note).build()).getOrThrow()
}

/** Sets task [id]'s notes. */
suspend fun PlannerServiceClientInterface.setNotes(id: String, notes: String) {
    updateTask(
        UpdateTaskRequest.newBuilder().setClientId(ME)
            .setTask(Task.newBuilder().setId(id).setNotes(notes))
            .setUpdateMask(FieldMask.newBuilder().addPaths("notes"))
            .build(),
    ).getOrThrow()
}

/** Links [dependent] to [prerequisite] with [kind] (blocked-by by default). */
suspend fun PlannerServiceClientInterface.link(
    dependent: String,
    prerequisite: String,
    kind: LinkKind = LinkKind.LINK_KIND_BLOCKED_BY,
) {
    linkTasks(
        LinkTasksRequest.newBuilder().setClientId(ME).setTaskId(dependent).setPrerequisiteTaskId(prerequisite)
            .setKind(kind).build(),
    ).getOrThrow()
}

/** Sets task [id]'s reminder at [at]. */
suspend fun PlannerServiceClientInterface.setReminder(id: String, at: Instant) {
    setReminder(
        SetReminderRequest.newBuilder().setClientId(ME).setTaskId(id)
            .setRemindAt(Timestamp.newBuilder().setSeconds(at.epochSecond).setNanos(at.nano)).build(),
    ).getOrThrow()
}

/** Makes task [id] repeat by [recurrence] (daily by default). */
suspend fun PlannerServiceClientInterface.setRecurrence(
    id: String,
    recurrence: Recurrence = Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance()).build(),
) {
    setRecurrence(SetRecurrenceRequest.newBuilder().setClientId(ME).setTaskId(id).setRecurrence(recurrence).build())
        .getOrThrow()
}

/** Stores task [id]'s collapse. */
suspend fun PlannerServiceClientInterface.setCollapsed(id: String, collapsed: Boolean) {
    setCollapsed(SetCollapsedRequest.newBuilder().setClientId(ME).setTaskId(id).setCollapsed(collapsed).build())
        .getOrThrow()
}

/** The first (current) WatchDay view; the stream is closed after it. */
suspend fun PlannerServiceClientInterface.watchDayFirst(): WatchDayResponse {
    val stream = watchDay()
    try {
        stream.sendAndClose(WatchDayRequest.getDefaultInstance())
        return withTimeout(SOON_MS) { stream.responseChannel().receive() }
    } finally {
        stream.receiveClose()
    }
}

/** Completes task [id]. */
suspend fun PlannerServiceClientInterface.complete(id: String) {
    completeTask(CompleteTaskRequest.newBuilder().setClientId(ME).setTaskId(id).build()).getOrThrow()
}

/** Today's pending count. */
suspend fun PlannerServiceClientInterface.pendingCount(): Int =
    getPendingCount(GetPendingCountRequest.getDefaultInstance()).getOrThrow().count

/** Every task from ten years ago to a year ahead, paging to the end. */
suspend fun PlannerServiceClientInterface.everything(): List<Task> {
    val tasks = mutableListOf<Task>()
    var token = ""
    do {
        val page = getSnapshot(
            GetSnapshotRequest.newBuilder().setFrom(day(-3650)).setTo(day(366)).setPageToken(token).build(),
        ).getOrThrow()
        tasks += page.tasksList
        token = page.nextPageToken
    } while (token.isNotEmpty())
    return tasks
}

/** Deletes every task, so today's pending count is 0 (the app's database is shared by every test). */
suspend fun PlannerServiceClientInterface.deleteEverything() {
    for (task in everything().filter { it.parentId.isEmpty() }) {
        deleteTask(DeleteTaskRequest.newBuilder().setClientId(ME).setTaskId(task.id).build())
    }
    if (pendingCount() != 0) fail("fixture: today's pending count is ${pendingCount()} after deleting every task")
}

/** Runs a shell command as the shell user and returns its output. */
fun shell(command: String): String {
    val pfd = InstrumentationRegistry.getInstrumentation().uiAutomation.executeShellCommand(command)
    return FileInputStream(pfd.fileDescriptor).use { it.readBytes().decodeToString() }.also { pfd.close() }
}

/** Matches every node that carries text. */
private val hasAnyText = SemanticsMatcher.keyIsDefined(SemanticsProperties.Text)

/**
 * Every text on screen, in tree order, joined by spaces, with white space collapsed and typographic
 * apostrophes made plain: the count may be one text or a number and a caption.
 */
fun ComposeTestRule.screenText(): String =
    onAllNodes(hasAnyText, useUnmergedTree = true).fetchSemanticsNodes()
        .flatMap { node -> node.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text } }
        .joinToString(" ")
        .replace('’', '\'')
        .replace(Regex("\\s+"), " ")

/** The Today header's counts on screen ("4 open · 1 in progress · 2 done"), or null. */
fun ComposeTestRule.countLine(): String? =
    Regex("(\\d+ open · \\d+ in progress · +\\d+ done)").find(screenText())?.groupValues?.get(1)

/** Waits until the count line reads [expected], failing after [timeoutMs]. */
fun ComposeTestRule.waitForCount(expected: String, timeoutMs: Long = SOON_MS) {
    try {
        waitUntil(timeoutMs) { countLine() == expected }
    } catch (e: Throwable) {
        throw AssertionError("the screen doesn't read \"$expected\" within $timeoutMs ms; it reads \"${screenText()}\"", e)
    }
}

/** Whether the screen [text] starts with the Today header's label (android-gestures: the header names the day). */
fun namesToday(text: String): Boolean = text.startsWith("Today")

/**
 * Whether [text] shows [date] in the device's locale: one of its localized formats, or its day of
 * the month with its month's name (full or short).
 */
fun showsDate(text: String, date: LocalDate = LocalDate.now(), locale: Locale = Locale.getDefault()): Boolean {
    val formats = FormatStyle.entries.map { DateTimeFormatter.ofLocalizedDate(it).withLocale(locale).format(date) }
    if (formats.any { text.contains(it.replace('’', '\'').replace(Regex("\\s+"), " ")) }) return true
    val months = listOf(TextStyle.FULL, TextStyle.FULL_STANDALONE, TextStyle.SHORT, TextStyle.SHORT_STANDALONE)
        .map { date.month.getDisplayName(it, locale).trimEnd('.') }
    return months.any { text.contains(it, ignoreCase = true) } &&
        Regex("(?:^|\\D)${date.dayOfMonth}(?:\\D|$)").containsMatchIn(text)
}

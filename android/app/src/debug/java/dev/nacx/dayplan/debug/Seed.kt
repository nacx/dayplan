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

package dev.nacx.dayplan.debug

import android.util.Log
import com.connectrpc.getOrThrow
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.proto.dayplan.v1.LinkTasksRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.proto.dayplan.v1.SetCollapsedRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetRecurrenceRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetReminderRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UpdateTaskRequest
import com.google.protobuf.FieldMask
import java.time.Clock
import java.time.Duration
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime

/**
 * The debug sample day: a few tasks for today that show every row signal (carried over, subtasks
 * done and open with one parent collapsed, each status and priority, a status note, notes, a task
 * blocked by a prerequisite and a linked one, a daily series, a reminder within the hour and a
 * later one, a task completed today). Written through the API like any client; it does nothing
 * when the database already has a task.
 */
class Seed(private val planner: PlannerServiceClientInterface, private val clock: Clock = Clock.systemDefaultZone()) {
    suspend fun run() {
        val today = LocalDate.now(clock)
        val any = planner.getSnapshot(
            GetSnapshotRequest.newBuilder().setFrom(date(today.minusYears(10))).setTo(date(today.plusYears(1))).setPageSize(1).build(),
        ).getOrThrow()
        if (any.tasksCount > 0) {
            Log.i(LogcatSink.TAG, "seed skipped: the database has tasks")
            return
        }
        var added = 0
        suspend fun add(title: String, priority: Priority = Priority.PRIORITY_UNSPECIFIED, days: Long = 0, parent: String? = null): String {
            val req = AddTaskRequest.newBuilder().setClientId(CLIENT).setTitle(title).setPriority(priority)
            if (parent != null) req.setParentTaskId(parent) else req.setDay(date(today.plusDays(days)))
            added++
            return planner.addTask(req.build()).getOrThrow().task.id
        }
        suspend fun phase(id: String, phase: Phase, note: String? = null) {
            val req = SetPhaseRequest.newBuilder().setClientId(CLIENT).setTaskId(id).setPhase(phase)
            if (note != null) req.setNote(note)
            planner.setPhase(req.build()).getOrThrow()
        }
        suspend fun complete(id: String) =
            planner.completeTask(CompleteTaskRequest.newBuilder().setClientId(CLIENT).setTaskId(id).build()).getOrThrow()
        suspend fun remind(id: String, at: Instant) = planner.setReminder(
            SetReminderRequest.newBuilder().setClientId(CLIENT).setTaskId(id)
                .setRemindAt(Timestamp.newBuilder().setSeconds(at.epochSecond)).build(),
        ).getOrThrow()
        suspend fun link(dependent: String, prerequisite: String, kind: LinkKind) = planner.linkTasks(
            LinkTasksRequest.newBuilder().setClientId(CLIENT).setTaskId(dependent).setPrerequisiteTaskId(prerequisite).setKind(kind).build(),
        ).getOrThrow()

        val passport = add("Renew passport", Priority.PRIORITY_HIGH, days = -2)
        planner.updateTask(
            UpdateTaskRequest.newBuilder().setClientId(CLIENT)
                .setTask(Task.newBuilder().setId(passport).setNotes("Bring the old one and two photos."))
                .setUpdateMask(FieldMask.newBuilder().addPaths("notes")).build(),
        ).getOrThrow()

        val budget = add("Reply to Marta about the Q1 budget", Priority.PRIORITY_MEDIUM, days = -1)
        phase(budget, Phase.PHASE_NEEDS_FOLLOW_UP, "waiting for the final numbers")

        val review = add("Write the sync design review", Priority.PRIORITY_HIGH)
        phase(review, Phase.PHASE_DOING)
        complete(add("Outline the conflict cases", parent = review))
        phase(add("Draft the HLC section", parent = review), Phase.PHASE_DOING)
        add("Diagrams", parent = review)
        remind(review, clock.instant().plus(Duration.ofMinutes(30)))

        val disk = add("Order the new disk", Priority.PRIORITY_LOW)
        val deploy = add("Deploy the worker to the home server", Priority.PRIORITY_MEDIUM)
        phase(deploy, Phase.PHASE_BLOCKED, "needs the new disk")
        link(deploy, disk, LinkKind.LINK_KIND_BLOCKED_BY)

        val pr = add("Review Pau's pull request on pairing", Priority.PRIORITY_LOW)
        phase(pr, Phase.PHASE_WAITING_FOR_REVIEW)
        link(budget, pr, LinkKind.LINK_KIND_DEPENDS_ON)

        phase(add("Ask for feedback on the onboarding copy"), Phase.PHASE_WAITING_FOR_FEEDBACK)

        val trip = add("Plan the weekend trip", Priority.PRIORITY_LOW)
        complete(add("Book the train", parent = trip))
        add("Find a place to stay", parent = trip)
        planner.setCollapsed(SetCollapsedRequest.newBuilder().setClientId(CLIENT).setTaskId(trip).setCollapsed(true).build())
            .getOrThrow()

        val plants = add("Water the plants")
        planner.setRecurrence(
            SetRecurrenceRequest.newBuilder().setClientId(CLIENT).setTaskId(plants)
                .setRecurrence(Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance())).build(),
        ).getOrThrow()
        val evening = today.atTime(LocalTime.of(19, 0)).atZone(clock.zone).toInstant()
        val later = clock.instant().plus(Duration.ofHours(2))
        remind(plants, if (evening.isAfter(later)) evening else later)

        complete(add("Call the plumber", Priority.PRIORITY_MEDIUM))
        Log.i(LogcatSink.TAG, "seed added $added tasks")
    }

    private fun date(d: LocalDate) = com.google.type.Date.newBuilder().setYear(d.year).setMonth(d.monthValue).setDay(d.dayOfMonth).build()

    private companion object {
        const val CLIENT = "android-seed"
    }
}

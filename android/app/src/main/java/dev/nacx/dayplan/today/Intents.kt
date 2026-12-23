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

import com.connectrpc.getOrThrow
import dev.nacx.dayplan.proto.dayplan.v1.CompleteTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.DropTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.Phase
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SetPhaseRequest
import dev.nacx.dayplan.proto.dayplan.v1.SetPriorityRequest
import dev.nacx.dayplan.proto.dayplan.v1.StartTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.Task
import dev.nacx.dayplan.proto.dayplan.v1.UncompleteTaskRequest
import java.time.LocalDate

// The task intents Today's list and the detail page share (ADR 0045): each is the predicted edit
// and the RPC that makes it, built from the task as shown, so both screens send the same commands.

/** The planner client ID of the phone's task edits (one undo history: Today and the detail). */
internal const val TODAY_CLIENT = "android-today"

/** Statuses that take the sheet's optional note. */
internal val NOTED = setOf(Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP, Status.BLOCKED)

/** An edit and the RPC that makes it (its answer's revision). */
internal class TaskIntent(val edit: Edit, val send: suspend (PlannerServiceClientInterface) -> Long)

/**
 * Task [t] set to [status] from the status list; [note] is the list's note for a waiting status or
 * Blocked ("" for none). Done completes; To do and In progress send no note, so the core applies
 * ADR 0025's default (a change clears it).
 */
internal fun statusIntent(t: Task, status: Status, note: String?): TaskIntent {
    val id = t.id
    val from = t.phase.toStatus()
    if (status == Status.DONE) {
        return TaskIntent(Edit.SetStatus(id, Status.DONE, predictedNote(from, Status.DONE, t.statusNote))) { p ->
            p.completeTask(CompleteTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).build()).getOrThrow().revision
        }
    }
    val explicit = if (status in NOTED) note.orEmpty() else null
    return TaskIntent(Edit.SetStatus(id, status, predictedNote(from, status, t.statusNote, explicit))) { p ->
        val req = SetPhaseRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).setPhase(status.toPhase())
        if (explicit != null) req.setNote(explicit)
        p.setPhase(req.build()).getOrThrow().revision
    }
}

/**
 * A tap on [t]'s status check, as a desktop click: To do, a waiting status or Blocked → start; In
 * progress → complete; Done → reopen to the status it was completed from.
 */
internal fun cycleIntent(t: Task): TaskIntent {
    val id = t.id
    return when (val from = t.phase.toStatus()) {
        Status.DONE -> {
            val to = if (t.reopenPhase == Phase.PHASE_UNSPECIFIED) Status.TODO else t.reopenPhase.toStatus()
            TaskIntent(Edit.SetStatus(id, to, predictedNote(from, to, t.statusNote, reopen = true))) { p ->
                p.uncompleteTask(UncompleteTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).build()).getOrThrow().revision
            }
        }
        Status.DOING -> TaskIntent(Edit.SetStatus(id, Status.DONE, predictedNote(from, Status.DONE, t.statusNote))) { p ->
            p.completeTask(CompleteTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).build()).getOrThrow().revision
        }
        else -> TaskIntent(Edit.SetStatus(id, Status.DOING, predictedNote(from, Status.DOING, t.statusNote))) { p ->
            p.startTask(StartTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).build()).getOrThrow().revision
        }
    }
}

/** Task [id] set to [priority]. */
internal fun priorityIntent(id: String, priority: Priority): TaskIntent = TaskIntent(Edit.SetPriority(id, priority)) { p ->
    p.setPriority(SetPriorityRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).setPriority(priority.toProto()).build()).getOrThrow().revision
}

/** Task [id] dropped at [drop] in the view of [day] (DropTask); a drop naming no row and no parent is the end of [day]. */
internal fun dropIntent(id: String, day: LocalDate, drop: Drop): TaskIntent = TaskIntent(Edit.Move(id, drop, day)) { p ->
    val req = DropTaskRequest.newBuilder().setClientId(TODAY_CLIENT).setTaskId(id).setDay(day.toProtoDate())
    drop.above?.let { req.setAboveTaskId(it) }
    drop.below?.let { req.setBelowTaskId(it) }
    drop.parent?.let { req.setParentTaskId(it) }
    p.dropTask(req.build()).getOrThrow().revision
}

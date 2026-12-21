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
package dev.nacx.dayplan.remind

import java.time.Instant
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList

/** A [WakeUps] recording what is armed. */
class FakeWakeUps(@Volatile var exact: Boolean = true) : WakeUps {
    /** The armed wake-up, or null. */
    @Volatile var armed: Arm.At? = null

    /** Every call, in order: "arm:<at>:<exact>", "cancel". */
    val calls = CopyOnWriteArrayList<String>()

    override fun canExact(): Boolean = exact

    override fun arm(at: Instant, exact: Boolean) {
        calls += "arm:$at:$exact"
        armed = Arm.At(at, exact)
    }

    override fun cancel() {
        calls += "cancel"
        armed = null
    }
}

/** A [ReminderNotifications] keeping what shows. */
class FakeNotifications(@Volatile var on: Boolean = true) : ReminderNotifications {
    /** What shows, by task ID. */
    val shown = ConcurrentHashMap<String, ReminderNote>()

    /** Every post, in order. */
    val posted = CopyOnWriteArrayList<ReminderNote>()

    /** Every withdraw, in order. */
    val withdrawn = CopyOnWriteArrayList<String>()

    override fun enabled(): Boolean = on

    override fun post(note: ReminderNote, now: Instant) {
        posted += note
        shown[note.taskId] = note
    }

    override fun withdraw(taskId: String) {
        withdrawn += taskId
        shown.remove(taskId)
    }
}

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
package dev.nacx.dayplan.core

import kotlinx.coroutines.flow.StateFlow
import java.time.Instant

/**
 * The reminders' state the screens read (Today's notes, the notification permission prompt),
 * without depending on how reminders are delivered (docs/adr/0042-android-reminder-delivery.md).
 */
interface ReminderStatus {
    /** The core's next active reminder while the app is in the foreground and the core is ready, else null. */
    val next: StateFlow<Instant?>

    /** Notifications can show: allowed for the app, the Reminders channel not blocked, and granted (API 33+). */
    fun notificationsOn(): Boolean

    /** Reminder alarms can fire on the minute (always below API 31 and on 33+; the user's access on 31–32). */
    fun canExact(): Boolean
}

/** No reminders to follow (tests and screens without the app): no next reminder, everything allowed. */
object NoReminderStatus : ReminderStatus {
    override val next: StateFlow<Instant?> = kotlinx.coroutines.flow.MutableStateFlow(null)
    override fun notificationsOn(): Boolean = true
    override fun canExact(): Boolean = true
}

/** A quiet note Today shows about reminders on this phone. */
enum class ReminderNoteKind {
    /** Notifications are off, so reminders won't notify here. */
    NOTIFICATIONS_OFF,

    /** Exact alarms aren't allowed, so reminders may be a few minutes late. */
    MAY_BE_LATE,
}

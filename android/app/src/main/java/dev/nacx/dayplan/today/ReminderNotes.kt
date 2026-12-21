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

import dev.nacx.dayplan.core.ReminderNoteKind
import java.time.Instant

// Today's quiet notes about reminders on this phone (android-alarms option B: a card above the list).

/**
 * The note to show for the core's [next] reminder (null: none) and the phone's permissions, unless
 * the user [dismissed] it; null for none. Notifications off wins over "may be late".
 */
fun noteFor(next: Instant?, notificationsOn: Boolean, canExact: Boolean, dismissed: Set<ReminderNoteKind>): ReminderNoteKind? = when {
    next == null -> null
    !notificationsOn -> ReminderNoteKind.NOTIFICATIONS_OFF.takeIf { it !in dismissed }
    !canExact -> ReminderNoteKind.MAY_BE_LATE.takeIf { it !in dismissed }
    else -> null
}

/** The dismissals whose problem no longer holds: cleared, so the note comes back if the problem returns. */
@Suppress("UNUSED_PARAMETER") // next: a dismissal is about the phone's access, whether or not a reminder is active now
fun clearedDismissals(next: Instant?, notificationsOn: Boolean, canExact: Boolean, dismissed: Set<ReminderNoteKind>): Set<ReminderNoteKind> =
    dismissed.filterTo(mutableSetOf()) {
        when (it) {
            ReminderNoteKind.NOTIFICATIONS_OFF -> notificationsOn
            ReminderNoteKind.MAY_BE_LATE -> canExact
        }
    }

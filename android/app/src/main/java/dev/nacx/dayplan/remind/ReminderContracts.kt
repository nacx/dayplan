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
import java.time.LocalDate

// The phone's side of reminders (docs/adr/0031-reminders-across-devices.md,
// docs/adr/0042-android-reminder-delivery.md): one OS wake-up at the core's next reminder, a short
// run that posts what is due, and snoozes through the core. The rules stay in the core.

/** The one OS wake-up. Idempotent; call off the main thread. */
interface WakeUps {
    /** Exact wake-ups are allowed: always below API 31 and on 33+ (USE_EXACT_ALARM), the user's access on 31–32. */
    fun canExact(): Boolean

    /** Arms the wake-up at [at], exact or not, replacing any armed one. */
    fun arm(at: Instant, exact: Boolean)

    /** Cancels the armed wake-up, if any. */
    fun cancel()
}

/** A due reminder as the phone shows it. */
data class ReminderNote(val taskId: String, val title: String, val day: LocalDate?, val remindAt: Instant, val late: Boolean)

/** The phone's reminder notifications. Call off the main thread. */
interface ReminderNotifications {
    /** App notifications on, the Reminders channel not blocked, and POST_NOTIFICATIONS granted (API 33+). */
    fun enabled(): Boolean

    /** Posts [note], replacing the task's notification if one shows (the tag is the task ID). */
    fun post(note: ReminderNote, now: Instant)

    /** Removes the task's notification if it shows. */
    fun withdraw(taskId: String)
}

/** What the one wake-up should be. */
sealed interface Arm {
    /** No wake-up. */
    data object None : Arm

    /** A wake-up at [at], exact or not. */
    data class At(val at: Instant, val exact: Boolean) : Arm
}

/** A notification's snooze action and the choice it hands the bridge's SnoozeAt. */
enum class Snooze(val action: String, val choice: String) {
    TEN_MINUTES("snooze-10m", "10m"),
    ONE_HOUR("snooze-1h", "1h"),
    TOMORROW("snooze-tomorrow", "tomorrow"),
}

/** SetReminder's client ID for snoozes from a notification. */
const val REMINDER_CLIENT = "android-reminders"

/** How long a receiver waits for the core to open. */
const val OPEN_MS = 10_000L

/** The longest a wake-up watches (above the core's 10 s HoldMax). */
const val WAKE_MAX_MS = 15_000L

/** A hold's sync pass bound. */
const val HOLD_PASS_MS = 8_000L

/** The pause between a hold's sync passes. */
const val HOLD_PAUSE_MS = 500L

/** After settling, how long WatchReminders must be quiet before the run ends. */
const val DRAIN_QUIET_MS = 750L

/** A next reminder closer than this keeps the run watching: the core consumes a reminder on send. */
const val END_MARGIN_MS = 2_000L

/** The pass that pushes the consumption. */
const val PUSH_MS = 5_000L

/** After a run that didn't settle, the next wake-up is this far away (no loop on a stuck reminder). */
const val RETRY_MS = 120_000L

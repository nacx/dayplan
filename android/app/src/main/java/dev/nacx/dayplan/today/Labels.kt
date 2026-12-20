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

import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/** How far ahead a reminder is "soon" (the chip turns to the accent). */
const val SOON_MINUTES = 60L

/** The cadence text of [r] ("daily", "weekdays", "Mon Thu", "every 3d", "every 2w", "monthly 15"). */
@Suppress("UNUSED_PARAMETER") // contract stub
fun cadenceText(r: Recurrence): String = throw NotImplementedError("cadenceText")

/** A reminder chip's label: "15:00" on [today], "Tue 09:00" within 6 days, "Dec 8, 09:00" otherwise. */
@Suppress("UNUSED_PARAMETER") // contract stub
fun reminderLabel(at: Instant, today: LocalDate, zone: ZoneId): String = throw NotImplementedError("reminderLabel")

/** Whether a reminder at [at] is due within the hour after [now] (never when already past). */
@Suppress("UNUSED_PARAMETER") // contract stub
fun isSoon(at: Instant, now: Instant): Boolean = throw NotImplementedError("isSoon")

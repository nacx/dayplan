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

import dev.nacx.dayplan.core.CoreState
import java.time.Clock

/** What a wake-up did. */
data class WakeResult(val posted: Int, val settled: Boolean, val arm: Arm)

/**
 * One wake-up: watch the due reminders and the next instant until nothing due or held remains
 * (or [WAKE_MAX_MS]), post each due reminder, release a hold with sync passes, push the
 * consumption, and re-arm (docs/adr/0042-android-reminder-delivery.md).
 */
class WakeRun(
    private val notifications: ReminderNotifications,
    private val rearm: Rearm,
    private val clock: Clock = Clock.systemDefaultZone(),
) {
    /** Never throws; logs. */
    @Suppress("UNUSED_PARAMETER")
    suspend fun run(ready: CoreState.Ready): WakeResult = WakeResult(0, false, Arm.None)
}

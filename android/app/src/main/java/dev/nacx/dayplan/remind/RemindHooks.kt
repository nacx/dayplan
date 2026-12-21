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

import android.util.Log
import dev.nacx.dayplan.core.BackgroundHooks
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import kotlinx.coroutines.CancellationException

/**
 * The background sync job's hook: withdraws the notifications of tasks finished or deleted during
 * the pass, then re-arms the wake-up from what the pass brought (a reminder that arrives by sync is
 * armed within the job's ~15 minutes, spec AC-4).
 */
class RemindHooks(private val notifications: ReminderNotifications, private val rearm: Rearm) : BackgroundHooks {
    override suspend fun aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit) {
        withdrawDuring(ready.planner, notifications) { pass() }
        try {
            rearm(ready.planner)
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            Log.w(LogcatSink.TAG, "reminder re-arm after sync failed: ${e.javaClass.simpleName}: ${e.message}")
        }
    }
}

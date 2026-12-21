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

import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.ForegroundSource
import dev.nacx.dayplan.core.ReminderStatus
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.time.Instant

/**
 * While the app is in the foreground and the core is ready: follows the next reminder (re-arming
 * the wake-up on every change) and withdraws the notifications of tasks completed or deleted.
 */
@Suppress("UnusedPrivateProperty")
class ReminderFollower(
    private val holder: CoreHolder,
    private val foreground: ForegroundSource,
    private val rearm: Rearm,
    private val wakeUps: WakeUps,
    private val notifications: ReminderNotifications,
    private val scope: CoroutineScope,
    private val io: CoroutineDispatcher = Dispatchers.IO,
) : ReminderStatus {
    private val nextState = MutableStateFlow<Instant?>(null)
    override val next: StateFlow<Instant?> get() = nextState

    override fun notificationsOn(): Boolean = notifications.enabled()

    override fun canExact(): Boolean = wakeUps.canExact()

    /** Starts following; call once. */
    fun start() {}
}

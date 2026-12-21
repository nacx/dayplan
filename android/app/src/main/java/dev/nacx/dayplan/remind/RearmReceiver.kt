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

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Boot, app update and exact-alarm access changes: re-arms the wake-up from the core. */
class RearmReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        // The system's broadcasts, or an explicit one with no action (a test, the app itself). It
        // reads no extras and only re-arms from the core, so any sender can do no more than that.
        if (intent.action != null && intent.action !in ACTIONS) return
        onCore(context, "reminder re-arm (${intent.action})") { app, core -> app.rearm(core.planner) }
    }

    private companion object {
        val ACTIONS = setOf(
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            "android.app.action.SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED",
        )
    }
}

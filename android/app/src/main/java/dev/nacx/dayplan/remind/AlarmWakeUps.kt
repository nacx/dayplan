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

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import dev.nacx.dayplan.core.LogcatSink
import java.time.Instant

/**
 * [WakeUps] on AlarmManager: one PendingIntent to [WakeReceiver] (request code 0), so arming
 * replaces the armed wake-up. Exact wake-ups use setExactAndAllowWhileIdle (they fire in Doze);
 * inexact ones setAndAllowWhileIdle. Never setAlarmClock: that shows as the user's next alarm.
 */
class AlarmWakeUps(private val context: Context) : WakeUps {
    private val alarms: AlarmManager get() = context.getSystemService(AlarmManager::class.java)

    /** API 31+ asks AlarmManager: USE_EXACT_ALARM grants it on 33+, the user's access decides on 31–32. */
    override fun canExact(): Boolean = Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarms.canScheduleExactAlarms()

    override fun arm(at: Instant, exact: Boolean) {
        val pi = wake()
        val ms = at.toEpochMilli()
        if (exact) {
            try {
                alarms.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, ms, pi)
                return
            } catch (e: SecurityException) {
                // Access revoked between the check and the call (Android 12): inexact instead.
                Log.w(LogcatSink.TAG, "exact reminder wake-up refused, arming inexact: ${e.message}")
            }
        }
        alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, ms, pi)
    }

    override fun cancel() = alarms.cancel(wake())

    private fun wake(): PendingIntent = PendingIntent.getBroadcast(
        context,
        0,
        Intent(context, WakeReceiver::class.java),
        PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
    )
}

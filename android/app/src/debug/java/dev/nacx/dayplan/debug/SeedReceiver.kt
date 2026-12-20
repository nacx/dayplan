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

package dev.nacx.dayplan.debug

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeout

/**
 * Debug builds only: fills an empty database with a sample day (see [Seed]), so the Today screen
 * can be checked by hand before the phone syncs. `adb shell am broadcast -n
 * dev.nacx.dayplan.debug/dev.nacx.dayplan.debug.SeedReceiver` (android/README.md).
 */
class SeedReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val pending = goAsync()
        val core = (context.applicationContext as DayplanApp).core
        CoroutineScope(Dispatchers.IO).launch {
            try {
                when (val state = withTimeout(TIMEOUT_MS) { core.state.first { it !is CoreState.Starting } }) {
                    is CoreState.Ready -> Seed(state.planner).run()
                    is CoreState.Failed -> Log.w(LogcatSink.TAG, "seed failed: the core didn't open: ${state.reason}")
                    else -> Unit
                }
            } catch (e: Exception) {
                Log.w(LogcatSink.TAG, "seed failed: ${e.message ?: e.javaClass.simpleName}")
            } finally {
                pending.finish()
            }
        }
    }

    private companion object {
        /** A broadcast receiver has about 10 s; the seed takes well under a second. */
        const val TIMEOUT_MS = 8_000L
    }
}

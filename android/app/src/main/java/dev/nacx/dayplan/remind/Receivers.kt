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
import android.util.Log
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.LogcatSink
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Runs [block] on the process's open core, off the main thread, keeping the broadcast alive
 * (goAsync) until it ends. A core that doesn't open within [OPEN_MS] runs nothing: the next run of
 * the app re-arms (spec: a core that fails consumes and shows nothing).
 */
internal fun BroadcastReceiver.onCore(context: Context, label: String, block: suspend (DayplanApp, CoreState.Ready) -> Unit) {
    val app = context.applicationContext as DayplanApp
    val result = goAsync()
    app.scope.launch {
        try {
            app.core.ensureOpen()
            val core = withTimeoutOrNull(OPEN_MS) { app.core.state.first { it !is CoreState.Starting } }
            if (core is CoreState.Ready) {
                block(app, core)
            } else {
                Log.w(LogcatSink.TAG, "$label: core not ready (${(core as? CoreState.Failed)?.reason ?: "timed out"})")
            }
        } finally {
            result.finish()
        }
    }
}

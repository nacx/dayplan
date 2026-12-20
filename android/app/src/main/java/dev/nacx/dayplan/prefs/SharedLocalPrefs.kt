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

package dev.nacx.dayplan.prefs

import android.content.Context
import android.content.SharedPreferences
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.withContext

/**
 * [LocalPrefs] in the app's SharedPreferences (excluded from backup with the rest of the app's
 * data), which stay the one source of truth: the flows follow every change, wherever it's made.
 * Loading the file runs on [io]: it is disk I/O, which debug StrictMode forbids on the main thread.
 */
class SharedLocalPrefs(private val context: Context, private val io: CoroutineDispatcher = Dispatchers.IO) : LocalPrefs {
    private suspend fun prefs(): SharedPreferences =
        withContext(io) { context.getSharedPreferences(FILE, Context.MODE_PRIVATE).also { it.all } }

    override val showCompleted: Flow<Boolean> = callbackFlow {
        val prefs = prefs()
        // A null key: the file was cleared.
        val listener = SharedPreferences.OnSharedPreferenceChangeListener { p, key ->
            if (key == null || key == SHOW_COMPLETED) trySend(p.getBoolean(SHOW_COMPLETED, false))
        }
        prefs.registerOnSharedPreferenceChangeListener(listener)
        send(prefs.getBoolean(SHOW_COMPLETED, false))
        awaitClose { prefs.unregisterOnSharedPreferenceChangeListener(listener) }
    }.distinctUntilChanged()

    override suspend fun setShowCompleted(value: Boolean) {
        val prefs = prefs()
        withContext(io) { prefs.edit().putBoolean(SHOW_COMPLETED, value).apply() }
    }

    private companion object {
        const val FILE = "dayplan"
        const val SHOW_COMPLETED = "showCompleted"
    }
}

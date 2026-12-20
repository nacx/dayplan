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
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.withContext

/**
 * [LocalPrefs] in the app's SharedPreferences (excluded from backup with the rest of the app's
 * data). Reads and writes run on [io]: loading the file is disk I/O, which debug StrictMode
 * forbids on the main thread.
 */
class SharedLocalPrefs(private val context: Context, private val io: CoroutineDispatcher = Dispatchers.IO) : LocalPrefs {
    private val prefs: SharedPreferences by lazy { context.getSharedPreferences(FILE, Context.MODE_PRIVATE) }
    private val shown = MutableStateFlow<Boolean?>(null)

    override val showCompleted: Flow<Boolean> = flow {
        if (shown.value == null) {
            val stored = withContext(io) { prefs.getBoolean(SHOW_COMPLETED, false) }
            shown.compareAndSet(null, stored)
        }
        emitAll(shown.filterNotNull())
    }

    override suspend fun setShowCompleted(value: Boolean) {
        shown.value = value
        withContext(io) { prefs.edit().putBoolean(SHOW_COMPLETED, value).apply() }
    }

    private companion object {
        const val FILE = "dayplan"
        const val SHOW_COMPLETED = "showCompleted"
    }
}

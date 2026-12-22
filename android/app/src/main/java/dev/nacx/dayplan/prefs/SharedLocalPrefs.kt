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
import dev.nacx.dayplan.core.ReminderNoteKind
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

    override val view: Flow<ViewMode> = watch(VIEW) { p ->
        ViewMode.entries.firstOrNull { it.name == p.getString(VIEW, null) } ?: ViewMode.DAY
    }

    override val showCompleted: Flow<Boolean> = watch(SHOW_COMPLETED) { it.getBoolean(SHOW_COMPLETED, false) }

    override val notificationsAsked: Flow<Boolean> = watch(NOTIFICATIONS_ASKED) { it.getBoolean(NOTIFICATIONS_ASKED, false) }

    override val dismissedNotes: Flow<Set<ReminderNoteKind>> = watch(DISMISSED_NOTES) { p ->
        p.getStringSet(DISMISSED_NOTES, emptySet()).orEmpty().mapNotNull { n -> ReminderNoteKind.entries.firstOrNull { it.name == n } }.toSet()
    }

    /** [key]'s value, read by [read], now and after every change (a null key: the file was cleared). */
    private fun <T> watch(key: String, read: (SharedPreferences) -> T): Flow<T> = callbackFlow {
        val prefs = prefs()
        val listener = SharedPreferences.OnSharedPreferenceChangeListener { p, k ->
            if (k == null || k == key) trySend(read(p))
        }
        prefs.registerOnSharedPreferenceChangeListener(listener)
        send(read(prefs))
        awaitClose { prefs.unregisterOnSharedPreferenceChangeListener(listener) }
    }.distinctUntilChanged()

    override suspend fun setView(mode: ViewMode) {
        val prefs = prefs()
        withContext(io) { prefs.edit().putString(VIEW, mode.name).apply() }
    }

    override suspend fun setShowCompleted(value: Boolean) {
        val prefs = prefs()
        withContext(io) { prefs.edit().putBoolean(SHOW_COMPLETED, value).apply() }
    }

    override suspend fun setNotificationsAsked() {
        val prefs = prefs()
        withContext(io) { prefs.edit().putBoolean(NOTIFICATIONS_ASKED, true).apply() }
    }

    override suspend fun setNoteDismissed(kind: ReminderNoteKind, dismissed: Boolean) {
        val prefs = prefs()
        withContext(io) {
            val now = prefs.getStringSet(DISMISSED_NOTES, emptySet()).orEmpty().toMutableSet()
            if (dismissed) now += kind.name else now -= kind.name
            prefs.edit().putStringSet(DISMISSED_NOTES, now).apply()
        }
    }

    private companion object {
        const val FILE = "dayplan"
        const val SHOW_COMPLETED = "showCompleted"
        const val VIEW = "view"
        const val NOTIFICATIONS_ASKED = "notificationsAsked"
        const val DISMISSED_NOTES = "dismissedNotes"
    }
}

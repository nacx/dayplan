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

import dev.nacx.dayplan.core.ReminderNoteKind
import kotlinx.coroutines.flow.Flow

/** The Today screen's view: one day's list, or the week agenda (android-calendar). */
enum class ViewMode { DAY, WEEK }

/** The phone's local display preferences (not synced, not backed up). */
interface LocalPrefs {
    /** The last view used, Day or Week; emits the stored value first (default [ViewMode.DAY]). */
    val view: Flow<ViewMode>

    /** Stores the view used. */
    suspend fun setView(mode: ViewMode)

    /** Whether completed tasks are shown; emits the stored value first (default false). */
    val showCompleted: Flow<Boolean>

    /** Stores whether completed tasks are shown. */
    suspend fun setShowCompleted(value: Boolean)

    /** Whether the app has asked for the notification permission (it asks at most once); default false. */
    val notificationsAsked: Flow<Boolean>

    /** Records that the notification permission was asked. */
    suspend fun setNotificationsAsked()

    /** The reminder notes the user dismissed (each comes back once its problem clears and returns). */
    val dismissedNotes: Flow<Set<ReminderNoteKind>>

    /** Stores whether the note [kind] is dismissed. */
    suspend fun setNoteDismissed(kind: ReminderNoteKind, dismissed: Boolean)
}

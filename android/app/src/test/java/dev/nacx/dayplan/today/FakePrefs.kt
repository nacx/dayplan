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

package dev.nacx.dayplan.today

import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.prefs.LocalPrefs
import dev.nacx.dayplan.prefs.ViewMode
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow

/** [LocalPrefs] in memory. */
class FakePrefs(showCompleted: Boolean = false, view: ViewMode = ViewMode.DAY) : LocalPrefs {
    val storedView = MutableStateFlow(view)
    override val view: Flow<ViewMode> get() = storedView
    override suspend fun setView(mode: ViewMode) {
        storedView.value = mode
    }

    val stored = MutableStateFlow(showCompleted)

    override val showCompleted: Flow<Boolean> get() = stored

    override suspend fun setShowCompleted(value: Boolean) {
        stored.value = value
    }

    val asked = MutableStateFlow(false)
    override val notificationsAsked: Flow<Boolean> get() = asked
    override suspend fun setNotificationsAsked() {
        asked.value = true
    }

    val dismissed = MutableStateFlow<Set<ReminderNoteKind>>(emptySet())
    override val dismissedNotes: Flow<Set<ReminderNoteKind>> get() = dismissed
    override suspend fun setNoteDismissed(kind: ReminderNoteKind, dismissed: Boolean) {
        this.dismissed.value = if (dismissed) this.dismissed.value + kind else this.dismissed.value - kind
    }
}

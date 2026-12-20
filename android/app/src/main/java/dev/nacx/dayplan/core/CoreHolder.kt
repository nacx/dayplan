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


package dev.nacx.dayplan.core

import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.StateFlow
import java.io.File

/**
 * Holds the process's one core. [ensureOpen] is idempotent: it opens the core on [io] the first
 * time, and again only after a failure (a cached process doesn't re-run Application.onCreate, so
 * the activity calls it too). [open] is the only place that touches the gomobile AAR.
 */
class CoreHolder(
    private val dbDir: () -> File,
    private val deviceName: String,
    private val scope: CoroutineScope,
    private val io: CoroutineDispatcher = Dispatchers.IO,
    private val open: (dbPath: String, deviceName: String) -> Opened = ::openGo,
) {
    /** The core's state; starts as [CoreState.Starting]. */
    val state: StateFlow<CoreState> get() = TODO()

    /** How many times the core was really opened in this process. */
    val opens: Int get() = TODO()

    /** Opens the core unless it is open or opening. */
    fun ensureOpen() {
        TODO()
    }

    companion object {
        /** The database's file name inside the holder's directory. */
        const val DB_NAME = "dayplan.db"
    }
}

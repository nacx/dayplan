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

/** The open core's lifecycle beyond its transport: the sync loop and close (docs/adr/0038). */
interface CoreHandle {
    /** Starts the sync loop; idle while unpaired. */
    fun startSync()

    /** Stops the sync loop. */
    fun stopSync()

    /** Runs one sync pass now; throws with the bridge's error message on failure. */
    fun syncOnce()

    /**
     * Runs or joins one sync pass, bounded by [timeoutMs] (the bridge's SyncNow); throws with the
     * bridge's fixed message (not paired, not authorized, timed out, closed) or the pass's error.
     */
    fun syncNow(timeoutMs: Long)

    /** The pairing link in [text] for display (Go's parser), or null when it isn't one. */
    fun parseLink(text: String): LinkInfo?

    /**
     * The instant, in Unix ms, a reminder's snooze [choice] ("10m", "1h", "tomorrow") sets from
     * [nowMs] in [zone] (an IANA name): Go's rule (the bridge's SnoozeAt). Throws on an unknown choice.
     */
    fun snoozeAt(choice: String, nowMs: Long, zone: String): Long

    /**
     * The quick reminder choices at [nowMs] in [zone] (an IANA name): Go's rule (the bridge's
     * ReminderPresets), since the instant is stored and synced (docs/adr/0045).
     */
    fun reminderPresets(nowMs: Long, zone: String): ReminderPresets

    /**
     * [md] with the task-list checkbox on its 0-based source [line] flipped: Go's rule (the bridge's
     * ToggleTaskLine), since the notes are stored and synced; [md] unchanged when that line isn't a
     * task-list item.
     */
    fun toggleTaskLine(md: String, line: Int): String

    /** Closes the core: ends every stream and closes the database. */
    fun close()
}

/** The quick reminder choices' instants in Unix ms, in the order offered; null when not offered. */
data class ReminderPresets(val hour: Long?, val laterToday: Long?, val tomorrow: Long?, val nextWeek: Long?)

/** What opening the core yields: its transport and its handle. */
class Opened(val transport: Transport, val handle: CoreHandle)

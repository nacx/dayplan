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
package dev.nacx.dayplan.sync

import com.connectrpc.Code
import com.google.protobuf.Timestamp
import dev.nacx.dayplan.proto.dayplan.v1.SyncRole
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

// The sync status and pairing wording, ported from the desktop's ui/src/lib/sync.ts and time.ts
// with the phone's variants (presentation only: the status rules, attention included, come from
// the core's SyncStatus).

/** The status tone: the glyph's tint and the status dot. */
enum class SyncTone { OK, WARN, ERROR, OFF }

/** One status line: [line] with its secondary [meta], [tone], and whether it needs attention. */
data class StatusLine(val line: String, val meta: String?, val tone: SyncTone, val attention: Boolean)

private val SHORT_DAY = DateTimeFormatter.ofPattern("MMM d", Locale.ENGLISH)

private fun Timestamp.instant(): Instant = Instant.ofEpochSecond(seconds, nanos.toLong())

/** A count of pending local changes, or null when there are none. */
private fun waiting(n: Int): String? = when {
    n <= 0 -> null
    n == 1 -> "1 change waiting"
    else -> "$n changes waiting"
}

/** The status line for [s] at [now] (dates in [zone]). */
fun statusLine(s: SyncStatus?, now: Instant, zone: ZoneId): StatusLine {
    if (s == null || s.role == SyncRole.SYNC_ROLE_OFF || s.role == SyncRole.SYNC_ROLE_UNSPECIFIED ||
        s.state == SyncState.SYNC_STATE_UNPAIRED
    ) {
        return StatusLine(SET_UP_SYNC, "Keep this phone's tasks in step with your Mac.", SyncTone.OFF, false)
    }
    if (s.state == SyncState.SYNC_STATE_UNAUTHORIZED) {
        return StatusLine("This device was removed from sync", "Pair again with a new code from your Mac.", SyncTone.ERROR, true)
    }
    val last = if (s.hasLastSuccessAt()) s.lastSuccessAt.instant() else null
    if (s.state == SyncState.SYNC_STATE_OFFLINE) {
        if (s.attention) {
            val since = last ?: if (s.hasPairedAt()) s.pairedAt.instant() else null
            return StatusLine(
                since?.let { "Not synced since ${SHORT_DAY.format(it.atZone(zone))}" } ?: "Not synced yet",
                s.lastError.takeIf { it.isNotEmpty() }?.let { "$it." },
                SyncTone.ERROR,
                true,
            )
        }
        return StatusLine(
            last?.let { "Offline · last synced ${relativeTime(it, now)}" } ?: "Offline",
            "Changes are kept and sync when the hub is back.",
            SyncTone.WARN,
            false,
        )
    }
    if (last == null) return StatusLine("Waiting for first sync", waiting(s.pendingChanges), SyncTone.WARN, false)
    return StatusLine("Synced ${relativeTime(last, now)}", waiting(s.pendingChanges), SyncTone.OK, false)
}

/**
 * How long ago [then] was: "just now" under a minute, "5 min ago", "3 h ago", then "2 days ago". A
 * time in the future (clock skew) reads "just now".
 */
fun relativeTime(then: Instant, now: Instant): String {
    val minutes = Math.floorDiv(now.toEpochMilli() - then.toEpochMilli(), 60_000L)
    if (minutes < 1) return "just now"
    if (minutes < 60) return "$minutes min ago"
    val hours = minutes / 60
    if (hours < 24) return "$hours h ago"
    val days = hours / 24
    return if (days == 1L) "1 day ago" else "$days days ago"
}

/** What TalkBack reads for the sync entry: "Sync: <line>", plus "needs attention" when marked. */
fun entryDescription(s: StatusLine): String = "Sync: ${s.line}" + if (s.attention) ", needs attention" else ""

/**
 * The in-place message of a failed pairing: [code] is JoinWorker's Connect code, null for text
 * that isn't a pairing link at all; [lanDenied] adds the local network hint to an unreachable hub.
 */
fun joinError(code: Code?, lanDenied: Boolean): String = when (code) {
    null, Code.INVALID_ARGUMENT -> NOT_A_LINK
    Code.PERMISSION_DENIED -> "This code expired or was already used. Ask for a new one on your Mac."
    Code.UNAVAILABLE ->
        "Couldn't reach the hub. Make sure this phone is on the same network as your Mac, then try again." +
            if (lanDenied) " Local network access is off for dayplan." else ""
    Code.FAILED_PRECONDITION -> ALREADY_PAIRED
    else -> "Couldn't pair this phone. Try again."
}

/** The unpaired entry's label. */
const val SET_UP_SYNC = "Set up sync"

/** The message for pasted text that isn't a pairing link. */
const val NOT_A_LINK = "This isn't a dayplan pairing link. Copy it from Sync › Pair a device on your Mac."

/** The message for a QR code that isn't a dayplan pairing code. */
const val QR_NOT_DAYPLAN = "This QR code isn't a dayplan pairing code."

/** The message for a link opened or pasted while paired. */
const val ALREADY_PAIRED = "This phone is already paired. Unpair it first to pair with another hub."

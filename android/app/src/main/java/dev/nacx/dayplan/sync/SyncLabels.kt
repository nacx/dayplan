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
import dev.nacx.dayplan.proto.dayplan.v1.SyncStatus
import java.time.Instant
import java.time.ZoneId

// The sync status and pairing wording, ported from the desktop's ui/src/lib/sync.ts and time.ts
// with the phone's variants (presentation only: the status rules come from the core).

/** The status tone: the glyph's tint and the status dot. */
enum class SyncTone { OK, WARN, ERROR, OFF }

/** One status line: [line] with its secondary [meta], [tone], and whether it needs attention. */
data class StatusLine(val line: String, val meta: String?, val tone: SyncTone, val attention: Boolean)

/** The status line for [s] at [now] (dates in [zone]). */
fun statusLine(s: SyncStatus?, now: Instant, zone: ZoneId): StatusLine = StatusLine("", null, SyncTone.OFF, false)

/** "just now", "N min ago", "N h ago", "1 day ago", "N days ago". */
fun relativeTime(then: Instant, now: Instant): String = ""

/** The in-place message of a failed JoinWorker; [lanDenied] adds the local network hint. */
fun joinError(code: Code?, lanDenied: Boolean): String = ""

/** The message for a QR code that isn't a dayplan pairing link. */
const val QR_NOT_DAYPLAN = "This QR code isn't a dayplan pairing code."

/** The message for a link opened or pasted while paired. */
const val ALREADY_PAIRED = "This phone is already paired. Unpair it first to pair with another hub."

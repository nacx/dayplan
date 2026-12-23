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

import dev.nacx.dayplan.bridge.Bridge
import dev.nacx.dayplan.bridge.Core
import dev.nacx.dayplan.bridge.NsdDiscoverer

/** The [CoreHandle] over the gomobile-bound Go core. */
class GoCore(private val core: Core) : CoreHandle {
    override fun startSync() = core.startSync()
    override fun stopSync() = core.stopSync()
    override fun syncOnce() = core.syncOnce()
    override fun syncNow(timeoutMs: Long) = core.syncNow(timeoutMs)
    override fun parseLink(text: String): LinkInfo? = try {
        val info = Bridge.parseLink(text)
        LinkInfo(
            if (info.kind == "setup") LinkKind.SETUP else LinkKind.PAIR,
            info.addresses.lines().filter { it.isNotBlank() },
        )
    } catch (e: Exception) {
        null
    }
    override fun snoozeAt(choice: String, nowMs: Long, zone: String): Long = Bridge.snoozeAt(choice, nowMs, zone)
    override fun reminderPresets(nowMs: Long, zone: String): ReminderPresets =
        Bridge.reminderPresets(nowMs, zone).let { p ->
            ReminderPresets(p.hour.orNull(), p.later.orNull(), p.tomorrow.orNull(), p.week.orNull())
        }
    override fun toggleTaskLine(md: String, line: Int): String = Bridge.toggleTaskLine(md, line.toLong())
    override fun close() = core.close()
}

/** Opens the Go core at [dbPath]; [discovery] finds the worker over NSD (null: none). */
fun openGo(dbPath: String, deviceName: String, zone: String, discovery: Discovery? = null): Opened {
    val nsd = discovery?.let { d -> NsdDiscoverer { fingerprint, timeoutMs -> d.discover(fingerprint, timeoutMs) } }
    val core = Bridge.open(dbPath, deviceName, zone, LogcatSink(), nsd)
    return Opened(GoTransport(core), GoCore(core))
}

/** The bridge's message for an unpaired device (SyncNow, SyncOnce). */
val NOT_PAIRED_MESSAGE: String get() = Bridge.ErrNotPairedMessage

/** The bridge's message for a device the worker no longer knows (SyncNow, SyncOnce). */
val UNAUTHORIZED_MESSAGE: String get() = Bridge.ErrUnauthorizedMessage

/** The service type the hub advertises (the bridge's NsdServiceType). */
val NSD_SERVICE_TYPE: String get() = Bridge.NsdServiceType

/** The TXT key of the hub's certificate fingerprint (the bridge's NsdTXTFingerprint). */
val NSD_TXT_FINGERPRINT: String get() = Bridge.NsdTXTFingerprint

/** The bridge's 0 for "not offered" as null. */
private fun Long.orNull(): Long? = takeIf { it != 0L }

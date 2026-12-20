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
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Instant
import java.time.LocalDateTime
import java.time.ZoneId

// The cases of ui/src/lib/sync.test.ts and time.test.ts, with the phone's variants (AC-23, AC-24).
class SyncLabelsTest {
    private val zone = ZoneId.of("Europe/Madrid")
    private val now = LocalDateTime.of(2026, 12, 20, 13, 50).atZone(zone).toInstant()

    private fun ts(i: Instant) = Timestamp.newBuilder().setSeconds(i.epochSecond).setNanos(i.nano).build()

    private fun status(state: SyncState, b: SyncStatus.Builder.() -> Unit = {}) =
        SyncStatus.newBuilder().setRole(SyncRole.SYNC_ROLE_JOINED).setState(state).apply(b).build()

    private fun ago(minutes: Long) = now.minusSeconds(minutes * 60)

    @Test
    fun relativeTime() {
        val cases = listOf(
            0L to "just now", -5L to "just now", 1L to "1 min ago", 59L to "59 min ago", 60L to "1 h ago",
            23 * 60L + 59 to "23 h ago", 24 * 60L to "1 day ago", 47 * 60L to "1 day ago", 48 * 60L to "2 days ago",
        )
        for ((m, want) in cases) assertEquals("$m min", want, relativeTime(ago(m), now))
    }

    @Test
    fun statusLines() {
        val off = StatusLine("Set up sync", "Keep this phone's tasks in step with your Mac.", SyncTone.OFF, false)
        val cases = listOf(
            null to off,
            status(SyncState.SYNC_STATE_UNPAIRED) { role = SyncRole.SYNC_ROLE_OFF } to off,
            status(SyncState.SYNC_STATE_SYNCING) { lastSuccessAt = ts(ago(5)) } to
                StatusLine("Synced 5 min ago", null, SyncTone.OK, false),
            status(SyncState.SYNC_STATE_SYNCING) { lastSuccessAt = ts(ago(0)); pendingChanges = 1 } to
                StatusLine("Synced just now", "1 change waiting", SyncTone.OK, false),
            status(SyncState.SYNC_STATE_SYNCING) { lastSuccessAt = ts(ago(5)); pendingChanges = 3 } to
                StatusLine("Synced 5 min ago", "3 changes waiting", SyncTone.OK, false),
            status(SyncState.SYNC_STATE_SYNCING) to StatusLine("Waiting for first sync", null, SyncTone.WARN, false),
            status(SyncState.SYNC_STATE_OFFLINE) { lastSuccessAt = ts(ago(120)); lastError = "Couldn't reach the hub" } to
                StatusLine("Offline · last synced 2 h ago", "Changes are kept and sync when the hub is back.", SyncTone.WARN, false),
            status(SyncState.SYNC_STATE_OFFLINE) to
                StatusLine("Offline", "Changes are kept and sync when the hub is back.", SyncTone.WARN, false),
            status(SyncState.SYNC_STATE_OFFLINE) {
                lastSuccessAt = ts(LocalDateTime.of(2026, 12, 18, 9, 0).atZone(zone).toInstant())
                lastError = "Couldn't reach the hub"
                attention = true
            } to StatusLine("Not synced since Dec 18", "Couldn't reach the hub.", SyncTone.ERROR, true),
            status(SyncState.SYNC_STATE_OFFLINE) {
                pairedAt = ts(LocalDateTime.of(2026, 12, 1, 9, 0).atZone(zone).toInstant())
                attention = true
            } to StatusLine("Not synced since Dec 1", null, SyncTone.ERROR, true),
            status(SyncState.SYNC_STATE_OFFLINE) { attention = true } to StatusLine("Not synced yet", null, SyncTone.ERROR, true),
            status(SyncState.SYNC_STATE_UNAUTHORIZED) { attention = true } to
                StatusLine("This device was removed from sync", "Pair again with a new code from your Mac.", SyncTone.ERROR, true),
        )
        for ((s, want) in cases) assertEquals(s.toString(), want, statusLine(s, now, zone))
    }

    @Test
    fun entryDescription() {
        assertEquals("Sync: Synced 5 min ago", entryDescription(StatusLine("Synced 5 min ago", null, SyncTone.OK, false)))
        assertEquals(
            "Sync: Not synced since Dec 18, needs attention",
            entryDescription(StatusLine("Not synced since Dec 18", "x", SyncTone.ERROR, true)),
        )
    }

    @Test
    fun joinErrors() {
        assertEquals(NOT_A_LINK, joinError(null, false))
        assertEquals(NOT_A_LINK, joinError(Code.INVALID_ARGUMENT, false))
        assertEquals("This code expired or was already used. Ask for a new one on your Mac.", joinError(Code.PERMISSION_DENIED, false))
        val unreachable = "Couldn't reach the hub. Make sure this phone is on the same network as your Mac, then try again."
        assertEquals(unreachable, joinError(Code.UNAVAILABLE, false))
        assertEquals("$unreachable Local network access is off for dayplan.", joinError(Code.UNAVAILABLE, true))
        assertEquals(ALREADY_PAIRED, joinError(Code.FAILED_PRECONDITION, false))
        assertEquals("Couldn't pair this phone. Try again.", joinError(Code.INTERNAL_ERROR, false))
    }
}

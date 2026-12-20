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

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import dev.nacx.dayplan.today.Glyphs
import dev.nacx.dayplan.ui.theme.extras

/** The test tags of the sync entry and page. */
object SyncTags {
    const val ENTRY = "sync-entry"
    const val MARK = "sync-mark"
    const val PAGE = "sync-page"
    const val STATUS = "sync-status"
    const val META = "sync-meta"
    const val SCAN = "sync-scan"
    const val PASTE = "sync-paste"
    const val NOW = "sync-now"
    const val UNPAIR = "sync-unpair"
    const val CONFIRM = "sync-unpair-confirm"
    const val CANCEL = "sync-unpair-cancel"
    const val PAIR_AGAIN = "sync-pair-again"
    const val LAN_HINT = "sync-lan-hint"
    const val ALLOW = "sync-allow"
}

/** The glyph's tint for [tone]: green synced, yellow waiting or offline, red attention, faint off. */
@Composable
fun toneColor(tone: SyncTone): Color = when (tone) {
    SyncTone.OK -> MaterialTheme.extras.syncOk
    SyncTone.WARN -> MaterialTheme.extras.priorityMedium
    SyncTone.ERROR -> MaterialTheme.colorScheme.error
    SyncTone.OFF -> MaterialTheme.extras.faint
}

/**
 * The header's sync entry (design option A): the Mac's sync glyph in a 48 dp button, tinted by the
 * status tone, with the red attention dot when sync needs attention. TalkBack reads the status.
 */
@Composable
fun SyncEntry(status: StatusLine, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val description = entryDescription(status)
    Box(
        modifier = modifier
            .size(48.dp)
            .clip(CircleShape)
            .clickable(role = Role.Button, onClick = onClick)
            .semantics { contentDescription = description }
            .testTag(SyncTags.ENTRY),
        contentAlignment = Alignment.Center,
    ) {
        Icon(Glyphs.Sync, contentDescription = null, tint = toneColor(status.tone), modifier = Modifier.size(20.dp))
        if (status.attention) {
            Box(
                Modifier
                    .align(Alignment.Center)
                    .offset(x = 9.dp, y = (-9).dp)
                    .size(8.dp)
                    .border(2.dp, MaterialTheme.colorScheme.background, CircleShape)
                    .background(MaterialTheme.colorScheme.error, CircleShape)
                    .testTag(SyncTags.MARK),
            )
        }
    }
}

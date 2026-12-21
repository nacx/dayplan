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

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.ui.theme.extras

/**
 * A reminder note (option B): a small card above the list, in the list card's surface, with an
 * icon, a title, one line of why, and two buttons: Dismiss and the fix ([onAction]: Settings or
 * Allow). The texts are one TalkBack item; the buttons are their own controls.
 */
@Composable
fun ReminderNoteCard(kind: ReminderNoteKind, onAction: () -> Unit, onDismiss: () -> Unit, modifier: Modifier = Modifier) {
    val colors = MaterialTheme.colorScheme
    val (icon, title, text, action) = when (kind) {
        ReminderNoteKind.NOTIFICATIONS_OFF -> listOf(Glyphs.BellOff, R.string.note_off_title, R.string.note_off_text, R.string.note_off_action)
        ReminderNoteKind.MAY_BE_LATE -> listOf(Glyphs.Clock, R.string.note_late_title, R.string.note_late_text, R.string.note_late_action)
    }
    Column(
        modifier = modifier
            .testTag(TodayTags.REMINDER_NOTE)
            .padding(start = 12.dp, end = 12.dp, bottom = 12.dp)
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(colors.surface)
            .padding(start = 14.dp, top = 12.dp, end = 8.dp, bottom = 4.dp),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.semantics(mergeDescendants = true) {}) {
            Icon(
                icon as androidx.compose.ui.graphics.vector.ImageVector,
                contentDescription = null,
                tint = MaterialTheme.extras.priorityMedium,
                modifier = Modifier.padding(top = 2.dp).size(18.dp),
            )
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(stringResource(title as Int), style = MaterialTheme.typography.bodyLarge)
                Text(stringResource(text as Int), style = MaterialTheme.typography.bodyMedium, color = colors.onSurfaceVariant)
            }
        }
        Row(horizontalArrangement = Arrangement.End, modifier = Modifier.fillMaxWidth()) {
            TextButton(onClick = onDismiss, modifier = Modifier.testTag(TodayTags.NOTE_DISMISS)) {
                Text(stringResource(R.string.dismiss), color = colors.onSurfaceVariant)
            }
            TextButton(onClick = onAction, modifier = Modifier.testTag(TodayTags.NOTE_ACTION)) {
                Text(stringResource(action as Int), color = colors.primary)
            }
        }
    }
}

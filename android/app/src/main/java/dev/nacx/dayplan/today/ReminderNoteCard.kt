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

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import dev.nacx.dayplan.core.ReminderNoteKind

/**
 * A reminder note (option B): an icon, a title, one line of why, and two buttons: Dismiss and the
 * fix ([onAction]: Settings or Allow). One TalkBack item for the text, the buttons on their own.
 */
@Suppress("UNUSED_PARAMETER")
@Composable
fun ReminderNoteCard(kind: ReminderNoteKind, onAction: () -> Unit, onDismiss: () -> Unit, modifier: Modifier = Modifier) {}

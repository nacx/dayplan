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

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras

/** Most characters a title takes (the core's limit). */
const val MAX_TITLE = 1000

/** The characters the core treats as line breaks (domain.LineBreaks): titles and status notes refuse them. */
private const val LINE_BREAKS = "\r\n\u000B\u000C\u0085\u2028\u2029"

/**
 * A title as typed into any title field (the entry bar, the detail's title, a subtask's rename,
 * "Add subtask"): on one line and capped at [MAX_TITLE] code points, the core's limit.
 */
fun titleInput(text: String): String = singleLine(text).takeCodePoints(MAX_TITLE)

/** [text] on one line: every line break the core refuses becomes a space. */
fun singleLine(text: String): String =
    if (text.none { it in LINE_BREAKS }) text else text.map { if (it in LINE_BREAKS) ' ' else it }.joinToString("")

/**
 * The "New task" bar docked at the bottom of Today (design option A): a faint plus, the field
 * ([value], capped at [MAX_TITLE]) and a send arrow while it has text. The keyboard's Done, or the
 * arrow, calls [onSubmit]; the field keeps the focus. With [onSearch], a magnifier at its start opens
 * task search (mobile-search).
 */
@Composable
fun EntryBar(value: String, onValueChange: (String) -> Unit, onSubmit: () -> Unit, modifier: Modifier = Modifier, onSearch: (() -> Unit)? = null) {
    val label = stringResource(R.string.new_task)
    Column(modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surface)) {
        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
        Row(
            modifier = Modifier.defaultMinSize(minHeight = 56.dp).padding(start = if (onSearch == null) 18.dp else 4.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            // Task search opens from here (mobile-search option B): where the thumb already is.
            if (onSearch != null) {
                IconButton(onClick = onSearch, modifier = Modifier.testTag(SearchTags.OPEN)) {
                    Icon(Glyphs.Search, stringResource(R.string.search_open), tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                }
            }
            Icon(Glyphs.Plus, null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(12.dp))
            BasicTextField(
                value = value,
                // A paste longer than the core's limit keeps its first MAX_TITLE characters (spec).
                onValueChange = { onValueChange(titleInput(it)) },
                singleLine = true,
                textStyle = TextStyle(fontSize = 16.sp, color = MaterialTheme.colorScheme.onSurface),
                cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                // Done adds and keeps the keyboard up for the next task (no focus change).
                keyboardActions = KeyboardActions(onDone = { onSubmit() }),
                decorationBox = { inner ->
                    Box(contentAlignment = Alignment.CenterStart) {
                        if (value.isEmpty()) Text(label, fontSize = 16.sp, color = MaterialTheme.extras.faint)
                        inner()
                    }
                },
                modifier = Modifier
                    .weight(1f)
                    .padding(vertical = 12.dp)
                    .testTag(TodayTags.ENTRY)
                    .semantics { contentDescription = label },
            )
            AnimatedVisibility(visible = value.isNotBlank(), enter = fadeIn() + scaleIn(), exit = fadeOut() + scaleOut()) {
                IconButton(onClick = onSubmit, modifier = Modifier.testTag(TodayTags.SEND)) {
                    Icon(Glyphs.Send, stringResource(R.string.add_task), tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(18.dp))
                }
            }
        }
    }
}

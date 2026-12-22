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
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras

/** The statuses in the sheet's order (the desktop picker's). */
private val ORDER = listOf(Status.TODO, Status.DOING, Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP, Status.BLOCKED, Status.DONE)

/** Statuses that ask for an optional note before they are set. */
private val NOTED = setOf(Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP, Status.BLOCKED)

/**
 * The action sheet of [row] (design option A): its title, the seven statuses (a waiting status or
 * Blocked first asks for an optional note), the priority, and Delete. Choosing
 * closes it; back, a tap outside or a swipe down closes it with nothing written ([onDismiss]).
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TaskSheet(
    row: RowUi,
    onStatus: (Status, String?) -> Unit,
    onPriority: (Priority) -> Unit,
    onDelete: () -> Unit,
    onDismiss: () -> Unit,
    /** "Move to day…" (android-calendar): opens the grid, or null when it doesn't apply (a completed task). */
    onMoveToDay: (() -> Unit)? = null,
    /** The sheet's month grid while "Move to day…" is open: the body shows it instead of the actions. */
    picker: MonthUi? = null,
    onPick: (java.time.LocalDate) -> Unit = {},
    onPage: (Int) -> Unit = {},
) {
    // The status waiting for its note (null: none chosen yet). Dismissing then sets nothing.
    var noting by rememberSaveable(row.id) { mutableStateOf<Status?>(null) }
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        // The app's surface, not Material's tinted container (tokens.css has no tint).
        containerColor = MaterialTheme.colorScheme.surface,
        modifier = Modifier.testTag(TodayTags.SHEET),
    ) {
        Column(Modifier.verticalScroll(rememberScrollState()).imePadding().padding(bottom = 12.dp)) {
            Text(
                text = row.title,
                fontSize = 17.sp,
                fontWeight = FontWeight.Medium,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                color = MaterialTheme.colorScheme.onSurface,
                modifier = Modifier.padding(horizontal = 20.dp, vertical = 4.dp).semantics { heading() },
            )
            if (picker != null) {
                // "Move to day…": the month grid in place of the actions; a picked day moves the task.
                Section(stringResource(R.string.move_to_day))
                MonthGrid(picker, onPick = onPick, onPage = onPage, arrows = true, modifier = Modifier.padding(bottom = 8.dp))
            } else {
                Section(stringResource(R.string.sheet_status))
                Column(Modifier.selectableGroup()) {
                    for (s in ORDER) {
                        StatusOption(s, selected = row.status == s) {
                            if (s in NOTED) noting = if (noting == s) null else s else onStatus(s, null)
                        }
                        if (noting == s) NoteField(s, row.statusNote.orEmpty()) { note -> onStatus(s, note) }
                    }
                }
                // Subtasks too (settled at build): their rows show no priority, but it is stored.
                Section(stringResource(R.string.sheet_priority))
                PriorityChoice(row.priority, onPriority)
                HorizontalDivider(Modifier.padding(top = 10.dp), color = MaterialTheme.colorScheme.outlineVariant)
                if (onMoveToDay != null) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(start = 20.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Icon(Glyphs.Forward, null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(14.dp))
                        // The label is the control: it fills the rest of the row.
                        Text(
                            stringResource(R.string.move_to_day),
                            fontSize = 15.5.sp,
                            color = MaterialTheme.colorScheme.onSurface,
                            modifier = Modifier
                                .weight(1f)
                                .clickable(role = Role.Button, onClick = onMoveToDay)
                                .defaultMinSize(minHeight = 52.dp)
                                .wrapContentHeight(Alignment.CenterVertically),
                        )
                    }
                }
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .defaultMinSize(minHeight = 52.dp)
                        .clickable(role = Role.Button, onClick = onDelete)
                        .testTag(TodayTags.SHEET_DELETE)
                        .padding(horizontal = 20.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(Glyphs.Trash, null, tint = MaterialTheme.colorScheme.error, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(14.dp))
                    Text(stringResource(R.string.sheet_delete), fontSize = 15.5.sp, color = MaterialTheme.colorScheme.error)
                }
            }
        }
    }
}

@Composable
private fun Section(text: String) {
    Text(
        text = text.uppercase(),
        fontSize = 12.sp,
        fontWeight = FontWeight.Medium,
        letterSpacing = 0.6.sp,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 20.dp, end = 20.dp, top = 12.dp, bottom = 6.dp).semantics { heading() },
    )
}

/** One status row: its check glyph, its name, and a tick on the current one. */
@Composable
private fun StatusOption(status: Status, selected: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 48.dp)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick)
            .testTag(TodayTags.sheetStatus(status))
            .padding(horizontal = 20.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        StatusCheck(status)
        Spacer(Modifier.width(14.dp))
        Text(
            text = stringResource(sheetName(status)),
            fontSize = 15.5.sp,
            fontWeight = if (selected) FontWeight.Medium else FontWeight.Normal,
            color = MaterialTheme.colorScheme.onSurface,
            modifier = Modifier.weight(1f),
        )
        if (selected) Icon(Glyphs.Tick, null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(18.dp))
    }
}

/** The optional note for [status], pre-filled with [current]; Set (or the keyboard's Done) sets both. */
@Composable
private fun NoteField(status: Status, current: String, onSet: (String) -> Unit) {
    var text by rememberSaveable(status) { mutableStateOf(current) }
    val focus = remember { FocusRequester() }
    LaunchedEffect(status) { focus.requestFocus() }
    val placeholder = stringResource(if (status == Status.BLOCKED) R.string.note_blocked else R.string.note_other)
    val setLabel = stringResource(R.string.note_set, stringResource(sheetName(status)))
    Row(
        modifier = Modifier
            .padding(horizontal = 16.dp, vertical = 6.dp)
            .fillMaxWidth()
            .background(MaterialTheme.colorScheme.background, RoundedCornerShape(12.dp))
            .padding(start = 14.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        BasicTextField(
            value = text,
            onValueChange = { text = singleLine(it).take(MAX_NOTE) },
            singleLine = true,
            textStyle = TextStyle(fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { onSet(text.trim()) }),
            decorationBox = { inner ->
                if (text.isEmpty()) Text(placeholder, fontSize = 15.sp, color = MaterialTheme.extras.faint)
                inner()
            },
            modifier = Modifier
                .weight(1f)
                .padding(vertical = 12.dp)
                .focusRequester(focus)
                .testTag(TodayTags.NOTE_FIELD)
                .semantics { contentDescription = placeholder },
        )
        TextButton(onClick = { onSet(text.trim()) }, modifier = Modifier.testTag(TodayTags.NOTE_SET)) { Text(setLabel) }
    }
}

/** None, Low, Medium, High as a segmented control, the current one selected. */
@Composable
private fun PriorityChoice(current: Priority, onPriority: (Priority) -> Unit) {
    val all = Priority.entries
    SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth().padding(horizontal = 16.dp)) {
        all.forEachIndexed { i, p ->
            SegmentedButton(
                selected = current == p,
                onClick = { onPriority(p) },
                shape = SegmentedButtonDefaults.itemShape(i, all.size),
                colors = SegmentedButtonDefaults.colors(
                    activeContainerColor = MaterialTheme.colorScheme.primary.copy(alpha = 0.10f),
                    activeContentColor = MaterialTheme.colorScheme.onSurface,
                    activeBorderColor = MaterialTheme.colorScheme.outlineVariant,
                    inactiveContainerColor = MaterialTheme.colorScheme.surface,
                    inactiveContentColor = MaterialTheme.colorScheme.onSurfaceVariant,
                    inactiveBorderColor = MaterialTheme.colorScheme.outlineVariant,
                ),
                icon = {},
                modifier = Modifier.testTag(TodayTags.sheetPriority(p)),
            ) {
                Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    PriorityDot(p)
                    Text(stringResource(priorityName(p)), fontSize = 13.sp)
                }
            }
        }
    }
}

/** The most characters a status note takes (the core's limit). */
private const val MAX_NOTE = 200

private fun sheetName(status: Status): Int = when (status) {
    Status.TODO -> R.string.status_todo
    Status.DOING -> R.string.status_doing
    Status.FEEDBACK -> R.string.tag_feedback
    Status.REVIEW -> R.string.tag_review
    Status.FOLLOW_UP -> R.string.tag_followup
    Status.BLOCKED -> R.string.status_blocked
    Status.DONE -> R.string.status_done
}

private fun priorityName(p: Priority): Int = when (p) {
    Priority.NONE -> R.string.sheet_priority_none
    Priority.LOW -> R.string.sheet_priority_low
    Priority.MEDIUM -> R.string.sheet_priority_medium
    Priority.HIGH -> R.string.sheet_priority_high
}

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
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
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
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras

// The task's edit controls, shared by the action sheet and the detail page (ADR 0045).

/** The statuses in the sheet's order (the desktop picker's). */
internal val STATUS_ORDER = listOf(Status.TODO, Status.DOING, Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP, Status.BLOCKED, Status.DONE)

/** Statuses that ask for an optional note before they are set. */
internal val NOTED_STATUSES = setOf(Status.FEEDBACK, Status.REVIEW, Status.FOLLOW_UP, Status.BLOCKED)

/**
 * The seven statuses as a radio group, [current] ticked; a waiting status or Blocked first unfolds
 * its optional note field ([noting], pre-filled with [note]) and sets on its Set or Done.
 */
@Composable
internal fun StatusList(current: Status, note: String, noting: Status?, onNoting: (Status?) -> Unit, onStatus: (Status, String?) -> Unit) {
    Column(Modifier.selectableGroup()) {
        for (s in STATUS_ORDER) {
            StatusOption(s, selected = current == s) {
                if (s in NOTED_STATUSES) onNoting(if (noting == s) null else s) else onStatus(s, null)
            }
            if (noting == s) NoteField(s, note) { n -> onStatus(s, n) }
        }
    }
}

/** "Move to day…" (android-calendar): the forward glyph and its label, the label being the control. */
@Composable
internal fun MoveToDayRow(onMoveToDay: () -> Unit, tag: String? = null) {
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
                .wrapContentHeight(Alignment.CenterVertically)
                .then(if (tag != null) Modifier.testTag(tag) else Modifier),
        )
    }
}

/** The red Delete row. */
@Composable
internal fun DeleteRow(onDelete: () -> Unit, tag: String) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 52.dp)
            .clickable(role = Role.Button, onClick = onDelete)
            .testTag(tag)
            .padding(horizontal = 20.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Glyphs.Trash, null, tint = MaterialTheme.colorScheme.error, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(14.dp))
        Text(stringResource(R.string.sheet_delete), fontSize = 15.5.sp, color = MaterialTheme.colorScheme.error)
    }
}

@Composable
internal fun ControlSection(text: String) {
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
internal fun StatusOption(status: Status, selected: Boolean, onClick: () -> Unit) {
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
internal fun NoteField(status: Status, current: String, onSet: (String) -> Unit) {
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
            onValueChange = { text = singleLine(it).takeCodePoints(MAX_NOTE) },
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

/**
 * None, Low, Medium, High as a scale of four dots across the card (android-ui-tweaks P-C), each with
 * its label under it and the current one selected. Every label stays one line: when one full word
 * doesn't fit its cell (a large font or display size), the scale shows the short forms; TalkBack
 * always reads the full name.
 */
@Composable
internal fun PriorityChoice(current: Priority, onPriority: (Priority) -> Unit) {
    val all = Priority.entries
    val density = LocalDensity.current
    val measurer = rememberTextMeasurer()
    val style = TextStyle(fontSize = PRIORITY_LABEL_SIZE, fontWeight = FontWeight.Medium)
    // A cell's label width, from the window (the detail's page and card insets are fixed).
    val window = LocalWindowInfo.current.containerSize.width
    val insets = PAGE_INSET * 2 + PRIORITY_INSET * 2 + PRIORITY_LABEL_PAD * 8
    val cellPx = (window - with(density) { insets.toPx() }) / 4f
    val names = all.map { stringResource(priorityName(it)) }
    val shorts = all.map { stringResource(priorityShort(it)) }
    val full = labelsFit(names.map { measurer.measure(it, style).size.width.toFloat() }, cellPx)
    val accent = MaterialTheme.colorScheme.primary
    Row(Modifier.fillMaxWidth().padding(horizontal = PRIORITY_INSET).selectableGroup()) {
        all.forEachIndexed { i, p ->
            val selected = current == p
            Column(
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(6.dp, Alignment.CenterVertically),
                modifier = Modifier
                    .weight(1f)
                    .defaultMinSize(minHeight = 56.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(if (selected) accent.copy(alpha = 0.10f) else Color.Transparent)
                    .selectable(selected = selected, role = Role.RadioButton, onClick = { onPriority(p) })
                    .semantics { contentDescription = names[i] }
                    .testTag(TodayTags.sheetPriority(p))
                    .padding(horizontal = PRIORITY_LABEL_PAD, vertical = 8.dp),
            ) {
                Box(
                    contentAlignment = Alignment.Center,
                    modifier = Modifier
                        .size(20.dp)
                        .then(if (selected) Modifier.border(1.5.dp, accent, CircleShape) else Modifier),
                ) { PriorityDot(p, 12.dp) }
                Text(
                    text = if (full) names[i] else shorts[i],
                    style = style,
                    color = if (selected) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.onSurfaceVariant,
                    textAlign = TextAlign.Center,
                    maxLines = 1,
                    // The whole cell: its text layout reports its true width (a narrower box would read as overflow).
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}

/** The priority scale's inset inside its card, and each label's side padding inside its cell. */
private val PRIORITY_INSET = 4.dp
private val PRIORITY_LABEL_PAD = 2.dp

/** The task detail page's side padding (TaskDetail's scrolling column). */
private val PAGE_INSET = 16.dp

/** The priority labels' size. */
private val PRIORITY_LABEL_SIZE = 13.sp

/** The most characters a status note takes (the core's limit). */
internal const val MAX_NOTE = 200

internal fun sheetName(status: Status): Int = when (status) {
    Status.TODO -> R.string.status_todo
    Status.DOING -> R.string.status_doing
    Status.FEEDBACK -> R.string.tag_feedback
    Status.REVIEW -> R.string.tag_review
    Status.FOLLOW_UP -> R.string.tag_followup
    Status.BLOCKED -> R.string.status_blocked
    Status.DONE -> R.string.status_done
}

internal fun priorityName(p: Priority): Int = when (p) {
    Priority.NONE -> R.string.sheet_priority_none
    Priority.LOW -> R.string.sheet_priority_low
    Priority.MEDIUM -> R.string.sheet_priority_medium
    Priority.HIGH -> R.string.sheet_priority_high
}

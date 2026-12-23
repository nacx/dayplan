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
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.core.ReminderPresets
import dev.nacx.dayplan.ui.shortTime
import dev.nacx.dayplan.ui.theme.extras
import kotlinx.coroutines.delay
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.YearMonth
import java.time.ZoneId
import java.time.temporal.ChronoUnit

/** What the reminder card's controls do. */
class ReminderActions(
    /** The quick choices now (Go's rule), or null when the core isn't open. */
    val presets: () -> ReminderPresets? = { null },
    val set: (Long) -> Unit = {},
    val clear: () -> Unit = {},
)

/**
 * The reminder card: the reminder's full date and time or "No reminder", and the quiet note when
 * reminders won't notify on this phone. A tap unfolds the editor (not on a completed task): the
 * Mac's presets with their times (Go's rule), then a custom day (the month grid) and 24-hour time
 * (typed, or stepped by 15 minutes, starting at the reminder's or 09:00) whose Set works only for a
 * time after the current minute, and Remove reminder. A pick applies at once and folds it.
 */
@Composable
internal fun ReminderCard(ui: DetailUi, today: LocalDate, zone: ZoneId, note: @Composable (() -> Unit)?, actions: ReminderActions) {
    var open by rememberSaveable(ui.id) { mutableStateOf(false) }
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 44.dp)
            .then(if (ui.done) Modifier else Modifier.clickable(role = Role.Button) { open = !open })
            .padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            ui.reminder?.text ?: stringResource(R.string.reminder_none),
            fontSize = 15.sp,
            color = if (ui.reminder == null) MaterialTheme.extras.faint else MaterialTheme.colorScheme.onSurface,
        )
    }
    note?.invoke()
    if (open && !ui.done) ReminderEditor(ui, today, zone, actions) { open = false }
}

@Composable
private fun ReminderEditor(ui: DetailUi, today: LocalDate, zone: ZoneId, actions: ReminderActions, onDone: () -> Unit) {
    val presets = remember { actions.presets() }
    val start = ui.reminder?.let { Instant.ofEpochMilli(it.atMs).atZone(zone) }
    var day by rememberSaveable { mutableStateOf(start?.toLocalDate() ?: today) }
    var month by rememberSaveable { mutableStateOf(YearMonth.from(day)) }
    var time by rememberSaveable { mutableStateOf(start?.toLocalTime()?.let(::hhmm) ?: DEFAULT_TIME) }
    // The current minute, so Set disables as a chosen time passes while the editor is open.
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(Unit) {
        while (true) {
            delay(1_000)
            now = System.currentTimeMillis()
        }
    }
    val at = parseTime(time)?.let { t -> day.atTime(t).atZone(zone).toInstant() }
    val future = at != null && at.truncatedTo(ChronoUnit.MINUTES).isAfter(Instant.ofEpochMilli(now).truncatedTo(ChronoUnit.MINUTES))
    Column(Modifier.padding(horizontal = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        if (presets != null) {
            val chips = listOfNotNull(
                presets.hour?.let { Triple("HOUR", R.string.reminder_in_hour, it) },
                presets.laterToday?.let { Triple("LATER", R.string.reminder_later_today, it) },
                presets.tomorrow?.let { Triple("TOMORROW", R.string.reminder_tomorrow, it) },
                presets.nextWeek?.let { Triple("WEEK", R.string.reminder_next_week, it) },
            )
            for (row in chips.chunked(2)) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    for ((kind, label, ms) in row) {
                        PresetChip(kind, stringResource(label), shortTime(Instant.ofEpochMilli(ms), zone), Modifier.weight(1f)) {
                            actions.set(ms)
                            onDone()
                        }
                    }
                    if (row.size == 1) Box(Modifier.weight(1f))
                }
            }
        }
        MonthGrid(
            monthCells(month, today, day),
            onPick = { d ->
                day = d
                month = YearMonth.from(d)
            },
            onPage = { delta -> month = month.plusMonths(delta.toLong()) },
            arrows = true,
        )
        Row(verticalAlignment = Alignment.CenterVertically) {
            Step("−", stringResource(R.string.reminder_earlier), DetailTags.REMINDER_EARLIER) { time = stepTime(time, -STEP_MINUTES) }
            BasicTextField(
                value = time,
                onValueChange = { v -> time = v.filter { it.isDigit() || it == ':' }.take(5) },
                singleLine = true,
                textStyle = TextStyle(fontSize = 18.sp, color = MaterialTheme.colorScheme.onSurface, textAlign = TextAlign.Center),
                cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Done),
                modifier = Modifier
                    .width(88.dp)
                    .background(MaterialTheme.colorScheme.background, RoundedCornerShape(10.dp))
                    .padding(vertical = 10.dp)
                    .testTag(DetailTags.REMINDER_TIME),
            )
            Step("+", stringResource(R.string.reminder_later), DetailTags.REMINDER_LATER) { time = stepTime(time, STEP_MINUTES) }
            Box(Modifier.weight(1f))
            Text(
                stringResource(R.string.reminder_set),
                fontSize = 14.sp,
                fontWeight = FontWeight.Medium,
                color = if (future) MaterialTheme.colorScheme.primary else MaterialTheme.extras.faint,
                modifier = Modifier
                    .clip(RoundedCornerShape(10.dp))
                    .clickable(enabled = future, role = Role.Button) {
                        at?.let { actions.set(it.toEpochMilli()) }
                        onDone()
                    }
                    .testTag(DetailTags.REMINDER_SET)
                    .padding(horizontal = 14.dp, vertical = 12.dp),
            )
        }
        if (at != null && !future) {
            Text(
                stringResource(R.string.reminder_past),
                fontSize = 13.sp,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier.testTag(DetailTags.REMINDER_PAST),
            )
        }
        if (ui.reminder != null) {
            Text(
                stringResource(R.string.reminder_remove),
                fontSize = 15.sp,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(10.dp))
                    .clickable(role = Role.Button) {
                        actions.clear()
                        onDone()
                    }
                    .testTag(DetailTags.REMINDER_REMOVE)
                    .padding(horizontal = 4.dp, vertical = 12.dp),
            )
        }
    }
}

/** A preset with its time ("Tomorrow · 09:00"), read as one control. */
@Composable
private fun PresetChip(kind: String, label: String, time: String, modifier: Modifier, onClick: () -> Unit) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(10.dp))
            .background(MaterialTheme.extras.chip)
            .clickable(role = Role.Button, onClick = onClick)
            .semantics(mergeDescendants = true) { contentDescription = "$label, $time" }
            .testTag(DetailTags.preset(kind))
            .padding(horizontal = 12.dp, vertical = 10.dp),
    ) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onSurface)
        Text(time, fontSize = 12.5.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
private fun Step(label: String, description: String, tag: String, onClick: () -> Unit) {
    Box(
        modifier = Modifier
            .size(44.dp)
            .clip(CircleShape)
            .clickable(role = Role.Button, onClickLabel = description, onClick = onClick)
            .semantics { contentDescription = description }
            .testTag(tag),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, fontSize = 18.sp, color = MaterialTheme.colorScheme.onSurface)
    }
}

/** The month grid of [month] for picking a day: today and the picked [day] marked, no counts. */
private fun monthCells(month: YearMonth, today: LocalDate, day: LocalDate): MonthUi =
    MonthUi(month, monthLabel(month, java.util.Locale.getDefault()), monthGrid(month).map { d -> MonthCell(d, YearMonth.from(d) == month, d == today, d == day, 0) })

/** "HH:MM" on a 24-hour clock. */
private fun hhmm(t: LocalTime): String = "%02d:%02d".format(t.hour, t.minute)

/** The time [text] reads ("9:30" or "09:30"), or null when it isn't one. */
private fun parseTime(text: String): LocalTime? {
    val m = Regex("^([01]?\\d|2[0-3]):([0-5]\\d)$").find(text) ?: return null
    return LocalTime.of(m.groupValues[1].toInt(), m.groupValues[2].toInt())
}

/** [text]'s time [minutes] later (or earlier), within the day: 00:00 to 23:45 (the Mac's TimeField steps). */
private fun stepTime(text: String, minutes: Int): String {
    val t = parseTime(text) ?: LocalTime.of(9, 0)
    val total = (t.hour * 60 + t.minute + minutes).coerceIn(0, 24 * 60 - STEP_MINUTES)
    return hhmm(LocalTime.of(total / 60, total % 60))
}

/** The time a custom reminder starts at when the task has none (the Mac's DEFAULT_TIME). */
private const val DEFAULT_TIME = "09:00"

/** What the steppers move the time by, in minutes. */
private const val STEP_MINUTES = 15

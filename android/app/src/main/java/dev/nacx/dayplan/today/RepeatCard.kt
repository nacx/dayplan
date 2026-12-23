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
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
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
import com.google.type.DayOfWeek
import dev.nacx.dayplan.R
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.ui.theme.extras

/** What the repeat card's controls do. */
class RepeatActions(
    val set: (Recurrence) -> Unit = {},
    val stop: () -> Unit = {},
)

/** The editor's kinds, in the Mac's order (RepeatPopover), with their tag names. */
private enum class Kind(val tag: String, val label: Int) {
    DAILY("DAILY", R.string.repeat_daily),
    WEEKDAYS("WEEKDAYS", R.string.repeat_weekdays),
    WEEKLY("WEEKLY", R.string.repeat_weekly),
    DAYS("DAYS", R.string.repeat_every_days),
    WEEKS("WEEKS", R.string.repeat_every_weeks),
    MONTHLY("MONTHLY", R.string.repeat_monthly),
}

/**
 * The repeat card (top-level tasks): the cadence (the row's "↻" text) or "Doesn't repeat". A tap
 * unfolds the Mac's six kinds: Daily and Weekdays apply at once; Weekly on…, Every N days (1–365),
 * Every N weeks (1–52) and Monthly on day… (1–31) take their value and a Set that stays disabled
 * outside the core's ranges; Stop repeating when it repeats. Read-only for a completed task.
 */
@Composable
internal fun RepeatCard(ui: DetailUi, actions: RepeatActions) {
    var open by rememberSaveable(ui.id) { mutableStateOf(false) }
    val text = ui.repeat?.let { "$REPEAT_GLYPH ${it.text}" } ?: stringResource(R.string.repeat_none)
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 44.dp)
            .then(if (ui.done) Modifier else Modifier.clickable(role = Role.Button) { open = !open })
            .padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(text, fontSize = 15.sp, color = if (ui.repeat == null) MaterialTheme.extras.faint else MaterialTheme.colorScheme.onSurface)
    }
    if (open && !ui.done) {
        RepeatEditor(ui.repeat?.rule, actions) { open = false }
    }
}

@Composable
private fun RepeatEditor(current: Recurrence?, actions: RepeatActions, onDone: () -> Unit) {
    var kind by rememberSaveable { mutableStateOf(current?.let(::kindOf)) }
    var n by rememberSaveable {
        mutableStateOf(
            when (current?.cadenceCase) {
                Recurrence.CadenceCase.EVERY_N_DAYS -> current.everyNDays.n.toString()
                Recurrence.CadenceCase.EVERY_N_WEEKS -> current.everyNWeeks.n.toString()
                Recurrence.CadenceCase.MONTHLY -> current.monthly.dayOfMonth.toString()
                else -> ""
            },
        )
    }
    var days by rememberSaveable { mutableStateOf(current?.weekly?.daysList?.map { it.number }?.toSet().orEmpty()) }
    Column(Modifier.selectableGroup()) {
        for (k in Kind.entries) {
            val selected = kind == k
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .defaultMinSize(minHeight = 44.dp)
                    .selectable(selected = selected, role = Role.RadioButton) {
                        when (k) {
                            Kind.DAILY -> { actions.set(daily()); onDone() }
                            Kind.WEEKDAYS -> { actions.set(weekdays()); onDone() }
                            else -> {
                                if (kind != k) n = defaultN(k, current)
                                kind = k
                            }
                        }
                    }
                    .testTag(DetailTags.repeatKind(k.tag))
                    .padding(horizontal = 16.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    modifier = Modifier
                        .size(18.dp)
                        .clip(CircleShape)
                        .border(1.5.dp, if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.extras.faint, CircleShape),
                    contentAlignment = Alignment.Center,
                ) {
                    if (selected) Box(Modifier.size(9.dp).clip(CircleShape).background(MaterialTheme.colorScheme.primary))
                }
                Spacer(Modifier.width(12.dp))
                Text(stringResource(k.label), fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface)
            }
            if (selected) {
                when (k) {
                    Kind.WEEKLY -> Weekdays(days) { d -> days = if (d in days) days - d else days + d }
                    Kind.DAYS, Kind.WEEKS, Kind.MONTHLY -> NumberField(n, rangeOf(k)) { n = it }
                    else -> Unit
                }
                if (k != Kind.DAILY && k != Kind.WEEKDAYS) {
                    val rule = ruleOf(k, n, days)
                    Text(
                        stringResource(R.string.repeat_set),
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Medium,
                        color = if (rule != null) MaterialTheme.colorScheme.primary else MaterialTheme.extras.faint,
                        modifier = Modifier
                            .padding(start = 46.dp, bottom = 6.dp)
                            .clip(RoundedCornerShape(10.dp))
                            .clickable(enabled = rule != null, role = Role.Button) {
                                rule?.let(actions.set)
                                onDone()
                            }
                            .testTag(DetailTags.REPEAT_SET)
                            .padding(horizontal = 14.dp, vertical = 10.dp),
                    )
                }
            }
        }
        if (current != null) {
            Text(
                stringResource(R.string.repeat_stop),
                fontSize = 15.sp,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable(role = Role.Button) {
                        actions.stop()
                        onDone()
                    }
                    .testTag(DetailTags.REPEAT_STOP)
                    .padding(horizontal = 16.dp, vertical = 12.dp),
            )
        }
    }
}

/** The seven weekday toggles, Monday first ([selected] holds google.type.DayOfWeek numbers, 1 = Monday). */
@Composable
private fun Weekdays(selected: Set<Int>, onToggle: (Int) -> Unit) {
    Row(Modifier.fillMaxWidth().padding(start = 42.dp, end = 12.dp, bottom = 4.dp), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        for (d in 1..7) {
            val on = d in selected
            val name = WEEKDAY_SHORT[d - 1]
            Box(
                modifier = Modifier
                    .weight(1f)
                    .defaultMinSize(minHeight = 40.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(if (on) MaterialTheme.colorScheme.primary.copy(alpha = 0.12f) else MaterialTheme.colorScheme.background)
                    .toggleable(value = on, role = Role.Checkbox) { onToggle(d) }
                    .semantics { contentDescription = name }
                    .testTag(DetailTags.weekday(d)),
                contentAlignment = Alignment.Center,
            ) {
                Text(name.take(1), fontSize = 14.sp, fontWeight = if (on) FontWeight.Medium else FontWeight.Normal, color = if (on) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

/** A number typed or stepped with −/+, kept to [range] by the steps (Set judges what is typed). */
@Composable
private fun NumberField(value: String, range: IntRange, onChange: (String) -> Unit) {
    Row(Modifier.padding(start = 42.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        val n = value.toIntOrNull()
        Step("−", enabled = n != null && n > range.first) { onChange(((n ?: range.first) - 1).coerceIn(range).toString()) }
        BasicTextField(
            value = value,
            onValueChange = { v -> onChange(v.filter(Char::isDigit).take(3)) },
            singleLine = true,
            textStyle = TextStyle(fontSize = 16.sp, color = MaterialTheme.colorScheme.onSurface, textAlign = TextAlign.Center),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(),
            modifier = Modifier
                .width(64.dp)
                .background(MaterialTheme.colorScheme.background, RoundedCornerShape(10.dp))
                .padding(vertical = 10.dp)
                .testTag(DetailTags.REPEAT_N),
        )
        Step("+", enabled = n == null || n < range.last) { onChange(((n ?: (range.first - 1)) + 1).coerceIn(range).toString()) }
    }
}

@Composable
private fun Step(label: String, enabled: Boolean, onClick: () -> Unit) {
    Box(
        modifier = Modifier.size(44.dp).clip(CircleShape).clickable(enabled = enabled, role = Role.Button, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, fontSize = 18.sp, color = if (enabled) MaterialTheme.colorScheme.onSurface else MaterialTheme.extras.faint)
    }
}

private fun kindOf(r: Recurrence): Kind? = when (r.cadenceCase) {
    Recurrence.CadenceCase.DAILY -> Kind.DAILY
    Recurrence.CadenceCase.WEEKDAYS -> Kind.WEEKDAYS
    Recurrence.CadenceCase.WEEKLY -> Kind.WEEKLY
    Recurrence.CadenceCase.EVERY_N_DAYS -> Kind.DAYS
    Recurrence.CadenceCase.EVERY_N_WEEKS -> Kind.WEEKS
    Recurrence.CadenceCase.MONTHLY -> Kind.MONTHLY
    else -> null
}

/** The core's ranges (planner.proto Recurrence; RepeatPopover's bounds). */
private fun rangeOf(k: Kind): IntRange = when (k) {
    Kind.DAYS -> 1..365
    Kind.WEEKS -> 1..52
    else -> 1..31
}

/** The value a kind starts at: the current rule's when it is that kind, else the Mac's 2 (or day 1). */
private fun defaultN(k: Kind, current: Recurrence?): String = when {
    current != null && kindOf(current) == k -> when (k) {
        Kind.DAYS -> current.everyNDays.n
        Kind.WEEKS -> current.everyNWeeks.n
        else -> current.monthly.dayOfMonth
    }.toString()
    k == Kind.MONTHLY -> "1"
    else -> "2"
}

private fun daily() = Recurrence.newBuilder().setDaily(Recurrence.Daily.getDefaultInstance()).build()

private fun weekdays() = Recurrence.newBuilder().setWeekdays(Recurrence.Weekdays.getDefaultInstance()).build()

/** The rule the editor describes, or null when its value is missing or out of range. */
private fun ruleOf(k: Kind, n: String, days: Set<Int>): Recurrence? {
    val v = n.toIntOrNull()
    return when (k) {
        Kind.DAILY -> daily()
        Kind.WEEKDAYS -> weekdays()
        Kind.WEEKLY -> if (days.isEmpty()) {
            null
        } else {
            Recurrence.newBuilder().setWeekly(Recurrence.Weekly.newBuilder().addAllDays(days.sorted().map { DayOfWeek.forNumber(it) })).build()
        }
        Kind.DAYS -> v?.takeIf { it in rangeOf(k) }?.let { Recurrence.newBuilder().setEveryNDays(Recurrence.EveryNDays.newBuilder().setN(it)).build() }
        Kind.WEEKS -> v?.takeIf { it in rangeOf(k) }?.let { Recurrence.newBuilder().setEveryNWeeks(Recurrence.EveryNWeeks.newBuilder().setN(it)).build() }
        Kind.MONTHLY -> v?.takeIf { it in rangeOf(k) }?.let { Recurrence.newBuilder().setMonthly(Recurrence.Monthly.newBuilder().setDayOfMonth(it)).build() }
    }
}

/** Monday to Sunday, for the weekday toggles. */
private val WEEKDAY_SHORT = listOf("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun")

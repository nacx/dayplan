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

import com.google.type.DayOfWeek
import dev.nacx.dayplan.proto.dayplan.v1.Recurrence
import dev.nacx.dayplan.ui.shortTime
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.TextStyle
import java.util.Locale

// Formatting of what a row shows, ported from the desktop's ui/src/lib/recurrence.ts and time.ts
// (presentation only: the rules come from the core's day view, ADR 0028).

/** How far ahead a reminder is "soon" (the chip turns to the accent). */
const val SOON_MINUTES = 60L

/** The repeat glyph shown before a cadence. */
const val REPEAT_GLYPH = "↻"

/** Days after today a reminder's label names by weekday ("Tue 09:00"). */
private const val WEEKDAY_DAYS = 6L

private val DAY_NAMES = mapOf(
    DayOfWeek.MONDAY to "Mon",
    DayOfWeek.TUESDAY to "Tue",
    DayOfWeek.WEDNESDAY to "Wed",
    DayOfWeek.THURSDAY to "Thu",
    DayOfWeek.FRIDAY to "Fri",
    DayOfWeek.SATURDAY to "Sat",
    DayOfWeek.SUNDAY to "Sun",
)

/**
 * The cadence text of [r] ("daily", "weekdays", "Mon Thu", "every 3d", "every 2w", "monthly 15"),
 * or null when it has no cadence. Weekly days go Monday to Sunday, each once, known ones only.
 */
fun cadenceText(r: Recurrence): String? = when (r.cadenceCase) {
    Recurrence.CadenceCase.DAILY -> "daily"
    Recurrence.CadenceCase.WEEKDAYS -> "weekdays"
    Recurrence.CadenceCase.WEEKLY ->
        r.weekly.daysList.filter { it in DAY_NAMES }.distinct().sortedBy { it.number }.joinToString(" ") { DAY_NAMES.getValue(it) }
    Recurrence.CadenceCase.EVERY_N_DAYS -> "every ${r.everyNDays.n}d"
    Recurrence.CadenceCase.EVERY_N_WEEKS -> "every ${r.everyNWeeks.n}w"
    Recurrence.CadenceCase.MONTHLY -> "monthly ${r.monthly.dayOfMonth}"
    else -> null
}

/**
 * The day header's label: "Today", "Yesterday", "Tomorrow", else the locale's short weekday and date
 * ("Mon 22 Dec"), with the year when [withYear] and it isn't [today]'s ("Mon 22 Dec 2025", a search
 * result). The header reads the three near days from string resources; these English words are their
 * JVM-testable stand-ins.
 */
fun dayLabel(day: LocalDate, today: LocalDate, locale: Locale = Locale.getDefault(), withYear: Boolean = false): String = when (day) {
    today -> "Today"
    today.minusDays(1) -> "Yesterday"
    today.plusDays(1) -> "Tomorrow"
    else -> {
        val date = "${day.dayOfWeek.getDisplayName(TextStyle.SHORT, locale)} ${day.dayOfMonth} ${day.month.getDisplayName(TextStyle.SHORT, locale)}"
        if (withYear && day.year != today.year) "$date ${day.year}" else date
    }
}

/**
 * A reminder chip's label seen on [today]: "15:00" today, "Tue 09:00" in the next six days,
 * "Dec 8, 09:00" otherwise (later, or a past day).
 */
fun reminderLabel(at: Instant, today: LocalDate, zone: ZoneId, locale: Locale = Locale.getDefault()): String {
    val time = shortTime(at, zone)
    val day = at.atZone(zone).toLocalDate()
    return when {
        day == today -> time
        day.isAfter(today) && !day.isAfter(today.plusDays(WEEKDAY_DAYS)) ->
            "${day.dayOfWeek.getDisplayName(TextStyle.SHORT, locale)} $time"
        else -> "${day.month.getDisplayName(TextStyle.SHORT, locale)} ${day.dayOfMonth}, $time"
    }
}

/** Whether a reminder at [at] is due within the hour after [now] (never when already past). */
fun isSoon(at: Instant, now: Instant): Boolean {
    val ms = at.toEpochMilli() - now.toEpochMilli()
    return ms > 0 && ms <= SOON_MINUTES * 60_000
}

/**
 * A reminder's full date and time, "Tue, 8 Dec at 09:00": 24 h like the chip, the locale's short
 * names in the app's day-month order (dayLabel); the detail's Reminder section (time.ts reminderWhen).
 */
fun reminderWhen(at: Instant, zone: ZoneId, locale: Locale = Locale.getDefault()): String {
    val day = at.atZone(zone).toLocalDate()
    val weekday = day.dayOfWeek.getDisplayName(TextStyle.SHORT, locale)
    return "$weekday, ${day.dayOfMonth} ${day.month.getDisplayName(TextStyle.SHORT, locale)} at ${shortTime(at, zone)}"
}

/** The first [n] code points of this string (never splitting a surrogate pair): the core's limits count code points. */
fun String.takeCodePoints(n: Int): String =
    if (codePointCount(0, length) <= n) this else substring(0, offsetByCodePoints(0, n.coerceAtLeast(0)))

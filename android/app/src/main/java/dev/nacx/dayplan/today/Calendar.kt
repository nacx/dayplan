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

import java.time.LocalDate
import java.time.YearMonth
import java.time.chrono.IsoChronology
import java.time.format.DateTimeFormatterBuilder
import java.time.format.FormatStyle
import java.time.format.TextStyle
import java.util.Locale

// The week agenda's and month grid's date math and labels (android-calendar), ported from the
// Mac's ui/src/lib/day.ts: presentation only, no product rule (ADR 0039). Weeks start on Monday.

/** The Monday on or before this day. */
fun LocalDate.weekStart(): LocalDate = minusDays((dayOfWeek.value - 1).toLong())

/** The 7 days from [start]. */
fun weekDays(start: LocalDate): List<LocalDate> = (0L until 7L).map { start.plusDays(it) }

/** The Monday-first whole weeks that cover [month]: 28 to 42 days. */
fun monthGrid(month: YearMonth): List<LocalDate> {
    val first = month.atDay(1).weekStart()
    val last = month.atEndOfMonth().weekStart().plusDays(6)
    return generateSequence(first) { it.plusDays(1) }.takeWhile { !it.isAfter(last) }.toList()
}

/**
 * The week from [start] as a range, the big header label: "21 – 27 Dec", "30 Nov – 6 Dec",
 * "28 Dec – 3 Jan" (the year goes on the context line, [weekContext]).
 */
fun weekLabel(start: LocalDate, locale: Locale): String {
    val end = start.plusDays(6)
    val mon = { d: LocalDate -> d.month.getDisplayName(TextStyle.SHORT, locale) }
    return if (start.month == end.month) "${start.dayOfMonth} – ${end.dayOfMonth} ${mon(end)}"
    else "${start.dayOfMonth} ${mon(start)} – ${end.dayOfMonth} ${mon(end)}"
}

/** The month and year: "December 2026". */
fun monthLabel(month: YearMonth, locale: Locale): String =
    "${month.month.getDisplayName(TextStyle.FULL_STANDALONE, locale)} ${month.year}"

/** The full weekday and date: "Wednesday 23 December". */
fun longDay(day: LocalDate, locale: Locale): String =
    "${day.dayOfWeek.getDisplayName(TextStyle.FULL, locale)} ${day.dayOfMonth} ${day.month.getDisplayName(TextStyle.FULL, locale)}"

/** The big header label of [day] in Day: "22 December", with the year when it isn't [today]'s ("5 February 2027"). */
fun dayDate(day: LocalDate, today: LocalDate, locale: Locale): String {
    val base = "${day.dayOfMonth} ${day.month.getDisplayName(TextStyle.FULL, locale)}"
    return if (day.year == today.year) base else "$base ${day.year}"
}

/** Where a week is from today's: the header's context line ("This week", "Next week", …). */
enum class WeekPlace { LAST, THIS, NEXT, OTHER }

/** Where the week from [start] is from [today]'s. */
fun weekPlace(start: LocalDate, today: LocalDate): WeekPlace = when (start) {
    today.weekStart() -> WeekPlace.THIS
    today.weekStart().plusWeeks(1) -> WeekPlace.NEXT
    today.weekStart().minusWeeks(1) -> WeekPlace.LAST
    else -> WeekPlace.OTHER
}

/**
 * The year part of a week's context line: empty when the week is in [today]'s year, the year when
 * it is in another one ("2027"), both when it spans two ("2026–27").
 */
fun weekYears(start: LocalDate, today: LocalDate): String {
    val end = start.plusDays(6)
    return when {
        start.year == today.year && end.year == today.year -> ""
        start.year == end.year -> "${start.year}"
        else -> "${start.year}–${end.year % 100}"
    }
}

/** The ISO week number of the week from [start] (the context line of a week far from today's). */
fun weekNumber(start: LocalDate): Int = start.get(java.time.temporal.IsoFields.WEEK_OF_WEEK_BASED_YEAR)

/** The short header label of [day] (android-polish ladder): "30 Dec", with the year when it isn't [today]'s ("5 Feb 2027"). */
fun shortDayDate(day: LocalDate, today: LocalDate, locale: Locale): String {
    val base = "${day.dayOfMonth} ${day.month.getDisplayName(TextStyle.SHORT, locale)}"
    return if (day.year == today.year) base else "$base ${day.year}"
}

/**
 * The week from [start] as a numeric range, the ladder's last step (android-polish): "28/12 – 3/1",
 * day and month in the [locale]'s order; [spaced] false gives "28/12–3/1".
 */
fun numericWeek(start: LocalDate, locale: Locale, spaced: Boolean = true): String {
    val pattern = DateTimeFormatterBuilder.getLocalizedDateTimePattern(FormatStyle.SHORT, null, IsoChronology.INSTANCE, locale)
    val monthFirst = pattern.indexOf('M').let { m -> m >= 0 && m < pattern.indexOf('d') }
    val num = { d: LocalDate -> if (monthFirst) "${d.monthValue}/${d.dayOfMonth}" else "${d.dayOfMonth}/${d.monthValue}" }
    return num(start) + (if (spaced) " – " else "–") + num(start.plusDays(6))
}

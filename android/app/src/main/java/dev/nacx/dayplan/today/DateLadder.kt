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

import dev.nacx.dayplan.prefs.ViewMode
import java.time.LocalDate
import java.util.Locale

// The header's date ladder (android-polish H-B): the label forms tried in order until one fits on
// the date row beside ◉ ‹ ›, so the header never takes another line (AC-1). The pick happens during
// composition (Header's BoxWithConstraints), never in a measure pass: a form can move the year onto
// the context line, a sibling row.

/** A label form: its [text], the context line's text when it changes it ([context]), and the font [scale]. */
data class DateForm(val text: String, val context: String? = null, val scale: Float = 1f)

/**
 * The label forms for [day] in [mode], longest first (design.md "Header"): Day: full → short month →
 * (another year) the year moved to the context line → 92 % → 85 %; Week: range → unspaced → 92 % →
 * 85 % → numeric → numeric 85 % → numeric unspaced 85 %. [context] is the context line's text.
 */
fun dateForms(day: LocalDate, mode: ViewMode, today: LocalDate, context: String, locale: Locale): List<DateForm> {
    val forms = mutableListOf<DateForm>()
    if (mode == ViewMode.WEEK) {
        val start = day.weekStart()
        val range = weekLabel(start, locale)
        forms += DateForm(range)
        if (range.contains(" – ")) forms += DateForm(range.replace(" – ", "–"))
    } else {
        forms += DateForm(dayDate(day, today, locale))
        forms += DateForm(shortDayDate(day, today, locale))
        if (day.year != today.year) forms += DateForm(shortDayDate(day, day, locale), context = "$context · ${day.year}")
    }
    val last = forms.last()
    forms += last.copy(scale = 0.92f)
    forms += last.copy(scale = 0.85f)
    if (mode == ViewMode.WEEK) {
        val start = day.weekStart()
        forms += DateForm(numericWeek(start, locale))
        forms += DateForm(numericWeek(start, locale), scale = 0.85f)
        forms += DateForm(numericWeek(start, locale, spaced = false), scale = 0.85f)
    }
    return forms.distinct()
}

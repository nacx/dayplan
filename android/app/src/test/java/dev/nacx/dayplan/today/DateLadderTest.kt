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
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.LocalDate
import java.util.Locale

// The header's date ladder (android-polish AC-1): the forms tried in order until one fits.
class DateLadderTest {
    private val today = LocalDate.of(2026, 12, 22)
    private val uk = Locale.UK

    @Test
    fun aDayStepsToTheShortMonthThenSmaller() {
        assertEquals(
            listOf(DateForm("30 December"), DateForm("30 Dec"), DateForm("30 Dec", scale = 0.92f), DateForm("30 Dec", scale = 0.85f)),
            dateForms(LocalDate.of(2026, 12, 30), ViewMode.DAY, today, "Wednesday", uk),
        )
    }

    @Test
    fun aDayInAnotherYearMovesTheYearToTheContextLine() {
        val forms = dateForms(LocalDate.of(2027, 2, 5), ViewMode.DAY, today, "Friday", uk)
        assertEquals(DateForm("5 February 2027"), forms[0])
        assertEquals(DateForm("5 Feb 2027"), forms[1])
        assertEquals(DateForm("5 Feb", context = "Friday · 2027"), forms[2])
        assertEquals(DateForm("5 Feb", context = "Friday · 2027", scale = 0.85f), forms.last())
    }

    @Test
    fun aCrossYearWeekEndsWithTheNumericRange() {
        val forms = dateForms(LocalDate.of(2026, 12, 30), ViewMode.WEEK, today, "Next week · 2026–27", uk)
        assertEquals(
            listOf(
                DateForm("28 Dec – 3 Jan"),
                DateForm("28 Dec–3 Jan"),
                DateForm("28 Dec–3 Jan", scale = 0.92f),
                DateForm("28 Dec–3 Jan", scale = 0.85f),
                DateForm("28/12 – 3/1"),
                DateForm("28/12 – 3/1", scale = 0.85f),
                DateForm("28/12–3/1", scale = 0.85f),
            ),
            forms,
        )
    }

    @Test
    fun theNumericRangeFollowsTheLocalesOrder() {
        assertEquals("28/12 – 3/1", numericWeek(LocalDate.of(2026, 12, 28), Locale.UK))
        assertEquals("12/28 – 1/3", numericWeek(LocalDate.of(2026, 12, 28), Locale.US))
        assertEquals("28/12–3/1", numericWeek(LocalDate.of(2026, 12, 28), Locale.UK, spaced = false))
    }

    @Test
    fun theShortDayKeepsTheYearOfAnotherYear() {
        assertEquals("30 Dec", shortDayDate(LocalDate.of(2026, 12, 30), today, uk))
        assertEquals("5 Feb 2027", shortDayDate(LocalDate.of(2027, 2, 5), today, uk))
    }
}

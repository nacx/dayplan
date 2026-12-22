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

import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.YearMonth
import java.util.Locale

// The week agenda's and month grid's date math (android-calendar), with the cases of the Mac's
// ui/src/lib/day.test.ts: weeks start on Monday.
class CalendarTest {
    private val en = Locale.UK
    private fun d(y: Int, m: Int, day: Int) = LocalDate.of(y, m, day)

    @Test
    fun weekStartIsTheMondayOnOrBefore() {
        assertEquals(d(2026, 12, 21), d(2026, 12, 21).weekStart()) // a Monday
        assertEquals(d(2026, 12, 21), d(2026, 12, 22).weekStart())
        assertEquals(d(2026, 12, 21), d(2026, 12, 27).weekStart()) // a Sunday
        assertEquals(d(2026, 12, 28), d(2027, 1, 3).weekStart()) // across the year
    }

    @Test
    fun weekDaysAreMondayToSunday() {
        val days = weekDays(d(2026, 12, 21))
        assertEquals(7, days.size)
        assertEquals(DayOfWeek.MONDAY, days.first().dayOfWeek)
        assertEquals(d(2026, 12, 27), days.last())
    }

    @Test
    fun monthGridCoversWholeMondayWeeks() {
        // December 2026: Tue 1 .. Thu 31 → Mon 30 Nov .. Sun 3 Jan, 5 weeks.
        val dec = monthGrid(YearMonth.of(2026, 12))
        assertEquals(d(2026, 11, 30), dec.first())
        assertEquals(d(2027, 1, 3), dec.last())
        assertEquals(35, dec.size)
        // February 2027 starts on a Monday and has 28 days: exactly 4 weeks.
        assertEquals(28, monthGrid(YearMonth.of(2027, 2)).size)
        // August 2027: Sun 1 .. Tue 31 → 6 weeks.
        assertEquals(42, monthGrid(YearMonth.of(2027, 8)).size)
        // A leap February (2028: Tue 1 .. Tue 29) → 5 weeks.
        val feb = monthGrid(YearMonth.of(2028, 2))
        assertEquals(35, feb.size)
        assert(d(2028, 2, 29) in feb)
        for (m in 1..12) {
            val g = monthGrid(YearMonth.of(2026, m))
            assertEquals(DayOfWeek.MONDAY, g.first().dayOfWeek)
            assertEquals(DayOfWeek.SUNDAY, g.last().dayOfWeek)
            assertEquals(0, g.size % 7)
        }
    }

    @Test
    fun labels() {
        assertEquals("21 – 27 Dec", weekLabel(d(2026, 12, 21), en))
        assertEquals("30 Nov – 6 Dec", weekLabel(d(2026, 11, 30), en))
        assertEquals("28 Dec – 3 Jan", weekLabel(d(2026, 12, 28), en))
        assertEquals("December 2026", monthLabel(YearMonth.of(2026, 12), en))
        assertEquals("Wednesday 23 December", longDay(d(2026, 12, 23), en))
        assertEquals("22 December", dayDate(d(2026, 12, 22), d(2026, 12, 22), en))
        assertEquals("5 February 2027", dayDate(d(2027, 2, 5), d(2026, 12, 22), en))
    }

    @Test
    fun weekContext() {
        val today = d(2026, 12, 22)
        assertEquals(WeekPlace.THIS, weekPlace(d(2026, 12, 21), today))
        assertEquals(WeekPlace.NEXT, weekPlace(d(2026, 12, 28), today))
        assertEquals(WeekPlace.LAST, weekPlace(d(2026, 12, 14), today))
        assertEquals(WeekPlace.OTHER, weekPlace(d(2027, 1, 4), today))
        assertEquals("", weekYears(d(2026, 12, 21), today))
        assertEquals("2026–27", weekYears(d(2026, 12, 28), today))
        assertEquals("2027", weekYears(d(2027, 1, 4), today))
        assertEquals(1, weekNumber(d(2027, 1, 4)))
        assertEquals(52, weekNumber(d(2026, 12, 21)))
    }
}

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
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.LocalDate
import java.time.LocalDateTime
import java.time.ZoneId
import java.util.Locale

// The cases of ui/src/lib/recurrence.test.ts and time.test.ts, so both clients read alike.
class LabelsTest {
    private val zone = ZoneId.of("Europe/Madrid")

    private fun at(y: Int, mo: Int, d: Int, h: Int, mi: Int = 0) = LocalDateTime.of(y, mo, d, h, mi).atZone(zone).toInstant()

    private fun rec(b: Recurrence.Builder.() -> Unit) = Recurrence.newBuilder().apply(b).build()

    @Test
    fun cadenceText() {
        val cases = listOf(
            rec { daily = Recurrence.Daily.getDefaultInstance() } to "daily",
            rec { weekdays = Recurrence.Weekdays.getDefaultInstance() } to "weekdays",
            rec { weekly = Recurrence.Weekly.newBuilder().addDays(DayOfWeek.MONDAY).addDays(DayOfWeek.THURSDAY).build() } to "Mon Thu",
            rec {
                weekly = Recurrence.Weekly.newBuilder().addDays(DayOfWeek.SUNDAY).addDays(DayOfWeek.THURSDAY)
                    .addDays(DayOfWeek.MONDAY).addDays(DayOfWeek.THURSDAY).build()
            } to "Mon Thu Sun",
            rec { weekly = Recurrence.Weekly.newBuilder().addDays(DayOfWeek.SATURDAY).build() } to "Sat",
            rec { everyNDays = Recurrence.EveryNDays.newBuilder().setN(3).build() } to "every 3d",
            rec { everyNWeeks = Recurrence.EveryNWeeks.newBuilder().setN(2).build() } to "every 2w",
            rec { monthly = Recurrence.Monthly.newBuilder().setDayOfMonth(15).build() } to "monthly 15",
        )
        for ((r, want) in cases) assertEquals(want, cadenceText(r))
        assertEquals(null, cadenceText(Recurrence.getDefaultInstance()))
    }

    @Test
    fun shortTimeIsTwoDigitsOn24Hours() {
        assertEquals("09:05", shortTime(at(2026, 12, 1, 9, 5), zone))
        assertEquals("15:00", shortTime(at(2026, 12, 1, 15), zone))
        assertEquals("00:00", shortTime(at(2026, 12, 1, 0), zone))
    }

    @Test
    fun reminderLabel() {
        val today = LocalDate.of(2026, 12, 1)
        val cases = listOf(
            at(2026, 12, 1, 15) to "15:00",
            at(2026, 12, 1, 8, 30) to "08:30",
            at(2026, 12, 2, 9) to "Wed 09:00",
            at(2026, 12, 7, 9) to "Mon 09:00",
            at(2026, 12, 8, 9) to "Dec 8, 09:00",
            at(2027, 1, 4, 18) to "Jan 4, 18:00",
            at(2026, 11, 30, 9) to "Nov 30, 09:00",
        )
        for ((a, want) in cases) assertEquals(want, reminderLabel(a, today, zone, Locale.US))
    }

    @Test
    fun isSoon() {
        val now = at(2026, 12, 1, 14, 20)
        assertEquals(true, isSoon(at(2026, 12, 1, 14, 21), now))
        assertEquals(true, isSoon(at(2026, 12, 1, 15, 20), now))
        assertEquals(false, isSoon(at(2026, 12, 1, 15, 21), now))
        assertEquals(false, isSoon(now, now))
        assertEquals(false, isSoon(at(2026, 12, 1, 14, 0), now))
    }

    @Test
    fun dayLabelNamesNearDaysAndWritesOthersShort() {
        val today = LocalDate.of(2026, 12, 21)
        assertEquals("Today", dayLabel(today, today, Locale.UK))
        assertEquals("Yesterday", dayLabel(today.minusDays(1), today, Locale.UK))
        assertEquals("Tomorrow", dayLabel(today.plusDays(1), today, Locale.UK))
        assertEquals("Wed 23 Dec", dayLabel(today.plusDays(2), today, Locale.UK))
        assertEquals("Mon 14 Dec", dayLabel(today.minusDays(7), today, Locale.UK))
        // A search result's day carries the year when it isn't this year's; near days never do.
        assertEquals("Mon 14 Dec", dayLabel(today.minusDays(7), today, Locale.UK, withYear = true))
        assertEquals("Mon 22 Dec 2025", dayLabel(LocalDate.of(2025, 12, 22), today, Locale.UK, withYear = true))
        assertEquals("Mon 22 Dec", dayLabel(LocalDate.of(2025, 12, 22), today, Locale.UK))
        assertEquals("Fri 1 Jan", dayLabel(LocalDate.of(2027, 1, 1), today, Locale.UK))
        // Names follow the locale.
        assertEquals("mié 23 dic", dayLabel(today.plusDays(2), today, Locale.forLanguageTag("es-ES")).replace(".", ""))
    }

    @Test
    fun reminderWhenIsTheFullDateAndTime() {
        val zone = java.time.ZoneId.of("Europe/Madrid")
        val at = java.time.ZonedDateTime.of(2026, 12, 8, 9, 0, 0, 0, zone).toInstant()
        assertEquals("Tue, 8 Dec at 09:00", reminderWhen(at, zone, java.util.Locale.UK))
    }

    @Test
    fun takeCodePointsNeverSplitsAPair() {
        val face = "\uD83D\uDE00" // one code point, two UTF-16 units
        assertEquals("ab", "abc".takeCodePoints(2))
        assertEquals("a$face", "a${face}b".takeCodePoints(2))
        assertEquals("a${face}b", "a${face}b".takeCodePoints(5))
        assertEquals("", "abc".takeCodePoints(0))
        assertEquals(MAX_TITLE, titleInput("x".repeat(MAX_TITLE + 5)).length)
        assertEquals(MAX_TITLE, titleInput(face.repeat(MAX_TITLE + 1)).codePointCount(0, MAX_TITLE * 2))
        assertEquals("a b", titleInput("a\nb"))
    }
}

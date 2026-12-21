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
package dev.nacx.dayplan.ui

import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Instant
import java.time.ZoneId
import java.util.Locale

/** The late text, the Mac's notify.Body (24 h, like the app). */
class TimesTest {
    private val zone = ZoneId.of("Europe/Madrid")
    private val now = Instant.parse("2026-12-21T14:30:00Z") // Mon 15:30 in Madrid

    @Test
    fun lateTextNamesTheTimeAndAnEarlierDay() {
        assertEquals("on time", "", lateText(now, false, now, zone, Locale.US))
        assertEquals("late today", "Was due 15:04", lateText(Instant.parse("2026-12-21T14:04:00Z"), true, now, zone, Locale.US))
        assertEquals("late, early morning", "Was due 09:05", lateText(Instant.parse("2026-12-21T08:05:00Z"), true, now, zone, Locale.US))
        assertEquals("late yesterday", "Was due Sun 23:10", lateText(Instant.parse("2026-12-20T22:10:00Z"), true, now, zone, Locale.US))
        assertEquals("the zone decides the day", "Was due Sun 23:59", lateText(Instant.parse("2026-12-20T22:59:00Z"), true, now, zone, Locale.US))
        assertEquals("locale weekday", "Was due dom 23:10", lateText(Instant.parse("2026-12-20T22:10:00Z"), true, now, zone, Locale.forLanguageTag("es")))
    }
}

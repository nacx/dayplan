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

import java.time.Instant
import java.time.ZoneId
import java.time.format.TextStyle
import java.util.Locale

// Times shared by the screens and the reminder notifications (presentation only, ADR 0028).

/** A time of day on a 24-hour clock, "09:00". */
fun shortTime(at: Instant, zone: ZoneId): String {
    val t = at.atZone(zone)
    return "%02d:%02d".format(t.hour, t.minute)
}

/**
 * A reminder notification's text, the mirror of the Mac's notify.Body (presentation only): empty
 * when on time; when [late], "Was due 15:04" if [remindAt] is on [now]'s local day, otherwise
 * "Was due Mon 15:04" (the [locale]'s short weekday name). Times are 24-hour, like the rest of the app.
 */
fun lateText(remindAt: Instant, late: Boolean, now: Instant, zone: ZoneId, locale: Locale = Locale.getDefault()): String {
    if (!late) return ""
    val at = remindAt.atZone(zone)
    val time = shortTime(remindAt, zone)
    return if (at.toLocalDate() == now.atZone(zone).toLocalDate()) {
        "Was due $time"
    } else {
        "Was due ${at.dayOfWeek.getDisplayName(TextStyle.SHORT, locale)} $time"
    }
}

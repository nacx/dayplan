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
import java.util.Locale

// The week agenda's and month grid's date math and labels (android-calendar), ported from the
// Mac's ui/src/lib/day.ts: presentation only, no product rule (ADR 0039). Weeks start on Monday.

/** The Monday on or before this day. */
fun LocalDate.weekStart(): LocalDate = TODO("slice 3")

/** The 7 days from [start]. */
fun weekDays(start: LocalDate): List<LocalDate> = TODO("slice 3")

/** The Monday-first whole weeks that cover [month]: 28 to 42 days. */
fun monthGrid(month: YearMonth): List<LocalDate> = TODO("slice 3")

/** The week from [start] as a range: "21 – 27 Dec", "30 Nov – 6 Dec", "28 Dec – 3 Jan". */
fun weekLabel(start: LocalDate, locale: Locale): String = TODO("slice 3")

/** The month and year: "December 2026". */
fun monthLabel(month: YearMonth, locale: Locale): String = TODO("slice 3")

/** The full weekday and date: "Wednesday 23 December". */
fun longDay(day: LocalDate, locale: Locale): String = TODO("slice 3")

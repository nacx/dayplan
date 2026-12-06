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

package domain

// Cadence is the kind of rule a series repeats by. The zero value is not a valid cadence.
type Cadence int8

// Cadences.
const (
	// CadenceDaily repeats every day.
	CadenceDaily Cadence = iota + 1
	// CadenceWeekdays repeats Monday to Friday.
	CadenceWeekdays
	// CadenceWeekly repeats on Rule.Weekdays.
	CadenceWeekly
	// CadenceEveryNDays repeats every Rule.N days (1..365), counted from Series.Anchor.
	CadenceEveryNDays
	// CadenceEveryNWeeks repeats every Rule.N weeks (1..52), on the anchor's weekday.
	CadenceEveryNWeeks
	// CadenceMonthly repeats on Rule.DayOfMonth (1..31), clamped to the month's last day.
	CadenceMonthly
)

// WeekdaySet is a set of days of the week: bit (1 << time.Weekday) is set for each member.
type WeekdaySet uint8

// Rule is a cadence. Only the fields its Cadence names are set; the others are zero.
type Rule struct {
	Cadence Cadence
	// Weekdays are the days of a CadenceWeekly rule (at least one).
	Weekdays WeekdaySet
	// N is the interval of a CadenceEveryNDays or CadenceEveryNWeeks rule.
	N int
	// DayOfMonth is the day of a CadenceMonthly rule.
	DayOfMonth int
}

// Valid reports whether r is a defined cadence within its ranges, a weekly rule has at least one
// day, and the fields its cadence doesn't name are zero.
func (Rule) Valid() bool { return false }

// Series is a recurrence: its rule, the anchor every-N rules count from, and its open occurrence.
type Series struct {
	ID   ID
	Rule Rule
	// Anchor is the day every-N rules count from: the first occurrence's day, or the open
	// occurrence's day at the last rule change.
	Anchor Day
	// Open is the series' open occurrence: the task whose completion or deletion generates the
	// next one.
	Open ID
}

// Next is the first cadence day strictly after both occurrence and today.
func (Series) Next(_, _ Day) Day { return Day{} }

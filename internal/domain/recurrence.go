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

import "time"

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

// allWeekdays has the bit of every day of the week set.
const allWeekdays WeekdaySet = 1<<7 - 1

// mondayToFriday is the set of a CadenceWeekdays rule.
const mondayToFriday WeekdaySet = 1<<time.Monday | 1<<time.Tuesday | 1<<time.Wednesday |
	1<<time.Thursday | 1<<time.Friday

// Has reports whether d is in w.
func (w WeekdaySet) Has(d time.Weekday) bool {
	return d >= time.Sunday && d <= time.Saturday && w&(1<<d) != 0
}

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
func (r Rule) Valid() bool {
	switch r.Cadence {
	case CadenceDaily, CadenceWeekdays:
		return r.Weekdays == 0 && r.N == 0 && r.DayOfMonth == 0
	case CadenceWeekly:
		return r.Weekdays != 0 && r.Weekdays&^allWeekdays == 0 && r.N == 0 && r.DayOfMonth == 0
	case CadenceEveryNDays:
		return r.N >= 1 && r.N <= 365 && r.Weekdays == 0 && r.DayOfMonth == 0
	case CadenceEveryNWeeks:
		return r.N >= 1 && r.N <= 52 && r.Weekdays == 0 && r.DayOfMonth == 0
	case CadenceMonthly:
		return r.DayOfMonth >= 1 && r.DayOfMonth <= 31 && r.Weekdays == 0 && r.N == 0
	default:
		return false
	}
}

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

// Next is the first cadence day strictly after both occurrence and today. Every-N cadence days are
// the anchor plus whole multiples of the period, before or after it. Next takes constant time
// whatever the span between the anchor and the days given. It returns the zero Day for an invalid
// rule, and when that cadence day would be after LastDay: the series has no next occurrence.
func (s Series) Next(occurrence, today Day) Day {
	if d := s.next(occurrence, today); !d.After(LastDay) {
		return d
	}
	return Day{}
}

// next is Next without the LastDay limit.
func (s Series) next(occurrence, today Day) Day {
	from := occurrence
	if today.After(from) {
		from = today
	}
	from = from.AddDays(1)
	switch r := s.Rule; {
	case !r.Valid():
		return Day{}
	case r.Cadence == CadenceDaily:
		return from
	case r.Cadence == CadenceWeekdays:
		return nextIn(from, mondayToFriday)
	case r.Cadence == CadenceWeekly:
		return nextIn(from, r.Weekdays)
	case r.Cadence == CadenceEveryNDays:
		return nextEvery(from, s.Anchor, r.N)
	case r.Cadence == CadenceEveryNWeeks:
		return nextEvery(from, s.Anchor, 7*r.N)
	default: // CadenceMonthly
		if d := monthDay(from.Year, from.Month, r.DayOfMonth); !d.Before(from) {
			return d
		}
		return monthDay(from.Year, from.Month+1, r.DayOfMonth)
	}
}

// nextIn returns the first day on or after from whose weekday is in w (not empty).
func nextIn(from Day, w WeekdaySet) Day {
	wd := from.Weekday()
	for i := range 7 {
		if w.Has((wd + time.Weekday(i)) % 7) {
			return from.AddDays(i)
		}
	}
	return Day{}
}

// nextEvery returns the first day on or after from that is a whole number of periods (days) away
// from anchor.
func nextEvery(from, anchor Day, period int) Day {
	off := anchor.DaysUntil(from) % period
	if off < 0 {
		off += period
	}
	if off == 0 {
		return from
	}
	return from.AddDays(period - off)
}

// monthDay returns day dom of the given month (normalised), clamped to the month's last day.
func monthDay(year int, month time.Month, dom int) Day {
	end := MonthEnd(year, month)
	if dom > end.Day {
		return end
	}
	return NewDay(end.Year, end.Month, dom)
}

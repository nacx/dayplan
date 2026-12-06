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

import (
	"testing"
	"time"
)

func weekdays(days ...time.Weekday) WeekdaySet {
	var w WeekdaySet
	for _, d := range days {
		w |= 1 << d
	}
	return w
}

func TestWeekdaySetHas(t *testing.T) {
	w := weekdays(time.Monday, time.Thursday)
	for d := time.Sunday; d <= time.Saturday; d++ {
		if got, want := w.Has(d), d == time.Monday || d == time.Thursday; got != want {
			t.Errorf("Has(%s) = %t, want %t", d, got, want)
		}
	}
	if allWeekdays.Has(7) || allWeekdays.Has(-1) {
		t.Error("Has accepted a weekday out of range")
	}
	if !weekdays(time.Sunday).Has(time.Sunday) || !weekdays(time.Saturday).Has(time.Saturday) {
		t.Error("Has missed the ends of the week")
	}
}

func TestRuleValid(t *testing.T) {
	tests := []struct {
		name string
		rule Rule
		want bool
	}{
		{"zero", Rule{}, false},
		{"unknown cadence", Rule{Cadence: CadenceMonthly + 1}, false},
		{"negative cadence", Rule{Cadence: -1}, false},
		{"daily", Rule{Cadence: CadenceDaily}, true},
		{"daily with n", Rule{Cadence: CadenceDaily, N: 1}, false},
		{"daily with weekdays", Rule{Cadence: CadenceDaily, Weekdays: weekdays(time.Monday)}, false},
		{"daily with day of month", Rule{Cadence: CadenceDaily, DayOfMonth: 1}, false},
		{"weekdays", Rule{Cadence: CadenceWeekdays}, true},
		{"weekdays with a set", Rule{Cadence: CadenceWeekdays, Weekdays: mondayToFriday}, false},
		{"weekly one day", Rule{Cadence: CadenceWeekly, Weekdays: weekdays(time.Sunday)}, true},
		{"weekly every day", Rule{Cadence: CadenceWeekly, Weekdays: allWeekdays}, true},
		{"weekly no day", Rule{Cadence: CadenceWeekly}, false},
		{"weekly unknown bit", Rule{Cadence: CadenceWeekly, Weekdays: 1 << 7}, false},
		{"weekly with n", Rule{Cadence: CadenceWeekly, Weekdays: weekdays(time.Monday), N: 1}, false},
		{"weekly with day of month", Rule{Cadence: CadenceWeekly, Weekdays: weekdays(time.Monday), DayOfMonth: 1}, false},
		{"every 1 day", Rule{Cadence: CadenceEveryNDays, N: 1}, true},
		{"every 365 days", Rule{Cadence: CadenceEveryNDays, N: 365}, true},
		{"every 0 days", Rule{Cadence: CadenceEveryNDays}, false},
		{"every 366 days", Rule{Cadence: CadenceEveryNDays, N: 366}, false},
		{"every -1 days", Rule{Cadence: CadenceEveryNDays, N: -1}, false},
		{"every n days with weekdays", Rule{Cadence: CadenceEveryNDays, N: 2, Weekdays: weekdays(time.Monday)}, false},
		{"every n days with day of month", Rule{Cadence: CadenceEveryNDays, N: 2, DayOfMonth: 2}, false},
		{"every 1 week", Rule{Cadence: CadenceEveryNWeeks, N: 1}, true},
		{"every 52 weeks", Rule{Cadence: CadenceEveryNWeeks, N: 52}, true},
		{"every 0 weeks", Rule{Cadence: CadenceEveryNWeeks}, false},
		{"every 53 weeks", Rule{Cadence: CadenceEveryNWeeks, N: 53}, false},
		{"every n weeks with weekdays", Rule{Cadence: CadenceEveryNWeeks, N: 2, Weekdays: weekdays(time.Monday)}, false},
		{"every n weeks with day of month", Rule{Cadence: CadenceEveryNWeeks, N: 2, DayOfMonth: 2}, false},
		{"monthly 1", Rule{Cadence: CadenceMonthly, DayOfMonth: 1}, true},
		{"monthly 31", Rule{Cadence: CadenceMonthly, DayOfMonth: 31}, true},
		{"monthly 0", Rule{Cadence: CadenceMonthly}, false},
		{"monthly 32", Rule{Cadence: CadenceMonthly, DayOfMonth: 32}, false},
		{"monthly with n", Rule{Cadence: CadenceMonthly, DayOfMonth: 15, N: 1}, false},
		{"monthly with weekdays", Rule{Cadence: CadenceMonthly, DayOfMonth: 15, Weekdays: weekdays(time.Monday)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rule.Valid(); got != tt.want {
				t.Errorf("Valid(%+v) = %t, want %t", tt.rule, got, tt.want)
			}
		})
	}
}

func TestSeriesNext(t *testing.T) {
	d := func(y int, m time.Month, day int) Day { return NewDay(y, m, day) }
	daily := Rule{Cadence: CadenceDaily}
	weekdayRule := Rule{Cadence: CadenceWeekdays}
	monThu := Rule{Cadence: CadenceWeekly, Weekdays: weekdays(time.Monday, time.Thursday)}
	sundays := Rule{Cadence: CadenceWeekly, Weekdays: weekdays(time.Sunday)}
	every := func(n int) Rule { return Rule{Cadence: CadenceEveryNDays, N: n} }
	everyWeeks := func(n int) Rule { return Rule{Cadence: CadenceEveryNWeeks, N: n} }
	monthly := func(dom int) Rule { return Rule{Cadence: CadenceMonthly, DayOfMonth: dom} }
	// 2026-12-01 is a Tuesday.
	tests := []struct {
		name              string
		rule              Rule
		anchor            Day
		occurrence, today Day
		want              Day
	}{
		{"daily, completed on its day", daily, d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 2)},
		{"daily, completed after its day", daily, d(2026, 11, 20), d(2026, 11, 20), d(2026, 12, 1), d(2026, 12, 2)},
		{"daily, completed before its day", daily, d(2026, 12, 10), d(2026, 12, 10), d(2026, 12, 1), d(2026, 12, 11)},
		{"daily, year end", daily, d(2026, 12, 31), d(2026, 12, 31), d(2026, 12, 31), d(2027, 1, 1)},

		{"weekdays, thursday", weekdayRule, d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 4)},
		{"weekdays, friday skips the weekend", weekdayRule, d(2026, 12, 4), d(2026, 12, 4), d(2026, 12, 4), d(2026, 12, 7)},
		{"weekdays, off-cadence saturday anchor", weekdayRule, d(2026, 12, 5), d(2026, 12, 5), d(2026, 12, 5), d(2026, 12, 7)},
		{"weekdays, completed on sunday after friday's", weekdayRule, d(2026, 12, 4), d(2026, 12, 4), d(2026, 12, 6), d(2026, 12, 7)},
		{"weekdays, completed before its day", weekdayRule, d(2026, 12, 7), d(2026, 12, 7), d(2026, 12, 1), d(2026, 12, 8)},

		{"mon thu, tuesday", monThu, d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 3)},
		{"mon thu, thursday", monThu, d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 7)},
		{"mon thu, monday", monThu, d(2026, 12, 7), d(2026, 12, 7), d(2026, 12, 7), d(2026, 12, 10)},
		{"mon thu, completed a week late", monThu, d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 10), d(2026, 12, 14)},
		{"mon thu, completed before its day", monThu, d(2026, 12, 7), d(2026, 12, 7), d(2026, 12, 1), d(2026, 12, 10)},
		{"sundays, on sunday", sundays, d(2026, 12, 6), d(2026, 12, 6), d(2026, 12, 6), d(2026, 12, 13)},
		{"sundays, off-cadence anchor", sundays, d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 6)},

		{"every 3 days, on its day", every(3), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 4)},
		{"every 3 days, completed late", every(3), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 5), d(2026, 12, 7)},
		{"every 3 days, completed on a cadence day", every(3), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 4), d(2026, 12, 7)},
		{"every 3 days, completed before its day", every(3), d(2026, 12, 1), d(2026, 12, 7), d(2026, 12, 2), d(2026, 12, 10)},
		{"every 3 days, occurrence moved off the grid", every(3), d(2026, 12, 1), d(2026, 12, 5), d(2026, 12, 2), d(2026, 12, 7)},
		{"every 3 days, anchor after the occurrence", every(3), d(2026, 12, 10), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 4)},
		{"every 1 day", every(1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 3), d(2026, 12, 4)},
		{"every 7 days from 1900", every(7), d(1900, 1, 1), d(1900, 1, 1), d(2026, 12, 1), d(2026, 12, 7)},
		{"every 365 days from 2000", every(365), d(2000, 1, 1), d(2000, 1, 1), d(2026, 12, 1), d(2026, 12, 25)},
		{"every 365 days, over a leap day", every(365), d(2028, 1, 1), d(2028, 1, 1), d(2028, 1, 1), d(2028, 12, 31)},

		{"every 2 weeks, on its day", everyWeeks(2), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 15)},
		{"every 2 weeks, completed late", everyWeeks(2), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 16), d(2026, 12, 29)},
		{"every 2 weeks, completed on a cadence day", everyWeeks(2), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 15), d(2026, 12, 29)},
		{"every 2 weeks, completed before its day", everyWeeks(2), d(2026, 12, 1), d(2026, 12, 15), d(2026, 12, 2), d(2026, 12, 29)},
		{"every 1 week, anchor weekday kept", everyWeeks(1), d(2026, 12, 3), d(2026, 12, 3), d(2026, 12, 8), d(2026, 12, 10)},
		{"every 52 weeks from 1900", everyWeeks(52), d(1900, 1, 1), d(1900, 1, 1), d(2026, 12, 1), d(2027, 7, 26)},

		{"monthly 15, before the 15th", monthly(15), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 15)},
		{"monthly 15, on the 15th", monthly(15), d(2026, 12, 15), d(2026, 12, 15), d(2026, 12, 15), d(2027, 1, 15)},
		{"monthly 15, off-cadence anchor", monthly(15), d(2026, 12, 20), d(2026, 12, 20), d(2026, 12, 20), d(2027, 1, 15)},
		{"monthly 15, completed before its day", monthly(15), d(2027, 3, 20), d(2027, 3, 20), d(2027, 3, 1), d(2027, 4, 15)},
		{"monthly 15, completed months late", monthly(15), d(2026, 12, 15), d(2026, 12, 15), d(2027, 5, 15), d(2027, 6, 15)},
		{"monthly 15, into february", monthly(15), d(2027, 1, 15), d(2027, 1, 15), d(2027, 1, 15), d(2027, 2, 15)},
		{"monthly 15, out of february", monthly(15), d(2027, 2, 15), d(2027, 2, 15), d(2027, 2, 15), d(2027, 3, 15)},
		{"monthly 15, into leap february", monthly(15), d(2028, 1, 15), d(2028, 1, 15), d(2028, 1, 15), d(2028, 2, 15)},
		{"monthly 31, into february", monthly(31), d(2027, 1, 31), d(2027, 1, 31), d(2027, 1, 31), d(2027, 2, 28)},
		{"monthly 31, out of february", monthly(31), d(2027, 2, 28), d(2027, 2, 28), d(2027, 2, 28), d(2027, 3, 31)},
		{"monthly 31, into leap february", monthly(31), d(2028, 1, 31), d(2028, 1, 31), d(2028, 1, 31), d(2028, 2, 29)},
		{"monthly 31, out of leap february", monthly(31), d(2028, 2, 29), d(2028, 2, 29), d(2028, 2, 29), d(2028, 3, 31)},
		{"monthly 31, into a 30-day month", monthly(31), d(2027, 3, 31), d(2027, 3, 31), d(2027, 3, 31), d(2027, 4, 30)},
		{"monthly 31, into a 31-day month", monthly(31), d(2027, 4, 30), d(2027, 4, 30), d(2027, 4, 30), d(2027, 5, 31)},
		{"monthly 31, year end", monthly(31), d(2026, 12, 31), d(2026, 12, 31), d(2026, 12, 31), d(2027, 1, 31)},
		{"monthly 29, leap february 28th", monthly(29), d(2028, 2, 28), d(2028, 2, 28), d(2028, 2, 28), d(2028, 2, 29)},
		{"monthly 29, february 28th", monthly(29), d(2027, 2, 28), d(2027, 2, 28), d(2027, 2, 28), d(2027, 3, 29)},
		{"monthly 30, into february", monthly(30), d(2027, 1, 30), d(2027, 1, 30), d(2027, 1, 30), d(2027, 2, 28)},

		{"invalid rule", Rule{Cadence: CadenceWeekly}, d(2026, 12, 1), d(2026, 12, 1), d(2026, 12, 1), Day{}},

		// No cadence day after LastDay: no next occurrence.
		{"daily, the day before the last", daily, d(9999, 12, 30), d(9999, 12, 30), d(2026, 12, 1), d(9999, 12, 31)},
		{"daily, the last day", daily, d(9999, 12, 31), d(9999, 12, 31), d(2026, 12, 1), Day{}},
		{"monthly 31, the last month", monthly(31), d(9999, 12, 1), d(9999, 12, 1), d(2026, 12, 1), d(9999, 12, 31)},
		{"monthly 15, after the last month's", monthly(15), d(9999, 12, 15), d(9999, 12, 15), d(2026, 12, 1), Day{}},
		{"every 3 days, on the last day", every(3), d(9999, 12, 25), d(9999, 12, 28), d(2026, 12, 1), d(9999, 12, 31)},
		{"every 3 days, past the last day", every(3), d(9999, 12, 25), d(9999, 12, 31), d(2026, 12, 1), Day{}},
		{"weekdays, the last friday", weekdayRule, d(9999, 12, 31), d(9999, 12, 31), d(2026, 12, 1), Day{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Series{ID: "s", Rule: tt.rule, Anchor: tt.anchor, Open: "t"}
			if got := s.Next(tt.occurrence, tt.today); got != tt.want {
				t.Errorf("Next(%s, %s) = %s, want %s", tt.occurrence, tt.today, got, tt.want)
			}
		})
	}
}

// TestSeriesNextMatchesScan checks Next against a day-by-day scan for every cadence, over a span
// of days and anchors that crosses leap and non-leap Februaries and a year end.
func TestSeriesNextMatchesScan(t *testing.T) {
	onCadence := func(r Rule, anchor, day Day) bool {
		switch r.Cadence {
		case CadenceDaily:
			return true
		case CadenceWeekdays:
			return day.Weekday() != time.Saturday && day.Weekday() != time.Sunday
		case CadenceWeekly:
			return r.Weekdays.Has(day.Weekday())
		case CadenceEveryNDays:
			return anchor.DaysUntil(day)%r.N == 0
		case CadenceEveryNWeeks:
			return anchor.DaysUntil(day)%(7*r.N) == 0
		default:
			end := MonthEnd(day.Year, day.Month)
			return day.Day == min(r.DayOfMonth, end.Day)
		}
	}
	rules := []Rule{
		{Cadence: CadenceDaily},
		{Cadence: CadenceWeekdays},
		{Cadence: CadenceWeekly, Weekdays: weekdays(time.Saturday)},
		{Cadence: CadenceWeekly, Weekdays: weekdays(time.Monday, time.Wednesday, time.Sunday)},
		{Cadence: CadenceEveryNDays, N: 1},
		{Cadence: CadenceEveryNDays, N: 5},
		{Cadence: CadenceEveryNDays, N: 45},
		{Cadence: CadenceEveryNWeeks, N: 1},
		{Cadence: CadenceEveryNWeeks, N: 3},
		{Cadence: CadenceMonthly, DayOfMonth: 1},
		{Cadence: CadenceMonthly, DayOfMonth: 29},
		{Cadence: CadenceMonthly, DayOfMonth: 30},
		{Cadence: CadenceMonthly, DayOfMonth: 31},
	}
	start := NewDay(2027, time.December, 1)
	for _, r := range rules {
		for a := 0; a < 60; a += 7 {
			anchor := start.AddDays(a)
			for o := 0; o < 500; o += 3 {
				occurrence := start.AddDays(o)
				today := start.AddDays(o + (o%5 - 2))
				from := occurrence
				if today.After(from) {
					from = today
				}
				want := from.AddDays(1)
				for !onCadence(r, anchor, want) {
					want = want.AddDays(1)
				}
				s := Series{Rule: r, Anchor: anchor}
				if got := s.Next(occurrence, today); got != want {
					t.Fatalf("%+v anchor %s: Next(%s, %s) = %s, want %s", r, anchor, occurrence, today, got, want)
				}
			}
		}
	}
}

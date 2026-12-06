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

func TestDay(t *testing.T) {
	d := NewDay(2026, time.December, 31)
	if got := d.AddDays(1).String(); got != "2027-01-01" {
		t.Errorf("AddDays(1) = %s", got)
	}
	if got := d.AddDays(-31).String(); got != "2026-11-30" {
		t.Errorf("AddDays(-31) = %s", got)
	}
	p, err := ParseDay("2026-12-31")
	if err != nil || p != d {
		t.Errorf("ParseDay = %v, %v", p, err)
	}
	if _, err := ParseDay("31/12/2026"); err == nil {
		t.Error("ParseDay accepted a bad format")
	}
	if !d.Before(d.AddDays(1)) || !d.After(d.AddDays(-1)) || d.Compare(d) != 0 {
		t.Error("ordering is wrong")
	}
	if !(Day{}).IsZero() || d.IsZero() {
		t.Error("IsZero is wrong")
	}
}

func TestDaysUntil(t *testing.T) {
	for _, tc := range []struct {
		from, to Day
		want     int
	}{
		{NewDay(2026, time.December, 6), NewDay(2026, time.December, 6), 0},
		{NewDay(2026, time.December, 6), NewDay(2026, time.December, 7), 1},
		{NewDay(2026, time.December, 7), NewDay(2026, time.December, 6), -1},
		{NewDay(2026, time.December, 31), NewDay(2027, time.January, 1), 1},
		{NewDay(2028, time.February, 28), NewDay(2028, time.March, 1), 2},
		{NewDay(2027, time.February, 28), NewDay(2027, time.March, 1), 1},
		{NewDay(2026, time.January, 1), NewDay(2027, time.January, 1), 365},
		{NewDay(2028, time.January, 1), NewDay(2029, time.January, 1), 366},
		{NewDay(1969, time.December, 31), NewDay(1970, time.January, 2), 2},
		{NewDay(2027, time.January, 1), NewDay(2026, time.January, 1), -365},
	} {
		if got := tc.from.DaysUntil(tc.to); got != tc.want {
			t.Errorf("%s.DaysUntil(%s) = %d, want %d", tc.from, tc.to, got, tc.want)
		}
		if got := tc.from.AddDays(tc.want); got != tc.to {
			t.Errorf("%s.AddDays(%d) = %s, want %s", tc.from, tc.want, got, tc.to)
		}
	}
}

func TestWeekday(t *testing.T) {
	for _, tc := range []struct {
		day  Day
		want time.Weekday
	}{
		{NewDay(2026, time.December, 1), time.Tuesday},
		{NewDay(2026, time.December, 6), time.Sunday},
		{NewDay(2026, time.December, 5), time.Saturday},
		{NewDay(2028, time.February, 29), time.Tuesday},
		{NewDay(1900, time.January, 1), time.Monday},
	} {
		if got := tc.day.Weekday(); got != tc.want {
			t.Errorf("%s.Weekday() = %s, want %s", tc.day, got, tc.want)
		}
	}
}

func TestMonthEnd(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		want  Day
	}{
		{2027, time.January, NewDay(2027, time.January, 31)},
		{2027, time.February, NewDay(2027, time.February, 28)},
		{2028, time.February, NewDay(2028, time.February, 29)},
		{2100, time.February, NewDay(2100, time.February, 28)},
		{2000, time.February, NewDay(2000, time.February, 29)},
		{2027, time.April, NewDay(2027, time.April, 30)},
		{2026, time.December, NewDay(2026, time.December, 31)},
	} {
		if got := MonthEnd(tc.year, tc.month); got != tc.want {
			t.Errorf("MonthEnd(%d, %s) = %s, want %s", tc.year, tc.month, got, tc.want)
		}
	}
}

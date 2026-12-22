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

package androidcalendar_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// wantDaysLikeDay fails the test unless the period views v hold exactly count days from from, in
// order, each the very view WatchDay gives for that date (rows, order, carried flags, counts,
// series, omitted), with every inner revision equal to the outer one.
func wantDaysLikeDay(t *testing.T, c dayplanv1connect.PlannerServiceClient, v *dayplanv1.WatchDaysResponse, from *date.Date, count int) {
	t.Helper()
	if !harness.SameDay(v.GetFrom(), from) {
		t.Errorf("the views' from = %s, want %s", harness.DayKey(v.GetFrom()), harness.DayKey(from))
	}
	if len(v.GetDays()) != count {
		t.Fatalf("the views hold %d days, want %d", len(v.GetDays()), count)
	}
	for i, d := range v.GetDays() {
		want := plus(from, i)
		if !harness.SameDay(d.GetDay(), want) {
			t.Errorf("day %d of the views is %s, want %s", i, harness.DayKey(d.GetDay()), harness.DayKey(want))
		}
		if d.GetRevision() != v.GetRevision() {
			t.Errorf("%s: inner revision %d, want the outer %d", harness.DayKey(want), d.GetRevision(), v.GetRevision())
		}
		if single := view(t, c, want); !sameView(d, single) {
			t.Errorf("%s: the week's view differs from Day's view of that date:\n week: rows %v counts %v omitted %d\n day:  rows %v counts %v omitted %d",
				harness.DayKey(want), rows(d), d.GetCounts(), d.GetOmitted(), rows(single), single.GetCounts(), single.GetOmitted())
		}
	}
}

// AC-2: with tasks on several days of the current week, an unfinished task from Monday and tasks
// completed on Wednesday (one of them planned Monday), the week's views (Monday to Sunday) list
// each day exactly as Day's view of that date, in the same order: Monday's unfinished task under
// Monday (not carried) and under today (carried, Thursday here), the completed tasks under
// Wednesday. The period's counts count every task once (a carried task isn't counted again on its
// own day; a task completed on another day than its own once).
func TestAC2_WeekListsEachDayLikeDay(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	add(t, c, "Mon open", mon)
	monDone := add(t, c, "Mon done on Wed", mon)
	add(t, c, "Tue one", tue)
	add(t, c, "Wed one", wed)
	wedDone := add(t, c, "Wed done", wed)
	add(t, c, "Thu one", thu)
	add(t, c, "Fri one", fri)
	add(t, c, "Sun one", plus(mon, 6))
	clock.Set(harness.Now.AddDate(0, 0, 1)) // Wednesday
	harness.Complete(t, c, seed, monDone)
	harness.Complete(t, c, seed, wedDone)
	clock.Set(harness.Now.AddDate(0, 0, 2)) // Thursday: today

	v := week(t, c, mon)
	wantDaysLikeDay(t, c, v, mon, 7)

	monday := section(t, v, mon)
	if dt := must(t, monday, "Mon open"); dt.GetCarriedOver() {
		t.Error("Monday: \"Mon open\" is carried over on its own day")
	}
	if dt := must(t, section(t, v, thu), "Mon open"); !dt.GetCarriedOver() {
		t.Error("today (Thursday): \"Mon open\" isn't carried over")
	}
	if dt := find(section(t, v, fri), "Mon open"); dt != nil {
		t.Error("Friday lists \"Mon open\": nothing carries into a day other than today")
	}
	wednesday := section(t, v, wed)
	for _, title := range []string{"Mon done on Wed", "Wed done"} {
		harness.WantPhase(t, "Wednesday", must(t, wednesday, title).GetTask(), dayplanv1.Phase_PHASE_DONE)
	}

	// Open: Mon open, Tue one, Wed one, Thu one, Fri one, Sun one (the carried ones once); done:
	// the two completed tasks, once each.
	counts := v.GetCounts()
	if counts.GetOpen() != 6 || counts.GetInProgress() != 0 || counts.GetDone() != 2 {
		t.Errorf("the week's counts = %d open · %d in progress · %d done, want 6 · 0 · 2", counts.GetOpen(), counts.GetInProgress(), counts.GetDone())
	}
}

// AC-2 (edge: a week across two years): the week of Monday 28 December 2026 holds 28 December to
// 3 January 2027, each day as Day's view of that date.
func TestAC2_AWeekAcrossTwoYears(t *testing.T) {
	c := harness.NewClient(t)
	from := &date.Date{Year: 2026, Month: 12, Day: 28}
	add(t, c, "New Year's Eve", &date.Date{Year: 2026, Month: 12, Day: 31})
	add(t, c, "Second of January", &date.Date{Year: 2027, Month: 1, Day: 2})

	v := week(t, c, from)
	wantDaysLikeDay(t, c, v, from, 7)
	wantRows(t, "31 December", section(t, v, &date.Date{Year: 2026, Month: 12, Day: 31}), "New Year's Eve")
	wantRows(t, "2 January", section(t, v, &date.Date{Year: 2027, Month: 1, Day: 2}), "Second of January")
}

// AC-2/AC-14 (API contract): a period view asks for 1..7 days (WatchDays) or 1..42 days
// (WatchDayCounts) from a possible date, ending no later than 9999-12-31; anything else is
// INVALID_ARGUMENT. The bounds themselves are accepted.
func TestAC2_PeriodViewBounds(t *testing.T) {
	c := harness.NewClient(t)
	feb30 := &date.Date{Year: 2026, Month: 2, Day: 30}
	for _, tc := range []struct {
		name  string
		from  *date.Date
		count int32
	}{
		{"no from", nil, 7},
		{"February 30", feb30, 7},
		{"month 13", &date.Date{Year: 2026, Month: 13, Day: 1}, 7},
		{"no days", tue, 0},
		{"8 days", tue, 8},
		{"past 9999-12-31", &date.Date{Year: 9999, Month: 12, Day: 28}, 7},
	} {
		harness.WantCode(t, "WatchDays: "+tc.name, harness.WatchDays(t, c, tc.from, tc.count).Err(), connect.CodeInvalidArgument)
	}
	for _, tc := range []struct {
		name  string
		from  *date.Date
		count int32
	}{
		{"no from", nil, 42},
		{"February 30", feb30, 42},
		{"no days", tue, 0},
		{"43 days", tue, 43},
		{"past 9999-12-31", &date.Date{Year: 9999, Month: 12, Day: 1}, 42},
	} {
		harness.WantCode(t, "WatchDayCounts: "+tc.name, harness.WatchDayCounts(t, c, tc.from, tc.count).Err(), connect.CodeInvalidArgument)
	}

	// The bounds: 1 and 7 days, 1 and 42 days, a period ending on 9999-12-31.
	for _, n := range []int32{1, 7} {
		if v := harness.WatchDays(t, c, tue, n).Next(t); len(v.GetDays()) != int(n) {
			t.Errorf("WatchDays(%d): %d days", n, len(v.GetDays()))
		}
	}
	if v := harness.WatchDays(t, c, &date.Date{Year: 9999, Month: 12, Day: 25}, 7).Next(t); len(v.GetDays()) != 7 {
		t.Errorf("WatchDays up to 9999-12-31: %d days", len(v.GetDays()))
	}
	for _, n := range []int32{1, 42} {
		if v := harness.WatchDayCounts(t, c, tue, n).Next(t); len(v.GetCounts()) != int(n) {
			t.Errorf("WatchDayCounts(%d): %d days", n, len(v.GetCounts()))
		}
	}
}

// AC-11: with the current week's views open, a task another client adds for Thursday appears
// under Thursday without any request from the phone, and Thursday's counts and the week's go up
// by one; a task added for next week changes nothing shown (the next views still match Day's).
func TestAC11_WeekIsLive(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Thu first", thu)
	w := harness.WatchDays(t, c, mon, 7)
	first := w.Next(t)
	wantRows(t, "Thursday at first", section(t, first, thu), "Thu first")
	before := first.GetCounts().GetOpen()

	harness.Add(t, c, other, "Next week from the Mac", nextMon)
	harness.Add(t, c, other, "Thursday from the Mac", thu)
	v := untilDays(t, w, "the other client's task under Thursday", func(v *dayplanv1.WatchDaysResponse) bool {
		return find(section(t, v, thu), "Thursday from the Mac") != nil
	})
	thursday := section(t, v, thu)
	wantRows(t, "Thursday after the sync", thursday, "Thu first", "Thursday from the Mac")
	if got := unfinished(thursday.GetCounts()); got != 2 {
		t.Errorf("Thursday's unfinished count = %d, want 2", got)
	}
	if got := v.GetCounts().GetOpen(); got != before+1 {
		t.Errorf("the week's open count = %d, want %d", got, before+1)
	}
	for _, d := range v.GetDays() {
		if find(d, "Next week from the Mac") != nil {
			t.Errorf("%s lists next week's task", harness.DayKey(d.GetDay()))
		}
	}
}

// AC-11 (edge: midnight): with the current week's views open, midnight from Tuesday to Wednesday
// moves the carry-over: Tuesday's unfinished task now also shows, carried, under Wednesday (the new
// today), and no longer carried under Tuesday's own section.
func TestAC11_MidnightMovesTodayInTheWeek(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock, core.WithDayCheck(time.Millisecond))
	add(t, c, "Tue open", tue)
	add(t, c, "Wed own", wed)
	w := harness.WatchDays(t, c, mon, 7)
	before := w.Next(t)
	wantRows(t, "Wednesday before midnight", section(t, before, wed), "Wed own")

	clock.Set(time.Date(2026, 12, 2, 0, 0, 1, 0, time.Local))
	after := untilDays(t, w, "the week rebuilt at midnight", func(v *dayplanv1.WatchDaysResponse) bool {
		return find(section(t, v, wed), "Tue open") != nil
	})
	if !must(t, section(t, after, wed), "Tue open").GetCarriedOver() {
		t.Error("after midnight: \"Tue open\" isn't carried over into the new today")
	}
	if must(t, section(t, after, tue), "Tue open").GetCarriedOver() {
		t.Error("after midnight: \"Tue open\" is carried over on its own day")
	}
}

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

package androidgestures_test

import (
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-2 (core part): the view of tomorrow lists only tomorrow's planned tasks (nothing carried,
// none of today's); the view of yesterday lists yesterday's planned tasks plus the tasks completed
// yesterday (one planned three days ago), in (day, rank) order, none carried over. Each view is
// for the day asked.
func TestAC2_ViewsOfTomorrowAndYesterday(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	add(t, c, "Today task", nil)
	add(t, c, "Tomorrow task", harness.DayOffset(1))
	add(t, c, "Three days ago open", harness.DayOffset(-3))
	doneYesterdayFromEarlier := add(t, c, "Three days ago, done yesterday", harness.DayOffset(-3))
	add(t, c, "Yesterday open", harness.DayOffset(-1))
	doneYesterday := add(t, c, "Yesterday done", harness.DayOffset(-1))
	doneToday := add(t, c, "Yesterday, done today", harness.DayOffset(-1))
	clock.Set(harness.Now.AddDate(0, 0, -1))
	harness.Complete(t, c, seed, doneYesterdayFromEarlier)
	harness.Complete(t, c, seed, doneYesterday)
	clock.Set(harness.Now)
	harness.Complete(t, c, seed, doneToday)

	tomorrow := view(t, c, harness.DayOffset(1))
	wantViewDay(t, "tomorrow", tomorrow, harness.DayOffset(1))
	wantRows(t, "tomorrow", tomorrow, "Tomorrow task")

	yesterday := view(t, c, harness.DayOffset(-1))
	wantViewDay(t, "yesterday", yesterday, harness.DayOffset(-1))
	wantRows(t, "yesterday", yesterday, "Three days ago, done yesterday", "Yesterday open", "Yesterday done", "Yesterday, done today")
	for _, dt := range yesterday.GetTasks() {
		if dt.GetCarriedOver() {
			t.Errorf("yesterday: %q is carried over, want nothing carried into a day other than today", dt.GetTask().GetTitle())
		}
	}
}

// AC-6: an unfinished task planned yesterday is not listed on tomorrow, is listed carried over on
// today, and is listed on yesterday as its own day (not carried over).
func TestAC6_NothingCarriesIntoOtherDays(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Yesterday open", harness.DayOffset(-1))
	add(t, c, "Tomorrow own", harness.DayOffset(1))

	tomorrow := view(t, c, harness.DayOffset(1))
	wantViewDay(t, "tomorrow", tomorrow, harness.DayOffset(1))
	wantRows(t, "tomorrow", tomorrow, "Tomorrow own")

	today := view(t, c, harness.Today)
	wantViewDay(t, "today", today, harness.Today)
	if !must(t, today, "Yesterday open").GetCarriedOver() {
		t.Error("today: \"Yesterday open\" isn't carried over")
	}
	// Today asked by its date is the same view as today asked with no day.
	if got, want := rows(today), rows(view(t, c, nil)); !slices.Equal(got, want) {
		t.Errorf("today by date = %v, today with no day = %v: want the same view", got, want)
	}

	yesterday := view(t, c, harness.DayOffset(-1))
	wantViewDay(t, "yesterday", yesterday, harness.DayOffset(-1))
	wantRows(t, "yesterday", yesterday, "Yesterday open")
	if must(t, yesterday, "Yesterday open").GetCarriedOver() {
		t.Error("yesterday: \"Yesterday open\" is carried over on its own day")
	}
}

// AC-7: with tomorrow's view open, a task for tomorrow added by another client appears in it
// without any request from the phone; a task another client adds for today doesn't.
func TestAC7_OtherDaysAreLive(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Tomorrow first", harness.DayOffset(1))
	w := harness.WatchDayOn(t, c, harness.DayOffset(1))
	first := w.Next(t)
	wantViewDay(t, "the first view", first, harness.DayOffset(1))
	wantRows(t, "the first view", first, "Tomorrow first")

	harness.Add(t, c, other, "Today from the Mac", nil)
	harness.Add(t, c, other, "Tomorrow from the Mac", harness.DayOffset(1))
	v := until(t, w, "the other client's task", func(v *dayplanv1.WatchDayResponse) bool { return find(v, "Tomorrow from the Mac") != nil })
	wantViewDay(t, "the live view", v, harness.DayOffset(1))
	wantRows(t, "the live view", v, "Tomorrow first", "Tomorrow from the Mac")
}

// AC-8 (core part): on tomorrow, a task the phone adds for tomorrow ends tomorrow's view, and a
// status change of a tomorrow task is saved and shows in tomorrow's view.
func TestAC8_OtherDaysAreEditable(t *testing.T) {
	c := harness.NewClient(t)
	first := add(t, c, "Tomorrow one", harness.DayOffset(1))
	add(t, c, "Tomorrow two", harness.DayOffset(1))
	w := harness.WatchDayOn(t, c, harness.DayOffset(1))
	wantRows(t, "before", w.Next(t), "Tomorrow one", "Tomorrow two")

	added := harness.Add(t, c, phone, "Buy milk", harness.DayOffset(1))
	harness.WantDay(t, "the added task", added, harness.DayOffset(1))
	v := until(t, w, "the added task", func(v *dayplanv1.WatchDayResponse) bool { return find(v, "Buy milk") != nil })
	wantRows(t, "after the add", v, "Tomorrow one", "Tomorrow two", "Buy milk")

	harness.Start(t, c, phone, first)
	v = until(t, w, "the started task", func(v *dayplanv1.WatchDayResponse) bool {
		return must(t, v, "Tomorrow one").GetTask().GetPhase() == dayplanv1.Phase_PHASE_DOING
	})
	wantRows(t, "after the status change", v, "Tomorrow one", "Tomorrow two", "Buy milk")
	harness.WantPhase(t, "stored", harness.All(t, c).Task(t, first), dayplanv1.Phase_PHASE_DOING)
}

// AC-1/AC-2 (edge: midnight): a view asked for a fixed day stays on that date when midnight
// passes, even as it becomes today: it is rebuilt with today's carry-over (an open task of the old
// today now carries into it); the view with no day follows the new today.
func TestAC2_AFixedDayStaysAcrossMidnight(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock, core.WithDayCheck(time.Millisecond))
	add(t, c, "Today open", nil)
	add(t, c, "Tomorrow own", harness.DayOffset(1))
	fixed := harness.WatchDayOn(t, c, harness.DayOffset(1))
	followed := harness.WatchDayOn(t, c, nil)
	before := fixed.Next(t)
	wantRows(t, "tomorrow before midnight", before, "Tomorrow own")
	wantViewDay(t, "today before midnight", followed.Next(t), harness.Today)

	clock.Set(time.Date(2026, 12, 2, 0, 0, 1, 0, time.Local))
	after := until(t, fixed, "the fixed day's view rebuilt at midnight", func(v *dayplanv1.WatchDayResponse) bool { return find(v, "Today open") != nil })
	wantViewDay(t, "the fixed day after midnight", after, harness.DayOffset(1))
	wantRows(t, "the fixed day after midnight", after, "Today open", "Tomorrow own")
	if !must(t, after, "Today open").GetCarriedOver() {
		t.Error("after midnight: \"Today open\" isn't carried over into the new today")
	}
	next := until(t, followed, "the followed view on the new day", func(v *dayplanv1.WatchDayResponse) bool {
		return harness.SameDay(v.GetDay(), harness.DayOffset(1))
	})
	wantRows(t, "the followed view after midnight", next, "Today open", "Tomorrow own")
}

// AC-2 (API contract): an impossible day (February 30, month 13) is INVALID_ARGUMENT; a view asked
// with no day is today's.
func TestAC2_WatchDayDates(t *testing.T) {
	c := harness.NewClient(t)
	for _, d := range []*date.Date{{Year: 2026, Month: 2, Day: 30}, {Year: 2026, Month: 13, Day: 1}, {Year: 0, Month: 1, Day: 1}} {
		err := harness.WatchDayOn(t, c, d).Err()
		harness.WantCode(t, "WatchDay("+harness.DayKey(d)+")", err, connect.CodeInvalidArgument)
	}
	wantViewDay(t, "no day", view(t, c, nil), harness.Today)
}

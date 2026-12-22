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

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// grid is the first day of December 2026's month grid (Monday 30 November): 42 days from it cover
// the month in whole Monday-first weeks. index returns a day's place in the grid.
var grid = mon

func index(d *date.Date) int {
	for i := range 42 {
		if harness.SameDay(plus(grid, i), d) {
			return i
		}
	}
	panic("not in the grid: " + harness.DayKey(d))
}

// AC-14: with today's 2 open tasks of its own and 1 carried over, a day next week with 2 open, 1
// in progress and 1 completed task, and an empty day, the grid's counts mark today 3 and next
// week's day 3 (open + in progress), and nothing on the empty day; every day's counts equal Day's
// view counts of that date. When another client adds a task to the empty day, its counts read 1
// without any request from the phone.
func TestAC14_MonthCellsCountUnfinishedTasks(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Carried", mon)
	add(t, c, "Today one", tue)
	add(t, c, "Today two", tue)
	add(t, c, "Next one", nextTue)
	add(t, c, "Next two", nextTue)
	harness.Start(t, c, seed, add(t, c, "Next doing", nextTue))
	harness.Complete(t, c, seed, add(t, c, "Next done", nextTue))
	empty := nextThu

	w := harness.WatchDayCounts(t, c, grid, 42)
	first := w.Next(t)
	if !harness.SameDay(first.GetFrom(), grid) {
		t.Errorf("the counts' from = %s, want %s", harness.DayKey(first.GetFrom()), harness.DayKey(grid))
	}
	if len(first.GetCounts()) != 42 {
		t.Fatalf("the counts hold %d days, want 42", len(first.GetCounts()))
	}
	for i, got := range first.GetCounts() {
		if want := view(t, c, plus(grid, i)).GetCounts(); !proto.Equal(got, want) {
			t.Errorf("%s: counts %v, want Day's %v", harness.DayKey(plus(grid, i)), got, want)
		}
	}
	if got := unfinished(first.GetCounts()[index(tue)]); got != 3 {
		t.Errorf("today's unfinished count = %d, want 3 (2 own + 1 carried)", got)
	}
	next := first.GetCounts()[index(nextTue)]
	if got := unfinished(next); got != 3 {
		t.Errorf("next Tuesday's unfinished count = %d, want 3 (2 open + 1 in progress)", got)
	}
	if next.GetInProgress() != 1 {
		t.Errorf("next Tuesday's in-progress count = %d, want 1", next.GetInProgress())
	}
	if got := first.GetCounts()[index(empty)]; unfinished(got) != 0 || got.GetDone() != 0 {
		t.Errorf("the empty day's counts = %v, want none", got)
	}

	harness.Add(t, c, other, "From the Mac", empty)
	v := untilCounts(t, w, "the other client's task counted", func(v *dayplanv1.WatchDayCountsResponse) bool {
		return unfinished(v.GetCounts()[index(empty)]) == 1
	})
	if got := unfinished(v.GetCounts()[index(tue)]); got != 3 {
		t.Errorf("today's unfinished count after the sync = %d, want 3", got)
	}
}

// AC-17: with today's A, B and Z on the 30th, A dropped on the 30th's cell (no row, no parent)
// leaves today and lands at the end of the 30th: Z, A. The grid's counts follow without any
// request: the 30th's goes up by one and today's down by one.
func TestAC17_ADropOnAMonthCellLandsAtTheEndOfThatDay(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", tue)
	add(t, c, "B", tue)
	the30th := &date.Date{Year: 2026, Month: 12, Day: 30}
	add(t, c, "Z", the30th)
	w := harness.WatchDayCounts(t, c, grid, 42)
	first := w.Next(t)
	if unfinished(first.GetCounts()[index(tue)]) != 2 || unfinished(first.GetCounts()[index(the30th)]) != 1 {
		t.Fatalf("fixture: counts today %v, the 30th %v", first.GetCounts()[index(tue)], first.GetCounts()[index(the30th)])
	}

	res := drop(t, c, dropReq{id: a, day: the30th})
	wantRows(t, "the 30th after the drop", view(t, c, the30th), "Z", "A")
	wantRows(t, "today after the drop", view(t, c, tue), "B")
	harness.WantDay(t, "A", harness.All(t, c).Task(t, a), the30th)

	v := untilCounts(t, w, "the counts at the drop's revision", func(v *dayplanv1.WatchDayCountsResponse) bool { return v.GetRevision() >= res.GetRevision() })
	if got := unfinished(v.GetCounts()[index(the30th)]); got != 2 {
		t.Errorf("the 30th's unfinished count = %d, want 2", got)
	}
	if got := unfinished(v.GetCounts()[index(tue)]); got != 1 {
		t.Errorf("today's unfinished count = %d, want 1", got)
	}
}

// AC-17: a completed task can't be dropped on another day's cell (FAILED_PRECONDITION, nothing
// changes); a drop on the task's own day's cell when it is already last there changes nothing (the
// phone sends none for the shown day's cell: JVM CalendarAcceptanceTest).
func TestAC17_RefusedAndNoopCellDrops(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "A", tue)
	b := add(t, c, "B", tue)
	k := add(t, c, "K", tue)
	harness.Complete(t, c, seed, k)
	the30th := &date.Date{Year: 2026, Month: 12, Day: 30}
	z := add(t, c, "Z", the30th)

	wantRefused(t, c, "a completed task on the 30th's cell", dropReq{id: k, day: the30th}, connect.CodeFailedPrecondition)
	wantNoop(t, c, "Z on its own day's cell (already last)", dropReq{id: z, day: the30th})

	// The control: an open task on the 30th's cell lands.
	drop(t, c, dropReq{id: b, day: the30th})
	wantRows(t, "the 30th after the control drop", view(t, c, the30th), "Z", "B")
}

// AC-18: "Move to day…" (a drop with no row and no parent on the picked day) moves open T with its
// subtask T1 to the end of the 24th (after Y), and T leaves today's list.
func TestAC18_MoveToDayMovesTheTaskWithItsSubtasks(t *testing.T) {
	c := harness.NewClient(t)
	tt := add(t, c, "T", tue)
	t1 := sub(t, c, "T1", tt)
	add(t, c, "U", tue)
	the24th := &date.Date{Year: 2026, Month: 12, Day: 24}
	add(t, c, "Y", the24th)
	wantFixture(t, "today before", view(t, c, tue), "T", "T1", "U")

	drop(t, c, dropReq{id: tt, day: the24th})
	wantRows(t, "the 24th after the move", view(t, c, the24th), "Y", "T", "T1")
	wantRows(t, "today after the move", view(t, c, tue), "U")
	all := harness.All(t, c)
	harness.WantDay(t, "T", all.Task(t, tt), the24th)
	harness.WantDay(t, "T1", all.Task(t, t1), the24th)
}

// AC-18: a subtask moved with "Move to day…" is top-level and last on the picked day; its parent
// keeps its other subtasks.
func TestAC18_MoveToDayUnnestsASubtask(t *testing.T) {
	c := harness.NewClient(t)
	s := add(t, c, "S", tue)
	s1 := sub(t, c, "S1", s)
	sub(t, c, "S2", s)
	the24th := &date.Date{Year: 2026, Month: 12, Day: 24}
	add(t, c, "Y", the24th)

	drop(t, c, dropReq{id: s1, day: the24th})
	wantTitles(t, "the 24th after the move", view(t, c, the24th), "Y", "S1")
	wantSubs(t, "today after the move", view(t, c, tue), "S", "S2")
	stored := harness.All(t, c).Task(t, s1)
	if stored.GetParentId() != "" {
		t.Errorf("S1's stored parent = %q, want none (top-level)", stored.GetParentId())
	}
	harness.WantDay(t, "S1", stored, the24th)
}

// AC-18: a "Move to day…" that races a sync completing the task is refused (FAILED_PRECONDITION,
// nothing changes); picking the task's own day where it is already last changes nothing (the
// phone sends nothing for its own day: JVM CalendarAcceptanceTest).
func TestAC18_MoveToDayOfACompletedTaskOrItsOwnDay(t *testing.T) {
	c := harness.NewClient(t)
	k := add(t, c, "K", tue)
	q := add(t, c, "Q", tue)
	the24th := &date.Date{Year: 2026, Month: 12, Day: 24}
	harness.Complete(t, c, other, k)

	wantRefused(t, c, "a completed task moved to the 24th", dropReq{id: k, day: the24th}, connect.CodeFailedPrecondition)
	harness.WantDay(t, "K after the refusal", harness.All(t, c).Task(t, k), tue)
	wantNoop(t, c, "Q moved to its own day (already last)", dropReq{id: q, day: tue})

	// The control: the open Q moved to the 24th lands.
	drop(t, c, dropReq{id: q, day: the24th})
	wantRows(t, "the 24th after the control move", view(t, c, the24th), "Q")
}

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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Every drop below is the one the phone sends for the gesture in the AC: the drop point's visible
// rows (above, below) and parent in the view of the target day, or no row and no parent for a
// drop on a day's heading or empty area (the end of that day).

// AC-6: next week, A dropped between C and D in Wednesday's section reads Wednesday C, A, D and
// Monday B, in the same message of the week's views (never half applied: one new revision), and
// the same after a restart of the app.
func TestAC6_DragAcrossDaysInTheWeek(t *testing.T) {
	stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := stack.Client()
	a := add(t, c, "A", nextMon)
	add(t, c, "B", nextMon)
	cc := add(t, c, "C", nextWed)
	d := add(t, c, "D", nextWed)
	w := harness.WatchDays(t, c, nextMon, 7)
	first := w.Next(t)
	wantFixture(t, "Monday before", section(t, first, nextMon), "A", "B")
	wantFixture(t, "Wednesday before", section(t, first, nextWed), "C", "D")

	res := drop(t, c, dropReq{id: a, day: nextWed, above: cc, below: d})
	if res.GetRevision() <= first.GetRevision() {
		t.Errorf("revision after the drop = %d, want > %d", res.GetRevision(), first.GetRevision())
	}
	v := untilDays(t, w, "the week at the drop's revision", func(v *dayplanv1.WatchDaysResponse) bool { return v.GetRevision() >= res.GetRevision() })
	wantRows(t, "Wednesday after the drop", section(t, v, nextWed), "C", "A", "D")
	wantRows(t, "Monday after the drop", section(t, v, nextMon), "B")
	harness.WantDay(t, "A", harness.All(t, c).Task(t, a), nextWed)

	c = stack.Restart(t)
	v = week(t, c, nextMon)
	wantRows(t, "Wednesday after a restart", section(t, v, nextWed), "C", "A", "D")
	wantRows(t, "Monday after a restart", section(t, v, nextMon), "B")
}

// AC-6 (the current week): Monday's A and B are unfinished, so they also show carried under today
// (Tuesday). A dropped between C and D on Wednesday reads Wednesday C, A, D; Monday and today's
// carried block keep only B.
func TestAC6_DragAcrossDaysOfTheCurrentWeek(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", mon)
	add(t, c, "B", mon)
	cc := add(t, c, "C", wed)
	d := add(t, c, "D", wed)
	before := week(t, c, mon)
	wantFixture(t, "Monday before", section(t, before, mon), "A", "B")
	wantFixture(t, "today before", section(t, before, tue), "A", "B")

	drop(t, c, dropReq{id: a, day: wed, above: cc, below: d})
	v := week(t, c, mon)
	wantRows(t, "Wednesday after the drop", section(t, v, wed), "C", "A", "D")
	wantRows(t, "Monday after the drop", section(t, v, mon), "B")
	wantRows(t, "today after the drop", section(t, v, tue), "B")
	if must(t, section(t, v, wed), "A").GetCarriedOver() {
		t.Error("A is carried over on Wednesday")
	}
}

// AC-6 (edge: a past day): a drop into a past day is allowed (Mac parity): today's T dropped
// between Monday's A and B reads Monday A, T, B; T is Monday's, and, unfinished, it carries into
// today.
func TestAC6_ADropIntoAPastDayCarriesIntoToday(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", mon)
	b := add(t, c, "B", mon)
	tt := add(t, c, "T", tue)
	wantFixture(t, "Monday before", view(t, c, mon), "A", "B")

	drop(t, c, dropReq{id: tt, day: mon, above: a, below: b})
	v := week(t, c, mon)
	wantRows(t, "Monday after the drop", section(t, v, mon), "A", "T", "B")
	harness.WantDay(t, "T", harness.All(t, c).Task(t, tt), mon)
	if !must(t, section(t, v, tue), "T").GetCarriedOver() {
		t.Error("today: T isn't carried over from Monday")
	}
}

// AC-7: next week, X dropped on Thursday's empty area (no row, no parent) is Thursday's only task;
// Y dropped on Friday's heading lands at the end of Friday: E, Y. Dropping Y on Friday's heading
// again (already last) changes nothing.
func TestAC7_ADropOnAnEmptyDayOrAHeadingLandsAtTheEnd(t *testing.T) {
	c := harness.NewClient(t)
	x := add(t, c, "X", nextMon)
	y := add(t, c, "Y", nextMon)
	add(t, c, "E", nextFri)
	before := week(t, c, nextMon)
	wantFixture(t, "Thursday before", section(t, before, nextThu))
	wantFixture(t, "Friday before", section(t, before, nextFri), "E")

	drop(t, c, dropReq{id: x, day: nextThu})
	v := week(t, c, nextMon)
	wantRows(t, "Thursday after the drop on its empty area", section(t, v, nextThu), "X")
	harness.WantDay(t, "X", harness.All(t, c).Task(t, x), nextThu)

	drop(t, c, dropReq{id: y, day: nextFri})
	v = week(t, c, nextMon)
	wantRows(t, "Friday after the drop on its heading", section(t, v, nextFri), "E", "Y")
	wantRows(t, "Monday after both drops", section(t, v, nextMon))

	wantNoop(t, c, "Y dropped on Friday's heading again (already last)", dropReq{id: y, day: nextFri})
}

// AC-8: A with subtasks A1, A2 on Monday dropped on Wednesday's heading moves as a block: A, A1,
// A2 are all on Wednesday (stored and listed) and Monday lists none of them.
func TestAC8_ACrossDayDropCarriesSubtasks(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nextMon)
	a1 := sub(t, c, "A1", a)
	a2 := sub(t, c, "A2", a)
	add(t, c, "W", nextWed)
	wantFixture(t, "Monday before", view(t, c, nextMon), "A", "A1", "A2")

	drop(t, c, dropReq{id: a, day: nextWed})
	v := week(t, c, nextMon)
	wantRows(t, "Wednesday after the drop", section(t, v, nextWed), "W", "A", "A1", "A2")
	wantRows(t, "Monday after the drop", section(t, v, nextMon))
	all := harness.All(t, c)
	for _, id := range []string{a, a1, a2} {
		harness.WantDay(t, "the moved block", all.Task(t, id), nextWed)
	}
	if got := all.Task(t, a1).GetParentId(); got != a {
		t.Errorf("A1's parent = %q, want A", got)
	}
}

// AC-8: B1 (B's subtask, Monday) dropped in a top-level gap of Tuesday (between T1 and T2) is a
// top-level task on Tuesday there, and B has no subtasks left.
func TestAC8_ASubtaskDroppedInAnotherDaysTopLevelGapLeavesItsParent(t *testing.T) {
	c := harness.NewClient(t)
	b := add(t, c, "B", nextMon)
	b1 := sub(t, c, "B1", b)
	t1 := add(t, c, "T1", nextTue)
	t2 := add(t, c, "T2", nextTue)
	wantFixture(t, "Monday before", view(t, c, nextMon), "B", "B1")

	drop(t, c, dropReq{id: b1, day: nextTue, above: t1, below: t2})
	v := week(t, c, nextMon)
	wantRows(t, "Tuesday after the drop", section(t, v, nextTue), "T1", "B1", "T2")
	wantSubs(t, "Monday after the drop", section(t, v, nextMon), "B")
	stored := harness.All(t, c).Task(t, b1)
	if stored.GetParentId() != "" {
		t.Errorf("B1's stored parent = %q, want none (top-level)", stored.GetParentId())
	}
	harness.WantDay(t, "B1", stored, nextTue)
}

// AC-8 (behaviour: a drop between another parent's subtasks): X from Monday dropped between P's
// subtasks P1 and P2 on Wednesday nests it there, on P's day: P1, X, P2.
func TestAC8_ACrossDayDropBetweenSubtasksNests(t *testing.T) {
	c := harness.NewClient(t)
	x := add(t, c, "X", nextMon)
	p := add(t, c, "P", nextWed)
	p1 := sub(t, c, "P1", p)
	p2 := sub(t, c, "P2", p)

	drop(t, c, dropReq{id: x, day: nextWed, above: p1, below: p2, parent: p})
	v := week(t, c, nextMon)
	wantSubs(t, "Wednesday after the drop", section(t, v, nextWed), "P", "P1", "X", "P2")
	wantRows(t, "Monday after the drop", section(t, v, nextMon))
	stored := harness.All(t, c).Task(t, x)
	if stored.GetParentId() != p {
		t.Errorf("X's stored parent = %q, want P", stored.GetParentId())
	}
	harness.WantDay(t, "X", stored, nextWed)
}

// AC-9: unfinished X from Monday shows under Monday and, carried, under today. Dropped on Friday
// (on its heading, or between Friday's rows: the phone sends the same drop for either copy), X
// shows only under Friday: no longer under Monday, no longer carried into today.
func TestAC9_ACarriedTaskDroppedOnAnotherDayTakesIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  func(x, f string) dropReq
		want []string
	}{
		{"on Friday's heading", func(x, _ string) dropReq { return dropReq{id: x, day: fri} }, []string{"F", "X"}},
		{"above Friday's F", func(x, f string) dropReq { return dropReq{id: x, day: fri, below: f} }, []string{"X", "F"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := harness.NewClient(t)
			x := add(t, c, "X", mon)
			f := add(t, c, "F", fri)
			before := week(t, c, mon)
			wantFixture(t, "Monday before", section(t, before, mon), "X")
			if !must(t, section(t, before, tue), "X").GetCarriedOver() {
				t.Fatal("fixture: X isn't carried into today")
			}

			drop(t, c, tc.req(x, f))
			v := week(t, c, mon)
			wantRows(t, "Friday after the drop", section(t, v, fri), tc.want...)
			if must(t, section(t, v, fri), "X").GetCarriedOver() {
				t.Error("X is carried over on Friday")
			}
			for _, d := range v.GetDays() {
				if !harness.SameDay(d.GetDay(), fri) && find(d, "X") != nil {
					t.Errorf("X still shows under %s", harness.DayKey(d.GetDay()))
				}
			}
			harness.WantDay(t, "X", harness.All(t, c).Task(t, x), fri)
		})
	}
}

// AC-9: a completed task can't be dropped on another day (FAILED_PRECONDITION, nothing changes):
// between another day's rows, on another day's heading, nor on the heading of its completion day
// (today) when it is planned for Monday. Reordered within its own day it lands (the control).
func TestAC9_ACompletedTaskStaysOnItsDay(t *testing.T) {
	c := harness.NewClient(t)
	k := add(t, c, "K", mon)
	m := add(t, c, "M", mon)
	f := add(t, c, "F", fri)
	harness.Complete(t, c, seed, k)
	wantFixture(t, "Monday before", view(t, c, mon), "K", "M")

	wantRefused(t, c, "K between Friday's rows", dropReq{id: k, day: fri, above: f}, connect.CodeFailedPrecondition)
	wantRefused(t, c, "K on Friday's heading", dropReq{id: k, day: fri}, connect.CodeFailedPrecondition)
	wantRefused(t, c, "K on the heading of today (its completion day)", dropReq{id: k, day: tue}, connect.CodeFailedPrecondition)
	harness.WantDay(t, "K after the refusals", harness.All(t, c).Task(t, k), mon)

	drop(t, c, dropReq{id: k, day: mon, above: m})
	wantRows(t, "Monday after the control reorder", view(t, c, mon), "M", "K")
	harness.WantDay(t, "K after the control reorder", harness.All(t, c).Task(t, k), mon)
}

// AC-12: a cross-day drop against a day a sync changed meanwhile is refused (FAILED_PRECONDITION)
// and nothing changes: D, the row below the point on Wednesday, was moved to Thursday by another
// client. A drop against the latest list lands (the control).
func TestAC12_AStaleCrossDayDropIsRefused(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nextMon)
	cc := add(t, c, "C", nextWed)
	d := add(t, c, "D", nextWed)
	harness.Move(t, c, other, d, nextThu, "", "")

	wantRefused(t, c, "A between C and D after D moved", dropReq{id: a, day: nextWed, above: cc, below: d}, connect.CodeFailedPrecondition)

	drop(t, c, dropReq{id: a, day: nextWed, above: cc})
	wantRows(t, "Wednesday after the fresh drop", view(t, c, nextWed), "C", "A")
}

// AC-12 (edge: the dragged task deleted by a sync during the drag): a cross-day drop or a drop at
// the end of a day of a deleted task is NOT_FOUND (the phone ends the drag silently) and nothing
// changes.
func TestAC12_ACrossDayDropOfADeletedTaskIsNotFound(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nextMon)
	cc := add(t, c, "C", nextWed)
	harness.Remove(t, c, other, a)
	wantRefused(t, c, "a deleted task between rows", dropReq{id: a, day: nextWed, above: cc}, connect.CodeNotFound)
	wantRefused(t, c, "a deleted task at the end of a day", dropReq{id: a, day: nextWed}, connect.CodeNotFound)
}

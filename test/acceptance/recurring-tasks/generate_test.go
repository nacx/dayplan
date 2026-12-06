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

package recurringtasks_test

import (
	"slices"
	"testing"

	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/genproto/googleapis/type/dayofweek"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Today (harness.Today) is Tuesday 1 December 2026.

// AC-2: completing the open occurrence of a daily series on today creates an unfinished task on
// today + 1 in the same series (with copies of its subtasks); the response and the change event
// carry exactly the completed task, its subtasks, the new occurrence and its subtasks, and the one
// series row. Completing that occurrence in turn re-sends no earlier task of the series.
func TestAC2_CompletingTheOpenOccurrenceGeneratesTheNextOne(t *testing.T) {
	c := harness.NewClient(t)
	a := repeatTask(t, c, "Stand-up notes", harness.Today, harness.Daily())
	sid := a.GetSeriesId()
	a1 := harness.AddSub(t, c, seed, "Yesterday", a.GetId(), "").GetId()
	a2 := harness.AddSub(t, c, seed, "Today", a.GetId(), "").GetId()

	// complete completes old (with subtasks old1, old2) for client and checks the response and the
	// event; it returns the new occurrence.
	complete := func(what string, old *dayplanv1.Task, oldSubs []string, day *date.Date) *dayplanv1.Task {
		t.Helper()
		w := harness.Watch(t, c)
		res := harness.Complete(t, c, client, old.GetId())
		n := next(t, what+" (response)", res, old)
		harness.WantDay(t, what+": next occurrence", n, day)
		harness.WantPhase(t, what+": next occurrence", n, dayplanv1.Phase_PHASE_TODO)
		subs := harness.TaskIDs(harness.Snapshot{Tasks: res.GetUpserted()}.Children(n.GetId()))
		if len(subs) != len(oldSubs) {
			t.Errorf("%s: next occurrence has %d subtasks in the response, want %d", what, len(subs), len(oldSubs))
		}
		want := append(append([]string{old.GetId(), n.GetId()}, oldSubs...), subs...)
		harness.WantIDs(t, what+": response upserted", harness.TaskIDs(res.GetUpserted()), want)
		wantSeries(t, what+": response", res, sid, harness.Daily(), nil)
		if len(res.GetSeries()) != 1 {
			t.Errorf("%s: response series = %v, want only %s", what, res.GetSeries(), sid)
		}

		ev := w.At(t, res.GetRevision())
		harness.WantIDs(t, what+": event upserted", harness.TaskIDs(ev.GetUpserted()), want)
		wantSeries(t, what+": event", ev, sid, harness.Daily(), nil)
		if len(ev.GetSeries()) != 1 {
			t.Errorf("%s: event series = %v, want only %s", what, ev.GetSeries(), sid)
		}

		got := all(t, c).Task(t, n.GetId())
		harness.WantDay(t, what+": snapshot", got, day)
		harness.WantPhase(t, what+": snapshot", got, dayplanv1.Phase_PHASE_TODO)
		if got.GetSeriesId() != sid {
			t.Errorf("%s: next occurrence series_id = %q, want %q", what, got.GetSeriesId(), sid)
		}
		return n
	}

	b := complete("first completion", a, []string{a1, a2}, harness.DayOffset(1))
	bSubs := harness.TaskIDs(all(t, c).Children(b.GetId()))
	complete("second completion", b, bSubs, harness.DayOffset(2))
}

// AC-2: setting a waiting status on the open occurrence (task statuses, #43) generates nothing;
// setting Done through SetPhase completes it like CompleteTask, so the response carries the next
// occurrence on today + 1 and the series.
func TestAC2_SetPhaseDoneGeneratesTheNextOne(t *testing.T) {
	c := harness.NewClient(t)
	a := repeatTask(t, c, "Stand-up notes", harness.Today, harness.Daily())
	sid := a.GetSeriesId()

	waiting := harness.SetPhase(t, c, client, a.GetId(), dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK)
	noNext(t, "waiting for feedback", waiting, a)
	if got := members(all(t, c), sid); len(got) != 1 {
		t.Errorf("after a waiting status: series %s has tasks %v, want only %s", sid, got, a.GetId())
	}

	done := harness.SetPhase(t, c, client, a.GetId(), dayplanv1.Phase_PHASE_DONE)
	n := next(t, "done (response)", done, a)
	harness.WantDay(t, "done: next occurrence", n, harness.DayOffset(1))
	harness.WantPhase(t, "done: next occurrence", n, dayplanv1.Phase_PHASE_TODO)
	wantSeries(t, "done: response", done, sid, harness.Daily(), nil)
}

// AC-3: completing today an open occurrence carried over from an earlier day puts the next one on
// the first cadence day after today, and no occurrence exists for the cadence days that passed.
func TestAC3_TheNextOccurrenceSkipsAheadPastToday(t *testing.T) {
	tests := []struct {
		name string
		day  *date.Date
		rule *dayplanv1.Recurrence
		want *date.Date
	}{
		{"daily, carried over from three days ago", harness.DayOffset(-3), harness.Daily(), harness.DayOffset(1)},
		{"weekly on Thursday, carried over from last Thursday", harness.DayOffset(-5), harness.Weekly(dayofweek.DayOfWeek_THURSDAY), harness.DayOffset(2)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			o := repeatTask(t, c, "Water plants", tt.day, tt.rule)

			n := next(t, "completing", harness.Complete(t, c, client, o.GetId()), o)
			harness.WantDay(t, "next occurrence", n, tt.want)
			harness.WantIDs(t, "tasks of the series", members(all(t, c), o.GetSeriesId()), []string{o.GetId(), n.GetId()})
		})
	}
}

// AC-4: completing today a "weekly on Mon" open occurrence that is on next Monday puts the next
// one on the Monday a week after it.
func TestAC4_EarlyCompletionGoesPastTheOccurrencesOwnDay(t *testing.T) {
	c := harness.NewClient(t)
	o := repeatTask(t, c, "Weekly review", harness.DayOffset(6), harness.Weekly(dayofweek.DayOfWeek_MONDAY)) // Mon 7 Dec

	n := next(t, "completing", harness.Complete(t, c, client, o.GetId()), o)
	harness.WantDay(t, "next occurrence", n, harness.DayOffset(13)) // Mon 14 Dec
}

// AC-5: for each cadence, given a known anchor (the occurrence's day when the rule is set) and
// completion today, the next occurrence lands on the expected day.
func TestAC5_CadenceDayCalculation(t *testing.T) {
	tests := []struct {
		name string
		day  *date.Date // the anchor and the open occurrence's day
		rule *dayplanv1.Recurrence
		want *date.Date
	}{
		{"daily", harness.Today, harness.Daily(), harness.DayOffset(1)},
		{"weekdays from Tuesday", harness.Today, harness.Weekdays(), harness.DayOffset(1)},
		{"weekdays from Friday skip the weekend", harness.DayOffset(3), harness.Weekdays(), harness.DayOffset(6)},
		{"weekly on Mon and Thu", harness.Today, harness.Weekly(dayofweek.DayOfWeek_MONDAY, dayofweek.DayOfWeek_THURSDAY), harness.DayOffset(2)},
		{"weekly on Sun and Mon", harness.Today, harness.Weekly(dayofweek.DayOfWeek_SUNDAY, dayofweek.DayOfWeek_MONDAY), harness.DayOffset(5)},
		{"every 3 days counted from yesterday", harness.DayOffset(-1), harness.EveryNDays(3), harness.DayOffset(2)},
		{"every 2 weeks from last Tuesday", harness.DayOffset(-7), harness.EveryNWeeks(2), harness.DayOffset(7)},
		{"monthly on day 15", harness.Today, harness.Monthly(15), harness.DayOffset(14)},
		{"monthly on day 31 in a 31-day month", harness.Today, harness.Monthly(31), harness.DayOffset(30)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			o := repeatTask(t, c, "Routine", tt.day, tt.rule)
			n := next(t, "completing", harness.Complete(t, c, client, o.GetId()), o)
			harness.WantDay(t, "next occurrence", n, tt.want)
		})
	}

	// Monthly on day 31 from 31 January 2027: February's last day (28, not a leap year), then 31
	// March (a 31-day month), then 30 April (a 30-day month).
	t.Run("monthly on day 31 across February, a 31-day and a 30-day month", func(t *testing.T) {
		c := harness.NewClient(t)
		o := repeatTask(t, c, "Pay rent", &date.Date{Year: 2027, Month: 1, Day: 31}, harness.Monthly(31))
		for _, want := range []*date.Date{
			{Year: 2027, Month: 2, Day: 28},
			{Year: 2027, Month: 3, Day: 31},
			{Year: 2027, Month: 4, Day: 30},
		} {
			n := next(t, "completing "+harness.DayKey(o.GetDay()), harness.Complete(t, c, client, o.GetId()), o)
			harness.WantDay(t, "after "+harness.DayKey(o.GetDay()), n, want)
			o = n
		}
	})
}

// AC-6: the next occurrence copies the edited title, notes and priority of the open occurrence and
// its two subtasks (same order, notes and priorities, both unfinished), with phase todo and
// postpone_count 0; earlier occurrences are unchanged.
func TestAC6_TheNextOccurrenceCopiesTheTemplate(t *testing.T) {
	c := harness.NewClient(t)
	a := repeatTask(t, c, "Weekly review", harness.Today, harness.Daily())
	b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a) // today + 1
	earlier := all(t, c)
	earlierA := earlier.Task(t, a.GetId())

	harness.SetTitle(t, c, seed, b.GetId(), "Weekly review (Q4)")
	harness.SetNotes(t, c, seed, b.GetId(), "Check the inbox first")
	harness.SetPriority(t, c, seed, b.GetId(), dayplanv1.Priority_PRIORITY_HIGH)
	s1 := harness.AddSub(t, c, seed, "Inbox zero", b.GetId(), "").GetId()
	s2 := harness.AddSub(t, c, seed, "Plan next week", b.GetId(), "").GetId()
	harness.SetNotes(t, c, seed, s2, "Top three")
	harness.SetPriority(t, c, seed, s2, dayplanv1.Priority_PRIORITY_LOW)
	harness.Complete(t, c, seed, s1)

	n := next(t, "completing", harness.Complete(t, c, client, b.GetId()), b)
	s := all(t, c)
	got := s.Task(t, n.GetId())
	if got.GetTitle() != "Weekly review (Q4)" || got.GetNotes() != "Check the inbox first" || got.GetPriority() != dayplanv1.Priority_PRIORITY_HIGH {
		t.Errorf("next occurrence = %q / %q / %s, want the edited title, notes and priority", got.GetTitle(), got.GetNotes(), got.GetPriority())
	}
	harness.WantPhase(t, "next occurrence", got, dayplanv1.Phase_PHASE_TODO)
	if got.GetPostponeCount() != 0 || got.GetParentId() != "" {
		t.Errorf("next occurrence postpone_count = %d, parent = %q, want 0 and top-level", got.GetPostponeCount(), got.GetParentId())
	}
	harness.WantDay(t, "next occurrence", got, harness.DayOffset(2))

	kids := s.Children(n.GetId())
	type sub struct {
		title, notes string
		priority     dayplanv1.Priority
	}
	want := []sub{{"Inbox zero", "", dayplanv1.Priority_PRIORITY_UNSPECIFIED}, {"Plan next week", "Top three", dayplanv1.Priority_PRIORITY_LOW}}
	if len(kids) != len(want) {
		t.Fatalf("next occurrence has subtasks %v, want %v", harness.TaskIDs(kids), want)
	}
	for i, k := range kids {
		if (sub{k.GetTitle(), k.GetNotes(), k.GetPriority()}) != want[i] {
			t.Errorf("subtask %d = %q / %q / %s, want %v", i, k.GetTitle(), k.GetNotes(), k.GetPriority(), want[i])
		}
		harness.WantPhase(t, "copied subtask", k, dayplanv1.Phase_PHASE_TODO)
		harness.WantDay(t, "copied subtask", k, harness.DayOffset(2))
		if k.GetId() == s1 || k.GetId() == s2 {
			t.Errorf("subtask %q of the next occurrence is the old subtask itself, want a copy", k.GetTitle())
		}
	}

	if got := s.Task(t, a.GetId()); !proto.Equal(got, earlierA) {
		t.Errorf("earlier occurrence changed:\ngot  %v\nwant %v", got, earlierA)
	}
	if got := harness.TaskIDs(s.Children(b.GetId())); !slices.Equal(got, []string{s1, s2}) {
		t.Errorf("completed occurrence's subtasks = %v, want its own %v", got, []string{s1, s2})
	}
}

// AC-7: the next occurrence of O (blocked by X, depends on Y) is blocked by X and depends on Y,
// while Z, blocked by O, is still blocked by O only; O keeps all its links.
func TestAC7_TheNextOccurrenceCopiesOutgoingLinks(t *testing.T) {
	c := harness.NewClient(t)
	o := repeatTask(t, c, "Deploy", harness.Today, harness.Daily())
	x := harness.Add(t, c, seed, "Get approval", nil).GetId()
	y := harness.Add(t, c, seed, "Write release notes", nil).GetId()
	z := harness.Add(t, c, seed, "Announce", nil).GetId()
	harness.Link(t, c, seed, o.GetId(), x, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, c, seed, o.GetId(), y, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	harness.Link(t, c, seed, z, o.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)

	n := next(t, "completing O", harness.Complete(t, c, client, o.GetId()), o)
	s := all(t, c)
	nid := n.GetId()
	harness.WantLinks(t, "next occurrence", s.Task(t, nid), map[string]dayplanv1.LinkRole{
		x: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY,
		y: dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON,
	})
	if !s.Task(t, nid).GetBlocked() {
		t.Error("next occurrence: not blocked, want blocked by the unfinished X")
	}
	harness.WantLinks(t, "Z", s.Task(t, z), map[string]dayplanv1.LinkRole{o.GetId(): dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY})
	harness.WantLinks(t, "O", s.Task(t, o.GetId()), map[string]dayplanv1.LinkRole{
		x: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY,
		y: dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON,
		z: dayplanv1.LinkRole_LINK_ROLE_BLOCKS,
	})
	harness.WantLinks(t, "X", s.Task(t, x), map[string]dayplanv1.LinkRole{
		o.GetId(): dayplanv1.LinkRole_LINK_ROLE_BLOCKS,
		nid:       dayplanv1.LinkRole_LINK_ROLE_BLOCKS,
	})
	harness.WantLinks(t, "Y", s.Task(t, y), map[string]dayplanv1.LinkRole{
		o.GetId(): dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY,
		nid:       dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY,
	})
}

// AC-8: deleting the open occurrence of a daily series on today removes it and creates the next
// occurrence on today + 1, which the response carries with the series.
func TestAC8_DeletingTheOpenOccurrenceSkipsIt(t *testing.T) {
	c := harness.NewClient(t)
	o := repeatTask(t, c, "Stand-up notes", harness.Today, harness.Daily())

	res := harness.Remove(t, c, client, o.GetId())
	n := next(t, "deleting", res, o)
	wantSeries(t, "response", res, o.GetSeriesId(), harness.Daily(), nil)

	s := all(t, c)
	if s.Find(o.GetId()) != nil {
		t.Error("the deleted occurrence is still read")
	}
	got := s.Task(t, n.GetId())
	harness.WantDay(t, "next occurrence", got, harness.DayOffset(1))
	harness.WantPhase(t, "next occurrence", got, dayplanv1.Phase_PHASE_TODO)
	if got.GetSeriesId() != o.GetSeriesId() {
		t.Errorf("next occurrence series_id = %q, want %q", got.GetSeriesId(), o.GetSeriesId())
	}
}

// AC-9: moving the open occurrence to a later day, editing it and reordering it leaves the
// completed past occurrence unchanged; completing it then computes the next occurrence from its
// new day.
func TestAC9_OccurrencesAreIndependent(t *testing.T) {
	c := harness.NewClient(t)
	a := repeatTask(t, c, "Gym", harness.Today, harness.Daily())
	b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a) // today + 1
	past := all(t, c).Task(t, a.GetId())
	x := harness.Add(t, c, seed, "Groceries", harness.DayOffset(3)).GetId()

	unchanged := func(what string) {
		t.Helper()
		if got := all(t, c).Task(t, a.GetId()); !proto.Equal(got, past) {
			t.Errorf("%s: the past occurrence changed:\ngot  %v\nwant %v", what, got, past)
		}
	}

	harness.Move(t, c, client, b.GetId(), harness.DayOffset(3), x, "")
	harness.WantDay(t, "after the move", all(t, c).Task(t, b.GetId()), harness.DayOffset(3))
	unchanged("after moving the open occurrence")

	harness.SetTitle(t, c, client, b.GetId(), "Gym (legs)")
	unchanged("after editing the open occurrence")

	harness.Move(t, c, client, b.GetId(), nil, "", x)
	day := []string{}
	for _, task := range all(t, c).Tasks {
		if harness.DayKey(task.GetDay()) == harness.DayKey(harness.DayOffset(3)) {
			day = append(day, task.GetId())
		}
	}
	if !slices.Equal(day, []string{b.GetId(), x}) {
		t.Errorf("after the reorder: today + 3 = %v, want %v", day, []string{b.GetId(), x})
	}
	unchanged("after reordering the open occurrence")

	n := next(t, "completing the moved occurrence", harness.Complete(t, c, client, b.GetId()), b)
	harness.WantDay(t, "next occurrence", n, harness.DayOffset(4))
	unchanged("after completing the open occurrence")
}

// AC-10: once A generated B, uncompleting and completing A again, or deleting A, generates nothing
// and B still exists.
func TestAC10_OnlyTheOpenOccurrenceGenerates(t *testing.T) {
	t.Run("uncompleted and completed again", func(t *testing.T) {
		c := harness.NewClient(t)
		a := repeatTask(t, c, "Gym", harness.Today, harness.Daily())
		b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a)

		noNext(t, "uncompleting A", harness.Uncomplete(t, c, client, a.GetId()), a)
		harness.WantIDs(t, "after uncompleting A", members(all(t, c), a.GetSeriesId()), []string{a.GetId(), b.GetId()})
		noNext(t, "completing A again", harness.Complete(t, c, client, a.GetId()), a)
		s := all(t, c)
		harness.WantIDs(t, "after completing A again", members(s, a.GetSeriesId()), []string{a.GetId(), b.GetId()})
		harness.WantPhase(t, "B", s.Task(t, b.GetId()), dayplanv1.Phase_PHASE_TODO)
	})

	t.Run("deleted", func(t *testing.T) {
		c := harness.NewClient(t)
		a := repeatTask(t, c, "Gym", harness.Today, harness.Daily())
		b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a)

		noNext(t, "deleting A", harness.Remove(t, c, client, a.GetId()), a)
		s := all(t, c)
		harness.WantIDs(t, "after deleting A", members(s, a.GetSeriesId()), []string{b.GetId()})
		harness.WantPhase(t, "B", s.Task(t, b.GetId()), dayplanv1.Phase_PHASE_TODO)
	})
}

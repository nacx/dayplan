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

package androidtoday_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: the view is for today and its counts split today's top-level tasks by status (carried-over
// and completed ones included, subtasks not counted): "4 open · 1 in progress · 2 done".
func TestAC1_HeaderCounts(t *testing.T) {
	c := harness.NewClient(t)
	todo := harness.Add(t, c, seed, "To do today", nil).GetId()
	harness.Add(t, c, seed, "To do carried", harness.DayOffset(-1))
	doing := harness.Add(t, c, seed, "Doing", nil).GetId()
	harness.SetPhase(t, c, seed, doing, dayplanv1.Phase_PHASE_DOING)
	feedback := harness.Add(t, c, seed, "Feedback", nil).GetId()
	harness.SetPhase(t, c, seed, feedback, dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK)
	blocked := harness.Add(t, c, seed, "Blocked", nil).GetId()
	harness.SetPhase(t, c, seed, blocked, dayplanv1.Phase_PHASE_BLOCKED)
	harness.Complete(t, c, seed, harness.Add(t, c, seed, "Done today", nil).GetId())
	// Planned yesterday, completed today: in today's view, counted done.
	harness.Complete(t, c, seed, harness.Add(t, c, seed, "Done carried", harness.DayOffset(-1)).GetId())
	// Subtasks of various statuses: never counted.
	subDoing := harness.AddSub(t, c, seed, "Sub doing", doing, "").GetId()
	harness.SetPhase(t, c, seed, subDoing, dayplanv1.Phase_PHASE_DOING)
	harness.Complete(t, c, seed, harness.AddSub(t, c, seed, "Sub done", doing, "").GetId())
	harness.AddSub(t, c, seed, "Sub to do", doing, "")
	subFeedback := harness.AddSub(t, c, seed, "Sub feedback", todo, "").GetId()
	harness.SetPhase(t, c, seed, subFeedback, dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK)

	v := harness.WatchDay(t, c).Next(t)
	wantViewDay(t, "view", v, harness.Today)
	wantCounts(t, "view", v, counts{open: 4, inProgress: 1, done: 2})
	if got := len(v.GetTasks()); got != 7 {
		t.Errorf("view has %d top-level tasks %v, want 7", got, titles(v))
	}
}

// AC-2: today's rows are the unfinished tasks of earlier days (oldest day first), today's tasks by
// rank, then a later day's task completed today; a task done on an earlier day and an unfinished
// task of a later day are absent. (Rank ties by ID can't be made through the API: core unit test.)
func TestAC2_ContentsAndOrder(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	harness.Add(t, c, seed, "3 days ago", harness.DayOffset(-3))
	harness.Add(t, c, seed, "Yesterday open", harness.DayOffset(-1))
	doneYesterday := harness.Add(t, c, seed, "Yesterday done", harness.DayOffset(-1)).GetId()
	t1 := harness.Add(t, c, seed, "Today 1", nil).GetId()
	harness.Add(t, c, seed, "Today 2", nil)
	t3 := harness.Add(t, c, seed, "Today 3", nil).GetId()
	// Ranks out of creation order: Today 3 goes first of today.
	harness.Move(t, c, seed, t3, harness.Today, "", t1)
	harness.Add(t, c, seed, "Tomorrow open", harness.DayOffset(1))
	tomorrowDone := harness.Add(t, c, seed, "Tomorrow done today", harness.DayOffset(1)).GetId()

	clock.Set(harness.Now.AddDate(0, 0, -1))
	harness.Complete(t, c, seed, doneYesterday)
	clock.Set(harness.Now)
	harness.Complete(t, c, seed, tomorrowDone)

	v := harness.WatchDay(t, c).Next(t)
	wantViewDay(t, "view", v, harness.Today)
	wantTitles(t, "view", v, "3 days ago", "Yesterday open", "Today 3", "Today 1", "Today 2", "Tomorrow done today")
}

// AC-5: a parent's entry carries every subtask in rank order (not creation order), completed ones
// included, so the screen's progress reads "1/3"; this holds for a carried-over parent whose
// subtask was completed on an earlier day (outside a one-day snapshot's range).
func TestAC5_SubtasksAndProgress(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock)
	for _, tc := range []struct {
		name string
		day  int
	}{{"today's parent", 0}, {"carried parent", -1}} {
		t.Run(tc.name, func(t *testing.T) {
			p := harness.Add(t, c, seed, "Parent "+tc.name, harness.DayOffset(tc.day)).GetId()
			s1 := harness.AddSub(t, c, seed, "S1 "+tc.name, p, "").GetId()
			s2 := harness.AddSub(t, c, seed, "S2 "+tc.name, p, "").GetId()
			// Rank order S1, S3, S2: S3 is created last but placed after S1.
			harness.AddSub(t, c, seed, "S3 "+tc.name, p, s1)
			// S2 completed on the parent's day.
			clock.Set(harness.Now.AddDate(0, 0, tc.day))
			harness.Complete(t, c, seed, s2)
			clock.Set(harness.Now)

			v := harness.WatchDay(t, c).Next(t)
			parent := must(t, v, "Parent "+tc.name)
			want := []string{"S1 " + tc.name, "S3 " + tc.name, "S2 " + tc.name}
			if got := subTitles(parent); !slices.Equal(got, want) {
				t.Fatalf("subtasks = %v, want %v (rank order, the done one included)", got, want)
			}
			done := 0
			for _, s := range parent.GetSubtasks() {
				if s.GetTask().GetPhase() == dayplanv1.Phase_PHASE_DONE {
					done++
				}
				if len(s.GetSubtasks()) != 0 {
					t.Errorf("subtask %q has subtasks in the view, want none (one level)", s.GetTask().GetTitle())
				}
				if s.GetCarriedOver() != parent.GetCarriedOver() {
					t.Errorf("subtask %q carried_over = %v, want its parent's %v", s.GetTask().GetTitle(), s.GetCarriedOver(), parent.GetCarriedOver())
				}
			}
			if done != 1 {
				t.Errorf("done subtasks = %d of %d, want 1 of 3 (progress 1/3)", done, len(parent.GetSubtasks()))
			}
			if parent.GetTask().GetCollapsed() {
				t.Error("parent collapsed, want expanded")
			}
			for _, dt := range v.GetTasks() {
				if dt.GetTask().GetParentId() != "" {
					t.Errorf("subtask %q is a top-level entry of the view", dt.GetTask().GetTitle())
				}
			}
		})
	}
}

// AC-6 (core part): a parent stored as collapsed reads collapsed in the view, with its subtasks
// still in its entry (the screen hides them; progress still counts them).
func TestAC6_StoredCollapseInTheView(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "Collapsed parent", nil).GetId()
	harness.AddSub(t, c, seed, "Hidden sub", p, "")
	harness.SetCollapsed(t, c, seed, p, true)

	parent := must(t, harness.WatchDay(t, c).Next(t), "Collapsed parent")
	if !parent.GetTask().GetCollapsed() {
		t.Error("parent collapsed = false, want true")
	}
	if got := subTitles(parent); !slices.Equal(got, []string{"Hidden sub"}) {
		t.Errorf("subtasks = %v, want [Hidden sub]", got)
	}
}

// AC-11: an unfinished task planned before today (yesterday, or a year ago: no age limit) is
// carried over; today's isn't; a subtask carries its parent's flag.
func TestAC11_CarriedOver(t *testing.T) {
	c := harness.NewClient(t)
	y := harness.Add(t, c, seed, "Yesterday", harness.DayOffset(-1)).GetId()
	harness.AddSub(t, c, seed, "Yesterday's sub", y, "")
	harness.Add(t, c, seed, "Long ago", harness.DayOffset(-400))
	harness.Add(t, c, seed, "Today", nil)

	v := harness.WatchDay(t, c).Next(t)
	for title, want := range map[string]bool{"Yesterday": true, "Long ago": true, "Today": false} {
		if got := must(t, v, title).GetCarriedOver(); got != want {
			t.Errorf("%q carried_over = %v, want %v", title, got, want)
		}
	}
	if subs := must(t, v, "Yesterday").GetSubtasks(); len(subs) != 1 || !subs[0].GetCarriedOver() {
		t.Errorf("yesterday's subtask: %v, want one subtask carried over", subs)
	}
}

// AC-12: a task with notes says so without its notes body; an occurrence of a daily series
// names its series, which the view carries (once) with its daily rule; a plain task has neither.
func TestAC12_NotesAndSeries(t *testing.T) {
	c := harness.NewClient(t)
	notes := harness.Add(t, c, seed, "With notes", nil).GetId()
	harness.SetNotes(t, c, seed, notes, "Some **notes** for the task")
	series := harness.Add(t, c, seed, "Daily", nil).GetId()
	harness.SetRecurrence(t, c, seed, series, harness.Daily())
	harness.Add(t, c, seed, "Plain", nil)

	v := harness.WatchDay(t, c).Next(t)
	n, s, p := must(t, v, "With notes"), must(t, v, "Daily"), must(t, v, "Plain")
	if !n.GetHasNotes() || s.GetHasNotes() || p.GetHasNotes() {
		t.Errorf("has_notes: with notes %v, daily %v, plain %v; want true, false, false", n.GetHasNotes(), s.GetHasNotes(), p.GetHasNotes())
	}
	if body := n.GetTask().GetNotes(); body != "" {
		t.Errorf("the view carries the notes body %q, want it left out", body)
	}
	sid := s.GetTask().GetSeriesId()
	if sid == "" {
		t.Fatal("the daily task has no series_id")
	}
	if n.GetTask().GetSeriesId() != "" || p.GetTask().GetSeriesId() != "" {
		t.Error("a task that isn't an occurrence names a series")
	}
	if got := len(v.GetSeries()); got != 1 {
		t.Errorf("view series = %d, want 1 (the daily one, once)", got)
	}
	got := harness.FindSeries(v, sid)
	if got == nil {
		t.Fatalf("the view doesn't carry series %s", sid)
	}
	if got.GetRecurrence().GetDaily() == nil {
		t.Errorf("series %s recurrence = %v, want daily", sid, got.GetRecurrence())
	}
}

// AC-24: a day over the cap (2000 tasks, top-level and subtasks together) keeps its first
// top-level entries whole in order: a parent whose subtasks would cross the cap is left out with
// everything after it, omitted counts them, and the counts still cover every top-level task.
func TestAC24_SizeCap(t *testing.T) {
	c := harness.NewClient(t)
	const plain = core.MaxDayViewTasks - 3 // 1997: the parent and its 5 subtasks would make 2003
	for i := range plain {
		harness.Add(t, c, seed, fmt.Sprintf("Task %04d", i), nil)
	}
	p := harness.Add(t, c, seed, "Parent over the cap", nil).GetId()
	for i := range 5 {
		harness.AddSub(t, c, seed, fmt.Sprintf("Sub %d", i), p, "")
	}
	harness.Add(t, c, seed, "Last", nil)

	v := harness.WatchDay(t, c).Next(t)
	if got := len(v.GetTasks()); got != plain {
		t.Errorf("view has %d top-level tasks, want %d (the parent left out whole)", got, plain)
	}
	if find(v, "Parent over the cap") != nil || find(v, "Last") != nil {
		t.Error("an entry after the cap is in the view")
	}
	for _, dt := range v.GetTasks() {
		if !strings.HasPrefix(dt.GetTask().GetTitle(), "Task ") {
			t.Errorf("row %q is in the view, want only the first %d entries (the plain tasks)", dt.GetTask().GetTitle(), plain)
			break
		}
	}
	if got := v.GetOmitted(); got != 2 {
		t.Errorf("omitted = %d, want 2 (the parent and the task after it)", got)
	}
	wantCounts(t, "view", v, counts{open: plain + 2})
}

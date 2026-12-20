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

package core

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// firstView returns the current day view of s.
func firstView(t *testing.T, s *Service) DayView {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	select {
	case v := <-s.WatchDay(ctx):
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("WatchDay sent no view")
	}
	return DayView{}
}

// dayIDs returns the IDs of a view's tasks, in order.
func dayIDs(ts []DayTask) []domain.ID {
	out := make([]domain.ID, len(ts))
	for i, t := range ts {
		out[i] = t.Task.ID
	}
	return out
}

func TestDayViewContentsAndOrder(t *testing.T) {
	done := now.Add(-time.Hour)
	yesterday := now.AddDate(0, 0, -1)
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today.AddDays(-3), Rank: "a"},                                                  // carried
		domain.Task{ID: uid(2), Day: today.AddDays(-1), Rank: "a"},                                                  // carried
		domain.Task{ID: uid(3), Day: today.AddDays(-1), Rank: "b", Phase: domain.PhaseDone, CompletedAt: yesterday}, // done yesterday: out
		domain.Task{ID: uid(4), Day: today, Rank: "b"},
		domain.Task{ID: uid(5), Day: today, Rank: "a"},
		domain.Task{ID: uid(6), Day: today.AddDays(1), Rank: "a"},                                             // tomorrow, open: out
		domain.Task{ID: uid(7), Day: today.AddDays(1), Rank: "b", Phase: domain.PhaseDone, CompletedAt: done}, // completed today: last
		domain.Task{ID: uid(8), Day: today, Rank: "c", Phase: domain.PhaseDoing},
	))
	v := firstView(t, s)
	want := []domain.ID{uid(1), uid(2), uid(5), uid(4), uid(8), uid(7)}
	if got := dayIDs(v.Tasks); !slices.Equal(got, want) {
		t.Fatalf("tasks = %v, want %v", got, want)
	}
	if v.Day != today {
		t.Errorf("day = %v, want %v", v.Day, today)
	}
	carried := []bool{true, true, false, false, false, false}
	for i, tk := range v.Tasks {
		if tk.CarriedOver != carried[i] {
			t.Errorf("%s carried over = %v, want %v", tk.Task.ID, tk.CarriedOver, carried[i])
		}
	}
	if want := (DayCounts{Open: 4, InProgress: 1, Done: 1}); v.Counts != want {
		t.Errorf("counts = %+v, want %+v", v.Counts, want)
	}
	if v.Omitted != 0 {
		t.Errorf("omitted = %d, want 0", v.Omitted)
	}
}

func TestDayViewCountsEveryPhase(t *testing.T) {
	phases := []domain.Phase{
		domain.PhaseTodo, domain.PhaseWaitingFeedback, domain.PhaseWaitingReview, domain.PhaseFollowUp,
		domain.PhaseBlocked, domain.PhaseDoing, domain.PhaseDone,
	}
	var ts []domain.Task
	for i, p := range phases {
		tk := domain.Task{ID: uid(i + 1), Day: today, Rank: string(rune('a' + i)), Phase: p}
		if p == domain.PhaseDone {
			tk.CompletedAt = now
		}
		ts = append(ts, tk)
	}
	// A subtask isn't counted.
	ts = append(ts, domain.Task{ID: uid(20), ParentID: uid(1), Day: today, Rank: "a", Phase: domain.PhaseDoing})
	v := firstView(t, newService(t, newMemStore(ts...)))
	if want := (DayCounts{Open: 5, InProgress: 1, Done: 1}); v.Counts != want {
		t.Fatalf("counts = %+v, want %+v", v.Counts, want)
	}
}

func TestDayViewSubtasks(t *testing.T) {
	earlier := now.AddDate(0, 0, -2)
	s := newService(t, newMemStore(
		// A parent carried from two days ago with a subtask done back then and open ones out of
		// ID order: every subtask comes, by rank.
		domain.Task{ID: uid(1), Day: today.AddDays(-2), Rank: "a"},
		domain.Task{ID: uid(11), ParentID: uid(1), Day: today.AddDays(-2), Rank: "c"},
		domain.Task{ID: uid(12), ParentID: uid(1), Day: today.AddDays(-2), Rank: "a", Phase: domain.PhaseDone, CompletedAt: earlier},
		domain.Task{ID: uid(13), ParentID: uid(1), Day: today.AddDays(-2), Rank: "b"},
		// A parent completed today whose subtask was completed two days ago.
		domain.Task{ID: uid(2), Day: today.AddDays(-2), Rank: "b", Phase: domain.PhaseDone, CompletedAt: now},
		domain.Task{ID: uid(21), ParentID: uid(2), Day: today.AddDays(-2), Rank: "a", Phase: domain.PhaseDone, CompletedAt: earlier},
	))
	v := firstView(t, s)
	if got, want := dayIDs(v.Tasks), []domain.ID{uid(1), uid(2)}; !slices.Equal(got, want) {
		t.Fatalf("tasks = %v, want %v", got, want)
	}
	if got, want := dayIDs(v.Tasks[0].Subtasks), []domain.ID{uid(12), uid(13), uid(11)}; !slices.Equal(got, want) {
		t.Errorf("subtasks of the carried parent = %v, want %v", got, want)
	}
	for _, c := range v.Tasks[0].Subtasks {
		if !c.CarriedOver || len(c.Subtasks) != 0 {
			t.Errorf("subtask %s: carried over %v, %d subtasks; want its parent's, none", c.Task.ID, c.CarriedOver, len(c.Subtasks))
		}
	}
	if got, want := dayIDs(v.Tasks[1].Subtasks), []domain.ID{uid(21)}; !slices.Equal(got, want) {
		t.Errorf("subtasks of the parent completed today = %v, want %v", got, want)
	}
}

func TestDayViewPrerequisitesNotesAndSeries(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "a"},                                            // blocked by 2 (open, tomorrow)
		domain.Task{ID: uid(2), Day: today.AddDays(1), Rank: "a"},                                 // prerequisite on another day
		domain.Task{ID: uid(3), Day: today, Rank: "b", Phase: domain.PhaseBlocked},                // phase only
		domain.Task{ID: uid(4), Day: today, Rank: "c", Phase: domain.PhaseBlocked},                // phase and prerequisite
		domain.Task{ID: uid(5), Day: today, Rank: "d", Notes: "long notes"},                       // depends on 1: not blocking
		domain.Task{ID: uid(6), Day: today, Rank: "e"},                                            // daily series
		domain.Task{ID: uid(7), Day: today, Rank: "f"},                                            // a stopped series
		domain.Task{ID: uid(8), Day: today, Rank: "g", Phase: domain.PhaseDone, CompletedAt: now}, // a done prerequisite
		domain.Task{ID: uid(9), Day: today, Rank: "h"},                                            // blocked by 8 (done)
	))
	links := []LinkTasks{
		{Client: "c1", Dependent: uid(1), Prereq: uid(2), Kind: domain.LinkBlocks},
		{Client: "c1", Dependent: uid(4), Prereq: uid(2), Kind: domain.LinkBlocks},
		{Client: "c1", Dependent: uid(5), Prereq: uid(1), Kind: domain.LinkDependsOn},
		{Client: "c1", Dependent: uid(9), Prereq: uid(8), Kind: domain.LinkBlocks},
	}
	for _, l := range links {
		if _, err := s.LinkTasks(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	daily := domain.Rule{Cadence: domain.CadenceDaily}
	for _, id := range []domain.ID{uid(6), uid(7)} {
		if _, err := s.SetRecurrence(ctx, SetRecurrence{Client: "c1", ID: id, Rule: daily}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.StopRecurrence(ctx, StopRecurrence{Client: "c1", ID: uid(7)}); err != nil {
		t.Fatal(err)
	}
	v := firstView(t, s)
	byID := map[domain.ID]DayTask{}
	for _, tk := range v.Tasks {
		byID[tk.Task.ID] = tk
	}
	wantBlocked := map[domain.ID]bool{uid(1): true, uid(3): false, uid(4): true, uid(5): false, uid(6): false, uid(9): false}
	for id, want := range wantBlocked {
		if got := byID[id].BlockedByPrerequisite; got != want {
			t.Errorf("%s blocked by prerequisite = %v, want %v", id, got, want)
		}
	}
	if !byID[uid(3)].Relations.Blocked {
		t.Errorf("%s: Relations.Blocked = false, want true (its phase)", uid(3))
	}
	if !byID[uid(5)].HasNotes || byID[uid(1)].HasNotes {
		t.Errorf("has notes: 5 = %v, 1 = %v; want true, false", byID[uid(5)].HasNotes, byID[uid(1)].HasNotes)
	}
	if len(v.Series) != 1 || v.Series[0].ID != byID[uid(6)].Task.SeriesID || v.Series[0].Rule != daily {
		t.Errorf("series = %+v, want only task 6's live daily series", v.Series)
	}
}

func TestDayViewEmpty(t *testing.T) {
	v := firstView(t, newService(t, newMemStore(domain.Task{ID: uid(1), Day: today.AddDays(2), Rank: "a"})))
	if len(v.Tasks) != 0 || v.Counts != (DayCounts{}) || v.Omitted != 0 || v.Series != nil {
		t.Fatalf("empty day: %+v, want no tasks, zero counts", v)
	}
}

// The cap keeps whole top-level entries in order and counts the rest; counts cover every task.
func TestDayViewCap(t *testing.T) {
	var ts []domain.Task
	const parents = 4
	per := MaxDayViewTasks / parents // each entry is the parent plus per-1 subtasks
	n := 0
	for p := range parents + 2 {
		n++
		pid := uid(n)
		ts = append(ts, domain.Task{ID: pid, Day: today, Rank: string(rune('a' + p))})
		for c := range per - 1 {
			n++
			ts = append(ts, domain.Task{ID: uid(n), ParentID: pid, Day: today, Rank: string(rune('a'+c%26)) + string(rune('a'+c/26))})
		}
	}
	v := firstView(t, newService(t, newMemStore(ts...)))
	if len(v.Tasks) != parents || v.Omitted != 2 {
		t.Fatalf("kept %d entries, omitted %d; want %d and 2", len(v.Tasks), v.Omitted, parents)
	}
	total := 0
	for _, tk := range v.Tasks {
		total += 1 + len(tk.Subtasks)
		if len(tk.Subtasks) != per-1 {
			t.Errorf("entry %s has %d subtasks, want all %d", tk.Task.ID, len(tk.Subtasks), per-1)
		}
	}
	if total > MaxDayViewTasks {
		t.Errorf("view holds %d tasks, over the cap %d", total, MaxDayViewTasks)
	}
	if v.Counts.Open != parents+2 {
		t.Errorf("counts.open = %d, want %d (omitted ones included)", v.Counts.Open, parents+2)
	}
}

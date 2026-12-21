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
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// firstView returns the current day view of s.
func firstView(t *testing.T, s *Service) DayView {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	select {
	case v := <-s.WatchDay(ctx, domain.Day{}):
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

// watchDays opens a day view watch that ends with the test.
func watchDays(t *testing.T, s *Service) <-chan DayView {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return s.WatchDay(ctx, domain.Day{})
}

// nextView returns the next view on views.
func nextView(t *testing.T, views <-chan DayView, what string) DayView {
	t.Helper()
	select {
	case v, ok := <-views:
		if !ok {
			t.Fatalf("%s: channel closed", what)
		}
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no view received", what)
	}
	return DayView{}
}

// assertNoView fails if a view arrives on views within a short while.
func assertNoView(t *testing.T, views <-chan DayView, what string) {
	t.Helper()
	select {
	case v := <-views:
		t.Fatalf("%s: unexpected view at revision %d", what, v.Revision)
	case <-time.After(50 * time.Millisecond):
	}
}

// Every kind of change reaches the view, a dependent's prerequisite state included.
func TestWatchDayFollowsChanges(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "a"},
		domain.Task{ID: uid(2), Day: today, Rank: "b"},
	))
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c1", Dependent: uid(1), Prereq: uid(2), Kind: domain.LinkBlocks}); err != nil {
		t.Fatal(err)
	}
	views := watchDays(t, s)
	v := nextView(t, views, "on watch")
	if !v.Tasks[0].BlockedByPrerequisite {
		t.Fatal("on watch: task 1 isn't blocked by its open prerequisite")
	}
	// Completing the prerequisite unblocks the dependent.
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c2", ID: uid(2)}); err != nil {
		t.Fatal(err)
	}
	v = nextView(t, views, "after completing the prerequisite")
	if v.Tasks[0].BlockedByPrerequisite || v.Counts.Done != 1 {
		t.Fatalf("after completing the prerequisite: blocked %v, done %d; want false, 1", v.Tasks[0].BlockedByPrerequisite, v.Counts.Done)
	}
	// A new task and a subtask appear.
	if _, err := s.AddTask(ctx, AddTask{Client: "c2", ID: uid(3), Title: "new"}); err != nil {
		t.Fatal(err)
	}
	v = nextView(t, views, "after add")
	if len(v.Tasks) != 3 {
		t.Fatalf("after add: %d tasks, want 3", len(v.Tasks))
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c2", Title: "sub", Parent: uid(3)}); err != nil {
		t.Fatal(err)
	}
	v = nextView(t, views, "after add subtask")
	if got := v.Tasks[2].Subtasks; len(got) != 1 {
		t.Fatalf("after add subtask: %d subtasks, want 1", len(got))
	}
	// A task moved to tomorrow leaves the view.
	if _, err := s.MoveTask(ctx, MoveTask{Client: "c2", ID: uid(1), Day: today.AddDays(1)}); err != nil {
		t.Fatal(err)
	}
	v = nextView(t, views, "after move")
	if got := dayIDs(v.Tasks); slices.Contains(got, uid(1)) {
		t.Fatalf("after move to tomorrow: tasks = %v, want task 1 gone", got)
	}
	if v.Revision != s.revision {
		t.Errorf("revision = %d, want the core's %d", v.Revision, s.revision)
	}
}

// A commit that doesn't change the view sends nothing; a slow reader gets the latest view.
func TestWatchDaySendsOnlyChangesAndTheLatest(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a"}))
	views := watchDays(t, s)
	nextView(t, views, "on watch")
	if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "next month", Day: today.AddDays(30)}); err != nil {
		t.Fatal(err)
	}
	assertNoView(t, views, "a change on another day")
	// Three changes without reading: the reader gets one view, the latest.
	for _, title := range []string{"a", "b", "c"} {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		v := nextView(t, views, "after three adds")
		if len(v.Tasks) == 4 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("never saw the latest view (4 tasks); last had %d", len(v.Tasks))
		}
	}
}

// With only a day view watched, the day watcher notifies once per rollover: the view moves to
// the new day (carrying the open task) and nothing more is sent.
func TestWatchDayRollover(t *testing.T) {
	ctx := context.Background()
	clock := testutil.NewSettable(now)
	s, err := New(ctx, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a"}), clock, WithDayCheck(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	views := watchDays(t, s)
	nextView(t, views, "on watch")
	tomorrow := now.AddDate(0, 0, 1)
	clock.Set(tomorrow)
	v := nextView(t, views, "after midnight")
	if v.Day != domain.DayOf(tomorrow) || len(v.Tasks) != 1 || !v.Tasks[0].CarriedOver {
		t.Fatalf("after midnight: day %v, %d tasks; want %v with task 1 carried over", v.Day, len(v.Tasks), domain.DayOf(tomorrow))
	}
	s.mu.Lock()
	watched := s.watchedDay
	s.mu.Unlock()
	if watched != domain.DayOf(tomorrow) {
		t.Fatalf("watched day = %v, want %v", watched, domain.DayOf(tomorrow))
	}
	assertNoView(t, views, "after the rollover")
}

// watchDay returns a WatchDay stream of day, cancelled at the end of the test.
func watchDay(t *testing.T, s *Service, day domain.Day) <-chan DayView {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return s.WatchDay(ctx, day)
}

// Another day lists its own tasks and the tasks completed on it; nothing carries over into it.
func TestDayViewOfAnotherDay(t *testing.T) {
	yesterday := now.AddDate(0, 0, -1)
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today.AddDays(-3), Rank: "a"},                                                  // open, earlier
		domain.Task{ID: uid(2), Day: today.AddDays(-1), Rank: "a"},                                                  // yesterday's own, open
		domain.Task{ID: uid(3), Day: today.AddDays(-1), Rank: "b", Phase: domain.PhaseDone, CompletedAt: now},       // yesterday's, completed today
		domain.Task{ID: uid(4), Day: today.AddDays(-3), Rank: "b", Phase: domain.PhaseDone, CompletedAt: yesterday}, // completed yesterday
		domain.Task{ID: uid(5), Day: today, Rank: "a"},                                                              // today's
		domain.Task{ID: uid(6), Day: today.AddDays(1), Rank: "a"},                                                   // tomorrow's
		domain.Task{ID: uid(61), ParentID: uid(6), Day: today.AddDays(1), Rank: "a"},                                // its subtask
	))
	for _, tt := range []struct {
		name string
		day  domain.Day
		want []domain.ID
	}{
		{"yesterday", today.AddDays(-1), []domain.ID{uid(4), uid(2), uid(3)}},
		{"tomorrow", today.AddDays(1), []domain.ID{uid(6)}},
		{"a week ahead", today.AddDays(7), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := nextView(t, watchDay(t, s, tt.day), "on watch")
			if v.Day != tt.day {
				t.Errorf("day = %v, want %v", v.Day, tt.day)
			}
			if got := dayIDs(v.Tasks); !slices.Equal(got, tt.want) {
				t.Fatalf("tasks = %v, want %v", got, tt.want)
			}
			for _, tk := range v.Tasks {
				if tk.CarriedOver {
					t.Errorf("%s carried over in the view of %v", tk.Task.ID, tt.day)
				}
				for _, sub := range tk.Subtasks {
					if sub.CarriedOver {
						t.Errorf("subtask %s carried over in the view of %v", sub.Task.ID, tt.day)
					}
				}
			}
		})
	}
	// The zero day is today, with carry-over.
	v := nextView(t, watchDay(t, s, domain.Day{}), "today")
	if got, want := dayIDs(v.Tasks), []domain.ID{uid(1), uid(2), uid(3), uid(5)}; !slices.Equal(got, want) {
		t.Fatalf("today: tasks = %v, want %v", got, want)
	}
}

// A fixed day keeps its day across midnight but is rebuilt (today decides carry-over), and changes
// to it stream.
func TestWatchDayFixedDay(t *testing.T) {
	ctx := context.Background()
	clock := testutil.NewSettable(now)
	s, err := New(ctx, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a"}), clock, WithDayCheck(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := today.AddDays(1)
	views := watchDay(t, s, tomorrow)
	if v := nextView(t, views, "on watch"); v.Day != tomorrow || len(v.Tasks) != 0 {
		t.Fatalf("on watch: day %v, %d tasks; want %v, none", v.Day, len(v.Tasks), tomorrow)
	}
	// Another client adds a task for tomorrow: it streams.
	if _, err := s.AddTask(ctx, AddTask{Client: "c2", ID: uid(2), Title: "later", Day: tomorrow}); err != nil {
		t.Fatal(err)
	}
	if v := nextView(t, views, "after add"); !slices.Equal(dayIDs(v.Tasks), []domain.ID{uid(2)}) {
		t.Fatalf("after add: tasks = %v, want [%s]", dayIDs(v.Tasks), uid(2))
	}
	// Midnight: tomorrow is now today, so today's open task carries into it.
	clock.Set(now.AddDate(0, 0, 1))
	v := nextView(t, views, "after midnight")
	if v.Day != tomorrow || !slices.Equal(dayIDs(v.Tasks), []domain.ID{uid(1), uid(2)}) || !v.Tasks[0].CarriedOver {
		t.Fatalf("after midnight: day %v, tasks %v; want %v with %s carried over first", v.Day, dayIDs(v.Tasks), tomorrow, uid(1))
	}
}

// The day watcher runs while a pending count or a day view is watched, and stops when neither is.
func TestDayWatcherServesBothStreams(t *testing.T) {
	s := newService(t, newMemStore())
	pctx, pcancel := context.WithCancel(context.Background())
	dctx, dcancel := context.WithCancel(context.Background())
	counts := s.WatchPendingCount(pctx)
	views := s.WatchDay(dctx, domain.Day{})
	s.mu.Lock()
	done := s.dayDone
	s.mu.Unlock()
	pcancel()
	waitClosed(t, counts)
	select {
	case <-done:
		t.Fatal("day watcher stopped while a day view is watched")
	case <-time.After(20 * time.Millisecond):
	}
	dcancel()
	for range views { //nolint:revive // drain until closed
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("day watcher still running after the last watcher left")
	}
}

// BenchmarkDayView builds the view of a busy today (and of tomorrow): 10k tasks over a year, ~500 of them in
// today's view (carried over included), 100 with 10k-character notes, and 200 links.
func BenchmarkDayView(b *testing.B) {
	ts := make([]domain.Task, 0, 10_000)
	notes := strings.Repeat("n", 10_000)
	for i := range 10_000 {
		t := domain.Task{ID: benchID(i), Rank: fmt.Sprintf("V%04dV", i)}
		switch {
		case i < 500: // today's view: today's own and some carried over
			t.Day = today.AddDays(-(i % 3))
			t.Phase = domain.Phase(i % 3)
			if t.Phase == domain.PhaseDone {
				t.Day, t.CompletedAt = today, now
			}
			if i%5 == 0 {
				t.Notes = notes
			}
		case i%2 == 0: // done in the past
			t.Day = today.AddDays(-1 - i%180)
			t.Phase, t.CompletedAt = domain.PhaseDone, now.AddDate(0, 0, -1-i%180)
		default: // planned ahead
			t.Day = today.AddDays(1 + i%180)
		}
		ts = append(ts, t)
	}
	store := newMemStore(ts...)
	for i := range 200 {
		l := domain.Link{Prereq: benchID(2 * i), Dependent: benchID(2*i + 1), Kind: domain.LinkKind(1 + i%2)}
		store.links[l.Pair()] = l
	}
	s, err := New(context.Background(), store, testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := len(s.dayView(today, today).Tasks); n < 450 || n > 550 {
		b.Fatalf("today's view has %d tasks, want ~500", n)
	}
	b.Run("today", func(b *testing.B) {
		for b.Loop() {
			s.dayView(today, today)
		}
	})
	// Another day (android-gestures): its own tasks only, no carry-over.
	b.Run("tomorrow", func(b *testing.B) {
		for b.Loop() {
			s.dayView(today.AddDays(1), today)
		}
	})
}

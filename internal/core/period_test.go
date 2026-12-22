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
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// periodTasks is a varied set of tasks around today: own tasks of every day of a few weeks, open
// tasks carried from earlier days, tasks completed on another day than their own, in progress
// ones, and parents with subtasks.
func periodTasks(seed uint64) []domain.Task {
	r := rand.New(rand.NewPCG(seed, 1))
	var ts []domain.Task
	for i := range 300 {
		t := domain.Task{ID: uid(i + 1), Day: today.AddDays(r.IntN(30) - 15), Rank: fmt.Sprintf("r%03d", r.IntN(1000))}
		switch r.IntN(4) {
		case 0:
			t.Phase = domain.PhaseDoing
		case 1:
			done := t.Day.AddDays(r.IntN(5) - 2) // completed around its own day, sometimes on another
			t.Phase, t.CompletedAt = domain.PhaseDone, time.Date(done.Year, done.Month, done.Day, 10, 0, 0, 0, time.UTC)
		}
		if i > 0 && r.IntN(6) == 0 && ts[i-1].ParentID == "" {
			t.ParentID, t.Day = ts[i-1].ID, ts[i-1].Day
		}
		ts = append(ts, t)
	}
	return ts
}

// The period's views are exactly the day views, day by day, and the period counts count each
// shown task once (ADR 0044).
func TestDaysViewEqualsDayViews(t *testing.T) {
	for seed := range uint64(4) {
		s := newService(t, newMemStore(periodTasks(seed)...))
		s.mu.Lock()
		for _, from := range []domain.Day{today.AddDays(-20), today.AddDays(-6), today.AddDays(-1), today, today.AddDays(3)} {
			for _, n := range []int{1, 3, 7} {
				v := s.daysView(from, n, today)
				c := s.daysCounts(from, n, today)
				if len(v.Days) != n || len(c.Counts) != n || v.From != from || c.From != from || v.Revision != s.revision {
					t.Fatalf("seed %d, %s+%d: %d days, %d counts, from %s, revision %d", seed, from, n, len(v.Days), len(c.Counts), v.From, v.Revision)
				}
				shown := map[domain.ID]bool{}
				var want DayCounts
				for i := range n {
					day := from.AddDays(i)
					d := s.dayView(day, today)
					if !reflect.DeepEqual(v.Days[i], d) {
						t.Fatalf("seed %d, %s+%d: day %s differs from its day view:\n got %v\nwant %v", seed, from, n, day, dayIDs(v.Days[i].Tasks), dayIDs(d.Tasks))
					}
					if c.Counts[i] != d.Counts {
						t.Fatalf("seed %d: counts of %s = %+v, want %+v", seed, day, c.Counts[i], d.Counts)
					}
					for _, task := range s.tasks {
						if task.ParentID == "" && task.ShownOn(day, today) && !shown[task.ID] {
							shown[task.ID] = true
							want.add(task.Phase)
						}
					}
				}
				if v.Counts != want {
					t.Fatalf("seed %d, %s+%d: period counts %+v, want %+v", seed, from, n, v.Counts, want)
				}
			}
		}
		s.mu.Unlock()
	}
}

// A task carried into today shows under its own day and under today, and counts once.
func TestDaysViewCountsCarriedOnce(t *testing.T) {
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today.AddDays(-1), Rank: "a"},               // carried into today
		domain.Task{ID: uid(2), Day: today, Rank: "a", Phase: domain.PhaseDoing}, // in progress
		domain.Task{ID: uid(3), Day: today.AddDays(1), Rank: "a", Phase: domain.PhaseDone, CompletedAt: now},
	))
	s.mu.Lock()
	v := s.daysView(today.AddDays(-1), 3, today)
	s.mu.Unlock()
	got := [][]domain.ID{dayIDs(v.Days[0].Tasks), dayIDs(v.Days[1].Tasks), dayIDs(v.Days[2].Tasks)}
	want := [][]domain.ID{{uid(1)}, {uid(1), uid(2), uid(3)}, {uid(3)}} // (day, rank, id) order
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("days = %v, want %v", got, want)
	}
	if !v.Days[1].Tasks[0].CarriedOver || v.Days[0].Tasks[0].CarriedOver {
		t.Error("task 1 is carried over only in today's view")
	}
	if v.Counts != (DayCounts{Open: 1, InProgress: 1, Done: 1}) {
		t.Errorf("period counts = %+v, want each task once", v.Counts)
	}
}

func TestWatchPeriodErrors(t *testing.T) {
	s := newService(t, newMemStore())
	ctx := context.Background()
	for _, tt := range []struct {
		name  string
		from  domain.Day
		n     int
		maxed int
	}{
		{"zero from", domain.Day{}, 7, 42},
		{"no days", today, 0, 0},
		{"over the cap", today, MaxDaysViewDays + 1, MaxDayCountsDays + 1},
		{"past 9999-12-31", domain.NewDay(9999, time.December, 30), 7, 42},
	} {
		if _, err := s.WatchDays(ctx, tt.from, tt.n); !errors.Is(err, ErrInvalid) {
			t.Errorf("WatchDays %s: %v, want ErrInvalid", tt.name, err)
		}
		if _, err := s.WatchDayCounts(ctx, tt.from, tt.maxed); !errors.Is(err, ErrInvalid) {
			t.Errorf("WatchDayCounts %s: %v, want ErrInvalid", tt.name, err)
		}
	}
}

// next returns the next value of ch, failing after a while.
func next[V any](t *testing.T, ch <-chan V, what string) V {
	t.Helper()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatalf("%s: channel closed", what)
		}
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: nothing received", what)
	}
	var zero V
	return zero
}

// none fails if a value arrives on ch within a short while.
func none[V any](t *testing.T, ch <-chan V, what string) {
	t.Helper()
	select {
	case <-ch:
		t.Fatalf("%s: unexpected value", what)
	case <-time.After(50 * time.Millisecond):
	}
}

// The period streams send the current value, then one value per change inside the period (a
// move between two of its days arrives as one value), and nothing for a change outside it.
func TestWatchPeriodsFollowChanges(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := newService(t, newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a"}))
	views, err := s.WatchDays(ctx, today, 7)
	if err != nil {
		t.Fatal(err)
	}
	counts, err := s.WatchDayCounts(ctx, today, 7)
	if err != nil {
		t.Fatal(err)
	}
	next(t, views, "views on watch")
	next(t, counts, "counts on watch")
	if _, err := s.MoveTask(ctx, MoveTask{Client: "c", ID: uid(1), Day: today.AddDays(3)}); err != nil {
		t.Fatal(err)
	}
	v := next(t, views, "views after the move")
	if len(v.Days[0].Tasks) != 0 || len(v.Days[3].Tasks) != 1 {
		t.Fatalf("after the move: today %v, day 3 %v", dayIDs(v.Days[0].Tasks), dayIDs(v.Days[3].Tasks))
	}
	for i, d := range v.Days {
		if d.Revision != v.Revision {
			t.Errorf("day %d revision %d, want the period's %d", i, d.Revision, v.Revision)
		}
	}
	if c := next(t, counts, "counts after the move"); c.Counts[0].Open != 0 || c.Counts[3].Open != 1 {
		t.Fatalf("counts after the move: %+v", c.Counts)
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c", Title: "later", Day: today.AddDays(30)}); err != nil {
		t.Fatal(err)
	}
	none(t, views, "views after a change outside the period")
	none(t, counts, "counts after a change outside the period")
}

// The period views follow the rollover: the carried set and today's marker move with today.
func TestWatchDaysRollover(t *testing.T) {
	clock := testutil.NewSettable(now)
	store := newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "a"})
	s, err := New(context.Background(), store, clock, WithDayCheck(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	views, err := s.WatchDays(ctx, today, 2)
	if err != nil {
		t.Fatal(err)
	}
	if v := next(t, views, "on watch"); len(v.Days[1].Tasks) != 0 {
		t.Fatalf("tomorrow before the rollover: %v", dayIDs(v.Days[1].Tasks))
	}
	clock.Set(now.AddDate(0, 0, 1))
	if v := next(t, views, "after the rollover"); len(v.Days[1].Tasks) != 1 || !v.Days[1].Tasks[0].CarriedOver {
		t.Fatalf("the new today after the rollover: %v, want task 1 carried over", dayIDs(v.Days[1].Tasks))
	}
}

// BenchmarkDaysView builds the period views of a busy week and the counts of a six-week month
// grid: the 10k tasks of BenchmarkDayView, ~500 of them in today's view.
func BenchmarkDaysView(b *testing.B) {
	ts := make([]domain.Task, 0, 10_000)
	notes := strings.Repeat("n", 10_000)
	for i := range 10_000 {
		t := domain.Task{ID: benchID(i), Rank: fmt.Sprintf("V%04dV", i)}
		switch {
		case i < 500:
			t.Day = today.AddDays(-(i % 3))
			t.Phase = domain.Phase(i % 3)
			if t.Phase == domain.PhaseDone {
				t.Day, t.CompletedAt = today, now
			}
			if i%5 == 0 {
				t.Notes = notes
			}
		case i%2 == 0:
			t.Day = today.AddDays(-1 - i%180)
			t.Phase, t.CompletedAt = domain.PhaseDone, now.AddDate(0, 0, -1-i%180)
		default:
			t.Day = today.AddDays(1 + i%180)
		}
		ts = append(ts, t)
	}
	s, err := New(context.Background(), newMemStore(ts...), testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	week := today.AddDays(-int(today.Weekday()+6) % 7)
	b.Run("week", func(b *testing.B) {
		for b.Loop() {
			s.daysView(week, 7, today)
		}
	})
	b.Run("month-counts", func(b *testing.B) {
		for b.Loop() {
			s.daysCounts(week.AddDays(-21), 42, today)
		}
	})
}

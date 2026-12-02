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
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

func TestPendingCount(t *testing.T) {
	ctx := context.Background()
	done := now.Add(-time.Hour)
	store := newMemStore(
		domain.Task{ID: "todo", Day: today, Rank: "a"},
		domain.Task{ID: "doing", Day: today, Rank: "b", Phase: domain.PhaseDoing},
		domain.Task{ID: "carried", Day: today.AddDays(-2), Rank: "a"},
		domain.Task{ID: "done", Day: today, Rank: "c", Phase: domain.PhaseDone, CompletedAt: done},
		domain.Task{ID: "done-carried", Day: today.AddDays(-1), Rank: "b", Phase: domain.PhaseDone, CompletedAt: done},
		domain.Task{ID: "future", Day: today.AddDays(1), Rank: "a"},
		domain.Task{ID: "sub-todo", ParentID: "todo", Day: today, Rank: "a"},
		domain.Task{ID: "sub-doing", ParentID: "carried", Day: today.AddDays(-2), Rank: "a", Phase: domain.PhaseDoing},
	)
	tests := []struct {
		name string
		at   time.Time
		want int
	}{
		// todo, doing, carried; future, done and subtasks don't count.
		{"today", now, 3},
		// future is now carried over.
		{"next day", now.AddDate(0, 0, 1), 4},
		// Days before every task: nothing is planned yet.
		{"before everything", now.AddDate(0, 0, -3), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := New(ctx, store, fixedClock(tt.at))
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.PendingCount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("PendingCount = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPendingCountFollowsCommands(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	count := func() int {
		t.Helper()
		n, err := s.PendingCount(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("empty planner: PendingCount = %d, want 0", n)
	}
	res, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "write report"})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("after add: PendingCount = %d, want 1", n)
	}
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: res.Task.ID}); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 0 {
		t.Fatalf("after complete: PendingCount = %d, want 0", n)
	}
	if _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: res.Task.ID}); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("after uncomplete: PendingCount = %d, want 1", n)
	}
}

// settableClock is a Clock whose time a test can move, e.g. past midnight.
type settableClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *settableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *settableClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

// watch opens a pending count watch that ends with the test.
func watch(t *testing.T, s *Service) <-chan int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return s.WatchPendingCount(ctx)
}

// nextCount returns the next count on counts, failing the test if none arrives.
func nextCount(t *testing.T, counts <-chan int, what string) int {
	t.Helper()
	select {
	case n, ok := <-counts:
		if !ok {
			t.Fatalf("%s: channel closed", what)
		}
		return n
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no count received", what)
	}
	return 0
}

// assertNoCount fails if a count is waiting on counts.
func assertNoCount(t *testing.T, counts <-chan int, what string) {
	t.Helper()
	select {
	case n := <-counts:
		t.Errorf("%s: unexpected count %d", what, n)
	default:
	}
}

// waitClosed waits until counts is closed, discarding any value left in it.
func waitClosed(t *testing.T, counts <-chan int) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-counts:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("channel not closed after cancel")
		}
	}
}

func TestWatchPendingCount(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "carried", Day: today.AddDays(-1), Rank: "a"}))
	counts := watch(t, s)
	if n := nextCount(t, counts, "on watch"); n != 1 {
		t.Fatalf("primed count = %d, want 1", n)
	}

	var id domain.ID
	steps := []struct {
		name string
		do   func() error
		want int
	}{
		{"add", func() error {
			res, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"})
			id = res.Task.ID
			return err
		}, 2},
		{"complete", func() error { _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: id}); return err }, 1},
		{"undo", func() error { _, err := s.Undo(ctx, "c1"); return err }, 2},
		{"redo", func() error { _, err := s.Redo(ctx, "c1"); return err }, 1},
		{"uncomplete", func() error { _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: id}); return err }, 2},
		{"delete", func() error { _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: id}); return err }, 1},
		{"undo delete", func() error { _, err := s.Undo(ctx, "c1"); return err }, 2},
	}
	for _, st := range steps {
		if err := st.do(); err != nil {
			t.Fatalf("%s: %v", st.name, err)
		}
		if n := nextCount(t, counts, st.name); n != st.want {
			t.Errorf("after %s: count = %d, want %d", st.name, n, st.want)
		}
	}
}

func TestWatchPendingCountSendsOnlyChanges(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(domain.Task{ID: "todo", Day: today, Rank: "a"}))
	counts := watch(t, s)
	nextCount(t, counts, "on watch")

	// Neither changes the count: a title edit and a task added on a later day.
	title := "renamed"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: "todo", Title: &title}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "later", Day: today.AddDays(1)}); err != nil {
		t.Fatal(err)
	}
	// The marker: a change that does change the count must be the next value.
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "todo"}); err != nil {
		t.Fatal(err)
	}
	if n := nextCount(t, counts, "after complete"); n != 0 {
		t.Errorf("count = %d, want 0 (no value for the changes that kept the count)", n)
	}
}

func TestWatchPendingCountSlowReaderGetsLatest(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	counts := watch(t, s)
	other := watch(t, s)
	nextCount(t, counts, "on watch")
	nextCount(t, other, "on watch")

	for range 3 {
		if _, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, ch := range []<-chan int{counts, other} {
		if n := nextCount(t, ch, "after adds"); n != 3 {
			t.Errorf("count = %d, want the latest, 3", n)
		}
		assertNoCount(t, ch, "after the latest")
	}
}

func TestWatchPendingCountRecountsOnEveryWatch(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore())
	wctx, cancel := context.WithCancel(ctx)
	first := s.WatchPendingCount(wctx)
	if n := nextCount(t, first, "first watch"); n != 0 {
		t.Fatalf("first watch: count = %d, want 0", n)
	}
	cancel()
	waitClosed(t, first)

	// Unwatched: the stored count goes stale.
	res, err := s.AddTask(ctx, AddTask{Client: "c1", Title: "x"})
	if err != nil {
		t.Fatal(err)
	}
	counts := watch(t, s)
	if n := nextCount(t, counts, "second watch"); n != 1 {
		t.Fatalf("second watch: count = %d, want 1", n)
	}
	// Back to the stale value: it must still be sent.
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: res.Task.ID}); err != nil {
		t.Fatal(err)
	}
	if n := nextCount(t, counts, "after complete"); n != 0 {
		t.Errorf("after complete: count = %d, want 0", n)
	}
}

func TestWatchPendingCountDayRollover(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(
		domain.Task{ID: "today", Day: today, Rank: "a"},
		domain.Task{ID: "tomorrow", Day: today.AddDays(1), Rank: "a"},
		domain.Task{ID: "in3days", Day: today.AddDays(3), Rank: "a"},
	)
	clock := &settableClock{now: now}
	s, err := New(ctx, store, clock, WithDayCheck(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	counts := watch(t, s)
	if n := nextCount(t, counts, "on watch"); n != 1 {
		t.Fatalf("on watch: count = %d, want 1", n)
	}

	// The count changes: tomorrow's task is now today's.
	clock.set(now.AddDate(0, 0, 1))
	if n := nextCount(t, counts, "after midnight"); n != 2 {
		t.Errorf("after midnight: count = %d, want 2", n)
	}

	// The count stays: nothing new is planned for the day after.
	dayAfter := now.AddDate(0, 0, 2)
	clock.set(dayAfter)
	waitPendingDay(t, s, domain.DayOf(dayAfter))
	assertNoCount(t, counts, "rollover with the same count")
	// The marker: the next value is the one after the next rollover.
	clock.set(now.AddDate(0, 0, 3))
	if n := nextCount(t, counts, "third midnight"); n != 3 {
		t.Errorf("third midnight: count = %d, want 3", n)
	}
}

func TestWatchPendingCountNewWatchUpdatesExistingWatchers(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(
		domain.Task{ID: "today", Day: today, Rank: "a"},
		domain.Task{ID: "tomorrow", Day: today.AddDays(1), Rank: "a"},
	)
	clock := &settableClock{now: now}
	// The day watcher never fires during the test: only the new registration can see the
	// rollover.
	s, err := New(ctx, store, clock, WithDayCheck(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	a := watch(t, s)
	if n := nextCount(t, a, "A on watch"); n != 1 {
		t.Fatalf("A on watch: count = %d, want 1", n)
	}

	// A same-count registration sends nothing extra to A.
	b := watch(t, s)
	if n := nextCount(t, b, "B on watch"); n != 1 {
		t.Fatalf("B on watch: count = %d, want 1", n)
	}
	assertNoCount(t, a, "A after a same-count watch")

	// Midnight passes and C registers before any day check: A and B get the new count too.
	clock.set(now.AddDate(0, 0, 1))
	c := watch(t, s)
	if n := nextCount(t, c, "C on watch"); n != 2 {
		t.Fatalf("C on watch: count = %d, want 2", n)
	}
	assertNoCount(t, c, "C after its primed value")
	for name, ch := range map[string]<-chan int{"A": a, "B": b} {
		if n := nextCount(t, ch, name+" after midnight"); n != 2 {
			t.Errorf("%s after midnight: count = %d, want 2", name, n)
		}
	}
}

// waitPendingDay waits until the day watcher has checked day.
func waitPendingDay(t *testing.T, s *Service, day domain.Day) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		got := s.pendingDay
		s.mu.Unlock()
		if got == day {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pending day = %s, want %s", got, day)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestDayWatcherStopsWithLastWatcher(t *testing.T) {
	s := newService(t, newMemStore())
	ctx1, cancel1 := context.WithCancel(context.Background())
	ctx2, cancel2 := context.WithCancel(context.Background())
	first := s.WatchPendingCount(ctx1)
	second := s.WatchPendingCount(ctx2)
	s.mu.Lock()
	done := s.dayDone
	s.mu.Unlock()
	if done == nil {
		t.Fatal("no day watcher while watched")
	}

	cancel1()
	waitClosed(t, first)
	select {
	case <-done:
		t.Fatal("day watcher stopped while a watcher is left")
	default:
	}

	cancel2()
	waitClosed(t, second)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("day watcher still running after the last watcher left")
	}

	// A new watcher starts a new day watcher.
	third := watch(t, s)
	nextCount(t, third, "on watch")
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dayDone == nil || s.dayDone == done {
		t.Error("no new day watcher for a new watcher")
	}
}

func TestUntilNextLocalMidnight(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skipf("no tz data: %v", err)
	}
	tests := []struct {
		name string
		now  time.Time
		want time.Duration
	}{
		{"plain day", time.Date(2026, 12, 1, 9, 30, 0, 0, madrid), 14*time.Hour + 30*time.Minute},
		{"just before midnight", time.Date(2026, 12, 1, 23, 59, 59, 0, madrid), time.Second},
		{"at midnight", time.Date(2026, 12, 2, 0, 0, 0, 0, madrid), 24 * time.Hour},
		{"spring forward (23h day)", time.Date(2026, 3, 29, 0, 0, 0, 0, madrid), 23 * time.Hour},
		{"fall back (25h day)", time.Date(2026, 10, 25, 0, 0, 0, 0, madrid), 25 * time.Hour},
		{"after the fall back", time.Date(2026, 10, 25, 12, 0, 0, 0, madrid), 12 * time.Hour},
		{"end of year", time.Date(2026, 12, 31, 18, 0, 0, 0, madrid), 6 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := untilNextLocalMidnight(tt.now); got != tt.want {
				t.Errorf("untilNextLocalMidnight(%s) = %s, want %s", tt.now, got, tt.want)
			}
		})
	}
}

func TestWithDayCheckIgnoresNonPositive(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		s, err := New(context.Background(), newMemStore(), fixedClock(now), WithDayCheck(d))
		if err != nil {
			t.Fatal(err)
		}
		if s.dayCheck != DefaultDayCheck {
			t.Errorf("WithDayCheck(%v): dayCheck = %v, want %v", d, s.dayCheck, DefaultDayCheck)
		}
	}
}

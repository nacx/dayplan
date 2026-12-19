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
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// fakeSyncer is a Syncer whose attempts finish only when the test says so, one by one.
type fakeSyncer struct {
	mu       sync.Mutex
	paired   bool
	attempts []chan struct{}
	asked    chan struct{} // one send per Attempt
}

func newFakeSyncer(paired bool) *fakeSyncer {
	return &fakeSyncer{paired: paired, asked: make(chan struct{}, 16)}
}

func (f *fakeSyncer) Paired(context.Context) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.paired
}

func (f *fakeSyncer) Attempt(context.Context) <-chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	ch := make(chan struct{})
	f.attempts = append(f.attempts, ch)
	f.asked <- struct{}{}
	return ch
}

// waitAsked waits for the next Attempt call.
func (f *fakeSyncer) waitAsked(t *testing.T, what string) {
	t.Helper()
	select {
	case <-f.asked:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no sync attempt asked for", what)
	}
}

// finish ends the i-th attempt (0-based).
func (f *fakeSyncer) finish(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	close(f.attempts[i])
}

func (f *fakeSyncer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.attempts)
}

// countingClock counts the scheduler's looks at the clock.
type countingClock struct {
	*testutil.Settable
	n atomic.Int64
}

func (c *countingClock) Now() time.Time {
	c.n.Add(1)
	return c.Settable.Now()
}

// holdFixture returns a service over n open tasks on a settable clock at now, bound to a fake
// syncer, whose scheduler notices a moved clock within a millisecond, logging into the buffer.
func holdFixture(t *testing.T, n int, paired bool) (*Service, *testutil.Settable, *fakeSyncer, *memStore, *bytes.Buffer) {
	t.Helper()
	logs := &bytes.Buffer{}
	clock := testutil.NewSettable(now)
	store := newMemStore(openTasks(n)...)
	s, err := New(context.Background(), store, clock, WithReminderCheck(time.Millisecond),
		WithLogger(slog.New(slog.NewTextHandler(&lockedWriter{w: logs}, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	if err != nil {
		t.Fatal(err)
	}
	y := newFakeSyncer(paired)
	s.UseSyncer(y)
	return s, clock, y, store, logs
}

// lockedWriter serialises writes to a buffer shared with the test.
type lockedWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// wantHeld checks which reminders are held and still stored.
func wantHeld(t *testing.T, s *Service, what string, ids ...domain.ID) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.held) != len(ids) {
		t.Errorf("%s: %d held, want %d", what, len(s.held), len(ids))
	}
	for _, id := range ids {
		if _, ok := s.held[id]; !ok {
			t.Errorf("%s: %s not held", what, id)
		}
		if _, ok := s.reminders[id]; !ok {
			t.Errorf("%s: held %s is no longer stored", what, id)
		}
	}
}

func TestHoldFreshReminderNotHeld(t *testing.T) {
	s, clock, y, _, _ := holdFixture(t, 1, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	w := watchDue(t, s)
	clock.Set(remindAt(10, 0).Add(LateAfter - time.Second))
	wantDue(t, "fresh", nextDue(t, w, "fresh"), uid(1), remindAt(10, 0), false)
	if n := y.count(); n != 0 {
		t.Errorf("a fresh reminder asked for %d sync attempts", n)
	}
}

func TestHoldLateWaitsForTheAttempt(t *testing.T) {
	s, clock, y, store, logs := holdFixture(t, 1, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	clock.Set(remindAt(10, 5))
	w := watchDue(t, s)
	y.waitAsked(t, "late")
	wantHeld(t, s, "held", uid(1))

	y.finish(0)
	wantDue(t, "released", nextDue(t, w, "released"), uid(1), remindAt(10, 0), true)
	s.mu.Lock()
	assertReminders(t, s, store, map[domain.ID]time.Time{})
	s.mu.Unlock()
	wantHeld(t, s, "after release")
	out := logs.String()
	for _, want := range []string{"reminder held", "reminder hold released", "reason=synced", "task=" + string(uid(1))} {
		if !strings.Contains(out, want) {
			t.Errorf("logs miss %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "task 1") {
		t.Errorf("logs carry the title:\n%s", out)
	}
}

func TestHoldTimesOutAndFreshPassesBy(t *testing.T) {
	s, clock, y, _, logs := holdFixture(t, 2, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(10, 6))
	clock.Set(remindAt(10, 5).Add(55 * time.Second)) // held since 10:05:55, until 10:06:05
	w := watchDue(t, s)
	y.waitAsked(t, "late")

	// A fresh reminder during the hold is delivered at once; the late one stays held.
	clock.Set(remindAt(10, 6))
	wantDue(t, "fresh", nextDue(t, w, "fresh"), uid(2), remindAt(10, 6), false)
	wantHeld(t, s, "before the deadline", uid(1))

	clock.Set(remindAt(10, 6).Add(5 * time.Second))
	wantDue(t, "timed out", nextDue(t, w, "timed out"), uid(1), remindAt(10, 0), true)
	if !strings.Contains(logs.String(), "reason=\"timed out\"") {
		t.Errorf("logs miss the timeout reason:\n%s", logs.String())
	}
}

func TestHoldDropsWhatChanged(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(t *testing.T, s *Service)
		reason string
	}{
		{"cleared", func(t *testing.T, s *Service) {
			mustResult(t, "clear")(s.ClearReminder(context.Background(), ClearReminder{Client: "c2", ID: uid(1)}))
		}, "consumed, cleared or finished"},
		{"finished", func(t *testing.T, s *Service) {
			mustResult(t, "complete")(s.CompleteTask(context.Background(), CompleteTask{Client: "c2", ID: uid(1)}))
		}, "consumed, cleared or finished"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, clock, y, _, logs := holdFixture(t, 2, true)
			mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
			mustSetReminder(t, s, "c1", uid(2), remindAt(10, 30))
			clock.Set(remindAt(10, 5))
			w := watchDue(t, s)
			y.waitAsked(t, "late")
			tt.change(t, s)
			y.finish(0)
			// Marker: the next delivery is the later reminder, so the held one never was.
			clock.Set(remindAt(10, 30))
			wantDue(t, "marker", nextDue(t, w, "marker"), uid(2), remindAt(10, 30), false)
			wantHeld(t, s, "after")
			if !strings.Contains(logs.String(), "held reminder dropped") || !strings.Contains(logs.String(), tt.reason) {
				t.Errorf("logs miss the drop:\n%s", logs.String())
			}
		})
	}
}

func TestHoldMovedLaterWaitsForItsTime(t *testing.T) {
	s, clock, y, _, logs := holdFixture(t, 1, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	clock.Set(remindAt(10, 5))
	w := watchDue(t, s)
	y.waitAsked(t, "late")
	mustSetReminder(t, s, "c2", uid(1), remindAt(10, 30))
	y.finish(0)
	clock.Set(remindAt(10, 30))
	wantDue(t, "at its new time", nextDue(t, w, "at its new time"), uid(1), remindAt(10, 30), false)
	wantHeld(t, s, "after")
	if !strings.Contains(logs.String(), "reason=moved") {
		t.Errorf("logs miss the move:\n%s", logs.String())
	}
	if n := y.count(); n != 1 {
		t.Errorf("%d sync attempts, want 1", n)
	}
}

func TestHoldUnpairedOrUnbound(t *testing.T) {
	for _, tt := range []struct {
		name   string
		paired bool
		unbind bool
	}{{"unpaired", false, false}, {"no syncer", true, true}} {
		t.Run(tt.name, func(t *testing.T) {
			s, clock, y, _, _ := holdFixture(t, 1, tt.paired)
			if tt.unbind {
				s.UseSyncer(nil)
			}
			mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
			clock.Set(remindAt(10, 5))
			w := watchDue(t, s)
			wantDue(t, "at once", nextDue(t, w, "at once"), uid(1), remindAt(10, 0), true)
			if n := y.count(); n != 0 {
				t.Errorf("%d sync attempts, want 0", n)
			}
		})
	}
}

func TestHoldEachBatchWaitsForItsOwnAttempt(t *testing.T) {
	ctx := context.Background()
	s, clock, y, _, _ := holdFixture(t, 2, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(10, 0))
	mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: uid(2)}))
	clock.Set(remindAt(10, 5))
	w := watchDue(t, s)
	y.waitAsked(t, "first batch")

	// Reopening the task brings a second late reminder: a new hold with its own attempt.
	mustResult(t, "reopen")(s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: uid(2)}))
	y.waitAsked(t, "second batch")
	wantHeld(t, s, "both", uid(1), uid(2))

	y.finish(0)
	wantDue(t, "first batch", nextDue(t, w, "first batch"), uid(1), remindAt(10, 0), true)
	wantHeld(t, s, "second still held", uid(2))
	y.finish(1)
	wantDue(t, "second batch", nextDue(t, w, "second batch"), uid(2), remindAt(10, 0), true)
}

func TestHoldEndsWithTheWatchers(t *testing.T) {
	s, clock, y, store, _ := holdFixture(t, 1, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	clock.Set(remindAt(10, 5))
	ctx, cancel := context.WithCancel(context.Background())
	first := s.WatchReminders(ctx)
	y.waitAsked(t, "first watcher")
	cancel()
	for range first {
	}
	s.mu.Lock()
	done := s.remindersDone
	s.mu.Unlock()
	if done != nil {
		<-done
	}
	wantHeld(t, s, "no watcher")
	s.mu.Lock()
	assertReminders(t, s, store, map[domain.ID]time.Time{uid(1): remindAt(10, 0)})
	s.mu.Unlock()

	// The next watcher holds it again, with a new attempt.
	w := watchDue(t, s)
	y.waitAsked(t, "second watcher")
	y.finish(0) // the first watcher's attempt doesn't release the new hold
	wantHeld(t, s, "old attempt", uid(1))
	y.finish(1)
	wantDue(t, "after the new attempt", nextDue(t, w, "after the new attempt"), uid(1), remindAt(10, 0), true)
}

func TestHoldDoesNotSpin(t *testing.T) {
	// A held reminder is past due: the scheduler must sleep to the hold's deadline, not to its
	// instant (which would wake it every millisecond).
	clock := &countingClock{Settable: testutil.NewSettable(now)}
	s, err := New(context.Background(), newMemStore(openTasks(1)...), clock, WithReminderCheck(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	y := newFakeSyncer(true)
	s.UseSyncer(y)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	clock.Set(remindAt(10, 5))
	watchDue(t, s)
	y.waitAsked(t, "late")
	before := clock.n.Load()
	time.Sleep(100 * time.Millisecond)
	if looks := clock.n.Load() - before; looks > 10 {
		t.Errorf("the scheduler looked at the clock %d times in 100ms while holding: it spins", looks)
	}
}

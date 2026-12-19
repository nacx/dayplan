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
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/testutil"
)

// watchNext registers a next-reminder watcher for the test's lifetime.
func watchNext(t *testing.T, s *Service) <-chan time.Time {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return s.WatchNextReminder(ctx)
}

// wantNext reads the next value (it must be there already: every send happens under mu,
// before the command returns) and checks it; a zero want means none.
func wantNext(t *testing.T, ch <-chan time.Time, what string, want time.Time) {
	t.Helper()
	select {
	case got := <-ch:
		if !got.Equal(want) {
			t.Errorf("%s: next = %v, want %v", what, got, want)
		}
	default:
		t.Errorf("%s: no value sent, want %v", what, want)
	}
}

// wantNoNext checks that nothing was sent.
func wantNoNext(t *testing.T, ch <-chan time.Time, what string) {
	t.Helper()
	select {
	case got := <-ch:
		t.Errorf("%s: sent %v, want nothing", what, got)
	default:
	}
}

func TestWatchNextReminderFollowsChanges(t *testing.T) {
	ctx := context.Background()
	clock := testutil.NewSettable(now)
	s, err := New(ctx, newMemStore(openTasks(3)...), clock)
	if err != nil {
		t.Fatal(err)
	}
	ch := watchNext(t, s)
	wantNext(t, ch, "none first", time.Time{})

	mustSetReminder(t, s, "c1", uid(1), remindAt(11, 0))
	wantNext(t, ch, "set", remindAt(11, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(12, 0))
	wantNoNext(t, ch, "a later one")
	mustSetReminder(t, s, "c1", uid(3), remindAt(10, 0))
	wantNext(t, ch, "an earlier one", remindAt(10, 0))

	mustResult(t, "complete")(s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: uid(3)}))
	wantNext(t, ch, "earliest task completed", remindAt(11, 0))
	mustDo(t, "undo")(s.Undo(ctx, "c1"))
	wantNext(t, ch, "completion undone", remindAt(10, 0))
	mustDo(t, "delete")(s.DeleteTask(ctx, DeleteTask{Client: "c2", ID: uid(3)}))
	wantNext(t, ch, "earliest task deleted", remindAt(11, 0))
	mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: uid(1)}))
	wantNext(t, ch, "earliest cleared", remindAt(12, 0))
	mustResult(t, "clear")(s.ClearReminder(ctx, ClearReminder{Client: "c1", ID: uid(2)}))
	wantNext(t, ch, "last cleared", time.Time{})
}

func TestWatchNextReminderLatestValue(t *testing.T) {
	// A reader that doesn't read gets only the latest value, and every watcher is kept.
	s, err := New(context.Background(), newMemStore(openTasks(3)...), testutil.NewSettable(now))
	if err != nil {
		t.Fatal(err)
	}
	slow, other := watchNext(t, s), watchNext(t, s)
	for i, h := range []int{12, 11, 10} {
		mustSetReminder(t, s, "c1", uid(i+1), remindAt(h, 0))
	}
	wantNext(t, slow, "slow reader", remindAt(10, 0))
	wantNext(t, other, "other reader", remindAt(10, 0))
	// A new watcher gets the current value.
	wantNext(t, watchNext(t, s), "new watcher", remindAt(10, 0))
}

func TestWatchNextReminderConsumedAndOverdue(t *testing.T) {
	s, clock := schedulerFixture(t, newMemStore(openTasks(2)...))
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	mustSetReminder(t, s, "c1", uid(2), remindAt(11, 0))
	clock.Set(remindAt(10, 30))
	// Nobody consumes: the overdue reminder keeps its instant, in the past.
	ch := watchNext(t, s)
	wantNext(t, ch, "overdue", remindAt(10, 0))

	w := watchDue(t, s)
	nextDue(t, w, "consumed")
	select {
	case got := <-ch:
		if !got.Equal(remindAt(11, 0)) {
			t.Errorf("after consumption: next = %v, want 11:00", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("no value after the consumption")
	}
}

func TestWatchNextReminderKeepsAHeldReminder(t *testing.T) {
	s, clock, y, _, _ := holdFixture(t, 1, true)
	mustSetReminder(t, s, "c1", uid(1), remindAt(10, 0))
	clock.Set(remindAt(10, 5))
	watchDue(t, s)
	y.waitAsked(t, "held")
	wantNext(t, watchNext(t, s), "held", remindAt(10, 0))
}

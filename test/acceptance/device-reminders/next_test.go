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

package devicereminders_test

import (
	"context"
	"testing"
	"time"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-17: with reminders at T1 < T2 on live, open tasks, and an earlier one at T0 on a done task
// (and on a deleted task), the first WatchNextReminder message carries T1.
func TestAC17_NextReminderReportsTheEarliestActiveReminder(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	withReminder(t, c, "Second", at(11, 0))
	withReminder(t, c, "First", at(10, 0))
	done := withReminder(t, c, "Done", at(9, 30))
	harness.Complete(t, c, me, done.GetId())
	deleted := withReminder(t, c, "Deleted", at(9, 15))
	harness.Remove(t, c, me, deleted.GetId())

	wantNext(t, "first message", harness.WatchNextReminder(t, c), at(10, 0))
}

// AC-18: with no active reminder (none at all, or only on done tasks), the first
// WatchNextReminder message carries no instant.
func TestAC18_NextReminderReportsNone(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	wantNext(t, "no reminders, first message", harness.WatchNextReminder(t, c), time.Time{})

	harness.Add(t, c, me, "Without a reminder", nil)
	done := withReminder(t, c, "Done", at(9, 30))
	harness.Complete(t, c, me, done.GetId())
	wantNext(t, "only a done task's reminder, first message", harness.WatchNextReminder(t, c), time.Time{})
}

// AC-19: a WatchNextReminder watcher gets the new earliest instant (or none) after each local
// change: a reminder set earlier, the earliest cleared, its task completed, the completion
// undone, the earliest consumed, and the last one cleared.
func TestAC19_NextReminderFollowsLocalChanges(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	first := withReminder(t, c, "First", at(10, 0))
	second := withReminder(t, c, "Second", at(11, 0))
	other := harness.Add(t, c, me, "Other", nil)
	w := harness.WatchNextReminder(t, c)
	wantNext(t, "on watch", w, at(10, 0))

	for _, s := range []struct {
		name string
		do   func()
		want time.Time
	}{
		{"set earlier", func() { harness.SetReminder(t, c, me, other.GetId(), at(9, 30)) }, at(9, 30)},
		{"earliest cleared", func() { harness.ClearReminder(t, c, me, other.GetId()) }, at(10, 0)},
		{"its task completed", func() { harness.Complete(t, c, me, first.GetId()) }, at(11, 0)},
		{"completion undone", func() { harness.Undo(t, c, me) }, at(10, 0)},
		{"earliest consumed", func() {
			rw := harness.WatchReminders(t, c)
			r.Clock.Set(at(10, 0))
			wantDue(t, "consumed at its time", rw.Next(t), first, at(10, 0), false)
		}, at(11, 0)},
		{"last one cleared", func() { harness.ClearReminder(t, c, me, second.GetId()) }, time.Time{}},
	} {
		s.do()
		wantNext(t, "after "+s.name, w, s.want)
	}
}

// AC-20: a WatchNextReminder watcher on replica B gets the new value when a change from A that
// sets, moves, clears or consumes the earliest reminder is applied on B.
func TestAC20_NextReminderFollowsRemoteChanges(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	withReminder(t, cb, "Later, on B", at(12, 0))
	w := harness.WatchNextReminder(t, cb)
	wantNext(t, "on watch", w, at(12, 0))

	var task string
	for _, s := range []struct {
		name string
		do   func()
		want time.Time
	}{
		{"set on A", func() { task = withReminder(t, ca, "From A", at(10, 0)).GetId() }, at(10, 0)},
		{"moved on A", func() { harness.SetReminder(t, ca, me, task, at(9, 30)) }, at(9, 30)},
		{"cleared on A", func() { harness.ClearReminder(t, ca, me, task) }, at(12, 0)},
		{"set again on A", func() { harness.SetReminder(t, ca, me, task, at(10, 0)) }, at(10, 0)},
		{"consumed on A", func() {
			rw := harness.WatchReminders(t, ca)
			a.Clock.Set(at(10, 0))
			if got := rw.Next(t); got.GetTaskId() != task {
				t.Fatalf("A delivered %s, want %s", got.GetTaskId(), task)
			}
		}, at(12, 0)},
	} {
		s.do()
		harness.Exchange(t, a, b)
		wantNext(t, "after "+s.name, w, s.want)
	}
}

// AC-21: a WatchNextReminder watcher that doesn't read while the value changes many times gets
// the latest value when it reads again and is not aborted; a change that leaves the value the
// same sends nothing. Over the API, values already sent before the reader resumes may precede the
// latest one, so the check is that the values read are distinct, in the order of the changes, and
// end at the latest; the core's port gives exactly the latest value.
func TestAC21_NextReminderIsALatestValueStream(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	task := withReminder(t, c, "Moving", at(10, 0))
	w := harness.WatchNextReminder(t, c)
	wantNext(t, "on watch", w, at(10, 0))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	port := r.Planner().WatchNextReminder(ctx)
	select {
	case got := <-port:
		if !got.Equal(at(10, 0)) {
			t.Errorf("core port, first value %s, want %s", got.Format(time.RFC3339), at(10, 0).Format(time.RFC3339))
		}
	case <-ctx.Done():
		t.Fatal("core port: no first value")
	}

	// Many changes, nobody reading: 10:00 → 10:01 → … → 13:20 (each a new value).
	const changes = 200
	order := map[time.Time]int{at(10, 0): 0}
	for i := 1; i <= changes; i++ {
		v := at(10, 0).Add(time.Duration(i) * time.Minute)
		harness.SetReminder(t, c, me, task.GetId(), v)
		order[v] = i
	}
	latest := at(10, 0).Add(changes * time.Minute)

	select {
	case got := <-port:
		if !got.Equal(latest) {
			t.Errorf("core port, slow reader: %s, want the latest %s", got.Format(time.RFC3339), latest.Format(time.RFC3339))
		}
	case <-ctx.Done():
		t.Fatal("core port, slow reader: no value (closed or never sent)")
	}

	prev := 0
	for {
		got, ok := w.Next(t)
		i, known := order[got]
		if !ok || !known || i <= prev {
			t.Fatalf("API, slow reader: read %s (set %v) after change %d, want a later value of the changes, ending at %s",
				got.Format(time.RFC3339), ok, prev, latest.Format(time.RFC3339))
		}
		if prev = i; i == changes {
			break
		}
	}

	// The same value again (a reminder later than the earliest) sends nothing: the next message
	// is the following change.
	withReminder(t, c, "Later than the earliest", at(14, 0))
	harness.SetReminder(t, c, me, task.GetId(), at(9, 45))
	wantNext(t, "API, after an unchanged value then a change", w, at(9, 45))
	select {
	case got := <-port:
		if !got.Equal(at(9, 45)) {
			t.Errorf("core port, after an unchanged value then a change: %s, want %s", got.Format(time.RFC3339), at(9, 45).Format(time.RFC3339))
		}
	case <-ctx.Done():
		t.Fatal("core port: no value after the change")
	}
}

// AC-22: with nobody watching WatchReminders and an active reminder at T overdue, WatchNextReminder
// carries T, in the past, because the reminder was not consumed.
func TestAC22_NextReminderWorksWithoutAReminderWatcher(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	task := withReminder(t, c, "Call the bank", at(9, 30))
	r.Clock.Set(at(10, 0))

	wantNext(t, "first message", harness.WatchNextReminder(t, c), at(9, 30))
	wantReminder(t, "not consumed", c, task.GetId(), at(9, 30))
}

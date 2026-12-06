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

package reminders_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/prototext"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-10: at its time a pending reminder is delivered exactly once to every watcher, with the
// task's current title and own day and without the notes, not late; the task no longer has a
// reminder (consumed), and watching clients see that change.
func TestAC10_DeliveryAtTheTime(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	const notes = "account number 1234"
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetNotes(t, c, clientA, task.GetId(), notes)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 10, 0))
	// Edited before it is due: the delivery carries the current title.
	harness.SetTitle(t, c, clientA, task.GetId(), "Call the bank after lunch")
	w1 := harness.WatchReminders(t, c)
	w2 := harness.WatchReminders(t, c)
	changes := harness.Watch(t, c)

	clock.Set(at(0, 10, 0))

	for i, w := range []*harness.ReminderWatcher{w1, w2} {
		got := w.Next(t)
		wantDue(t, fmt.Sprintf("watcher %d", i+1), got, task, "Call the bank after lunch", at(0, 10, 0), false)
		if strings.Contains(prototext.Format(got), notes) {
			t.Errorf("watcher %d: the delivered reminder carries the notes: %v", i+1, got)
		}
	}
	ev := changes.Next(t)
	if got := harness.Upserted(ev, task.GetId()); got == nil {
		t.Errorf("consumption: the watched change doesn't carry the task: %v", ev)
	} else {
		wantReminder(t, "consumed (watched change)", got, time.Time{})
	}
	wantReminder(t, "consumed (fresh read)", harness.All(t, c).Task(t, task.GetId()), time.Time{})

	// Exactly once: the next delivery on both watchers is a later marker.
	m := marker(t, c, at(0, 10, 30))
	clock.Set(at(0, 10, 30))
	wantDue(t, "watcher 1, next delivery", w1.Next(t), m, "Marker", at(0, 10, 30), false)
	wantDue(t, "watcher 2, next delivery", w2.Next(t), m, "Marker", at(0, 10, 30), false)
}

// AC-12: reminders that came due while dayplan was not running are delivered on the next launch,
// one each in time order, marked late, and not again on a later launch.
func TestAC12_MissedWhileQuit(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	first := harness.Add(t, c, clientA, "First missed", nil)
	second := harness.Add(t, c, clientA, "Second missed", nil)
	future := harness.Add(t, c, clientA, "Not yet due", nil)
	harness.SetReminder(t, c, clientA, second.GetId(), at(0, 10, 30))
	harness.SetReminder(t, c, clientA, first.GetId(), at(0, 10, 0))
	harness.SetReminder(t, c, clientA, future.GetId(), at(0, 15, 0))

	// Quit at 09:00, launched again at 12:00.
	clock.Set(at(0, 12, 0))
	c = stack.Restart(t)
	w := harness.WatchReminders(t, c)

	wantDue(t, "launch, first delivery", w.Next(t), first, "First missed", at(0, 10, 0), true)
	wantDue(t, "launch, second delivery", w.Next(t), second, "Second missed", at(0, 10, 30), true)
	wantReminder(t, "first consumed", harness.All(t, c).Task(t, first.GetId()), time.Time{})
	wantReminder(t, "second consumed", harness.All(t, c).Task(t, second.GetId()), time.Time{})
	wantReminder(t, "not yet due", harness.All(t, c).Task(t, future.GetId()), at(0, 15, 0))

	// A later launch delivers neither again: the next delivery is a marker.
	c = stack.Restart(t)
	w = harness.WatchReminders(t, c)
	m := marker(t, c, at(0, 12, 30))
	clock.Set(at(0, 12, 30))
	wantDue(t, "later launch, first delivery", w.Next(t), m, "Marker", at(0, 12, 30), false)
}

// AC-13: reminders whose time passed while the Mac slept (the clock jumps with dayplan running)
// are delivered on wake, once each, marked late.
func TestAC13_MissedWhileAsleep(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	first := harness.Add(t, c, clientA, "First missed", nil)
	second := harness.Add(t, c, clientA, "Second missed", nil)
	future := harness.Add(t, c, clientA, "Not yet due", nil)
	harness.SetReminder(t, c, clientA, first.GetId(), at(0, 9, 30))
	harness.SetReminder(t, c, clientA, second.GetId(), at(0, 10, 0))
	harness.SetReminder(t, c, clientA, future.GetId(), at(0, 13, 0))
	w := harness.WatchReminders(t, c)

	// Asleep from 09:00 to 12:00.
	clock.Set(at(0, 12, 0))

	wantDue(t, "wake, first delivery", w.Next(t), first, "First missed", at(0, 9, 30), true)
	wantDue(t, "wake, second delivery", w.Next(t), second, "Second missed", at(0, 10, 0), true)

	// Once each, and the future one stays pending: the next delivery is a marker.
	m := marker(t, c, at(0, 12, 30))
	clock.Set(at(0, 12, 30))
	wantDue(t, "after wake, next delivery", w.Next(t), m, "Marker", at(0, 12, 30), false)
	wantReminder(t, "not yet due", harness.All(t, c).Task(t, future.GetId()), at(0, 13, 0))
}

// AC-24: a pending reminder survives a restart before its time and is delivered at its time.
func TestAC24_PersistAcrossRestarts(t *testing.T) {
	stack, clock := newStack(t)
	c := stack.Client()
	task := harness.Add(t, c, clientA, "Call the bank", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), at(0, 10, 0))

	c = stack.Restart(t)
	wantReminder(t, "after restart", harness.All(t, c).Task(t, task.GetId()), at(0, 10, 0))

	w := harness.WatchReminders(t, c)
	clock.Set(at(0, 10, 0))
	wantDue(t, "at its time after restart", w.Next(t), task, "Call the bank", at(0, 10, 0), false)
}

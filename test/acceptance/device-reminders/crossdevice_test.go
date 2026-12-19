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
	"testing"
	"time"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: a reminder consumed on A (watched, at its time) is never delivered on B once A's changes
// reach B before B's clock reaches it, even after B's clock passes it; B lists the task with no
// reminder.
func TestAC1_ConsumptionSyncsAndSuppressesDeliveryElsewhere(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 30))
	harness.Exchange(t, a, b)
	wantReminder(t, "B knows the reminder", cb, task.GetId(), at(9, 30))
	m := marker(t, cb, at(9, 31))
	wa, wb := harness.WatchReminders(t, ca), harness.WatchReminders(t, cb)

	a.Clock.Set(at(9, 30))
	wantDue(t, "A at its time", wa.Next(t), task, at(9, 30), false)
	wantReminder(t, "A consumed it", ca, task.GetId(), time.Time{})

	harness.Exchange(t, a, b)
	wantReminder(t, "B after A's changes", cb, task.GetId(), time.Time{})
	b.Clock.Set(at(9, 30))
	b.Clock.Set(at(9, 31))
	wantDue(t, "B past its time, next delivery", wb.Next(t), m, at(9, 31), false)
	wantReminder(t, "B lists it with no reminder", cb, task.GetId(), time.Time{})
}

// AC-2: A moves a reminder at T to T+10m and the change reaches B before T: B delivers nothing
// at T and delivers it once at T+10m, not late.
func TestAC2_RemoteSnoozeMovesTheDelivery(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 30))
	harness.Exchange(t, a, b)
	m1 := marker(t, cb, at(9, 30))
	m2 := marker(t, cb, at(9, 41))
	w := harness.WatchReminders(t, cb)

	harness.SetReminder(t, ca, me, task.GetId(), at(9, 40))
	harness.Exchange(t, a, b)
	wantReminder(t, "B after the snooze", cb, task.GetId(), at(9, 40))

	b.Clock.Set(at(9, 30))
	wantDue(t, "B at the old time, next delivery", w.Next(t), m1, at(9, 30), false)
	b.Clock.Set(at(9, 40))
	wantDue(t, "B at the new time", w.Next(t), task, at(9, 40), false)
	b.Clock.Set(at(9, 41))
	wantDue(t, "B after the new time, next delivery (once)", w.Next(t), m2, at(9, 41), false)
}

// AC-3: A clears a reminder and the change reaches B before its time: B never delivers it.
func TestAC3_RemoteClearCancelsDelivery(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 30))
	harness.Exchange(t, a, b)
	m := marker(t, cb, at(9, 31))
	w := harness.WatchReminders(t, cb)

	harness.ClearReminder(t, ca, me, task.GetId())
	harness.Exchange(t, a, b)
	wantReminder(t, "B after the clear", cb, task.GetId(), time.Time{})

	b.Clock.Set(at(9, 30))
	b.Clock.Set(at(9, 31))
	wantDue(t, "B past the old time, next delivery", w.Next(t), m, at(9, 31), false)
}

// AC-4: a reminder set on A reaches B (watching) before its time: B delivers it once at its time,
// not late.
func TestAC4_ReminderSetElsewhereIsDeliveredLocally(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	m := marker(t, cb, at(9, 31))
	w := harness.WatchReminders(t, cb)

	task := withReminder(t, ca, "Call the bank", at(9, 30))
	harness.Exchange(t, a, b)

	b.Clock.Set(at(9, 30))
	wantDue(t, "B at its time", w.Next(t), task, at(9, 30), false)
	wantReminder(t, "B consumed it", cb, task.GetId(), time.Time{})
	b.Clock.Set(at(9, 31))
	wantDue(t, "B after its time, next delivery (once)", w.Next(t), m, at(9, 31), false)
}

// AC-5: A and B both know a reminder and both watch, with no sync between them: when both clocks
// reach its time, each delivers it once.
func TestAC5_BothDevicesDeliverAtTheSameMoment(t *testing.T) {
	a, b := newReplica(t), newReplica(t)
	ca, cb := a.Client(), b.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 30))
	harness.Exchange(t, a, b)
	for _, r := range []struct {
		name  string
		rep   *harness.Replica
		watch *harness.ReminderWatcher
	}{
		{"A", a, harness.WatchReminders(t, ca)},
		{"B", b, harness.WatchReminders(t, cb)},
	} {
		m := marker(t, r.rep.Client(), at(9, 31))
		r.rep.Clock.Set(at(9, 30))
		wantDue(t, r.name+" at its time", r.watch.Next(t), task, at(9, 30), false)
		r.rep.Clock.Set(at(9, 31))
		wantDue(t, r.name+" after its time, next delivery (once)", r.watch.Next(t), m, at(9, 31), false)
	}
}

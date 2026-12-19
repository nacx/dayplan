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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// The hold tests run on a replica whose core asks a harness.FakeSyncer: "a sync attempt
// finishes" is FakeSyncer.Finish (with an Exchange first when the pass brings news), and "the
// reminder is held" is observed as its attempt being asked for (WaitAttempt) and a fresh marker
// due at the same moment being the next delivery instead of it. The clock only moves when the
// test moves it, so the 10 s cap never runs out unless a test says so.

// AC-6: on a paired device watching reminders, with no sync attempt ever finishing, a reminder
// that comes due less than a minute overdue is delivered at once, not late.
func TestAC6_FreshReminderOnAPairedDeviceIsDeliveredAtOnce(t *testing.T) {
	r, _ := pairedReplica(t)
	c := r.Client()
	onTime := withReminder(t, c, "On time", at(9, 30))
	almost := withReminder(t, c, "Almost a minute overdue", at(9, 31))
	w := harness.WatchReminders(t, c)

	r.Clock.Set(at(9, 30))
	wantDue(t, "due now", w.Next(t), onTime, at(9, 30), false)
	r.Clock.Set(atSec(9, 31, 59))
	wantDue(t, "59 s overdue", w.Next(t), almost, at(9, 31), false)
	wantReminder(t, "consumed", c, almost.GetId(), time.Time{})
}

// AC-7: on a paired device whose clock is 5 minutes past a stored reminder when a watcher
// starts, the reminder is held (not delivered, still stored, a sync attempt started) until an
// attempt that started after that moment finishes; then it is delivered once, marked late, and
// consumed.
func TestAC7_LateReminderWaitsForASyncAttempt(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	late := withReminder(t, c, "Call the bank", at(9, 1))
	m1 := marker(t, c, at(9, 6))
	m2 := marker(t, c, at(9, 7))

	r.Clock.Set(at(9, 6)) // quit since 09:00, launched at 09:06
	w := harness.WatchReminders(t, c)
	wantDue(t, "on watch, first delivery (the fresh marker, not the late one)", w.Next(t), m1, at(9, 6), false)
	y.WaitAttempt(t, 1)
	wantReminder(t, "held", c, late.GetId(), at(9, 1))

	y.Finish()
	wantDue(t, "after the attempt finished", w.Next(t), late, at(9, 1), true)
	wantReminder(t, "consumed", c, late.GetId(), time.Time{})
	r.Clock.Set(at(9, 7))
	wantDue(t, "next delivery (once)", w.Next(t), m2, at(9, 7), false)
}

// AC-8: a paired device B holding a late reminder never delivers it when its sync attempt
// finishes bringing A's consumption; nor when it brings a clear, the task completed or the task
// deleted on A (the hold's re-evaluation).
func TestAC8_LateReminderConsumedElsewhereIsDropped(t *testing.T) {
	for _, tc := range []struct {
		name string
		// elsewhere does it on A (watched by wa, clock at 09:00) for the task.
		elsewhere func(t *testing.T, a *harness.Replica, wa *harness.ReminderWatcher, task *dayplanv1.Task)
	}{
		{"consumed", func(t *testing.T, a *harness.Replica, wa *harness.ReminderWatcher, task *dayplanv1.Task) {
			a.Clock.Set(at(9, 1))
			wantDue(t, "A at its time", wa.Next(t), task, at(9, 1), false)
		}},
		{"cleared", func(t *testing.T, a *harness.Replica, _ *harness.ReminderWatcher, task *dayplanv1.Task) {
			harness.ClearReminder(t, a.Client(), me, task.GetId())
		}},
		{"task completed", func(t *testing.T, a *harness.Replica, _ *harness.ReminderWatcher, task *dayplanv1.Task) {
			harness.Complete(t, a.Client(), me, task.GetId())
		}},
		{"task deleted", func(t *testing.T, a *harness.Replica, _ *harness.ReminderWatcher, task *dayplanv1.Task) {
			harness.Remove(t, a.Client(), me, task.GetId())
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newReplica(t)
			b, y := pairedReplica(t)
			ca, cb := a.Client(), b.Client()
			task := withReminder(t, ca, "Call the bank", at(9, 1))
			harness.Exchange(t, a, b)
			m1 := marker(t, cb, at(9, 6))
			m2 := marker(t, cb, at(9, 7))
			wa := harness.WatchReminders(t, ca)
			tc.elsewhere(t, a, wa, task)

			// B was quit (or asleep) and learns nothing until its attempt.
			b.Clock.Set(at(9, 6))
			wb := harness.WatchReminders(t, cb)
			wantDue(t, "B on watch, first delivery", wb.Next(t), m1, at(9, 6), false)
			y.WaitAttempt(t, 1)

			harness.Exchange(t, a, b) // the attempt's pull
			y.Finish()
			b.Clock.Set(at(9, 7)) // well past the 10 s cap too
			wantDue(t, "B after the attempt, next delivery", wb.Next(t), m2, at(9, 7), false)
			if tc.name != "task deleted" {
				wantReminder(t, "B lists it", cb, task.GetId(), time.Time{})
			}
		})
	}
}

// AC-9: a paired device holding a late reminder delivers it at once, marked late, when a sync
// attempt finishes with an error: the fake's Finish stands for any outcome (the offline,
// worker-error and unauthorized outcomes of the real client are TestAC9_FailedAttemptOnTheDesktop
// and the syncclient unit tests).
func TestAC9_FailedSyncAttemptReleasesTheHold(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	late := withReminder(t, c, "Call the bank", at(9, 1))
	m := marker(t, c, at(9, 6))
	r.Clock.Set(at(9, 6))
	w := harness.WatchReminders(t, c)
	wantDue(t, "on watch, first delivery", w.Next(t), m, at(9, 6), false)
	y.WaitAttempt(t, 1)

	y.Finish() // the attempt failed (offline)
	wantDue(t, "after the failed attempt", w.Next(t), late, at(9, 1), true)
	wantReminder(t, "consumed", c, late.GetId(), time.Time{})
}

// AC-10: a paired device holding a late reminder with no sync attempt finishing delivers it,
// marked late, once its clock is 10 seconds past the moment the reminder was held, and not
// before.
func TestAC10_HoldLastsAtMostTenSeconds(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	late := withReminder(t, c, "Call the bank", at(9, 1))
	m := marker(t, c, at(9, 7))
	w := harness.WatchReminders(t, c)

	held := atSec(9, 6, 55)
	r.Clock.Set(held)
	y.WaitAttempt(t, 1) // held at 09:06:55

	// 9 s into the hold: the marker (fresh, 9 s overdue) is the next delivery, not the late one.
	r.Clock.Set(held.Add(core.HoldMax - time.Second))
	wantDue(t, "9 s into the hold, next delivery", w.Next(t), m, at(9, 7), false)
	wantReminder(t, "still held", c, late.GetId(), at(9, 1))

	r.Clock.Set(held.Add(core.HoldMax))
	wantDue(t, "10 s into the hold", w.Next(t), late, at(9, 1), true)
	wantReminder(t, "consumed", c, late.GetId(), time.Time{})
	if n := y.Calls(); n != 1 {
		t.Errorf("the core asked for %d sync attempts, want 1", n)
	}
}

// AC-11: an attempt that was already in progress when a late reminder was held doesn't release
// it when it finishes; the reminder stays held until the attempt asked for after the hold
// finishes. Seen from the core, the earlier pass finishing is its pull being applied (unrelated
// news through ApplyRemote) without the hold's own attempt finishing. The sync client's pass
// numbering (a pass in flight at Attempt doesn't count) is its unit test.
func TestAC11_EarlierAttemptDoesNotReleaseTheHold(t *testing.T) {
	a := newReplica(t)
	b, y := pairedReplica(t)
	ca, cb := a.Client(), b.Client()
	late := withReminder(t, cb, "Call the bank", at(9, 1))
	m1 := marker(t, cb, at(9, 6))
	m2 := marker(t, cb, at(9, 7))

	b.Clock.Set(at(9, 6))
	w := harness.WatchReminders(t, cb)
	wantDue(t, "on watch, first delivery", w.Next(t), m1, at(9, 6), false)
	y.WaitAttempt(t, 1)

	// The earlier pass finishes: it brings A's unrelated change.
	other := harness.Add(t, ca, me, "Unrelated, from A", nil)
	harness.Exchange(t, a, b)
	harness.All(t, cb).Task(t, other.GetId())
	wantReminder(t, "still held after the earlier pass", cb, late.GetId(), at(9, 1))

	y.Finish()
	wantDue(t, "after the hold's attempt finished", w.Next(t), late, at(9, 1), true)
	b.Clock.Set(at(9, 7))
	wantDue(t, "next delivery (once)", w.Next(t), m2, at(9, 7), false)
}

// AC-12: a paired device that has already completed sync attempts since launch still holds a
// reminder that a clock jump (sleep and wake) leaves a minute or more overdue, as in AC-7.
func TestAC12_LateAfterSleepIsHeldToo(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	first := withReminder(t, c, "Before sleeping", at(9, 1))
	asleep := withReminder(t, c, "Due while asleep", at(9, 10))
	m := marker(t, c, at(10, 0))
	w := harness.WatchReminders(t, c)

	// An attempt completes after launch (a first late reminder held and released).
	r.Clock.Set(at(9, 3))
	y.WaitAttempt(t, 1)
	y.Finish()
	wantDue(t, "the first late reminder", w.Next(t), first, at(9, 1), true)

	// Asleep from 09:03 to 10:00.
	r.Clock.Set(at(10, 0))
	wantDue(t, "on wake, first delivery (the fresh marker)", w.Next(t), m, at(10, 0), false)
	y.WaitAttempt(t, 2)
	wantReminder(t, "held after wake", c, asleep.GetId(), at(9, 10))

	y.Finish()
	wantDue(t, "after the attempt finished", w.Next(t), asleep, at(9, 10), true)
}

// AC-13: while a late reminder is held, another reminder that comes due fresh is delivered at
// once, and the late one stays held.
func TestAC13_FreshReminderIsNotBlockedByAHold(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	late := withReminder(t, c, "Call the bank", at(9, 1))
	fresh := withReminder(t, c, "Fresh", at(9, 6))
	w := harness.WatchReminders(t, c)

	r.Clock.Set(atSec(9, 5, 55))
	y.WaitAttempt(t, 1) // held at 09:05:55

	r.Clock.Set(at(9, 6)) // 5 s into the hold
	wantDue(t, "the fresh one during the hold", w.Next(t), fresh, at(9, 6), false)
	wantReminder(t, "the late one still held", c, late.GetId(), at(9, 1))

	y.Finish()
	wantDue(t, "the late one after the attempt", w.Next(t), late, at(9, 1), true)
}

// AC-14: when the attempt of a held late reminder brings a change moving it to a future instant,
// nothing is delivered now, and it is delivered once, not late, at the new instant.
func TestAC14_ReminderMovedLaterDuringAHoldWaitsForItsNewTime(t *testing.T) {
	a := newReplica(t)
	b, y := pairedReplica(t)
	ca, cb := a.Client(), b.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 1))
	harness.Exchange(t, a, b)
	harness.SetReminder(t, ca, me, task.GetId(), at(9, 20)) // snoozed on A, not yet synced
	m1 := marker(t, cb, at(9, 6))
	m2 := marker(t, cb, at(9, 7))
	m3 := marker(t, cb, at(9, 21))

	b.Clock.Set(at(9, 6))
	w := harness.WatchReminders(t, cb)
	wantDue(t, "on watch, first delivery", w.Next(t), m1, at(9, 6), false)
	y.WaitAttempt(t, 1)

	harness.Exchange(t, a, b) // the attempt's pull
	y.Finish()
	b.Clock.Set(at(9, 7))
	wantDue(t, "after the attempt, next delivery (nothing now)", w.Next(t), m2, at(9, 7), false)
	wantReminder(t, "moved", cb, task.GetId(), at(9, 20))

	b.Clock.Set(at(9, 20))
	wantDue(t, "at the new instant", w.Next(t), task, at(9, 20), false)
	b.Clock.Set(at(9, 21))
	wantDue(t, "next delivery (once)", w.Next(t), m3, at(9, 21), false)
}

// AC-15: an unpaired device delivers a reminder 5 minutes overdue at once, marked late, when a
// watcher starts, as before this feature: whether its core has a sync client that reports
// unpaired or none at all.
func TestAC15_UnpairedDevicesDoNotHold(t *testing.T) {
	for _, tc := range []struct {
		name string
		bind func(r *harness.Replica) *harness.FakeSyncer
	}{
		{"sync client unpaired", func(r *harness.Replica) *harness.FakeSyncer {
			y := harness.NewFakeSyncer(false)
			r.Planner().UseSyncer(y)
			return y
		}},
		{"no sync client", func(*harness.Replica) *harness.FakeSyncer { return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newReplica(t)
			y := tc.bind(r)
			c := r.Client()
			late := withReminder(t, c, "Call the bank", at(9, 1))
			m := marker(t, c, at(9, 7))

			r.Clock.Set(at(9, 6))
			w := harness.WatchReminders(t, c)
			wantDue(t, "on watch", w.Next(t), late, at(9, 1), true)
			wantReminder(t, "consumed", c, late.GetId(), time.Time{})
			r.Clock.Set(at(9, 7))
			wantDue(t, "next delivery (once)", w.Next(t), m, at(9, 7), false)
			if y != nil && y.Calls() != 0 {
				t.Errorf("the core asked an unpaired sync client for %d attempts, want none", y.Calls())
			}
		})
	}
}

// AC-16: when every reminder watcher leaves during a hold, the reminder stays stored, and a
// watcher connecting later gets it only after a new hold (a new attempt finishing).
func TestAC16_HeldReminderSurvivesTheWatcherLeaving(t *testing.T) {
	r, y := pairedReplica(t)
	c := r.Client()
	late := withReminder(t, c, "Call the bank", at(9, 1))
	m1 := marker(t, c, at(9, 6))
	m2 := marker(t, c, at(9, 7))

	r.Clock.Set(at(9, 6))
	first := watchCore(t, r)
	if d := first.next(t); string(d.TaskID) != m1.GetId() {
		t.Fatalf("on watch, first delivery: %s (late %v), want the fresh marker %s", d.TaskID, d.Late, m1.GetId())
	}
	y.WaitAttempt(t, 1)
	first.leave(t)
	wantReminder(t, "after the watcher left", c, late.GetId(), at(9, 1))

	// Later (past the first hold's cap), a watcher connects again.
	r.Clock.Set(at(9, 7))
	w := harness.WatchReminders(t, c)
	wantDue(t, "new watcher, first delivery (the fresh marker)", w.Next(t), m2, at(9, 7), false)
	y.WaitAttempt(t, 2)
	wantReminder(t, "held again", c, late.GetId(), at(9, 1))

	y.Finish()
	wantDue(t, "after the new attempt finished", w.Next(t), late, at(9, 1), true)
	wantReminder(t, "consumed", c, late.GetId(), time.Time{})
}

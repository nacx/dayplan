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

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// The Desktop variants run the hold against the real sync client, wired to the core as main
// wires it (harness.NewDesktopWith binds it with UseSyncer), on a real worker. The client is
// paired through `dayplan sync pair`; it either isn't started (a pass is SyncOnce) or is started
// with timings that never start a pass on their own, so only the hold's attempt can.

// AC-7: a paired desktop launched 5 minutes after a stored reminder holds it (not delivered,
// still stored) before its sync client has run; the next sync pass releases it, delivered once,
// marked late, and consumed. A running client starts that pass itself for the hold.
func TestAC7_LateReminderWaitsForASyncAttemptOnTheDesktop(t *testing.T) {
	t.Run("pass after the hold", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d := newDesktop(t)
		pairAll(t, st, d)
		c := d.Stack.Client()
		late := withReminder(t, c, "Call the bank", at(9, 1))
		m1 := marker(t, c, at(9, 6))
		m2 := marker(t, c, at(9, 7))

		d.Clock.Set(at(9, 6)) // launched at 09:06; the client hasn't started yet
		w := harness.WatchReminders(t, c)
		wantDue(t, "on watch, first delivery (the fresh marker)", w.Next(t), m1, at(9, 6), false)
		wantReminder(t, "held", c, late.GetId(), at(9, 1))

		syncOnce(t, "the pass after the hold", d)
		wantDue(t, "after the pass", w.Next(t), late, at(9, 1), true)
		wantReminder(t, "consumed", c, late.GetId(), time.Time{})
		d.Clock.Set(at(9, 7))
		wantDue(t, "next delivery (once)", w.Next(t), m2, at(9, 7), false)
	})

	t.Run("a running client starts the attempt", func(t *testing.T) {
		st := harness.NewSyncStack(t)
		d := newDesktop(t, syncclient.WithPoll(time.Hour))
		pairAll(t, st, d)
		c := d.Stack.Client()
		late := withReminder(t, c, "Call the bank", at(9, 1))
		d.Start()
		eventually(t, 10*time.Second, "the client's first pass succeeds", func() bool {
			s := d.Status()
			return s.LastSuccessMs != 0 && s.Pending == 0
		})

		// Asleep until 09:06: nothing but the hold's attempt starts a pass now, and the clock
		// stays at 09:06, so the 10 s cap never releases it.
		d.Clock.Set(at(9, 6))
		w := harness.WatchReminders(t, c)
		wantDue(t, "after the attempt the hold started", w.Next(t), late, at(9, 1), true)
		wantReminder(t, "consumed", c, late.GetId(), time.Time{})
	})
}

// AC-8: desktop B, holding a late reminder that desktop A already consumed and synced, never
// delivers it once its sync pass brings A's consumption.
func TestAC8_LateReminderConsumedElsewhereIsDroppedOnTheDesktop(t *testing.T) {
	st := harness.NewSyncStack(t)
	a, b := newDesktop(t), newDesktop(t)
	pairAll(t, st, a, b)
	ca, cb := a.Stack.Client(), b.Stack.Client()
	task := withReminder(t, ca, "Call the bank", at(9, 1))
	syncOnce(t, "A pushes the reminder", a)
	syncOnce(t, "B pulls the reminder", b)
	wantReminder(t, "B knows it", cb, task.GetId(), at(9, 1))
	m1 := marker(t, cb, at(9, 6))
	m2 := marker(t, cb, at(9, 7))

	wa := harness.WatchReminders(t, ca)
	a.Clock.Set(at(9, 1))
	wantDue(t, "A at its time", wa.Next(t), task, at(9, 1), false)
	syncOnce(t, "A pushes the consumption", a)

	b.Clock.Set(at(9, 6)) // B was quit since 09:00
	wb := harness.WatchReminders(t, cb)
	wantDue(t, "B on watch, first delivery (the fresh marker)", wb.Next(t), m1, at(9, 6), false)
	syncOnce(t, "B's pass after the hold", b)
	b.Clock.Set(at(9, 7))
	wantDue(t, "B after its pass, next delivery", wb.Next(t), m2, at(9, 7), false)
	wantReminder(t, "B lists it", cb, task.GetId(), time.Time{})
}

// AC-9: a paired desktop holding a late reminder delivers it at once, marked late, when a sync
// pass fails: offline (a SyncOnce, and a running client waiting out a long backoff, which the
// hold's attempt ends) and unauthorized (the device revoked).
func TestAC9_FailedAttemptOnTheDesktop(t *testing.T) {
	// setup makes a paired desktop with a reminder late by 5 minutes and a fresh marker, and
	// returns it once a watcher got the marker (so the late one is held).
	type fixture struct {
		d    *harness.Desktop
		st   *harness.SyncStack
		late string
		w    *harness.ReminderWatcher
	}
	// running: the client runs, so the hold's attempt can fail and release the reminder before
	// the test looks; the fresh marker delivered first still proves it was held (unheld, the
	// earlier late one would come first).
	setup := func(t *testing.T, running bool, beforeWatch func(f *fixture), opts ...syncclient.Option) *fixture {
		t.Helper()
		f := &fixture{st: harness.NewSyncStack(t), d: newDesktop(t, opts...)}
		pairAll(t, f.st, f.d)
		c := f.d.Stack.Client()
		f.late = withReminder(t, c, "Call the bank", at(9, 1)).GetId()
		m := marker(t, c, at(9, 6))
		if beforeWatch != nil {
			beforeWatch(f)
		}
		f.d.Clock.Set(at(9, 6))
		f.w = harness.WatchReminders(t, c)
		wantDue(t, "on watch, first delivery (the fresh marker)", f.w.Next(t), m, at(9, 6), false)
		if !running {
			wantReminder(t, "held", c, f.late, at(9, 1))
		}
		return f
	}
	released := func(t *testing.T, f *fixture) {
		t.Helper()
		got := f.w.Next(t)
		if got.GetTaskId() != f.late || !got.GetLate() {
			t.Fatalf("after the failed pass: delivered %s (late %v), want %s marked late", got.GetTaskId(), got.GetLate(), f.late)
		}
		wantReminder(t, "consumed", f.d.Stack.Client(), f.late, time.Time{})
	}

	t.Run("offline pass", func(t *testing.T) {
		f := setup(t, false, nil)
		f.st.Proxy().Cut()
		if err := f.d.SyncOnce(); err == nil {
			t.Fatal("SyncOnce with the worker unreachable: no error")
		}
		released(t, f)
	})

	t.Run("running client in a backoff", func(t *testing.T) {
		f := setup(t, true, func(f *fixture) {
			f.st.Proxy().Cut()
			f.d.Start()
			eventually(t, 10*time.Second, "the client is offline, waiting out its backoff", func() bool {
				return f.d.Status().State == syncclient.StateOffline
			})
		}, syncclient.WithBackoff(time.Hour, time.Hour))
		released(t, f)
	})

	t.Run("unauthorized pass", func(t *testing.T) {
		f := setup(t, false, nil)
		st, err := f.d.Store().SyncState(context.Background())
		if err != nil {
			t.Fatalf("SyncState: %v", err)
		}
		if err := f.st.Worker().Revoke(context.Background(), st.Pairing.DeviceID); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		if err := f.d.SyncOnce(); err == nil {
			t.Fatal("SyncOnce with the device revoked: no error")
		}
		released(t, f)
	})
}

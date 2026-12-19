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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, Complete, SetReminder, ClearReminder,
// RemindAt, WatchReminders, WatchNextReminder, Replica, Exchange, FakeSyncer, Desktop, …) are in
// the harness.

// me is the planner client ID the tests' own commands use.
const me = "device-reminders-test"

// at returns the instant h:m on harness.Now's day, in local time.
func at(h, m int) time.Time { return atSec(h, m, 0) }

// atSec returns the instant h:m:s on harness.Now's day, in local time.
func atSec(h, m, s int) time.Time {
	y, mo, d := harness.Now.Date()
	return time.Date(y, mo, d, h, m, s, 0, time.Local)
}

// newReplica returns a replica on a settable clock at harness.Now whose reminder scheduler
// notices a moved clock within a millisecond (the clock jumps instead of time passing). It has
// no sync client bound: an unpaired device.
func newReplica(t *testing.T) *harness.Replica {
	t.Helper()
	return harness.NewReplicaWith(t, harness.Now, core.WithReminderCheck(time.Millisecond))
}

// pairedReplica returns a replica (as newReplica) whose core asks a fake sync client that
// reports paired and whose attempts finish only on Finish.
func pairedReplica(t *testing.T) (*harness.Replica, *harness.FakeSyncer) {
	t.Helper()
	r := newReplica(t)
	y := harness.NewFakeSyncer(true)
	r.Planner().UseSyncer(y)
	return r, y
}

// withReminder adds a task titled title and sets its reminder at remindAt.
func withReminder(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, remindAt time.Time) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, c, me, title, nil)
	harness.SetReminder(t, c, me, task.GetId(), remindAt)
	return task
}

// marker sets a reminder on a new task at remindAt; moving the clock to remindAt then delivers it
// (fresh), so "nothing else was delivered" is checked by the marker being the next delivery, not
// a timeout.
func marker(t *testing.T, c dayplanv1connect.PlannerServiceClient, remindAt time.Time) *dayplanv1.Task {
	t.Helper()
	return withReminder(t, c, "Marker", remindAt)
}

// wantDue checks a delivered reminder: its task, its time and whether it is marked late.
func wantDue(t *testing.T, what string, got *dayplanv1.DueReminder, task *dayplanv1.Task, remindAt time.Time, late bool) {
	t.Helper()
	if got.GetTaskId() != task.GetId() {
		t.Fatalf("%s: delivered %s (%q) at %s, want %s (%q)", what, got.GetTaskId(), got.GetTitle(),
			got.GetRemindAt().AsTime().In(time.Local).Format(time.RFC3339), task.GetId(), task.GetTitle())
	}
	if !got.GetRemindAt().AsTime().Equal(remindAt) {
		t.Errorf("%s: remind_at %s, want %s", what, got.GetRemindAt().AsTime().In(time.Local).Format(time.RFC3339), remindAt.Format(time.RFC3339))
	}
	if got.GetLate() != late {
		t.Errorf("%s: late = %v, want %v", what, got.GetLate(), late)
	}
}

// wantReminder checks that the task id read from c has a pending reminder at want (zero: none).
func wantReminder(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, id string, want time.Time) {
	t.Helper()
	task := harness.All(t, c).Task(t, id)
	got, ok := harness.RemindAt(task)
	switch {
	case want.IsZero() && ok:
		t.Errorf("%s: %q has a reminder at %s, want none", what, task.GetTitle(), got.Format(time.RFC3339))
	case !want.IsZero() && !ok:
		t.Errorf("%s: %q has no reminder, want one at %s (still stored)", what, task.GetTitle(), want.Format(time.RFC3339))
	case !want.IsZero() && !got.Equal(want):
		t.Errorf("%s: %q reminder at %s, want %s", what, task.GetTitle(), got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// wantNext reads the next value of a WatchNextReminder stream and checks it is want (zero: no
// active reminder).
func wantNext(t *testing.T, what string, w *harness.NextReminderWatcher, want time.Time) {
	t.Helper()
	got, ok := w.Next(t)
	switch {
	case want.IsZero() && ok:
		t.Errorf("%s: next reminder at %s, want none", what, got.Format(time.RFC3339))
	case !want.IsZero() && !ok:
		t.Errorf("%s: no next reminder, want %s", what, want.Format(time.RFC3339))
	case !want.IsZero() && !got.Equal(want):
		t.Errorf("%s: next reminder at %s, want %s", what, got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// --- Desktops on a sync worker ---

// newDesktop returns a desktop (a replica with a real sync client bound to its core, as main
// wires it) whose reminder scheduler notices a moved clock within a millisecond.
func newDesktop(t *testing.T, opts ...syncclient.Option) *harness.Desktop {
	t.Helper()
	return harness.NewDesktopWith(t, harness.Now, []core.Option{core.WithReminderCheck(time.Millisecond)}, opts...)
}

// pairAll pairs the first desktop with the fresh worker's setup code and the others with pairing
// codes, through `dayplan sync pair`.
func pairAll(t *testing.T, st *harness.SyncStack, ds ...*harness.Desktop) {
	t.Helper()
	for i, d := range ds {
		var (
			code string
			err  error
		)
		if i == 0 {
			code, err = st.Worker().SetupCode(context.Background())
		} else {
			code, _, err = st.Worker().CreatePairingCode(context.Background())
		}
		if err != nil {
			t.Fatalf("pairing code: %v", err)
		}
		d.Pair(t, st, code)
	}
}

// syncOnce runs one sync pass on d and fails the test on an error.
func syncOnce(t *testing.T, what string, d *harness.Desktop) {
	t.Helper()
	if err := d.SyncOnce(); err != nil {
		t.Fatalf("%s: SyncOnce: %v", what, err)
	}
}

// eventually polls ok until it holds, failing the test after within.
func eventually(t *testing.T, within time.Duration, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("not within %s: %s", within, what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// --- An in-process reminder watcher (AC-16) ---

// coreWatcher watches reminders through the core's port, so the test knows when the core has
// dropped it: the channel closes once the core let the watcher go. The API stream gives no such
// signal (the server ends its side asynchronously).
type coreWatcher struct {
	ch     <-chan core.DueReminder
	cancel context.CancelFunc
}

// watchCore registers a reminder watcher on r's core.
func watchCore(t *testing.T, r *harness.Replica) *coreWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return &coreWatcher{ch: r.Planner().WatchReminders(ctx), cancel: cancel}
}

// next returns the next due reminder, failing the test if the channel closes first.
func (w *coreWatcher) next(t *testing.T) core.DueReminder {
	t.Helper()
	d, ok := <-w.ch
	if !ok {
		t.Fatalf("WatchReminders (core): closed without a due reminder")
	}
	return d
}

// leave disconnects the watcher and waits until the core has dropped it, failing the test if a
// reminder is delivered to it meanwhile (it would be consumed into a channel nobody reads).
func (w *coreWatcher) leave(t *testing.T) {
	t.Helper()
	w.cancel()
	for d := range w.ch {
		t.Errorf("a reminder was delivered to the leaving watcher: %s at %s (late %v)", d.TaskID, d.At.Format(time.RFC3339), d.Late)
	}
}

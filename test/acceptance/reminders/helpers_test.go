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
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, Complete, Undo, SetReminder, ClearReminder,
// RemindAt, WatchReminders, WantCode, …) are in the harness.

// Client IDs used by the tests.
const (
	clientA = "client-a"
	clientB = "client-b"
)

// at returns the instant h:m on harness.Now's day plus days, in local time.
func at(days, h, m int) time.Time {
	y, mo, d := harness.Now.Date()
	return time.Date(y, mo, d+days, h, m, 0, 0, time.Local)
}

// newStack returns a stack on a settable clock at harness.Now whose reminder scheduler notices a
// moved clock within a millisecond (the clock jumps instead of time passing).
func newStack(t *testing.T) (*harness.Stack, *harness.SettableClock) {
	t.Helper()
	clock := harness.NewSettableClock(harness.Now)
	return harness.NewStack(t, clock, core.WithReminderCheck(time.Millisecond)), clock
}

// setReminderErr sets the reminder of id to remindAt (nil: unset) and returns the call's error.
func setReminderErr(c dayplanv1connect.PlannerServiceClient, client, id string, remindAt *timestamppb.Timestamp) (*dayplanv1.SetReminderResponse, error) {
	res, err := c.SetReminder(context.Background(), connect.NewRequest(&dayplanv1.SetReminderRequest{
		ClientId: client, TaskId: id, RemindAt: remindAt,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// clearReminderErr clears the reminder of id and returns the call's error.
func clearReminderErr(c dayplanv1connect.PlannerServiceClient, client, id string) (*dayplanv1.ClearReminderResponse, error) {
	res, err := c.ClearReminder(context.Background(), connect.NewRequest(&dayplanv1.ClearReminderRequest{ClientId: client, TaskId: id}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// wantReminder checks that task has a pending reminder at want (zero: no reminder).
func wantReminder(t *testing.T, what string, task *dayplanv1.Task, want time.Time) {
	t.Helper()
	if task == nil {
		t.Errorf("%s: task missing", what)
		return
	}
	got, ok := harness.RemindAt(task)
	switch {
	case want.IsZero() && ok:
		t.Errorf("%s: %q has a reminder at %s, want none", what, task.GetTitle(), got.Format(time.RFC3339))
	case !want.IsZero() && !ok:
		t.Errorf("%s: %q has no reminder, want one at %s", what, task.GetTitle(), want.Format(time.RFC3339))
	case !want.IsZero() && !got.Equal(want):
		t.Errorf("%s: %q reminder at %s, want %s", what, task.GetTitle(), got.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// wantDue checks a delivered reminder: its task, title, the task's own day, its time and whether
// it is marked late.
func wantDue(t *testing.T, what string, got *dayplanv1.DueReminder, task *dayplanv1.Task, title string, remindAt time.Time, late bool) {
	t.Helper()
	if got.GetTaskId() != task.GetId() {
		t.Fatalf("%s: delivered task %s (%q), want %s (%q)", what, got.GetTaskId(), got.GetTitle(), task.GetId(), title)
	}
	if got.GetTitle() != title {
		t.Errorf("%s: title %q, want %q", what, got.GetTitle(), title)
	}
	if !harness.SameDay(got.GetDay(), task.GetDay()) {
		t.Errorf("%s: day %v, want the task's own day %v", what, got.GetDay(), task.GetDay())
	}
	if !got.GetRemindAt().AsTime().Equal(remindAt) {
		t.Errorf("%s: remind_at %s, want %s", what, got.GetRemindAt().AsTime().In(time.Local).Format(time.RFC3339), remindAt.Format(time.RFC3339))
	}
	if got.GetLate() != late {
		t.Errorf("%s: late = %v, want %v", what, got.GetLate(), late)
	}
}

// marker sets a reminder on a new task at remindAt; moving the clock to remindAt then delivers it,
// so "nothing else was delivered" is checked by the marker being the next delivery, not a timeout.
func marker(t *testing.T, c dayplanv1connect.PlannerServiceClient, remindAt time.Time) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, c, clientA, "Marker", nil)
	harness.SetReminder(t, c, clientA, task.GetId(), remindAt)
	return task
}

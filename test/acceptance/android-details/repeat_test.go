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

package androiddetails_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/dayofweek"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// setRecurrence sends the detail's SetRecurrence and returns the raw outcome.
func setRecurrence(c dayplanv1connect.PlannerServiceClient, id string, r *dayplanv1.Recurrence) error {
	_, err := c.SetRecurrence(context.Background(), connect.NewRequest(&dayplanv1.SetRecurrenceRequest{
		ClientId: phone, TaskId: id, Recurrence: r,
	}))
	return err
}

// cadence returns the rule of the task's series as the view lists it, or nil when the view lists
// no series for it (the task doesn't repeat).
func cadence(v interface {
	GetSeries() []*dayplanv1.Series
}, task *dayplanv1.Task,
) *dayplanv1.Recurrence {
	if s := harness.FindSeries(v, task.GetSeriesId()); s != nil {
		return s.GetRecurrence()
	}
	return nil
}

// AC-14: on top-level unfinished T: Daily reads in the task view and on the row; Every 3 days then
// Weekly on Mon and Thu change the series' cadence; Stop repeating leaves T with no cadence in the
// view and on the row.
func TestAC14_RepeatSetChangeStop(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Water plants", nil)
	w, _ := first(t, c, id)

	steps := []struct {
		name string
		rule *dayplanv1.Recurrence
	}{
		{"Daily", harness.Daily()},
		{"Every 3 days", harness.EveryNDays(3)},
		{"Weekly on Mon and Thu", harness.Weekly(dayofweek.DayOfWeek_MONDAY, dayofweek.DayOfWeek_THURSDAY)},
	}
	for _, step := range steps {
		if err := setRecurrence(c, id, step.rule); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		untilTask(t, w, step.name+" in the view", func(v *dayplanv1.WatchTaskResponse) bool {
			return proto.Equal(cadence(v, v.GetTask()), step.rule)
		})
		day := harness.WatchDayOn(t, c, today).Next(t)
		if got := cadence(day, mustDayTask(t, day, id).GetTask()); !proto.Equal(got, step.rule) {
			t.Errorf("%s: the row's cadence = %v, want %v", step.name, got, step.rule)
		}
	}

	harness.StopRecurrence(t, c, phone, id)
	untilTask(t, w, "no cadence after Stop repeating", func(v *dayplanv1.WatchTaskResponse) bool { return cadence(v, v.GetTask()) == nil })
	day := harness.WatchDayOn(t, c, today).Next(t)
	if got := cadence(day, mustDayTask(t, day, id).GetTask()); got != nil {
		t.Errorf("the row still has the cadence %v after Stop repeating", got)
	}
}

// AC-14: values outside the ranges (0 or 366 days, 0 or 53 weeks, day 0 or 32, no weekday) can't be
// set, and a subtask can't repeat: each is refused and the view doesn't change. A valid rule is the
// control.
func TestAC14_OutOfRangeAndSubtasksAreRefused(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	child := sub(t, c, "Child", id)
	before := current(t, c, id)

	for _, tc := range []struct {
		name string
		rule *dayplanv1.Recurrence
	}{
		{"every 0 days", harness.EveryNDays(0)},
		{"every 366 days", harness.EveryNDays(366)},
		{"every 0 weeks", harness.EveryNWeeks(0)},
		{"every 53 weeks", harness.EveryNWeeks(53)},
		{"monthly on day 0", harness.Monthly(0)},
		{"monthly on day 32", harness.Monthly(32)},
		{"weekly on no day", harness.Weekly()},
	} {
		harness.WantCode(t, tc.name, setRecurrence(c, id, tc.rule), connect.CodeInvalidArgument)
	}
	harness.WantCode(t, "daily on a subtask", setRecurrence(c, child, harness.Daily()), connect.CodeFailedPrecondition)
	if after := current(t, c, id); after.GetRevision() != before.GetRevision() {
		t.Errorf("refused rules changed the view (revision %d → %d)", before.GetRevision(), after.GetRevision())
	}

	for _, ok := range []*dayplanv1.Recurrence{harness.EveryNDays(365), harness.EveryNWeeks(52), harness.Monthly(31)} {
		if err := setRecurrence(c, id, ok); err != nil {
			t.Errorf("the bound %v: %v, want it accepted", ok, err)
		}
	}
}

// AC-14: a completed repeating task still shows its cadence (its view lists its series).
func TestAC14_ACompletedRepeatingTaskShowsItsCadence(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Water plants", nil)
	harness.SetRecurrence(t, c, seed, id, harness.EveryNDays(3))
	harness.Complete(t, c, seed, id)

	v := current(t, c, id)
	harness.WantPhase(t, "the completed occurrence", v.GetTask(), dayplanv1.Phase_PHASE_DONE)
	if got := cadence(v, v.GetTask()); !proto.Equal(got, harness.EveryNDays(3)) {
		t.Errorf("the completed task's cadence = %v, want every 3 days", got)
	}
}

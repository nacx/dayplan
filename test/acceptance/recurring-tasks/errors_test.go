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

package recurringtasks_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

const (
	invalid       = connect.CodeInvalidArgument
	notFound      = connect.CodeNotFound
	precondition  = connect.CodeFailedPrecondition
	alreadyExists = connect.CodeAlreadyExists
)

// AC-13: an invalid rule (weekly with no weekday, every 0 or 366 days, every 0 or 53 weeks,
// monthly day 0 or 32) is rejected with invalid argument, changes nothing and records no undo step.
func TestAC13_InvalidRulesAreRejected(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Plain", nil).GetId()

	rule := func(r *dayplanv1.Recurrence) func() error {
		return func() error {
			_, err := setRecurrence(c, client, task, r, "")
			return err
		}
	}
	runRejections(t, c, []rejection{
		{"weekly with no weekday", invalid, rule(harness.Weekly())},
		{"every 0 days", invalid, rule(harness.EveryNDays(0))},
		{"every 366 days", invalid, rule(harness.EveryNDays(366))},
		{"every 0 weeks", invalid, rule(harness.EveryNWeeks(0))},
		{"every 53 weeks", invalid, rule(harness.EveryNWeeks(53))},
		{"monthly on day 0", invalid, rule(harness.Monthly(0))},
		{"monthly on day 32", invalid, rule(harness.Monthly(32))},
	})
}

// AC-13: a cadence on a subtask, or on a completed task outside a series (never repeating, or
// whose series was stopped), is failed precondition; on an unknown or deleted task, not found; an
// invalid rule on a repeating task is invalid argument and keeps its rule. Nothing changes and no
// undo step is recorded.
func TestAC13_InvalidTargetsAreRejected(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "Parent", nil).GetId()
	sub := harness.AddSub(t, c, seed, "Subtask", p, "").GetId()
	done := harness.Add(t, c, seed, "Done", nil).GetId()
	harness.Complete(t, c, seed, done)
	stopped := repeatTask(t, c, "Stopped", nil, harness.Daily())
	harness.StopRecurrence(t, c, seed, stopped.GetId())
	harness.Complete(t, c, seed, stopped.GetId())
	deleted := harness.Add(t, c, seed, "Deleted", nil).GetId()
	harness.Remove(t, c, seed, deleted)
	repeating := repeatTask(t, c, "Repeating", nil, harness.Daily()).GetId()

	set := func(id string, r *dayplanv1.Recurrence) func() error {
		return func() error {
			_, err := setRecurrence(c, client, id, r, "")
			return err
		}
	}
	runRejections(t, c, []rejection{
		{"daily on a subtask", precondition, set(sub, harness.Daily())},
		{"every 2 weeks on a subtask", precondition, set(sub, harness.EveryNWeeks(2))},
		{"daily on a completed task that never repeated", precondition, set(done, harness.Daily())},
		{"daily on a completed task whose series was stopped", precondition, set(stopped.GetId(), harness.Daily())},
		{"daily on an unknown task", notFound, set(uuid.NewString(), harness.Daily())},
		{"daily on a deleted task", notFound, set(deleted, harness.Daily())},
		{"an invalid rule on a repeating task", invalid, set(repeating, harness.EveryNDays(0))},
	})
}

// AC-13: a client-chosen series id that was ever used, by an active series or a stopped one, is
// already exists and changes nothing; an unused one names the new series.
func TestAC13_UsedSeriesIDIsRejected(t *testing.T) {
	c := harness.NewClient(t)
	active := repeatTask(t, c, "Active", nil, harness.Daily()).GetSeriesId()
	stoppedTask := repeatTask(t, c, "Stopped", nil, harness.Daily())
	stopped := stoppedTask.GetSeriesId()
	harness.StopRecurrence(t, c, seed, stoppedTask.GetId())
	y := harness.Add(t, c, seed, "Plain", nil).GetId()

	set := func(seriesID string) func() error {
		return func() error {
			_, err := setRecurrence(c, client, y, harness.Daily(), seriesID)
			return err
		}
	}
	runRejections(t, c, []rejection{
		{"the id of an active series", alreadyExists, set(active)},
		{"the id of a stopped series", alreadyExists, set(stopped)},
	})

	fresh := uuid.NewString()
	res, err := setRecurrence(c, client, y, harness.Daily(), fresh)
	if err != nil {
		t.Fatalf("SetRecurrence with an unused series id: %v", err)
	}
	if got := res.GetTask().GetSeriesId(); got != fresh {
		t.Errorf("series_id = %q, want the client-chosen %q", got, fresh)
	}
	wantSeries(t, "response", res, fresh, harness.Daily(), nil)
}

// AC-13: no task of an active series (the open occurrence, or a past occurrence) can become a
// subtask, by NestTask or by MoveTask with a parent: failed precondition, nothing changes. Once its
// series is stopped, the past occurrence can be nested like any task.
func TestAC13_SeriesTasksCannotBeNested(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "Parent", nil).GetId()
	open := repeatTask(t, c, "Open", nil, harness.Daily()).GetId()
	a := repeatTask(t, c, "Past", nil, harness.Daily())
	next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a) // a is now a past occurrence
	past := a.GetId()

	runRejections(t, c, []rejection{
		{"nest the open occurrence", precondition, func() error { return nest(c, client, open, p) }},
		{"move the open occurrence under a parent", precondition, func() error { return moveUnder(c, client, open, p) }},
		{"nest a past occurrence", precondition, func() error { return nest(c, client, past, p) }},
		{"move a past occurrence under a parent", precondition, func() error { return moveUnder(c, client, past, p) }},
	})

	harness.StopRecurrence(t, c, seed, past)
	harness.Nest(t, c, seed, past, p)
	if got := all(t, c).Task(t, past).GetParentId(); got != p {
		t.Errorf("after the stop: parent of the former past occurrence = %q, want %q", got, p)
	}
}

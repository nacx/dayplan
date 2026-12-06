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

package blockerreason_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

const blockedBy = dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY

// AC-15: a task with no unfinished blocker links is blocked exactly while its status is Blocked; with an unfinished blocker link it is blocked whatever its status; unlinking leaves a Blocked task Blocked (and blocked); the Blocked status blocks no other task.
func TestAC15_DerivedBlockedState(t *testing.T) {
	t.Run("no blocker links", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		harness.WantBlocked(t, "fixture", harness.TodayList(t, c).Task(t, task.GetId()), false)

		for _, p := range []dayplanv1.Phase{todo, doing, feedback, review, followUp, done, todo} {
			res := harness.SetPhase(t, c, client, task.GetId(), blocked)
			harness.WantBlocked(t, "set Blocked: response", res.GetTask(), true)
			harness.WantBlocked(t, "set Blocked: snapshot", harness.TodayList(t, c).Task(t, task.GetId()), true)

			res = harness.SetPhase(t, c, client, task.GetId(), p)
			harness.WantBlocked(t, "Blocked to "+p.String()+": response", res.GetTask(), false)
			harness.WantBlocked(t, "Blocked to "+p.String()+": snapshot", harness.TodayList(t, c).Task(t, task.GetId()), false)
		}
	})

	t.Run("with a finished blocker link", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		prereq := harness.Add(t, c, seed, "Prerequisite", nil)
		harness.Link(t, c, seed, task.GetId(), prereq.GetId(), blockedBy)
		harness.Complete(t, c, seed, prereq.GetId())

		res := harness.SetPhase(t, c, client, task.GetId(), blocked)
		harness.WantBlocked(t, "set Blocked", res.GetTask(), true)
		res = harness.SetPhase(t, c, client, task.GetId(), review)
		harness.WantBlocked(t, "Blocked to review", res.GetTask(), false)
	})

	t.Run("with an unfinished blocker link", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		prereq := harness.Add(t, c, seed, "Prerequisite", nil)
		harness.Link(t, c, seed, task.GetId(), prereq.GetId(), blockedBy)
		harness.WantBlocked(t, "fixture", harness.TodayList(t, c).Task(t, task.GetId()), true)

		for _, p := range []dayplanv1.Phase{blocked, doing, feedback, review, followUp, blocked, done, todo} {
			res := harness.SetPhase(t, c, client, task.GetId(), p)
			harness.WantBlocked(t, p.String()+": response", res.GetTask(), true)
			harness.WantBlocked(t, p.String()+": snapshot", harness.TodayList(t, c).Task(t, task.GetId()), true)
		}
	})

	t.Run("unlinking leaves a Blocked task Blocked", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Task", nil)
		prereq := harness.Add(t, c, seed, "Prerequisite", nil)
		harness.Link(t, c, seed, task.GetId(), prereq.GetId(), blockedBy)
		setPhaseNote(t, c, seed, task.GetId(), blocked, legal)
		wantFixture(t, harness.TodayList(t, c), task.GetId(), blocked, legal)

		if _, err := c.UnlinkTasks(context.Background(), connect.NewRequest(&dayplanv1.UnlinkTasksRequest{
			ClientId: client, TaskId: task.GetId(), OtherTaskId: prereq.GetId(),
		})); err != nil {
			t.Fatalf("UnlinkTasks: %v", err)
		}

		got := harness.TodayList(t, c).Task(t, task.GetId())
		harness.WantPhase(t, "after unlink", got, blocked)
		wantNote(t, "after unlink", got, legal)
		harness.WantBlocked(t, "after unlink", got, true)
	})

	t.Run("the Blocked status blocks dependents only through links", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Blocked task", nil)
		dependent := harness.Add(t, c, seed, "Dependent", nil)
		related := harness.Add(t, c, seed, "Soft dependent", nil)
		harness.Link(t, c, seed, dependent.GetId(), task.GetId(), blockedBy)
		harness.Link(t, c, seed, related.GetId(), task.GetId(), dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)

		setPhaseNote(t, c, client, task.GetId(), blocked, legal)

		s := harness.TodayList(t, c)
		harness.WantBlocked(t, "hard dependent of an open Blocked task", s.Task(t, dependent.GetId()), true)
		harness.WantBlocked(t, "soft dependent of a Blocked task", s.Task(t, related.GetId()), false)

		harness.Complete(t, c, client, task.GetId())

		s = harness.TodayList(t, c)
		harness.WantBlocked(t, "completed Blocked task", s.Task(t, task.GetId()), false)
		harness.WantBlocked(t, "dependent of a completed Blocked task", s.Task(t, dependent.GetId()), false)
	})
}

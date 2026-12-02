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

package todaylist_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

func start(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StartTaskResponse {
	t.Helper()
	res, err := c.StartTask(context.Background(), connect.NewRequest(&dayplanv1.StartTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	return res.Msg
}

func stop(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StopTaskResponse {
	t.Helper()
	res, err := c.StopTask(context.Background(), connect.NewRequest(&dayplanv1.StopTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StopTask: %v", err)
	}
	return res.Msg
}

// In progress: a task goes todo → doing → done → todo, each step saved and undoable.
func TestInProgressCycle(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, clientA, "Write report", nil)

	res := start(t, c, clientA, task.GetId())
	if res.GetTask().GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Fatalf("phase after start = %v, want doing", res.GetTask().GetPhase())
	}
	if got := today(t, c).find(task.GetId()); got.GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Fatalf("snapshot phase = %v, want doing", got.GetPhase())
	}
	// Starting again changes nothing.
	if again := start(t, c, clientA, task.GetId()); again.GetRevision() != res.GetRevision() {
		t.Errorf("revision after a second start = %d, want unchanged %d", again.GetRevision(), res.GetRevision())
	}

	done := complete(t, c, clientA, task.GetId()).GetTask()
	if done.GetPhase() != dayplanv1.Phase_PHASE_DONE || done.GetCompletedAt() == nil {
		t.Fatalf("complete from doing = %v / %v, want done with completed_at", done.GetPhase(), done.GetCompletedAt())
	}
	if got := uncomplete(t, c, clientA, task.GetId()).GetTask(); got.GetPhase() != dayplanv1.Phase_PHASE_TODO {
		t.Fatalf("phase after uncomplete = %v, want todo", got.GetPhase())
	}
}

// Starting a done task reopens it in progress; stopping returns it to todo.
func TestStartDoneAndStop(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, clientA, "Call mum", nil)
	complete(t, c, clientA, task.GetId())

	started := start(t, c, clientA, task.GetId()).GetTask()
	if started.GetPhase() != dayplanv1.Phase_PHASE_DOING || started.GetCompletedAt() != nil {
		t.Fatalf("start of a done task = %v / %v, want doing with no completed_at", started.GetPhase(), started.GetCompletedAt())
	}
	stopped := stop(t, c, clientA, task.GetId())
	if stopped.GetTask().GetPhase() != dayplanv1.Phase_PHASE_TODO {
		t.Fatalf("phase after stop = %v, want todo", stopped.GetTask().GetPhase())
	}
	// Stopping a task that isn't in progress changes nothing.
	if again := stop(t, c, clientA, task.GetId()); again.GetRevision() != stopped.GetRevision() {
		t.Errorf("revision after a second stop = %d, want unchanged %d", again.GetRevision(), stopped.GetRevision())
	}
}

// Undo reverts a start and a stop like any other step; redo re-applies it.
func TestUndoStartAndStop(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, clientA, "Plan sprint", nil)
	start(t, c, clientA, task.GetId())
	stop(t, c, clientA, task.GetId())

	undo(t, c, clientA)
	if got := today(t, c).find(task.GetId()); got.GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Fatalf("after undoing the stop: phase = %v, want doing", got.GetPhase())
	}
	undo(t, c, clientA)
	if got := today(t, c).find(task.GetId()); got.GetPhase() != dayplanv1.Phase_PHASE_TODO {
		t.Fatalf("after undoing the start: phase = %v, want todo", got.GetPhase())
	}
	redo(t, c, clientA)
	if got := today(t, c).find(task.GetId()); got.GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Fatalf("after redo: phase = %v, want doing", got.GetPhase())
	}
}

// A task in progress from an earlier day is carried over into today, like any unfinished one.
func TestInProgressCarriesOver(t *testing.T) {
	c := harness.NewClient(t)
	task := add(t, c, clientA, "Long refactor", dayOffset(-1))
	start(t, c, clientA, task.GetId())
	if got := today(t, c).find(task.GetId()); got.GetPhase() != dayplanv1.Phase_PHASE_DOING {
		t.Fatalf("carried-over task = %v, want it in today's view in progress", got)
	}
}

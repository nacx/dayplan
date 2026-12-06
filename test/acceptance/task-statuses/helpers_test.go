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

package taskstatuses_test

import (
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, SetPhase, Start, Stop, Complete,
// Uncomplete, Undo, Redo, TodayList, Watch, Link, WantCode, WantBlocked, …) are in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the commands under test.
const (
	client = "client-a"
	seed   = "seed"
)

// Short names for the API phases (statuses), in picker order.
const (
	todo     = dayplanv1.Phase_PHASE_TODO
	doing    = dayplanv1.Phase_PHASE_DOING
	feedback = dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK
	review   = dayplanv1.Phase_PHASE_WAITING_FOR_REVIEW
	followUp = dayplanv1.Phase_PHASE_NEEDS_FOLLOW_UP
	done     = dayplanv1.Phase_PHASE_DONE
)

// waiting lists the three waiting statuses.
var waiting = []dayplanv1.Phase{feedback, review, followUp}

// wantPhase fails the test unless the task with id is in s with phase want.
func wantPhase(t *testing.T, what string, s harness.Snapshot, id string, want dayplanv1.Phase) {
	t.Helper()
	task := s.Find(id)
	if task == nil {
		t.Errorf("%s: task %s is not in the snapshot", what, id)
		return
	}
	if got := task.GetPhase(); got != want {
		t.Errorf("%s: %q phase = %s, want %s", what, task.GetTitle(), got, want)
	}
}

// wantFixturePhase stops the test unless the task with id is in s with phase want, so a test
// whose fixture didn't reach the status can't pass for the wrong reason.
func wantFixturePhase(t *testing.T, s harness.Snapshot, id string, want dayplanv1.Phase) {
	t.Helper()
	task := s.Find(id)
	if task == nil || task.GetPhase() != want {
		t.Fatalf("fixture: task %s = %v, want phase %s", id, task, want)
	}
}

// wantCompletion fails the test unless task's completed_at is set exactly when it is done.
func wantCompletion(t *testing.T, what string, task *dayplanv1.Task) {
	t.Helper()
	isDone := task.GetPhase() == done
	if got := task.GetCompletedAt() != nil; got != isDone {
		t.Errorf("%s: %q (phase %s) has completed_at %v, want set = %v", what, task.GetTitle(), task.GetPhase(), task.GetCompletedAt(), isDone)
	}
}

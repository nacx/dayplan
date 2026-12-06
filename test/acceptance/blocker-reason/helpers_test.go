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
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, SetPhase, Start, Stop, Complete,
// Uncomplete, Undo, Redo, TodayList, Watch, Link, WantCode, WantBlocked, WantPhase, …) are in the
// harness.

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
	blocked  = dayplanv1.Phase_PHASE_BLOCKED
	done     = dayplanv1.Phase_PHASE_DONE
)

// statuses lists the seven statuses in picker order; open lists the six that aren't Done.
var (
	statuses = []dayplanv1.Phase{todo, doing, feedback, review, followUp, blocked, done}
	open     = []dayplanv1.Phase{todo, doing, feedback, review, followUp, blocked}
)

// The notes the spec's examples use.
const (
	legal = "Legal sign-off"
	ana   = "Ana's review"
)

// setPhaseNoteErr sets a task's phase together with its status note for client and returns the
// call's outcome.
func setPhaseNoteErr(c dayplanv1connect.PlannerServiceClient, client, id string, p dayplanv1.Phase, note string) (*dayplanv1.SetPhaseResponse, error) {
	res, err := c.SetPhase(context.Background(), connect.NewRequest(&dayplanv1.SetPhaseRequest{
		ClientId: client, TaskId: id, Phase: p, Note: &note,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// setPhaseNote sets a task's phase together with its status note for client.
func setPhaseNote(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string, p dayplanv1.Phase, note string) *dayplanv1.SetPhaseResponse {
	t.Helper()
	res, err := setPhaseNoteErr(c, client, id, p, note)
	if err != nil {
		t.Fatalf("SetPhase(%s, note %q): %v", p, note, err)
	}
	return res
}

// setStatusNoteErr sets (or, empty, clears) a task's status note for client and returns the
// call's outcome.
func setStatusNoteErr(c dayplanv1connect.PlannerServiceClient, client, id, note string) (*dayplanv1.SetStatusNoteResponse, error) {
	res, err := c.SetStatusNote(context.Background(), connect.NewRequest(&dayplanv1.SetStatusNoteRequest{
		ClientId: client, TaskId: id, Note: &note,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// setStatusNote sets (or, empty, clears) a task's status note for client.
func setStatusNote(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id, note string) *dayplanv1.SetStatusNoteResponse {
	t.Helper()
	res, err := setStatusNoteErr(c, client, id, note)
	if err != nil {
		t.Fatalf("SetStatusNote(%q): %v", note, err)
	}
	return res
}

// wantNote fails the test unless task has the status note want ("" = no note).
func wantNote(t testing.TB, what string, task *dayplanv1.Task, want string) {
	t.Helper()
	if got := task.GetStatusNote(); got != want {
		t.Errorf("%s: %q status note = %q, want %q", what, task.GetTitle(), got, want)
	}
}

// wantStatus fails the test unless the task with id is in s with the phase and status note want.
func wantStatus(t testing.TB, what string, s harness.Snapshot, id string, phase dayplanv1.Phase, note string) {
	t.Helper()
	task := s.Find(id)
	if task == nil {
		t.Errorf("%s: task %s is not in the snapshot", what, id)
		return
	}
	harness.WantPhase(t, what, task, phase)
	wantNote(t, what, task, note)
}

// wantFixture stops the test unless the task with id is in s with the phase and status note want,
// so a test whose fixture didn't reach that state can't pass for the wrong reason.
func wantFixture(t testing.TB, s harness.Snapshot, id string, phase dayplanv1.Phase, note string) {
	t.Helper()
	task := s.Find(id)
	if task == nil || task.GetPhase() != phase || task.GetStatusNote() != note {
		t.Fatalf("fixture: task %s = %v, want phase %s and status note %q", id, task, phase, note)
	}
}

// wantUnchanged fails the test unless the snapshot after equals the one before (same tasks, same
// revision).
func wantUnchanged(t testing.TB, what string, before, after harness.Snapshot) {
	t.Helper()
	if !after.Equal(before) {
		t.Errorf("%s changed the snapshot:\nbefore %v\nafter  %v", what, before, after)
	}
}

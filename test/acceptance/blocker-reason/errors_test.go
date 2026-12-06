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
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-22: SetStatusNote and SetPhase with a note fail with NOT_FOUND on an unknown or deleted task, and with INVALID_ARGUMENT on an invalid phase, an over-long note, an omitted SetStatusNote note or a malformed request, changing nothing.
func TestAC22_APIErrors(t *testing.T) {
	c := harness.NewClient(t)
	live := harness.Add(t, c, seed, "Live", nil)
	deleted := harness.Add(t, c, seed, "Deleted", nil)
	harness.Remove(t, c, seed, deleted.GetId())
	note := legal
	long := strings.Repeat("a", 201)

	noteTests := []struct {
		name string
		req  *dayplanv1.SetStatusNoteRequest
		want connect.Code
	}{
		{"omitted note", &dayplanv1.SetStatusNoteRequest{ClientId: client, TaskId: live.GetId()}, connect.CodeInvalidArgument},
		{"note too long", &dayplanv1.SetStatusNoteRequest{ClientId: client, TaskId: live.GetId(), Note: &long}, connect.CodeInvalidArgument},
		{"empty client_id", &dayplanv1.SetStatusNoteRequest{TaskId: live.GetId(), Note: &note}, connect.CodeInvalidArgument},
		{"over-long client_id", &dayplanv1.SetStatusNoteRequest{ClientId: strings.Repeat("c", 65), TaskId: live.GetId(), Note: &note}, connect.CodeInvalidArgument},
		{"malformed task id", &dayplanv1.SetStatusNoteRequest{ClientId: client, TaskId: "not-a-uuid", Note: &note}, connect.CodeInvalidArgument},
		{"empty task id", &dayplanv1.SetStatusNoteRequest{ClientId: client, Note: &note}, connect.CodeInvalidArgument},
		{"unknown task id", &dayplanv1.SetStatusNoteRequest{ClientId: client, TaskId: uuid.NewString(), Note: &note}, connect.CodeNotFound},
		{"deleted task id", &dayplanv1.SetStatusNoteRequest{ClientId: client, TaskId: deleted.GetId(), Note: &note}, connect.CodeNotFound},
	}
	for _, tt := range noteTests {
		t.Run("SetStatusNote "+tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			_, err := c.SetStatusNote(context.Background(), connect.NewRequest(tt.req))
			harness.WantCode(t, tt.name, err, tt.want)
			wantUnchanged(t, "the failed call", before, harness.TodayList(t, c))
		})
	}

	phaseTests := []struct {
		name string
		req  *dayplanv1.SetPhaseRequest
		want connect.Code
	}{
		{"unspecified phase", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: dayplanv1.Phase_PHASE_UNSPECIFIED, Note: &note}, connect.CodeInvalidArgument},
		{"phase outside the enum", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: dayplanv1.Phase(8), Note: &note}, connect.CodeInvalidArgument},
		{"note too long", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: live.GetId(), Phase: blocked, Note: &long}, connect.CodeInvalidArgument},
		{"empty client_id", &dayplanv1.SetPhaseRequest{TaskId: live.GetId(), Phase: blocked, Note: &note}, connect.CodeInvalidArgument},
		{"malformed task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: "not-a-uuid", Phase: blocked, Note: &note}, connect.CodeInvalidArgument},
		{"unknown task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: uuid.NewString(), Phase: blocked, Note: &note}, connect.CodeNotFound},
		{"deleted task id", &dayplanv1.SetPhaseRequest{ClientId: client, TaskId: deleted.GetId(), Phase: blocked, Note: &note}, connect.CodeNotFound},
	}
	for _, tt := range phaseTests {
		t.Run("SetPhase "+tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			_, err := c.SetPhase(context.Background(), connect.NewRequest(tt.req))
			harness.WantCode(t, tt.name, err, tt.want)
			wantUnchanged(t, "the failed call", before, harness.TodayList(t, c))
		})
	}
}

// AC-22: setting the status and note a task already has (SetPhase with or without the note, SetStatusNote with the same note, also untrimmed, and SetPhase Done on a done task) is a no-op: unchanged revision and task, no change event, no undo step, and the note stays.
func TestAC22_SettingTheSameStatusAndNoteIsANoOp(t *testing.T) {
	tests := []struct {
		name  string
		phase dayplanv1.Phase
		call  func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64)
	}{
		{"SetPhase with the same note", blocked, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := setPhaseNote(t, c, client, id, blocked, legal)
			return res.GetTask(), res.GetRevision()
		}},
		{"SetPhase with the same note untrimmed", blocked, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := setPhaseNote(t, c, client, id, blocked, " "+legal+" ")
			return res.GetTask(), res.GetRevision()
		}},
		{"SetPhase without a note", blocked, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := harness.SetPhase(t, c, client, id, blocked)
			return res.GetTask(), res.GetRevision()
		}},
		{"SetPhase without a note on a waiting status", review, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := harness.SetPhase(t, c, client, id, review)
			return res.GetTask(), res.GetRevision()
		}},
		{"SetStatusNote with the same note", blocked, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := setStatusNote(t, c, client, id, legal)
			return res.GetTask(), res.GetRevision()
		}},
		{"SetStatusNote with the same note untrimmed", blocked, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := setStatusNote(t, c, client, id, "  "+legal+"\t")
			return res.GetTask(), res.GetRevision()
		}},
		{"SetPhase Done on a done task", done, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := harness.SetPhase(t, c, client, id, done)
			return res.GetTask(), res.GetRevision()
		}},
		{"SetPhase Done with the same note on a done task", done, func(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*dayplanv1.Task, uint64) {
			res := setPhaseNote(t, c, client, id, done, legal)
			return res.GetTask(), res.GetRevision()
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			other := harness.Add(t, c, seed, "Other", nil)
			if tt.phase == done {
				setPhaseNote(t, c, seed, task.GetId(), blocked, legal)
				harness.Complete(t, c, seed, task.GetId())
			} else {
				setPhaseNote(t, c, seed, task.GetId(), tt.phase, legal)
			}
			harness.Complete(t, c, client, other.GetId()) // the previous action of client
			before := harness.TodayList(t, c)
			wantFixture(t, before, task.GetId(), tt.phase, legal)
			w := harness.Watch(t, c)

			got, revision := tt.call(t, c, task.GetId())

			if revision != before.Revision {
				t.Errorf("no-op revision = %d, want unchanged %d", revision, before.Revision)
			}
			if want := before.Find(task.GetId()); !proto.Equal(got, want) {
				t.Errorf("no-op response task = %v, want unchanged %v", got, want)
			}
			wantUnchanged(t, "the no-op", before, harness.TodayList(t, c))

			// The next event on the stream is a later real change, not the no-op.
			harness.SetNotes(t, c, seed, other.GetId(), "marker")
			if ev := w.Next(t); ev.GetOriginClientId() != seed || harness.Upserted(ev, other.GetId()) == nil {
				t.Errorf("first event after the no-op = %v, want the seed's marker change", ev)
			}

			// client's Undo undoes the previous action (the complete), not the no-op.
			harness.Undo(t, c, client)
			s := harness.TodayList(t, c)
			if got := s.Task(t, other.GetId()); got.GetPhase() == done {
				t.Errorf("after undo: other task = %v, want the complete undone", got)
			}
			wantStatus(t, "after undo", s, task.GetId(), tt.phase, legal)
		})
	}
}

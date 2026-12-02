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

package priority_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Client IDs used by the tests.
const (
	clientA = "client-a"
	clientB = "client-b"
)

// Short names for the API priorities.
const (
	none   = dayplanv1.Priority_PRIORITY_UNSPECIFIED
	low    = dayplanv1.Priority_PRIORITY_LOW
	medium = dayplanv1.Priority_PRIORITY_MEDIUM
	high   = dayplanv1.Priority_PRIORITY_HIGH
)

// setNotes updates the notes of a task (mask = notes).
func setNotes(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id, notes string) *dayplanv1.Task {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &dayplanv1.Task{Id: id, Notes: notes},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"notes"}},
	}))
	if err != nil {
		t.Fatalf("UpdateTask(notes %q): %v", notes, err)
	}
	return res.Msg.GetTask()
}

// setPriorityReq builds a SetPriority request with the priority field set to p.
func setPriorityReq(client, id string, p dayplanv1.Priority) *connect.Request[dayplanv1.SetPriorityRequest] {
	return connect.NewRequest(&dayplanv1.SetPriorityRequest{ClientId: client, TaskId: id, Priority: p.Enum()})
}

// setPriority sets the priority of a task and returns the response.
func setPriority(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string, p dayplanv1.Priority) *dayplanv1.SetPriorityResponse {
	t.Helper()
	res, err := c.SetPriority(context.Background(), setPriorityReq(client, id, p))
	if err != nil {
		t.Fatalf("SetPriority(%v): %v", p, err)
	}
	return res.Msg
}

// snapshot is today's whole list, every page concatenated, plus the revision of the first page.
type snapshot struct {
	tasks    []*dayplanv1.Task
	revision uint64
}

// equal reports whether two snapshots hold the same tasks, in the same order, at the same
// revision.
func (s snapshot) equal(o snapshot) bool {
	if s.revision != o.revision || len(s.tasks) != len(o.tasks) {
		return false
	}
	for i := range s.tasks {
		if !proto.Equal(s.tasks[i], o.tasks[i]) {
			return false
		}
	}
	return true
}

// find returns the task with the given id, or nil.
func (s snapshot) find(id string) *dayplanv1.Task {
	for _, task := range s.tasks {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// ids returns the task ids in snapshot order.
func (s snapshot) ids() []string {
	out := make([]string, 0, len(s.tasks))
	for _, task := range s.tasks {
		out = append(out, task.GetId())
	}
	return out
}

// today reads today's list (range [Today, Today], so completed-today tasks are included),
// paging to the end.
func today(t *testing.T, c dayplanv1connect.PlannerServiceClient) snapshot {
	t.Helper()
	var out snapshot
	token := ""
	for page := 0; ; page++ {
		if page > 10_000 {
			t.Fatal("GetSnapshot: paging does not terminate")
		}
		res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{
			From: harness.Today, To: harness.Today, PageToken: token,
		}))
		if err != nil {
			t.Fatalf("GetSnapshot: %v", err)
		}
		if page == 0 {
			out.revision = res.Msg.GetRevision()
		}
		out.tasks = append(out.tasks, res.Msg.GetTasks()...)
		token = res.Msg.GetNextPageToken()
		if token == "" {
			return out
		}
	}
}

// priorityOf returns the priority of the task with the given id in today's list, failing the
// test when the task is absent.
func priorityOf(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) dayplanv1.Priority {
	t.Helper()
	task := today(t, c).find(id)
	if task == nil {
		t.Fatalf("task %s is not in today's list", id)
	}
	return task.GetPriority()
}

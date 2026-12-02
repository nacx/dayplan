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

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, Complete, Undo, TodayList, SetNotes, Watch, …)
// are in the harness.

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

// priorityOf returns the priority of the task with the given id in today's list, failing the
// test when the task is absent.
func priorityOf(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) dayplanv1.Priority {
	t.Helper()
	task := harness.TodayList(t, c).Find(id)
	if task == nil {
		t.Fatalf("task %s is not in today's list", id)
	}
	return task.GetPriority()
}

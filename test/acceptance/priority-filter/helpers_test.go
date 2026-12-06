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

package priorityfilter_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Undo, TodayList, All, Watch, WantCode,
// …) are in the harness.

// Client IDs used by the tests. seed builds fixtures, so client's undo history holds only the
// steps under test.
const (
	client = "client-a"
	seed   = "seed"
)

// Short names for the API priorities.
const (
	none   = dayplanv1.Priority_PRIORITY_UNSPECIFIED
	low    = dayplanv1.Priority_PRIORITY_LOW
	medium = dayplanv1.Priority_PRIORITY_MEDIUM
	high   = dayplanv1.Priority_PRIORITY_HIGH
)

// addWith calls AddTask with req and returns the response or the error, so rejection cases can
// check the code.
func addWith(c dayplanv1connect.PlannerServiceClient, req *dayplanv1.AddTaskRequest) (*dayplanv1.AddTaskResponse, error) {
	res, err := c.AddTask(context.Background(), connect.NewRequest(req))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// mustAdd calls AddTask with req and fails the test on an error.
func mustAdd(t *testing.T, c dayplanv1connect.PlannerServiceClient, req *dayplanv1.AddTaskRequest) *dayplanv1.AddTaskResponse {
	t.Helper()
	res, err := addWith(c, req)
	if err != nil {
		t.Fatalf("AddTask(%q, priority %v): %v", req.GetTitle(), req.GetPriority(), err)
	}
	return res
}

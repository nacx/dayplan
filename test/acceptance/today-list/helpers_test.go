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
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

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

// isToday reports whether ts falls on harness.Today in local time.
func isToday(ts interface{ AsTime() time.Time }) bool {
	y, m, d := ts.AsTime().In(time.Local).Date()
	return y == harness.Now.Year() && m == harness.Now.Month() && d == harness.Now.Day()
}

// updateReq builds an UpdateTask request for the task id with the given fields and mask paths.
func updateReq(client, id, title, notes string, paths ...string) *connect.Request[dayplanv1.UpdateTaskRequest] {
	return connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &dayplanv1.Task{Id: id, Title: title, Notes: notes},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: paths},
	})
}

// setTitle updates the title of a task (mask = title).
func setTitle(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id, title string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), updateReq(client, id, title, "", "title"))
	if err != nil {
		t.Fatalf("UpdateTask(title %q): %v", title, err)
	}
	return res.Msg
}

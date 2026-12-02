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
	"google.golang.org/genproto/googleapis/type/date"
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

// setNotes updates the notes of a task (mask = notes).
func setNotes(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id, notes string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), updateReq(client, id, "", notes, "notes"))
	if err != nil {
		t.Fatalf("UpdateTask(notes %q): %v", notes, err)
	}
	return res.Msg
}

// snapshot is the whole content of a range: every page concatenated, plus the revision of
// the first page.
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

// sameTasks reports whether two snapshots hold the same tasks in the same order, whatever
// their revisions.
func (s snapshot) sameTasks(o snapshot) bool {
	return snapshot{tasks: s.tasks}.equal(snapshot{tasks: o.tasks})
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

// today reads today's list (range [Today, Today], so carried-over and completed-today tasks
// are included), paging to the end.
func today(t *testing.T, c dayplanv1connect.PlannerServiceClient) snapshot {
	t.Helper()
	return snapshotRange(t, c, harness.Today, harness.Today, 0)
}

// snapshotRange reads [from, to] with the given page size, paging to the end.
func snapshotRange(t *testing.T, c dayplanv1connect.PlannerServiceClient, from, to *date.Date, pageSize int32) snapshot {
	t.Helper()
	var out snapshot
	token := ""
	for page := 0; ; page++ {
		if page > 10_000 {
			t.Fatal("GetSnapshot: paging does not terminate")
		}
		res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{
			From: from, To: to, PageSize: pageSize, PageToken: token,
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

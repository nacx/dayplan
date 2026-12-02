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

package dragreorder_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Client IDs used by the tests. Fixtures are made by clientB, so clientA starts with no history.
const (
	clientA = "client-a"
	clientB = "client-b"
)

// dayOffset returns the calendar day n days from harness.Today (negative is in the past).
func dayOffset(n int) *date.Date {
	d := harness.Now.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// add adds a task for client on day (nil = no day, i.e. today) at the end of its day and returns it.
func add(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: title, Day: day}))
	if err != nil {
		t.Fatalf("AddTask(%q): %v", title, err)
	}
	return res.Msg.GetTask()
}

// addTasks adds one task for today per title, in order, as clientB.
func addTasks(t *testing.T, c dayplanv1connect.PlannerServiceClient, titles ...string) []*dayplanv1.Task {
	t.Helper()
	out := make([]*dayplanv1.Task, 0, len(titles))
	for _, title := range titles {
		out = append(out, add(t, c, clientB, title, nil))
	}
	return out
}

// complete marks a task done.
func complete(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.CompleteTaskResponse {
	t.Helper()
	res, err := c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
	return res.Msg
}

// remove deletes a task.
func remove(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) {
	t.Helper()
	if _, err := c.DeleteTask(context.Background(), connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id})); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
}

// moveReq is a MoveTask request: id placed right after `after` and right before `before` (empty:
// first / last) on day (nil: the task's current day), in the move session `session` (empty: none).
type moveReq struct {
	client, id, after, before, session string
	day                                *date.Date
}

// call sends the request and returns the raw outcome.
func (m moveReq) call(c dayplanv1connect.PlannerServiceClient) (*dayplanv1.MoveTaskResponse, error) {
	res, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{
		ClientId:     m.client,
		TaskId:       m.id,
		Day:          m.day,
		AfterTaskId:  m.after,
		BeforeTaskId: m.before,
		MoveSession:  m.session,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// move sends the request and fails the test on error.
func move(t *testing.T, c dayplanv1connect.PlannerServiceClient, m moveReq) *dayplanv1.MoveTaskResponse {
	t.Helper()
	res, err := m.call(c)
	if err != nil {
		t.Fatalf("MoveTask(%+v): %v", m, err)
	}
	return res
}

// undo calls Undo for client.
func undo(t *testing.T, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.UndoResponse {
	t.Helper()
	res, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Undo(%s): %v", client, err)
	}
	return res.Msg
}

// redo calls Redo for client.
func redo(t *testing.T, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.RedoResponse {
	t.Helper()
	res, err := c.Redo(context.Background(), connect.NewRequest(&dayplanv1.RedoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Redo(%s): %v", client, err)
	}
	return res.Msg
}

// snapshot is the whole content of a range: every page concatenated, plus the revision of
// the first page. Tasks come in the snapshot order (day, rank, id), which is the list order.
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

// titles returns the task titles in snapshot order.
func (s snapshot) titles() []string {
	out := make([]string, 0, len(s.tasks))
	for _, task := range s.tasks {
		out = append(out, task.GetTitle())
	}
	return out
}

// today reads today's list (range [Today, Today], so carried-over and completed-today tasks
// are included), paging to the end.
func today(t *testing.T, c dayplanv1connect.PlannerServiceClient) snapshot {
	t.Helper()
	return snapshotRange(t, c, harness.Today, harness.Today)
}

// snapshotRange reads [from, to], paging to the end.
func snapshotRange(t *testing.T, c dayplanv1connect.PlannerServiceClient, from, to *date.Date) snapshot {
	t.Helper()
	var out snapshot
	token := ""
	for page := 0; ; page++ {
		if page > 10_000 {
			t.Fatal("GetSnapshot: paging does not terminate")
		}
		res, err := c.GetSnapshot(context.Background(), connect.NewRequest(&dayplanv1.GetSnapshotRequest{
			From: from, To: to, PageToken: token,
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

// wantOrder fails the test unless today's list reads want (by title), and returns the snapshot.
func wantOrder(t *testing.T, c dayplanv1connect.PlannerServiceClient, want ...string) snapshot {
	t.Helper()
	s := today(t, c)
	if got := s.titles(); !slices.Equal(got, want) {
		t.Errorf("today's order = %v, want %v", got, want)
	}
	return s
}

// sameDay reports whether two dates are the same calendar day.
func sameDay(a, b *date.Date) bool {
	return a.GetYear() == b.GetYear() && a.GetMonth() == b.GetMonth() && a.GetDay() == b.GetDay()
}

// watcher is an open WatchChanges stream whose baseline message has been consumed.
type watcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchChangesResponse]
}

// watch subscribes to WatchChanges and consumes the baseline message.
func watch(t *testing.T, c dayplanv1connect.PlannerServiceClient) *watcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchChanges(ctx, connect.NewRequest(&dayplanv1.WatchChangesRequest{}))
	if err != nil {
		t.Fatalf("WatchChanges: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	if !stream.Receive() {
		t.Fatalf("WatchChanges: no baseline message: %v", stream.Err())
	}
	return &watcher{stream: stream}
}

// next returns the next change event.
func (w *watcher) next(t *testing.T) *dayplanv1.WatchChangesResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchChanges: no change event: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// upserted returns the task with the given id among the event's upserted tasks, or nil.
func upserted(ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	for _, task := range ev.GetUpserted() {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

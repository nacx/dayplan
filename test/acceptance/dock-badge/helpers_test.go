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

package dockbadge_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// client is the client ID used by the tests.
const client = "client-a"

// dayOffset returns the calendar day n days from harness.Today (negative is in the past).
func dayOffset(n int) *date.Date {
	d := harness.Now.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// add adds a task on day (nil = no day, i.e. today) and returns it.
func add(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: title, Day: day}))
	if err != nil {
		t.Fatalf("AddTask(%q): %v", title, err)
	}
	return res.Msg.GetTask()
}

// start marks a task in progress (PHASE_DOING).
func start(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
	t.Helper()
	if _, err := c.StartTask(context.Background(), connect.NewRequest(&dayplanv1.StartTaskRequest{ClientId: client, TaskId: id})); err != nil {
		t.Fatalf("StartTask: %v", err)
	}
}

// complete marks a task done.
func complete(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
	t.Helper()
	if _, err := c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id})); err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
}

// uncomplete marks a task not done.
func uncomplete(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
	t.Helper()
	if _, err := c.UncompleteTask(context.Background(), connect.NewRequest(&dayplanv1.UncompleteTaskRequest{ClientId: client, TaskId: id})); err != nil {
		t.Fatalf("UncompleteTask: %v", err)
	}
}

// remove deletes a task.
func remove(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) {
	t.Helper()
	if _, err := c.DeleteTask(context.Background(), connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id})); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
}

// undo calls Undo for the test client.
func undo(t *testing.T, c dayplanv1connect.PlannerServiceClient) {
	t.Helper()
	if _, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: client})); err != nil {
		t.Fatalf("Undo: %v", err)
	}
}

// redo calls Redo for the test client.
func redo(t *testing.T, c dayplanv1connect.PlannerServiceClient) {
	t.Helper()
	if _, err := c.Redo(context.Background(), connect.NewRequest(&dayplanv1.RedoRequest{ClientId: client})); err != nil {
		t.Fatalf("Redo: %v", err)
	}
}

// pendingCount reads the current pending count with GetPendingCount.
func pendingCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) int32 {
	t.Helper()
	res, err := c.GetPendingCount(context.Background(), connect.NewRequest(&dayplanv1.GetPendingCountRequest{}))
	if err != nil {
		t.Fatalf("GetPendingCount: %v", err)
	}
	return res.Msg.GetCount()
}

// countWatcher is an open WatchPendingCount stream.
type countWatcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchPendingCountResponse]
}

// watchCount opens a WatchPendingCount stream. The stream is bounded by a timeout, so a value
// that never arrives fails the test instead of hanging it.
func watchCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) *countWatcher {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	stream, err := c.WatchPendingCount(ctx, connect.NewRequest(&dayplanv1.WatchPendingCountRequest{}))
	if err != nil {
		t.Fatalf("WatchPendingCount: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	return &countWatcher{stream: stream}
}

// next returns the next count on the stream.
func (w *countWatcher) next(t *testing.T, what string) int32 {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchPendingCount: no value %s: %v", what, w.stream.Err())
	}
	return w.stream.Msg().GetCount()
}

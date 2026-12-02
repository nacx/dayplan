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

package harness

// Shared acceptance helpers: one call per command, failing the test on an error. Feature folders
// keep only their feature-specific helpers.

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
)

// DayOffset returns the calendar day n days from Today (negative is in the past).
func DayOffset(n int) *date.Date {
	d := Now.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// Add adds a task for client on day (nil = no day, i.e. today) and returns it.
func Add(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: title, Day: day}))
	if err != nil {
		t.Fatalf("AddTask(%q): %v", title, err)
	}
	return res.Msg.GetTask()
}

// Start marks a task in progress (PHASE_DOING).
func Start(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StartTaskResponse {
	t.Helper()
	res, err := c.StartTask(context.Background(), connect.NewRequest(&dayplanv1.StartTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	return res.Msg
}

// Complete marks a task done.
func Complete(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.CompleteTaskResponse {
	t.Helper()
	res, err := c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
	return res.Msg
}

// Uncomplete marks a task not done (reopens it).
func Uncomplete(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.UncompleteTaskResponse {
	t.Helper()
	res, err := c.UncompleteTask(context.Background(), connect.NewRequest(&dayplanv1.UncompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("UncompleteTask: %v", err)
	}
	return res.Msg
}

// Remove deletes a task.
func Remove(t testing.TB, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.DeleteTaskResponse {
	t.Helper()
	res, err := c.DeleteTask(context.Background(), connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	return res.Msg
}

// Undo calls Undo for client.
func Undo(t testing.TB, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.UndoResponse {
	t.Helper()
	res, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Undo(%s): %v", client, err)
	}
	return res.Msg
}

// Redo calls Redo for client.
func Redo(t testing.TB, c dayplanv1connect.PlannerServiceClient, client string) *dayplanv1.RedoResponse {
	t.Helper()
	res, err := c.Redo(context.Background(), connect.NewRequest(&dayplanv1.RedoRequest{ClientId: client}))
	if err != nil {
		t.Fatalf("Redo(%s): %v", client, err)
	}
	return res.Msg
}

// Watcher is an open WatchChanges stream whose baseline message has been consumed.
type Watcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchChangesResponse]
}

// Watch subscribes to WatchChanges and consumes the baseline message. The stream is bounded by a
// timeout, so an event that never arrives fails the test instead of hanging it.
func Watch(t testing.TB, c dayplanv1connect.PlannerServiceClient) *Watcher {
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
	return &Watcher{stream: stream}
}

// Next returns the next change event.
func (w *Watcher) Next(t testing.TB) *dayplanv1.WatchChangesResponse {
	t.Helper()
	if !w.stream.Receive() {
		t.Fatalf("WatchChanges: no change event: %v", w.stream.Err())
	}
	return w.stream.Msg()
}

// At skips events older than revision and returns the event published at revision.
func (w *Watcher) At(t testing.TB, revision uint64) *dayplanv1.WatchChangesResponse {
	t.Helper()
	for {
		ev := w.Next(t)
		switch {
		case ev.GetRevision() == revision:
			return ev
		case ev.GetRevision() > revision:
			t.Fatalf("WatchChanges: no event at revision %d (got %d: %v)", revision, ev.GetRevision(), ev)
		}
	}
}

// Upserted returns the task with the given id among the event's upserted tasks, or nil.
func Upserted(ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	for _, task := range ev.GetUpserted() {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

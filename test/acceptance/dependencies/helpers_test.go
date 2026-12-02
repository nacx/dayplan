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

package dependencies_test

import (
	"context"
	"sort"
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

// Link kinds (read from the dependent) and roles (read from the task carrying the link).
const (
	blockedBy = dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY
	dependsOn = dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON

	roleBlockedBy = dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY
	roleBlocks    = dayplanv1.LinkRole_LINK_ROLE_BLOCKS
	roleDependsOn = dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON
	roleNeededBy  = dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY
)

// noLinks is the expected link set of a task without live links.
var noLinks = map[string]dayplanv1.LinkRole{}

// dayOffset returns the calendar day n days from harness.Today (negative is in the past).
func dayOffset(n int) *date.Date {
	d := harness.Now.AddDate(0, 0, n)
	return &date.Date{Year: int32(d.Year()), Month: int32(d.Month()), Day: int32(d.Day())} //nolint:gosec // calendar values fit in int32
}

// add adds a task for clientA on day (nil = no day, i.e. today) and returns it.
func add(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, day *date.Date) *dayplanv1.Task {
	t.Helper()
	res, err := c.AddTask(context.Background(), connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: clientA, Title: title, Day: day}))
	if err != nil {
		t.Fatalf("AddTask(%q): %v", title, err)
	}
	return res.Msg.GetTask()
}

// linkErr links dependent to prereq with kind for client and returns the call's outcome.
func linkErr(c dayplanv1connect.PlannerServiceClient, client, dependent, prereq string, kind dayplanv1.LinkKind) (*dayplanv1.LinkTasksResponse, error) {
	res, err := c.LinkTasks(context.Background(), connect.NewRequest(&dayplanv1.LinkTasksRequest{
		ClientId: client, TaskId: dependent, PrerequisiteTaskId: prereq, Kind: kind,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// link links dependent to prereq with kind for client ("dependent <kind> prereq").
func link(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, dependent, prereq string, kind dayplanv1.LinkKind) *dayplanv1.LinkTasksResponse {
	t.Helper()
	res, err := linkErr(c, client, dependent, prereq, kind)
	if err != nil {
		t.Fatalf("LinkTasks(%s %s %s): %v", dependent, kind, prereq, err)
	}
	return res
}

// unlink removes the link between a and b for client.
func unlink(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, a, b string) *dayplanv1.UnlinkTasksResponse {
	t.Helper()
	res, err := c.UnlinkTasks(context.Background(), connect.NewRequest(&dayplanv1.UnlinkTasksRequest{
		ClientId: client, TaskId: a, OtherTaskId: b,
	}))
	if err != nil {
		t.Fatalf("UnlinkTasks(%s, %s): %v", a, b, err)
	}
	return res.Msg
}

// search asks for the link candidates of id matching query, near day, with pageSize.
func search(t *testing.T, c dayplanv1connect.PlannerServiceClient, id, query string, day *date.Date, pageSize int32) []*dayplanv1.LinkCandidate {
	t.Helper()
	res, err := c.SearchLinkCandidates(context.Background(), connect.NewRequest(&dayplanv1.SearchLinkCandidatesRequest{
		TaskId: id, Query: query, Day: day, PageSize: pageSize,
	}))
	if err != nil {
		t.Fatalf("SearchLinkCandidates(%q): %v", query, err)
	}
	return res.Msg.GetCandidates()
}

// start marks a task in progress for client.
func start(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.StartTaskResponse {
	t.Helper()
	res, err := c.StartTask(context.Background(), connect.NewRequest(&dayplanv1.StartTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	return res.Msg
}

// setTitle updates the title of a task for client (mask = title).
func setTitle(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id, title string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &dayplanv1.Task{Id: id, Title: title},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	if err != nil {
		t.Fatalf("UpdateTask(title %q): %v", title, err)
	}
	return res.Msg
}

// complete marks a task done for client.
func complete(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.CompleteTaskResponse {
	t.Helper()
	res, err := c.CompleteTask(context.Background(), connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
	return res.Msg
}

// uncomplete marks a task not done for client.
func uncomplete(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.UncompleteTaskResponse {
	t.Helper()
	res, err := c.UncompleteTask(context.Background(), connect.NewRequest(&dayplanv1.UncompleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("UncompleteTask: %v", err)
	}
	return res.Msg
}

// remove deletes a task for client.
func remove(t *testing.T, c dayplanv1connect.PlannerServiceClient, client, id string) *dayplanv1.DeleteTaskResponse {
	t.Helper()
	res, err := c.DeleteTask(context.Background(), connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id}))
	if err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	return res.Msg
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

// pendingCount reads the current pending count.
func pendingCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) int32 {
	t.Helper()
	res, err := c.GetPendingCount(context.Background(), connect.NewRequest(&dayplanv1.GetPendingCountRequest{}))
	if err != nil {
		t.Fatalf("GetPendingCount: %v", err)
	}
	return res.Msg.GetCount()
}

// snapshot is the whole content of a range: the tasks of every page, the related tasks of
// every page (deduplicated, minus tasks in the range), and the revision of the first page.
type snapshot struct {
	tasks    map[string]*dayplanv1.Task
	related  map[string]*dayplanv1.Task
	revision uint64
}

// read reads [from, to], paging to the end.
func read(t *testing.T, c dayplanv1connect.PlannerServiceClient, from, to *date.Date) snapshot {
	t.Helper()
	out := snapshot{tasks: map[string]*dayplanv1.Task{}, related: map[string]*dayplanv1.Task{}}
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
		for _, task := range res.Msg.GetTasks() {
			out.tasks[task.GetId()] = task
		}
		for _, task := range res.Msg.GetRelated() {
			out.related[task.GetId()] = task
		}
		token = res.Msg.GetNextPageToken()
		if token == "" {
			break
		}
	}
	for id := range out.tasks {
		delete(out.related, id)
	}
	return out
}

// all reads every task the tests create: a wide range around today.
func all(t *testing.T, c dayplanv1connect.PlannerServiceClient) snapshot {
	t.Helper()
	return read(t, c, dayOffset(-30), dayOffset(30))
}

// task returns the task with the given id in the snapshot's range, failing if it isn't there.
func (s snapshot) task(t *testing.T, id string) *dayplanv1.Task {
	t.Helper()
	task, ok := s.tasks[id]
	if !ok {
		t.Fatalf("task %s not in the snapshot", id)
	}
	return task
}

// equal reports whether two snapshots hold the same tasks, in the same state, at the same
// revision.
func (s snapshot) equal(o snapshot) bool {
	if s.revision != o.revision || len(s.tasks) != len(o.tasks) {
		return false
	}
	for id, task := range s.tasks {
		if !proto.Equal(task, o.tasks[id]) {
			return false
		}
	}
	return true
}

// linksOf returns the links of task as a map from the other task's ID to the role, failing if
// the same other task appears twice (at most one link per pair).
func linksOf(t *testing.T, task *dayplanv1.Task) map[string]dayplanv1.LinkRole {
	t.Helper()
	out := map[string]dayplanv1.LinkRole{}
	for _, l := range task.GetLinks() {
		if prev, dup := out[l.GetTaskId()]; dup {
			t.Errorf("%q: two links to %s (%s and %s), want at most one per pair", task.GetTitle(), l.GetTaskId(), prev, l.GetRole())
		}
		out[l.GetTaskId()] = l.GetRole()
	}
	return out
}

// wantLinks checks that task has exactly the links in want (other task ID → role).
func wantLinks(t *testing.T, what string, task *dayplanv1.Task, want map[string]dayplanv1.LinkRole) {
	t.Helper()
	got := linksOf(t, task)
	if len(got) != len(want) {
		t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), describe(got), describe(want))
		return
	}
	for id, role := range want {
		if got[id] != role {
			t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), describe(got), describe(want))
			return
		}
	}
}

// wantBlocked checks the derived blocked state of task.
func wantBlocked(t *testing.T, what string, task *dayplanv1.Task, want bool) {
	t.Helper()
	if task.GetBlocked() != want {
		t.Errorf("%s: %q blocked = %v, want %v", what, task.GetTitle(), task.GetBlocked(), want)
	}
}

// describe renders a link map deterministically for failure messages.
func describe(links map[string]dayplanv1.LinkRole) []string {
	out := make([]string, 0, len(links))
	for id, role := range links {
		out = append(out, role.String()+" "+id)
	}
	sort.Strings(out)
	return out
}

// upserted returns the task with the given id among the response's or event's upserted tasks,
// or nil.
func upserted(ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	for _, task := range ev.GetUpserted() {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// mustUpserted is upserted that fails the test when the task is missing.
func mustUpserted(t *testing.T, what string, ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	t.Helper()
	task := upserted(ev, id)
	if task == nil {
		t.Fatalf("%s: task %s not among the upserted tasks", what, id)
	}
	return task
}

// wantCode checks that err is a Connect error with the given code.
func wantCode(t *testing.T, what string, err error, want connect.Code) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: succeeded, want %s", what, want)
		return
	}
	if got := connect.CodeOf(err); got != want {
		t.Errorf("%s: code %s (%v), want %s", what, got, err, want)
	}
}

// watcher is an open WatchChanges stream whose baseline message has been consumed.
type watcher struct {
	stream *connect.ServerStreamForClient[dayplanv1.WatchChangesResponse]
}

// watch subscribes to WatchChanges and consumes the baseline message. The stream is bounded by
// a timeout, so an event that never arrives fails the test instead of hanging it.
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

// at skips events older than revision and returns the event published at revision.
func (w *watcher) at(t *testing.T, revision uint64) *dayplanv1.WatchChangesResponse {
	t.Helper()
	for {
		if !w.stream.Receive() {
			t.Fatalf("WatchChanges: no event at revision %d: %v", revision, w.stream.Err())
		}
		ev := w.stream.Msg()
		switch {
		case ev.GetRevision() == revision:
			return ev
		case ev.GetRevision() > revision:
			t.Fatalf("WatchChanges: no event at revision %d (got %d: %v)", revision, ev.GetRevision(), ev)
		}
	}
}

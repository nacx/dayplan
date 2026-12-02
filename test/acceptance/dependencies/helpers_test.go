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

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, Complete, Undo, SnapshotRange, Watch, …) are in
// the harness.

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

// pendingCount reads the current pending count.
func pendingCount(t *testing.T, c dayplanv1connect.PlannerServiceClient) int32 {
	t.Helper()
	res, err := c.GetPendingCount(context.Background(), connect.NewRequest(&dayplanv1.GetPendingCountRequest{}))
	if err != nil {
		t.Fatalf("GetPendingCount: %v", err)
	}
	return res.Msg.GetCount()
}

// snapshot is the whole content of a range (harness.Snapshot) plus its related tasks
// deduplicated across pages, minus tasks in the range.
type snapshot struct {
	harness.Snapshot
	related map[string]*dayplanv1.Task
}

// read reads [from, to], paging to the end, and collects the related tasks.
func read(t *testing.T, c dayplanv1connect.PlannerServiceClient, from, to *date.Date) snapshot {
	t.Helper()
	out := snapshot{Snapshot: harness.SnapshotRange(t, c, from, to, 0), related: map[string]*dayplanv1.Task{}}
	for _, task := range out.Related {
		out.related[task.GetId()] = task
	}
	for _, task := range out.Tasks {
		delete(out.related, task.GetId())
	}
	return out
}

// all reads every task the tests create: a wide range around today.
func all(t *testing.T, c dayplanv1connect.PlannerServiceClient) snapshot {
	t.Helper()
	return read(t, c, harness.DayOffset(-30), harness.DayOffset(30))
}

// task returns the task with the given id in the snapshot's range, failing if it isn't there.
func (s snapshot) task(t *testing.T, id string) *dayplanv1.Task {
	t.Helper()
	task := s.Find(id)
	if task == nil {
		t.Fatalf("task %s not in the snapshot", id)
	}
	return task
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

// mustUpserted is harness.Upserted that fails the test when the task is missing.
func mustUpserted(t *testing.T, what string, ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	t.Helper()
	task := harness.Upserted(ev, id)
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

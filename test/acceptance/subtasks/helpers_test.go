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

package subtasks_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Nest, Unnest, SetCollapsed, Complete,
// Undo, SnapshotRange, …) are in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the command under test.
const (
	client = "client-a"
	seed   = "seed"
)

// all reads every task the tests create: a wide range around today. Subtasks are returned like
// any task, in (day, rank, id) order, so the subtasks of a parent (same day) come in their
// sibling order.
func all(t *testing.T, c dayplanv1connect.PlannerServiceClient) harness.Snapshot {
	t.Helper()
	return harness.SnapshotRange(t, c, harness.DayOffset(-30), harness.DayOffset(30), 0)
}

// get returns the task with the given id in s, failing the test if it isn't there.
func get(t *testing.T, s harness.Snapshot, id string) *dayplanv1.Task {
	t.Helper()
	task := s.Find(id)
	if task == nil {
		t.Fatalf("task %s not in the snapshot", id)
	}
	return task
}

// children returns the titles of the subtasks of parent in s, in their sibling order.
func children(s harness.Snapshot, parent string) []string {
	out := []string{}
	for _, task := range s.Tasks {
		if task.GetParentId() == parent {
			out = append(out, task.GetTitle())
		}
	}
	return out
}

// topLevel returns the titles of today's top-level tasks (carried-over ones included), in list
// order.
func topLevel(t *testing.T, c dayplanv1connect.PlannerServiceClient) []string {
	t.Helper()
	out := []string{}
	for _, task := range harness.TodayList(t, c).Tasks {
		if task.GetParentId() == "" {
			out = append(out, task.GetTitle())
		}
	}
	return out
}

// wantChildren fails the test unless parent's subtasks in s are want (by title, in order).
func wantChildren(t *testing.T, what string, s harness.Snapshot, parent *dayplanv1.Task, want ...string) {
	t.Helper()
	if got := children(s, parent.GetId()); !slices.Equal(got, want) {
		t.Errorf("%s: subtasks of %q = %v, want %v", what, parent.GetTitle(), got, want)
	}
}

// wantFixture stops the test unless each parent (by id) has the given subtasks (by title, in
// order), so a test whose fixture didn't build the tree can't pass for the wrong reason.
func wantFixture(t *testing.T, c dayplanv1connect.PlannerServiceClient, parents map[string][]string) {
	t.Helper()
	s := all(t, c)
	for id, want := range parents {
		if got := children(s, id); !slices.Equal(got, want) {
			t.Fatalf("fixture: subtasks of %q = %v, want %v", get(t, s, id).GetTitle(), got, want)
		}
	}
}

// wantTop fails the test unless today's top-level order is want (by title).
func wantTop(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, want ...string) {
	t.Helper()
	if got := topLevel(t, c); !slices.Equal(got, want) {
		t.Errorf("%s: top-level order = %v, want %v", what, got, want)
	}
}

// dayKey renders a date as YYYY-MM-DD ("none" when unset), for comparisons and messages.
func dayKey(d *date.Date) string {
	if d == nil {
		return "none"
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.GetYear(), d.GetMonth(), d.GetDay())
}

// wantDay fails the test unless the task with id in s is on day.
func wantDay(t *testing.T, what string, s harness.Snapshot, id string, day *date.Date) {
	t.Helper()
	task := get(t, s, id)
	if got, want := dayKey(task.GetDay()), dayKey(day); got != want {
		t.Errorf("%s: %q is on %s, want %s", what, task.GetTitle(), got, want)
	}
}

// wantParent fails the test unless the task with id in s has parent (empty: top-level).
func wantParent(t *testing.T, what string, s harness.Snapshot, id, parent string) {
	t.Helper()
	task := get(t, s, id)
	if got := task.GetParentId(); got != parent {
		t.Errorf("%s: %q has parent %q, want %q", what, task.GetTitle(), got, parent)
	}
}

// wantDone fails the test unless each task with the given ids in s is done (or open, when done
// is false).
func wantDone(t *testing.T, what string, s harness.Snapshot, done bool, ids ...string) {
	t.Helper()
	for _, id := range ids {
		task := get(t, s, id)
		if got := task.GetPhase() == dayplanv1.Phase_PHASE_DONE; got != done {
			t.Errorf("%s: %q done = %v (phase %s), want %v", what, task.GetTitle(), got, task.GetPhase(), done)
		}
	}
}

// place is where a task sits in the tree: its parent, its day, and its index among its
// siblings (the tasks with the same parent and day).
type place struct {
	parent, day string
	index       int
}

// shape returns the place of every task in s, by id.
func shape(s harness.Snapshot) map[string]place {
	out := map[string]place{}
	next := map[[2]string]int{}
	for _, task := range s.Tasks {
		key := [2]string{task.GetParentId(), dayKey(task.GetDay())}
		out[task.GetId()] = place{parent: key[0], day: key[1], index: next[key]}
		next[key]++
	}
	return out
}

// wantShape fails the test unless every task has the same place in got as in want.
func wantShape(t *testing.T, what string, got, want harness.Snapshot) {
	t.Helper()
	g, w := shape(got), shape(want)
	if len(g) != len(w) {
		t.Errorf("%s: %d tasks, want %d", what, len(g), len(w))
	}
	for id, wp := range w {
		gp, ok := g[id]
		if !ok {
			t.Errorf("%s: task %s missing", what, id)
			continue
		}
		if gp != wp {
			t.Errorf("%s: %q is at %+v, want %+v", what, get(t, want, id).GetTitle(), gp, wp)
		}
	}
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

// rejected runs call, checks that it fails with want and that nothing changed (the whole
// snapshot, revision included, is the same).
func rejected(t *testing.T, c dayplanv1connect.PlannerServiceClient, what string, want connect.Code, call func() error) {
	t.Helper()
	before := all(t, c)
	wantCode(t, what, call(), want)
	if after := all(t, c); !after.Equal(before) {
		t.Errorf("%s: the rejected call changed the snapshot:\nbefore %v\nafter  %v", what, before, after)
	}
}

// wantNoUndo checks that client has nothing to undo: Undo changes nothing and keeps the revision.
func wantNoUndo(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient) {
	t.Helper()
	before := all(t, c)
	u := harness.Undo(t, c, client)
	if u.GetRevision() != before.Revision || len(u.GetUpserted()) != 0 || len(u.GetRemovedIds()) != 0 {
		t.Errorf("%s: undo = %v, want nothing undone at revision %d", what, u, before.Revision)
	}
}

// nest sends NestTask and returns the error.
func nest(c dayplanv1connect.PlannerServiceClient, cl, id, parent string) error {
	_, err := c.NestTask(context.Background(), connect.NewRequest(&dayplanv1.NestTaskRequest{ClientId: cl, TaskId: id, ParentTaskId: parent}))
	return err
}

// unnest sends UnnestTask and returns the error.
func unnest(c dayplanv1connect.PlannerServiceClient, cl, id string) error {
	_, err := c.UnnestTask(context.Background(), connect.NewRequest(&dayplanv1.UnnestTaskRequest{ClientId: cl, TaskId: id}))
	return err
}

// add sends AddTask and returns the error.
func add(c dayplanv1connect.PlannerServiceClient, req *dayplanv1.AddTaskRequest) error {
	_, err := c.AddTask(context.Background(), connect.NewRequest(req))
	return err
}

// undo sends Undo for cl and returns the error.
func undo(c dayplanv1connect.PlannerServiceClient, cl string) error {
	_, err := c.Undo(context.Background(), connect.NewRequest(&dayplanv1.UndoRequest{ClientId: cl}))
	return err
}

// redo sends Redo for cl and returns the error.
func redo(c dayplanv1connect.PlannerServiceClient, cl string) error {
	_, err := c.Redo(context.Background(), connect.NewRequest(&dayplanv1.RedoRequest{ClientId: cl}))
	return err
}

// moveReq is a MoveTask request: id placed under parent (nil: keep the current parent; "": top
// level) right after `after` and right before `before` (empty: first / last) on day (nil: the
// task's current day, or the parent's).
type moveReq struct {
	client, id, after, before string
	parent                    *string
	day                       *date.Date
}

// String renders the request for failure messages (the parent by value, "<unset>" when nil).
func (m moveReq) String() string {
	parent := "<unset>"
	if m.parent != nil {
		parent = fmt.Sprintf("%q", *m.parent)
	}
	return fmt.Sprintf("{client:%s id:%s parent:%s after:%s before:%s day:%s}", m.client, m.id, parent, m.after, m.before, dayKey(m.day))
}

// call sends the request and returns the raw outcome.
func (m moveReq) call(c dayplanv1connect.PlannerServiceClient) (*dayplanv1.MoveTaskResponse, error) {
	res, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{
		ClientId:     m.client,
		TaskId:       m.id,
		Day:          m.day,
		AfterTaskId:  m.after,
		BeforeTaskId: m.before,
		ParentTaskId: m.parent,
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
		t.Fatalf("MoveTask(%s): %v", m, err)
	}
	return res
}

// under is a MoveTask parent: the task with the given id ("" for the top level).
func under(id string) *string { return &id }

// mustUpserted is harness.Upserted that fails the test when the task is missing.
func mustUpserted(t *testing.T, what string, ev interface{ GetUpserted() []*dayplanv1.Task }, id string) *dayplanv1.Task {
	t.Helper()
	task := harness.Upserted(ev, id)
	if task == nil {
		t.Fatalf("%s: task %s not among the upserted tasks", what, id)
	}
	return task
}

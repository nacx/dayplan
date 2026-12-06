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
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// wantCollapsed fails the test unless the task with id reads collapsed (or expanded).
func wantCollapsed(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, id string, want bool) {
	t.Helper()
	if got := harness.All(t, c).Task(t, id).GetCollapsed(); got != want {
		t.Errorf("%s: collapsed = %v, want %v", what, got, want)
	}
}

// AC-20: a collapsed task reads collapsed (also after the app's data is reopened); setting the
// same value again is a no-op; and an undo or redo right after collapsing undoes or redoes the
// previous command (here a title edit of the same task) without expanding it.
func TestAC20_CollapsedFlagPersistsAndIsNotUndoable(t *testing.T) {
	st := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := st.Client()
	p := harness.Add(t, c, seed, "P", nil).GetId()
	wantCollapsed(t, "new task", c, p, false)

	harness.SetTitle(t, c, client, p, "P renamed")
	res := harness.SetCollapsed(t, c, client, p, true)
	if !res.GetTask().GetCollapsed() {
		t.Error("response: collapsed = false, want true")
	}
	wantCollapsed(t, "after collapsing", c, p, true)

	if again := harness.SetCollapsed(t, c, client, p, true); again.GetRevision() != res.GetRevision() {
		t.Errorf("collapsing again: revision %d, want unchanged %d (no-op)", again.GetRevision(), res.GetRevision())
	}

	harness.Undo(t, c, client)
	s := harness.All(t, c)
	if got := s.Task(t, p).GetTitle(); got != "P" {
		t.Errorf("after undo: title %q, want %q (the undo undoes the title edit)", got, "P")
	}
	if !s.Task(t, p).GetCollapsed() {
		t.Error("after undo: P expanded, want still collapsed")
	}
	harness.Redo(t, c, client)
	s = harness.All(t, c)
	if got := s.Task(t, p).GetTitle(); got != "P renamed" {
		t.Errorf("after redo: title %q, want %q", got, "P renamed")
	}
	if !s.Task(t, p).GetCollapsed() {
		t.Error("after redo: P expanded, want still collapsed")
	}

	c = st.Restart(t)
	wantCollapsed(t, "after a restart", c, p, true)

	harness.SetCollapsed(t, c, client, p, false)
	wantCollapsed(t, "after expanding", c, p, false)
	c = st.Restart(t)
	wantCollapsed(t, "after expanding and a restart", c, p, false)
}

// AC-20: a parent with a subtask, collapsed, reads collapsed with its subtask still under it,
// also after a restart; an undo right after collapsing undoes the previous command (adding the
// subtask) and leaves P collapsed.
func TestAC20_CollapsedParent(t *testing.T) {
	st := harness.NewStack(t, harness.NewSettableClock(harness.Now))
	c := st.Client()
	pt := harness.Add(t, c, seed, "P", nil)
	p := pt.GetId()
	harness.AddSub(t, c, seed, "S1", p, "")
	s2 := harness.AddSub(t, c, client, "S2", p, "").GetId()

	harness.SetCollapsed(t, c, client, p, true)
	wantCollapsed(t, "after collapsing", c, p, true)
	wantChildren(t, "after collapsing", harness.All(t, c), pt, "S1", "S2")

	harness.Undo(t, c, client)
	s := harness.All(t, c)
	if s.Find(s2) != nil {
		t.Error("after undo: S2 still read, want the undo to undo adding it")
	}
	if !s.Task(t, p).GetCollapsed() {
		t.Error("after undo: P expanded, want still collapsed")
	}

	c = st.Restart(t)
	wantCollapsed(t, "after a restart", c, p, true)
	wantChildren(t, "after a restart", harness.All(t, c), pt, "S1")
}

// AC-20: SetCollapsed on an unknown or deleted task is not found, a malformed or incomplete
// request is invalid argument; nothing changes and no undo step is recorded.
func TestAC20_SetCollapsedErrorsChangeNothing(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil).GetId()
	d := harness.Add(t, c, seed, "D", nil).GetId()
	harness.Remove(t, c, seed, d)
	yes := true

	set := func(req *dayplanv1.SetCollapsedRequest) func() error {
		return func() error {
			_, err := c.SetCollapsed(context.Background(), connect.NewRequest(req))
			return err
		}
	}
	runRejections(t, c, []rejection{
		{"unknown task", notFound, set(&dayplanv1.SetCollapsedRequest{ClientId: client, TaskId: uuid.NewString(), Collapsed: &yes})},
		{"deleted task", notFound, set(&dayplanv1.SetCollapsedRequest{ClientId: client, TaskId: d, Collapsed: &yes})},
		{"malformed task id", invalid, set(&dayplanv1.SetCollapsedRequest{ClientId: client, TaskId: "not-a-uuid", Collapsed: &yes})},
		{"collapsed omitted", invalid, set(&dayplanv1.SetCollapsedRequest{ClientId: client, TaskId: p})},
		{"missing client id", invalid, set(&dayplanv1.SetCollapsedRequest{TaskId: p, Collapsed: &yes})},
	})
}

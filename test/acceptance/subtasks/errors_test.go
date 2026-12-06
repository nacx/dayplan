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
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

const (
	invalid      = connect.CodeInvalidArgument
	notFound     = connect.CodeNotFound
	precondition = connect.CodeFailedPrecondition
)

// rejection is one rejected call and the code it must fail with.
type rejection struct {
	name string
	want connect.Code
	call func() error
}

// runRejections checks every rejection (code, nothing changed) and then that none of them
// recorded an undo step for client.
func runRejections(t *testing.T, c dayplanv1connect.PlannerServiceClient, cases []rejection) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rejected(t, c, tt.name, tt.want, tt.call)
		})
	}
	t.Run("rejected commands record no undo step", func(t *testing.T) {
		wantNoUndo(t, "after the rejections", c)
	})
}

// AC-3: nesting a task that has subtasks, nesting a subtask, or placing any task under a subtask
// (by NestTask, AddTask or MoveTask) is rejected with failed precondition and changes nothing.
func TestAC3_OneLevelOnly(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil).GetId()
	s1 := harness.AddSub(t, c, seed, "S1", a, "").GetId()
	b := harness.Add(t, c, seed, "B", nil).GetId()
	t1 := harness.AddSub(t, c, seed, "T1", b, "").GetId()
	x := harness.Add(t, c, seed, "X", nil).GetId()
	wantFixture(t, c, map[string][]string{a: {"S1"}, b: {"T1"}})

	runRejections(t, c, []rejection{
		{"nest B (has subtasks) under A", precondition, func() error { return nest(c, client, b, a) }},
		{"nest X under subtask S1", precondition, func() error { return nest(c, client, x, s1) }},
		{"nest subtask T1 under subtask S1", precondition, func() error { return nest(c, client, t1, s1) }},
		{"nest subtask T1 under A", precondition, func() error { return nest(c, client, t1, a) }},
		{"add a task under subtask S1", precondition, func() error {
			return add(c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "new", ParentTaskId: s1})
		}},
		{"move X under subtask S1", precondition, func() error {
			_, err := moveReq{client: client, id: x, parent: under(s1)}.call(c)
			return err
		}},
		{"move subtask T1 under subtask S1", precondition, func() error {
			_, err := moveReq{client: client, id: t1, parent: under(s1)}.call(c)
			return err
		}},
	})
}

// AC-3: an undo or redo that would break the one-level rule because another client changed the
// tree since (the task got subtasks of its own) is rejected with failed precondition, changes
// nothing and keeps its step: once the tree allows it again, the same undo or redo applies.
func TestAC3_StaleUndoAndRedoKeepOneLevel(t *testing.T) {
	t.Run("undo of an un-nest", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil).GetId()
		s := harness.AddSub(t, c, seed, "S", a, "").GetId()
		x := harness.Add(t, c, seed, "X", nil).GetId()

		harness.Unnest(t, c, client, s)
		harness.Nest(t, c, seed, x, s) // S now has a subtask: it can't go back under A.
		rejected(t, c, "undo", precondition, func() error { return undo(c, client) })

		harness.Unnest(t, c, seed, x)
		harness.Undo(t, c, client)
		wantParent(t, "after the kept undo", harness.All(t, c), s, a)
	})

	t.Run("redo of a nest", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil).GetId()
		b := harness.Add(t, c, seed, "B", nil).GetId()
		x := harness.Add(t, c, seed, "X", nil).GetId()

		harness.Nest(t, c, client, b, a)
		harness.Undo(t, c, client)
		harness.Nest(t, c, seed, x, b) // B now has a subtask: it can't go under A.
		rejected(t, c, "redo", precondition, func() error { return redo(c, client) })

		harness.Unnest(t, c, seed, x)
		harness.Redo(t, c, client)
		wantParent(t, "after the kept redo", harness.All(t, c), b, a)
	})
}

// AC-4: nesting a task under itself or with malformed input is invalid argument; under an
// unknown or deleted parent is failed precondition; nesting (or un-nesting) an unknown or
// deleted task is not found; the AddTask and UnnestTask forms follow the same split. Nothing
// changes and no undo step is recorded. The cases nest B, a plain top-level task, so only the
// rule under test can reject them.
func TestAC4_InvalidNestTargets(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil).GetId()
	b := harness.Add(t, c, seed, "B", nil).GetId()
	s := harness.AddSub(t, c, seed, "S", a, "").GetId()
	d := harness.Add(t, c, seed, "D", nil).GetId()
	harness.Remove(t, c, seed, d)
	unknown := uuid.NewString()
	wantFixture(t, c, map[string][]string{a: {"S"}})

	addReq := func(r *dayplanv1.AddTaskRequest) func() error {
		return func() error {
			r.ClientId, r.Title = client, "new"
			return add(c, r)
		}
	}
	runRejections(t, c, []rejection{
		// NestTask.
		{"nest A under itself", invalid, func() error { return nest(c, client, a, a) }},
		{"nest B under an unknown task", precondition, func() error { return nest(c, client, b, unknown) }},
		{"nest B under a deleted task", precondition, func() error { return nest(c, client, b, d) }},
		{"nest an unknown task", notFound, func() error { return nest(c, client, unknown, b) }},
		{"nest a deleted task", notFound, func() error { return nest(c, client, d, b) }},
		{"nest with a malformed task id", invalid, func() error { return nest(c, client, "not-a-uuid", a) }},
		{"nest with a malformed parent id", invalid, func() error { return nest(c, client, b, "not-a-uuid") }},
		{"nest without a parent id", invalid, func() error { return nest(c, client, b, "") }},
		{"nest without a client id", invalid, func() error { return nest(c, "", b, a) }},

		// UnnestTask.
		{"unnest an unknown task", notFound, func() error { return unnest(c, client, unknown) }},
		{"unnest a deleted task", notFound, func() error { return unnest(c, client, d) }},
		{"unnest a top-level task", precondition, func() error { return unnest(c, client, b) }},
		{"unnest with a malformed task id", invalid, func() error { return unnest(c, client, "not-a-uuid") }},
		{"unnest without a client id", invalid, func() error { return unnest(c, "", s) }},

		// AddTask with a parent.
		{"add with parent equal to task_id", invalid, addReq(&dayplanv1.AddTaskRequest{TaskId: a, ParentTaskId: a})},
		{"add with after equal to parent", invalid, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: a, AfterTaskId: a})},
		{"add with a malformed parent id", invalid, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: "not-a-uuid"})},
		{"add under an unknown parent", precondition, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: unknown})},
		{"add under a deleted parent", precondition, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: d})},
		{"add with a day other than the parent's", precondition, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: a, Day: harness.DayOffset(1)})},
		{"add after a top-level task under a parent", precondition, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: a, AfterTaskId: b})},
		{"add after another parent's subtask", precondition, addReq(&dayplanv1.AddTaskRequest{ParentTaskId: b, AfterTaskId: s})},
		{"add top-level after a subtask", precondition, addReq(&dayplanv1.AddTaskRequest{AfterTaskId: s})},
	})
}

// AC-5: placing an open task under a done parent (by NestTask, AddTask or MoveTask) is rejected
// with failed precondition and changes nothing.
func TestAC5_NoNestingUnderADoneParent(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil).GetId()
	b := harness.Add(t, c, seed, "B", nil).GetId()
	harness.Complete(t, c, seed, a)

	runRejections(t, c, []rejection{
		{"nest B under done A", precondition, func() error { return nest(c, client, b, a) }},
		{"add a task under done A", precondition, func() error {
			return add(c, &dayplanv1.AddTaskRequest{ClientId: client, Title: "new", ParentTaskId: a})
		}},
		{"move B under done A", precondition, func() error {
			_, err := moveReq{client: client, id: b, parent: under(a)}.call(c)
			return err
		}},
	})
}

// AC-5: an undo or redo that would put an open task under a parent another client completed
// since is rejected with failed precondition, changes nothing and keeps its step.
func TestAC5_StaleUndoAndRedoUnderADoneParent(t *testing.T) {
	t.Run("undo of an un-nest", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil).GetId()
		s := harness.AddSub(t, c, seed, "S", a, "").GetId()

		harness.Unnest(t, c, client, s)
		harness.Complete(t, c, seed, a)
		rejected(t, c, "undo", precondition, func() error { return undo(c, client) })

		harness.Uncomplete(t, c, seed, a)
		harness.Undo(t, c, client)
		wantParent(t, "after the kept undo", harness.All(t, c), s, a)
	})

	t.Run("redo of a nest", func(t *testing.T) {
		c := harness.NewClient(t)
		a := harness.Add(t, c, seed, "A", nil).GetId()
		b := harness.Add(t, c, seed, "B", nil).GetId()

		harness.Nest(t, c, client, b, a)
		harness.Undo(t, c, client)
		harness.Complete(t, c, seed, a)
		rejected(t, c, "redo", precondition, func() error { return redo(c, client) })

		harness.Uncomplete(t, c, seed, a)
		harness.Redo(t, c, client)
		wantParent(t, "after the kept redo", harness.All(t, c), b, a)
	})
}

// AC-13: moving a parent that has subtasks under another task is rejected with failed
// precondition and changes nothing; so are the other MoveTask parent errors (a parent equal to
// the task or to a neighbour, or malformed, is invalid argument; an unknown or deleted parent, a
// day other than the parent's, a neighbour that isn't a sibling under the target parent, and a
// subtask moved to another day on its own are failed precondition).
func TestAC13_MovingAParentIntoASubtaskPositionIsRejected(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil).GetId()
	s1 := harness.AddSub(t, c, seed, "S1", a, "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", a, "").GetId()
	b := harness.Add(t, c, seed, "B", nil).GetId()
	x := harness.Add(t, c, seed, "X", nil).GetId()
	d := harness.Add(t, c, seed, "D", nil).GetId()
	harness.Remove(t, c, seed, d)
	unknown := uuid.NewString()
	wantFixture(t, c, map[string][]string{a: {"S1", "S2"}})

	mv := func(m moveReq) func() error {
		return func() error {
			m.client = client
			_, err := m.call(c)
			return err
		}
	}
	runRejections(t, c, []rejection{
		{"parent A (has subtasks) under B", precondition, mv(moveReq{id: a, parent: under(b)})},

		{"parent equal to the task", invalid, mv(moveReq{id: x, parent: under(x)})},
		{"after equal to the parent", invalid, mv(moveReq{id: x, parent: under(a), after: a})},
		{"before equal to the parent", invalid, mv(moveReq{id: x, parent: under(a), before: a})},
		{"malformed parent", invalid, mv(moveReq{id: x, parent: under("not-a-uuid")})},
		{"unknown parent", precondition, mv(moveReq{id: x, parent: under(unknown)})},
		{"deleted parent", precondition, mv(moveReq{id: x, parent: under(d)})},
		{"day other than the parent's", precondition, mv(moveReq{id: x, parent: under(a), after: s2, day: harness.DayOffset(1)})},
		{"neighbour not a sibling under the target parent", precondition, mv(moveReq{id: x, parent: under(a), after: b})},
		{"subtask reorder (parent unset) with top-level neighbours", precondition, mv(moveReq{id: s1, after: b, before: x})},
		{"subtask to another day on its own", precondition, mv(moveReq{id: s1, day: harness.DayOffset(1)})},
	})
}

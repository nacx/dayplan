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

package syncstore_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-2: creating a task records exactly one write per task group, each with the task's ID, the
// value the API reports (alive with the creation time), the replica ID, schema version 1 and a
// stamp of its own.
func TestAC2_CreatingATaskRecordsAllItsGroups(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	drain(t, st)

	task := harness.Add(t, c, client, "Write the report", harness.Today)

	ws := pending(t, st)
	wantKeys(t, "after AddTask", ws, taskKeys(task.GetId())...)
	wantTaskGroups(t, "after AddTask", ws, harness.All(t, c).Task(t, task.GetId()), true)
	if task.GetCreatedAt() == nil {
		t.Errorf("AddTask: the task has no created_at")
	}
	wantReplica(t, "after AddTask", ws, "")
	for _, w := range ws {
		if w.Version != 1 {
			t.Errorf("after AddTask: %s has schema version %d, want 1", keyOf(w), w.Version)
		}
	}
	wantDistinctStamps(t, "after AddTask", ws)
}

// AC-3: editing only the title records exactly one write, the title group with the new title,
// stamped after every earlier write.
func TestAC3_AnEditRecordsOnlyTheChangedGroup(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Draft", nil)
	earlier := drain(t, st)

	harness.SetTitle(t, c, client, task.GetId(), "Final draft")

	ws := pending(t, st)
	wantKeys(t, "after the title edit", ws, taskKeys(task.GetId(), domain.GroupTitle)...)
	w := mustWrite(t, "after the title edit", ws, domain.EntityTask, task.GetId(), domain.GroupTitle)
	wantValue(t, "after the title edit", w, map[string]any{"title": "Final draft"})
	wantNewer(t, "after the title edit", w, earlier)
}

// AC-4: saving a task with values identical to its current ones records nothing.
func TestAC4_ANoOpWriteRecordsNothing(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Pay rent", nil)
	harness.SetPriority(t, c, seed, task.GetId(), dayplanv1.Priority_PRIORITY_HIGH)
	harness.SetNotes(t, c, seed, task.GetId(), "Before the 5th")
	// Guard: the fixture's real changes were recorded, so an empty outbox below means "nothing
	// recorded for the no-op", not "nothing recorded at all".
	if got := matching(drain(t, st), domain.EntityTask, task.GetId(), domain.GroupPriority); len(got) != 1 {
		t.Fatalf("fixture: setting the priority recorded %d priority writes, want 1", len(got))
	}

	harness.SetPriority(t, c, client, task.GetId(), dayplanv1.Priority_PRIORITY_HIGH)
	harness.SetTitle(t, c, client, task.GetId(), "Pay rent")
	harness.SetNotes(t, c, client, task.GetId(), "Before the 5th")

	if ws := pending(t, st); len(ws) != 0 {
		t.Errorf("after saving identical values: outbox holds %s, want nothing", describe(ws))
	}
}

// AC-5: undoing a title edit records one title write with the old title; redoing it leaves the
// pending title write holding the new title.
func TestAC5_UndoAndRedoRecordOnlyWhatTheyChange(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Old title", nil)
	harness.SetTitle(t, c, client, task.GetId(), "New title")
	drain(t, st)

	harness.Undo(t, c, client)
	ws := pending(t, st)
	wantKeys(t, "after undo", ws, taskKeys(task.GetId(), domain.GroupTitle)...)
	wantValue(t, "after undo", mustWrite(t, "after undo", ws, domain.EntityTask, task.GetId(), domain.GroupTitle), map[string]any{"title": "Old title"})

	harness.Redo(t, c, client)
	ws = pending(t, st)
	wantKeys(t, "after redo", ws, taskKeys(task.GetId(), domain.GroupTitle)...)
	wantValue(t, "after redo", mustWrite(t, "after redo", ws, domain.EntityTask, task.GetId(), domain.GroupTitle), map[string]any{"title": "New title"})
}

// AC-6: deleting a parent records alive = false for it and each subtask; undoing the delete
// turns those pending alive writes into alive = true.
func TestAC6_CascadesRecordEveryChangedEntity(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	parent := harness.Add(t, c, seed, "Move house", nil)
	sub1 := harness.AddSub(t, c, seed, "Pack books", parent.GetId(), "")
	sub2 := harness.AddSub(t, c, seed, "Book the van", parent.GetId(), sub1.GetId())
	tasks := harness.All(t, c)
	drain(t, st)
	ids := []string{parent.GetId(), sub1.GetId(), sub2.GetId()}

	// wantAlive checks that the pending alive writes are exactly one per task, with alive and
	// the task's creation time.
	wantAlive := func(what string, alive bool) {
		t.Helper()
		ws := pending(t, st)
		if got := matching(ws, domain.EntityTask, "", domain.GroupAlive); len(got) != len(ids) {
			t.Errorf("%s: %d pending alive writes, want %d (outbox %s)", what, len(got), len(ids), describe(ws))
		}
		for _, id := range ids {
			w := mustWrite(t, what, ws, domain.EntityTask, id, domain.GroupAlive)
			wantValue(t, what, w, map[string]any{"alive": alive, "created_at": ms(tasks.Task(t, id).GetCreatedAt())})
		}
	}

	harness.Remove(t, c, client, parent.GetId())
	wantAlive("after deleting the parent", false)

	harness.Undo(t, c, client)
	wantAlive("after undoing the delete", true)
}

// AC-7: reordering a task within its day, and moving one to another day, records a position
// write for each task whose day, parent, rank or postpone count changed, with its new position,
// and nothing else.
func TestAC7_MovingATaskRecordsThePositionGroup(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	a := harness.Add(t, c, seed, "First", nil)
	b := harness.Add(t, c, seed, "Second", nil)

	// check moves with move and checks the outbox against the positions the API reports.
	check := func(what string, move func()) {
		t.Helper()
		before := harness.All(t, c)
		drain(t, st)
		move()
		after := harness.All(t, c)
		var want []key
		for _, id := range []string{a.GetId(), b.GetId()} {
			old := taskValues(before.Task(t, id), true)[domain.GroupPosition]
			now := taskValues(after.Task(t, id), true)[domain.GroupPosition]
			if !equalValues(old, now) {
				want = append(want, taskKeys(id, domain.GroupPosition)...)
			}
		}
		if len(want) == 0 {
			t.Fatalf("%s: fixture: the API reports no position change", what)
		}
		ws := pending(t, st)
		wantKeys(t, what, ws, want...)
		for _, k := range want {
			w := mustWrite(t, what, ws, domain.EntityTask, k.id, domain.GroupPosition)
			wantValue(t, what, w, taskValues(after.Task(t, k.id), true)[domain.GroupPosition])
		}
	}

	check("reordered within the day", func() { harness.Move(t, c, client, b.GetId(), nil, "", a.GetId()) })
	check("moved to another day", func() { harness.Move(t, c, client, a.GetId(), harness.DayOffset(1), "", "") })
}

// AC-8: completing an open task records a status write with the done phase and the completion
// time, and no other group of that task.
func TestAC8_StatusChangesRecordTheStatusGroup(t *testing.T) {
	st, clock := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "File taxes", nil)
	drain(t, st)
	clock.Set(at(0, 9, 30))

	done := harness.Complete(t, c, client, task.GetId())
	got := harness.All(t, c).Task(t, task.GetId())
	harness.WantPhase(t, "after CompleteTask", got, dayplanv1.Phase_PHASE_DONE)
	if done.GetTask().GetCompletedAt() == nil || ms(got.GetCompletedAt()) != float64(at(0, 9, 30).UnixMilli()) {
		t.Errorf("after CompleteTask: completed_at = %v, want %s", got.GetCompletedAt(), at(0, 9, 30).Format(time.RFC3339))
	}

	ws := matching(pending(t, st), domain.EntityTask, task.GetId(), "")
	wantKeys(t, "after CompleteTask (the task's groups)", ws, taskKeys(task.GetId(), domain.GroupStatus)...)
	w := mustWrite(t, "after CompleteTask", ws, domain.EntityTask, task.GetId(), domain.GroupStatus)
	wantValue(t, "after CompleteTask", w, taskValues(got, true)[domain.GroupStatus])
	wantField(t, "after CompleteTask", w, "phase", float64(domain.PhaseDone))
	wantField(t, "after CompleteTask", w, "completed_at", float64(at(0, 9, 30).UnixMilli()))
}

// AC-18: a rejected write (a link that would close a cycle, a title over the limit, an unknown
// task) records nothing and leaves the tasks unchanged. A failing store transaction is a store
// unit test (internal/store/sqlite).
func TestAC18_FailedWritesLeaveNoTrace(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	a := harness.Add(t, c, seed, "Design", nil)
	b := harness.Add(t, c, seed, "Build", nil)
	cc := harness.Add(t, c, seed, "Release", nil)
	harness.Link(t, c, seed, b.GetId(), a.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)  // A blocks B
	harness.Link(t, c, seed, cc.GetId(), b.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // B blocks C
	// Guard: the fixture's links were recorded, so an empty outbox below means "nothing recorded
	// for the rejection", not "nothing recorded at all".
	if got := matching(drain(t, st), domain.EntityLink, "", domain.GroupLink); len(got) != 2 {
		t.Fatalf("fixture: linking recorded %d link writes, want 2", len(got))
	}

	setTitle := func(id, title string) error {
		_, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
			ClientId:   client,
			Task:       &dayplanv1.Task{Id: id, Title: title},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
		}))
		return err
	}
	cases := []struct {
		name string
		want connect.Code
		call func() error
	}{
		{"a link closing a cycle", connect.CodeFailedPrecondition, func() error {
			_, err := harness.LinkErr(c, client, a.GetId(), cc.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // C blocks A
			return err
		}},
		{"a title over the limit", connect.CodeInvalidArgument, func() error {
			return setTitle(a.GetId(), strings.Repeat("x", domain.MaxTitleLen+1))
		}},
		{"an unknown task", connect.CodeNotFound, func() error { return setTitle(unknownID, "Ghost") }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			before := harness.All(t, c)
			harness.WantCode(t, tt.name, tt.call(), tt.want)
			if ws := pending(t, st); len(ws) != 0 {
				t.Errorf("%s: outbox holds %s, want nothing", tt.name, describe(ws))
			}
			if after := harness.All(t, c); !after.Equal(before) {
				t.Errorf("%s: the rejected call changed the tasks:\nbefore %v\nafter  %v", tt.name, before.Tasks, after.Tasks)
			}
		})
	}
}

// unknownID is a well-formed task ID no task has.
const unknownID = "00000000-0000-4000-8000-000000000000"

// equalValues reports whether two decoded group values are equal.
func equalValues(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

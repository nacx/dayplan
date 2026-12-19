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

package deviceundo_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (NewReplica, Registers, Add, AddSub, SetTitle, Nest,
// Link, SetReminder, SetRecurrence, Undo, Redo, Watch, SnapshotRange, …) are in the harness.

// Client IDs used by the tests. Fixtures and markers are made by seed, so the clients under test
// start with no undo history and hold only the steps each test gives them.
const (
	client  = "client-a"
	client2 = "client-b"
	seed    = "seed"
)

// remote is the replica hand-built writes come from: a canonical UUID no harness replica has.
const remote = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

// today is harness.Today as a domain day.
var today = domain.DayOf(harness.Now)

// newReplica returns a replica on a settable clock at harness.Now.
func newReplica(t *testing.T) *harness.Replica {
	t.Helper()
	return harness.NewReplica(t, harness.Now)
}

// stampAt returns a stamp of the remote replica at harness.Now plus d. A positive d wins over
// every local write the tests make (they are stamped at harness.Now); a negative one loses.
func stampAt(d time.Duration) domain.Stamp {
	return domain.Stamp{Wall: harness.Now.Add(d).UnixMilli(), Replica: remote}
}

// taskWrite returns the remote write of group g of task id, encoded from task by the frozen
// schema-1 encoder (only the fields of g matter), stamped s.
func taskWrite(id string, g domain.Group, task domain.Task, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntityTask, ID: id, Group: g,
		Value: domain.TaskGroupsV1(task, true)[g], Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// titleWrite is a remote title write of task id.
func titleWrite(id, title string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupTitle, domain.Task{Title: title}, s)
}

// notesWrite is a remote notes write of task id.
func notesWrite(id, notes string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupNotes, domain.Task{Notes: notes}, s)
}

// doneWrite is a remote status write marking task id done at harness.Now.
func doneWrite(id string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupStatus, domain.Task{Phase: domain.PhaseDone, CompletedAt: harness.Now}, s)
}

// positionWrite is a remote position write of task id.
func positionWrite(id string, day domain.Day, parent, rank string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupPosition, domain.Task{Day: day, ParentID: domain.ID(parent), Rank: rank}, s)
}

// linkWrite is a remote link write of l's pair.
func linkWrite(l domain.Link, present bool, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntityLink, ID: domain.PairID(domain.PairOf(l.Prereq, l.Dependent)), Group: domain.GroupLink,
		Value: domain.LinkGroupsV1(l, present)[domain.GroupLink], Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// seriesPresentWrite is a remote present write of series id.
func seriesPresentWrite(id string, present bool, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntitySeries, ID: id, Group: domain.GroupPresent,
		Value: domain.SeriesGroupsV1(domain.Series{}, present)[domain.GroupPresent], Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// reminderWrite is a remote reminder write of task id.
func reminderWrite(id string, at time.Time, present bool, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntityReminder, ID: id, Group: domain.GroupReminder,
		Value:   domain.ReminderGroupsV1(domain.Reminder{Task: domain.ID(id), At: at}, present)[domain.GroupReminder],
		Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// apply merges ws into r as one batch from the remote replica, failing the test on an error.
func apply(t *testing.T, r *harness.Replica, ws ...core.GroupWrite) core.RemoteResult {
	t.Helper()
	res, err := r.Planner().ApplyRemote(context.Background(), core.RemoteBatch{Source: remote, Writes: ws})
	if err != nil {
		t.Fatalf("ApplyRemote(%d writes): %v", len(ws), err)
	}
	return res
}

// wantChanged fails the test unless res lists ref among the entities the batch changed (a
// fixture check: the remote write under test really won).
func wantChanged(t *testing.T, what string, res core.RemoteResult, ref core.EntityRef) {
	t.Helper()
	for _, c := range res.Changed {
		if c == ref {
			return
		}
	}
	t.Fatalf("%s: the batch didn't change %v (changed %v)", what, ref, res.Changed)
}

// taskRef is the EntityRef of task id.
func taskRef(id string) core.EntityRef { return core.EntityRef{Entity: domain.EntityTask, ID: id} }

// register returns the stored register (entity, id, group) of r, stopping the test when it has none.
func register(t *testing.T, what string, r *harness.Replica, entity domain.Entity, id string, g domain.Group) core.GroupWrite {
	t.Helper()
	for _, w := range harness.Registers(t, r.Stack) {
		if w.Entity == entity && w.ID == id && w.Group == g {
			return w
		}
	}
	t.Fatalf("%s: no stored register %s %s %s", what, entity, id, g)
	return core.GroupWrite{}
}

// view reads every task the tests create (60 days either side of today), with updated_at cleared.
func view(t *testing.T, c dayplanv1connect.PlannerServiceClient) []*dayplanv1.Task {
	t.Helper()
	tasks := harness.SnapshotRange(t, c, harness.DayOffset(-60), harness.DayOffset(60), 0).Tasks
	out := make([]*dayplanv1.Task, len(tasks))
	for i, task := range tasks {
		cp := proto.Clone(task).(*dayplanv1.Task)
		cp.UpdatedAt = nil
		out[i] = cp
	}
	return out
}

// mustFind returns the task with the given id in tasks, stopping the test when it isn't there.
func mustFind(t *testing.T, what string, tasks []*dayplanv1.Task, id string) *dayplanv1.Task {
	t.Helper()
	for _, task := range tasks {
		if task.GetId() == id {
			return task
		}
	}
	t.Fatalf("%s: task %s isn't visible (tasks %v)", what, id, harness.TaskIDs(tasks))
	return nil
}

// task returns the current state of task id on the replica behind c.
func task(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, id string) *dayplanv1.Task {
	t.Helper()
	return mustFind(t, what, view(t, c), id)
}

// wantTitle fails the test unless task id is titled want.
func wantTitle(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, id, want string) {
	t.Helper()
	if got := task(t, what, c, id).GetTitle(); got != want {
		t.Errorf("%s: task %s is titled %q, want %q", what, id, got, want)
	}
}

// wantNotes fails the test unless task id has notes want.
func wantNotes(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, id, want string) {
	t.Helper()
	if got := task(t, what, c, id).GetNotes(); got != want {
		t.Errorf("%s: task %s has notes %q, want %q", what, id, got, want)
	}
}

// wantSameView fails the test unless got and want hold the same tasks (every field but
// updated_at) in the same order.
func wantSameView(t *testing.T, what string, got, want []*dayplanv1.Task) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: %d tasks %v, want %d %v", what, len(got), harness.TaskIDs(got), len(want), harness.TaskIDs(want))
		return
	}
	for i := range got {
		if !proto.Equal(got[i], want[i]) {
			t.Errorf("%s: task #%d differs:\ngot  %v\nwant %v", what, i, got[i], want[i])
		}
	}
}

// revision returns the replica's current revision.
func revision(t *testing.T, c dayplanv1connect.PlannerServiceClient) uint64 {
	t.Helper()
	return harness.TodayList(t, c).Revision
}

// markers numbers marker titles, so each marker edit is a change.
var markers atomic.Int64

// newMarker adds the marker task wantNoEvent renames (by seed, so no client under test holds it).
func newMarker(t *testing.T, c dayplanv1connect.PlannerServiceClient) string {
	t.Helper()
	return harness.Add(t, c, seed, "Marker", nil).GetId()
}

// wantNoEvent fails the test if w receives any event before the one of a marker edit: it renames
// marker (a task of the replica behind c) and expects the next event to be that rename's.
func wantNoEvent(t *testing.T, what string, w *harness.Watcher, c dayplanv1connect.PlannerServiceClient, marker string) {
	t.Helper()
	res := harness.SetTitle(t, c, seed, marker, fmt.Sprintf("Marker %d", markers.Add(1)))
	if ev := w.Next(t); ev.GetRevision() != res.GetRevision() {
		t.Errorf("%s: an event was published (revision %d, origin %q, upserted %v, removed %v); want none before the marker's (revision %d)",
			what, ev.GetRevision(), ev.GetOriginClientId(), harness.TaskIDs(ev.GetUpserted()), ev.GetRemovedIds(), res.GetRevision())
	}
}

// noopResponse is what Undo and Redo responses have in common.
type noopResponse interface {
	GetUpserted() []*dayplanv1.Task
	GetRemovedIds() []string
	GetRevision() uint64
}

// wantNoop runs do (an Undo or Redo of a client on the replica behind c) and fails the test
// unless it changed nothing: the response lists no task and carries the revision from before, the
// tasks are unchanged and no event is published.
func wantNoop(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, marker string, do func() noopResponse) {
	t.Helper()
	before, rev := view(t, c), revision(t, c)
	w := harness.Watch(t, c)
	res := do()
	if len(res.GetUpserted()) != 0 || len(res.GetRemovedIds()) != 0 || res.GetRevision() != rev {
		t.Errorf("%s: changed something (upserted %v, removed %v, revision %d), want nothing at revision %d",
			what, harness.TaskIDs(res.GetUpserted()), res.GetRemovedIds(), res.GetRevision(), rev)
	}
	wantSameView(t, what+": tasks", view(t, c), before)
	wantNoEvent(t, what, w, c, marker)
}

// wantUndoNoop fails the test unless cl's Undo changes nothing (see wantNoop).
func wantUndoNoop(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, cl, marker string) {
	t.Helper()
	wantNoop(t, what, c, marker, func() noopResponse { return harness.Undo(t, c, cl) })
}

// wantRedoNoop fails the test unless cl's Redo changes nothing (see wantNoop).
func wantRedoNoop(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, cl, marker string) {
	t.Helper()
	wantNoop(t, what, c, marker, func() noopResponse { return harness.Redo(t, c, cl) })
}

// setNotesIn updates the notes of task id for cl within edit session session, so consecutive
// calls coalesce into one undo step.
func setNotesIn(t *testing.T, c dayplanv1connect.PlannerServiceClient, cl, id, notes, session string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:    cl,
		Task:        &dayplanv1.Task{Id: id, Notes: notes},
		UpdateMask:  &fieldmaskpb.FieldMask{Paths: []string{"notes"}},
		EditSession: session,
	}))
	if err != nil {
		t.Fatalf("UpdateTask(notes %q, session %q): %v", notes, session, err)
	}
	return res.Msg
}

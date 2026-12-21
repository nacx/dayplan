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

package androidediting_test

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (NewReplica, Add, AddSub, Complete, Remove, Undo,
// UndoAt, UndoAtErr, Watch, SnapshotRange, WantCode, …) are in the harness.

// Client IDs used by the tests. phone plays the Android Today screen (its own undo history);
// fixtures and markers are made by seed, so phone holds only the steps each test gives it.
const (
	phone = "android-today"
	seed  = "seed"
)

// remote is the replica hand-built writes come from: a canonical UUID no harness replica has.
const remote = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

// newReplica returns a replica on a settable clock at harness.Now.
func newReplica(t *testing.T) *harness.Replica {
	t.Helper()
	return harness.NewReplica(t, harness.Now)
}

// stampAt returns a stamp of the remote replica at harness.Now plus d: a positive d wins over
// every local write the tests make (they are stamped at harness.Now).
func stampAt(d time.Duration) domain.Stamp {
	return domain.Stamp{Wall: harness.Now.Add(d).UnixMilli(), Replica: remote}
}

// titleWrite is a remote title write of task id, stamped s (a synced change from another device).
func titleWrite(id, title string, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntityTask, ID: id, Group: domain.GroupTitle,
		Value: domain.TaskGroupsV1(domain.Task{Title: title}, true)[domain.GroupTitle], Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// applyRemote merges ws into r as one batch from the remote replica (what sync does with a pulled
// change) and fails the test unless the batch changed task id (the write really won).
func applyRemote(t *testing.T, r *harness.Replica, id string, ws ...core.GroupWrite) {
	t.Helper()
	res, err := r.Planner().ApplyRemote(t.Context(), core.RemoteBatch{Source: remote, Writes: ws})
	if err != nil {
		t.Fatalf("fixture: ApplyRemote(%d writes): %v", len(ws), err)
	}
	want := core.EntityRef{Entity: domain.EntityTask, ID: id}
	for _, c := range res.Changed {
		if c == want {
			return
		}
	}
	t.Fatalf("fixture: the remote batch didn't change task %s (changed %v)", id, res.Changed)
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

// find returns the task with the given id in tasks, or nil.
func find(tasks []*dayplanv1.Task, id string) *dayplanv1.Task {
	for _, task := range tasks {
		if task.GetId() == id {
			return task
		}
	}
	return nil
}

// wantGone fails the test if any of ids is visible.
func wantGone(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, ids ...string) {
	t.Helper()
	tasks := view(t, c)
	for _, id := range ids {
		if find(tasks, id) != nil {
			t.Errorf("%s: task %s is visible, want it deleted (tasks %v)", what, id, harness.TaskIDs(tasks))
		}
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

// newMarker adds the marker task wantNoEvent renames (by seed, so phone never holds it).
func newMarker(t *testing.T, c dayplanv1connect.PlannerServiceClient) string {
	t.Helper()
	return harness.Add(t, c, seed, "Marker", nil).GetId()
}

// wantNoEvent fails the test if w receives any event before the one of a marker edit: it renames
// marker and expects the next event to be that rename's.
func wantNoEvent(t *testing.T, what string, w *harness.Watcher, c dayplanv1connect.PlannerServiceClient, marker string) {
	t.Helper()
	res := harness.SetTitle(t, c, seed, marker, fmt.Sprintf("Marker %d", markers.Add(1)))
	if ev := w.Next(t); ev.GetRevision() != res.GetRevision() {
		t.Errorf("%s: an event was published (revision %d, origin %q, upserted %v, removed %v); want none before the marker's (revision %d)",
			what, ev.GetRevision(), ev.GetOriginClientId(), harness.TaskIDs(ev.GetUpserted()), ev.GetRemovedIds(), res.GetRevision())
	}
}

// wantRejectedNoop calls phone's guarded undo of the step at rev and fails the test unless it
// fails with FAILED_PRECONDITION and changes nothing: the same tasks, the same revision, and no
// event published.
func wantRejectedNoop(t *testing.T, what string, c dayplanv1connect.PlannerServiceClient, marker string, rev uint64) {
	t.Helper()
	before, revBefore := view(t, c), revision(t, c)
	w := harness.Watch(t, c)
	res, err := harness.UndoAtErr(c, phone, rev)
	if err == nil {
		t.Errorf("%s: undo of the step at revision %d succeeded (upserted %v, removed %v, revision %d), want FAILED_PRECONDITION",
			what, rev, harness.TaskIDs(res.GetUpserted()), res.GetRemovedIds(), res.GetRevision())
	} else {
		harness.WantCode(t, what, err, connect.CodeFailedPrecondition)
	}
	wantSameView(t, what+": tasks", view(t, c), before)
	if got := revision(t, c); got != revBefore {
		t.Errorf("%s: the revision moved from %d to %d, want it unchanged", what, revBefore, got)
	}
	wantNoEvent(t, what, w, c, marker)
}

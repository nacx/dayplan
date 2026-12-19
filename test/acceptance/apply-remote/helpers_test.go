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

package applyremote_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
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

// Feature-specific helpers; the shared ones (NewReplica, Exchange, Registers, Outbox, AckAll,
// GroupValue, Add, AddSub, SetTitle, Link, Watch, SnapshotRange, …) are in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the command under test.
const (
	client = "client-a"
	seed   = "seed"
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

// stampAt returns a stamp of the remote replica at harness.Now plus d.
func stampAt(d time.Duration) domain.Stamp {
	return domain.Stamp{Wall: harness.Now.Add(d).UnixMilli(), Replica: remote}
}

// taskWrite returns the remote write of group g of task id, encoded from task by the frozen
// schema-1 encoder (only the fields of g matter), stamped s.
func taskWrite(id string, g domain.Group, task domain.Task, alive bool, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{
		Entity: domain.EntityTask, ID: id, Group: g,
		Value: domain.TaskGroupsV1(task, alive)[g], Version: domain.GroupSchemaV1, Stamp: s,
	}
}

// titleWrite is a remote title write of task id.
func titleWrite(id, title string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupTitle, domain.Task{Title: title}, true, s)
}

// aliveWrite is a remote alive write of task id, created at created.
func aliveWrite(id string, alive bool, created time.Time, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupAlive, domain.Task{CreatedAt: created}, alive, s)
}

// positionWrite is a remote position write of task id.
func positionWrite(id string, day domain.Day, parent, rank string, s domain.Stamp) core.GroupWrite {
	return taskWrite(id, domain.GroupPosition, domain.Task{Day: day, ParentID: domain.ID(parent), Rank: rank}, true, s)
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

// rawWrite is a remote write with any entity, group, value and version (unknown or malformed data).
func rawWrite(e domain.Entity, id string, g domain.Group, value string, version int, s domain.Stamp) core.GroupWrite {
	return core.GroupWrite{Entity: e, ID: id, Group: g, Value: []byte(value), Version: version, Stamp: s}
}

// applyErr merges ws into r as one batch from source and returns the call's outcome.
func applyErr(r *harness.Replica, source string, ws ...core.GroupWrite) (core.RemoteResult, error) {
	return r.Planner().ApplyRemote(context.Background(), core.RemoteBatch{Source: source, Writes: ws})
}

// apply merges ws into r as one batch from the remote replica, failing the test on an error.
func apply(t *testing.T, r *harness.Replica, ws ...core.GroupWrite) core.RemoteResult {
	t.Helper()
	return applyFrom(t, r, remote, ws...)
}

// applyFrom merges ws into r as one batch from source, failing the test on an error.
func applyFrom(t *testing.T, r *harness.Replica, source string, ws ...core.GroupWrite) core.RemoteResult {
	t.Helper()
	res, err := applyErr(r, source, ws...)
	if err != nil {
		t.Fatalf("ApplyRemote(%d writes from %s): %v", len(ws), source, err)
	}
	return res
}

// share sends from's whole outbox to every replica in to, then acknowledges it, so the replicas
// hold the same tasks and from's outbox shows only what follows.
func share(t *testing.T, from *harness.Replica, to ...*harness.Replica) {
	t.Helper()
	for _, r := range to {
		harness.Exchange(t, from, r)
	}
	harness.AckAll(t, from.Store())
}

// exchangeAll sends each replica's whole outbox to each other replica.
func exchangeAll(t *testing.T, rs ...*harness.Replica) {
	t.Helper()
	for _, from := range rs {
		for _, to := range rs {
			if from != to {
				harness.Exchange(t, from, to)
			}
		}
	}
}

// writesOf returns the writes of ws for entity id (any group when none given).
func writesOf(ws []core.GroupWrite, entity domain.Entity, id string, groups ...domain.Group) []core.GroupWrite {
	var out []core.GroupWrite
	for _, w := range ws {
		if w.Entity != entity || w.ID != id {
			continue
		}
		if len(groups) == 0 || containsGroup(groups, w.Group) {
			out = append(out, w)
		}
	}
	return out
}

func containsGroup(gs []domain.Group, g domain.Group) bool {
	for _, x := range gs {
		if x == g {
			return true
		}
	}
	return false
}

// writeOf returns the one write of ws for (entity, id, group), stopping the test when there is
// none or more than one.
func writeOf(t *testing.T, what string, ws []core.GroupWrite, entity domain.Entity, id string, g domain.Group) core.GroupWrite {
	t.Helper()
	got := writesOf(ws, entity, id, g)
	if len(got) != 1 {
		t.Fatalf("%s: %d writes of %s %s %s, want 1 (writes %s)", what, len(got), entity, id, g, describe(ws))
	}
	return got[0]
}

// register returns the stored register (entity, id, group) of rs, and whether there is one.
func register(rs []core.GroupWrite, entity domain.Entity, id string, g domain.Group) (core.GroupWrite, bool) {
	for _, w := range rs {
		if w.Entity == entity && w.ID == id && w.Group == g {
			return w, true
		}
	}
	return core.GroupWrite{}, false
}

// mustRegister returns the stored register (entity, id, group) of r, stopping the test when it
// has none.
func mustRegister(t *testing.T, what string, r *harness.Replica, entity domain.Entity, id string, g domain.Group) core.GroupWrite {
	t.Helper()
	rs := harness.Registers(t, r.Stack)
	w, ok := register(rs, entity, id, g)
	if !ok {
		t.Fatalf("%s: no stored register %s %s %s (registers %s)", what, entity, id, g, describe(rs))
	}
	return w
}

// wantRegister fails the test unless r stores the register of w's key with exactly w's value,
// version and stamp.
func wantRegister(t *testing.T, what string, r *harness.Replica, w core.GroupWrite) {
	t.Helper()
	got, ok := register(harness.Registers(t, r.Stack), w.Entity, w.ID, w.Group)
	switch {
	case !ok:
		t.Errorf("%s: no stored register %s %s %s, want %s", what, w.Entity, w.ID, w.Group, describeOne(w))
	case string(got.Value) != string(w.Value) || got.Version != w.Version || got.Stamp != w.Stamp:
		t.Errorf("%s: stored register %s, want %s", what, describeOne(got), describeOne(w))
	}
}

// describe renders writes for failure messages.
func describe(ws []core.GroupWrite) string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = describeOne(w)
	}
	return "[" + strings.Join(out, "; ") + "]"
}

func describeOne(w core.GroupWrite) string {
	return fmt.Sprintf("%s %s %s v%d %s @(%d,%d,%s)", w.Entity, w.ID, w.Group, w.Version, w.Value, w.Stamp.Wall, w.Stamp.Counter, w.Stamp.Replica)
}

// wantSameWrites fails the test unless got and want hold the same writes in the same order.
func wantSameWrites(t *testing.T, what string, got, want []core.GroupWrite) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %s\nwant %s", what, describe(got), describe(want))
	}
}

// view reads every task the tests create (60 days either side of today), with updated_at
// cleared: it is replica-local metadata, so comparisons across replicas and restarts ignore it.
func view(t *testing.T, c dayplanv1connect.PlannerServiceClient) []*dayplanv1.Task {
	t.Helper()
	return stripped(harness.SnapshotRange(t, c, harness.DayOffset(-60), harness.DayOffset(60), 0).Tasks)
}

// stripped returns copies of tasks with updated_at cleared.
func stripped(tasks []*dayplanv1.Task) []*dayplanv1.Task {
	out := make([]*dayplanv1.Task, len(tasks))
	for i, task := range tasks {
		c := proto.Clone(task).(*dayplanv1.Task)
		c.UpdatedAt = nil
		out[i] = c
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

// mustFind returns the task with the given id in tasks, stopping the test when it isn't there.
func mustFind(t *testing.T, what string, tasks []*dayplanv1.Task, id string) *dayplanv1.Task {
	t.Helper()
	task := find(tasks, id)
	if task == nil {
		t.Fatalf("%s: task %s isn't visible (tasks %v)", what, id, harness.TaskIDs(tasks))
	}
	return task
}

// wantSameView fails the test unless got and want hold the same tasks (every field) in the
// same order.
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

// wantSameTask fails the test unless got equals want (every field but updated_at).
func wantSameTask(t *testing.T, what string, got, want *dayplanv1.Task) {
	t.Helper()
	g, w := stripped([]*dayplanv1.Task{got})[0], stripped([]*dayplanv1.Task{want})[0]
	if !proto.Equal(g, w) {
		t.Errorf("%s: task differs:\ngot  %v\nwant %v", what, g, w)
	}
}

// with returns a copy of task changed by edit.
func with(task *dayplanv1.Task, edit func(*dayplanv1.Task)) *dayplanv1.Task {
	c := proto.Clone(task).(*dayplanv1.Task)
	edit(c)
	return c
}

// wantParent fails the test unless task id is visible in tasks with the given parent ("" for
// top-level).
func wantParent(t *testing.T, what string, tasks []*dayplanv1.Task, id, parent string) {
	t.Helper()
	task := find(tasks, id)
	switch {
	case task == nil:
		t.Errorf("%s: task %s isn't visible", what, id)
	case task.GetParentId() != parent:
		t.Errorf("%s: %q has parent %q, want %q", what, task.GetTitle(), task.GetParentId(), parent)
	}
}

// revision returns the replica's current revision.
func revision(t *testing.T, c dayplanv1connect.PlannerServiceClient) uint64 {
	t.Helper()
	return harness.TodayList(t, c).Revision
}

// markers numbers marker titles, so each marker edit is a change.
var markers atomic.Int64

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

// nestErr nests id under parent for client and returns the call's error.
func nestErr(c dayplanv1connect.PlannerServiceClient, cl, id, parent string) error {
	_, err := c.NestTask(context.Background(), connect.NewRequest(&dayplanv1.NestTaskRequest{
		ClientId: cl, TaskId: id, ParentTaskId: parent,
	}))
	return err
}

// created returns task's creation time.
func created(task *dayplanv1.Task) time.Time { return task.GetCreatedAt().AsTime() }

// blocksCycle reports whether the Blocks links tasks show close a cycle (prerequisite → dependent).
func blocksCycle(tasks []*dayplanv1.Task) bool {
	next := map[string][]string{}
	for _, task := range tasks {
		for _, l := range task.GetLinks() {
			if l.GetRole() == dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY {
				next[l.GetTaskId()] = append(next[l.GetTaskId()], task.GetId())
			}
		}
	}
	const (
		unseen = iota
		open
		closed
	)
	state := map[string]int{}
	var visit func(string) bool
	visit = func(id string) bool {
		state[id] = open
		for _, n := range next[id] {
			switch state[n] {
			case open:
				return true
			case unseen:
				if visit(n) {
					return true
				}
			}
		}
		state[id] = closed
		return false
	}
	for id := range next {
		if state[id] == unseen && visit(id) {
			return true
		}
	}
	return false
}

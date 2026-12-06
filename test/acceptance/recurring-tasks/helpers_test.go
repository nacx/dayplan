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

package recurringtasks_test

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Complete, Remove, Move, Link,
// SetRecurrence, StopRecurrence, the rule builders, FindSeries, Undo, SnapshotRange, Watch, …) are
// in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the command under test; other is a second client.
const (
	client = "client-a"
	other  = "client-b"
	seed   = "seed"
)

// all reads every task the tests create (a wide range around today), with the series of its
// pages.
func all(t *testing.T, c dayplanv1connect.PlannerServiceClient) harness.Snapshot {
	t.Helper()
	return harness.SnapshotRange(t, c, harness.DayOffset(-60), harness.DayOffset(60), 0)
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

// dayKey renders a date as YYYY-MM-DD ("none" when unset), for comparisons and messages.
func dayKey(d *date.Date) string {
	if d == nil {
		return "none"
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.GetYear(), d.GetMonth(), d.GetDay())
}

// wantDay fails the test unless task is on day.
func wantDay(t *testing.T, what string, task *dayplanv1.Task, day *date.Date) {
	t.Helper()
	if got, want := dayKey(task.GetDay()), dayKey(day); got != want {
		t.Errorf("%s: %q is on %s, want %s", what, task.GetTitle(), got, want)
	}
}

// wantPhase fails the test unless task has the phase want.
func wantPhase(t *testing.T, what string, task *dayplanv1.Task, want dayplanv1.Phase) {
	t.Helper()
	if task.GetPhase() != want {
		t.Errorf("%s: %q phase = %s, want %s", what, task.GetTitle(), task.GetPhase(), want)
	}
}

// repeatTask adds a top-level task titled title on day and makes it repeat by r, both by seed, and
// returns the task as SetRecurrence answered it. It stops the test when the task got no series,
// so a test whose fixture needs a series can't pass for the wrong reason.
func repeatTask(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, day *date.Date, r *dayplanv1.Recurrence) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, c, seed, title, day)
	res := harness.SetRecurrence(t, c, seed, task.GetId(), r)
	if res.GetTask().GetSeriesId() == "" {
		t.Fatalf("fixture: %q has no series_id after SetRecurrence", title)
	}
	return res.GetTask()
}

// wantSeries fails the test unless msg lists the series sid once, with the rule want and the
// given anchor (nil: any anchor).
func wantSeries(t *testing.T, what string, msg interface{ GetSeries() []*dayplanv1.Series }, sid string, want *dayplanv1.Recurrence, anchor *date.Date) {
	t.Helper()
	n := 0
	for _, s := range msg.GetSeries() {
		if s.GetId() == sid {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%s: series %s listed %d times, want once (series %v)", what, sid, n, msg.GetSeries())
		return
	}
	got := harness.FindSeries(msg, sid)
	if !proto.Equal(got.GetRecurrence(), want) {
		t.Errorf("%s: series %s has rule %v, want %v", what, sid, got.GetRecurrence(), want)
	}
	if anchor != nil && dayKey(got.GetAnchor()) != dayKey(anchor) {
		t.Errorf("%s: series %s is anchored on %s, want %s", what, sid, dayKey(got.GetAnchor()), dayKey(anchor))
	}
}

// wantNotRepeating fails the test if msg lists the series of any of the tasks.
func wantNotRepeating(t *testing.T, what string, msg interface{ GetSeries() []*dayplanv1.Series }, tasks ...*dayplanv1.Task) {
	t.Helper()
	for _, task := range tasks {
		if harness.FindSeries(msg, task.GetSeriesId()) != nil {
			t.Errorf("%s: %q still repeats (its series %s is listed)", what, task.GetTitle(), task.GetSeriesId())
		}
	}
}

// occurrences returns the top-level tasks of msg's upserted tasks that are in old's series, other
// than old: the occurrences a command generated from old.
func occurrences(msg interface{ GetUpserted() []*dayplanv1.Task }, old *dayplanv1.Task) []*dayplanv1.Task {
	var out []*dayplanv1.Task
	for _, task := range msg.GetUpserted() {
		if task.GetId() != old.GetId() && task.GetParentId() == "" && old.GetSeriesId() != "" && task.GetSeriesId() == old.GetSeriesId() {
			out = append(out, task)
		}
	}
	return out
}

// next returns the one occurrence generated from old, as msg carries it, stopping the test when
// there is none or more than one.
func next(t *testing.T, what string, msg interface{ GetUpserted() []*dayplanv1.Task }, old *dayplanv1.Task) *dayplanv1.Task {
	t.Helper()
	got := occurrences(msg, old)
	if len(got) != 1 {
		t.Fatalf("%s: %d next occurrences of %q among the upserted tasks %v, want 1", what, len(got), old.GetTitle(), ids(msg.GetUpserted()))
	}
	return got[0]
}

// noNext fails the test if msg carries an occurrence generated from old.
func noNext(t *testing.T, what string, msg interface{ GetUpserted() []*dayplanv1.Task }, old *dayplanv1.Task) {
	t.Helper()
	if got := occurrences(msg, old); len(got) != 0 {
		t.Errorf("%s: generated %v, want no next occurrence of %q", what, ids(got), old.GetTitle())
	}
}

// members returns the ids of the tasks of s in series sid (subtasks excluded), in snapshot order.
func members(s harness.Snapshot, sid string) []string {
	out := []string{}
	for _, task := range s.Tasks {
		if task.GetParentId() == "" && task.GetSeriesId() == sid {
			out = append(out, task.GetId())
		}
	}
	return out
}

// children returns the subtasks of parent in s, in their sibling order.
func children(s harness.Snapshot, parent string) []*dayplanv1.Task {
	var out []*dayplanv1.Task
	for _, task := range s.Tasks {
		if task.GetParentId() == parent {
			out = append(out, task)
		}
	}
	return out
}

// ids returns the ids of tasks, in order.
func ids(tasks []*dayplanv1.Task) []string {
	out := make([]string, 0, len(tasks))
	for _, task := range tasks {
		out = append(out, task.GetId())
	}
	return out
}

// sorted returns a sorted copy of ss.
func sorted(ss []string) []string {
	out := slices.Clone(ss)
	sort.Strings(out)
	return out
}

// wantIDs fails the test unless got and want hold the same ids, in any order.
func wantIDs(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(sorted(got), sorted(want)) {
		t.Errorf("%s: ids %v, want %v", what, sorted(got), sorted(want))
	}
}

// linksOf returns the links of task as a map from the other task's ID to the role.
func linksOf(task *dayplanv1.Task) map[string]dayplanv1.LinkRole {
	out := map[string]dayplanv1.LinkRole{}
	for _, l := range task.GetLinks() {
		out[l.GetTaskId()] = l.GetRole()
	}
	return out
}

// wantLinks fails the test unless task has exactly the links in want (other task ID → role).
func wantLinks(t *testing.T, what string, task *dayplanv1.Task, want map[string]dayplanv1.LinkRole) {
	t.Helper()
	got := linksOf(task)
	if len(got) != len(task.GetLinks()) || len(got) != len(want) {
		t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), task.GetLinks(), want)
		return
	}
	for id, role := range want {
		if got[id] != role {
			t.Errorf("%s: %q has links %v, want %v", what, task.GetTitle(), task.GetLinks(), want)
			return
		}
	}
}

// sameSeries reports whether a and b list the same series (by id, rule and anchor), in any order
// and counting repeats across pages once.
func sameSeries(a, b []*dayplanv1.Series) bool {
	index := func(list []*dayplanv1.Series) map[string]*dayplanv1.Series {
		out := map[string]*dayplanv1.Series{}
		for _, s := range list {
			out[s.GetId()] = s
		}
		return out
	}
	ia, ib := index(a), index(b)
	if len(ia) != len(ib) {
		return false
	}
	for id, s := range ia {
		if !proto.Equal(s, ib[id]) {
			return false
		}
	}
	return true
}

// sameState reports whether two snapshots hold the same tasks in the same order and the same
// series, whatever their revisions.
func sameState(a, b harness.Snapshot) bool {
	return a.SameTasks(b) && sameSeries(a.Series, b.Series)
}

// wantState fails the test unless got holds exactly the tasks (in order, every field) and series
// of want.
func wantState(t *testing.T, what string, got, want harness.Snapshot) {
	t.Helper()
	if !got.SameTasks(want) {
		t.Errorf("%s: tasks differ:\ngot  %v\nwant %v", what, got.Tasks, want.Tasks)
	}
	if !sameSeries(got.Series, want.Series) {
		t.Errorf("%s: series differ:\ngot  %v\nwant %v", what, got.Series, want.Series)
	}
}

// setRecurrence sends SetRecurrence (with an optional client-chosen series id) and returns the
// outcome.
func setRecurrence(c dayplanv1connect.PlannerServiceClient, cl, id string, r *dayplanv1.Recurrence, seriesID string) (*dayplanv1.SetRecurrenceResponse, error) {
	res, err := c.SetRecurrence(context.Background(), connect.NewRequest(&dayplanv1.SetRecurrenceRequest{
		ClientId: cl, TaskId: id, Recurrence: r, SeriesId: seriesID,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// nest sends NestTask and returns the error.
func nest(c dayplanv1connect.PlannerServiceClient, cl, id, parent string) error {
	_, err := c.NestTask(context.Background(), connect.NewRequest(&dayplanv1.NestTaskRequest{ClientId: cl, TaskId: id, ParentTaskId: parent}))
	return err
}

// moveUnder sends MoveTask placing id as the last subtask of parent and returns the error.
func moveUnder(c dayplanv1connect.PlannerServiceClient, cl, id, parent string) error {
	_, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{ClientId: cl, TaskId: id, ParentTaskId: &parent}))
	return err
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

// rejection is one rejected call and the code it must fail with.
type rejection struct {
	name string
	want connect.Code
	call func() error
}

// runRejections checks every rejection (its code, and that the tasks, the series and the revision
// are unchanged) and then that none of them recorded an undo step for client.
func runRejections(t *testing.T, c dayplanv1connect.PlannerServiceClient, cases []rejection) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			before := all(t, c)
			wantCode(t, tt.name, tt.call(), tt.want)
			after := all(t, c)
			if !after.Equal(before) || !sameSeries(after.Series, before.Series) {
				t.Errorf("%s: the rejected call changed the snapshot:\nbefore %v %v\nafter  %v %v", tt.name, before.Tasks, before.Series, after.Tasks, after.Series)
			}
		})
	}
	t.Run("rejected commands record no undo step", func(t *testing.T) {
		before := all(t, c)
		u := harness.Undo(t, c, client)
		if u.GetRevision() != before.Revision || len(u.GetUpserted()) != 0 || len(u.GetRemovedIds()) != 0 || len(u.GetSeries()) != 0 || len(u.GetRemovedSeriesIds()) != 0 {
			t.Errorf("undo after the rejections = %v, want nothing undone at revision %d", u, before.Revision)
		}
	})
}

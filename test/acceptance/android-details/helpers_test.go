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

package androiddetails_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, SetTitle, SetNotes, Link, Unlink,
// SetReminder, SetRecurrence, WatchTask, WatchDayOn, WantCode, …) are in the harness.

// Client IDs used by the tests: fixtures are made by seed, the phone's detail writes by phone, and
// the changes made elsewhere (the Mac, another API client) by other.
const (
	seed  = "seed"
	phone = "android-today"
	other = "other-client"
)

// The days the tests use, around harness.Today (Tuesday 1 December 2026).
var (
	today = harness.Today
	thu   = harness.DayOffset(2)
	fri   = harness.DayOffset(3)
)

// add adds a top-level task for seed on day (nil: today) and returns its ID.
func add(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string, day *date.Date) string {
	t.Helper()
	return harness.Add(t, c, seed, title, day).GetId()
}

// sub adds a subtask of parent for seed, as its last subtask, and returns its ID.
func sub(t *testing.T, c dayplanv1connect.PlannerServiceClient, title, parent string) string {
	t.Helper()
	return harness.AddSub(t, c, seed, title, parent, "").GetId()
}

// first opens a WatchTask stream on id and returns it with its first (current) view.
func first(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) (*harness.TaskWatcher, *dayplanv1.WatchTaskResponse) {
	t.Helper()
	w := harness.WatchTask(t, c, id)
	return w, w.Next(t)
}

// current returns the current view of task id (a fresh stream's first message).
func current(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string) *dayplanv1.WatchTaskResponse {
	t.Helper()
	_, v := first(t, c, id)
	return v
}

// untilTask reads task views from w until one satisfies ok and returns it. The stream is
// latest-value, so intermediate views may be skipped; the watcher's timeout fails the test when
// none ever does.
func untilTask(t *testing.T, w *harness.TaskWatcher, what string, ok func(*dayplanv1.WatchTaskResponse) bool) *dayplanv1.WatchTaskResponse {
	t.Helper()
	for {
		v := w.Next(t)
		if ok(v) {
			return v
		}
		t.Logf("%s: not yet (revision %d, title %q, deleted %v)", what, v.GetRevision(), v.GetTask().GetTitle(), v.GetDeleted())
	}
}

// subTitles returns the titles of a task view's subtasks, in view order.
func subTitles(v *dayplanv1.WatchTaskResponse) []string {
	out := []string{}
	for _, s := range v.GetSubtasks() {
		out = append(out, s.GetTask().GetTitle())
	}
	return out
}

// wantSubs fails the test unless the task view's subtasks are titled want, in order.
func wantSubs(t *testing.T, what string, v *dayplanv1.WatchTaskResponse, want ...string) {
	t.Helper()
	if got := subTitles(v); !slices.Equal(got, want) {
		t.Errorf("%s: subtasks of %q = %v, want %v", what, v.GetTask().GetTitle(), got, want)
	}
}

// related returns the view's related tasks by ID, failing the test when one is listed twice.
func related(t *testing.T, v *dayplanv1.WatchTaskResponse) map[string]*dayplanv1.Task {
	t.Helper()
	out := map[string]*dayplanv1.Task{}
	for _, r := range v.GetRelated() {
		if _, dup := out[r.GetId()]; dup {
			t.Errorf("related task %q (%s) is listed twice", r.GetTitle(), r.GetId())
		}
		out[r.GetId()] = r
	}
	return out
}

// relatedIDs returns the IDs of the view's related tasks, in view order.
func relatedIDs(v *dayplanv1.WatchTaskResponse) []string {
	return harness.TaskIDs(v.GetRelated())
}

// linkIDs returns the IDs at the other end of the task's links, in links order.
func linkIDs(task *dayplanv1.Task) []string {
	out := []string{}
	for _, l := range task.GetLinks() {
		out = append(out, l.GetTaskId())
	}
	return out
}

// dayTask returns the top-level task id of a day view, or nil.
func dayTask(v *dayplanv1.WatchDayResponse, id string) *dayplanv1.DayTask {
	for _, dt := range v.GetTasks() {
		if dt.GetTask().GetId() == id {
			return dt
		}
	}
	return nil
}

// mustDayTask returns the top-level task id of a day view, failing the test when it is absent.
func mustDayTask(t *testing.T, v *dayplanv1.WatchDayResponse, id string) *dayplanv1.DayTask {
	t.Helper()
	dt := dayTask(v, id)
	if dt == nil {
		t.Fatalf("task %s isn't a top-level task of the view of %s", id, harness.DayKey(v.GetDay()))
	}
	return dt
}

// update sends the phone's UpdateTask of the masked fields of task, typed in edit session (""
// for none), and returns the raw outcome.
func update(c dayplanv1connect.PlannerServiceClient, task *dayplanv1.Task, session string, paths ...string) (*dayplanv1.UpdateTaskResponse, error) {
	res, err := c.UpdateTask(context.Background(), connect.NewRequest(&dayplanv1.UpdateTaskRequest{
		ClientId:    phone,
		Task:        task,
		UpdateMask:  &fieldmaskpb.FieldMask{Paths: paths},
		EditSession: session,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// typeNotes saves notes as the phone's notes autosave does (UpdateTask notes in edit session),
// failing the test on an error.
func typeNotes(t *testing.T, c dayplanv1connect.PlannerServiceClient, id, notes, session string) *dayplanv1.UpdateTaskResponse {
	t.Helper()
	res, err := update(c, &dayplanv1.Task{Id: id, Notes: notes}, session, "notes")
	if err != nil {
		t.Fatalf("UpdateTask(notes %q, session %q): %v", notes, session, err)
	}
	return res
}

// search sends the link picker's SearchLinkCandidates for task id with query, on the shown day.
func search(t *testing.T, c dayplanv1connect.PlannerServiceClient, id, query string, day *date.Date) []*dayplanv1.LinkCandidate {
	t.Helper()
	res, err := c.SearchLinkCandidates(context.Background(), connect.NewRequest(&dayplanv1.SearchLinkCandidatesRequest{
		TaskId: id, Query: query, Day: day,
	}))
	if err != nil {
		t.Fatalf("SearchLinkCandidates(%q): %v", query, err)
	}
	return res.Msg.GetCandidates()
}

// candidate returns the candidate for task id, or nil.
func candidate(cs []*dayplanv1.LinkCandidate, id string) *dayplanv1.LinkCandidate {
	for _, x := range cs {
		if x.GetTask().GetId() == id {
			return x
		}
	}
	return nil
}

// candidateIDs returns the candidates' task IDs, in order.
func candidateIDs(cs []*dayplanv1.LinkCandidate) []string {
	out := []string{}
	for _, x := range cs {
		out = append(out, x.GetTask().GetId())
	}
	return out
}

// wantDeletedView fails the test unless the view is the in-band deleted view: deleted, and every field
// but the revision unset.
func wantDeletedView(t *testing.T, what string, v *dayplanv1.WatchTaskResponse) {
	t.Helper()
	if !v.GetDeleted() {
		t.Errorf("%s: deleted = false (task %q), want true", what, v.GetTask().GetTitle())
	}
	if v.GetTask() != nil || len(v.GetSubtasks()) != 0 || len(v.GetRelated()) != 0 || len(v.GetSeries()) != 0 || v.GetBlockedByPrerequisite() {
		t.Errorf("%s: a deleted view carries more than its revision: %v", what, v)
	}
	if v.GetRevision() == 0 {
		t.Errorf("%s: a deleted view has no revision", what)
	}
}

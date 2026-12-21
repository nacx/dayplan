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

package androidgestures_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Complete, Move, WatchDayOn, …) are in
// the harness.

// Client IDs used by the tests: fixtures are made by seed, the phone's commands by phone, and the
// changes made elsewhere (another API client, or a sync merge) by other.
const (
	seed  = "seed"
	phone = "android-phone"
	other = "other-client"
)

// view returns the current view of day (nil: the local today).
func view(t *testing.T, c dayplanv1connect.PlannerServiceClient, day *date.Date) *dayplanv1.WatchDayResponse {
	t.Helper()
	return harness.WatchDayOn(t, c, day).Next(t)
}

// titles returns the titles of the view's top-level tasks, in view order.
func titles(v *dayplanv1.WatchDayResponse) []string {
	out := []string{}
	for _, dt := range v.GetTasks() {
		out = append(out, dt.GetTask().GetTitle())
	}
	return out
}

// rows returns the titles of the view's rows as the phone lists them: each top-level task followed
// by its subtasks.
func rows(v *dayplanv1.WatchDayResponse) []string {
	out := []string{}
	for _, dt := range v.GetTasks() {
		out = append(out, dt.GetTask().GetTitle())
		out = append(out, subTitles(dt)...)
	}
	return out
}

// subTitles returns the titles of a day task's subtasks, in view order.
func subTitles(dt *dayplanv1.DayTask) []string {
	out := []string{}
	for _, s := range dt.GetSubtasks() {
		out = append(out, s.GetTask().GetTitle())
	}
	return out
}

// find returns the view's top-level task titled title, or nil.
func find(v *dayplanv1.WatchDayResponse, title string) *dayplanv1.DayTask {
	for _, dt := range v.GetTasks() {
		if dt.GetTask().GetTitle() == title {
			return dt
		}
	}
	return nil
}

// must returns the view's top-level task titled title, failing the test when it is absent.
func must(t *testing.T, v *dayplanv1.WatchDayResponse, title string) *dayplanv1.DayTask {
	t.Helper()
	dt := find(v, title)
	if dt == nil {
		t.Fatalf("%q isn't a top-level task of the view of %s; the view has %v", title, harness.DayKey(v.GetDay()), rows(v))
	}
	return dt
}

// wantTitles fails the test unless the view's top-level titles are want, in order.
func wantTitles(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := titles(v); !slices.Equal(got, want) {
		t.Errorf("%s: top-level rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
	}
}

// wantRows fails the test unless the view's rows (each top-level task, then its subtasks) are
// want, in order.
func wantRows(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := rows(v); !slices.Equal(got, want) {
		t.Errorf("%s: rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
	}
}

// wantSubs fails the test unless the top-level task parent of the view has the subtasks want, in
// order.
func wantSubs(t *testing.T, what string, v *dayplanv1.WatchDayResponse, parent string, want ...string) {
	t.Helper()
	if got := subTitles(must(t, v, parent)); !slices.Equal(got, want) {
		t.Errorf("%s: subtasks of %q = %v, want %v", what, parent, got, want)
	}
}

// wantViewDay fails the test unless the view is for day.
func wantViewDay(t *testing.T, what string, v *dayplanv1.WatchDayResponse, day *date.Date) {
	t.Helper()
	if !harness.SameDay(v.GetDay(), day) {
		t.Errorf("%s: view day = %s, want %s", what, harness.DayKey(v.GetDay()), harness.DayKey(day))
	}
}

// wantFixture fails the test now unless the view's rows are want: a fixture another slice builds
// (or a precondition of the test) didn't come out as the test assumes.
func wantFixture(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := rows(v); !slices.Equal(got, want) {
		t.Fatalf("fixture %s: rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
	}
}

// until reads views from w until one satisfies ok and returns it. The view is latest-value, so
// intermediate views may be skipped; the watcher's timeout fails the test when none ever does.
func until(t *testing.T, w *harness.DayWatcher, what string, ok func(*dayplanv1.WatchDayResponse) bool) *dayplanv1.WatchDayResponse {
	t.Helper()
	for {
		v := w.Next(t)
		if ok(v) {
			return v
		}
		t.Logf("%s: not yet: rows %v", what, rows(v))
	}
}

// dropReq is a DropTask request of the phone: task id dropped in the view of day between the
// visible rows above and below (empty: a list end), in the subtask list of parent (empty: the top
// level).
type dropReq struct {
	id, above, below, parent string
	day                      *date.Date
}

// call sends the request as the phone and returns the raw outcome.
func (d dropReq) call(c dayplanv1connect.PlannerServiceClient) (*dayplanv1.DropTaskResponse, error) {
	res, err := c.DropTask(context.Background(), connect.NewRequest(&dayplanv1.DropTaskRequest{
		ClientId:     phone,
		TaskId:       d.id,
		Day:          d.day,
		AboveTaskId:  d.above,
		BelowTaskId:  d.below,
		ParentTaskId: d.parent,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// drop sends the request and fails the test on an error.
func drop(t *testing.T, c dayplanv1connect.PlannerServiceClient, d dropReq) *dayplanv1.DropTaskResponse {
	t.Helper()
	res, err := d.call(c)
	if err != nil {
		t.Fatalf("DropTask(%+v): %v", d, err)
	}
	return res
}

// wantRefused sends the request and fails the test unless the core answers code and nothing
// changes: the same tasks in the same order and the same revision as before.
func wantRefused(t *testing.T, c dayplanv1connect.PlannerServiceClient, what string, d dropReq, code connect.Code) {
	t.Helper()
	before := harness.All(t, c)
	_, err := d.call(c)
	harness.WantCode(t, what, err, code)
	after := harness.All(t, c)
	if !after.Equal(before) {
		t.Errorf("%s: the stored tasks changed: %v (revision %d) → %v (revision %d)", what, before.Titles(), before.Revision, after.Titles(), after.Revision)
	}
}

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

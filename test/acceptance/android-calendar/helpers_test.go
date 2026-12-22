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

package androidcalendar_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, Complete, Move, WatchDayOn, WatchDays,
// WatchDayCounts, …) are in the harness.

// Client IDs used by the tests: fixtures are made by seed, the phone's commands by phone, and the
// changes made elsewhere (another API client, or a sync merge) by other.
const (
	seed  = "seed"
	phone = "android-phone"
	other = "other-client"
)

// The days the tests use, around harness.Today (Tuesday 1 December 2026). The current week runs
// from Monday 30 November (mon) to Sunday 6 December; the next one from Monday 7 December (nextMon).
var (
	mon     = harness.DayOffset(-1)
	tue     = harness.Today
	wed     = harness.DayOffset(1)
	thu     = harness.DayOffset(2)
	fri     = harness.DayOffset(3)
	nextMon = harness.DayOffset(6)
	nextTue = harness.DayOffset(7)
	nextWed = harness.DayOffset(8)
	nextThu = harness.DayOffset(9)
	nextFri = harness.DayOffset(10)
)

// plus returns the calendar day n days after d.
func plus(d *date.Date, n int) *date.Date {
	x := time.Date(int(d.GetYear()), time.Month(d.GetMonth()), int(d.GetDay())+n, 12, 0, 0, 0, time.Local)
	return &date.Date{Year: int32(x.Year()), Month: int32(x.Month()), Day: int32(x.Day())} //nolint:gosec // calendar values fit in int32
}

// view returns the current view of day (nil: the local today).
func view(t *testing.T, c dayplanv1connect.PlannerServiceClient, day *date.Date) *dayplanv1.WatchDayResponse {
	t.Helper()
	return harness.WatchDayOn(t, c, day).Next(t)
}

// week returns the current views of the 7 days from from.
func week(t *testing.T, c dayplanv1connect.PlannerServiceClient, from *date.Date) *dayplanv1.WatchDaysResponse {
	t.Helper()
	return harness.WatchDays(t, c, from, 7).Next(t)
}

// section returns the view of day inside the period views v, failing the test when v doesn't
// hold it.
func section(t *testing.T, v *dayplanv1.WatchDaysResponse, day *date.Date) *dayplanv1.WatchDayResponse {
	t.Helper()
	for _, d := range v.GetDays() {
		if harness.SameDay(d.GetDay(), day) {
			return d
		}
	}
	t.Fatalf("the views from %s hold no day %s (%d days)", harness.DayKey(v.GetFrom()), harness.DayKey(day), len(v.GetDays()))
	return nil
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

// wantRows fails the test unless the view's rows (each top-level task, then its subtasks) are
// want, in order.
func wantRows(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := rows(v); !slices.Equal(got, want) {
		t.Errorf("%s: rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
	}
}

// wantTitles fails the test unless the view's top-level titles are want, in order.
func wantTitles(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := titles(v); !slices.Equal(got, want) {
		t.Errorf("%s: top-level rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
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

// wantFixture fails the test now unless the view's rows are want: a precondition of the test
// didn't come out as the test assumes.
func wantFixture(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := rows(v); !slices.Equal(got, want) {
		t.Fatalf("fixture %s: rows of %s = %v, want %v", what, harness.DayKey(v.GetDay()), got, want)
	}
}

// sameView reports whether a and b are the same day view, revisions aside.
func sameView(a, b *dayplanv1.WatchDayResponse) bool {
	a, b = proto.CloneOf(a), proto.CloneOf(b)
	a.Revision, b.Revision = 0, 0
	return proto.Equal(a, b)
}

// unfinished returns a day's unfinished count (open + in progress), the number a month cell and a
// week heading show.
func unfinished(c *dayplanv1.DayCounts) int32 { return c.GetOpen() + c.GetInProgress() }

// untilDays reads period views from w until one satisfies ok and returns it. The stream is
// latest-value, so intermediate views may be skipped; the watcher's timeout fails the test when
// none ever does.
func untilDays(t *testing.T, w *harness.DaysWatcher, what string, ok func(*dayplanv1.WatchDaysResponse) bool) *dayplanv1.WatchDaysResponse {
	t.Helper()
	for {
		v := w.Next(t)
		if ok(v) {
			return v
		}
		t.Logf("%s: not yet (revision %d)", what, v.GetRevision())
	}
}

// untilCounts reads per-day counts from w until one satisfies ok and returns it.
func untilCounts(t *testing.T, w *harness.DayCountsWatcher, what string, ok func(*dayplanv1.WatchDayCountsResponse) bool) *dayplanv1.WatchDayCountsResponse {
	t.Helper()
	for {
		v := w.Next(t)
		if ok(v) {
			return v
		}
		t.Logf("%s: not yet (revision %d)", what, v.GetRevision())
	}
}

// dropReq is a DropTask request of the phone: task id dropped in the view of day between the
// visible rows above and below (empty: a list end), in the subtask list of parent (empty: the top
// level). No row and no parent is a drop at the end of day (a heading, an empty day, a month cell
// or "Move to day…").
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

// wantNoop sends the request and fails the test unless it lands as a no-op: the same revision, no
// upserted task, and the same stored tasks.
func wantNoop(t *testing.T, c dayplanv1connect.PlannerServiceClient, what string, d dropReq) {
	t.Helper()
	before := harness.All(t, c)
	res := drop(t, c, d)
	if res.GetRevision() != before.Revision {
		t.Errorf("%s: revision = %d, want the unchanged %d", what, res.GetRevision(), before.Revision)
	}
	if n := len(res.GetUpserted()); n != 0 {
		t.Errorf("%s: upserted %d tasks, want none", what, n)
	}
	if after := harness.All(t, c); !after.Equal(before) {
		t.Errorf("%s: the stored tasks changed: %v → %v", what, before.Titles(), after.Titles())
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

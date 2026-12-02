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

package calendarviews_test

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Client IDs used by the tests. Fixtures are made by clientB, so clientA starts with no history.
const (
	clientA = "client-a"
	clientB = "client-b"
)

// skip marks a test the calendar-views slice 1 un-skips (plan.md).
func skip(t *testing.T) {
	t.Helper()
	t.Skip("calendar-views: slice 1")
}

// moveTo moves id onto day, right after `after` and right before `before` (empty: first / last
// of the day), as clientA, the way a drop on another day's cell sends it.
func moveTo(t *testing.T, c dayplanv1connect.PlannerServiceClient, id string, day *date.Date, after, before string) *dayplanv1.MoveTaskResponse {
	t.Helper()
	res, err := c.MoveTask(context.Background(), connect.NewRequest(&dayplanv1.MoveTaskRequest{
		ClientId:     clientA,
		TaskId:       id,
		Day:          day,
		AfterTaskId:  after,
		BeforeTaskId: before,
	}))
	if err != nil {
		t.Fatalf("MoveTask(%s to %v after %q before %q): %v", id, day, after, before, err)
	}
	return res.Msg
}

// dayTitles returns the titles of the tasks whose own day is day, in the day's order, read from
// a snapshot of that single day (which also holds carried-over or completed tasks of other days).
func dayTitles(t *testing.T, c dayplanv1connect.PlannerServiceClient, day *date.Date) []string {
	t.Helper()
	var out []string
	for _, task := range harness.SnapshotRange(t, c, day, day, 0).Tasks {
		if sameDay(task.GetDay(), day) {
			out = append(out, task.GetTitle())
		}
	}
	return out
}

// wantDay fails the test unless day's own tasks read want, in order.
func wantDay(t *testing.T, c dayplanv1connect.PlannerServiceClient, day *date.Date, want ...string) {
	t.Helper()
	if got := dayTitles(t, c, day); !slices.Equal(got, want) {
		t.Errorf("tasks of %v = %v, want %v", day, got, want)
	}
}

// sameDay reports whether two dates are the same calendar day.
func sameDay(a, b *date.Date) bool {
	return a.GetYear() == b.GetYear() && a.GetMonth() == b.GetMonth() && a.GetDay() == b.GetDay()
}

// AC-18: a task moved to an empty day, with no neighbours, lands alone on that day and leaves its
// old day; undo puts it back at its old place.
func TestAC18_MoveToEmptyDay(t *testing.T) {
	skip(t)
	c := harness.NewClient(t)
	mon, sat := harness.DayOffset(-1), harness.DayOffset(4)
	harness.Add(t, c, clientB, "M1", mon)
	y := harness.Add(t, c, clientB, "Y", mon)
	harness.Add(t, c, clientB, "M3", mon)

	res := moveTo(t, c, y.GetId(), sat, "", "")

	if !sameDay(res.GetTask().GetDay(), sat) {
		t.Errorf("moved task day = %v, want %v", res.GetTask().GetDay(), sat)
	}
	wantDay(t, c, sat, "Y")
	wantDay(t, c, mon, "M1", "M3")
	got := harness.SnapshotRange(t, c, sat, sat, 0).Find(y.GetId())
	if !proto.Equal(got, res.GetTask()) {
		t.Errorf("snapshot task = %v, want the response task %v", got, res.GetTask())
	}
	if !proto.Equal(got.GetCreatedAt(), y.GetCreatedAt()) || got.GetTitle() != y.GetTitle() {
		t.Errorf("moved task data changed beyond its day and position:\nbefore %v\nafter  %v", y, got)
	}

	harness.Undo(t, c, clientA)
	wantDay(t, c, mon, "M1", "Y", "M3")
	wantDay(t, c, sat)
	harness.Redo(t, c, clientA)
	wantDay(t, c, sat, "Y")
	wantDay(t, c, mon, "M1", "M3")
}

// AC-18: a task moved after the last task of a non-empty day (after = that task, no before)
// lands at the end of that day.
func TestAC18_AppendAfterLastOfDay(t *testing.T) {
	skip(t)
	c := harness.NewClient(t)
	mon, fri := harness.DayOffset(-1), harness.DayOffset(3)
	x := harness.Add(t, c, clientB, "X", mon)
	harness.Add(t, c, clientB, "A", fri)
	b := harness.Add(t, c, clientB, "B", fri)

	res := moveTo(t, c, x.GetId(), fri, b.GetId(), "")

	if !sameDay(res.GetTask().GetDay(), fri) {
		t.Errorf("moved task day = %v, want %v", res.GetTask().GetDay(), fri)
	}
	wantDay(t, c, fri, "A", "B", "X")
	wantDay(t, c, mon)
}

// AC-17: a task moved from Monday between Wednesday's A and B lands there: A, C, B on
// Wednesday, and Monday no longer has it.
func TestAC17_MoveBetweenRowsOfAnotherDay(t *testing.T) {
	skip(t)
	c := harness.NewClient(t)
	mon, wed := harness.DayOffset(-1), harness.DayOffset(1)
	cc := harness.Add(t, c, clientB, "C", mon)
	a := harness.Add(t, c, clientB, "A", wed)
	b := harness.Add(t, c, clientB, "B", wed)

	res := moveTo(t, c, cc.GetId(), wed, a.GetId(), b.GetId())

	if !sameDay(res.GetTask().GetDay(), wed) {
		t.Errorf("moved task day = %v, want %v", res.GetTask().GetDay(), wed)
	}
	wantDay(t, c, wed, "A", "C", "B")
	wantDay(t, c, mon)
}

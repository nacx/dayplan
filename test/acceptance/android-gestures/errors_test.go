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
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-20/AC-21 (API contract): a malformed drop is INVALID_ARGUMENT (a row or the parent equal to
// the task, a row equal to the parent, equal rows, no or an impossible day, a bad ID); and nothing
// changes. A drop naming no row and no parent is the end of the day since android-calendar (ADR
// 0044, test/acceptance/android-calendar).
func TestAC21_MalformedDropsAreInvalid(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	feb30 := &date.Date{Year: 2026, Month: 2, Day: 30}
	for _, tc := range []struct {
		name string
		req  dropReq
	}{
		{"above is the task", dropReq{id: b, day: harness.Today, above: b, below: cc}},
		{"below is the task", dropReq{id: b, day: harness.Today, above: a, below: b}},
		{"parent is the task", dropReq{id: b, day: harness.Today, parent: b}},
		{"above is the parent (row_not_parent)", dropReq{id: cc, day: harness.Today, above: a, parent: a}},
		{"below is the parent (row_not_parent)", dropReq{id: cc, day: harness.Today, below: a, parent: a}},
		{"equal rows", dropReq{id: cc, day: harness.Today, above: a, below: a}},
		{"no day", dropReq{id: cc, above: a, below: b}},
		{"February 30", dropReq{id: cc, day: feb30, above: a, below: b}},
		{"a task ID that isn't a UUID", dropReq{id: "C", day: harness.Today, above: a}},
		{"a row ID that isn't a UUID", dropReq{id: cc, day: harness.Today, above: "A"}},
	} {
		wantRefused(t, c, tc.name, tc.req, connect.CodeInvalidArgument)
	}
}

// AC-21 (API contract): a drop that doesn't fit the view of its day is FAILED_PRECONDITION and
// changes nothing: a completed task outside the view of the day (done today, dropped in
// tomorrow's view), a named row isn't in the view (tomorrow's), a subtask named as a top-level
// row, a top-level row named under a parent, a parent that is a subtask, and a task going under
// its own subtask. An open task dragged from another day's view lands since android-calendar (ADR
// 0044, test/acceptance/android-calendar).
func TestAC21_DropsOutsideTheViewArePreconditionFailures(t *testing.T) {
	c := harness.NewClient(t)
	a := add(t, c, "A", nil)
	a1 := sub(t, c, "A1", a)
	b := add(t, c, "B", nil)
	cc := add(t, c, "C", nil)
	t1 := add(t, c, "Tomorrow", harness.DayOffset(1))
	d := add(t, c, "Done", nil)
	harness.Complete(t, c, "test", d)
	for _, tc := range []struct {
		name string
		req  dropReq
	}{
		{"a completed task in another day's view", dropReq{id: d, day: harness.DayOffset(1), above: t1}},
		{"a row of another day", dropReq{id: cc, day: harness.Today, above: t1}},
		{"a subtask as a top-level row", dropReq{id: cc, day: harness.Today, above: a1, below: b}},
		{"a top-level row under a parent", dropReq{id: cc, day: harness.Today, above: b, parent: a}},
		{"a subtask as the parent", dropReq{id: cc, day: harness.Today, parent: a1}},
		{"a parent under its own subtask", dropReq{id: a, day: harness.Today, parent: a1}},
	} {
		wantRefused(t, c, tc.name, tc.req, connect.CodeFailedPrecondition)
	}

	// The control: a drop that fits the view lands, so the refusals above are the view checks'.
	drop(t, c, dropReq{id: cc, day: harness.Today, below: a})
	wantTitles(t, "the control drop", view(t, c, harness.Today), "C", "A", "B", "Done")
}

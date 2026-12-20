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

package androidtoday_test

import (
	"slices"
	"testing"

	"google.golang.org/genproto/googleapis/type/date"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, SetPhase, Link, Complete, WatchDay, …)
// are in the harness.

// Client IDs used by the tests: fixtures are made by seed, the changes under test by other (as
// another API client, or later a sync merge, would make them).
const (
	seed  = "seed"
	other = "other-client"
)

// titles returns the titles of the view's top-level tasks, in view order.
func titles(v *dayplanv1.WatchDayResponse) []string {
	out := []string{}
	for _, dt := range v.GetTasks() {
		out = append(out, dt.GetTask().GetTitle())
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
		t.Fatalf("%q isn't in the view; the view has %v", title, titles(v))
	}
	return dt
}

// wantTitles fails the test unless the view's top-level titles are want, in order.
func wantTitles(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want ...string) {
	t.Helper()
	if got := titles(v); !slices.Equal(got, want) {
		t.Errorf("%s: view rows = %v, want %v", what, got, want)
	}
}

// counts is a DayCounts as a comparable value.
type counts struct{ open, inProgress, done int32 }

// countsOf returns the view's header counts.
func countsOf(v *dayplanv1.WatchDayResponse) counts {
	c := v.GetCounts()
	return counts{c.GetOpen(), c.GetInProgress(), c.GetDone()}
}

// wantCounts fails the test unless the view's counts are want.
func wantCounts(t *testing.T, what string, v *dayplanv1.WatchDayResponse, want counts) {
	t.Helper()
	if got := countsOf(v); got != want {
		t.Errorf("%s: counts = %+v, want %+v", what, got, want)
	}
}

// wantViewDay fails the test unless the view is for day.
func wantViewDay(t *testing.T, what string, v *dayplanv1.WatchDayResponse, day *date.Date) {
	t.Helper()
	if !harness.SameDay(v.GetDay(), day) {
		t.Errorf("%s: view day = %s, want %s", what, harness.DayKey(v.GetDay()), harness.DayKey(day))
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
		t.Logf("%s: not yet: rows %v, counts %+v", what, titles(v), countsOf(v))
	}
}

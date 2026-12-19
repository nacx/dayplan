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

package syncstore_test

import (
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// repeatDaily adds a task titled title on today and makes it repeat daily, both by seed, and
// returns the task as SetRecurrence answered it. It stops the test when the task got no series.
func repeatDaily(t *testing.T, c dayplanv1connect.PlannerServiceClient, title string) *dayplanv1.Task {
	t.Helper()
	task := harness.Add(t, c, seed, title, harness.Today)
	res := harness.SetRecurrence(t, c, seed, task.GetId(), harness.Daily())
	if res.GetTask().GetSeriesId() == "" {
		t.Fatalf("fixture: %q has no series_id after SetRecurrence", title)
	}
	return res.GetTask()
}

// AC-12: stopping a series makes the API report the task as non-recurring and records series
// present = false; undoing the stop brings the series back and the pending present write is
// true; a stopped series stays stopped after a restart.
func TestAC12_StoppingASeriesIsATombstone(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	o := repeatDaily(t, c, "Water plants")
	sid := o.GetSeriesId()
	drain(t, st)

	harness.StopRecurrence(t, c, client, o.GetId())
	if s := harness.All(t, c); harness.FindSeries(s, sid) != nil {
		t.Errorf("after stopping: series %s still listed", sid)
	}
	ws := pending(t, st)
	wantValue(t, "after stopping", mustWrite(t, "after stopping", ws, domain.EntitySeries, sid, domain.GroupPresent), map[string]any{"present": false})

	harness.Undo(t, c, client)
	if s := harness.All(t, c); harness.FindSeries(s, sid) == nil {
		t.Errorf("after undoing the stop: series %s not listed", sid)
	}
	ws = pending(t, st)
	wantValue(t, "after undoing the stop", mustWrite(t, "after undoing the stop", ws, domain.EntitySeries, sid, domain.GroupPresent), map[string]any{"present": true})

	harness.StopRecurrence(t, c, client, o.GetId())
	c = st.Restart(t)
	s := harness.All(t, c)
	if harness.FindSeries(s, sid) != nil {
		t.Errorf("after the restart: stopped series %s listed again", sid)
	}
	if got := s.Task(t, o.GetId()).GetSeriesId(); got != sid {
		t.Errorf("after the restart: series_id = %q, want it kept (%q)", got, sid)
	}
}

// AC-13: making a task repeat records the series' present, rule and open writes and the task's
// series write; completing the open occurrence records every group of the generated successor,
// the old occurrence's status and the series' open pointing at the successor.
func TestAC13_SeriesGroups(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Stand-up notes", harness.Today)
	drain(t, st)

	res := harness.SetRecurrence(t, c, client, task.GetId(), harness.Daily())
	sid := res.GetTask().GetSeriesId()
	series := harness.FindSeries(res, sid)
	if sid == "" || series == nil {
		t.Fatalf("SetRecurrence: no series in the response (task series_id %q, series %v)", sid, res.GetSeries())
	}
	ws := pending(t, st)
	what := "after SetRecurrence"
	wantValue(t, what, mustWrite(t, what, ws, domain.EntitySeries, sid, domain.GroupPresent), map[string]any{"present": true})
	wantValue(t, what, mustWrite(t, what, ws, domain.EntitySeries, sid, domain.GroupRule), map[string]any{
		"cadence": float64(domain.CadenceDaily), "weekdays": float64(0), "n": float64(0), "day_of_month": float64(0),
		"anchor": harness.DayKey(series.GetAnchor()),
	})
	wantValue(t, what, mustWrite(t, what, ws, domain.EntitySeries, sid, domain.GroupOpen), map[string]any{"open": task.GetId()})
	wantValue(t, what, mustWrite(t, what, ws, domain.EntityTask, task.GetId(), domain.GroupSeries), map[string]any{"series": sid})
	drain(t, st)

	done := harness.Complete(t, c, client, task.GetId())
	var successor *dayplanv1.Task
	for _, u := range done.GetUpserted() {
		if u.GetId() != task.GetId() && u.GetParentId() == "" && u.GetSeriesId() == sid {
			successor = u
		}
	}
	if successor == nil {
		t.Fatalf("CompleteTask: no successor among the upserted tasks %v", harness.TaskIDs(done.GetUpserted()))
	}
	s := harness.All(t, c)
	ws = pending(t, st)
	what = "after completing the occurrence"
	wantTaskGroups(t, what, ws, s.Task(t, successor.GetId()), true)
	old := mustWrite(t, what, ws, domain.EntityTask, task.GetId(), domain.GroupStatus)
	wantValue(t, what, old, taskValues(s.Task(t, task.GetId()), true)[domain.GroupStatus])
	wantField(t, what, old, "phase", float64(domain.PhaseDone))
	wantValue(t, what, mustWrite(t, what, ws, domain.EntitySeries, sid, domain.GroupOpen), map[string]any{"open": successor.GetId()})
}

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

package occurrenceids_test

import (
	"context"
	"slices"
	"testing"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// legacySeries writes, straight to the replica's store, the state an earlier version leaves after
// generating: P (yesterday, done) generated O (today, with a subtask), both under random IDs, and
// O is the open occurrence of P's series. It then restarts the replica, as the upgrade does, and
// returns the series and O's and its subtask's IDs.
func legacySeries(t *testing.T, r *harness.Replica) (sid, o, sub string) {
	t.Helper()
	c := r.Client()
	p := harness.Add(t, c, seed, "Water plants", harness.DayOffset(-1))
	sid = harness.SetRecurrence(t, c, seed, p.GetId(), harness.Daily()).GetTask().GetSeriesId()
	o = harness.Add(t, c, seed, "Water plants", harness.Today).GetId()
	sub = harness.AddSub(t, c, seed, "Fern", o, "").GetId()

	ctx := context.Background()
	tasks, err := r.Store().Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var m core.Mutation
	for _, task := range tasks {
		switch string(task.ID) {
		case p.GetId():
			task.Phase, task.CompletedAt = domain.PhaseDone, at(-1)
		case o:
			task.SeriesID = domain.ID(sid)
		default:
			continue
		}
		m.Upsert = append(m.Upsert, task)
	}
	series, err := r.Store().LoadSeries(ctx)
	if err != nil {
		t.Fatalf("LoadSeries: %v", err)
	}
	for _, s := range series {
		if string(s.ID) == sid {
			s.Open = domain.ID(o)
			m.SeriesUpsert = append(m.SeriesUpsert, s)
		}
	}
	if len(m.Upsert) != 2 || len(m.SeriesUpsert) != 1 {
		t.Fatalf("fixture: legacy mutation %+v, want P, O and the series", m)
	}
	if _, err := r.Store().Apply(ctx, m); err != nil {
		t.Fatalf("Apply(legacy state): %v", err)
	}
	r.Restart(t)
	return sid, o, sub
}

// AC-11: in a database whose open occurrence O was generated before this change under a random
// ID, completing O after the upgrade keeps O's and every other existing task's ID, and gives O's
// successor (and its subtask copy) the derived ID.
func TestAC11_PreExistingDataKeepsItsIDs(t *testing.T) {
	r := harness.NewReplica(t, harness.Now)
	sid, o, sub := legacySeries(t, r)
	c := r.Client()
	before := all(t, c)
	if got := before.Task(t, o).GetSeriesId(); got != sid {
		t.Fatalf("fixture: O is in series %q, want %q", got, sid)
	}
	wantOpen(t, "fixture", r, sid, o)

	res := harness.Complete(t, c, client, o)
	n := successor(t, "completing O", res, before.Task(t, o))
	wantID(t, "O's successor", n.GetId(), occurrenceID(sid, o))
	wantID(t, "copy of Fern", copyID(t, "completing O", res.GetUpserted(), n.GetId(), "Fern"), subtaskID(n.GetId(), sub))

	after := all(t, c)
	for _, id := range before.IDs() {
		if after.Find(id) == nil {
			t.Errorf("existing task %s is gone after completing O (tasks %v)", id, after.IDs())
		}
	}
	added := slices.DeleteFunc(after.IDs(), func(id string) bool { return before.Find(id) != nil })
	harness.WantIDs(t, "tasks added by completing O", added, []string{n.GetId(), subtaskID(n.GetId(), sub)})
}

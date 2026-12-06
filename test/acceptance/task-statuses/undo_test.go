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

package taskstatuses_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-3: setting the status a task already has (Waiting for feedback) changes nothing, publishes no change event and records no undo step.
func TestAC3_SettingTheCurrentStatusIsANoOp(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	other := harness.Add(t, c, seed, "Other", nil)
	harness.SetPhase(t, c, seed, task.GetId(), feedback)
	harness.Complete(t, c, client, other.GetId()) // the previous action of client
	before := harness.TodayList(t, c)
	wantFixturePhase(t, before, task.GetId(), feedback)
	w := harness.Watch(t, c)

	res := harness.SetPhase(t, c, client, task.GetId(), feedback)

	if res.GetRevision() != before.Revision {
		t.Errorf("no-op revision = %d, want unchanged %d", res.GetRevision(), before.Revision)
	}
	if got, want := res.GetTask(), before.Find(task.GetId()); !proto.Equal(got, want) {
		t.Errorf("no-op response task = %v, want unchanged %v", got, want)
	}
	if len(res.GetUpserted()) != 0 {
		t.Errorf("no-op upserted = %v, want none", res.GetUpserted())
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("the no-op changed the list:\nbefore %v\nafter  %v", before, after)
	}

	// The next event on the stream is a later real change, not the no-op.
	marker := harness.SetNotes(t, c, seed, other.GetId(), "marker").GetTask()
	if ev := w.Next(t); ev.GetOriginClientId() != seed || harness.Upserted(ev, other.GetId()) == nil {
		t.Errorf("first event after the no-op = %v, want the seed's marker change %v", ev, marker)
	}

	// client's Undo undoes the previous action (the complete), not the no-op.
	harness.Undo(t, c, client)
	s := harness.TodayList(t, c)
	if got := s.Find(other.GetId()); got.GetPhase() == done || got.GetCompletedAt() != nil {
		t.Errorf("after undo: other task = %v, want the complete undone", got)
	}
	wantPhase(t, "after undo", s, task.GetId(), feedback)
}

// AC-5: a To do task set to Needs follow-up is To do again after Undo and Needs follow-up again after Redo.
func TestAC5_UndoAndRedo(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	set := harness.SetPhase(t, c, client, task.GetId(), followUp)
	wantFixturePhase(t, harness.TodayList(t, c), task.GetId(), followUp)
	w := harness.Watch(t, c)

	u := harness.Undo(t, c, client)
	wantPhase(t, "after undo", harness.TodayList(t, c), task.GetId(), todo)
	if u.GetRevision() <= set.GetRevision() {
		t.Errorf("undo revision = %d, want after %d", u.GetRevision(), set.GetRevision())
	}
	if got := harness.Upserted(w.At(t, u.GetRevision()), task.GetId()); got.GetPhase() != todo {
		t.Errorf("undo event task = %v, want phase %s", got, todo)
	}

	r := harness.Redo(t, c, client)
	wantPhase(t, "after redo", harness.TodayList(t, c), task.GetId(), followUp)
	if got := harness.Upserted(w.At(t, r.GetRevision()), task.GetId()); got.GetPhase() != followUp {
		t.Errorf("redo event task = %v, want phase %s", got, followUp)
	}
}

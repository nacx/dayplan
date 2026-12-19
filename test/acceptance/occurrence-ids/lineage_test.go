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
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-6: after X is completed in series R (creating S), reopened, R stopped and a new series R2
// set on X, completing X succeeds and generates a successor whose ID differs from S's (it is
// derived from R2 and X), and S is unchanged.
func TestAC6_ANewSeriesOverTheSameTaskStartsANewLineage(t *testing.T) {
	r, x := seeded(t)
	c := r.Client()
	s := successor(t, "first completion", harness.Complete(t, c, seed, idX), x)
	harness.Uncomplete(t, c, seed, idX)
	harness.StopRecurrence(t, c, seed, idX)
	x2 := setRecurrence(t, c, seed, idX, harness.Daily(), "")
	r2 := x2.GetSeriesId()
	if r2 == "" || r2 == idR {
		t.Fatalf("fixture: X is in series %q after the new SetRecurrence, want a new series", r2)
	}
	wantOpen(t, "fixture: the new series", r, r2, idX)
	before := all(t, c).Task(t, s.GetId())

	n := successor(t, "completing X in R2", harness.Complete(t, c, client, idX), x2)
	if n.GetId() == s.GetId() {
		t.Errorf("the successor in R2 reuses S's ID %s", s.GetId())
	}
	wantID(t, "the successor in R2", n.GetId(), occurrenceID(r2, idX))
	wantUnchanged(t, "S after completing X in R2", all(t, c), before)
	wantOpen(t, "R2", r, r2, n.GetId())
}

// AC-7: after X's completion (creating S with subtasks) is undone, completing X again (or deleting
// it) a day later brings S back live under its ID, with content copied afresh from X (current
// title and subtasks, the day computed from the new time, status To do) and S's original
// created_at. Copies of the current template subtasks have their derived IDs and are live; the
// first generation's copy of a subtask no longer in the template stays deleted. The series' open
// occurrence is S.
func TestAC7_UndoThenGenerateAgainRevivesTheSameID(t *testing.T) {
	cases := []struct {
		name     string
		generate func(t *testing.T, r *harness.Replica) upserter
	}{
		{"completed again", func(t *testing.T, r *harness.Replica) upserter { return harness.Complete(t, r.Client(), client, idX) }},
		{"deleted", func(t *testing.T, r *harness.Replica) upserter { return harness.Remove(t, r.Client(), client, idX) }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r, x := seeded(t)
			c := r.Client()
			first := harness.Complete(t, c, client, idX)
			s := successor(t, "first completion", first, x)
			wantID(t, "fixture: first successor", s.GetId(), occurrenceID(idR, idX))
			oldAgenda := copyID(t, "first completion", first.GetUpserted(), s.GetId(), titleAgenda)
			oldMinutes := copyID(t, "first completion", first.GetUpserted(), s.GetId(), titleMinutes)
			u := harness.Undo(t, c, client)
			for _, id := range []string{s.GetId(), oldAgenda, oldMinutes} {
				if !slices.Contains(u.GetRemovedIds(), id) {
					t.Fatalf("fixture: undo removed %v, want %s among them", u.GetRemovedIds(), id)
				}
			}

			// X's template changes: a new title, Agenda renamed, Minutes deleted, a new subtask.
			harness.SetTitle(t, c, seed, idX, "Weekly sync v2")
			harness.SetTitle(t, c, seed, idAgenda, "Agenda v2")
			harness.Remove(t, c, seed, idMinutes)
			addTask(t, c, seed, idExtra, titleExtra, nil, idX)
			r.Clock.Set(at(1))

			res := tt.generate(t, r)
			n := successor(t, tt.name, res, x)
			wantID(t, "revived successor", n.GetId(), s.GetId())
			if n.GetTitle() != "Weekly sync v2" {
				t.Errorf("revived successor title %q, want X's current title %q", n.GetTitle(), "Weekly sync v2")
			}
			harness.WantDay(t, "revived successor", n, harness.DayOffset(2))
			harness.WantPhase(t, "revived successor", n, dayplanv1.Phase_PHASE_TODO)
			if n.GetCompletedAt() != nil {
				t.Errorf("revived successor completed_at %v, want unset", n.GetCompletedAt())
			}
			if !n.GetCreatedAt().AsTime().Equal(s.GetCreatedAt().AsTime()) {
				t.Errorf("revived successor created_at %v, want S's original %v", n.GetCreatedAt().AsTime(), s.GetCreatedAt().AsTime())
			}

			got := copies(res.GetUpserted(), n.GetId())
			if len(got) != 2 {
				t.Errorf("revived successor has copies %v in the response, want Agenda v2 and %s", harness.TaskIDs(harness.Snapshot{Tasks: res.GetUpserted()}.Children(n.GetId())), titleExtra)
			}
			wantID(t, "copy of Agenda", got["Agenda v2"].GetId(), subtaskID(s.GetId(), idAgenda))
			wantID(t, "copy of Agenda (same as the first generation)", got["Agenda v2"].GetId(), oldAgenda)
			wantID(t, "copy of the new subtask", got[titleExtra].GetId(), subtaskID(s.GetId(), idExtra))

			snap := all(t, c)
			live := snap.Task(t, s.GetId())
			if !proto.Equal(live, n) {
				t.Errorf("snapshot successor %v, want the response's %v", live, n)
			}
			for _, id := range []string{subtaskID(s.GetId(), idAgenda), subtaskID(s.GetId(), idExtra)} {
				if task := snap.Find(id); task == nil || task.GetParentId() != s.GetId() {
					t.Errorf("copy %s isn't a live subtask of the revived successor (got %v)", id, task)
				}
			}
			if task := snap.Find(oldMinutes); task != nil {
				t.Errorf("the first generation's copy of Minutes %s is live again: %v", oldMinutes, task)
			}
			wantOpen(t, "after the revive", r, idR, s.GetId())
		})
	}
}

// AC-8: undoing the generating completion removes S and its subtasks and makes X the open
// occurrence again; redoing it brings S and its subtasks back with the same IDs and makes S the
// open occurrence.
func TestAC8_UndoAndRedoOfGenerationAreUnchanged(t *testing.T) {
	r, x := seeded(t)
	c := r.Client()
	res := harness.Complete(t, c, client, idX)
	s := successor(t, "completion", res, x).GetId()
	wantID(t, "successor", s, occurrenceID(idR, idX))
	generatedIDs := []string{s, subtaskID(s, idAgenda), subtaskID(s, idMinutes)}
	wantOpen(t, "after the completion", r, idR, s)

	u := harness.Undo(t, c, client)
	for _, id := range generatedIDs {
		if !slices.Contains(u.GetRemovedIds(), id) {
			t.Errorf("undo removed %v, want %s among them", u.GetRemovedIds(), id)
		}
		if task := all(t, c).Find(id); task != nil {
			t.Errorf("after undo: %s is still live: %v", id, task)
		}
	}
	wantOpen(t, "after undo", r, idR, idX)

	rd := harness.Redo(t, c, client)
	snap := all(t, c)
	for _, id := range generatedIDs {
		if harness.Upserted(rd, id) == nil {
			t.Errorf("redo upserted %v, want %s among them", harness.TaskIDs(rd.GetUpserted()), id)
		}
		if snap.Find(id) == nil {
			t.Errorf("after redo: %s isn't live", id)
		}
	}
	wantOpen(t, "after redo", r, idR, s)
}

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
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// upserter is a response or change event that carries upserted tasks.
type upserter interface{ GetUpserted() []*dayplanv1.Task }

// generation is the IDs one generating command produced: the successor and its subtask copies by
// the title of the subtask they were copied from.
type generation struct {
	successor string
	copies    map[string]string
}

// generated reads the successor of from and its copies from msg, checking that it has exactly the
// given subtask titles.
func generated(t *testing.T, what string, msg upserter, from *dayplanv1.Task, titles ...string) generation {
	t.Helper()
	s := successor(t, what, msg, from)
	g := generation{successor: s.GetId(), copies: map[string]string{}}
	for title, c := range copies(msg.GetUpserted(), s.GetId()) {
		g.copies[title] = c.GetId()
	}
	if len(g.copies) != len(titles) {
		t.Errorf("%s: successor has copies %v, want one of each of %v", what, g.copies, titles)
	}
	for _, title := range titles {
		if _, ok := g.copies[title]; !ok {
			t.Errorf("%s: successor has no copy of %q (copies %v)", what, title, g.copies)
		}
	}
	return g
}

// wantSameGeneration fails the test unless a and b have the same successor ID and the same ID for
// the copy of each template subtask, and those are the derived IDs from the series and occurrence
// (templates maps each copied subtask's title to its template's ID).
func wantSameGeneration(t *testing.T, what string, a, b generation, series, occurrence string, templates map[string]string) {
	t.Helper()
	wantID(t, what+": successor on the second replica", b.successor, a.successor)
	wantID(t, what+": successor", a.successor, occurrenceID(series, occurrence))
	for title, template := range templates {
		wantID(t, what+": copy of "+title+" on the second replica", b.copies[title], a.copies[title])
		wantID(t, what+": copy of "+title, a.copies[title], subtaskID(a.successor, template))
	}
}

// templates are the fixture's template subtasks, by title.
var templates = map[string]string{titleAgenda: idAgenda, titleMinutes: idMinutes}

// AC-1: completing the same open occurrence X (with two subtasks) on two replicas gives the
// successor the same ID on both, and each copied subtask the same ID on both, matched by the
// subtask it was copied from.
func TestAC1_CompleteIsDeterministicAcrossReplicas(t *testing.T) {
	a, x := seeded(t)
	b, _ := seeded(t)

	ga := generated(t, "replica A", harness.Complete(t, a.Client(), client, idX), x, titleAgenda, titleMinutes)
	gb := generated(t, "replica B", harness.Complete(t, b.Client(), client, idX), x, titleAgenda, titleMinutes)
	wantSameGeneration(t, "complete on both", ga, gb, idR, idX, templates)
}

// AC-2: SetPhase Done on one replica and CompleteTask on the other generate the same successor and
// subtask IDs.
func TestAC2_SetPhaseDoneIsDeterministic(t *testing.T) {
	a, x := seeded(t)
	b, _ := seeded(t)

	ga := generated(t, "SetPhase Done", harness.SetPhase(t, a.Client(), client, idX, dayplanv1.Phase_PHASE_DONE), x, titleAgenda, titleMinutes)
	gb := generated(t, "CompleteTask", harness.Complete(t, b.Client(), client, idX), x, titleAgenda, titleMinutes)
	wantSameGeneration(t, "SetPhase Done vs complete", ga, gb, idR, idX, templates)
}

// AC-3: deleting (skipping) X on one replica and completing it on the other generate the same
// successor and subtask IDs.
func TestAC3_DeleteIsDeterministicAndMatchesComplete(t *testing.T) {
	a, x := seeded(t)
	b, _ := seeded(t)

	ga := generated(t, "DeleteTask", harness.Remove(t, a.Client(), client, idX), x, titleAgenda, titleMinutes)
	gb := generated(t, "CompleteTask", harness.Complete(t, b.Client(), client, idX), x, titleAgenda, titleMinutes)
	wantSameGeneration(t, "delete vs complete", ga, gb, idR, idX, templates)
}

// AC-4: the successor and its subtask copies, in the response's upserted and in the change event,
// have canonical lower-case version-5 UUIDs, none equal to X's, R's or a template subtask's ID.
func TestAC4_IDsAreWellFormedAndNew(t *testing.T) {
	r, x := seeded(t)
	c := r.Client()
	existing := []string{idX, idR, idAgenda, idMinutes}

	w := harness.Watch(t, c)
	res := harness.Complete(t, c, client, idX)
	ev := w.At(t, res.GetRevision())
	for _, tt := range []struct {
		name string
		msg  upserter
	}{{"response", res}, {"change event", ev}} {
		g := generated(t, tt.name, tt.msg, x, titleAgenda, titleMinutes)
		wantV5(t, tt.name+": successor", g.successor, existing...)
		for title, id := range g.copies {
			wantV5(t, tt.name+": copy of "+title, id, existing...)
		}
	}
}

// AC-5: completing the successor S on both replicas gives S's successor the same ID on both,
// derived from R and S, and different from S and X.
func TestAC5_TheChainContinuesDeterministically(t *testing.T) {
	a, x := seeded(t)
	b, _ := seeded(t)
	sa := successor(t, "replica A, first completion", harness.Complete(t, a.Client(), client, idX), x)
	sb := successor(t, "replica B, first completion", harness.Complete(t, b.Client(), client, idX), x)
	if sa.GetId() != sb.GetId() {
		t.Fatalf("fixture: the replicas' successors differ (%s, %s)", sa.GetId(), sb.GetId())
	}

	ga := generated(t, "replica A, completing S", harness.Complete(t, a.Client(), client, sa.GetId()), sa, titleAgenda, titleMinutes)
	gb := generated(t, "replica B, completing S", harness.Complete(t, b.Client(), client, sb.GetId()), sb, titleAgenda, titleMinutes)
	wantSameGeneration(t, "S completed on both", ga, gb, idR, sa.GetId(), map[string]string{
		titleAgenda:  copyID(t, "S", all(t, a.Client()).Tasks, sa.GetId(), titleAgenda),
		titleMinutes: copyID(t, "S", all(t, a.Client()).Tasks, sa.GetId(), titleMinutes),
	})
	if ga.successor == sa.GetId() || ga.successor == idX {
		t.Errorf("S's successor %s reuses S's (%s) or X's (%s) ID", ga.successor, sa.GetId(), idX)
	}
}

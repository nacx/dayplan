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

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-9: on a replica where a live, unrelated task L already has the ID that completing X derives
// (added with AddTask.task_id set to the successor ID another replica derived), completing X
// succeeds, the successor gets a different ID, L is unchanged, and the series' open occurrence is
// the new successor. Its subtask copies derive from the ID it got.
func TestAC9_ALiveTaskWithTheDerivedIDIsNeverTouched(t *testing.T) {
	a, x := seeded(t)
	derived := successor(t, "replica A", harness.Complete(t, a.Client(), client, idX), x).GetId()
	wantID(t, "fixture: replica A's successor", derived, occurrenceID(idR, idX))

	b, _ := seeded(t)
	c := b.Client()
	addTask(t, c, seed, derived, "Unrelated errand", harness.DayOffset(5), "")
	l := all(t, c).Task(t, derived)

	res := harness.Complete(t, c, client, idX)
	n := successor(t, "replica B", res, x)
	if n.GetId() == derived {
		t.Errorf("replica B's successor took the live task's ID %s", derived)
	}
	wantUnchanged(t, "L after completing X", all(t, c), l)
	wantOpen(t, "replica B", b, idR, n.GetId())
	for title, template := range templates {
		wantID(t, "copy of "+title, copyID(t, "replica B", res.GetUpserted(), n.GetId(), title), subtaskID(n.GetId(), template))
	}
}

// AC-10: when a live task holds the ID a copied subtask would derive, completing X succeeds, that
// copy gets a different ID, the live task is unchanged, and the successor and the other copy keep
// their derived IDs.
func TestAC10_ALiveTaskWithADerivedSubtaskIDIsNeverTouched(t *testing.T) {
	a, x := seeded(t)
	first := harness.Complete(t, a.Client(), client, idX)
	s := successor(t, "replica A", first, x).GetId()
	derived := copyID(t, "replica A", first.GetUpserted(), s, titleAgenda)
	wantID(t, "fixture: replica A's copy of Agenda", derived, subtaskID(occurrenceID(idR, idX), idAgenda))

	b, _ := seeded(t)
	c := b.Client()
	addTask(t, c, seed, derived, "Unrelated errand", harness.DayOffset(5), "")
	l := all(t, c).Task(t, derived)

	res := harness.Complete(t, c, client, idX)
	n := successor(t, "replica B", res, x)
	wantID(t, "replica B's successor", n.GetId(), s)
	if got := copyID(t, "replica B", res.GetUpserted(), n.GetId(), titleAgenda); got == derived {
		t.Errorf("replica B's copy of Agenda took the live task's ID %s", derived)
	}
	wantID(t, "replica B's copy of Minutes", copyID(t, "replica B", res.GetUpserted(), n.GetId(), titleMinutes), subtaskID(s, idMinutes))
	wantUnchanged(t, "the live task after completing X", all(t, c), l)
	wantOpen(t, "replica B", b, idR, n.GetId())
}

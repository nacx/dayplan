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

package dependencies_test

import (
	"fmt"
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-9: link, replace and unlink are one undo step each; Undo restores them newest first and
// Redo replays them, with the blocked state following.
func TestAC9_UndoAndRedoLinkChanges(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Order parts", nil)
	b := harness.Add(t, c, clientA, "Assemble", nil)

	// The link state of B (and its mirror on A) after each step.
	type state struct {
		name    string
		b, a    map[string]dayplanv1.LinkRole
		blocked bool
	}
	none := state{"no link", noLinks, noLinks, false}
	hard := state{"B blocked by A", map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy}, map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks}, true}
	soft := state{"B depends on A", map[string]dayplanv1.LinkRole{a.GetId(): roleDependsOn}, map[string]dayplanv1.LinkRole{b.GetId(): roleNeededBy}, false}

	check := func(what string, want state, ev interface{ GetUpserted() []*dayplanv1.Task }) {
		t.Helper()
		what += " → " + want.name
		if ev != nil {
			got := mustUpserted(t, what+" (response)", ev, b.GetId())
			wantLinks(t, what+" (response)", got, want.b)
			harness.WantBlocked(t, what+" (response)", got, want.blocked)
		}
		s := all(t, c)
		wantLinks(t, what, s.Task(t, b.GetId()), want.b)
		wantLinks(t, what, s.Task(t, a.GetId()), want.a)
		harness.WantBlocked(t, what, s.Task(t, b.GetId()), want.blocked)
	}

	check("link", hard, harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy))
	check("replace", soft, harness.Link(t, c, clientA, b.GetId(), a.GetId(), dependsOn))
	check("unlink", none, unlink(t, c, clientA, b.GetId(), a.GetId()))

	for i, want := range []state{soft, hard, none} {
		check(fmt.Sprintf("undo %d", i+1), want, harness.Undo(t, c, clientA))
	}
	for i, want := range []state{hard, soft, none} {
		check(fmt.Sprintf("redo %d", i+1), want, harness.Redo(t, c, clientA))
	}
}

// AC-10: while a task is deleted its links are hidden and don't block; undoing the delete
// brings them back with the blocked state.
func TestAC10_DeletedTaskLinksHiddenRestoredByUndo(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, clientA, "Get approval", nil)
	b := harness.Add(t, c, clientA, "Spend budget", nil)
	harness.Link(t, c, clientA, b.GetId(), a.GetId(), blockedBy)

	harness.Remove(t, c, clientA, a.GetId())
	s := all(t, c)
	if s.Find(a.GetId()) != nil {
		t.Fatal("deleted task A still read")
	}
	wantLinks(t, "after deleting A", s.Task(t, b.GetId()), noLinks)
	harness.WantBlocked(t, "after deleting A", s.Task(t, b.GetId()), false)
	if _, ok := s.related[a.GetId()]; ok {
		t.Error("after deleting A: A is still among the related tasks")
	}

	harness.Undo(t, c, clientA)
	s = all(t, c)
	wantLinks(t, "after undoing the delete", s.Task(t, b.GetId()), map[string]dayplanv1.LinkRole{a.GetId(): roleBlockedBy})
	harness.WantBlocked(t, "after undoing the delete", s.Task(t, b.GetId()), true)
	wantLinks(t, "after undoing the delete", s.Task(t, a.GetId()), map[string]dayplanv1.LinkRole{b.GetId(): roleBlocks})
}

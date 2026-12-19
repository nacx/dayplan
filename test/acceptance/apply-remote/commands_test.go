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

package applyremote_test

import (
	"testing"

	"connectrpc.com/connect"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// doneParent returns a replica where a merge left a done parent p with an open subtask sub: R2
// completed p (completing sub too) and R1 applied only p's status write. q and e are open
// top-level tasks of today.
func doneParent(t *testing.T) (r *harness.Replica, p, sub, q, e string) {
	t.Helper()
	r1, r2, ids := shared(t, "P", "Q", "E")
	p, q, e = ids[0], ids[1], ids[2]
	sub = harness.AddSub(t, r1.Client(), seed, "C", p, "").GetId()
	share(t, r1, r2)
	harness.Complete(t, r2.Client(), seed, p)
	applyFrom(t, r1, r2.ID(), writesOf(harness.Outbox(t, r2.Store()), domain.EntityTask, p, domain.GroupStatus)...)
	wantDoneWithOpenSub(t, "fixture", view(t, r1.Client()), p, sub)
	if t.Failed() {
		t.FailNow()
	}
	return r1, p, sub, q, e
}

// wantDoneWithOpenSub fails the test unless p is done with the open subtask sub.
func wantDoneWithOpenSub(t *testing.T, what string, tasks []*dayplanv1.Task, p, sub string) {
	t.Helper()
	harness.WantPhase(t, what+": parent", mustFind(t, what, tasks, p), dayplanv1.Phase_PHASE_DONE)
	harness.WantPhase(t, what+": subtask", mustFind(t, what, tasks, sub), dayplanv1.Phase_PHASE_TODO)
	wantParent(t, what, tasks, sub, p)
}

// AC-23: a merged violation (a done parent with an open subtask, two open occurrences of a
// series) never makes a command fail: renaming the parent, editing, completing or reopening, and
// moving the parent with its subtask all succeed, and the violation stays until a command
// resolves it. Nesting an open task under a different done parent still fails.
func TestAC23_MergedViolationsDontBlockCommands(t *testing.T) {
	t.Run("rename the parent", func(t *testing.T) {
		r, p, sub, _, _ := doneParent(t)
		harness.SetTitle(t, r.Client(), client, p, "P renamed")
		wantDoneWithOpenSub(t, "after the rename", view(t, r.Client()), p, sub)
	})
	t.Run("edit the subtask", func(t *testing.T) {
		r, p, sub, _, _ := doneParent(t)
		harness.SetNotes(t, r.Client(), client, sub, "Edited")
		harness.SetTitle(t, r.Client(), client, sub, "C renamed")
		wantDoneWithOpenSub(t, "after the edit", view(t, r.Client()), p, sub)
	})
	t.Run("complete the subtask", func(t *testing.T) {
		r, p, sub, _, _ := doneParent(t)
		harness.Complete(t, r.Client(), client, sub)
		tasks := view(t, r.Client())
		harness.WantPhase(t, "after completing the subtask", mustFind(t, "parent", tasks, p), dayplanv1.Phase_PHASE_DONE)
		harness.WantPhase(t, "after completing the subtask", mustFind(t, "subtask", tasks, sub), dayplanv1.Phase_PHASE_DONE)
	})
	t.Run("reopen the parent", func(t *testing.T) {
		r, p, sub, _, _ := doneParent(t)
		harness.Uncomplete(t, r.Client(), client, p)
		tasks := view(t, r.Client())
		harness.WantPhase(t, "after reopening the parent", mustFind(t, "parent", tasks, p), dayplanv1.Phase_PHASE_TODO)
		harness.WantPhase(t, "after reopening the parent", mustFind(t, "subtask", tasks, sub), dayplanv1.Phase_PHASE_TODO)
	})
	t.Run("move the parent with its subtask", func(t *testing.T) {
		r, p, sub, _, _ := doneParent(t)
		harness.Move(t, r.Client(), client, p, harness.DayOffset(1), "", "")
		tasks := view(t, r.Client())
		wantDoneWithOpenSub(t, "after the move", tasks, p, sub)
		harness.WantDay(t, "after the move: parent", mustFind(t, "parent", tasks, p), harness.DayOffset(1))
		harness.WantDay(t, "after the move: subtask", mustFind(t, "subtask", tasks, sub), harness.DayOffset(1))
	})
	t.Run("nest under another done parent fails", func(t *testing.T) {
		r, _, _, q, e := doneParent(t)
		harness.Complete(t, r.Client(), seed, q)
		harness.WantCode(t, "nesting an open task under a done parent", nestErr(r.Client(), client, e, q), connect.CodeFailedPrecondition)
	})

	t.Run("two open occurrences", func(t *testing.T) {
		// R2 completed X (generating S); R1 applied everything but X's own writes, so X and S
		// are both open occurrences of the series on R1.
		r1, r2, ids := shared(t, "X")
		x := ids[0]
		sid := harness.SetRecurrence(t, r1.Client(), seed, x, harness.Daily()).GetTask().GetSeriesId()
		share(t, r1, r2)
		res := harness.Complete(t, r2.Client(), seed, x)
		var s string
		for _, u := range res.GetUpserted() {
			if u.GetId() != x && u.GetSeriesId() == sid && u.GetParentId() == "" {
				s = u.GetId()
			}
		}
		if s == "" {
			t.Fatalf("fixture: completing X on R2 generated no successor (upserted %v)", harness.TaskIDs(res.GetUpserted()))
		}
		var rest []core.GroupWrite
		for _, w := range harness.Outbox(t, r2.Store()) {
			if w.Entity != domain.EntityTask || w.ID != x {
				rest = append(rest, w)
			}
		}
		applyFrom(t, r1, r2.ID(), rest...)
		c := r1.Client()
		open := func(what string) {
			t.Helper()
			tasks := view(t, c)
			harness.WantPhase(t, what+": X", mustFind(t, what, tasks, x), dayplanv1.Phase_PHASE_TODO)
			harness.WantPhase(t, what+": S", mustFind(t, what, tasks, s), dayplanv1.Phase_PHASE_TODO)
		}
		open("fixture")

		harness.SetTitle(t, c, client, x, "X renamed")
		harness.SetNotes(t, c, client, s, "S notes")
		open("after editing both")
		harness.Complete(t, c, client, s)
		harness.WantPhase(t, "after completing S", mustFind(t, "S", view(t, c), s), dayplanv1.Phase_PHASE_DONE)
	})
}

// AC-24: in AC-18's state on R1, where A's parent is ignored, renaming A writes A's position with
// no parent as well as its title; once exchanged, both replicas show A top-level, also after B is
// un-nested later.
func TestAC24_ALocalWriteStoresTheEffectiveValue(t *testing.T) {
	r1, r2, ids := shared(t, "A", "B")
	a, b := ids[0], ids[1]
	later(r1) // A's nesting is the newer one, so its parent is ignored
	harness.Nest(t, r1.Client(), client, a, b)
	harness.Nest(t, r2.Client(), client, b, a)
	exchangeAll(t, r1, r2)
	tasks := view(t, r1.Client())
	wantParent(t, "fixture", tasks, a, "")
	wantParent(t, "fixture", tasks, b, a)
	harness.AckAll(t, r1.Store())
	harness.AckAll(t, r2.Store())

	harness.SetTitle(t, r1.Client(), client, a, "A renamed")

	ws := harness.Outbox(t, r1.Store())
	if got := harness.GroupValue(t, writeOf(t, "after the rename", ws, domain.EntityTask, a, domain.GroupPosition))["parent"]; got != "" {
		t.Errorf("after the rename: A's position write has parent %v, want none", got)
	}
	if got := harness.GroupValue(t, writeOf(t, "after the rename", ws, domain.EntityTask, a, domain.GroupTitle))["title"]; got != "A renamed" {
		t.Errorf("after the rename: A's title write is %v, want %q", got, "A renamed")
	}

	harness.Exchange(t, r1, r2)
	for i, r := range []*harness.Replica{r1, r2} {
		wantParent(t, []string{"R1", "R2"}[i]+" after the exchange", view(t, r.Client()), a, "")
	}

	harness.Unnest(t, r2.Client(), client, b)
	exchangeAll(t, r1, r2)
	for i, r := range []*harness.Replica{r1, r2} {
		what := []string{"R1", "R2"}[i] + " after B is un-nested"
		tasks := view(t, r.Client())
		wantParent(t, what, tasks, a, "")
		wantParent(t, what, tasks, b, "")
	}
}

// AC-26: the occurrence-ids scenario (review PRAC-1): a deleted successor S keeps a Blocks link
// that closes a cycle once S is live again. Completing the occurrence again succeeds, S is live,
// and the links shown have no cycle.
func TestAC26_RevivingASuccessorNeverFailsOnALinkCycle(t *testing.T) {
	const other = "client-b"
	r := newReplica(t)
	c := r.Client()
	x := harness.Add(t, c, seed, "Weekly sync", nil).GetId()
	y := harness.Add(t, c, seed, "Y", nil).GetId()
	z := harness.Add(t, c, seed, "Z", nil).GetId()
	sid := harness.SetRecurrence(t, c, seed, x, harness.Daily()).GetTask().GetSeriesId()

	res := harness.Complete(t, c, client, x)
	var s string
	for _, u := range res.GetUpserted() {
		if u.GetId() != x && u.GetSeriesId() == sid && u.GetParentId() == "" {
			s = u.GetId()
		}
	}
	if s == "" {
		t.Fatalf("fixture: completing X generated no successor (upserted %v)", harness.TaskIDs(res.GetUpserted()))
	}
	// Another client links S blocks Y, Y blocks Z and Z blocks X (X is done, S is open).
	harness.Link(t, c, other, y, s, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, c, other, z, y, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Link(t, c, other, x, z, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	// Undoing the completion deletes S, keeping its link to Y for undo.
	harness.Undo(t, c, client)
	if find(view(t, c), s) != nil {
		t.Fatalf("fixture: S is still live after undoing the completion")
	}

	// Completing X again revives S, copies "Z blocks S" from X and brings back "S blocks Y":
	// S → Y → Z → S.
	harness.Complete(t, c, client, x)

	tasks := view(t, c)
	harness.WantPhase(t, "S revived", mustFind(t, "S revived", tasks, s), dayplanv1.Phase_PHASE_TODO)
	if blocksCycle(tasks) {
		t.Errorf("the Blocks links shown close a cycle")
	}
}

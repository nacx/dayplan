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

package deviceundo_test

import (
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: a winning remote write on T drops the client's step renaming T: the first Undo reverts
// the later, unrelated rename of U, the second changes nothing, and T keeps the remote status and
// the local rename.
func TestAC1_RemoteTaskChangeDropsTheUndoStep(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	u := harness.Add(t, c, seed, "U", nil).GetId()
	marker := newMarker(t, c)
	harness.SetTitle(t, c, client, tk, "T renamed")
	harness.SetTitle(t, c, client, u, "U renamed")

	wantChanged(t, "fixture", apply(t, r, doneWrite(tk, stampAt(time.Minute))), taskRef(tk))

	harness.Undo(t, c, client)
	wantTitle(t, "after the first undo", c, u, "U")
	wantTitle(t, "after the first undo", c, tk, "T renamed")
	wantUndoNoop(t, "the second undo", c, client, marker)
	wantTitle(t, "after the second undo", c, tk, "T renamed")
	harness.WantPhase(t, "after the second undo", task(t, "after the second undo", c, tk), dayplanv1.Phase_PHASE_DONE)
}

// AC-2: a winning remote write on T drops the step on the client's redo stack that holds T, so
// Redo changes nothing and T keeps the remote value.
func TestAC2_RemoteChangeDropsRedoSteps(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	marker := newMarker(t, c)
	harness.SetTitle(t, c, client, tk, "T renamed")
	harness.Undo(t, c, client)
	wantTitle(t, "fixture: after the undo", c, tk, "T")

	wantChanged(t, "fixture", apply(t, r, titleWrite(tk, "Remote", stampAt(time.Minute))), taskRef(tk))

	wantRedoNoop(t, "redo", c, client, marker)
	wantTitle(t, "after the redo", c, tk, "Remote")
}

// AC-3: a remote change to a task no step holds leaves the client's steps as they are: both
// Undos revert the renames newest first and both Redos re-apply them.
func TestAC3_UnrelatedStepsAreUntouched(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	u := harness.Add(t, c, seed, "U", nil).GetId()
	v := harness.Add(t, c, seed, "V", nil).GetId()
	harness.SetTitle(t, c, client, tk, "T renamed")
	harness.SetTitle(t, c, client, u, "U renamed")

	wantChanged(t, "fixture", apply(t, r, titleWrite(v, "V remote", stampAt(time.Minute))), taskRef(v))

	harness.Undo(t, c, client)
	wantTitle(t, "after the first undo", c, u, "U")
	wantTitle(t, "after the first undo", c, tk, "T renamed")
	harness.Undo(t, c, client)
	wantTitle(t, "after the second undo", c, tk, "T")
	harness.Redo(t, c, client)
	wantTitle(t, "after the first redo", c, tk, "T renamed")
	wantTitle(t, "after the first redo", c, u, "U")
	harness.Redo(t, c, client)
	wantTitle(t, "after the second redo", c, u, "U renamed")
	wantTitle(t, "after the second redo", c, v, "V remote")
}

// AC-4: a remote change to T2 drops the step completing T1 (which completed its subtask T2, so it
// holds both) and, since that step holds T1, the earlier step renaming T1 too. The unrelated steps
// renaming W and U still undo, newest first, and then nothing is left. T1 keeps its rename and its
// completion, and T2 stays its done subtask with the remote change.
func TestAC4_StepsSharingAnEntityWithADroppedStepAreDropped(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	w := harness.Add(t, c, seed, "W", nil).GetId()
	t1 := harness.Add(t, c, seed, "T1", nil).GetId()
	t2 := harness.AddSub(t, c, seed, "T2", t1, "").GetId()
	u := harness.Add(t, c, seed, "U", nil).GetId()
	marker := newMarker(t, c)
	harness.SetTitle(t, c, client, w, "W renamed")   // step 1
	harness.SetTitle(t, c, client, t1, "T1 renamed") // step 2
	harness.Complete(t, c, client, t1)               // step 3: completes T2 too
	harness.SetTitle(t, c, client, u, "U renamed")   // step 4

	wantChanged(t, "fixture", apply(t, r, titleWrite(t2, "T2 remote", stampAt(time.Minute))), taskRef(t2))

	harness.Undo(t, c, client)
	wantTitle(t, "after the first undo", c, u, "U")
	wantTitle(t, "after the first undo", c, w, "W renamed")
	harness.Undo(t, c, client)
	wantTitle(t, "after the second undo", c, w, "W")
	wantUndoNoop(t, "the third undo", c, client, marker)

	tasks := view(t, c)
	t1Now := mustFind(t, "at the end", tasks, t1)
	if t1Now.GetTitle() != "T1 renamed" || t1Now.GetPhase() != dayplanv1.Phase_PHASE_DONE {
		t.Errorf("at the end: T1 is titled %q in phase %v, want %q done", t1Now.GetTitle(), t1Now.GetPhase(), "T1 renamed")
	}
	t2Now := mustFind(t, "at the end", tasks, t2)
	if t2Now.GetParentId() != t1 || t2Now.GetTitle() != "T2 remote" || t2Now.GetPhase() != dayplanv1.Phase_PHASE_DONE {
		t.Errorf("at the end: T2 has parent %q, title %q and phase %v, want parent %q (T1), title %q, done", t2Now.GetParentId(), t2Now.GetTitle(), t2Now.GetPhase(), t1, "T2 remote")
	}
}

// AC-5: remote writes for T that lose the merge (an older stamp, or the stored write again)
// change nothing, so they drop nothing: the client's Undo still reverts its rename of T.
func TestAC5_LosingRemoteWriteDropsNothing(t *testing.T) {
	for _, tt := range []struct {
		name  string
		write func(r *harness.Replica, id string) core.GroupWrite
	}{
		{"older stamp", func(_ *harness.Replica, id string) core.GroupWrite {
			return titleWrite(id, "Remote", stampAt(-time.Hour))
		}},
		{"the stored write again", func(r *harness.Replica, id string) core.GroupWrite {
			return register(t, "fixture", r, domain.EntityTask, id, domain.GroupTitle)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newReplica(t)
			c := r.Client()
			tk := harness.Add(t, c, seed, "T", nil).GetId()
			harness.SetTitle(t, c, client, tk, "T renamed")

			if res := apply(t, r, tt.write(r, tk)); len(res.Changed) != 0 {
				t.Fatalf("fixture: the losing write changed %v, want nothing", res.Changed)
			}

			harness.Undo(t, c, client)
			wantTitle(t, "after the undo", c, tk, "T")
		})
	}
}

// AC-6: a winning remote title write carrying the value T already has still changes T's
// register, so it drops the client's step renaming T: Undo changes nothing.
func TestAC6_SameValueWinningWriteDropsTheStep(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "a", nil).GetId()
	marker := newMarker(t, c)
	harness.SetTitle(t, c, client, tk, "b")

	wantChanged(t, "fixture", apply(t, r, titleWrite(tk, "b", stampAt(time.Minute))), taskRef(tk))

	wantUndoNoop(t, "undo", c, client, marker)
	wantTitle(t, "after the undo", c, tk, "b")
}

// AC-7: a remote link closing a blocks cycle changes only that link's register. The newest link
// of the cycle (B blocks A, made locally after the remote write's stamp) is then ignored on read,
// so A's visible blocked state moves only through normalization: the client's step renaming A
// (holding A's task values only) is kept and Undo reverts it.
//
// The spec's nesting scenario (A a subtask of B, B nested under X remotely) can't be run as
// written: the kept step's whole before value nests A under B, which is a subtask after the
// merge, so the Undo fails with FAILED_PRECONDITION. See README.md.
func TestAC7_NormalizationOnlyChangesDropNothing(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	a := harness.Add(t, c, seed, "A", nil).GetId()
	b := harness.Add(t, c, seed, "B", nil).GetId()
	x := harness.Add(t, c, seed, "C", nil).GetId()
	r.Clock.Set(harness.Now.Add(2 * time.Minute))
	harness.Link(t, c, seed, b, x, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // C blocks B
	harness.Link(t, c, seed, a, b, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // B blocks A (the newest)
	harness.WantBlocked(t, "fixture: before the merge", task(t, "fixture", c, a), true)
	harness.SetTitle(t, c, client, a, "A renamed")

	closing := domain.Link{Prereq: domain.ID(a), Dependent: domain.ID(x), Kind: domain.LinkBlocks} // A blocks C
	res := apply(t, r, linkWrite(closing, true, stampAt(time.Minute)))
	wantChanged(t, "fixture", res, core.EntityRef{Entity: domain.EntityLink, ID: domain.PairID(domain.PairOf(closing.Prereq, closing.Dependent))})
	for _, ch := range res.Changed {
		if ch.Entity == domain.EntityTask {
			t.Fatalf("fixture: the batch changed task registers (changed %v)", res.Changed)
		}
	}
	harness.WantBlocked(t, "fixture: after the merge (B blocks A is ignored)", task(t, "fixture", c, a), false)

	harness.Undo(t, c, client)
	wantTitle(t, "after the undo", c, a, "A")
}

// AC-9: a remote change to T drops the steps holding T in every client's history on the
// replica: C1's only step is gone, and C2 still undoes its later rename of U and then nothing.
func TestAC9_EveryClientOnTheReplica(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	u := harness.Add(t, c, seed, "U", nil).GetId()
	marker := newMarker(t, c)
	harness.SetTitle(t, c, client, tk, "T by C1")
	harness.SetTitle(t, c, client2, tk, "T by C2")
	harness.SetTitle(t, c, client2, u, "U by C2")

	wantChanged(t, "fixture", apply(t, r, doneWrite(tk, stampAt(time.Minute))), taskRef(tk))

	wantUndoNoop(t, "C1's undo", c, client, marker)
	harness.Undo(t, c, client2)
	wantTitle(t, "after C2's first undo", c, u, "U")
	wantTitle(t, "after C2's first undo", c, tk, "T by C2")
	wantUndoNoop(t, "C2's second undo", c, client2, marker)
	wantTitle(t, "at the end", c, tk, "T by C2")
}

// AC-10: a remote write to T in the middle of the client's notes edit session drops the
// session's step, so the next edit in the same session starts a new step: Undo restores the
// notes the remote write left, and a second Undo changes nothing.
func TestAC10_NoCoalescingIntoADroppedStep(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	marker := newMarker(t, c)
	const session = "notes-session"
	setNotesIn(t, c, client, tk, "n", session)
	setNotesIn(t, c, client, tk, "no", session)

	wantChanged(t, "fixture", apply(t, r, notesWrite(tk, "remote notes", stampAt(time.Minute))), taskRef(tk))
	wantNotes(t, "fixture: after the merge", c, tk, "remote notes")
	setNotesIn(t, c, client, tk, "remote notes, edited", session)

	harness.Undo(t, c, client)
	wantNotes(t, "after the first undo", c, tk, "remote notes")
	wantUndoNoop(t, "the second undo", c, client, marker)
	wantNotes(t, "at the end", c, tk, "remote notes")
}

// AC-11: remote writes never become undo steps: after a batch that changes a task and creates
// another, a fresh client's Undo and Redo change nothing.
func TestAC11_RemoteWritesNeverBecomeSteps(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil).GetId()
	marker := newMarker(t, c)
	const n = "11111111-1111-4111-8111-111111111111"
	s := stampAt(time.Minute)
	res := apply(t, r,
		titleWrite(tk, "T remote", s),
		taskWrite(n, domain.GroupAlive, domain.Task{CreatedAt: harness.Now}, s),
		positionWrite(n, today, "", "V", s),
		titleWrite(n, "N remote", s),
	)
	wantChanged(t, "fixture", res, taskRef(tk))
	wantTitle(t, "fixture: after the merge", c, n, "N remote")

	wantUndoNoop(t, "undo", c, client, marker)
	wantRedoNoop(t, "redo", c, client, marker)
}

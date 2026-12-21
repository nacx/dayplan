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

package androidediting_test

import (
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-12: the phone completed Q, then deleted parent P (two subtasks, one in progress with high
// priority); its guarded undo of the delete's revision brings back P and both subtasks exactly
// as they were, in their place, and Q stays completed. Undoing at that revision again now names
// a step that isn't the newest (Q's completion is), so it fails and changes nothing.
func TestAC12_UndoAtRestoresExactlyTheDeletedTask(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	q := harness.Add(t, c, seed, "Q", nil).GetId()
	p := harness.Add(t, c, seed, "P", nil).GetId()
	s1 := harness.AddSub(t, c, seed, "S1", p, "").GetId()
	s2 := harness.AddSub(t, c, seed, "S2", p, s1).GetId()
	harness.Start(t, c, seed, s2)
	harness.SetPriority(t, c, seed, s2, dayplanv1.Priority_PRIORITY_HIGH)
	x := harness.Add(t, c, seed, "X", nil).GetId()
	marker := newMarker(t, c)
	harness.Complete(t, c, phone, q)
	before := view(t, c)

	del := harness.Remove(t, c, phone, p)
	wantGone(t, "fixture: after the delete", c, p, s1, s2)

	res := harness.UndoAt(t, c, phone, del.GetRevision())
	if res.GetRevision() <= del.GetRevision() {
		t.Errorf("the undo answered revision %d, want past the delete's %d", res.GetRevision(), del.GetRevision())
	}
	wantSameView(t, "after the undo", view(t, c), before)
	harness.WantPhase(t, "after the undo", find(view(t, c), q), dayplanv1.Phase_PHASE_DONE)
	if find(view(t, c), x) == nil {
		t.Errorf("after the undo: X is gone")
	}

	wantRejectedNoop(t, "undo at the delete's revision again", c, marker, del.GetRevision())
	harness.WantPhase(t, "after the second undo", find(view(t, c), q), dayplanv1.Phase_PHASE_DONE)
}

// AC-12: a guarded undo whose revision doesn't name the phone's newest step fails with
// FAILED_PRECONDITION and changes nothing: with no step at all, after a later command, and with a
// revision the delete never had. A failed guarded undo keeps the steps: an unguarded Undo then
// reverts the later command, and the guarded undo of the delete restores it.
func TestAC12_UndoAtOfAnotherStepChangesNothing(t *testing.T) {
	t.Run("no step", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		marker := newMarker(t, c)
		harness.Add(t, c, seed, "T", nil)
		wantRejectedNoop(t, "undo with no history", c, marker, revision(t, c))
	})

	t.Run("a later command", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		p := harness.Add(t, c, seed, "P", nil).GetId()
		harness.AddSub(t, c, seed, "S", p, "")
		x := harness.Add(t, c, seed, "X", nil).GetId()
		marker := newMarker(t, c)
		del := harness.Remove(t, c, phone, p)
		harness.SetPriority(t, c, phone, x, dayplanv1.Priority_PRIORITY_HIGH)

		wantRejectedNoop(t, "undo at the delete's revision after a later command", c, marker, del.GetRevision())
		wantGone(t, "after the failed undo", c, p)

		harness.Undo(t, c, phone)
		if got := find(view(t, c), x).GetPriority(); got != dayplanv1.Priority_PRIORITY_UNSPECIFIED {
			t.Errorf("the unguarded undo after the failed one left X at priority %v, want it reverted (the step was kept)", got)
		}
		harness.UndoAt(t, c, phone, del.GetRevision())
		if find(view(t, c), p) == nil {
			t.Errorf("the guarded undo of the delete, once it is the newest step again, didn't bring P back")
		}
	})

	t.Run("a revision the delete never had", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		p := harness.Add(t, c, seed, "P", nil).GetId()
		marker := newMarker(t, c)
		del := harness.Remove(t, c, phone, p)

		wantRejectedNoop(t, "undo at an older revision", c, marker, del.GetRevision()-1)
		wantGone(t, "after the failed undo", c, p)
		harness.UndoAt(t, c, phone, del.GetRevision())
		if find(view(t, c), p) == nil {
			t.Errorf("the guarded undo at the delete's own revision didn't bring P back")
		}
	})
}

// AC-13: the phone renamed U, then deleted T (with a subtask); a synced change from another
// device to T is applied before the snackbar's Undo; the guarded undo of the delete then fails
// with FAILED_PRECONDITION and changes nothing: T stays deleted and U keeps its rename. A synced
// change to an unrelated task V doesn't stop the undo.
func TestAC13_UndoAtAfterARemoteChangeChangesNothing(t *testing.T) {
	t.Run("a change to the deleted task", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		sub := harness.AddSub(t, c, seed, "T sub", tk, "").GetId()
		u := harness.Add(t, c, seed, "U", nil).GetId()
		marker := newMarker(t, c)
		harness.SetTitle(t, c, phone, u, "U renamed")
		del := harness.Remove(t, c, phone, tk)

		applyRemote(t, r, tk, titleWrite(tk, "T remote", stampAt(time.Minute)))

		wantRejectedNoop(t, "undo after the synced change", c, marker, del.GetRevision())
		wantGone(t, "after the failed undo", c, tk, sub)
		if got := find(view(t, c), u).GetTitle(); got != "U renamed" {
			t.Errorf("after the failed undo: U is titled %q, want %q (no other step undone)", got, "U renamed")
		}
	})

	t.Run("a change to another task", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		v := harness.Add(t, c, seed, "V", nil).GetId()
		del := harness.Remove(t, c, phone, tk)

		applyRemote(t, r, v, titleWrite(v, "V remote", stampAt(time.Minute)))

		harness.UndoAt(t, c, phone, del.GetRevision())
		if find(view(t, c), tk) == nil {
			t.Errorf("a synced change to another task stopped the undo of T's delete")
		}
	})
}

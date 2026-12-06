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

package priority_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// In these tests clientB sets up the tasks, so clientA's undo history holds only the steps under
// test.

// AC-4: a task at LOW set to HIGH by client A is LOW after A's Undo and HIGH again after A's Redo.
func TestAC4_UndoAndRedoPriorityChange(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientB, "Task", nil)
	harness.SetPriority(t, c, clientB, task.GetId(), low)
	set := harness.SetPriority(t, c, clientA, task.GetId(), high)
	w := harness.Watch(t, c)

	u := harness.Undo(t, c, clientA)
	if got := priorityOf(t, c, task.GetId()); got != low {
		t.Errorf("after undo: priority = %v, want %v", got, low)
	}
	if u.GetRevision() <= set.GetRevision() {
		t.Errorf("undo revision = %d, want after %d", u.GetRevision(), set.GetRevision())
	}
	if got := harness.Upserted(w.At(t, u.GetRevision()), task.GetId()); got.GetPriority() != low {
		t.Errorf("undo event task = %v, want priority %v", got, low)
	}

	r := harness.Redo(t, c, clientA)
	if got := priorityOf(t, c, task.GetId()); got != high {
		t.Errorf("after redo: priority = %v, want %v", got, high)
	}
	if got := harness.Upserted(w.At(t, r.GetRevision()), task.GetId()); got.GetPriority() != high {
		t.Errorf("redo event task = %v, want priority %v", got, high)
	}
}

// AC-5: consecutive priority changes to one task undo as one step; a change to another task or any other action in between starts a new step.
func TestAC5_ConsecutiveChangesUndoTogether(t *testing.T) {
	t.Run("a run on one task is one step", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, clientB, "Task", nil)

		harness.SetPriority(t, c, clientA, task.GetId(), low)
		harness.SetPriority(t, c, clientA, task.GetId(), medium)
		harness.SetPriority(t, c, clientA, task.GetId(), high)
		harness.Undo(t, c, clientA)

		if got := priorityOf(t, c, task.GetId()); got != none {
			t.Errorf("after one undo: priority = %v, want %v (before the run)", got, none)
		}
		if res := harness.Undo(t, c, clientA); len(res.GetUpserted()) != 0 || len(res.GetRemovedIds()) != 0 {
			t.Errorf("second undo = %v, want nothing left to undo", res)
		}
		harness.Redo(t, c, clientA) // the first undo's step, after the empty second undo
		if got := priorityOf(t, c, task.GetId()); got != high {
			t.Errorf("after redo: priority = %v, want %v (the end of the run)", got, high)
		}
	})

	t.Run("a no-op inside the run does not split it", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, clientB, "Task", nil)

		harness.SetPriority(t, c, clientA, task.GetId(), low)
		harness.SetPriority(t, c, clientA, task.GetId(), low) // no-op
		harness.SetPriority(t, c, clientA, task.GetId(), high)
		harness.Undo(t, c, clientA)

		if got := priorityOf(t, c, task.GetId()); got != none {
			t.Errorf("after one undo: priority = %v, want %v (before the run)", got, none)
		}
	})

	t.Run("a change to another task splits the run", func(t *testing.T) {
		c := harness.NewClient(t)
		t1 := harness.Add(t, c, clientB, "T1", nil)
		t2 := harness.Add(t, c, clientB, "T2", nil)

		harness.SetPriority(t, c, clientA, t1.GetId(), low)
		harness.SetPriority(t, c, clientA, t2.GetId(), low)
		harness.SetPriority(t, c, clientA, t1.GetId(), medium)
		harness.Undo(t, c, clientA)

		if got := priorityOf(t, c, t1.GetId()); got != low {
			t.Errorf("T1 after one undo = %v, want %v (only the last T1 change undone)", got, low)
		}
		if got := priorityOf(t, c, t2.GetId()); got != low {
			t.Errorf("T2 after one undo = %v, want %v (untouched)", got, low)
		}
	})

	t.Run("another action splits the run", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, clientB, "Task", nil)
		other := harness.Add(t, c, clientB, "Other", nil)

		harness.SetPriority(t, c, clientA, task.GetId(), low)
		harness.Complete(t, c, clientA, other.GetId())
		harness.SetPriority(t, c, clientA, task.GetId(), medium)
		harness.Undo(t, c, clientA)

		if got := priorityOf(t, c, task.GetId()); got != low {
			t.Errorf("after one undo: priority = %v, want %v (only the change after the other action)", got, low)
		}
		if got := harness.TodayList(t, c).Find(other.GetId()); got.GetCompletedAt() == nil {
			t.Errorf("the other action was undone too: %v", got)
		}
	})

	t.Run("undo and redo end the run", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, clientB, "Task", nil)

		harness.SetPriority(t, c, clientA, task.GetId(), low)
		harness.SetPriority(t, c, clientA, task.GetId(), medium)
		harness.Undo(t, c, clientA)
		harness.Redo(t, c, clientA)
		harness.SetPriority(t, c, clientA, task.GetId(), high)
		harness.Undo(t, c, clientA)

		if got := priorityOf(t, c, task.GetId()); got != medium {
			t.Errorf("after one undo: priority = %v, want %v (the change after the redo is its own step)", got, medium)
		}
	})
}

// AC-6: SetPriority with the priority a task already has changes nothing, publishes no change event and records no undo step.
func TestAC6_SamePriorityIsNoOp(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, clientB, "Task", nil)
	other := harness.Add(t, c, clientB, "Other", nil)
	harness.SetPriority(t, c, clientA, task.GetId(), medium)
	harness.Complete(t, c, clientA, other.GetId()) // the previous action of A
	before := harness.TodayList(t, c)
	w := harness.Watch(t, c)

	res := harness.SetPriority(t, c, clientA, task.GetId(), medium)

	if res.GetRevision() != before.Revision {
		t.Errorf("no-op revision = %d, want unchanged %d", res.GetRevision(), before.Revision)
	}
	if got, want := res.GetTask(), before.Find(task.GetId()); !proto.Equal(got, want) {
		t.Errorf("no-op response task = %v, want unchanged %v", got, want)
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("the no-op changed the list:\nbefore %v\nafter  %v", before, after)
	}

	// The next event on the stream is a later real change, not the no-op.
	marker := harness.SetNotes(t, c, clientB, other.GetId(), "marker").GetTask()
	if ev := w.Next(t); ev.GetOriginClientId() != clientB || harness.Upserted(ev, other.GetId()) == nil {
		t.Errorf("first event after the no-op = %v, want clientB's marker change %v", ev, marker)
	}

	// A's Undo undoes the previous action (the complete), not the no-op.
	harness.Undo(t, c, clientA)
	snap := harness.TodayList(t, c)
	if got := snap.Find(other.GetId()); got.GetCompletedAt() != nil {
		t.Errorf("after undo: other task = %v, want the complete undone", got)
	}
	if got := snap.Find(task.GetId()).GetPriority(); got != medium {
		t.Errorf("after undo: priority = %v, want %v", got, medium)
	}
}

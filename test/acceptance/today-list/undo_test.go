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

package todaylist_test

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// fixture is three tasks for today made by clientB, so clientA starts with no history. The
// middle one (target) has notes, so every intent has a prior state worth restoring.
type fixture struct {
	first, target, last *dayplanv1.Task
}

func newFixture(t *testing.T, c dayplanv1connect.PlannerServiceClient) fixture {
	t.Helper()
	f := fixture{
		first:  harness.Add(t, c, clientB, "First", nil),
		target: harness.Add(t, c, clientB, "Target", nil),
		last:   harness.Add(t, c, clientB, "Last", nil),
	}
	f.target = harness.SetNotes(t, c, clientB, f.target.GetId(), "old notes").GetTask()
	return f
}

// intent is one undoable user intent performed by clientA.
type intent struct {
	name string
	// setup prepares the planner (as clientB) before the intent; optional.
	setup func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture)
	// do performs the intent as clientA and returns the id of the task it acts on and the
	// revision after it.
	do func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64)
	// adds is true when the intent creates the task (undo removes it).
	adds bool
}

// intents are every undoable intent of the spec: add, title update, notes update, complete,
// uncomplete and delete.
var intents = []intent{
	{
		name: "add",
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, _ fixture) (string, uint64) {
			task := harness.Add(t, c, clientA, "New", nil)
			return task.GetId(), harness.TodayList(t, c).Revision
		},
		adds: true,
	},
	{
		name: "title update",
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64) {
			return f.target.GetId(), harness.SetTitle(t, c, clientA, f.target.GetId(), "Renamed").GetRevision()
		},
	},
	{
		name: "notes update",
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64) {
			return f.target.GetId(), harness.SetNotes(t, c, clientA, f.target.GetId(), "new notes").GetRevision()
		},
	},
	{
		name: "complete",
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64) {
			return f.target.GetId(), harness.Complete(t, c, clientA, f.target.GetId()).GetRevision()
		},
	},
	{
		name: "uncomplete",
		setup: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) {
			harness.Complete(t, c, clientB, f.target.GetId())
		},
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64) {
			return f.target.GetId(), harness.Uncomplete(t, c, clientA, f.target.GetId()).GetRevision()
		},
	},
	{
		name: "delete",
		do: func(t *testing.T, c dayplanv1connect.PlannerServiceClient, f fixture) (string, uint64) {
			return f.target.GetId(), harness.Remove(t, c, clientA, f.target.GetId()).GetRevision()
		},
	},
}

// AC-7: undo returns the task exactly to its state before each intent and publishes a change event.
func TestAC7_UndoEachIntent(t *testing.T) {
	for _, in := range intents {
		t.Run(in.name, func(t *testing.T) {
			c := harness.NewClient(t)
			f := newFixture(t, c)
			if in.setup != nil {
				in.setup(t, c, f)
			}
			before := harness.TodayList(t, c)
			id, rev := in.do(t, c, f)
			if after := harness.TodayList(t, c); after.SameTasks(before) {
				t.Fatalf("the intent changed nothing: %v", after.Tasks)
			}
			w := harness.Watch(t, c)

			res := harness.Undo(t, c, clientA)

			restored := harness.TodayList(t, c)
			if !restored.SameTasks(before) {
				t.Errorf("after undo the list is not its prior state:\nwant %v\ngot  %v", before.Tasks, restored.Tasks)
			}
			if res.GetRevision() <= rev {
				t.Errorf("undo revision = %d, want after the intent's %d", res.GetRevision(), rev)
			}
			ev := w.At(t, res.GetRevision())
			if ev.GetOriginClientId() != clientA {
				t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), clientA)
			}
			if in.adds {
				if restored.Find(id) != nil {
					t.Errorf("undone add: task %s still present", id)
				}
				if !slices.Contains(ev.GetRemovedIds(), id) || !slices.Contains(res.GetRemovedIds(), id) {
					t.Errorf("undone add: event %v / response %v, want %s removed", ev, res, id)
				}
				return
			}
			want := before.Find(id)
			if got := harness.Upserted(ev, id); !proto.Equal(got, want) {
				t.Errorf("event task = %v, want the prior state %v", got, want)
			}
			if got := harness.Upserted(res, id); !proto.Equal(got, want) {
				t.Errorf("undo response task = %v, want the prior state %v", got, want)
			}
		})
	}
}

// AC-8: redo re-applies an undone step, and a new intent after an undo leaves nothing to redo.
func TestAC8_Redo(t *testing.T) {
	for _, in := range intents {
		t.Run(in.name, func(t *testing.T) {
			c := harness.NewClient(t)
			f := newFixture(t, c)
			if in.setup != nil {
				in.setup(t, c, f)
			}
			_, _ = in.do(t, c, f)
			applied := harness.TodayList(t, c)
			undone := harness.Undo(t, c, clientA)
			w := harness.Watch(t, c)

			res := harness.Redo(t, c, clientA)

			if got := harness.TodayList(t, c); !got.SameTasks(applied) {
				t.Errorf("after redo the list is not the re-applied state:\nwant %v\ngot  %v", applied.Tasks, got.Tasks)
			}
			if res.GetRevision() <= undone.GetRevision() {
				t.Errorf("redo revision = %d, want after the undo's %d", res.GetRevision(), undone.GetRevision())
			}
			if ev := w.At(t, res.GetRevision()); ev.GetOriginClientId() != clientA {
				t.Errorf("event origin = %q, want %q", ev.GetOriginClientId(), clientA)
			}
		})
	}

	t.Run("new intent clears redo", func(t *testing.T) {
		c := harness.NewClient(t)
		f := newFixture(t, c)
		harness.SetTitle(t, c, clientA, f.target.GetId(), "Renamed")
		harness.Undo(t, c, clientA)
		harness.Complete(t, c, clientA, f.first.GetId())
		before := harness.TodayList(t, c)

		res := harness.Redo(t, c, clientA)

		if res.GetRevision() != before.Revision || len(res.GetUpserted()) != 0 || len(res.GetRemovedIds()) != 0 {
			t.Errorf("redo after a new intent = %v, want nothing redone at revision %d", res, before.Revision)
		}
		if after := harness.TodayList(t, c); !after.Equal(before) {
			t.Errorf("redo after a new intent changed the list:\nbefore %v\nafter  %v", before, after)
		}
		if got := harness.TodayList(t, c).Find(f.target.GetId()).GetTitle(); got != "Target" {
			t.Errorf("title = %q, want the undone title %q to stay", got, "Target")
		}
	})
}

// AC-9: undo reverts only the calling client's changes, newest first.
func TestAC9_UndoPerClientOrdered(t *testing.T) {
	c := harness.NewClient(t)
	a1 := harness.Add(t, c, clientA, "A1", nil)
	harness.SetTitle(t, c, clientA, a1.GetId(), "A1 edited")
	b1 := harness.Add(t, c, clientB, "B1", nil)
	b1Before := harness.TodayList(t, c).Find(b1.GetId())

	// First undo by A: its newest change (the title edit) only.
	res := harness.Undo(t, c, clientA)
	snap := harness.TodayList(t, c)
	if got := snap.Find(a1.GetId()); !proto.Equal(got, a1) {
		t.Errorf("after A's first undo: A1 = %v, want %v", got, a1)
	}
	if got := snap.Find(b1.GetId()); !proto.Equal(got, b1Before) {
		t.Errorf("after A's first undo: B's task = %v, want untouched %v", got, b1Before)
	}
	if harness.Upserted(res, b1.GetId()) != nil || slices.Contains(res.GetRemovedIds(), b1.GetId()) {
		t.Errorf("A's undo touched B's task: %v", res)
	}

	// Second undo by A: the add.
	harness.Undo(t, c, clientA)
	snap = harness.TodayList(t, c)
	if snap.Find(a1.GetId()) != nil {
		t.Errorf("after A's second undo: A1 still present")
	}
	if got := snap.Find(b1.GetId()); !proto.Equal(got, b1Before) {
		t.Errorf("after A's second undo: B's task = %v, want untouched %v", got, b1Before)
	}

	// A has nothing left; B's own history is intact.
	if res := harness.Undo(t, c, clientA); len(res.GetUpserted()) != 0 || len(res.GetRemovedIds()) != 0 {
		t.Errorf("A's third undo = %v, want nothing undone", res)
	}
	if res := harness.Undo(t, c, clientB); !slices.Contains(res.GetRemovedIds(), b1.GetId()) {
		t.Errorf("B's undo = %v, want B1 removed", res)
	}
	if snap := harness.TodayList(t, c); len(snap.Tasks) != 0 {
		t.Errorf("after all undos the list = %v, want empty", snap.Tasks)
	}
}

// AC-10: undo and redo with no history succeed, change nothing and publish no change event.
func TestAC10_EmptyHistory(t *testing.T) {
	c := harness.NewClient(t)
	f := newFixture(t, c) // history for clientB only
	before := harness.TodayList(t, c)
	w := harness.Watch(t, c)

	u := harness.Undo(t, c, clientA)
	if u.GetRevision() != before.Revision || len(u.GetUpserted()) != 0 || len(u.GetRemovedIds()) != 0 {
		t.Errorf("undo = %v, want nothing undone at revision %d", u, before.Revision)
	}
	r := harness.Redo(t, c, clientA)
	if r.GetRevision() != before.Revision || len(r.GetUpserted()) != 0 || len(r.GetRemovedIds()) != 0 {
		t.Errorf("redo = %v, want nothing redone at revision %d", r, before.Revision)
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("empty undo/redo changed the list:\nbefore %v\nafter  %v", before, after)
	}

	// The next event on the stream is a later real change, not the empty undo/redo.
	marker := harness.Complete(t, c, clientB, f.first.GetId())
	if ev := w.Next(t); ev.GetRevision() != marker.GetRevision() || ev.GetOriginClientId() != clientB {
		t.Errorf("first event after the empty undo/redo = %v, want the complete at revision %d", ev, marker.GetRevision())
	}
}

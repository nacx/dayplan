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

package core

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

// Task IDs for tree tests: P with subtasks S1 (open) and S2 (done), and the top-level T and Q,
// Q with the subtask R. MoveTask neighbours are client-sent, so they are canonical UUIDs.
const (
	trP  domain.ID = "0193a5b0-0000-7000-8000-000000000101"
	trS1 domain.ID = "0193a5b0-0000-7000-8000-000000000102"
	trS2 domain.ID = "0193a5b0-0000-7000-8000-000000000103"
	trT  domain.ID = "0193a5b0-0000-7000-8000-000000000104"
	trQ  domain.ID = "0193a5b0-0000-7000-8000-000000000105"
	trR  domain.ID = "0193a5b0-0000-7000-8000-000000000106"
)

// treeSeed is today's P (S1, S2), T and Q (R).
func treeSeed() []domain.Task {
	created := now.AddDate(0, 0, -3)
	task := func(id, parent domain.ID, rank string) domain.Task {
		return domain.Task{ID: id, ParentID: parent, Day: today, Rank: rank, Title: string(id), CreatedAt: created, UpdatedAt: created}
	}
	return []domain.Task{
		task(trP, "", "V"), task(trS1, trP, "V"), task(trS2, trP, "l").Complete(created),
		task(trT, "", "l"),
		task(trQ, "", "s"), task(trR, trQ, "V"),
	}
}

// applyStep applies st as a command of client (recorded, widened by tree), as the commands
// that set a parent do: it seeds structural changes that have no command yet.
func applyStep(t *testing.T, s *Service, client ClientID, st step) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.apply(context.Background(), client, st, true); err != nil {
		t.Fatal(err)
	}
}

// nestStep is the step that makes id a subtask of parent, at the end of its children.
func nestStep(s *Service, id, parent domain.ID) step {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, p := s.tasks[id], s.tasks[parent]
	t := old.NestUnder(p, s.lastRank(p.Day, p.ID)+"x", now)
	return change(id, &old, &t)
}

// unnestStep is the step that makes the subtask id top level, keeping its rank.
func unnestStep(s *Service, id domain.ID) step {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.tasks[id]
	t := old.Unnest(old.Rank, now)
	return change(id, &old, &t)
}

func TestTreeDelete(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(treeSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	events := s.Subscribe(ctx)
	<-events // baseline

	// Deleting a parent removes its subtree in one step.
	ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: trP})
	if err != nil {
		t.Fatal(err)
	}
	if want := []domain.ID{trP, trS1, trS2}; !slices.Equal(ev.Removed, want) || len(ev.Upserted) != 0 {
		t.Errorf("event = %+v, want %v removed", ev, want)
	}
	if got := <-events; !slices.Equal(got.Removed, ev.Removed) {
		t.Errorf("published removed = %v, want %v", got.Removed, ev.Removed)
	}
	afterDelete := maps.Clone(before)
	for _, id := range ev.Removed {
		delete(afterDelete, id)
	}
	assertTasks(t, s, store, afterDelete)

	// Undo brings the whole subtree back, redo removes it again.
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, afterDelete)

	// Deleting a subtask removes only it.
	ev, err = s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: trR})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ev.Removed, []domain.ID{trR}) {
		t.Errorf("removed = %v, want only R", ev.Removed)
	}
	if _, ok := s.tasks[trQ]; !ok {
		t.Error("deleting a subtask deleted its parent")
	}
}

func TestTreeMoveCarriesChildren(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(treeSeed()...)
	s := newService(t, store)
	before := maps.Clone(store.tasks)
	tomorrow := today.AddDays(1)

	res, err := s.MoveTask(ctx, MoveTask{Client: "c1", ID: trP, Day: tomorrow})
	if err != nil {
		t.Fatal(err)
	}
	var got []domain.ID
	for _, u := range res.Change.Upserted {
		got = append(got, u.ID)
		if u.Day != tomorrow || u.Rank != before[u.ID].Rank || u.Phase != before[u.ID].Phase {
			t.Errorf("%s = %+v, want on %s with its rank and phase", u.ID, u, tomorrow)
		}
	}
	if want := []domain.ID{trP, trS1, trS2}; !slices.Equal(got, want) {
		t.Errorf("Change.Upserted = %v, want %v", got, want)
	}
	if res.Task.ID != trP || res.Change.Revision != res.Revision {
		t.Errorf("result = %+v, want P with its change at the same revision", res)
	}
	for _, id := range []domain.ID{trS1, trS2} {
		if store.tasks[id].Day != tomorrow {
			t.Errorf("stored %s on %s, want %s", id, store.tasks[id].Day, tomorrow)
		}
	}

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
}

// A merged move run whose moves carry the children at different moves undoes and redoes the
// union of the tasks they touched (ADR 0019 amends ADR 0013).
func TestTreeMoveRunIsOneStep(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(treeSeed()...)
	s := newService(t, store)
	tomorrow := today.AddDays(1)
	if _, err := s.MoveTask(ctx, MoveTask{Client: "other", ID: trT, Day: tomorrow}); err != nil {
		t.Fatal(err)
	}
	before := maps.Clone(store.tasks)
	move := func(cmd MoveTask) {
		t.Helper()
		cmd.Client, cmd.ID, cmd.Session = "c1", trP, "run"
		if _, err := s.MoveTask(ctx, cmd); err != nil {
			t.Fatal(err)
		}
	}
	move(MoveTask{Day: tomorrow, After: trT}) // across a day: P with S1 and S2
	move(MoveTask{Before: trT})               // a reorder on tomorrow: P alone
	move(MoveTask{Before: trT})               // already there: no step
	after := maps.Clone(store.tasks)

	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, before)
	if ev, err := s.Undo(ctx, "c1"); err != nil || len(ev.Upserted)+len(ev.Removed) != 0 {
		t.Errorf("second undo = %+v, %v, want the run undone as one step", ev, err)
	}
	if _, err := s.Redo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	assertTasks(t, s, store, after)
}

func TestTreeIsIdempotent(t *testing.T) {
	s := newService(t, newMemStore(treeSeed()...))
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.tasks[trP]
	moved := p.MoveTo(today.AddDays(1), p.Rank, now)
	for name, st := range map[string]step{
		"delete": change(trP, &p, nil),
		"move":   change(trP, &p, &moved),
	} {
		once := s.tree(st, now)
		if len(once.after) != 3 {
			t.Errorf("%s: widened to %d tasks, want 3", name, len(once.after))
		}
		if twice := s.tree(once, now); !reflect.DeepEqual(twice, once) {
			t.Errorf("%s: tree is not idempotent: %+v, then %+v", name, once, twice)
		}
		if len(st.after) != 1 {
			t.Errorf("%s: tree changed the step it was given", name)
		}
	}
}

// checkTree rejects a step that would break the tree, whoever applies it; the table applies
// steps as an undo does, without tree widening them first.
func TestCheckTreeRules(t *testing.T) {
	tests := []struct {
		name string
		step func(s *Service) step
		ok   bool
	}{
		{"nest under a top-level task", func(s *Service) step { return nestStep(s, trT, trP) }, true},
		{"nest under a subtask", func(s *Service) step { return nestStep(s, trT, trS1) }, false},
		{"nest a task that has subtasks", func(s *Service) step { return nestStep(s, trQ, trP) }, false},
		{"a subtask on another day", func(s *Service) step {
			old := s.tasks[trS1]
			moved := old.MoveTo(today.AddDays(1), old.Rank, now)
			return change(trS1, &old, &moved)
		}, false},
		{"a parent on another day without its children", func(s *Service) step {
			old := s.tasks[trP]
			moved := old.MoveTo(today.AddDays(1), old.Rank, now)
			return change(trP, &old, &moved)
		}, false},
		{"a parent removed without its children", func(s *Service) step {
			old := s.tasks[trP]
			return change(trP, &old, nil)
		}, false},
		{"a subtask under a removed parent", func(s *Service) step {
			old := s.tasks[trQ]
			st := change(trQ, &old, nil)
			r := s.tasks[trR]
			st.before[trR], st.after[trR] = &r, &r
			return st
		}, false},
		{"a new subtask under an unknown parent", func(*Service) step {
			return change("new", nil, &domain.Task{ID: "new", ParentID: "unknown", Day: today, Rank: "z"})
		}, false},
		{"a done parent with an open subtask", func(s *Service) step {
			old := s.tasks[trP]
			done := old.Complete(now)
			return change(trP, &old, &done)
		}, false},
		{"an open subtask under a done parent", func(s *Service) step {
			old := s.tasks[trS2]
			p := s.tasks[trP]
			pDone := p.Complete(now)
			reopened := old.Reopen(now)
			s1 := s.tasks[trS1]
			s1Done := s1.Complete(now)
			st := change(trP, &p, &pDone)
			st.before[trS1], st.after[trS1] = &s1, &s1Done
			st.before[trS2], st.after[trS2] = &old, &reopened
			return st
		}, false},
		{"a done parent with done subtasks", func(s *Service) step {
			p := s.tasks[trP]
			pDone := p.Complete(now)
			s1 := s.tasks[trS1]
			s1Done := s1.Complete(now)
			st := change(trP, &p, &pDone)
			st.before[trS1], st.after[trS1] = &s1, &s1Done
			return st
		}, true},
		{"a title edit of a subtask", func(s *Service) step {
			old := s.tasks[trS1]
			edited := old
			edited.Title = "edited"
			return change(trS1, &old, &edited)
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			store := newMemStore(treeSeed()...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			st := tt.step(s)
			s.mu.Lock()
			_, err := s.apply(ctx, "c1", st, false)
			s.mu.Unlock()
			if tt.ok {
				if err != nil {
					t.Fatalf("err = %v, want applied", err)
				}
				return
			}
			if !errors.Is(err, ErrPrecondition) {
				t.Fatalf("err = %v, want ErrPrecondition", err)
			}
			assertTasks(t, s, store, before)
			if s.revision != 0 {
				t.Errorf("revision = %d, want 0", s.revision)
			}
		})
	}
}

// An undo whose tree another client changed meanwhile is refused and keeps its step (the four
// cross-client interleavings of the design's risks).
func TestCheckTree(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		a     func(t *testing.T, s *Service) // client A's command, then undone
		other func(t *testing.T, s *Service) // client B's command in between
	}{
		{
			"the moved parent gained a subtask",
			func(t *testing.T, s *Service) {
				if _, err := s.MoveTask(ctx, MoveTask{Client: "a", ID: trP, Day: today.AddDays(1)}); err != nil {
					t.Fatal(err)
				}
			},
			func(t *testing.T, s *Service) { applyStep(t, s, "b", nestStep(s, trT, trP)) },
		},
		{
			"the former parent was completed",
			func(t *testing.T, s *Service) { applyStep(t, s, "a", unnestStep(s, trS1)) },
			func(t *testing.T, s *Service) {
				if _, err := s.CompleteTask(ctx, CompleteTask{Client: "b", ID: trP}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			"the former parent was deleted",
			func(t *testing.T, s *Service) { applyStep(t, s, "a", unnestStep(s, trS1)) },
			func(t *testing.T, s *Service) {
				if _, err := s.DeleteTask(ctx, DeleteTask{Client: "b", ID: trP}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			"the unnested task gained a subtask",
			func(t *testing.T, s *Service) { applyStep(t, s, "a", unnestStep(s, trS1)) },
			func(t *testing.T, s *Service) { applyStep(t, s, "b", nestStep(s, trT, trS1)) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(treeSeed()...)
			s := newService(t, store)
			tt.a(t, s)
			tt.other(t, s)
			before, rev := maps.Clone(store.tasks), s.revision
			events := s.Subscribe(ctx)
			<-events // baseline

			if _, err := s.Undo(ctx, "a"); !errors.Is(err, ErrPrecondition) {
				t.Fatalf("undo err = %v, want ErrPrecondition", err)
			}
			assertTasks(t, s, store, before)
			assertNoEvent(t, events)
			s.mu.Lock()
			h := s.history.get("a")
			kept := len(h.undo) == 1 && len(h.redo) == 0
			s.mu.Unlock()
			if !kept || s.revision != rev {
				t.Errorf("refused undo changed the history or revision: kept %v, revision %d, want %d", kept, s.revision, rev)
			}
			// B's own history is untouched: its undo still works.
			if _, err := s.Undo(ctx, "b"); err != nil {
				t.Errorf("B's undo = %v, want applied", err)
			}
		})
	}
}

// Every command reports the event it applied as its Change, and a no-op none.
func TestResultChange(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(treeSeed()...))
	res, err := s.StartTask(ctx, StartTask{Client: "c1", ID: trS1})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Change.Upserted) != 1 || res.Change.Upserted[0] != res.Task || res.Change.Revision != 1 || res.Change.Origin != "c1" {
		t.Errorf("Change = %+v, want the started task at revision 1", res.Change)
	}
	res, err = s.StartTask(ctx, StartTask{Client: "c1", ID: trS1})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Change, ChangeEvent{}) {
		t.Errorf("no-op Change = %+v, want zero", res.Change)
	}
}

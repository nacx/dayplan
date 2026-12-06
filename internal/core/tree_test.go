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

// doneTreeSeed is treeSeed with P done: S1 closed by P's completion (CompletedWithParent),
// S2 done before it.
func doneTreeSeed() []domain.Task {
	ts := treeSeed()
	at := now.AddDate(0, 0, -1)
	ts[0] = ts[0].Complete(at)
	ts[1] = ts[1].Complete(at)
	ts[1].CompletedWithParent = true
	return ts
}

// waitingTreeSeed is treeSeed with S1 waiting for review.
func waitingTreeSeed() []domain.Task {
	ts := treeSeed()
	ts[1].Phase = domain.PhaseWaitingReview
	return ts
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
	tests := []struct {
		name string
		seed []domain.Task
		step func(s *Service) step
		want int // tasks in the widened step
	}{
		{"delete", treeSeed(), func(s *Service) step {
			p := s.tasks[trP]
			return change(trP, &p, nil)
		}, 3},
		{"move", treeSeed(), func(s *Service) step {
			p := s.tasks[trP]
			moved := p.MoveTo(today.AddDays(1), p.Rank, now)
			return change(trP, &p, &moved)
		}, 3},
		{"complete", treeSeed(), func(s *Service) step {
			p := s.tasks[trP]
			done := p.Complete(now)
			return change(trP, &p, &done)
		}, 2},
		{"reopen", doneTreeSeed(), func(s *Service) step {
			p := s.tasks[trP]
			open := p.Reopen(now)
			return change(trP, &p, &open)
		}, 2},
		{"reopen a subtask", doneTreeSeed(), func(s *Service) step {
			s2 := s.tasks[trS2]
			open := s2.Reopen(now)
			return change(trS2, &s2, &open)
		}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService(t, newMemStore(tt.seed...))
			st := tt.step(s)
			s.mu.Lock()
			defer s.mu.Unlock()
			once := s.tree(st, now)
			if len(once.after) != tt.want {
				t.Errorf("widened to %d tasks, want %d", len(once.after), tt.want)
			}
			if twice := s.tree(once, now); !reflect.DeepEqual(twice, once) {
				t.Errorf("tree is not idempotent: %+v, then %+v", once, twice)
			}
			if len(st.after) != 1 {
				t.Error("tree changed the step it was given")
			}
		})
	}
}

// Completing a parent closes its open subtasks, reopening it reopens what that closed, and
// reopening a subtask reopens its done parent; each in one undo step (AC-14..17).
func TestTreeComplete(t *testing.T) {
	ctx := context.Background()
	type state struct {
		phase domain.Phase
		cwp   bool // CompletedWithParent
	}
	var (
		todo     = state{phase: domain.PhaseTodo}
		doing    = state{phase: domain.PhaseDoing}
		done     = state{phase: domain.PhaseDone}
		doneWith = state{phase: domain.PhaseDone, cwp: true}
	)
	staleFlag := func() []domain.Task { // S2 done with a flag left by an earlier completion of P
		ts := treeSeed()
		ts[2].CompletedWithParent = true
		return ts
	}
	tests := []struct {
		name     string
		seed     []domain.Task
		cmd      func(s *Service) (Result, error)
		want     map[domain.ID]state
		upserted []domain.ID
	}{
		{
			"complete a parent closes its open subtasks", treeSeed(),
			func(s *Service) (Result, error) { return s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: trP}) },
			map[domain.ID]state{trP: done, trS1: doneWith, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"complete a parent clears a stale flag", staleFlag(),
			func(s *Service) (Result, error) { return s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: trP}) },
			map[domain.ID]state{trP: done, trS1: doneWith, trS2: done},
			[]domain.ID{trP, trS1, trS2},
		},
		{
			"reopen a parent reopens what it closed", doneTreeSeed(),
			func(s *Service) (Result, error) { return s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: trP}) },
			map[domain.ID]state{trP: todo, trS1: todo, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"start a done parent reopens what it closed", doneTreeSeed(),
			func(s *Service) (Result, error) { return s.StartTask(ctx, StartTask{Client: "c1", ID: trP}) },
			map[domain.ID]state{trP: doing, trS1: todo, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"reopen a subtask reopens its parent only", doneTreeSeed(),
			func(s *Service) (Result, error) { return s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: trS2}) },
			map[domain.ID]state{trP: todo, trS1: doneWith, trS2: todo},
			[]domain.ID{trP, trS2},
		},
		{
			"reopen a subtask closed by its parent", doneTreeSeed(),
			func(s *Service) (Result, error) { return s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: trS1}) },
			map[domain.ID]state{trP: todo, trS1: todo, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"start a done subtask reopens its parent", doneTreeSeed(),
			func(s *Service) (Result, error) { return s.StartTask(ctx, StartTask{Client: "c1", ID: trS2}) },
			map[domain.ID]state{trP: todo, trS1: doneWith, trS2: doing},
			[]domain.ID{trP, trS2},
		},
		{
			"start an open subtask leaves the parent", treeSeed(),
			func(s *Service) (Result, error) { return s.StartTask(ctx, StartTask{Client: "c1", ID: trS1}) },
			map[domain.ID]state{trP: todo, trS1: doing, trS2: done},
			[]domain.ID{trS1},
		},
		{
			"set a parent to done closes a waiting subtask", waitingTreeSeed(),
			func(s *Service) (Result, error) {
				return s.SetPhase(ctx, SetPhase{Client: "c1", ID: trP, Phase: domain.PhaseDone})
			},
			map[domain.ID]state{trP: done, trS1: doneWith, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"set a done parent to waiting reopens what it closed", doneTreeSeed(),
			func(s *Service) (Result, error) {
				return s.SetPhase(ctx, SetPhase{Client: "c1", ID: trP, Phase: domain.PhaseWaitingFeedback})
			},
			map[domain.ID]state{trP: {phase: domain.PhaseWaitingFeedback}, trS1: todo, trS2: done},
			[]domain.ID{trP, trS1},
		},
		{
			"set a done subtask to waiting reopens its parent", doneTreeSeed(),
			func(s *Service) (Result, error) {
				return s.SetPhase(ctx, SetPhase{Client: "c1", ID: trS2, Phase: domain.PhaseFollowUp})
			},
			map[domain.ID]state{trP: todo, trS1: doneWith, trS2: {phase: domain.PhaseFollowUp}},
			[]domain.ID{trP, trS2},
		},
		{
			"set a waiting subtask leaves the parent", waitingTreeSeed(),
			func(s *Service) (Result, error) {
				return s.SetPhase(ctx, SetPhase{Client: "c1", ID: trS1, Phase: domain.PhaseDoing})
			},
			map[domain.ID]state{trP: todo, trS1: doing, trS2: done},
			[]domain.ID{trS1},
		},
		{
			"complete the last open subtask leaves the parent open", treeSeed(),
			func(s *Service) (Result, error) { return s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: trS1}) },
			map[domain.ID]state{trP: todo, trS1: done, trS2: done},
			[]domain.ID{trS1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(tt.seed...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			res, err := tt.cmd(s)
			if err != nil {
				t.Fatal(err)
			}
			for id, want := range tt.want {
				if got := s.tasks[id]; got.Phase != want.phase || got.CompletedWithParent != want.cwp ||
					got.Done() == got.CompletedAt.IsZero() {
					t.Errorf("%s = %+v, want %+v", id, got, want)
				}
			}
			var got []domain.ID
			for _, u := range res.Change.Upserted {
				got = append(got, u.ID)
			}
			if !slices.Equal(got, tt.upserted) {
				t.Errorf("Change.Upserted = %v, want %v", got, tt.upserted)
			}
			assertTasks(t, s, store, s.tasks)

			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, before)
		})
	}
}

// A reopen cascade restores the phase each task had when it was completed, with its note, in both
// directions (AC-13 and the parent reopened by its subtask), and undo and redo of the completion
// and of the reopen carry the note and the recorded phase.
func TestTreeReopenRestores(t *testing.T) {
	ctx := context.Background()
	seed := func() []domain.Task { // P in progress; S1 blocked with a note; S2 done.
		ts := treeSeed()
		ts[0].Phase = domain.PhaseDoing
		ts[1].Phase, ts[1].StatusNote = domain.PhaseBlocked, "legal sign-off"
		return ts
	}
	type state struct {
		phase, reopen domain.Phase
		note          string
	}
	tests := []struct {
		name   string
		reopen domain.ID
		want   map[domain.ID]state
	}{
		{
			"the parent restores the subtasks it closed", trP,
			map[domain.ID]state{
				trP:  {phase: domain.PhaseDoing},
				trS1: {phase: domain.PhaseBlocked, note: "legal sign-off"},
				trS2: {phase: domain.PhaseDone},
			},
		},
		{
			"a subtask restores its parent", trS1,
			map[domain.ID]state{
				trP:  {phase: domain.PhaseDoing},
				trS1: {phase: domain.PhaseBlocked, note: "legal sign-off"},
				trS2: {phase: domain.PhaseDone},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemStore(seed()...)
			s := newService(t, store)
			before := maps.Clone(store.tasks)
			if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: trP}); err != nil {
				t.Fatal(err)
			}
			if p, s1 := s.tasks[trP], s.tasks[trS1]; p.ReopenPhase != domain.PhaseDoing ||
				s1.ReopenPhase != domain.PhaseBlocked || s1.StatusNote != "legal sign-off" {
				t.Fatalf("after complete: P = %+v, S1 = %+v", p, s1)
			}
			completed := maps.Clone(store.tasks)
			if _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: tt.reopen}); err != nil {
				t.Fatal(err)
			}
			for id, want := range tt.want {
				if got := s.tasks[id]; got.Phase != want.phase || got.ReopenPhase != want.reopen || got.StatusNote != want.note {
					t.Errorf("%s = %+v, want %+v", id, got, want)
				}
			}
			reopened := maps.Clone(store.tasks)

			// Undo the reopen, then the completion; redo both.
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, completed)
			if _, err := s.Undo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, before)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, completed)
			if _, err := s.Redo(ctx, "c1"); err != nil {
				t.Fatal(err)
			}
			assertTasks(t, s, store, reopened)
		})
	}
}

// The subtasks index follows the live tasks through New, commands, undo and redo, and children
// reads it.
func TestSubtaskIndex(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(treeSeed()...)
	s := newService(t, store)
	assertIndex(t, s)
	children := func(id domain.ID) []domain.ID {
		t.Helper()
		s.mu.Lock()
		defer s.mu.Unlock()
		var ids []domain.ID
		for _, c := range s.children(s.tasks[id]) {
			ids = append(ids, c.ID)
		}
		return ids
	}
	check := func(what string, parent domain.ID, want ...domain.ID) {
		t.Helper()
		assertIndex(t, s)
		if got := children(parent); !slices.Equal(got, want) {
			t.Errorf("%s: children of %s = %v, want %v", what, parent, got, want)
		}
	}
	undo := func(what string) {
		t.Helper()
		if _, err := s.Undo(ctx, "c1"); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	redo := func(what string) {
		t.Helper()
		if _, err := s.Redo(ctx, "c1"); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	check("loaded", trP, trS1, trS2)
	check("loaded", trQ, trR)

	applyStep(t, s, "c1", nestStep(s, trT, trP))
	check("nest", trP, trS1, trS2, trT)
	undo("undo nest")
	check("undo nest", trP, trS1, trS2)
	redo("redo nest")
	check("redo nest", trP, trS1, trS2, trT)
	applyStep(t, s, "c1", unnestStep(s, trT))
	check("unnest", trP, trS1, trS2)

	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: trP}); err != nil {
		t.Fatal(err)
	}
	check("delete", trP)
	undo("undo delete")
	check("undo delete", trP, trS1, trS2)
	redo("redo delete")
	check("redo delete", trP)
	undo("undo delete again")

	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: trR}); err != nil {
		t.Fatal(err)
	}
	check("delete a subtask", trQ)
	if _, ok := s.subtasks[trQ]; ok {
		t.Error("a parent without subtasks keeps an index entry")
	}
	undo("undo delete a subtask")
	check("undo delete a subtask", trQ, trR)

	// A fresh Service over the same store builds the same index.
	s = newService(t, store)
	check("reloaded", trP, trS1, trS2)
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

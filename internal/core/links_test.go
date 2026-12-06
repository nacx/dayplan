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
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// uid returns the canonical UUID of the n-th test task (link commands take UUIDs only).
func uid(n int) domain.ID {
	return domain.ID(fmt.Sprintf("00000000-0000-7000-8000-%012d", n))
}

// linkFixture returns a service over n open tasks uid(1)..uid(n) on today, and its store.
func linkFixture(t *testing.T, n int) (*Service, *memStore) {
	t.Helper()
	store := newMemStore(openTasks(n)...)
	return newService(t, store), store
}

// openTasks returns n open tasks uid(1)..uid(n) on today, titled "task i".
func openTasks(n int) []domain.Task {
	ts := make([]domain.Task, 0, n)
	for i := 1; i <= n; i++ {
		ts = append(ts, domain.Task{ID: uid(i), Day: today, Rank: fmt.Sprintf("V%dV", i), Title: fmt.Sprint("task ", i)})
	}
	return ts
}

// mustLink links dependent to prereq with kind for c1.
func mustLink(t *testing.T, s *Service, dependent, prereq domain.ID, kind domain.LinkKind) ChangeEvent {
	t.Helper()
	ev, err := s.LinkTasks(context.Background(), LinkTasks{Client: "c1", Dependent: dependent, Prereq: prereq, Kind: kind})
	if err != nil {
		t.Fatalf("LinkTasks(%s, %s): %v", dependent, prereq, err)
	}
	return ev
}

// assertLinks checks that the store and the service hold exactly want.
func assertLinks(t *testing.T, s *Service, store *memStore, want ...domain.Link) {
	t.Helper()
	wantMap := map[domain.Pair]domain.Link{}
	for _, l := range want {
		wantMap[l.Pair()] = l
	}
	if !maps.Equal(store.links, wantMap) {
		t.Errorf("stored links = %v, want %v", store.links, wantMap)
	}
	if !maps.Equal(s.links.byPair, wantMap) {
		t.Errorf("in-memory links = %v, want %v", s.links.byPair, wantMap)
	}
}

func TestLinkTasks(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	events := s.Subscribe(ctx)
	<-events // baseline

	ev := mustLink(t, s, b, a, domain.LinkBlocks)
	want := domain.Link{Prereq: a, Dependent: b, Kind: domain.LinkBlocks}
	assertLinks(t, s, store, want)
	if ev.Revision != 1 || ev.Origin != "c1" || !slices.Equal(ids(ev.Upserted), []domain.ID{a, b}) {
		t.Errorf("event = %+v, want a and b at revision 1", ev)
	}
	wantRel := map[domain.ID]Relations{
		a: {Links: []LinkRef{{Other: b, Role: domain.RoleBlocks}}},
		b: {Links: []LinkRef{{Other: a, Role: domain.RoleBlockedBy}}, Blocked: true},
	}
	for id, rel := range wantRel {
		if got := ev.Relations[id]; !equalRelations(got, rel) {
			t.Errorf("relations of %s = %+v, want %+v", id, got, rel)
		}
	}
	if got := <-events; got.Revision != 1 || len(got.Upserted) != 2 {
		t.Errorf("published event = %+v, want a and b at revision 1", got)
	}

	// The same link again changes nothing.
	ev = mustLink(t, s, b, a, domain.LinkBlocks)
	if ev.Revision != 1 || len(ev.Upserted) != 0 {
		t.Errorf("same link again = %+v, want nothing at revision 1", ev)
	}
	assertNoEvent(t, events)
	if h := s.history.get("c1"); len(h.undo) != 1 {
		t.Errorf("undo has %d steps, want 1", len(h.undo))
	}

	// Commands on a linked task return its relations.
	res, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: a})
	if err != nil {
		t.Fatal(err)
	}
	if !equalRelations(res.Relations, wantRel[a]) {
		t.Errorf("CompleteTask relations = %+v, want %+v", res.Relations, wantRel[a])
	}
	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if rel := snap.Relations[b]; !equalRelations(rel, Relations{Links: wantRel[b].Links}) {
		t.Errorf("snapshot relations of b = %+v, want unblocked once a is done", rel)
	}
}

func TestLinkTasksReplace(t *testing.T) {
	s, store := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustLink(t, s, b, a, domain.LinkDependsOn)

	mustLink(t, s, b, a, domain.LinkBlocks) // another kind
	assertLinks(t, s, store, domain.Link{Prereq: a, Dependent: b, Kind: domain.LinkBlocks})

	ev := mustLink(t, s, a, b, domain.LinkBlocks) // another direction: no cycle, it replaces
	assertLinks(t, s, store, domain.Link{Prereq: b, Dependent: a, Kind: domain.LinkBlocks})
	if !ev.Relations[a].Blocked || ev.Relations[b].Blocked {
		t.Errorf("relations = %+v, want only a blocked", ev.Relations)
	}
}

func TestUnlinkTasks(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 3)
	a, b, c := uid(1), uid(2), uid(3)
	mustLink(t, s, b, a, domain.LinkBlocks)

	ev, err := s.UnlinkTasks(ctx, UnlinkTasks{Client: "c1", A: b, B: c}) // no link
	if err != nil || ev.Revision != 1 || len(ev.Upserted) != 0 {
		t.Errorf("unlink without a link = %+v, %v, want nothing at revision 1", ev, err)
	}
	ev, err = s.UnlinkTasks(ctx, UnlinkTasks{Client: "c1", A: a, B: b})
	if err != nil {
		t.Fatal(err)
	}
	assertLinks(t, s, store)
	if ev.Revision != 2 || !slices.Equal(ids(ev.Upserted), []domain.ID{a, b}) || ev.Relations[b].Blocked {
		t.Errorf("unlink = %+v, want a and b unblocked at revision 2", ev)
	}
}

func TestLinkTasksInvalid(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	unknown := uid(3)
	tests := []struct {
		name string
		cmd  LinkTasks
		want error
	}{
		{"no client", LinkTasks{Dependent: b, Prereq: a, Kind: domain.LinkBlocks}, ErrInvalid},
		{"self link", LinkTasks{Client: "c1", Dependent: a, Prereq: a, Kind: domain.LinkBlocks}, ErrInvalid},
		{"not a uuid", LinkTasks{Client: "c1", Dependent: "t001", Prereq: a, Kind: domain.LinkBlocks}, ErrInvalid},
		{"upper case uuid", LinkTasks{Client: "c1", Dependent: b, Prereq: "00000000-0000-7000-8000-00000000000A", Kind: domain.LinkBlocks}, ErrInvalid},
		{"no kind", LinkTasks{Client: "c1", Dependent: b, Prereq: a}, ErrInvalid},
		{"unknown kind", LinkTasks{Client: "c1", Dependent: b, Prereq: a, Kind: 9}, ErrInvalid},
		{"unknown dependent", LinkTasks{Client: "c1", Dependent: unknown, Prereq: a, Kind: domain.LinkBlocks}, ErrNotFound},
		{"unknown prereq", LinkTasks{Client: "c1", Dependent: b, Prereq: unknown, Kind: domain.LinkDependsOn}, ErrNotFound},
	}
	for _, tt := range tests {
		if _, err := s.LinkTasks(ctx, tt.cmd); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
	for _, cmd := range []UnlinkTasks{{A: a, B: b}, {Client: "c1", A: a, B: a}, {Client: "c1", A: a, B: "x"}} {
		if _, err := s.UnlinkTasks(ctx, cmd); !errors.Is(err, ErrInvalid) {
			t.Errorf("UnlinkTasks(%+v) err = %v, want ErrInvalid", cmd, err)
		}
	}
	if _, err := s.UnlinkTasks(ctx, UnlinkTasks{Client: "c1", A: a, B: unknown}); !errors.Is(err, ErrNotFound) {
		t.Errorf("UnlinkTasks(unknown) err = %v, want ErrNotFound", err)
	}
	assertLinks(t, s, store)
	if s.revision != 0 || len(s.history.byClient) != 0 {
		t.Errorf("rejected commands changed the planner: revision %d, histories %v", s.revision, s.history.byClient)
	}
}

func TestLinkTasksStoreFailure(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	store.err = errors.New("disk full")
	events := s.Subscribe(ctx)
	<-events // baseline
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c1", Dependent: uid(2), Prereq: uid(1), Kind: domain.LinkBlocks}); !errors.Is(err, store.err) {
		t.Fatalf("err = %v, want the store's", err)
	}
	assertLinks(t, s, store)
	assertNoEvent(t, events)
	if s.history.get("c1") != nil {
		t.Error("a failed link recorded an undo step")
	}
}

func TestLinkCycles(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 4)
	a, b, c, d := uid(1), uid(2), uid(3), uid(4)
	chain := []domain.Link{
		{Prereq: a, Dependent: b, Kind: domain.LinkBlocks},
		{Prereq: b, Dependent: c, Kind: domain.LinkBlocks},
		{Prereq: c, Dependent: d, Kind: domain.LinkDependsOn},
	}
	for _, l := range chain {
		mustLink(t, s, l.Dependent, l.Prereq, l.Kind)
	}
	events := s.Subscribe(ctx)
	<-events // baseline

	// c blocks a would close a → b → c → a.
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c1", Dependent: a, Prereq: c, Kind: domain.LinkBlocks}); !errors.Is(err, ErrPrecondition) {
		t.Errorf("closing the chain: err = %v, want ErrPrecondition", err)
	}
	assertLinks(t, s, store, chain...)
	assertNoEvent(t, events)

	// A soft link never closes a cycle, and a soft link in the chain doesn't carry one.
	mustLink(t, s, a, c, domain.LinkDependsOn)
	mustLink(t, s, a, d, domain.LinkBlocks)
	// Replacing that soft link with a hard one would close a → b → c → a.
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c1", Dependent: a, Prereq: c, Kind: domain.LinkBlocks}); !errors.Is(err, ErrPrecondition) {
		t.Errorf("replace into a cycle: err = %v, want ErrPrecondition", err)
	}
	if l, _ := s.links.get(domain.PairOf(a, c)); l.Kind != domain.LinkDependsOn {
		t.Errorf("a rejected replace changed the link to %+v", l)
	}
}

func TestUndoRedoLinkChanges(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	hard := domain.Link{Prereq: a, Dependent: b, Kind: domain.LinkBlocks}
	soft := domain.Link{Prereq: a, Dependent: b, Kind: domain.LinkDependsOn}

	mustLink(t, s, b, a, domain.LinkBlocks)
	mustLink(t, s, b, a, domain.LinkDependsOn)
	if _, err := s.UnlinkTasks(ctx, UnlinkTasks{Client: "c1", A: a, B: b}); err != nil {
		t.Fatal(err)
	}
	undo := [][]domain.Link{{soft}, {hard}, nil}
	for i, want := range undo {
		ev, err := s.Undo(ctx, "c1")
		if err != nil {
			t.Fatal(err)
		}
		assertLinks(t, s, store, want...)
		if !slices.Equal(ids(ev.Upserted), []domain.ID{a, b}) {
			t.Errorf("undo %d upserted %v, want a and b", i+1, ids(ev.Upserted))
		}
	}
	for _, want := range [][]domain.Link{{hard}, {soft}, nil} {
		if _, err := s.Redo(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		assertLinks(t, s, store, want...)
	}
}

func TestUndoRecreatingCycleKeepsStep(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 3)
	a, b, c := uid(1), uid(2), uid(3)
	mustLink(t, s, b, a, domain.LinkBlocks) // a blocks b
	mustLink(t, s, c, b, domain.LinkBlocks) // b blocks c
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: b}); err != nil {
		t.Fatal(err)
	}
	// With b deleted its links are hidden, so c may block a.
	if _, err := s.LinkTasks(ctx, LinkTasks{Client: "c2", Dependent: a, Prereq: c, Kind: domain.LinkBlocks}); err != nil {
		t.Fatal(err)
	}
	events := s.Subscribe(ctx)
	<-events // baseline

	// Bringing b back would close a → b → c → a.
	if _, err := s.Undo(ctx, "c1"); !errors.Is(err, ErrPrecondition) {
		t.Fatalf("undo of the delete: err = %v, want ErrPrecondition", err)
	}
	if _, ok := store.tasks[b]; ok {
		t.Error("a rejected undo brought b back")
	}
	assertNoEvent(t, events)
	if h := s.history.get("c1"); len(h.undo) != 3 || len(h.redo) != 0 {
		t.Errorf("history = %d undo, %d redo steps, want the delete kept on undo", len(h.undo), len(h.redo))
	}

	// Once c no longer blocks a, the undo goes through and the links come back.
	if _, err := s.Undo(ctx, "c2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if !s.relations(c).Blocked {
		t.Error("c is not blocked by b again after undoing the delete")
	}
}

func TestRedoRecreatingCycleKeepsStep(t *testing.T) {
	ctx := context.Background()
	s, store := linkFixture(t, 3)
	a, b, c := uid(1), uid(2), uid(3)
	mustLink(t, s, c, b, domain.LinkBlocks) // b blocks c
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	for _, l := range []LinkTasks{
		{Client: "c2", Dependent: b, Prereq: a, Kind: domain.LinkBlocks}, // a blocks b
		{Client: "c2", Dependent: a, Prereq: c, Kind: domain.LinkBlocks}, // c blocks a
	} {
		if _, err := s.LinkTasks(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	before := maps.Clone(store.links)
	if _, err := s.Redo(ctx, "c1"); !errors.Is(err, ErrPrecondition) {
		t.Fatalf("redo: err = %v, want ErrPrecondition", err)
	}
	if !maps.Equal(store.links, before) {
		t.Errorf("a rejected redo changed the links: %v", store.links)
	}
	if h := s.history.get("c1"); len(h.redo) != 1 || len(h.undo) != 0 {
		t.Errorf("history = %d undo, %d redo steps, want the link kept on redo", len(h.undo), len(h.redo))
	}
}

func TestRelationsHideDeletedEnds(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustLink(t, s, b, a, domain.LinkBlocks)
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: a}); err != nil {
		t.Fatal(err)
	}
	if rel := s.relations(b); len(rel.Links) != 0 || rel.Blocked {
		t.Errorf("relations of b = %+v, want none while a is deleted", rel)
	}
	if _, err := s.Undo(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if rel := s.relations(b); !rel.Blocked || len(rel.Links) != 1 {
		t.Errorf("relations of b = %+v, want blocked by a again", rel)
	}
}

func TestRelationsSorted(t *testing.T) {
	s, _ := linkFixture(t, 5)
	x := uid(3)
	mustLink(t, s, uid(5), x, domain.LinkDependsOn) // x needed by 5
	mustLink(t, s, x, uid(4), domain.LinkDependsOn) // x depends on 4
	mustLink(t, s, uid(2), x, domain.LinkBlocks)    // x blocks 2
	mustLink(t, s, x, uid(1), domain.LinkBlocks)    // x blocked by 1
	want := []LinkRef{
		{Other: uid(1), Role: domain.RoleBlockedBy},
		{Other: uid(2), Role: domain.RoleBlocks},
		{Other: uid(4), Role: domain.RoleDependsOn},
		{Other: uid(5), Role: domain.RoleNeededBy},
	}
	if got := s.relations(x); !slices.Equal(got.Links, want) || !got.Blocked {
		t.Errorf("relations = %+v, want %+v blocked", got, want)
	}
}

// The Blocked phase counts as blocked with no links, and on top of an unfinished blocker; it
// doesn't block the task's dependents. The change event carries the derived state.
func TestRelationsBlockedPhase(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 3)
	a, b, c := uid(1), uid(2), uid(3)
	res, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: a, Phase: domain.PhaseBlocked})
	if err != nil {
		t.Fatal(err)
	}
	if rel := res.Change.Relations[a]; !rel.Blocked || len(rel.Links) != 0 {
		t.Errorf("relations of a in the event = %+v, want blocked with no links", rel)
	}
	mustLink(t, s, b, a, domain.LinkBlocks) // a blocks b
	if rel := s.relations(b); !rel.Blocked {
		t.Errorf("relations of b = %+v, want blocked by the unfinished a", rel)
	}
	mustLink(t, s, a, c, domain.LinkBlocks) // c blocks a
	if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: c}); err != nil {
		t.Fatal(err)
	}
	if rel := s.relations(a); !rel.Blocked {
		t.Errorf("relations of a = %+v, want blocked by its phase with its blocker done", rel)
	}
	if _, err := s.SetPhase(ctx, SetPhase{Client: "c1", ID: a, Phase: domain.PhaseDoing}); err != nil {
		t.Fatal(err)
	}
	if rel := s.relations(a); rel.Blocked {
		t.Errorf("relations of a = %+v, want not blocked once in progress", rel)
	}
}

// wantEvent checks that ev upserts exactly want, in order, each with its relations in ev.
func wantEvent(t *testing.T, name string, ev ChangeEvent, want ...domain.ID) {
	t.Helper()
	if got := ids(ev.Upserted); !slices.Equal(got, want) {
		t.Errorf("%s: upserted %v, want %v", name, got, want)
	}
	if len(ev.Relations) != len(ev.Upserted) {
		t.Errorf("%s: relations for %d tasks, want %d", name, len(ev.Relations), len(ev.Upserted))
	}
	for _, id := range want {
		if _, ok := ev.Relations[id]; !ok {
			t.Errorf("%s: no relations for %s", name, id)
		}
	}
}

func TestCompletingBlockerStreamsDependents(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 4)
	blocked, blocker, needer, other := uid(1), uid(2), uid(3), uid(4)
	mustLink(t, s, blocked, blocker, domain.LinkBlocks)
	mustLink(t, s, needer, blocker, domain.LinkDependsOn) // never blocked: not widened
	mustLink(t, s, blocked, other, domain.LinkDependsOn)  // a neighbour of the dependent only

	events := s.Subscribe(ctx)
	<-events // baseline
	for _, c := range []struct {
		name    string
		do      func() error
		blocked bool
	}{
		{"complete", func() error {
			_, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: blocker})
			return err
		}, false},
		{"uncomplete", func() error {
			_, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: blocker})
			return err
		}, true},
		{"undo the uncomplete", func() error {
			_, err := s.Undo(ctx, "c1")
			return err
		}, false},
	} {
		if err := c.do(); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		ev := <-events
		// Sorted by ID: the dependent (uid 1) comes before the blocker (uid 2).
		wantEvent(t, c.name, ev, blocked, blocker)
		if got := ev.Relations[blocked].Blocked; got != c.blocked {
			t.Errorf("%s: dependent blocked = %t, want %t", c.name, got, c.blocked)
		}
	}
}

func TestDeleteHidesLinksAndUndoStreamsDependent(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustLink(t, s, b, a, domain.LinkBlocks)

	ev, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: a})
	if err != nil {
		t.Fatal(err)
	}
	wantEvent(t, "delete", ev, b)
	if !slices.Equal(ev.Removed, []domain.ID{a}) {
		t.Errorf("delete: removed %v, want %v", ev.Removed, []domain.ID{a})
	}
	if rel := ev.Relations[b]; len(rel.Links) != 0 || rel.Blocked {
		t.Errorf("delete: relations of b = %+v, want none", rel)
	}

	ev, err = s.Undo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	wantEvent(t, "undo the delete", ev, a, b)
	want := Relations{Links: []LinkRef{{Other: a, Role: domain.RoleBlockedBy}}, Blocked: true}
	if rel := ev.Relations[b]; !equalRelations(rel, want) {
		t.Errorf("undo the delete: relations of b = %+v, want %+v", rel, want)
	}

	ev, err = s.Redo(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	wantEvent(t, "redo the delete", ev, b)
}

func TestEditingLinkedTaskDoesNotWiden(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 2)
	a, b := uid(1), uid(2)
	mustLink(t, s, b, a, domain.LinkBlocks)
	events := s.Subscribe(ctx)
	<-events // baseline

	title, notes := "renamed", "some notes"
	if _, err := s.UpdateTask(ctx, UpdateTask{Client: "c1", ID: a, Title: &title, Notes: &notes}); err != nil {
		t.Fatal(err)
	}
	wantEvent(t, "edit", <-events, a)
}

func TestSnapshotRelated(t *testing.T) {
	ctx := context.Background()
	later, gone := today.AddDays(3), today.AddDays(-3)
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V"},
		domain.Task{ID: uid(2), Day: today, Rank: "W"},
		domain.Task{ID: uid(3), Day: today, Rank: "X"},
		domain.Task{ID: uid(4), Day: later, Rank: "V"},
		domain.Task{ID: uid(5), Day: gone, Rank: "V"},
		domain.Task{ID: uid(6), Day: later, Rank: "W"},
	))
	mustLink(t, s, uid(1), uid(4), domain.LinkBlocks)    // two page tasks link to 4: once
	mustLink(t, s, uid(2), uid(4), domain.LinkDependsOn) //
	mustLink(t, s, uid(3), uid(1), domain.LinkDependsOn) // in the page: not related
	mustLink(t, s, uid(5), uid(2), domain.LinkBlocks)    // 5 is deleted: not related
	mustLink(t, s, uid(6), uid(4), domain.LinkBlocks)    // 6 links only outside the page
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(5)}); err != nil {
		t.Fatal(err)
	}

	snap, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(snap.Related), []domain.ID{uid(4)}; !slices.Equal(got, want) {
		t.Errorf("related = %v, want %v", got, want)
	}
	want := Relations{Links: []LinkRef{
		{Other: uid(1), Role: domain.RoleBlocks},
		{Other: uid(6), Role: domain.RoleBlocks},
		{Other: uid(2), Role: domain.RoleNeededBy},
	}}
	if rel := snap.Relations[uid(4)]; !equalRelations(rel, want) {
		t.Errorf("relations of related 4 = %+v, want %+v", rel, want)
	}
	if len(snap.Relations) != len(snap.Tasks)+len(snap.Related) {
		t.Errorf("relations for %d tasks, want %d", len(snap.Relations), len(snap.Tasks)+len(snap.Related))
	}

	// Paged: each page carries the related tasks of its own tasks.
	first, err := s.Snapshot(ctx, SnapshotQuery{From: today, To: today, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(first.Related), []domain.ID{uid(3), uid(4)}; !slices.Equal(got, want) {
		t.Errorf("first page related = %v, want %v", got, want)
	}
}

func TestNewLoadsLinks(t *testing.T) {
	store := newMemStore(domain.Task{ID: uid(1), Day: today, Rank: "V"}, domain.Task{ID: uid(2), Day: today, Rank: "W"})
	l := domain.Link{Prereq: uid(1), Dependent: uid(2), Kind: domain.LinkBlocks}
	store.links[l.Pair()] = l
	s := newService(t, store)
	if !s.relations(uid(2)).Blocked {
		t.Error("a loaded link doesn't block its dependent")
	}
}

// search runs a candidate search for task for and returns the candidates' IDs.
func search(t *testing.T, s *Service, q CandidateQuery) ([]Candidate, []domain.ID) {
	t.Helper()
	cands, err := s.SearchLinkCandidates(context.Background(), q)
	if err != nil {
		t.Fatalf("SearchLinkCandidates(%+v): %v", q, err)
	}
	out := make([]domain.ID, len(cands))
	for i, c := range cands {
		out[i] = c.Task.ID
	}
	return cands, out
}

func TestSearchLinkCandidatesFilters(t *testing.T) {
	ctx := context.Background()
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V", Title: "Report review"},
		domain.Task{ID: uid(2), Day: today, Rank: "W", Title: "Write REPORT"},
		domain.Task{ID: uid(3), Day: today, Rank: "X", Title: "Report done", Phase: domain.PhaseDone, CompletedAt: now},
		domain.Task{ID: uid(4), Day: today, Rank: "Y", Title: "Report gone"},
		domain.Task{ID: uid(5), Day: today, Rank: "V", Title: "Report subtask", ParentID: uid(2)},
		domain.Task{ID: uid(6), Day: today, Rank: "Z", Title: "Unrelated"},
		domain.Task{ID: uid(7), Day: today.AddDays(-2), Rank: "V", Title: "Carried report"},
		domain.Task{ID: uid(8), Day: today.AddDays(2), Rank: "V", Title: "Later report", Notes: "kept in the core"},
	))
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(4)}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		query string
		want  []domain.ID
	}{
		{"matches any case, trimmed", "  rEpOrT ", []domain.ID{uid(2), uid(7), uid(8)}},
		{"no match", "nothing", []domain.ID{}},
		{"empty lists the day with carry-over, in list order", "", []domain.ID{uid(7), uid(2), uid(6)}},
		{"blank is empty", "   ", []domain.ID{uid(7), uid(2), uid(6)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cands, got := search(t, s, CandidateQuery{For: uid(1), Query: tt.query, Near: today})
			if !slices.Equal(got, tt.want) {
				t.Errorf("candidates = %v, want %v", got, tt.want)
			}
			for _, c := range cands {
				if c.Task.ID == uid(8) && c.Task.Notes == "" {
					t.Error("the core blanked a candidate's notes; that is the adapter's job")
				}
			}
		})
	}
}

func TestSearchLinkCandidatesOrdersByDistance(t *testing.T) {
	s := newService(t, newMemStore(
		domain.Task{ID: uid(1), Day: today, Rank: "V", Title: "self"},
		domain.Task{ID: uid(2), Day: today.AddDays(3), Rank: "V", Title: "x +3"},
		domain.Task{ID: uid(3), Day: today.AddDays(-3), Rank: "W", Title: "x -3 second"},
		domain.Task{ID: uid(4), Day: today.AddDays(-3), Rank: "V", Title: "x -3 first"},
		domain.Task{ID: uid(5), Day: today.AddDays(-1), Rank: "V", Title: "x -1"},
		domain.Task{ID: uid(6), Day: today.AddDays(40), Rank: "V", Title: "x +40"}, // across a month end
		domain.Task{ID: uid(7), Day: today, Rank: "Z", Title: "x today"},
	))
	_, got := search(t, s, CandidateQuery{For: uid(1), Query: "x", Near: today})
	// Same distance: the earlier day first, then rank.
	want := []domain.ID{uid(7), uid(5), uid(4), uid(3), uid(2), uid(6)}
	if !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want %v", got, want)
	}
}

func TestSearchLinkCandidatesLimit(t *testing.T) {
	ts := []domain.Task{{ID: uid(0), Day: today, Rank: "A", Title: "self"}}
	for i := 1; i <= 30; i++ {
		ts = append(ts, domain.Task{ID: uid(i), Day: today.AddDays(i), Rank: "V", Title: "match"})
	}
	s := newService(t, newMemStore(ts...))
	for limit, want := range map[int]int{0: MaxCandidates, 3: 3, MaxCandidates: MaxCandidates, 21: MaxCandidates, 1000: MaxCandidates} {
		_, got := search(t, s, CandidateQuery{For: uid(0), Query: "match", Near: today, Limit: limit})
		if len(got) != want {
			t.Errorf("limit %d: %d candidates, want %d", limit, len(got), want)
		}
		if len(got) > 0 && got[0] != uid(1) {
			t.Errorf("limit %d: first candidate %s, want the closest %s", limit, got[0], uid(1))
		}
	}
}

func TestSearchLinkCandidatesInvalid(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 2)
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: uid(2)}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		q    CandidateQuery
		want error
	}{
		{"no task", CandidateQuery{Near: today}, ErrInvalid},
		{"not a uuid", CandidateQuery{For: "t001", Near: today}, ErrInvalid},
		{"upper case uuid", CandidateQuery{For: "00000000-0000-7000-8000-00000000000A", Near: today}, ErrInvalid},
		{"negative limit", CandidateQuery{For: uid(1), Near: today, Limit: -1}, ErrInvalid},
		{"no day", CandidateQuery{For: uid(1)}, ErrInvalid},
		{"query too long", CandidateQuery{For: uid(1), Near: today, Query: strings.Repeat("é", maxQueryLen+1)}, ErrInvalid},
		{"unknown task", CandidateQuery{For: uid(9), Near: today}, ErrNotFound},
		{"deleted task", CandidateQuery{For: uid(2), Near: today}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SearchLinkCandidates(ctx, tt.q); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	if _, err := s.SearchLinkCandidates(ctx, CandidateQuery{For: uid(1), Near: today, Query: strings.Repeat("é", maxQueryLen)}); err != nil {
		t.Errorf("a %d-character query: %v", maxQueryLen, err)
	}
}

func TestSearchLinkCandidatesCycleAndRelations(t *testing.T) {
	ctx := context.Background()
	s, _ := linkFixture(t, 5)
	a, b, c, d, e := uid(1), uid(2), uid(3), uid(4), uid(5)
	mustLink(t, s, b, a, domain.LinkBlocks)    // a → b
	mustLink(t, s, c, b, domain.LinkBlocks)    // b → c
	mustLink(t, s, d, c, domain.LinkDependsOn) // soft: never a cycle
	mustLink(t, s, e, a, domain.LinkDependsOn)

	cycles := func() map[domain.ID]bool {
		cands, _ := search(t, s, CandidateQuery{For: a, Near: today})
		out := map[domain.ID]bool{}
		for _, cand := range cands {
			out[cand.Task.ID] = cand.Cycle
		}
		return out
	}
	// a blocked by c closes a → b → c; a blocked by b replaces a → b first, so no cycle.
	want := map[domain.ID]bool{b: false, c: true, d: false, e: false}
	if got := cycles(); !maps.Equal(got, want) {
		t.Errorf("cycles = %v, want %v", got, want)
	}

	cands, _ := search(t, s, CandidateQuery{For: a, Query: "task 3", Near: today})
	wantRel := Relations{Links: []LinkRef{{Other: b, Role: domain.RoleBlockedBy}, {Other: d, Role: domain.RoleNeededBy}}, Blocked: true}
	if len(cands) != 1 || !equalRelations(cands[0].Relations, wantRel) {
		t.Errorf("candidate c = %+v, want relations %+v", cands, wantRel)
	}

	// Deleting b hides its links: c is no longer reachable from a.
	if _, err := s.DeleteTask(ctx, DeleteTask{Client: "c1", ID: b}); err != nil {
		t.Fatal(err)
	}
	if got := cycles(); got[c] {
		t.Errorf("cycles = %v, want none once b is deleted", got)
	}
}

// ids returns the IDs of ts, in order.
func ids(ts []domain.Task) []domain.ID {
	out := make([]domain.ID, len(ts))
	for i, t := range ts {
		out[i] = t.ID
	}
	return out
}

// BenchmarkCompleteWithDependents measures a complete plus an uncomplete of a task blocking 50
// others, each streamed with its relations, over a 10k-task graph with 5k links (budget: well
// under 16ms).
func BenchmarkCompleteWithDependents(b *testing.B) {
	ctx := context.Background()
	store := newMemStore(append(benchTasks(), domain.Task{ID: "blocker", Day: today, Rank: "a"})...)
	for i := range 5_000 {
		l := domain.Link{Prereq: benchID(2 * i), Dependent: benchID(2*i + 1), Kind: domain.LinkBlocks}
		if i < 50 {
			l.Prereq = "blocker"
		}
		store.links[l.Pair()] = l
	}
	s, err := New(ctx, store, testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.CompleteTask(ctx, CompleteTask{Client: "c1", ID: "blocker"}); err != nil {
			b.Fatal(err)
		}
		if _, err := s.UncompleteTask(ctx, UncompleteTask{Client: "c1", ID: "blocker"}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSearchLinkCandidates measures one type-ahead keystroke over 10k tasks with 5k links:
// a title search matching every task (worst case: all of them sorted by distance), and the
// empty query listing a day (budget: well under 16ms).
func BenchmarkSearchLinkCandidates(b *testing.B) {
	ts := benchTasks()
	for i := range ts {
		ts[i].Title = fmt.Sprintf("task number %d with a realistic title", i)
	}
	store := newMemStore(ts...)
	for i := range 5_000 {
		l := domain.Link{Prereq: benchID(2 * i), Dependent: benchID(2*i + 1), Kind: domain.LinkKind(1 + i%2)}
		store.links[l.Pair()] = l
	}
	s, err := New(context.Background(), store, testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	for _, query := range []string{"TASK", ""} {
		b.Run(fmt.Sprintf("query=%q", query), func(b *testing.B) {
			q := CandidateQuery{For: benchID(1), Query: query, Near: today}
			for b.Loop() {
				if _, err := s.SearchLinkCandidates(context.Background(), q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

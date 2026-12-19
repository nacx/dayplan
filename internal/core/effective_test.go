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
	"fmt"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

func positionAt(id domain.ID, wall int64) (GroupKey, domain.Stamp) {
	return GroupKey{Entity: domain.EntityTask, ID: string(id), Group: domain.GroupPosition}, domain.Stamp{Wall: wall}
}

// A stored subtask cycle and a stored Blocks cycle load as a valid effective state: the newer
// parent and the newest link are overridden, and the overrides are remembered, never written.
func TestNewNormalizes(t *testing.T) {
	a, b, c := domain.Task{ID: "a", ParentID: "b", Day: today, Rank: "a"}, domain.Task{ID: "b", ParentID: "a", Day: today, Rank: "b"}, domain.Task{ID: "c", Day: today, Rank: "c"}
	store := newMemStore(a, b, c)
	store.stamps = Stamps{}
	for id, wall := range map[domain.ID]int64{"a": 1, "b": 2} {
		k, st := positionAt(id, wall)
		store.stamps[k] = st
	}
	ab, bc, ca := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}, domain.Link{Prereq: "b", Dependent: "c", Kind: domain.LinkBlocks}, domain.Link{Prereq: "c", Dependent: "a", Kind: domain.LinkBlocks}
	for i, l := range []domain.Link{ab, bc, ca} {
		store.links[l.Pair()] = l
		store.stamps[GroupKey{Entity: domain.EntityLink, ID: domain.PairID(l.Pair()), Group: domain.GroupLink}] = domain.Stamp{Wall: int64(i + 1)}
	}
	s := newService(t, store)
	if got := s.tasks["b"].ParentID; got != "" {
		t.Errorf("b's effective parent %q, want top-level (its nesting is the newer)", got)
	}
	if got := s.tasks["a"].ParentID; got != "b" {
		t.Errorf("a's effective parent %q, want b", got)
	}
	if kids := s.children(s.tasks["b"]); len(kids) != 1 || kids[0].ID != "a" {
		t.Errorf("b's children %v, want a", kids)
	}
	if _, ok := s.links.get(ca.Pair()); ok {
		t.Error("the newest link of the cycle (c blocks a) is in the graph")
	}
	if s.eff.parents["b"] != "a" || s.eff.absent[ca.Pair()] != ca {
		t.Errorf("overrides = %v, %v, want b's stored parent a and the link c→a", s.eff.parents, s.eff.absent)
	}
	if store.tasks["b"].ParentID != "a" {
		t.Error("normalizing wrote the store")
	}
}

// Un-nesting the task that blocked an ignored parent brings that parent back into effect, and the
// change event carries the task it moved.
func TestNormalizeRestoresUnblockedOverride(t *testing.T) {
	ia, ib, ic := uid(1), uid(2), uid(3)
	a, b := domain.Task{ID: ia, ParentID: ib, Day: today, Rank: "a"}, domain.Task{ID: ib, ParentID: ic, Day: today, Rank: "b"}
	c := domain.Task{ID: ic, Day: today, Rank: "c"}
	store := newMemStore(a, b, c)
	store.stamps = Stamps{}
	for id, wall := range map[domain.ID]int64{ia: 2, ib: 1} {
		k, st := positionAt(id, wall)
		store.stamps[k] = st
	}
	s := newService(t, store)
	if s.tasks[ia].ParentID != "" {
		t.Fatalf("a's effective parent %q, want ignored (b is a subtask)", s.tasks[ia].ParentID)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := s.Subscribe(ctx)
	<-events // baseline
	if _, err := s.UnnestTask(ctx, UnnestTask{Client: "c1", ID: ib}); err != nil {
		t.Fatal(err)
	}
	if s.tasks[ia].ParentID != ib {
		t.Errorf("a's effective parent %q after un-nesting b, want b again", s.tasks[ia].ParentID)
	}
	if len(s.eff.parents) != 0 {
		t.Errorf("overrides left: %v", s.eff.parents)
	}
	ev := <-events
	found := false
	for _, x := range ev.Upserted {
		found = found || x.ID == ia && x.ParentID == ib
	}
	if !found {
		t.Errorf("event upserts %v, want a under b", ev.Upserted)
	}
}

func BenchmarkNormalize(b *testing.B) {
	const n = 1000
	store := newMemStore()
	store.stamps = Stamps{}
	for i := range n {
		id := domain.ID(fmt.Sprintf("t%04d", i))
		t := domain.Task{ID: id, Day: today.AddDays(i % 30), Rank: "m"}
		if i%3 == 1 { // a third are subtasks of the task before them, some conflicting
			t.ParentID = domain.ID(fmt.Sprintf("t%04d", i-1))
		}
		store.tasks[id] = t
		k, st := positionAt(id, int64(i))
		store.stamps[k] = st
		other := domain.ID(fmt.Sprintf("t%04d", (i*7+3)%n))
		if other != id {
			l := domain.Link{Prereq: id, Dependent: other, Kind: domain.LinkBlocks}
			store.links[l.Pair()] = l
			store.stamps[GroupKey{Entity: domain.EntityLink, ID: domain.PairID(l.Pair()), Group: domain.GroupLink}] = domain.Stamp{Wall: int64(i)}
		}
	}
	s, err := New(context.Background(), store, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		s.normalize()
	}
}
